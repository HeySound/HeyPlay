// Package flvaudio demultiplexes ordinary audio-only FLV v1 streams.
package flvaudio

import (
	"encoding/binary"
	"errors"
	"io"
)

const (
	maxAudio  = 64 << 10
	maxScript = 1 << 20
	adtsSize  = 7
	maxADTS   = (1 << 13) - 1
)

var (
	errHeader = errors.New("flvaudio: expected unfiltered audio-only FLV v1")
	errTag    = errors.New("flvaudio: invalid or unsupported FLV tag")
	errCodec  = errors.New("flvaudio: unsupported or changing audio codec")
	errAAC    = errors.New("flvaudio: expected AAC-LC sequence header and raw access units")
	errMP3    = errors.New("flvaudio: malformed or unsupported MP3 frame")
	errEmpty  = errors.New("flvaudio: no audio frames")
)

// Extract reads from the FLV signature and writes AAC-LC in ADTS frames or
// complete MP3 frames. It never closes the streams. A later error does not
// roll back earlier, complete tags. The decoder validates compressed samples.
// Timestamps and script metadata are discarded. This is sequential playback.
func Extract(dst io.Writer, src io.Reader) error {
	// Reserve space to prepend ADTS without copying the AAC payload.
	var buf [adtsSize + maxAudio]byte
	var header [11]byte
	if _, err := io.ReadFull(src, header[:9]); err != nil {
		return required(err)
	}
	offset := binary.BigEndian.Uint32(header[5:9])
	if string(header[:5]) != "FLV\x01\x04" || offset < 9 || offset > maxAudio {
		return errHeader
	}
	if _, err := io.CopyN(io.Discard, src, int64(offset)-9); err != nil {
		return required(err)
	}
	if err := previousSize(src, 0); err != nil {
		return err
	}

	var codec byte
	var asc uint16
	wrote := false
	for {
		_, err := io.ReadFull(src, header[:])
		if err == io.EOF {
			if !wrote {
				return errEmpty
			}
			return nil
		}
		if err != nil {
			return err
		}
		size := int(header[1])<<16 | int(header[2])<<8 | int(header[3])
		if size == 0 || header[8]|header[9]|header[10] != 0 {
			return errTag
		}
		// Compare the whole byte, rejecting reserved bits, filtered tags,
		// video (even if the file header lied), and unknown types.
		switch header[0] {
		case 18: // Opaque AMF script data.
			if size > maxScript {
				return errTag
			}
			if _, err := io.CopyN(io.Discard, src, int64(size)); err != nil {
				return required(err)
			}
		case 8:
			if size < 2 || size > maxAudio {
				return errTag
			}
			if _, err := io.ReadFull(src, buf[adtsSize:adtsSize+size]); err != nil {
				return required(err)
			}
		default:
			return errTag
		}
		if err := previousSize(src, uint32(len(header)+size)); err != nil {
			return err
		}
		if header[0] == 18 {
			continue
		}

		tag := buf[adtsSize : adtsSize+size]
		format := tag[0] >> 4
		if codec != 0 && codec != format {
			return errCodec
		}
		codec = format
		var out []byte
		switch format {
		case 2, 14: // MP3, or the FLV 8 kHz MP3 variant.
			out = tag[1:]
			if !validMP3(out, format == 14) {
				return errMP3
			}
		case 10:
			switch tag[1] {
			case 0:
				config, err := parseASC(tag[2:])
				if err != nil {
					return err
				}
				if asc != 0 && config != asc {
					return errCodec
				}
				asc = config
				continue
			case 1:
				if asc == 0 || size < 4 || size-2+adtsSize > maxADTS || tag[2]>>5 == 7 {
					return errAAC
				}
				out = buf[2 : adtsSize+size]
				putADTS(out, asc)
			default:
				return errAAC
			}
		default:
			return errCodec
		}
		n, err := dst.Write(out)
		if err != nil {
			return err
		}
		if n != len(out) {
			return io.ErrShortWrite
		}
		wrote = true
	}
}

// EOF is clean only at a tag boundary. io.Pipe may otherwise hide a
// truncated structure as a routine end of the elementary stream.
func required(err error) error {
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}

func previousSize(src io.Reader, want uint32) error {
	var b [4]byte
	if _, err := io.ReadFull(src, b[:]); err != nil {
		return required(err)
	}
	if binary.BigEndian.Uint32(b[:]) != want {
		return errTag
	}
	return nil
}

// AudioSpecificConfig, optionally followed by the sync extension with SBR
// explicitly absent. ADTS cannot represent custom rates or 960-sample frames.
func parseASC(p []byte) (uint16, error) {
	if len(p) != 2 && !(len(p) == 5 && string(p[2:]) == "\x56\xe5\x00") {
		return 0, errAAC
	}
	config := binary.BigEndian.Uint16(p)
	object, rate, channels := config>>11, (config>>7)&15, (config>>3)&15
	if object != 2 || rate > 12 || channels == 0 || channels > 7 || config&7 != 0 {
		return 0, errAAC
	}
	return config, nil
}

func putADTS(frame []byte, asc uint16) {
	rate, channels := byte(asc>>7)&15, byte(asc>>3)&7
	n := len(frame)
	// MPEG-4, no CRC, profile 1 (LC), variable bitrate, one raw block.
	frame[0], frame[1] = 0xff, 0xf1
	frame[2] = 1<<6 | rate<<2 | channels>>2
	frame[3] = channels<<6 | byte(n>>11)
	frame[4] = byte(n >> 3)
	frame[5], frame[6] = byte(n<<5)|0x1f, 0xfc
}

// Walk every Layer III frame. Free-format MP3 has no explicit bitrate and
// cannot be validated from a single tag, so it is outside this subset.
func validMP3(p []byte, only8k bool) bool {
	for len(p) > 0 {
		if len(p) < 4 || p[0] != 0xff || p[1]&0xe6 != 0xe2 || p[3]&3 == 2 {
			return false
		}
		version, bitrate, rate := (p[1]>>3)&3, p[2]>>4, (p[2]>>2)&3
		if version == 1 || bitrate == 0 || bitrate == 15 || rate == 3 {
			return false
		}
		hz := [...]int{44100, 48000, 32000}[rate]
		kbps := [...]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[bitrate]
		factor := 144000
		if version != 3 {
			hz /= 2
			if version == 0 {
				hz /= 2
			}
			kbps = [...]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}[bitrate]
			factor = 72000
		}
		n := factor*kbps/hz + int(p[2]>>1&1)
		if n > len(p) || (only8k && hz != 8000) {
			return false
		}
		p = p[n:]
	}
	return true
}
