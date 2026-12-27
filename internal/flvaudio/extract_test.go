package flvaudio

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os/exec"
	"testing"
	"testing/iotest"
	"time"
)

func flv(tags ...[]byte) []byte {
	b := []byte("FLV\x01\x04\x00\x00\x00\x09\x00\x00\x00\x00")
	for _, tag := range tags {
		b = append(b, tag...)
	}
	return b
}

func tag(kind byte, payload ...byte) []byte {
	b := make([]byte, 11)
	binary.BigEndian.PutUint32(b, uint32(len(payload)))
	b[0] = kind
	b = append(b, payload...)
	return binary.BigEndian.AppendUint32(b, uint32(len(b)))
}

func mp3Frame() []byte {
	b := make([]byte, 417) // MPEG-1 Layer III, 128 kb/s at 44.1 kHz, no padding.
	copy(b, []byte{0xff, 0xfb, 0x90, 0})
	return b
}

func TestAAC(t *testing.T) {
	sequence := tag(8, 0xaf, 0, 0x12, 0x10)
	unit := tag(8, 0xaf, 1, 0x21, 0x10, 0x56)
	input := flv(tag(18, 2, 0, 1, 'a'), sequence, unit,
		tag(8, 0xaf, 0, 0x12, 0x10, 0x56, 0xe5, 0), unit)
	// Extra header bytes are counted by the big-endian DataOffset.
	input[8] = 11
	input = append(input[:9:9], append([]byte{1, 2}, input[9:]...)...)
	var dst bytes.Buffer
	if err := Extract(&dst, iotest.OneByteReader(bytes.NewReader(input))); err != nil {
		t.Fatal(err)
	}
	frame := []byte{0xff, 0xf1, 0x50, 0x80, 0x01, 0x5f, 0xfc, 0x21, 0x10, 0x56}
	if !bytes.Equal(dst.Bytes(), bytes.Repeat(frame, 2)) {
		t.Fatalf("incorrect ADTS %x", dst.Bytes())
	}
}

func TestMaximumADTS(t *testing.T) {
	payload := make([]byte, 8191-7)
	input := flv(tag(8, 0xaf, 0, 0x11, 0x88), tag(8, append([]byte{0xaf, 1}, payload...)...))
	var dst bytes.Buffer
	if err := Extract(&dst, bytes.NewReader(input)); err != nil {
		t.Fatal(err)
	}
	if dst.Len() != 8191 || !bytes.Equal(dst.Bytes()[:7], []byte{0xff, 0xf1, 0x4c, 0x43, 0xff, 0xff, 0xfc}) {
		t.Fatal("wrong ADTS header for 48 kHz mono at maximum length")
	}
}

func TestMP3(t *testing.T) {
	padded := append(mp3Frame(), byte(0))
	padded[2] |= 2
	p := append(mp3Frame(), padded...)
	low := make([]byte, 72)
	copy(low, []byte{0xff, 0xe3, 0x18, 0xc0}) // MPEG-2.5, 8 kb/s, 8 kHz.
	for flag, data := range map[byte][]byte{0x2f: p, 0xe2: low} {
		input := flv(tag(8, append([]byte{flag}, data...)...))
		var dst bytes.Buffer
		if err := Extract(&dst, bytes.NewReader(input)); err != nil || !bytes.Equal(dst.Bytes(), data) {
			t.Fatalf("MP3 flag %x, length %d, error %v", flag, dst.Len(), err)
		}
	}
}

