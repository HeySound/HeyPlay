package main

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
	"github.com/BearHero520/miair-plus/internal/output"
)

// All inputs share one stream to the selected endpoint. The hardware handle
// is lazy and drains after idle, so merely advertising never occupies ALSA.
type audioBus struct {
	ctx        context.Context
	port       *output.Port
	mu         sync.Mutex
	source     *stream
	sink       *localaudio.PCMSink
	idle       *time.Timer
	generation uint64
	lastError  bool
	naturalEnd bool
	open       func(context.Context) (*localaudio.PCMSink, error)
}
type stream struct {
	bus   *audioBus
	name  string
	input *output.Input
}
type sessionKey struct{}

func newBus(ctx context.Context, open func(context.Context) (*localaudio.PCMSink, error)) *audioBus {
	b := &audioBus{ctx: ctx, open: open}
	b.port = output.New(b.write)
	return b
}
func (b *audioBus) begin(ctx context.Context, name string) *stream {
	s := &stream{bus: b, name: name}
	s.input = b.port.Begin(context.WithValue(ctx, sessionKey{}, s))
	return s
}
func (s *stream) Done() <-chan struct{} { return s.input.Done() }
func (s *stream) MarkEOF() {
	b := s.bus
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.source == s && !b.lastError {
		b.naturalEnd = true
	}
}
func (b *audioBus) endedNormally() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.naturalEnd && !b.lastError
}
func (s *stream) Write(buf []byte) (int, error) { return s.input.Write(buf) }
func (s *stream) Close() error                  { return s.input.Close() }
func (b *audioBus) active() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.lastError {
		return "声卡写入失败，请检查设备占用或重新连接"
	}
	if b.source == nil {
		return ""
	}
	select {
	case <-b.source.input.Done():
		return ""
	default:
		return b.source.name
	}
}
func (b *audioBus) write(ctx context.Context, buf []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ctx.Err() != nil || b.ctx.Err() != nil {
		return 0, io.ErrClosedPipe
	}
	b.generation++
	gen := b.generation
	if b.idle != nil {
		b.idle.Stop()
	}
	if b.sink == nil {
		sink, err := b.open(b.ctx)
		if err != nil {
			b.lastError = true
			return 0, err
		}
		b.sink = sink
	}
	// A blocked subprocess must not hold a writer on unplug or shutdown.
	sink := b.sink
	cancelWrite := context.AfterFunc(ctx, func() { sink.AbortDevice() })
	watchdog := time.AfterFunc(3*time.Second, func() { sink.AbortDevice() })
	err := sink.WritePCM16LE(buf)
	timerOK, contextOK := watchdog.Stop(), cancelWrite()
	if !timerOK || !contextOK || err != nil {
		sink.AbortDevice()
		sink.Close()
		b.sink = nil
		b.lastError = ctx.Err() == nil
		if err == nil {
			err = io.ErrClosedPipe
		}
		return 0, err
	}
	b.naturalEnd = false
	b.source = ctx.Value(sessionKey{}).(*stream)
	b.lastError = false
	b.idle = time.AfterFunc(2*time.Second, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.generation == gen && b.sink != nil {
			s := b.sink
			// Allow the tail to drain, with an upper bound for a stuck ALSA driver.
			abort := time.AfterFunc(time.Second, func() { s.AbortDevice() })
			b.lastError = s.Flush() != nil
			abort.Stop()
			b.source = nil
			b.sink = nil
		}
	})
	return len(buf), nil
}
func (b *audioBus) close() {
	b.port.Reset()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.generation++
	if b.idle != nil {
		b.idle.Stop()
	}
	if b.sink != nil {
		b.sink.AbortDevice()
		b.sink.Close()
		b.sink = nil
	}
	b.source = nil
}

// MiPlay's upstream callback interface uses AirPlay names. Each adapter owns
// only its gain and PCM session; EndAirPlay must never issue a global Stop.
type inputTarget struct {
	bus   *audioBus
	label string
	gain  atomic.Int32
}

func targetFor(b *audioBus, label string) *inputTarget {
	t := &inputTarget{bus: b, label: label}
	t.gain.Store(initialVolume)
	return t
}
func (t *inputTarget) StartAirPlay(ctx context.Context, _, _ string) error { return ctx.Err() }
func (t *inputTarget) EndAirPlay(context.Context)                          {}
func (t *inputTarget) Metadata(string, string)                             {}
func (t *inputTarget) SetVolume(_ context.Context, v int) error {
	t.gain.Store(int32(min(limit, max(v, 0))))
	return nil
}
func (t *inputTarget) open(ctx context.Context, rate, ch int, source string) (func([]byte) error, func(), error) {
	if rate != 44100 || ch != 2 {
		return nil, nil, errors.New("expected stereo 44.1 kHz PCM")
	}
	out := t.bus.begin(ctx, t.label)
	sink, err := localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{
		Source: source, SampleRate: rate, Channels: ch, Volume: &t.gain, CustomWriter: out,
	})
	if err != nil {
		out.Close()
		return nil, nil, err
	}
	return sink.WritePCM16LE, sink.Close, nil
}
