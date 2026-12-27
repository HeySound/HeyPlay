package pairing

import (
	"encoding/hex"
	"sync"
	"testing"
	"time"
)

const phone = "02:00:00:00:00:01"
const other = "02:00:00:00:00:02"

func check(t *testing.T, got, want error) {
	t.Helper()
	if got != want {
		t.Fatalf("got error %v, want %v", got, want)
	}
}

func request(t *testing.T, w *Window) string {
	t.Helper()
	id, err := w.Request(phone)
	check(t, err, nil)
	raw, err := hex.DecodeString(id)
	if err != nil || len(raw) != 16 {
		t.Fatalf("invalid opaque request ID %q", id)
	}
	return id
}

func TestModesAndDeadlines(t *testing.T) {
	for mode, minutes := range map[Mode]int{Default: 2, TwoMinutes: 2, ThreeMinutes: 3, FiveMinutes: 5} {
		t.Run(string(mode), func(t *testing.T) {
			now := time.Unix(100, 0)
			w := New(func() time.Time { return now })
			check(t, w.Open(mode), nil)
			end := now.Add(time.Duration(minutes) * time.Minute)
			if got := w.State(); got != (State{Open: true, Until: end}) {
				t.Fatalf("wrong initial state %+v", got)
			}
			now = end.Add(-5 * time.Second)
			id := request(t, w)
			if !w.State().RequestUntil.Equal(end) {
				t.Fatal("request was not capped at window deadline")
			}
			check(t, w.Decide(id, true), nil)
			now = end
			check(t, w.Finish(id, true), ErrRequest)
			if w.State() != (State{}) {
				t.Fatal("expired window retained state")
			}
		})
	}
}

func TestInvalidRequests(t *testing.T) {
	w := New(nil)
	check(t, w.Open("forever"), ErrMode)
	_, err := w.Request(phone)
	check(t, err, ErrClosed)
	check(t, w.Open(Default), nil)
	initial := w.State()
	for _, address := range []string{
		"", "device", "00:00:00:00:00:00", "ff:FF:ff:FF:ff:FF",
		"zz:ab:cd:ef:00:00", "02-00-00-00-00-01", "02:00:00:00:00:01:00:00",
	} {
		id, err := w.Request(address)
		check(t, err, ErrDevice)
		if id != "" || w.State() != initial {
			t.Fatal("invalid request mutated state")
		}
	}
	for _, id := range []string{"", "unknown"} {
		check(t, w.Decide(id, true), ErrRequest)
		check(t, w.Finish(id, true), ErrRequest)
	}
}

func TestTimedPairingRequiresDecisionAndSuccess(t *testing.T) {
	w := New(nil)
	check(t, w.Open(Default), nil)
	initial := w.State()
	id := request(t, w)
	pending := w.State()
	check(t, w.Open(Continuous), ErrBusy)
	for _, addr := range []string{phone, other} {
		_, err := w.Request(addr)
		check(t, err, ErrBusy)
	}
	check(t, w.Decide("", true), ErrRequest)
	check(t, w.Decide("wrong", false), ErrRequest)
	check(t, w.Finish(id, true), ErrRequest)
	if w.State() != pending {
		t.Fatal("unrelated action displaced the pending request")
	}
	check(t, w.Decide(id, false), nil)
	if w.State() != initial {
		t.Fatal("rejection changed the window")
	}

	retry := request(t, w)
	check(t, w.Decide(id, true), ErrRequest)
	check(t, w.Decide(retry, true), nil)
	check(t, w.Decide(retry, true), ErrRequest)
	check(t, w.Finish(id, true), ErrRequest)
	_, err := w.Request(other)
	check(t, err, ErrBusy)
	if s := w.State(); !s.Open || !s.Confirmed || s.RequestID != retry {
		t.Fatal("approval must await the correct system callback")
	}
	check(t, w.Finish(retry, false), nil)
	if w.State() != initial {
		t.Fatal("system failure changed the window")
	}

	last := request(t, w)
	check(t, w.Decide(last, true), nil)
	check(t, w.Finish(retry, true), ErrRequest)
	check(t, w.Finish(last, true), nil)
	check(t, w.Finish(last, true), ErrRequest)
	if w.State() != (State{}) {
		t.Fatal("successful timed pairing left discovery open")
	}
}

func TestContinuousAndRequestExpiry(t *testing.T) {
	now := time.Unix(100, 0)
	w := New(func() time.Time { return now })
	check(t, w.Open(Continuous), nil)
	now = now.Add(24 * time.Hour)
	initial := State{Open: true, Continuous: true}
	if w.State() != initial {
		t.Fatal("continuous discovery expired")
	}
	id := request(t, w)
	if w.State().RequestUntil != now.Add(30*time.Second) {
		t.Fatal("unexpected request deadline")
	}
	now = now.Add(30 * time.Second)
	check(t, w.Decide(id, true), ErrRequest)
	id = request(t, w)
	now = now.Add(29 * time.Second)
	check(t, w.Decide(id, true), nil)
	now = now.Add(time.Second)
	check(t, w.Finish(id, true), ErrRequest)
	if w.State() != initial {
		t.Fatal("expired request leaked into continuous discovery")
	}
	for _, addr := range []string{phone, other} {
		id, err := w.Request(addr)
		check(t, err, nil)
		check(t, w.Finish(id, true), ErrRequest)
		check(t, w.Decide(id, true), nil)
		check(t, w.Finish(id, true), nil)
		if w.State() != initial {
			t.Fatal("continuous window must await a fresh decision")
		}
	}
}

func TestCloseRevokesAndResets(t *testing.T) {
	for _, approved := range []bool{false, true} {
		now := time.Unix(100, 0)
		w := New(func() time.Time { return now })
		check(t, w.Open(Continuous), nil)
		id := request(t, w)
		if approved {
			check(t, w.Decide(id, true), nil)
		}
		w.Close()
		w.Close()
		if w.State() != (State{}) {
			t.Fatal("close left state behind")
		}
		check(t, w.Open(Default), nil)
		if w.State() != (State{Open: true, Until: now.Add(2 * time.Minute)}) {
			t.Fatal("continuous mode persisted")
		}
		next := request(t, w)
		check(t, w.Decide(id, true), ErrRequest)
		check(t, w.Decide(next, true), nil)
		check(t, w.Finish(id, true), ErrRequest)
		check(t, w.Finish(next, true), nil)
	}
}

func TestReconnect(t *testing.T) {
	if !AllowReconnect(true, true) || AllowReconnect(false, true) ||
		AllowReconnect(true, false) || AllowReconnect(false, false) {
		t.Fatal("reconnection requires both pairing and authorization")
	}
}

func TestConcurrentRequests(t *testing.T) {
	w := New(nil)
	check(t, w.Open(Continuous), nil)
	const clients = 32
	var wg sync.WaitGroup
	ids := make(chan string, clients)
	for range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := w.Request(phone)
			switch err {
			case nil:
				ids <- id
			case ErrBusy:
			default:
				t.Errorf("unexpected request error %v", err)
			}
			_ = w.State()
		}()
	}
	wg.Wait()
	if len(ids) != 1 || <-ids != w.State().RequestID {
		t.Fatal("expected exactly one active request")
	}
}
