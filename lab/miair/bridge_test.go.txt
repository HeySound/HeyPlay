package airplay2

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/airplay"
	"github.com/BearHero520/miair-plus/internal/localaudio"
)

// No native receiver, FFmpeg, hardware, or external network needed. Simulate
// the manager's direct opener with a real local sink backed by an in-memory writer.
type bridgeOutput struct{ failure error }

func (w bridgeOutput) Write(b []byte) (int, error) {
	if w.failure != nil {
		return 0, w.failure
	}
	return len(b), nil
}
func (bridgeOutput) Close() error { return nil }

type bridgeTarget struct {
	testTarget
	started, stopped chan struct{}
}

func (t *bridgeTarget) StartAirPlay(context.Context, string, string) error {
	t.starts.Add(1)
	t.started <- struct{}{}
	return nil
}
func (t *bridgeTarget) EndAirPlay(context.Context) {
	t.ends.Add(1)
	t.stopped <- struct{}{}
}

type directBridge struct {
	*Receiver
	*bridgeTarget
	pcm      *io.PipeWriter
	metadata *net.UDPConn
	ctx      context.Context
}

func startDirectBridge(t *testing.T, open airplay.DirectPCMOpener, configure ...func(*Options)) *directBridge {
	t.Helper()
	metadata, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	sender, err := net.DialUDP("udp4", nil, metadata.LocalAddr().(*net.UDPAddr))
	if err != nil {
		metadata.Close()
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	reader, writer := io.Pipe()
	b := &directBridge{
		Receiver:     &Receiver{cancel: cancel, done: make(chan struct{})},
		bridgeTarget: &bridgeTarget{started: make(chan struct{}, 4), stopped: make(chan struct{}, 4)},
		pcm:          writer, metadata: sender, ctx: ctx,
	}
	go func() {
		defer close(b.done)
		opts := Options{Target: b.bridgeTarget, DirectPCM: open}
		for _, f := range configure {
			f(&opts)
		}
		b.bridge(ctx, opts, reader, metadata)
	}()
	t.Cleanup(func() {
		cancel()
		sender.Close()
		writer.Close()
		select {
		case <-b.done:
		case <-time.After(2 * time.Second):
			t.Error("bridge did not exit")
		}
	})
	return b
}

func (b *directBridge) frame(t *testing.T) {
	t.Helper()
	if _, err := b.pcm.Write([]byte{0, 1, 0, 2}); err != nil {
		t.Fatalf("PCM: %v, receiver: %s", err, b.Error())
	}
}
func (b *directBridge) event(t *testing.T, msg string) {
	t.Helper()
	if _, err := b.metadata.Write([]byte(msg)); err != nil {
		t.Fatal(err)
	}
}
func (b *directBridge) wait(t *testing.T, event <-chan struct{}, name string) {
	t.Helper()
	select {
	case <-event:
	case <-b.ctx.Done():
		t.Fatalf("waiting for %s: %v; receiver: %s", name, b.ctx.Err(), b.Error())
	}
}

func TestHeyPlayDirectBridgeHandoff(t *testing.T) {
	for _, tc := range []string{"inflight", "idle"} {
		t.Run(tc, func(t *testing.T) {
			var opens atomic.Int32
			var old *localaudio.PCMSink
			writing, resume := make(chan struct{}), make(chan struct{})
			retired := make(chan struct{})
			b := startDirectBridge(t, func(ctx context.Context, rate, ch int, source string) (func([]byte) error, func(), error) {
				sink, err := localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{
					SampleRate: rate, Channels: ch, Source: source, CustomWriter: bridgeOutput{},
				})
				if err != nil {
					return nil, nil, err
				}
				if opens.Add(1) != 1 {
					return sink.WritePCM16LE, sink.Close, nil
				}
				old = sink
				calls := 0
				return func(p []byte) error {
					calls++
					if calls == 2 && tc == "inflight" {
						close(writing)
						select {
						case <-resume:
						case <-t.Context().Done():
							return t.Context().Err()
						}
					}
					return sink.WritePCM16LE(p)
				}, func() { sink.Close(); close(retired) }, nil
			})
			b.frame(t)
			b.wait(t, b.started, "AirPlay 2 start")
			if tc == "inflight" {
				b.frame(t)
				b.wait(t, writing, "in-flight write")
			}
			// Controller.Stop closes only this sink. A replacement stream can
			// already own the same target by the time the old bridge cleans up.
			old.Close()
			if tc == "inflight" {
				close(resume)
			} else {
				b.event(t, "ssncpend")
			}
			b.wait(t, retired, "old sink cleanup")

			// Drain more than the PCM queue depth. Stale PCM must not steal
			// the device back, nor may a stale EndAirPlay stop the new owner.
			for range 8 {
				b.frame(t)
			}
			if !b.Alive() || b.ctx.Err() != nil || opens.Load() != 1 || b.ends.Load() != 0 {
				t.Fatalf("handoff: receiver=%q opens=%d stale ends=%d", b.Error(), opens.Load(), b.ends.Load())
			}

			b.event(t, "ssncpbeg")
			// UDP metadata and PCM are independent producer queues.
			for opens.Load() == 1 {
				b.frame(t)
			}
			b.wait(t, b.started, "next AirPlay 2 session")
			b.event(t, "ssncpend")
			b.wait(t, b.stopped, "normal EndAirPlay")
			if !b.Alive() || opens.Load() != 2 || b.ends.Load() != 1 {
				t.Fatalf("reconnect: receiver=%q opens=%d ends=%d", b.Error(), opens.Load(), b.ends.Load())
			}
		})
	}
}

