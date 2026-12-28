package localaudio

import (
	"context"
	"io"
	"sync/atomic"
	"time"
)

// BindOutputVolume is called once on a newly opened final sink, before its
// first write. Sender gain has already been applied by the input sink.
func (s *PCMSink) BindOutputVolume(level *atomic.Int32) { s.volume = level }

// SetOutput is called only during construction, before serving requests.
func (c *Controller) SetOutput(open func(SinkOptions) (io.WriteCloser, error)) { c.customSink = open }

// Cancel a device subprocess before waiting for its write mutex.
func (s *PCMSink) AbortDevice() { s.cancel() }

// The DLNA decoder can produce an entire track faster than real time.
// Limit its lead after seeking, before writing into the shared device pipe.
// Direct AirPlay and MiPlay inputs have their own clocks.
type dlnaPacer struct{ until time.Time }

const dlnaLead = 200 * time.Millisecond

func (p *dlnaPacer) wait(ctx context.Context, bytes int) error {
	now := time.Now()
	if p.until.Before(now) {
		// Do not replay missed time as a burst after pause or network stalls.
		p.until = now
	}
	// The decoder writes complete 44.1 kHz, stereo, signed 16-bit frames.
	p.until = p.until.Add(time.Duration(bytes/4) * time.Second / 44100)
	if delay := p.until.Sub(now) - dlnaLead; delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
		case <-timer.C:
		}
	}
	return ctx.Err()
}
