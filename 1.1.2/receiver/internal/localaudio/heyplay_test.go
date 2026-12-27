package localaudio

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/config"
)

func TestHeyPlayMissingOrDeniedPCM(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{"asound", "snd"} {
		if err := os.Mkdir(filepath.Join(root, p), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for p, txt := range map[string]string{"cards": " 0 [DAC ]: USB-Audio - Test DAC\n", "pcm": "00-00: USB Audio : USB Audio : playback 1\n"} {
		if err := os.WriteFile(filepath.Join(root, "asound", p), []byte(txt), 0600); err != nil {
			t.Fatal(err)
		}
	}
	opts := DiscoverOptions{GOOS: "linux", ProcRoot: root, DevRoot: root, SysRoot: root, AplayPath: "/usr/bin/true"}
	for _, tc := range []struct {
		label        string
		pcm, control error
		wantReady    bool
	}{
		{"missing", syscall.ENOENT, syscall.ENOENT, false},
		{"controlOnly", syscall.EACCES, nil, false},
		{"pcmOnly", nil, syscall.EACCES, true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			opts.ProbeOpen = func(path string) error {
				if strings.HasPrefix(filepath.Base(path), "pcm") {
					return tc.pcm
				}
				return tc.control
			}
			d := Discover(opts)
			if len(d.Devices) != 1 || !d.BackendReady {
				t.Fatalf("fixture not ready: %+v", d)
			}
			if (d.Status == "ready") != tc.wantReady || d.DevSndAccessible != tc.wantReady {
				t.Fatalf("status=%s accessible=%v, want ready=%v", d.Status, d.DevSndAccessible, tc.wantReady)
			}
		})
	}
}

func card() config.Speaker {
	return config.Speaker{DID: "local:alsa:DAC:0", Type: "local", AudioDevice: "plughw:CARD=DAC,DEV=0", Enabled: true}
}

type frameCounter struct {
	bytes   atomic.Int64
	nonzero atomic.Bool
	closed  atomic.Bool
}

func (w *frameCounter) Write(b []byte) (int, error) {
	if w.closed.Load() {
		return 0, io.ErrClosedPipe
	}
	for _, v := range b {
		if v != 0 {
			w.nonzero.Store(true)
			break
		}
	}
	w.bytes.Add(int64(len(b)))
	return len(b), nil
}
func (w *frameCounter) Close() error { w.closed.Store(true); return nil }

func TestHeyPlayConcurrentHandoff(t *testing.T) {
	c := NewController(nil, nil, nil, nil, nil)
	defer c.CloseAll()
	w1, w2 := new(frameCounter), new(frameCounter)
	entered, unblock := make(chan struct{}), make(chan struct{})
	c.customSink = func(o SinkOptions) (io.WriteCloser, error) {
		if o.Source == "slow" {
			close(entered)
			<-unblock
			return w1, nil
		}
		return w2, nil
	}
	done := make(chan error, 1)
	go func() {
		_, cleanup, err := c.OpenDirectPCM(context.Background(), card(), 44100, 2, "slow", false)
		if err == nil {
			t.Cleanup(cleanup)
		}
		done <- err
	}()
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	newSink, cleanup, err := c.OpenDirectPCM(ctx, card(), 44100, 2, "latest", false)
	close(unblock)
	oldErr := <-done
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if !errors.Is(oldErr, context.Canceled) || !w1.closed.Load() || w2.closed.Load() {
		t.Fatalf("superseded open=%v, slow closed=%v, latest closed=%v", oldErr, w1.closed.Load(), w2.closed.Load())
	}
	if err := newSink.WritePCM16LE(make([]byte, 128)); err != nil {
		t.Fatal(err)
	}
}

func decoderTest(t *testing.T) (*Controller, *frameCounter) {
	t.Helper()
	exe, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	c := NewController(func() string { return exe }, nil, nil, nil, nil)
	w := new(frameCounter)
	c.customSink = func(o SinkOptions) (io.WriteCloser, error) {
		if o.Source == "dlna" {
			return w, nil
		}
		return new(frameCounter), nil
	}
	t.Cleanup(c.CloseAll)
	return c, w
}

func TestHeyPlayBadDLNAKeepsDirectAudio(t *testing.T) {
	c, _ := decoderTest(t)
	old, cleanup, err := c.OpenDirectPCM(context.Background(), card(), 44100, 2, "airplay2", false)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	hit := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case hit <- struct{}{}:
		default:
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err = c.Play(ctx, card(), srv.URL+"/gone.wav")
	select {
	case <-hit:
	case <-ctx.Done():
		t.Fatal("FFmpeg did not request the missing resource")
	}
	writeErr := old.WritePCM16LE(make([]byte, 128))
	if err == nil || writeErr != nil {
		t.Fatalf("DLNA 404 returned %v, previous PCM write=%v", err, writeErr)
	}
}

// A synthetic silent PCM WAV fixture exercises real FFmpeg framing without
// using a microphone, a music file or a hardware audio device.
func fixtureWAV() []byte {
	const n = 4410 * 4
	wave := make([]byte, 44+n)
	copy(wave, "RIFF")
	copy(wave[8:], "WAVEfmt ")
	copy(wave[36:], "data")
	for p, v := range map[int]uint32{4: n + 36, 16: 16, 24: 44100, 28: 44100 * 4, 40: n} {
		binary.LittleEndian.PutUint32(wave[p:], v)
	}
	for p, v := range map[int]uint16{20: 1, 22: 2, 32: 4, 34: 16} {
		binary.LittleEndian.PutUint16(wave[p:], v)
	}
	return wave
}

func TestHeyPlayDLNAReadsAllFrames(t *testing.T) {
	c, w := decoderTest(t)
	wave := fixtureWAV()
	n := int64(len(wave) - 44)
	srv := httptest.NewServer(http.HandlerFunc(func(dst http.ResponseWriter, _ *http.Request) {
		dst.Header().Set("Content-Type", "audio/wav")
		dst.Write(wave)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	if err := c.Play(ctx, card(), srv.URL+"/local.wav"); err != nil {
		cancel()
		t.Fatal(err)
	}
	cancel() // A completed SOAP call must not stop the audio.
	deadline := time.Now().Add(4 * time.Second)
	for !w.closed.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond * 10)
	}
	if !w.closed.Load() || w.bytes.Load() != n {
		t.Fatalf("PCM bytes=%d, want %d; closed=%v", w.bytes.Load(), n, w.closed.Load())
	}
}

func TestHeyPlayFailedSinkKeepsPreviousWriter(t *testing.T) {
	c, _ := decoderTest(t)
	old, cleanup, err := c.OpenDirectPCM(t.Context(), card(), 44100, 2, "airplay2", false)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	c.customSink = func(SinkOptions) (io.WriteCloser, error) { return nil, syscall.EBUSY }
	if err := c.Play(t.Context(), card(), "http://media.invalid/unused.wav"); !errors.Is(err, syscall.EBUSY) {
		t.Fatalf("want busy, got %v", err)
	}
	if err := old.WritePCM16LE(make([]byte, 4)); err != nil {
		t.Fatalf("previous output lost on failed open: %v", err)
	}
}

func TestHeyPlayStopAbortsPendingPlayback(t *testing.T) {
	c, w := decoderTest(t)
	hit := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(dst http.ResponseWriter, r *http.Request) {
		select {
		case hit <- struct{}{}:
		default:
		}
		select {
		case <-r.Context().Done():
		case <-time.After(4 * time.Second):
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- c.Play(ctx, card(), server.URL+"/wait.wav") }()
	select {
	case <-hit:
	case <-ctx.Done():
		t.Fatal("no HTTP request")
	}
	c.Stop(card().DID)
	select {
	case err := <-result:
		if err == nil || w.bytes.Load() != 0 || !w.closed.Load() {
			t.Fatalf("Play returned %v, bytes=%d closed=%v", err, w.bytes.Load(), w.closed.Load())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("decoder did not stop")
	}
}
