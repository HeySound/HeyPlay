package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BearHero520/miair-plus/internal/airplay"
	"github.com/BearHero520/miair-plus/internal/airplay2"
	"github.com/BearHero520/miair-plus/internal/config"
	"github.com/BearHero520/miair-plus/internal/dlna"
	"github.com/BearHero520/miair-plus/internal/localaudio"
	"github.com/BearHero520/miair-plus/internal/media"
	"github.com/BearHero520/miair-plus/internal/miplay"
)

type setup struct {
	group                               groupConfig
	classic                             bool
	host, device, ffmpeg, runtime, data string
	mi, air, dl, auto                   bool
	routes                              routes
	volumes                             map[string]speakerVolume
	// Captures the saved device identities for this stack. Called without
	// the panel lock, only when lazily opening an ALSA stream.
	verifyDevice func(string) bool
	// Only tests can set quiet. Never fall back to a LAN listener in this mode.
	quiet  bool
	miPort int
}
type stack struct {
	group    *miGroup
	ap2      *airplay2.Receiver
	airLabel string
	cancel   context.CancelFunc
	bus      *audioBus            // default, also used by single-output test stacks
	buses    map[string]*audioBus // immutable after startup
	mi       *miplay.Receiver
	ap       *airplay.Server
	web      string
	dlnaID   string
	music    *musicTransport
	renderer *dlna.Renderer
	message  string
	stop     []func()
}

func (s *stack) busFor(device string) *audioBus {
	if s.buses == nil {
		return s.bus
	}
	// A missing explicit route must never spill into the default speaker.
	return s.buses[device]
}

func (s *stack) close() {
	s.cancel()
	if s.buses == nil && s.bus != nil {
		s.bus.close()
	}
	for _, bus := range s.buses {
		bus.close()
	}
	for i := len(s.stop) - 1; i >= 0; i-- {
		s.stop[i]()
	}
	if s.group != nil {
		s.group.wg.Wait()
	}
}
func (s *stack) listen(ln net.Listener, handler http.Handler, writeTimeout time.Duration) {
	srv := &http.Server{
		Handler: handler, ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 12 * time.Second,
		WriteTimeout: writeTimeout, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 32 << 10,
	}
	s.stop = append(s.stop, func() { srv.Close(); ln.Close() })
	go srv.Serve(ln)
}
func (s *stack) startDLNA(ctx context.Context, c setup, sp config.Speaker) error {
	bus := s.busFor(sp.AudioDevice)
	if bus == nil {
		return errors.New("无效的声卡设备标识")
	}
	proxyLn, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	// Reserve both sockets and start discovery before publishing anything
	// to the stack. Other protocols can keep running if DLNA fails.
	ln, err := net.Listen("tcp4", net.JoinHostPort(c.host, "0"))
	if err != nil {
		proxyLn.Close()
		return err
	}
	id := dlna.UUID(sp.DID)
	if !c.quiet {
		disc := dlna.NewDiscovery(c.host, ln.Addr().(*net.TCPAddr).Port)
		disc.Set([]string{id})
		if err := disc.Start(ctx); err != nil {
			ln.Close()
			proxyLn.Close()
			return err
		}
		s.stop = append(s.stop, disc.Stop)
	}
	proxy := media.NewProxy("http://"+proxyLn.Addr().String(), rand.Text())
	// Preserve access to the underlying transport for idle connection cleanup.
	if tr, ok := proxy.Client.Transport.(*http.Transport); ok {
		s.stop = append(s.stop, tr.CloseIdleConnections)
	}
	s.music = &musicTransport{next: proxy.Client.Transport}
	proxy.Client.Transport = s.music
	s.listen(proxyLn, proxy, 0) // Long-lived, loopback-only media stream.
	ctrl := localaudio.NewController(func() string { return c.ffmpeg }, func() string { return c.runtime }, nil, nil, func() int { return initialSenderVolume })
	ctrl.SetOutput(func(o localaudio.SinkOptions) (io.WriteCloser, error) {
		if dlna.AutomaticNext(o.Startup) {
			return bus.nextDLNA(ctx)
		}
		return bus.begin(ctx, "DLNA"), nil
	})
	s.stop = append(s.stop, ctrl.CloseAll)
	renderer := dlna.NewRenderer(ctx, sp, ctrl, proxy, initialSenderVolume)
	s.stop = append(s.stop, renderer.Close)
	events := dlna.NewEvents(ctx)
	renderer.Notify = func() { events.Changed(renderer) }
	h := &dlna.HTTPHandler{Lookup: func(key string) *dlna.Renderer {
		if key == id {
			return renderer
		}
		return nil
	}, Events: events}
	mux := http.NewServeMux()
	mux.Handle("/dlna/", h)
	s.renderer = renderer
	go renderer.ObserveLocal(ctx, bus.endedNormally)
	s.dlnaID = id
	s.web = ln.Addr().String()
	s.listen(ln, mux, 25*time.Second)
	return nil
}

func miOptions(c setup, bus *audioBus, sp config.Speaker) miplay.Options {
	mi := targetFor(bus, "小米妙播")
	return miplay.Options{
		Host: c.host, Port: c.miPort, Name: room, DeviceType: miplay.DeviceSpeaker,
		Directory: filepath.Join(c.data, "miplay"), FFmpeg: c.ffmpeg,
		InitialVolume: initialSenderVolume, SpeakerDID: sp.DID,
		NoDiscovery: c.quiet, Target: mi, DirectPCM: mi.open,
	}
}

func (s *stack) miReceiverOptions(c setup) miplay.Options {
	dev := c.outputFor("miplay")
	return miOptions(c, s.busFor(dev), c.speaker(dev))
}

