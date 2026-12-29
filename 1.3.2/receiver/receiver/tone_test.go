package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
)

func TestMicRecognition(t *testing.T) {
	pcm := testPCM()
	if len(pcm) != 44100*4*12/10 {
		t.Fatal("length")
	}
	for i := 0; i < len(pcm); i += 4 {
		if !bytes.Equal(pcm[i:i+2], pcm[i+2:i+4]) {
			t.Fatal("channels")
		}
	}
	for _, kind := range []string{"match", "delayed", "quiet", "noise", "continuous", "wrong cadence", "opposite", "truncated", "gapless", "two tones", "shout"} {
		t.Run(kind, func(t *testing.T) {
			rng := rand.New(rand.NewPCG(1, 2))
			offset := 0
			delay := 835
			if kind == "delayed" {
				delay = 9367
			}
			var reply bytes.Buffer
			ok := detectTone(&reply, func(frame *micFrame) bool {
				for i := range frame {
					j := offset - delay
					offset++
					if kind == "truncated" && j > 9000 {
						return false
					}
					a := math.Sin(2 * math.Pi * lowHz * float64(j) / micRate)
					b := math.Sin(2 * math.Pi * highHz * float64(j) / micRate)
					n := (rng.Float64() - .5)
					value := 0.
					if k := j * 44100 / micRate * 4; k >= 0 && k < len(pcm) {
						value = float64(int16(binary.LittleEndian.Uint16(pcm[k:]))) * .03
					}
					switch kind {
					case "match", "delayed":
						value += n * 200
					case "quiet":
						value *= .01
					case "noise":
						value = n * 45000
					case "continuous":
						value = a * 8500
					case "two tones":
						value = (a + b) * 5000
					case "wrong cadence":
						value = 0
						if j >= 0 && j%4000 < 2800 {
							value = 8000 * a
							if j/4000%2 == 1 {
								value = 8000 * b
							}
						}
					case "opposite":
						if value != 0 {
							value = 8000 * b
							if j/6400 == 1 {
								value = 8000 * a
							}
						}
					case "gapless":
						value = 7500 * a
						if j/6400 == 1 {
							value = 7500 * b
						}
					case "shout":
						if j > 500 && j < 10000 {
							value = 20000*math.Sin((.08+float64(j)/150000)*float64(j)) + n*9000
						}
					}
					frame[i] = int16(value)
				}
				return true
			})
			expected := "RA"
			if kind == "quiet" {
				expected = "RN"
			}
			if kind == "match" || kind == "delayed" {
				expected = "RY"
			}
			if kind == "truncated" {
				expected = "R"
			}
			if reply.String() != expected || ok != (kind != "truncated") {
				t.Fatalf("got %q success %v", reply.String(), ok)
			}
		})
	}
}

func TestToneOutputAndVerdicts(t *testing.T) {
	for _, test := range []struct {
		name     string
		level    int32
		input    micResult
		expected string
	}{
		{"manual", 30, matched, toneManual}, {"picked", 100, matched, toneOK}, {"low", 8, noMatch, micQuiet}, {"ambient", 30, otherSound, micOther}, {"occupied", 30, unavailable, micMissing},
		{"open failure", 30, matched, toneFailed}, {"write failure", 30, matched, toneFailed}, {"muted", 0, matched, "静音"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var written bytes.Buffer
			opens, starts := 0, 0
			b := newBus(t.Context(), func(ctx context.Context) (*localaudio.PCMSink, error) {
				opens++
				if test.name == "open failure" {
					return nil, errors.New("internal")
				}
				return localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{CustomWriter: probeWriter{
					close: func() error { return nil },
					write: func(data []byte) (int, error) {
						if test.name == "write failure" {
							return 0, errors.New("internal")
						}
						return written.Write(data)
					},
				}})
			})
			defer b.close()
			b.volume.Store(test.level)
			start := micStart(func(ctx context.Context) func() micResult {
				starts++
				if written.Len() != 0 {
					t.Fatal("late capture")
				}
				return func() micResult { return test.input }
			})
			if test.name == "manual" {
				start = nil
			}
			got := b.playTone(t.Context(), start)
			assertProbeReleased(t, b)
			if !strings.Contains(got, test.expected) || b.volume.Load() != test.level || b.sink != nil || b.source != nil {
				t.Fatal(got)
			}
			if test.level == 0 && (opens != 0 || starts != 0) || (test.name == "manual" || test.name == "open failure") && starts != 0 {
				t.Fatal("unexpected input/output")
			}
			if test.expected == toneFailed || test.level == 0 {
				return
			}
			if written.Len() != len(testPCM()) {
				t.Fatal("wrong length")
			}
			peak := 0.
			for i := 0; i < written.Len(); i += 4 {
				peak = max(peak, math.Abs(float64(int16(binary.LittleEndian.Uint16(written.Bytes()[i:])))))
			}
			want := 12000 * math.Pow(float64(min(test.level, 30))/100, 1.8)
			if math.Abs(peak-want) > 2 {
				t.Fatalf("peak %.1f expected %.1f", peak, want)
			}
			if !strings.Contains(b.playTone(t.Context(), start), "稍后") || opens != 1 {
				t.Fatal("cooldown")
			}
		})
	}
}

func TestToneLiveTakeover(t *testing.T) {
	// Tested via the real form handler and mock sinks in TestRouteAssignmentsAndRestore.
	b := newBus(t.Context(), func(ctx context.Context) (*localaudio.PCMSink, error) {
		return localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{CustomWriter: new(sampleWriter)})
	})
	defer b.close()
	ready := make(chan struct{})
	done := make(chan string, 1)
	go func() {
		done <- b.playTone(t.Context(), func(ctx context.Context) func() micResult {
			close(ready)
			<-ctx.Done()
			return func() micResult { return matched }
		})
	}()
	select {
	case <-ready:
	case <-time.After(time.Second):
		t.Fatal("input not started")
	}
	input := b.begin(t.Context(), "DLNA")
	defer input.Close()
	if _, err := input.Write([]byte{1, 0, 1, 0}); err != nil {
		t.Fatal(err)
	}
	if msg := <-done; msg != checkBusy {
		t.Fatal(msg)
	}
	if msg := b.playTone(t.Context(), nil); msg != checkBusy {
		t.Fatal(msg)
	}
	assertProbeReleased(t, b)
}

func TestMicDiscovery(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"proc/card1", "sys/card1/device", "dev"} {
		if err := os.MkdirAll(filepath.Join(dir, p), 0700); err != nil {
			t.Fatal(err)
		}
	}
	file := func(path, s string) {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	list := func() []micInput { return discoverMics(dir+"/proc", dir+"/sys", dir+"/dev") }
	file("proc/card1/id", "USB01\n")
	file("proc/pcm", "01-00: USB Audio : USB Audio : playback 1\n01-01: Audio : capture 1\n01-02: Loopback : capture 1\n01-03: Empty : capture 0\n")
	for i := range 4 {
		file("dev/pcmC1D"+string(rune('0'+i))+"c", "")
	}
	found := list()
	if len(found) != 1 || found[0].device != "plughw:CARD=USB01,DEV=1" || found[0].ID == "" {
		t.Fatal(found)
	}
	file("proc/card1/id", "USB02")
	if list()[0].ID == found[0].ID {
		t.Fatal("hot swap")
	}
	file("proc/card1/id", "USB,DEV=0")
	if len(list()) != 0 {
		t.Fatal("invalid ID")
	}
}
