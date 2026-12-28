package main

import (
	"context"
	"github.com/BearHero520/miair-plus/internal/config"
	"github.com/BearHero520/miair-plus/internal/dlna"
	"github.com/BearHero520/miair-plus/internal/media"
	"testing"
	"testing/fstest"

	"github.com/BearHero520/miair-plus/internal/localaudio"
)

func switchBus(t *testing.T) *audioBus {
	b := newBus(t.Context(), func(ctx context.Context) (*localaudio.PCMSink, error) {
		return localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{SampleRate: 44100, Channels: 2, CustomWriter: new(sampleWriter)})
	})
	t.Cleanup(b.close)
	return b
}

// Reproduce the gap between decoder exit and the DLNA state poll. A phone
// connecting during that gap has priority over automatic queue advancement.
func TestHandoffQueueCannotPassPendingPhone(t *testing.T) {
	b := switchBus(t)
	old := b.begin(t.Context(), "DLNA")
	if _, err := old.Write([]byte{1, 2, 3, 4}); err != nil {
		t.Fatal(err)
	}
	old.MarkEOF()
	old.Close()
	if !b.endedNormally() {
		t.Fatal("missing natural end")
	}
	phone := b.begin(t.Context(), "AirPlay 2")
	defer phone.Close()
	if b.endedNormally() {
		t.Fatal("old queue can cancel an incoming phone before its first frame")
	}
}

func TestHandoffRevokesDirectBridge(t *testing.T) {
	for _, name := range []string{"AirPlay 2", "小米妙播", "经典 AirPlay"} {
		t.Run(name, func(t *testing.T) {
			b := switchBus(t)
			var old context.Context
			ctx := localaudio.ObservePCMSink(t.Context(), func(c context.Context) { old = c })
			write, stop, err := targetFor(b, name).open(ctx, 44100, 2, "test")
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			frame := []byte{40, 1, 2, 3}
			if err = write(frame); err != nil {
				t.Fatal(err)
			}
			next := b.begin(t.Context(), "DLNA")
			defer next.Close()
			if old == nil || old.Err() != nil || b.active() != name {
				t.Fatal("premature revocation")
			}
			if _, err = next.Write(frame); err != nil {
				t.Fatal(err)
			}
			if old.Err() == nil {
				t.Fatal("revoked bridge still live after takeover")
			}
			stop()
			if _, err = next.Write(frame); err != nil || b.active() != "DLNA" {
				t.Fatal("late close killed new session")
			}
		})
	}
}

func TestHandoffQueueRechecksAfterPoll(t *testing.T) {
	b := switchBus(t)
	old := b.begin(t.Context(), "DLNA")
	frame := []byte{1, 2, 3, 4}
	if _, err := old.Write(frame); err != nil {
		t.Fatal(err)
	}
	old.MarkEOF()
	old.Close()
	if !b.endedNormally() {
		t.Fatal("missing natural end")
	}
	phone := b.begin(t.Context(), "小米妙播")
	defer phone.Close()
	if _, err := b.nextDLNA(t.Context()); err == nil {
		t.Fatal("automatic next replaced pending phone")
	}
	if _, err := phone.Write(frame); err != nil {
		t.Fatal(err)
	}
	old.MarkEOF()
	if _, err := b.nextDLNA(t.Context()); err == nil || b.active() != "小米妙播" {
		t.Fatal("stale EOF replaced new owner")
	}
}

func TestAir2ClockConflict(t *testing.T) {
	for _, tc := range []struct{ local, remote, want string }{
		{"013F", "0000", air2Busy}, {"0140", "0000", air2Busy}, {"2328", "0000", air2Busy}, {"14E9", "013F", ""},
	} {
		table := []byte("  sl local_address rem_address\n 32: 00000000:" + tc.local + " 00000000:" + tc.remote + " 07\n")
		for _, n := range []string{"proc/net/udp", "proc/net/udp6"} {
			m := fstest.MapFS{"proc/net/udp": {Data: nil}, n: {Data: table}}
			if got := clockCheck(m); got != tc.want {
				t.Fatalf("clock preflight %v: %s", tc, got)
			}
		}
	}
	if clockCheck(fstest.MapFS{}) != air2Missing {
		t.Fatal("inaccessible port table")
	}
}

func TestAir2ModePersistence(t *testing.T) {
	cfg := setup{host: "192.0.2.2", device: "hw:Device", auto: true, air: true, classic: true, data: t.TempDir()}
	prefs := preferenceFor(cfg, []choice{{cfg.host, "LAN", true}}, []choice{{cfg.device, "USB", true}})
	p := &panel{cfg: setup{data: cfg.data}}
	if err := persist(p.settingsFile(), prefs); err != nil {
		t.Fatal(err)
	}
	p.load()
	if !p.cfg.classic || !p.cfg.air || !p.pending {
		t.Fatalf("lost mode %v", p.problem)
	}
	if (&stack{}).startAir2(t.Context(), setup{classic: true}) {
		t.Fatal("classic unexpectedly attempted native startup")
	}
}

type queuedController struct {
	dlna.Controller
	plays int
}

func (c *queuedController) Play(context.Context, config.Speaker, string) error    { c.plays++; return nil }
func (*queuedController) Volume(context.Context, config.Speaker, int) error       { return nil }
func (*queuedController) Operation(context.Context, config.Speaker, string) error { return nil }

// Interleave a delayed Next with SetURI in the synchronous change notification.
// The latter reserves a track but has not yet issued Play.
func TestHandoffNextCannotStartUnrequestedTrack(t *testing.T) {
	c := &queuedController{}
	r := dlna.NewRenderer(t.Context(), config.Speaker{DID: "local:test"}, c, media.NewProxy("http://127.0.0.1", "test"), 20)
	defer r.Close()
	if err := r.SetNext("https://fixture.invalid/queued.wav", ""); err != nil {
		t.Fatal(err)
	}
	const other = "https://fixture.invalid/new.wav"
	r.Notify = func() {
		r.Notify = nil
		if err := r.SetURI(other, ""); err != nil {
			t.Fatal(err)
		}
	}
	err := r.Next(t.Context())
	if err == nil || c.plays != 0 || r.Snapshot().URI != other || r.Snapshot().State != "STOPPED" {
		t.Fatalf("stale Next started new track: calls=%d, state=%s", c.plays, r.Snapshot().State)
	}
}
