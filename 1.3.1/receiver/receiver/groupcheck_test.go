package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
)

type probeWriter struct {
	write func([]byte) (int, error)
	close func() error
}

func (w probeWriter) Write(p []byte) (int, error) { return w.write(p) }
func (w probeWriter) Close() error                { return w.close() }

func assertProbeReleased(t *testing.T, buses ...*audioBus) {
	t.Helper()
	for _, b := range buses {
		if b.probe.Load() != nil || !b.mu.TryLock() {
			t.Fatal("probe left a device reserved")
		}
		b.mu.Unlock()
	}
}

// Each phase blocks until all devices reach it. Sequentially probing the
// endpoints, or flushing before the final write, must fail this test.
func TestGroupCheckParallelStages(t *testing.T) {
	for _, n := range []int{2, 3} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			phase := make(chan int, n)
			gates := []chan struct{}{make(chan struct{}), make(chan struct{}), make(chan struct{})}
			buses := make([]*audioBus, n)
			for i := range buses {
				buses[i] = newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) {
					join := func(step int) error {
						phase <- step
						select {
						case <-gates[step]:
							return nil
						case <-c.Done():
							return c.Err()
						}
					}
					if err := join(0); err != nil {
						return nil, err
					}
					return localaudio.OpenPCMSink(c, localaudio.SinkOptions{CustomWriter: probeWriter{
						write: func(p []byte) (int, error) {
							if !bytes.Equal(p, make([]byte, 26460)) {
								t.Errorf("expected 150ms of silence, got %d bytes", len(p))
							}
							return len(p), join(1)
						},
						close: func() error { return join(2) },
					}})
				})
				t.Cleanup(buses[i].close)
				buses[i].lastError = true
			}
			done := make(chan string, 1)
			go func() { done <- checkOutputs(ctx, buses) }()
			for step, gate := range gates {
				for range n {
					select {
					case observed := <-phase:
						if observed != step {
							t.Fatalf("stage %d ahead of %d", observed, step)
						}
					case <-ctx.Done():
						t.Fatalf("stage %d did not overlap", step)
					}
				}
				close(gate)
			}
			if got := <-done; !strings.Contains(got, fmt.Sprintf("%d 路并发静音写入通过", n)) {
				t.Fatal(got)
			}
			assertProbeReleased(t, buses...)
			for _, b := range buses {
				if b.lastError || b.received != "" || b.active() != "" || b.checkedAt.IsZero() {
					t.Fatal("probe changed playback state")
				}
			}
			if !strings.Contains(checkOutputs(ctx, buses), "稍后再试") {
				t.Fatal("missing per-device rate limit")
			}
		})
	}
}

func TestGroupCheckBusy(t *testing.T) {
	ctx := t.Context()
	var opens atomic.Int32
	open := func(c context.Context) (*localaudio.PCMSink, error) {
		opens.Add(1)
		return localaudio.OpenPCMSink(c, localaudio.SinkOptions{CustomWriter: new(sampleWriter)})
	}
	first, second := newBus(ctx, open), newBus(ctx, open)
	defer first.close()
	defer second.close()
	active := second.begin(ctx, "DLNA")
	defer active.Close()
	if _, err := active.Write([]byte{5, 0, 5, 0}); err != nil {
		t.Fatal(err)
	}
	for _, group := range [][]*audioBus{{first, second}, {first, first}, {second, first}} {
		if got := checkOutputs(ctx, group); got != checkBusy {
			t.Fatal(got)
		}
		assertProbeReleased(t, first, second)
	}
	if opens.Load() != 1 || !first.checkedAt.IsZero() || second.active() != "DLNA" {
		t.Fatal("busy group opened a device or interrupted a cast")
	}
}

func TestGroupCheckPartialFailure(t *testing.T) {
	ctx := t.Context()
	out := new(sampleWriter)
	good := newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) {
		return localaudio.OpenPCMSink(c, localaudio.SinkOptions{CustomWriter: out})
	})
	bad := newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) { return nil, errors.New("private reason") })
	closed := false
	broken := newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) {
		return localaudio.OpenPCMSink(c, localaudio.SinkOptions{CustomWriter: probeWriter{
			write: func([]byte) (int, error) { return 0, errors.New("private write") },
			close: func() error { closed = true; return nil },
		}})
	})
	buses := []*audioBus{good, bad, broken}
	for _, b := range buses {
		defer b.close()
		b.lastError = true
	}
	got := checkOutputs(ctx, buses)
	assertProbeReleased(t, buses...)
	if !strings.Contains(got, "1/3 路通过") || !strings.Contains(got, "第 2 路启动") || !strings.Contains(got, "第 3 路写入") || strings.Contains(got, "private") || strings.Contains(got, "静音写入通过") {
		t.Fatal(got)
	}
	if !closed || out.Len() != 26460 || good.lastError || !bad.lastError || !broken.lastError {
		t.Fatal("failed output leaked or cleared another output's error")
	}
}

func TestGroupCheckLiveTakeover(t *testing.T) {
	ctx := t.Context()
	entered := make(chan struct{}, 2)
	out := new(sampleWriter)
	buses := make([]*audioBus, 2)
	for i := range buses {
		var calls atomic.Int32
		buses[i] = newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) {
			if calls.Add(1) == 1 {
				entered <- struct{}{}
				<-c.Done()
				return nil, c.Err()
			}
			return localaudio.OpenPCMSink(c, localaudio.SinkOptions{CustomWriter: out})
		})
		t.Cleanup(buses[i].close)
	}
	done := make(chan string, 1)
	go func() { done <- checkOutputs(ctx, buses) }()
	for range buses {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("both players did not enter")
		}
	}
	if got := checkOutputs(ctx, []*audioBus{buses[1], buses[0]}); got != checkBusy {
		t.Fatal(got)
	}
	cast := buses[1].begin(ctx, "AirPlay")
	defer cast.Close()
	if _, err := cast.Write([]byte{1, 0, 2, 0}); err != nil {
		t.Fatal(err)
	}
	if got := <-done; got != checkBusy || buses[1].active() != "AirPlay" || buses[0].active() != "" || out.Len() != 4 {
		t.Fatal(got)
	}
	assertProbeReleased(t, buses...)
}

func TestGroupCheckTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()
	b := newBus(t.Context(), func(c context.Context) (*localaudio.PCMSink, error) {
		<-c.Done()
		return nil, c.Err()
	})
	defer b.close()
	if got := b.checkOutput(ctx); !strings.Contains(got, "启动播放组件超时") {
		t.Fatal(got)
	}
	assertProbeReleased(t, b)
}
