package localaudio

import "io"

// SetOutput is called only during construction, before serving requests.
func (c *Controller) SetOutput(open func(SinkOptions) (io.WriteCloser, error)) { c.customSink = open }

// Cancel a device subprocess before waiting for its write mutex.
func (s *PCMSink) AbortDevice() { s.cancel() }
