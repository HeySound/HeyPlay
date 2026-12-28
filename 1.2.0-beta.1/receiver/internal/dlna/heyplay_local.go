package dlna

import (
	"context"
	"time"
)

type queueAdvance struct{}

// AutomaticNext identifies decoder requests made by the queue, never by a
// control point. It is propagated only during startup.
func AutomaticNext(ctx context.Context) bool {
	return ctx != nil && ctx.Value(queueAdvance{}) == true
}

// ObserveLocal reconciles DLNA state with a local decoder, including a lost
// writer while paused. Never send an old Stop to the replacement output.
func (r *Renderer) ObserveLocal(ctx context.Context, finished func() bool) {
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.root.Done():
			return
		case <-tick.C:
		}
		if !r.opMu.TryLock() {
			continue
		}
		r.mu.Lock()
		if r.state == "STOPPED" || r.airplay || r.cancel != nil {
			r.mu.Unlock()
			r.opMu.Unlock()
			continue
		}
		cfg, gen := r.cfg, r.generation
		r.mu.Unlock()
		info, err := r.controller.Status(ctx, cfg)
		r.mu.Lock()
		ended := err == nil && info["status"] == 0 && r.generation == gen && r.root.Err() == nil
		advance := false
		if ended {
			advance = r.state == "PLAYING" && r.nextURI != "" && finished()
			r.invalidateLocked()
			gen = r.generation
			r.state = "STOPPED"
			r.position = 0
			r.started = time.Time{}
			if advance {
				r.uri, r.metadata = r.nextURI, r.nextMeta
				r.nextURI, r.nextMeta = "", ""
				r.title, r.artist, r.duration = parseMetadata(r.metadata)
				r.lastError = ""
			}
		}
		r.mu.Unlock()
		r.opMu.Unlock()
		if ended {
			r.changed()
		}
		if advance {
			_ = r.playAt(context.WithValue(ctx, queueAdvance{}, true), gen)
		}
	}
}
