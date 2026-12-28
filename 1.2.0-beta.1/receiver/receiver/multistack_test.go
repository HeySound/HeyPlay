package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/textproto"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
)

const (
	usbA   = "plughw:CARD=DAC,DEV=0"
	usbB   = "plughw:CARD=DAC_1,DEV=0"
	analog = "plughw:CARD=PCH,DEV=0"
)

func multiConfig(t *testing.T) setup {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	return setup{host: "127.0.0.1", data: t.TempDir(), ffmpeg: "/dev/null/disabled", quiet: true,
		miPort: port, device: usbA, air: true, mi: true, dl: true,
		routes: routes{AirPlay: usbB, DLNA: analog}}
}

// Keep each output's first PCM block in-flight until all three reach their
// writers. Serial dispatch or a shared ownership slot would deadlock here.
type gatedEndpoint struct {
	once         sync.Once
	arrived      chan struct{}
	resume       <-chan struct{}
	open, closed atomic.Int32
}

func (w *gatedEndpoint) Write(b []byte) (int, error) {
	w.once.Do(func() { close(w.arrived); <-w.resume })
	return len(b), nil
}
func (w *gatedEndpoint) Close() error { w.closed.Add(1); return nil }
func (w *gatedEndpoint) sink(ctx context.Context) (*localaudio.PCMSink, error) {
	w.open.Add(1)
	return localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{CustomWriter: w})
}

