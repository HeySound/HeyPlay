package miplay

import (
	"bytes"
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

type labTarget struct{ start, end int }

func (t *labTarget) StartAirPlay(context.Context, string, string) error { t.start++; return nil }
func (t *labTarget) EndAirPlay(context.Context)                         { t.end++ }
func (t *labTarget) SetVolume(context.Context, int) error               { return nil }
func (t *labTarget) Metadata(string, string)                            {}

// Exercise the pinned decoder command, bridge and cleanup. Inject local AAC
// at the decoder's stdin. There is no phone, network transport or sound card.
func TestHeyPlayMiDecoderHandoff(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	root := t.TempDir()
	source, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	aac := filepath.Join(root, "input.aac")
	enc := exec.CommandContext(ctx, source, "-v", "error", "-f", "s16le", "-ar", "48000", "-ac", "1", "-i", "pipe:0", "-c:a", "aac", "-f", "adts", aac)
	raw := make([]byte, 48000)
	for i := 1; i < len(raw); i += 2048 {
		raw[i] = 64
	}
	enc.Stdin = bytes.NewReader(raw)
	if b, err := enc.CombinedOutput(); err != nil {
		t.Fatalf("fixture: %v %s", err, b)
	}
	t.Setenv("HEYPLAY_TEST_INPUT", aac)
	t.Setenv("HEYPLAY_TEST_DECODER", source)
	launcher := filepath.Join(root, "decoder")
	if err := os.WriteFile(launcher, []byte(`#!/bin/sh
exec "$HEYPLAY_TEST_DECODER" "$@" < "$HEYPLAY_TEST_INPUT"
`), 0700); err != nil {
		t.Fatal(err)
	}
	target := &labTarget{}
	var frames, closed atomic.Int32
	opts := Options{Target: target, DirectPCM: func(ctx context.Context, rate, channels int, src string) (func([]byte) error, func(), error) {
		if rate != 44100 || channels != 2 || src != "miplay" {
			t.Fatal("unexpected PCM format")
		}
		return func(b []byte) error {
			if len(b) == 0 || len(b)%4 != 0 {
				t.Error("partial stereo frame")
			}
			if !bytes.Equal(b, make([]byte, len(b))) {
				frames.Add(int32(len(b) / 4))
				return io.ErrClosedPipe // a different protocol acquired the writer
			}
			return nil
		}, func() { closed.Add(1) }, nil
	}}
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	var pause atomic.Bool
	var gen, packets atomic.Uint64
	err = runAudioDataLoop(ctx, conn, nil, launcher, &pause, 0, &gen, &packets, func(c context.Context) (func([]byte) error, func(), error) {
		return openMiPlayAudioBridge(c, opts, "lab")
	})
	if err != nil || ctx.Err() != nil || frames.Load() == 0 || closed.Load() != 1 || target.start != 1 || target.end != 1 {
		t.Fatalf("decoder did not release after handoff: %v, ctx=%v, frames=%d, closes=%d, target=%+v", err, ctx.Err(), frames.Load(), closed.Load(), target)
	}
}
