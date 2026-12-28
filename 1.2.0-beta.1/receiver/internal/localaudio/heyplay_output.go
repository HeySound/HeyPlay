package localaudio

import (
	"io"
	"sync/atomic"
)

// BindOutputVolume is called once on a newly opened final sink, before its
// first write. Sender gain has already been applied by the input sink.
func (s *PCMSink) BindOutputVolume(level *atomic.Int32) { s.volume = level }

// SetOutput is called only during construction, before serving requests.
func (c *Controller) SetOutput(open func(SinkOptions) (io.WriteCloser, error)) { c.customSink = open }

// Cancel a device subprocess before waiting for its write mutex.
func (s *PCMSink) AbortDevice() { s.cancel() }
