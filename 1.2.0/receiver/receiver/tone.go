package main

import (
	"context"
	"encoding/binary"
	"math"
	"sync/atomic"
)

const (
	lowHz      = 997
	highHz     = 1493
	toneFailed = "测试音播放失败，请检查音箱连接、声卡权限和设备占用。"
	toneManual = "测试音播放完成。请确认是否听到三声短音。"
	toneOK     = "测试正常。播放完成，飞牛麦克风已识别到三声测试音。"
	micMissing = "播放完成，飞牛录音输入不可用或被占用。请试听确认。"
	micQuiet   = "播放完成，飞牛麦克风未收到明显声音。请检查连接、音量和麦克风位置。"
	micOther   = "播放完成，飞牛麦克风收到声音，但未识别到完整测试音。请靠近音箱并在安静时重试。"
)

// A deterministic acoustic marker. 1.20 s, 44.1 kHz, stereo S16LE.
// Each 240 ms burst has 15 ms raised-cosine edges and a 160 ms gap.
func testPCM() []byte {
	const rate = 44100
	const span = rate * 240 / 1000
	const ramp = rate * 15 / 1000
	pcm := make([]byte, rate*1200/1000*4)
	for n, hz := range []int{lowHz, highHz, lowHz} {
		start := rate * (80 + 400*n) / 1000
		for i := range span {
			edge := float64(min(i, span-1-i, ramp)) / ramp
			amp := 12000 * (.5 - .5*math.Cos(math.Pi*edge))
			v := uint16(int16(math.Round(amp * math.Sin(2*math.Pi*float64(hz*i)/rate))))
			j := (start + i) * 4
			binary.LittleEndian.PutUint16(pcm[j:], v)
			binary.LittleEndian.PutUint16(pcm[j+2:], v)
		}
	}
	return pcm
}

func (b *audioBus) testLevel() int {
	return max(0, min(int(b.volume.Load()), 30))
}

// The panel lock protects the selected route, mute state and volume through
// the check. A real incoming frame has priority via the independent bus lock.
func (p *panel) testTone(ctx context.Context, key, mic string) string {
	list := p.stack.liveOutputs(p.cfg)
	i := liveIndex(list, key)
	if i < 0 || key == "" || list[i].bus == nil {
		return "所选协议未启用，请刷新后重试。"
	}
	_, devices := p.inputs(p.cfg)
	if !p.saved.identifies(devices, list[i].id) {
		return "音频输出已变化，请重新选择音箱。"
	}
	var listen micStart
	if mic != "" {
		if _, ok := findMic(mic); !ok {
			return "飞牛录音输入已变化，请重新选择后再试。"
		}
		listen = func(ctx context.Context) func() micResult { return startMic(ctx, mic) }
	}
	return list[i].bus.playTone(ctx, listen)
}

type micStart func(context.Context) func() micResult
type micResult int

const (
	unavailable micResult = iota
	noMatch
	otherSound
	matched
)

func (b *audioBus) playTone(parent context.Context, listen micStart) string {
	if b.testLevel() == 0 {
		return "此音箱已静音或音量为零，请先调整音量。"
	}
	return withProbe(parent, []*audioBus{b}, toneFailed, func(ctx context.Context) string {
		var gain atomic.Int32
		gain.Store(int32(b.testLevel()))
		pcm := testPCM()
		sink, err := b.open(ctx)
		if err != nil || sink == nil {
			return toneFailed
		}
		defer sink.Close()
		sink.BindOutputVolume(&gain)
		// No capture is even attempted until the output has been reserved.
		var finish func() micResult
		if listen != nil && ctx.Err() == nil {
			finish = listen(ctx)
		}
		if ctx.Err() != nil || sink.WritePCM16LE(pcm) != nil || sink.Flush() != nil || ctx.Err() != nil {
			if ctx.Err() == context.Canceled && parent.Err() == nil {
				return checkBusy
			}
			return toneFailed
		}
		if b.lastError {
			b.lastError = false
			b.naturalEnd = false
		}
		if finish == nil {
			return toneManual
		}
		result := finish()
		if ctx.Err() != nil {
			return "检查已中断，请在空闲时重试。"
		}
		switch result {
		case matched:
			return toneOK
		case otherSound:
			return micOther
		case noMatch:
			return micQuiet
		default:
			return micMissing
		}
	})
}

// Goertzel energy relative to total frame energy. A loud room, steady
// whine, simultaneous two-tone source or isolated impacts do not suffice.
const micRate = 16000

type micFrame [micRate / 50]int16

func classify(samples *micFrame) byte {
	var energy float64
	for _, v := range samples {
		energy += float64(v) * float64(v)
	}
	if energy < 55*55*float64(len(samples)) {
		return 0
	}
	power := func(hz float64) float64 {
		c := 2 * math.Cos(2*math.Pi*hz/micRate)
		var a, b float64
		for _, v := range samples {
			a, b = float64(v)+c*a-b, a
		}
		return 2 * (a*a + b*b - c*a*b) / float64(len(samples))
	}
	lo, hi := power(lowHz), power(highHz)
	if lo > .32*energy && lo > hi*4 {
		return 1
	}
	if hi > .32*energy && hi > lo*4 {
		return 2
	}
	return 3 // above threshold but neither test frequency
}

// Accept a delay but require the same low/high/low cadence. Allow room
// reflections and slight timing shifts at the edges of each pulse.
func toneMatch(frames []byte) bool {
	if len(frames) < 50 {
		return false
	}
	frames = frames[len(frames)-50:]
	for n, want := range []byte{1, 2, 1} {
		count := 0
		for _, v := range frames[n*20 : n*20+10] {
			if v == want {
				count++
			}
		}
		if count < 7 {
			return false
		}
		if n < 2 {
			quiet := 0
			for _, v := range frames[n*20+12 : n*20+18] {
				if v == 0 || v == 3 {
					quiet++
				}
			}
			if quiet < 3 {
				return false
			}
		}
	}
	return true
}
