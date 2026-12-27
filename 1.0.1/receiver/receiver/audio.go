package main

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
	"github.com/BearHero520/miair-plus/internal/output"
)

// All inputs share one stream to the selected endpoint. The hardware handle
// is lazy and drains after idle, so merely advertising never occupies ALSA.
type audioBus struct {
	// The first real frame cancels an in-progress silent probe before waiting
	// for the device lock. A probe never participates in stream ownership.
	probe                           atomic.Pointer[context.CancelFunc]
	ctx                             context.Context
	port                            *output.Port
	mu                              sync.Mutex
	source                          *stream
	sink                            *localaudio.PCMSink
	idle                            *time.Timer
	generation                      uint64
	lastError                       bool
	received                        string
	receivedAt, signalAt, checkedAt time.Time
	naturalEnd                      bool
	open                            func(context.Context) (*localaudio.PCMSink, error)
}
type stream struct {
	bus   *audioBus
	name  string
	input *output.Input
}
type sessionKey struct{}

func newBus(ctx context.Context, open func(context.Context) (*localaudio.PCMSink, error)) *audioBus {
	b := &audioBus{ctx: ctx, open: open}
	b.port = output.New(b.write)
	return b
}
func (b *audioBus) begin(ctx context.Context, name string) *stream {
	s := &stream{bus: b, name: name}
	s.input = b.port.Begin(context.WithValue(ctx, sessionKey{}, s))
	return s
}
func (s *stream) Done() <-chan struct{} { return s.input.Done() }
func (s *stream) MarkEOF() {
	b := s.bus
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.source == s && !b.lastError {
		b.naturalEnd = true
	}
}
func (b *audioBus) endedNormally() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.naturalEnd && !b.lastError
}
func (s *stream) Write(buf []byte) (int, error) { return s.input.Write(buf) }
func (s *stream) Close() error                  { return s.input.Close() }
func (b *audioBus) active() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.lastError {
		return "声卡写入失败，请检查设备占用或重新连接"
	}
	if b.source == nil {
		return ""
	}
	select {
	case <-b.source.input.Done():
		return ""
	default:
		return b.source.name
	}
}
func (b *audioBus) write(ctx context.Context, buf []byte) (int, error) {
	if cancel := b.probe.Load(); cancel != nil {
		(*cancel)()
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if ctx.Err() != nil || b.ctx.Err() != nil {
		return 0, io.ErrClosedPipe
	}
	b.observePCM(ctx.Value(sessionKey{}).(*stream), buf)
	b.generation++
	gen := b.generation
	if b.idle != nil {
		b.idle.Stop()
	}
	if b.sink == nil {
		sink, err := b.open(b.ctx)
		if err != nil {
			b.lastError = true
			return 0, err
		}
		b.sink = sink
	}
	// A blocked subprocess must not hold a writer on unplug or shutdown.
	sink := b.sink
	cancelWrite := context.AfterFunc(ctx, func() { sink.AbortDevice() })
	watchdog := time.AfterFunc(3*time.Second, func() { sink.AbortDevice() })
	err := sink.WritePCM16LE(buf)
	timerOK, contextOK := watchdog.Stop(), cancelWrite()
	if !timerOK || !contextOK || err != nil {
		sink.AbortDevice()
		sink.Close()
		b.sink = nil
		b.lastError = ctx.Err() == nil
		if err == nil {
			err = io.ErrClosedPipe
		}
		return 0, err
	}
	b.naturalEnd = false
	b.source = ctx.Value(sessionKey{}).(*stream)
	b.lastError = false
	b.idle = time.AfterFunc(2*time.Second, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.generation == gen && b.sink != nil {
			s := b.sink
			// Allow the tail to drain, with an upper bound for a stuck ALSA driver.
			abort := time.AfterFunc(time.Second, func() { s.AbortDevice() })
			b.lastError = s.Flush() != nil
			abort.Stop()
			b.source = nil
			b.sink = nil
		}
	})
	return len(buf), nil
}
func (b *audioBus) close() {
	b.port.Reset()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.generation++
	if b.idle != nil {
		b.idle.Stop()
	}
	if b.sink != nil {
		b.sink.AbortDevice()
		b.sink.Close()
		b.sink = nil
	}
	b.source = nil
}

// MiPlay's upstream callback interface uses AirPlay names. Each adapter owns
// only its gain and PCM session; EndAirPlay must never issue a global Stop.
type inputTarget struct {
	bus   *audioBus
	label string
	gain  atomic.Int32
}

