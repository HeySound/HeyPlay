package airplay2

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// The native helper emits S16_BE. Split two stereo frames into deliberately
// unaligned pipe writes, and verify that the direct output receives S16_LE.
func TestHeyPlayAir2SplitFrames(t *testing.T) {
	got := make(chan []byte, 8)
	b := startDirectBridge(t, func(ctx context.Context, rate, ch int, source string) (func([]byte) error, func(), error) {
		if rate != 44100 || ch != 2 || source != "airplay2" {
			return nil, nil, errors.New("wrong PCM contract")
		}
		return func(p []byte) error { got <- append([]byte(nil), p...); return nil }, func() {}, nil
	})
	for _, p := range [][]byte{{1}, {2, 3}, {4, 5, 6}, {7, 8}} {
		if _, err := b.pcm.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	var out []byte
	for len(out) < 8 {
		select {
		case part := <-got:
			if len(part)%4 != 0 {
				t.Fatalf("incomplete frame %v", part)
			}
			out = append(out, part...)
		case <-time.After(time.Second):
			t.Fatalf("missing frames %v", out)
		}
	}
	if string(out) != string([]byte{2, 1, 4, 3, 6, 5, 8, 7}) {
		t.Fatalf("misaligned samples %v", out)
	}
}

func TestHeyPlayAir2RTSPReadiness(t *testing.T) {
	for _, reply := range []string{"RTSP/1.0 200 OK", "RTSP/1.0 500 Error", "HTTP/1.1 200 OK"} {
		a, b := net.Pipe()
		go func() {
			defer b.Close()
			req := make([]byte, len("OPTIONS * RTSP/1.0\r\nCSeq: 1\r\n\r\n"))
			if _, err := io.ReadFull(b, req); err == nil && strings.HasPrefix(string(req), "OPTIONS * RTSP/1.0") {
				io.WriteString(b, reply+"\r\n")
			}
		}()
		if rtspReady(a) != (reply == "RTSP/1.0 200 OK") {
			t.Fatal(reply)
		}
		a.Close()
	}
}
