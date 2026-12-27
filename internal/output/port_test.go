package output

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func frame(id byte) []byte { return []byte{id, 0, id, 0} }

func write(t *testing.T, s *Input, id byte, want error) {
	t.Helper()
	n, err := s.Write(frame(id))
	if !errors.Is(err, want) || (err == nil && n != FrameBytes) {
		t.Fatalf("accepted %d bytes, err %v, want %v", n, err, want)
	}
}

func TestHandoffWithLateStop(t *testing.T) {
	var pcm bytes.Buffer
	p := New(func(_ context.Context, b []byte) (int, error) { return pcm.Write(b) })
	defer p.Reset()
	a := p.Begin(context.Background())
	write(t, a, 1, nil)
	obsolete := p.Begin(context.Background())
	next := p.Begin(context.Background())
	write(t, obsolete, 2, io.ErrClosedPipe)
	if _, err := next.Write([]byte{3}); err != ErrFrame {
		t.Fatal(err)
	}
	if n, err := next.Write(nil); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	write(t, a, 1, nil)
	write(t, next, 3, nil)
	write(t, a, 1, io.ErrClosedPipe)
	a.Close()
	obsolete.Close()
	write(t, next, 3, nil)
	if want := bytes.Join([][]byte{frame(1), frame(1), frame(3), frame(3)}, nil); !bytes.Equal(pcm.Bytes(), want) {
		t.Fatalf("output %v", pcm.Bytes())
	}
}

func TestStartupFailureDoesNotStopOwner(t *testing.T) {
	failed := errors.New("device write failed")
	p := New(func(_ context.Context, b []byte) (int, error) {
		switch b[0] {
		case 2:
			return 0, failed
		case 3:
			return 2, nil
		}
		return len(b), nil
	})
	defer p.Reset()
	ctx := context.Background()
	a := p.Begin(ctx)
	write(t, a, 1, nil)
	write(t, p.Begin(ctx), 2, failed)
	write(t, p.Begin(ctx), 3, io.ErrShortWrite)
	canceled, cancel := context.WithCancel(ctx)
	s := p.Begin(canceled)
	cancel()
	write(t, s, 4, io.ErrClosedPipe)
	write(t, a, 1, nil)
}

func TestUnplugInterruptsBlockedIOAndWaitingInput(t *testing.T) {
	started := make(chan struct{})
	p := New(func(ctx context.Context, b []byte) (int, error) {
		if b[0] == 1 {
			close(started)
			<-ctx.Done()
			return 0, ctx.Err()
		}
		return len(b), nil
	})
	defer p.Reset()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	a := p.Begin(ctx)
	done := make(chan error, 2)
	go func() { _, err := a.Write(frame(1)); done <- err }()
	<-started
	b := p.Begin(ctx)
	go func() { _, err := b.Write(frame(2)); done <- err }()
	p.Reset()
	for i := 0; i < 2; i++ {
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal("reset left a writer blocked")
		}
	}
	write(t, p.Begin(ctx), 3, nil)
}

func TestPerDeviceOwnership(t *testing.T) {
	var busy atomic.Bool
	var overlap atomic.Bool
	p := New(func(_ context.Context, b []byte) (int, error) {
		if !busy.CompareAndSwap(false, true) {
			overlap.Store(true)
		}
		defer busy.Store(false)
		return len(b), nil
	})
	defer p.Reset()
	q := New(func(_ context.Context, b []byte) (int, error) { return len(b), nil })
	defer q.Reset()
	ctx := context.Background()
	other := q.Begin(ctx)
	write(t, other, 1, nil)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := p.Begin(ctx)
			defer s.Close()
			_, err := s.Write(frame(2))
			if err != nil && !errors.Is(err, io.ErrClosedPipe) {
				t.Errorf("write failed: %v", err)
			}
		}()
	}
	wg.Wait()
	if overlap.Load() {
		t.Fatal("two concurrent writes to one device")
	}
	p.Reset()
	write(t, other, 1, nil)
}
