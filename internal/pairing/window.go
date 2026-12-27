// Package pairing manages a single in-memory window for new Bluetooth pairings.
// The adapter owns discovery, device identity and individual system callbacks.
package pairing

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"sync"
	"time"
)

type Mode string

const (
	Default      Mode = ""
	TwoMinutes   Mode = "2m"
	ThreeMinutes Mode = "3m"
	FiveMinutes  Mode = "5m"
	Continuous   Mode = "continuous"
)

var (
	ErrMode    = errors.New("unsupported pairing mode")
	ErrClosed  = errors.New("pairing window closed")
	ErrBusy    = errors.New("pairing already in progress")
	ErrDevice  = errors.New("invalid Bluetooth device")
	ErrRequest = errors.New("no matching pairing request in this phase")
)

// State is a snapshot. An empty RequestID means there is no active request.
// Continuous windows have a zero Until. The adapter should schedule a check
// at each nonzero deadline to disable discovery or cancel the system request.
type State struct {
	Open, Continuous bool
	Until            time.Time
	RequestID        string
	RequestUntil     time.Time
	Confirmed        bool
}

// Window serializes all transitions and checks both deadlines on every use.
type Window struct {
	mu    sync.Mutex
	now   func() time.Time
	state State
}

// New starts closed. Pass nil for the system clock.
func New(now func() time.Time) *Window {
	if now == nil {
		now = time.Now
	}
	return &Window{now: now}
}

// AllowReconnect is independent of discovery. The running adapter must supply
// both the system pairing status and local authorization for this same device.
func AllowReconnect(paired, authorized bool) bool {
	return paired && authorized
}

func (w *Window) clearRequest() {
	w.state.RequestID = ""
	w.state.RequestUntil = time.Time{}
	w.state.Confirmed = false
}

func (w *Window) expire() time.Time {
	now := w.now()
	s := &w.state
	if s.Open && !s.Continuous && !now.Before(s.Until) {
		w.state = State{}
	} else if s.RequestID != "" && !now.Before(s.RequestUntil) {
		w.clearRequest()
	}
	return now
}

func (w *Window) State() State {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.expire()
	return w.state
}

// Open never extends or replaces a live window. Default always means 2 minutes.
func (w *Window) Open(mode Mode) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.expire()
	if w.state.Open {
		return ErrBusy
	}
	s := State{Open: true}
	switch mode {
	case Default, TwoMinutes:
		s.Until = now.Add(2 * time.Minute)
	case ThreeMinutes:
		s.Until = now.Add(3 * time.Minute)
	case FiveMinutes:
		s.Until = now.Add(5 * time.Minute)
	case Continuous:
		s.Continuous = true
	default:
		return ErrMode
	}
	w.state = s
	return nil
}

// Close revokes even confirmed requests. Call on manual close and service stop.
func (w *Window) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.state = State{}
}

// Request validates a system-provided address without retaining it. The adapter
// must bind the returned random ID to this specific system request and use it
// for its completion callback, including after failures or cancellation.
func (w *Window) Request(address string) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.expire()
	s := &w.state
	if !s.Open {
		return "", ErrClosed
	}
	if s.RequestID != "" {
		return "", ErrBusy
	}
	addr, err := net.ParseMAC(address)
	if err != nil || len(addr) != 6 || len(address) != 17 || address[2] != ':' ||
		address == "00:00:00:00:00:00" || addr.String() == "ff:ff:ff:ff:ff:ff" {
		return "", ErrDevice
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	s.RequestID = hex.EncodeToString(nonce[:])
	s.RequestUntil = now.Add(30 * time.Second)
	if !s.Continuous && s.Until.Before(s.RequestUntil) {
		s.RequestUntil = s.Until
	}
	return s.RequestID, nil
}

// Decide requires an explicit user decision. Approval leaves the original
// deadline in force while waiting for the system's pairing result.
func (w *Window) Decide(id string, allow bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.expire()
	if id == "" || w.state.RequestID != id || w.state.Confirmed {
		return ErrRequest
	}
	if allow {
		w.state.Confirmed = true
	} else {
		w.clearRequest()
	}
	return nil
}

// Finish accepts only the approved request's system callback. A failed attempt
// leaves the window open for a new request with its own confirmation.
func (w *Window) Finish(id string, paired bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.expire()
	if !w.state.Confirmed || w.state.RequestID != id {
		return ErrRequest
	}
	if paired && !w.state.Continuous {
		w.state = State{}
	} else {
		w.clearRequest()
	}
	return nil
}