const room = "HeyPlay"

func (c setup) speaker(device string) config.Speaker {
	return config.Speaker{DID: "local:heyplay:" + c.host + ":" + device, Name: room, Type: "local", Enabled: true, AudioDevice: device}
}

// Allocate exactly one arbiter per selected ALSA endpoint. The panel resolves
// each override against the same enumeration, so two protocols selecting the
// same card and PCM share one handle, ownership slot and idle timer.
func (c setup) newOutput(ctx context.Context, device string) *audioBus {
	sp := c.speaker(device)
	return newBus(ctx, func(devCtx context.Context) (*localaudio.PCMSink, error) {
		if c.verifyDevice != nil && !c.verifyDevice(device) {
			return nil, errors.New("音频输出已变化，请重新选择音箱")
		}
		if c.quiet {
			return nil, errors.New("device disabled in loopback mode")
		}
		return localaudio.OpenPCMSink(devCtx, localaudio.SinkOptions{
			SampleRate: 44100, Channels: 2, Source: "heyplay", SpeakerDID: sp.DID,
			ALSADevice: device, FFmpegPath: c.ffmpeg, RuntimeDir: c.runtime,
		})
	})
}

func startStack(parent context.Context, c setup) (*stack, error) {
	if !c.mi && !c.air && !c.dl {
		return nil, errors.New("请选择需要启用的接收协议")
	}
	ip := net.ParseIP(c.host)
	if ip.To4() == nil || strings.Contains(c.host, ":") || c.quiet && !ip.IsLoopback() || !c.quiet && !ip.IsPrivate() {
		return nil, errors.New("请选择有效的局域网地址")
	}
	if !filepath.IsAbs(c.data) || c.data == "/" || c.ffmpeg == "" {
		return nil, errors.New("应用目录或播放组件不可用")
	}
	devices := []string{c.device}
	for _, key := range protocolKeys {
		if c.enabled(key) {
			devices = append(devices, c.outputFor(key))
		}
	}
	if !c.quiet {
		for _, device := range devices {
			if err := localaudio.ValidateALSADevice(device); err != nil {
				return nil, err
			}
		}
		if !localaudio.FFmpegSupportsALSA(c.ffmpeg) {
			return nil, errors.New("内置 FFmpeg 未能加载 ALSA，请检查运行库和系统版本")
		}
	}
	ctx, cancel := context.WithCancel(parent)
	s := &stack{cancel: cancel, buses: make(map[string]*audioBus)}
	for _, device := range devices {
		if s.buses[device] == nil {
			b := c.newOutput(ctx, device)
			if level, ok := c.volumes[device]; ok {
				b.volume.Store(int32(level.effective()))
			}
			s.buses[device] = b
		}
	}
	s.bus = s.busFor(c.device)
	var results []string
	count := 0
	if c.mi {
		r, err := miplay.Start(ctx, s.miReceiverOptions(c))
		if err != nil {
			results = append(results, "小米妙播启动失败，请检查 TCP 8899、UDP 55982 和 mDNS 占用")
		} else {
			s.mi = r
			s.stop = append(s.stop, r.Close)
			count++
			results = append(results, "小米妙播已启动")
		}
	}
	if c.air && s.startAir2(ctx, c) {
		count++
		results = append(results, air2Ready+" 已启动")
	} else if c.air && !c.classic && c.group.enabled() && !c.group.Local {
		// A network-only route may never silently start the NAS speaker.
		results = append(results, "小爱组合需要 AirPlay 2，请检查时钟服务")
	} else if c.air && ctx.Err() == nil {
		dev := c.outputFor("airplay")
		sp := c.speaker(dev)
		a := targetFor(s.busFor(dev), "AirPlay 1")
		ap, err := airplay.Start(ctx, c.host, room, sp.DID, c.ffmpeg, a, func(*media.Live) (string, func()) { return "", func() {} }, !c.quiet)
		if err != nil {
			results = append(results, "AirPlay 1 启动失败，请检查 mDNS")
		} else {
			ap.SetDirectPCM(a.open, nil)
			s.ap = ap
			s.stop = append(s.stop, ap.Close)
			count++
			results = append(results, "AirPlay 1 已启动")
		}
	}
	if c.dl {
		if err := s.startDLNA(ctx, c, c.speaker(c.outputFor("dlna"))); err != nil {
			results = append(results, "DLNA 启动失败，请检查 SSDP 和所选网卡")
		} else {
			count++
			results = append(results, "DLNA 已启动")
		}
	}
	s.message = strings.Join(results, "。")
	if count == 0 || parent.Err() != nil {
		s.close()
		return nil, errors.New(s.message)
	}
	return s, nil
}

// Bind a disposable unadvertised MiPlay listener alongside both peers.
// No protocol credentials, discovery broadcast, decoder or speaker needed.
func checkStack(ctx context.Context, ffmpeg string) error {
	d, err := os.MkdirTemp("", "heyplay-test-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(d)
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	s, err := startStack(ctx, setup{host: "127.0.0.1", data: d, ffmpeg: ffmpeg, mi: true, air: true, dl: true, quiet: true, miPort: port})
	if err != nil {
		return err
	}
	defer s.close()
	if s.mi == nil || !s.mi.Alive() || s.ap == nil || s.web == "" {
		return errors.New("one or more listeners unavailable")
	}
	if err := check(s.web, s.dlnaID, s.ap.Port()); err != nil {
		return err
	}
	if s.bus.active() != "" {
		return errors.New("unexpected audio")
	}
	fmt.Println("OK: MiPlay TCP listener alongside DLNA and classic AirPlay, discovery disabled")
	return nil
}