func TestHeyPlayDirectBridgeBackendFailure(t *testing.T) {
	for _, failure := range []error{io.ErrClosedPipe, errors.New("mock ALSA failure")} {
		t.Run(failure.Error(), func(t *testing.T) {
			b := startDirectBridge(t, func(ctx context.Context, rate, ch int, source string) (func([]byte) error, func(), error) {
				sink, err := localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{CustomWriter: bridgeOutput{failure}})
				if err != nil {
					return nil, nil, err
				}
				return sink.WritePCM16LE, sink.Close, nil
			})
			b.frame(t)
			select {
			case <-b.done:
			case <-time.After(2 * time.Second):
				t.Fatal("real output failure did not stop receiver")
			}
			if b.Alive() || !strings.Contains(b.Error(), failure.Error()) {
				t.Fatalf("expected backend error %v, got %q", failure, b.Error())
			}
		})
	}
}

func TestGroupTimingOnlyWhenEnabled(t *testing.T) {
	raw := configuration("Test", "eth0", 17002, 12345)
	for _, ms := range []int{-1, 0, 782, 9999} {
		if groupTiming(raw, ms) != raw {
			t.Fatal("invalid offset changed backend")
		}
	}
	if !strings.Contains(groupTiming(raw, 417), "audio_backend_latency_offset_in_seconds = -0.417;") {
		t.Fatal("missing compensation")
	}
}

func TestGroupPauseFlushReopen(t *testing.T) {
	opened, closed, prepared := make(chan struct{}, 4), make(chan struct{}, 4), make(chan struct{}, 1)
	bridge := startDirectBridge(t, func(ctx context.Context, rate, ch int, source string) (func([]byte) error, func(), error) {
		opened <- struct{}{}
		return func([]byte) error { return nil }, func() { closed <- struct{}{} }, nil
	}, func(o *Options) { o.AdvanceMS = 417; o.PrepareGroup = func(context.Context) { prepared <- struct{}{} } })
	bridge.event(t, "ssncpbeg")
	bridge.wait(t, prepared, "preflight")
	for _, e := range []string{"ssncpaus", "ssncpfls", "ssncpend"} {
		bridge.frame(t)
		bridge.wait(t, opened, "fresh session")
		bridge.event(t, e)
		bridge.wait(t, closed, e)
	}
}
