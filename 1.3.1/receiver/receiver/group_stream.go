package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
)

// Only the AirPlay 2 target owns a group. Other protocols never fan out
// even if they later take over the same ALSA endpoint.
type miGroup struct {
	prepared      *pendingScan
	sendingLock   sync.Mutex
	host, runtime string
	cfg           groupConfig
	mu            sync.Mutex
	current       *groupStream
	status        string
	sending       bool
	wg            sync.WaitGroup
}
type pendingScan struct {
	started time.Time
	done    chan struct{}
	peers   []discovered
	err     error
}

// Shairport may announce playback before the first PCM block. Start only
// discovery here. Never open a speaker connection until audio arrives.
func (g *miGroup) prepare(ctx context.Context) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.prepared != nil && time.Since(g.prepared.started) < 3*time.Second {
		return
	}
	f := &pendingScan{started: time.Now(), done: make(chan struct{})}
	g.prepared = f
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		defer close(f.done)
		f.peers, f.err = findSpeakers(ctx, g.runtime, g.host, 1100)
	}()
}
func (g *miGroup) resolve(ctx context.Context) ([]discovered, error) {
	g.mu.Lock()
	f := g.prepared
	g.prepared = nil
	g.mu.Unlock()
	if f == nil || time.Since(f.started) > 4*time.Second {
		return findSpeakers(ctx, g.runtime, g.host, 1100)
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-f.done:
		return f.peers, f.err
	}
}

type groupStream struct {
	group   *miGroup
	ctx     context.Context
	cancel  context.CancelFunc
	audio   chan []byte
	dropped atomic.Uint64
	ready   atomic.Bool
}

func (g *miGroup) message() string { g.mu.Lock(); defer g.mu.Unlock(); return g.status }
func (g *miGroup) active() bool    { g.mu.Lock(); defer g.mu.Unlock(); return g.sending }
func (a *groupStream) report(msg string, playing bool) {
	g := a.group
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.current == a && a.ctx.Err() == nil {
		g.status, g.sending = msg, playing
	}
}
func (a *groupStream) Close() error {
	a.cancel()
	g := a.group
	g.mu.Lock()
	if g.current == a {
		g.current, g.status, g.sending = nil, "", false
	}
	g.mu.Unlock()
	return nil
}

// Never let a stalled network queue block ALSA, or replay an old backlog
// after connecting. Only copy frames once the remote session is ready.
func (a *groupStream) Write(data []byte) (int, error) {
	if !a.ready.Load() || a.ctx.Err() != nil {
		return len(data), nil
	}
	buf := append([]byte(nil), data...)
	select {
	case a.audio <- buf:
	default:
		select {
		case <-a.audio:
			a.dropped.Add(1)
		default:
		}
		select {
		case a.audio <- buf:
		default:
			a.dropped.Add(1)
		}
	}
	return len(data), nil
}
func (g *miGroup) start(parent context.Context) *groupStream {
	ctx, cancel := context.WithCancel(parent)
	a := &groupStream{group: g, ctx: ctx, cancel: cancel, audio: make(chan []byte, 8)}
	g.mu.Lock()
	if g.current != nil {
		g.current.cancel()
	}
	g.current, g.status, g.sending = a, "正在查找已选音箱…", false
	g.wg.Add(1)
	g.mu.Unlock()
	go func() {
		defer g.wg.Done()
		msg := a.run()
		a.ready.Store(false)
		if ctx.Err() == nil {
			a.report(msg, false)
		}
	}()
	return a
}

type groupWriter struct {
	remote *localaudio.PCMSink
	local  *stream
	delay  []byte
}

func (w *groupWriter) Write(data []byte) (int, error) {
	if err := w.remote.WritePCM16LE(data); err != nil {
		return 0, err
	}
	if w.local == nil {
		return len(data), nil
	}
	// Shairport advances all PCM for the network path. Restore only the
	// local branch to its previous time, with a buffer scoped to this track.
	if len(w.delay) != 0 {
		w.delay = append(w.delay, data...)
		data = w.delay[:len(data)]
		w.delay = w.delay[len(data):]
	}
	return w.local.Write(data)
}
func (w *groupWriter) Close() error {
	w.remote.Close()
	if w.local != nil {
		return w.local.Close()
	}
	return nil
}
func (g *miGroup) open(t *inputTarget, ctx context.Context, rate, ch int, source string) (func([]byte) error, func(), error) {
	w := &groupWriter{}
	if g.cfg.Local {
		w.local = t.bus.begin(ctx, t.label)
		ctx = w.local.input.Context()
		w.delay = make([]byte, (rate*g.cfg.advance()/1000)*ch*2)
	}
	a := g.start(ctx)
	remote, err := localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{SampleRate: rate, Channels: ch, Source: source, Volume: &t.bus.volume, CustomWriter: a})
	if err != nil {
		a.Close()
		if w.local != nil {
			w.local.Close()
		}
		return nil, nil, err
	}
	w.remote = remote
	sink, err := localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{SampleRate: rate, Channels: ch, Source: source, Volume: &t.gain, CustomWriter: w})
	if err != nil {
		w.Close()
		return nil, nil, err
	}
	return sink.WritePCM16LE, sink.Close, nil
}

