package localaudio

import (
	"bytes"
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestHeyPlayPlayFrom(t *testing.T) {
	// Mark only the first half of the 100 ms WAV. An accurate 50 ms seek
	// must return exactly 2,205 silent frames without any of that prefix.
	wav := fixtureWAV()
	const half = 2205 * 4
	for i := 44; i < 44+half; i++ {
		wav[i] = 0x21
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		if r.URL.Path == "/stream.wav" {
			_, _ = w.Write(wav)
			return
		}
		http.ServeContent(w, r, "track.wav", time.Time{}, bytes.NewReader(wav))
	}))
	defer srv.Close()

	for _, tc := range []struct {
		name, path string
		position   float64
		wantBytes  int64
		wantPrefix bool
	}{
		{"zero", "/track.wav", 0, 2 * half, true},
		{"fraction", "/track.wav", 0.05, half, false},
		{"no_range", "/stream.wav", 0.05, half, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, w := decoderTest(t)
			if err := c.PlayFrom(t.Context(), card(), srv.URL+tc.path, tc.position); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(3 * time.Second)
			for !w.closed.Load() && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			if !w.closed.Load() || w.bytes.Load() != tc.wantBytes || w.nonzero.Load() != tc.wantPrefix {
				t.Fatalf("closed=%v bytes=%d prefix=%v, want %d bytes and prefix=%v", w.closed.Load(), w.bytes.Load(), w.nonzero.Load(), tc.wantBytes, tc.wantPrefix)
			}
		})
	}
}

func TestHeyPlayPlayFromInvalid(t *testing.T) {
	c := NewController(func() string {
		t.Fatal("invalid position reached decoder setup")
		return ""
	}, nil, nil, nil, nil)
	for _, v := range []float64{-0.1, math.NaN(), math.Inf(-1), math.Inf(1), math.MaxFloat64} {
		if err := c.PlayFrom(t.Context(), card(), "unused", v); err == nil {
			t.Errorf("accepted invalid position %v", v)
		}
	}
}

func TestHeyPlayPlayFromPastEnd(t *testing.T) {
	c, _ := decoderTest(t)
	old, cleanup, err := c.OpenDirectPCM(t.Context(), card(), 44100, 2, "airplay", false)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "track.wav", time.Time{}, bytes.NewReader(fixtureWAV()))
	}))
	defer srv.Close()
	if err := c.PlayFrom(t.Context(), card(), srv.URL+"/track.wav", 1); err == nil {
		t.Fatal("seek past EOF succeeded")
	}
	if err := old.WritePCM16LE(make([]byte, 4)); err != nil {
		t.Fatalf("previous output lost on failed seek: %v", err)
	}
}

func TestHeyPlayPlayFromPacing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var p dlnaPacer
		const chunk = 441 * 4 // 10 ms
		start := time.Now()
		for range 100 {
			if err := p.wait(t.Context(), chunk); err != nil {
				t.Fatal(err)
			}
		}
		if elapsed := time.Since(start); elapsed != time.Second-dlnaLead {
			t.Fatalf("one second decoded in %s", elapsed)
		}
		time.Sleep(3 * time.Second)
		resumed := time.Now()
		for range 21 {
			if err := p.wait(t.Context(), chunk); err != nil {
				t.Fatal(err)
			}
		}
		if elapsed := time.Since(resumed); elapsed != 10*time.Millisecond {
			t.Fatalf("burst after resume: %s", elapsed)
		}
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(time.Millisecond, cancel)
		if err := p.wait(ctx, chunk); err != context.Canceled {
			t.Fatalf("handoff: %v", err)
		}
		if time.Since(resumed) != 11*time.Millisecond {
			t.Fatal("handoff waited on output clock")
		}
	})
}