func TestInvalid(t *testing.T) {
	seq := tag(8, 0xaf, 0, 0x12, 0x10)
	raw := tag(8, 0xaf, 1, 0x21, 0x10)
	mp3 := tag(8, append([]byte{0x2f}, mp3Frame()...)...)
	badMP3 := func(idx int, v byte) []byte {
		frame := mp3Frame()
		frame[idx] = v
		return flv(tag(8, append([]byte{0x2f}, frame...)...))
	}
	mutate := func(idx int, v byte) []byte {
		p := flv(seq, raw)
		p[idx] = v
		return p
	}
	for name, input := range map[string][]byte{
		"signature":            mutate(0, 0),
		"version":              mutate(3, 2),
		"video flag":           mutate(4, 5),
		"no audio":             mutate(4, 0),
		"reserved flag":        mutate(4, 0x84),
		"offset":               mutate(8, 8),
		"huge offset":          mutate(5, 1),
		"previous size zero":   mutate(12, 1),
		"stream id":            mutate(23, 1),
		"previous size":        mutate(len(flv(seq, raw))-1, 99),
		"no tags":              flv(),
		"only metadata":        flv(tag(18, 1)),
		"video tag":            flv(tag(9, 0x17), mp3),
		"filtered audio":       flv(tag(0x28, 0x2f), mp3),
		"filtered script":      flv(tag(0x32, 2), mp3),
		"reserved tag":         flv(tag(0x48, 0x2f), mp3),
		"unsupported type":     flv(tag(5, 0x2f), mp3),
		"oversized script":     flv(append([]byte{18, 0xff, 0xff, 0xff}, make([]byte, 7)...)),
		"oversized audio":      flv(append([]byte{8, 0xff, 0xff, 0xff}, make([]byte, 7)...)),
		"zero size":            flv(tag(8)),
		"short audio":          flv(tag(8, 0xaf)),
		"unknown codec":        flv(tag(8, 0xbf, 1)),
		"codec change":         flv(seq, mp3),
		"no raw":               flv(seq),
		"no config":            flv(raw),
		"short config":         flv(tag(8, 0xaf, 0, 0x12), raw),
		"non LC":               flv(tag(8, 0xaf, 0, 0x2a, 0x10), raw),
		"custom rate":          flv(tag(8, 0xaf, 0, 0x17, 0x90), raw),
		"channels zero":        flv(tag(8, 0xaf, 0, 0x12, 0), raw),
		"channels overflow":    flv(tag(8, 0xaf, 0, 0x12, 0x40), raw),
		"GA flags":             flv(tag(8, 0xaf, 0, 0x12, 0x11), raw),
		"unknown extension":    flv(tag(8, 0xaf, 0, 0x12, 0x10, 0x56, 0xe5, 0x80), raw),
		"config change":        flv(seq, tag(8, 0xaf, 0, 0x12, 8), raw),
		"unknown AAC packet":   flv(seq, tag(8, 0xaf, 2, 0, 0)),
		"empty AAC":            flv(seq, tag(8, 0xaf, 1)),
		"nested ADTS":          flv(seq, tag(8, 0xaf, 1, 0xff, 0xf1)),
		"too long ADTS":        flv(seq, tag(8, append([]byte{0xaf, 1}, make([]byte, 8185)...)...)),
		"short MP3":            flv(tag(8, 0x2f, 0xff, 0xfb, 0x90, 0)),
		"MP3 bad sync":         badMP3(0, 0),
		"MP3 reserved version": badMP3(1, 0xeb),
		"MP3 free bitrate":     badMP3(2, 0),
		"MP3 reserved rate":    badMP3(2, 0x9c),
		"MP3 wrong 8k":         flv(tag(8, append([]byte{0xe2}, mp3Frame()...)...)),
	} {
		t.Run(name, func(t *testing.T) {
			var dst bytes.Buffer
			if err := Extract(&dst, bytes.NewReader(input)); err == nil || dst.Len() != 0 {
				t.Fatalf("got %d bytes, err %v", dst.Len(), err)
			}
		})
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

type shortWriter struct{}

func (shortWriter) Write(b []byte) (int, error) { return len(b) - 1, nil }

func TestBoundaries(t *testing.T) {
	input := flv(tag(8, 0xaf, 0, 0x12, 0x10), tag(8, 0xaf, 1, 0x21, 0x10))
	for i := 0; i < len(input); i++ {
		var dst bytes.Buffer
		if err := Extract(&dst, bytes.NewReader(input[:i])); err == nil || err == io.EOF || dst.Len() != 0 {
			t.Fatalf("prefix %d emitted %d bytes, err %v", i, dst.Len(), err)
		}
	}
	if err := Extract(shortWriter{}, bytes.NewReader(input)); err != io.ErrShortWrite {
		t.Fatalf("short write: %v", err)
	}
	boom := errors.New("interrupted")
	if err := Extract(failingWriter{boom}, bytes.NewReader(input)); !errors.Is(err, boom) {
		t.Fatalf("write interruption: %v", err)
	}
	for _, truncated := range [][]byte{[]byte("FLV\x01\x04\x00\x00\x00\x0a"), flv(tag(18, 1)[:11])} {
		if err := Extract(io.Discard, bytes.NewReader(truncated)); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("truncation: %v", err)
		}
	}
	// Finished tags reach the decoder even if a later upstream read fails.
	var dst bytes.Buffer
	if err := Extract(&dst, io.MultiReader(bytes.NewReader(input), iotest.ErrReader(boom))); !errors.Is(err, boom) || dst.Len() != 9 {
		t.Fatalf("partial stream emitted %d bytes, err %v", dst.Len(), err)
	}
}

func TestFFmpegImpulse(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("optional local ffmpeg not installed")
	}
	for _, codec := range []string{"aac", "libmp3lame"} {
		t.Run(codec, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			run := func(input []byte, args ...string) []byte {
				cmd := exec.CommandContext(ctx, ffmpeg, append([]string{"-nostdin", "-hide_banner", "-v", "error", "-xerror"}, args...)...)
				cmd.Stdin = bytes.NewReader(input)
				var log bytes.Buffer
				cmd.Stderr = &log
				out, err := cmd.Output()
				if err != nil {
					if bytes.Contains(log.Bytes(), []byte("Unknown encoder")) || bytes.Contains(log.Bytes(), []byte("not a suitable output format")) {
						t.Skipf("optional encoder or muxer unavailable: %s", log.Bytes())
					}
					t.Fatalf("%v: %s", err, log.Bytes())
				}
				return out
			}
			// A single synthetic stereo impulse, in-memory pipes only.
			pcm := make([]byte, 44100)
			copy(pcm[4096:], []byte{0, 0x60, 0, 0x60})
			container := run(pcm, "-f", "s16le", "-ar", "44100", "-ac", "2", "-i", "pipe:0", "-c:a", codec, "-f", "flv", "pipe:1")
			var elementary bytes.Buffer
			if err := Extract(&elementary, bytes.NewReader(container)); err != nil {
				t.Fatal(err)
			}
			decoded := run(elementary.Bytes(), "-i", "pipe:0", "-f", "s16le", "pipe:1")
			peak := 0
			for i := 0; i+1 < len(decoded); i += 2 {
				s := int(int16(binary.LittleEndian.Uint16(decoded[i:])))
				peak = max(peak, s, -s)
			}
			if len(decoded) < len(pcm) || len(decoded) > len(pcm)+4*4096 || peak < 1000 {
				t.Fatalf("decoded bytes %d, peak %d", len(decoded), peak)
			}
		})
	}
}