func targetFor(b *audioBus, label string) *inputTarget {
	t := &inputTarget{bus: b, label: label}
	t.gain.Store(initialVolume)
	return t
}
func (t *inputTarget) StartAirPlay(ctx context.Context, _, _ string) error { return ctx.Err() }
func (t *inputTarget) EndAirPlay(context.Context)                          {}
func (t *inputTarget) Metadata(string, string)                             {}
func (t *inputTarget) SetVolume(_ context.Context, v int) error {
	t.gain.Store(int32(min(limit, max(v, 0))))
	return nil
}
func (t *inputTarget) open(ctx context.Context, rate, ch int, source string) (func([]byte) error, func(), error) {
	if rate != 44100 || ch != 2 {
		return nil, nil, errors.New("expected stereo 44.1 kHz PCM")
	}
	out := t.bus.begin(ctx, t.label)
	sink, err := localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{
		Source: source, SampleRate: rate, Channels: ch, Volume: &t.gain, CustomWriter: out,
	})
	if err != nil {
		out.Close()
		return nil, nil, err
	}
	return sink.WritePCM16LE, sink.Close, nil
}

// Only retain signal presence, not samples, addresses or track metadata.
// Measure after the per-protocol gain so a muted sender is distinguishable
// from a receiver that never got PCM. A successful pipe write is not proof
// that the hardware was audible.
type playbackView struct {
	Source, Signal, Output, Advice string
	CanCheck                       bool
}

func (b *audioBus) observePCM(s *stream, pcm []byte) {
	now := time.Now()
	if b.source != s || b.lastError {
		b.signalAt = time.Time{}
	}
	b.received = s.name
	b.receivedAt = now
	for _, v := range pcm {
		if v != 0 {
			b.signalAt = now
			break
		}
	}
}

func (b *audioBus) playback() playbackView {
	b.mu.Lock()
	defer b.mu.Unlock()
	v := playbackView{Source: "等待投送", Signal: "未收到音频", Output: "空闲", Advice: "搜不到 HeyPlay？确认手机已允许本地网络访问，且与所选网卡同网，访客网络可能隔离设备。", CanCheck: b.sink == nil && b.ctx.Err() == nil}
	if b.received != "" {
		v.Source = b.received
		if b.source == nil || b.source.input == nil || closed(b.source.input.Done()) {
			v.Source = "上次 · " + v.Source
		}
		if !b.signalAt.IsZero() && b.receivedAt.Sub(b.signalAt) < time.Second {
			v.Signal = "有音频信号"
			v.Advice = "如果没声音，请核对音箱的 USB 或线路输入、硬件静音和音量。软件音量上限为 30%。"
		} else {
			v.Signal = "收到静音数据"
			v.Advice = "请检查手机或音乐应用是否静音、音量为零，或正处于曲目间的静音段。"
		}
	}
	if b.lastError {
		v.Output = "上次投送写入失败"
		v.Advice = "请检查音箱连接、声卡权限和其他播放器是否占用输出，再重新投送。"
	} else if b.sink != nil {
		v.Output = "已交给播放组件"
	}
	return v
}

func closed(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}

const (
	checkBusy   = "正在播放或释放声卡，请停止投送后稍等几秒再检查。"
	checkFailed = "静音写入失败，请核对音箱连接、声卡权限和设备占用。"
	checkOK     = "静音写入通过。播放组件已正常退出，实际声音仍需投歌确认。"
)

// Use exactly the same sink opener, format and endpoint as live playback.
// Never reserve an input, displace a session or count silence as a casting
// event. Serialize against the first arriving PCM block and the idle timer.
func (b *audioBus) checkOutput(parent context.Context) string {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	if !b.probe.CompareAndSwap(nil, &cancel) {
		return checkBusy
	}
	defer b.probe.Store(nil)
	if !b.mu.TryLock() {
		return checkBusy
	}
	defer b.mu.Unlock()
	if b.sink != nil {
		return checkBusy
	}
	if b.ctx.Err() != nil || parent.Err() != nil || b.open == nil {
		return checkFailed
	}
	if time.Since(b.checkedAt) < 3*time.Second {
		return "刚刚检查过，请稍后再试。"
	}
	b.checkedAt = time.Now()
	stop := context.AfterFunc(b.ctx, cancel)
	defer stop()
	failed := func() string {
		if ctx.Err() == context.Canceled && b.ctx.Err() == nil && parent.Err() == nil {
			return checkBusy
		}
		return checkFailed
	}
	s, err := b.open(ctx)
	if err != nil {
		return failed()
	}
	defer s.Close()
	// 150 ms of digital silence. Flush waits for the subprocess exit status,
	// catching delayed ALSA open failures after a successful stdin write.
	if s.WritePCM16LE(make([]byte, 6615*output.FrameBytes)) != nil || s.Flush() != nil || ctx.Err() != nil || b.ctx.Err() != nil {
		return failed()
	}
	// A successful probe clears a stale warning, but never simulates a
	// successful cast or changes DLNA end-of-track state.
	if b.lastError {
		b.lastError = false
		b.naturalEnd = false
	}
	return checkOK
}
