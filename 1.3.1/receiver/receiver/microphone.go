package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ebitengine/purego"
)

// Discovery reads kernel metadata only. Never open an input on page load,
// select a system default, or accept an ALSA device string from the client.
type micInput struct {
	ID, Name string
	device   string
}

var captureLine = regexp.MustCompile(`(?i)^([0-9]+)-([0-9]+):\s*([^:]*):.*\bcapture\s+[1-9][0-9]*\b`)
var cardIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

func microphones() []micInput {
	if runtime.GOOS != "linux" {
		return nil
	}
	return discoverMics("/proc/asound", "/sys/class/sound", "/dev/snd")
}
func discoverMics(proc, sys, dev string) []micInput {
	data, err := os.ReadFile(filepath.Join(proc, "pcm"))
	if err != nil {
		return nil
	}
	var list []micInput
	for line := range strings.SplitSeq(string(data), "\n") {
		m := captureLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		card, e1 := strconv.Atoi(m[1])
		pcm, e2 := strconv.Atoi(m[2])
		if e1 != nil || e2 != nil || card > 255 || pcm > 255 {
			continue
		}
		cardDir := "card" + strconv.Itoa(card)
		node := fmt.Sprintf("pcmC%dD%dc", card, pcm)
		if syscall.Access(filepath.Join(dev, node), 6) != nil {
			continue
		}
		id, err := os.ReadFile(filepath.Join(proc, cardDir, "id"))
		name := strings.TrimSpace(string(id))
		if err != nil || !cardIDPattern.MatchString(name) {
			continue
		}
		path, err := filepath.EvalSymlinks(filepath.Join(sys, cardDir, "device"))
		kind := strings.ToLower(name + " " + m[3] + " " + path)
		if err != nil || strings.Contains(kind, "loopback") || strings.Contains(kind, "dummy") || strings.Contains(kind, "/virtual/") || strings.Contains(kind, "snd_aloop") {
			continue
		}
		hash := sha256.Sum256([]byte(path + "\x00" + name + "\x00" + line))
		label := name + " · " + strings.TrimSpace(m[3])
		if strings.Contains(path, "/usb") {
			label = "USB · " + label
		}
		list = append(list, micInput{fmt.Sprintf("%x", hash[:12]), fmt.Sprintf("%s (%d,%d)", label, card, pcm), fmt.Sprintf("plughw:CARD=%s,DEV=%d", name, pcm)})
	}
	return list
}
func findMic(id string) (micInput, bool) {
	for _, mic := range microphones() {
		if id != "" && mic.ID == id {
			return mic, true
		}
	}
	return micInput{}, false
}

// Isolate driver faults and blocking ALSA calls from reception. The pipe
// carries exactly a readiness marker and a verdict, never PCM or a level.
func startMic(parent context.Context, id string) func() micResult {
	failed := func() micResult { return unavailable }
	exe, err := os.Executable()
	if err != nil {
		return failed
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	cmd := exec.CommandContext(ctx, exe, "-mode", "mic-probe", "-device", id)
	cfg := filepath.Join(filepath.Dir(exe), "runtime/share/alsa")
	cmd.Env = []string{"ALSA_CONFIG_PATH=" + filepath.Join(cfg, "alsa.conf"), "ALSA_CONFIG_DIR=" + cfg, "GOTRACEBACK=none"}
	pipe, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		cancel()
		return failed
	}
	ready := make(chan struct{})
	done := make(chan micResult, 1)
	go func() {
		defer cancel()
		var marker [1]byte
		_, err := io.ReadFull(pipe, marker[:])
		if err == nil && marker[0] == 'R' {
			close(ready)
			_, err = io.ReadFull(pipe, marker[:])
		}
		status := cmd.Wait()
		if err != nil || status != nil || ctx.Err() != nil {
			done <- unavailable
		} else if marker[0] == 'Y' {
			done <- matched
		} else if marker[0] == 'A' {
			done <- otherSound
		} else if marker[0] == 'N' {
			done <- noMatch
		} else {
			done <- unavailable
		}
	}()
	select {
	case <-ready:
		return func() micResult { return <-done }
	case <-done:
		return failed
	case <-time.After(750 * time.Millisecond):
		cancel()
		<-done
		return failed
	}
}

// Runs only in a short-lived unprivileged child. Only the packaged ALSA
// library and one revalidated physical capture endpoint may be opened.
func captureTone(id string) bool {
	if runtime.GOOS != "linux" || os.Geteuid() == 0 {
		return false
	}
	if syscall.Setrlimit(syscall.RLIMIT_CORE, &syscall.Rlimit{}) != nil {
		return false
	}
	time.AfterFunc(3*time.Second, func() { os.Exit(1) })
	mic, ok := findMic(id)
	if !ok {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	lib, err := purego.Dlopen(filepath.Join(filepath.Dir(exe), "runtime/lib/libasound.so.2"), purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return false
	}
	defer purego.Dlclose(lib)
	var open func(*uintptr, string, int32, int32) int32
	var setParams func(uintptr, int32, int32, uint32, uint32, int32, uint32) int32
	var nonblock func(uintptr, int32) int32
	var read func(uintptr, *int16, uintptr) int64
	var closePCM func(uintptr) int32
	purego.RegisterLibFunc(&open, lib, "snd_pcm_open")
	purego.RegisterLibFunc(&setParams, lib, "snd_pcm_set_params")
	purego.RegisterLibFunc(&nonblock, lib, "snd_pcm_nonblock")
	purego.RegisterLibFunc(&read, lib, "snd_pcm_readi")
	purego.RegisterLibFunc(&closePCM, lib, "snd_pcm_close")
	// Open nonblocking so a busy input cannot stall playback. Then use
	// bounded blocking reads, 16 kHz mono, 20 ms at a time, no file sink.
	const capture, nowait, s16le, interleaved = 1, 1, 2, 3
	var pcm uintptr
	if open(&pcm, mic.device, capture, nowait) < 0 {
		return false
	}
	defer closePCM(pcm)
	if nonblock(pcm, 0) < 0 || setParams(pcm, s16le, interleaved, 1, micRate, 1, 80000) < 0 {
		return false
	}
	return detectTone(os.Stdout, func(frame *micFrame) bool {
		for off := 0; off < len(frame); {
			n := read(pcm, &frame[off], uintptr(len(frame)-off))
			if n <= 0 || n > int64(len(frame)-off) {
				return false
			}
			off += int(n)
		}
		return true
	})
}

func detectTone(out io.Writer, next func(*micFrame) bool) bool {
	var samples micFrame
	var frames [110]byte
	active := 0
	for i := range frames {
		if !next(&samples) {
			return false
		}
		if i == 0 {
			if _, err := io.WriteString(out, "R"); err != nil {
				return false
			}
		}
		frames[i] = classify(&samples)
		if frames[i] != 0 {
			active++
		}
		if toneMatch(frames[:i+1]) {
			_, err := io.WriteString(out, "Y")
			return err == nil
		}
	}
	verdict := "N"
	if active >= 5 {
		verdict = "A"
	}
	_, err := io.WriteString(out, verdict)
	return err == nil
}