// Send an unencrypted L16 frame over interleaved RTSP on loopback. No
// discovery, phone or hardware device is needed.
func sendAirFrame(t *testing.T, port int) {
	t.Helper()
	conn, err := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(4 * time.Second))
	in := textproto.NewReader(bufio.NewReader(conn))
	for n, r := range []struct{ method, headers, body string }{
		{"ANNOUNCE", "Content-Type: application/sdp\r\n", "v=0\r\na=rtpmap:96 L16/44100/2\r\n"},
		{"SETUP", "Transport: RTP/AVP/TCP;unicast;interleaved=0-1;mode=record\r\n", ""},
		{"RECORD", "Session: 1\r\n", ""},
	} {
		if _, err := fmt.Fprintf(conn, "%s * RTSP/1.0\r\nCSeq: %d\r\n%sContent-Length: %d\r\n\r\n%s", r.method, n+1, r.headers, len(r.body), r.body); err != nil {
			t.Fatal(err)
		}
		if status, err := in.ReadLine(); err != nil || status != "RTSP/1.0 200 OK" {
			t.Fatalf("%s: %s (%v)", r.method, status, err)
		}
		if _, err := in.ReadMIMEHeader(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := conn.Write([]byte{'$', 0, 0, 16, 0x80, 96, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 64, 0, 64, 0}); err != nil {
		t.Fatal(err)
	}
}

func TestThreeIndependentOutputs(t *testing.T) {
	cfg := multiConfig(t)
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	cfg.ffmpeg = ffmpeg
	t.Setenv("no_proxy", "127.0.0.1,localhost")
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	clip, err := exec.CommandContext(ctx, ffmpeg, "-nostdin", "-v", "error", "-f", "lavfi", "-i", "sine=frequency=997:duration=0.12:sample_rate=44100", "-ac", "2", "-f", "flac", "pipe:1").Output()
	if err != nil {
		t.Fatal(err)
	}
	s, err := startStack(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	stop := sync.OnceFunc(s.close)
	defer stop()
	if len(s.buses) != 3 || s.bus != s.busFor(usbA) || s.busFor("missing") != nil || s.mi == nil || !s.mi.Alive() || s.ap == nil || s.renderer == nil || s.renderer.Config().AudioDevice != analog {
		t.Fatal("unexpected listener routes")
	}
	if err := check(s.web, s.dlnaID, s.ap.Port()); err != nil {
		t.Fatal(err)
	}
	resume := make(chan struct{})
	release := sync.OnceFunc(func() { close(resume) })
	defer release()
	writers := map[string]*gatedEndpoint{}
	for id, bus := range s.buses {
		w := &gatedEndpoint{arrived: make(chan struct{}), resume: resume}
		writers[id] = w
		bus.mu.Lock()
		bus.open = w.sink
		bus.mu.Unlock()
	}

	// The real renderer, proxy and FFmpeg all run. Replace the external
	// track server with an in-memory origin and the sound cards with writers.
	s.music.next = musicOrigin(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/flac")
		http.ServeContent(w, r, "clip.flac", time.Time{}, bytes.NewReader(clip))
	})
	if err := s.renderer.SetURI("https://origin.invalid/clip.flac", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.renderer.Play(ctx); err != nil {
		t.Fatal(err)
	}
	sendAirFrame(t, s.ap.Port())
	write, finish, err := s.miReceiverOptions(cfg).DirectPCM(ctx, 44100, 2, "miplay")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { release(); finish() }()
	end := make(chan error, 1)
	go func() { end <- write([]byte{0, 64, 0, 64}) }()
	for id, w := range writers {
		select {
		case <-w.arrived:
		case <-ctx.Done():
			t.Fatalf("%s did not receive independent PCM", id)
		}
	}
	release()
	if err := <-end; err != nil {
		t.Fatal(err)
	}
	for id, label := range map[string]string{usbA: "小米妙播", usbB: "经典 AirPlay", analog: "DLNA"} {
		b := s.busFor(id)
		b.mu.Lock()
		got := b.received
		b.mu.Unlock()
		if got != label {
			t.Errorf("%s received %q, want %q", id, got, label)
		}
	}
	for !s.busFor(analog).endedNormally() {
		if ctx.Err() != nil {
			t.Fatal("DLNA failed to end on the analog bus")
		}
		time.Sleep(5 * time.Millisecond)
	}
	finish()
	if s.busFor(usbB).active() != "经典 AirPlay" || s.bus.endedNormally() {
		t.Fatal("cross-device stop or EOF")
	}
	stop()
	for id, w := range writers {
		if w.open.Load() != 1 || w.closed.Load() != 1 {
			t.Errorf("%s opened %d and closed %d times", id, w.open.Load(), w.closed.Load())
		}
	}
}

func TestMultiOutputHandoffAndFailure(t *testing.T) {
	cfg := multiConfig(t)
	cfg.routes.MiPlay = usbB
	cfg.routes.DLNA = ""
	s, err := startStack(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	shared := s.busFor(usbB)
	if len(s.buses) != 2 || shared == s.bus || shared == nil || s.renderer == nil || s.renderer.Config().AudioDevice != usbA {
		t.Fatal("expected one arbiter per physical output")
	}
	open := func(ctx context.Context) (*localaudio.PCMSink, error) {
		return localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{CustomWriter: new(sampleWriter)})
	}
	s.bus.open, shared.open = open, open
	other := s.bus.begin(t.Context(), "DLNA")
	old := shared.begin(t.Context(), "经典 AirPlay")
	raw := []byte{0, 64, 0, 64}
	for _, in := range []*stream{other, old} {
		if _, err := in.Write(raw); err != nil {
			t.Fatal(err)
		}
	}
	write, finish, err := s.miReceiverOptions(cfg).DirectPCM(t.Context(), 44100, 2, "miplay")
	if err != nil {
		t.Fatal(err)
	}
	defer finish()
	if err := write(raw); err != nil {
		t.Fatal(err)
	}
	if _, err := old.Write(raw); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("old stream still owns shared DAC")
	}
	if shared.active() != "小米妙播" {
		t.Fatal("same-device takeover failed")
	}
	if _, err := other.Write(raw); err != nil {
		t.Fatal("unrelated stream interrupted")
	}
	shared.close()
	if err := write(raw); err == nil {
		t.Fatal("stopped output accepted data")
	}
	shared.open = func(context.Context) (*localaudio.PCMSink, error) { return nil, io.ErrClosedPipe }
	if _, err := shared.begin(t.Context(), "经典 AirPlay").Write(raw); err == nil {
		t.Fatal("disconnected output accepted data")
	}
	if _, err := other.Write(raw); err != nil || s.bus.active() != "DLNA" {
		t.Fatal("failed device affected healthy output")
	}
}

func TestMultiOutputIdentity(t *testing.T) {
	cfg := multiConfig(t)
	cfg.mi = false
	cfg.routes.MiPlay = "unselected"
	var checked string
	cfg.verifyDevice = func(device string) bool { checked = device; return false }
	s, err := startStack(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	if checked != "" || s.busFor("unselected") != nil {
		t.Fatal("startup used inactive output")
	}
	if _, err := s.busFor(analog).begin(t.Context(), "DLNA").Write(make([]byte, 4)); err == nil || checked != analog {
		t.Fatal("unverified playback")
	}
	if !strings.Contains(s.busFor(usbB).checkOutput(t.Context()), checkFailed) || checked != usbB {
		t.Fatal("unverified diagnostic")
	}
}
