// Package output arbitrates a single, already-open PCM device. Producers
// supply 44.1 kHz stereo signed 16-bit little-endian audio. Each physical
// endpoint gets its own Port, regardless of the number of protocols.
package output

import (
	"context"
	"errors"
	"io"
	"sync"
)

const FrameBytes = 4

var ErrFrame = errors.New("incomplete stereo PCM frame")

// WritePCM must respect cancellation, return the accepted byte count, and
// not retain b. Acceptance by a writer does not imply audible playback.
type WritePCM func(ctx context.Context, b []byte) (int, error)

type Port struct {
	write           WritePCM
	slot            chan struct{}
	mu              sync.Mutex
	active, pending *Input
}

// Input is the identity of one session. Closing it can never stop another
// session. Use Done to stop a decoder once it has been superseded.
type Input struct {
	port   *Port
	ctx    context.Context
	cancel context.CancelFunc
}

func New(write WritePCM) *Port {
	if write == nil {
		panic("nil PCM writer")
	}
	return &Port{write: write, slot: make(chan struct{}, 1)}
}

// Begin reserves the next handoff. A slow preparation cannot displace a
// newer request. Audio from the current owner continues until commit.
func (p *Port) Begin(parent context.Context) *Input {
	return p.begin(parent, false)
}

// TryContinue reserves automatic playback only while nobody else is waiting
// or playing. Recheck under the same lock as Begin, even after an idle poll.
func (p *Port) TryContinue(parent context.Context) *Input {
	return p.begin(parent, true)
}

func (p *Port) busyLocked() bool {
	return p.active != nil && p.active.ctx.Err() == nil || p.pending != nil && p.pending.ctx.Err() == nil
}

func (p *Port) Busy() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.busyLocked()
}

func (p *Port) begin(parent context.Context, automatic bool) *Input {
	ctx, cancel := context.WithCancel(parent)
	s := &Input{port: p, ctx: ctx, cancel: cancel}
	p.mu.Lock()
	defer p.mu.Unlock()
	if ctx.Err() != nil || automatic && p.busyLocked() {
		cancel()
		return s
	}
	if p.pending != nil {
		p.pending.cancel()
	}
	p.pending = s
	return s
}

// Context propagates revocation to the decoder, including during a pause.
func (s *Input) Context() context.Context { return s.ctx }

func (s *Input) Done() <-chan struct{} { return s.ctx.Done() }

// Close revokes just this input. The owner of the physical device is
// responsible for draining or closing it when shutting down the port.
func (s *Input) Close() error {
	p := s.port
	p.mu.Lock()
	defer p.mu.Unlock()
	s.detach()
	return nil
}

// detach is called under the state lock. Cancellation also interrupts a
// waiting write without waiting for the device or the serialization slot.
func (s *Input) detach() {
	if s.port.active == s {
		s.port.active = nil
	}
	if s.port.pending == s {
		s.port.pending = nil
	}
	s.cancel()
}

// Reset cancels both streams, for example when the selected DAC disappears.
// A future Begin can reuse the port once its device is ready again.
func (p *Port) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.active != nil {
		p.active.detach()
	}
	if p.pending != nil {
		p.pending.detach()
	}
}

// Write serializes whole blocks. A short or failed first write invalidates
// the candidate and keeps the previous owner. Already accepted device bytes
// cannot be recalled. An old in-flight write finishes before any new one.
func (s *Input) Write(b []byte) (int, error) {
	if s.ctx.Err() != nil {
		return 0, io.ErrClosedPipe
	}
	if len(b) == 0 {
		return 0, nil
	}
	if len(b)%FrameBytes != 0 {
		return 0, ErrFrame
	}
	p := s.port
	select {
	case p.slot <- struct{}{}:
	case <-s.ctx.Done():
		return 0, io.ErrClosedPipe
	}
	defer func() { <-p.slot }()
	if s.ctx.Err() != nil {
		return 0, io.ErrClosedPipe
	}
	n, err := p.write(s.ctx, b)
	if err == nil && n != len(b) {
		err = io.ErrShortWrite
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil {
		s.detach()
		return n, err
	}
	if s.ctx.Err() != nil {
		s.detach()
		return n, io.ErrClosedPipe
	}
	if p.pending == s {
		if p.active != nil {
			p.active.detach()
		}
		p.active, p.pending = s, nil
	}
	return n, nil
}
