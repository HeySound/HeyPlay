package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BearHero520/miair-plus/internal/airplay2"
)

// A single AirPlay slot per stack, regardless of the selected sound card.
// Do not reuse another application's clock or claim a shared UDP socket.
const (
	air2Port        = 17002
	air2Ready       = "AirPlay 2"
	air2Busy        = "AirPlay 1 · 时钟端口占用"
	air2Missing     = "AirPlay 1 · 时钟不可用"
	air2Unavailable = "AirPlay 1 · AirPlay 2 未就绪"
	airClassic      = "AirPlay 1 · 兼容模式"
)

func clockBlocked(table []byte) bool {
	for _, row := range strings.Split(string(table), "\n") {
		fields := strings.Fields(row)
		if len(fields) < 2 {
			continue
		}
		_, str, ok := strings.Cut(fields[1], ":")
		if !ok {
			continue
		}
		port, err := strconv.ParseUint(str, 16, 16)
		if err == nil && (port == 319 || port == 320 || port == 9000) {
			return true
		}
	}
	return false
}

func clockCheck(root fs.FS) string {
	for _, name := range []string{"proc/net/udp", "proc/net/udp6"} {
		data, err := fs.ReadFile(root, name)
		if name == "proc/net/udp6" && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return air2Missing
		}
		if clockBlocked(data) {
			return air2Busy
		}
	}
	return ""
}

func (s *stack) startAir2(ctx context.Context, c setup) bool {
	if c.quiet || c.classic {
		s.airLabel = airClassic
		return false
	}
	if msg := clockCheck(os.DirFS("/")); msg != "" {
		s.airLabel = msg
		return false
	}
	dev := c.outputFor("airplay")
	t := targetFor(s.busFor(dev), "AirPlay 2")
	if c.group.enabled() {
		t.group = &miGroup{host: c.host, runtime: c.runtime, cfg: c.group}
	}
	opts := airplay2.Options{AdvanceMS: c.group.advance(), Host: c.host, Name: room, Directory: filepath.Join(c.data, "airplay2"), Runtime: c.runtime, FFmpeg: c.ffmpeg, Port: air2Port, Target: t, DirectPCM: t.open, SpeakerDID: c.speaker(dev).DID}
	if t.group != nil {
		opts.PrepareGroup = t.group.prepare
	}
	r, err := airplay2.Start(ctx, opts)
	if err != nil {
		s.airLabel = air2Unavailable
		if strings.Contains(err.Error(), "nqptp") {
			s.airLabel = air2Missing
		}
		return false
	}
	s.ap2 = r
	s.group = t.group
	s.stop = append(s.stop, r.Close)
	s.airLabel = air2Ready
	return true
}