func resolveGroup(g groupConfig, found []discovered) (ips, names []string) {
	for _, m := range g.Members {
		for _, d := range found {
			if m.ID == d.ID {
				ips = append(ips, d.IP)
				names = append(names, m.Name)
				break
			}
		}
	}
	return
}
func (a *groupStream) run() string {
	g := a.group
	// Stop the prior sender before starting a new one on the same group.
	g.sendingLock.Lock()
	defer g.sendingLock.Unlock()
	if a.ctx.Err() != nil {
		return ""
	}
	peers, err := g.resolve(a.ctx)
	if err != nil {
		return "搜索失败 · 请检查网卡和组件"
	}
	ips, names := resolveGroup(g.cfg, peers)
	if len(ips) == 0 {
		return "所选音箱离线 · 请检查网络后重新投送"
	}
	a.report("正在连接小爱音箱…", false)
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	args := append([]string{"play", g.host, strconv.Itoa(g.cfg.Delay)}, ips...)
	sender := exec.CommandContext(ctx, groupTool(g.runtime, "group"), args...)
	encoder := exec.CommandContext(ctx, groupTool(g.runtime, "aac"),
		"-hide_banner", "-loglevel", "error", "-nostdin", "-f", "s16le", "-ar", "44100", "-ac", "2",
		"-probesize", "32", "-analyzeduration", "1", "-i", "pipe:0",
		"-c:a", "aac", "-ar", "48000", "-ac", "2", "-b:a", "192k", "-flush_packets", "1", "-f", "adts", "pipe:1")
	input, err := encoder.StdinPipe()
	if err != nil {
		return "无法建立音频管道"
	}
	defer input.Close()
	reader, writer, err := os.Pipe()
	if err != nil {
		return "无法建立编码管道"
	}
	defer reader.Close()
	defer writer.Close()
	encoder.Stdout, sender.Stdin = writer, reader
	messages, err := sender.StdoutPipe()
	if err != nil {
		return "无法读取音箱状态"
	}
	defer messages.Close()
	// The encoder exits on cancellation and closes the ADTS pipe. Give
	// the sender a bounded interval to close its sessions on EOF.
	sender.Cancel = func() error {
		time.AfterFunc(600*time.Millisecond, func() { _ = sender.Process.Kill() })
		return nil
	}
	if sender.Start() != nil {
		return "发送组件未能启动"
	}
	reader.Close()
	ready := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		readProgress(messages, ready, func(mask, lost int) {
			var online []string
			for i, name := range names {
				if mask&(1<<i) != 0 {
					online = append(online, name)
				}
			}
			msg := fmt.Sprintf("发送中 %d/%d · %s", len(online), len(g.cfg.Members), strings.Join(online, "、"))
			if len(online) == 0 {
				msg = "未在发送 · 检查音箱连接或占用"
			}
			if lost > 0 || a.dropped.Load() != 0 {
				msg += " · 有丢帧"
			}
			a.report(msg, len(online) > 0)
		})
	}()
	defer func() {
		cancel()
		<-done
		sender.Wait()
	}()
	if encoder.Start() != nil {
		return "编码器未能启动"
	}
	writer.Close()
	defer func() { cancel(); encoder.Wait() }()
	a.ready.Store(true)
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	timeout := timer.C
	for {
		select {
		case <-ready:
			ready = nil
			timeout = nil
			a.report("已连接 · 等待音频帧", false)
		case <-timeout:
			return "音箱连接超时 · 请重新投送"
		case <-done:
			return "音箱未连接 · 请检查设备支持和占用"
		case <-ctx.Done():
			return ""
		case buf := <-a.audio:
			if _, err := input.Write(buf); err != nil {
				return "编码中断 · 请重新投送"
			}
		}
	}
}

var _ io.WriteCloser = (*groupStream)(nil)
