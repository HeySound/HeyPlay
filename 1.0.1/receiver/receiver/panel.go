package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
)

const prefix = "/app/heyplay"

//go:embed panel.html symbols.html heyplay.svg
var panelAssets embed.FS

var htmlPage = template.Must(template.ParseFS(panelAssets, "panel.html", "symbols.html", "heyplay.svg"))

type choice struct {
	ID, Name string
	Selected bool
}
type model struct {
	Running, Pending, MiPlay, AirPlay, DLNA, Auto, Failed  bool
	Nonce, Revision, Notice, DeviceName, HostName, Problem string
	Message, Active, CSRF                                  string
	Inputs, Outputs                                        []choice
}
type panel struct {
	// Separate lock: a slow or missing system bus cannot block the receivers.
	btMu                             sync.Mutex
	btCheck                          func(context.Context) bluetoothReport
	btLast                           time.Time
	btReport                         bluetoothReport
	mu                               sync.Mutex
	parent                           context.Context
	cfg                              setup
	csrf, message, revision, problem string
	stack                            *stack
	saved                            preferences
	pending                          bool
	inputs                           func(setup) ([]choice, []choice)
	start                            func(context.Context, setup) (*stack, error)
}

func enumerate(cfg setup) ([]choice, []choice) {
	var inputs, outputs []choice
	ifs, _ := net.Interfaces()
	for _, iface := range ifs {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagMulticast == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			ip, _, _ := net.ParseCIDR(addr.String())
			if ip.To4() == nil || !ip.IsPrivate() {
				continue
			}
			inputs = append(inputs, choice{ip.String(), iface.Name + " · " + ip.String(), cfg.host == ip.String()})
		}
	}
	// A page view must not open an ALSA device. Recheck the chosen endpoint
	// at playback time. Stable ALSA card IDs take precedence over indices.
	report := localaudio.Discover(localaudio.DiscoverOptions{
		FFmpegPath: cfg.ffmpeg, RuntimeDir: cfg.runtime,
		ProbeOpen: func(p string) error { return syscall.Access(p, 6) },
	})
	for _, d := range report.Devices {
		if d.PlaybackAccess != "ready" || strings.Contains(strings.ToLower(d.CardID), "pcsp") {
			continue
		}
		label := d.Name
		if d.IsUSB {
			label = "USB · " + label
		}
		outputs = append(outputs, choice{d.ALSAName, fmt.Sprintf("%s (hw:%d,%d)", label, d.CardIndex, d.DeviceIndex), d.ALSAName == cfg.device})
	}
	return inputs, outputs
}
func selected(options []choice, id string) bool {
	n := 0
	for _, o := range options {
		if id != "" && id == o.ID {
			n++
		}
	}
	return n == 1
}
func (p *panel) stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stack != nil {
		p.stack.close()
		p.stack = nil
	}
}

// Revisions belong to the settings and service lifecycle, never the current
// track. Changing tracks must not invalidate an edit in progress.
func (p *panel) revisionLocked() string {
	if p.revision == "" {
		p.revision = rand.Text()
	}
	return p.revision
}

func (p *panel) fail(text string) {
	p.message, p.problem = text, text
}

func (p *panel) disable() {
	p.pending = false
	p.saved.Enabled = false
	p.saved.MiPlay, p.saved.AirPlay, p.saved.DLNA = false, false, false
	p.cfg.mi, p.cfg.air, p.cfg.dl = false, false, false
	p.problem = ""
	p.message = "接收服务已关闭，重启应用也会保持关闭"
	if p.saved.Device != "" {
		if err := persist(p.settingsFile(), p.saved); err != nil {
			if e := os.Remove(p.settingsFile()); e != nil && !errors.Is(e, os.ErrNotExist) {
				p.fail("本次已停止，无法保存关闭状态，请留意重启时可能恢复")
			}
		}
	}
	if p.stack != nil {
		p.stack.close()
		p.stack = nil
	}
}

func (s *stack) protocols() (mi, air, dl bool) {
	return s.mi != nil && s.mi.Alive(), s.ap != nil, s.web != ""
}

const (
	miFailed   = "小米妙播启动失败，请检查 TCP 8899、UDP 55982 和 mDNS 占用"
	airFailed  = "经典 AirPlay 启动失败，请检查 mDNS"
	dlnaFailed = "DLNA 启动失败，请检查 SSDP 和所选网卡"
)

// Only known application diagnostics are public. An unexpected startup error
// may include network addresses, filenames, or media URLs.
func startupProblem(err error) string {
	for _, msg := range strings.Split(err.Error(), "。") {
		switch msg {
		case miFailed, airFailed, dlnaFailed, "请选择有效的局域网地址", "应用目录或播放组件不可用",
			"内置 FFmpeg 未能加载 ALSA，请检查运行库和系统版本", "无效的声卡设备标识":
		default:
			return "接收服务启动失败，请检查网卡、音频设备和端口占用"
		}
	}
	return err.Error()
}

func (p *panel) startOrRestore(cfg setup) (*stack, error) {
	old := p.stack
	if old != nil {
		mi, air, dl := old.protocols()
		if cfg.host == p.cfg.host && cfg.device == p.cfg.device && cfg.mi == mi && cfg.air == air && cfg.dl == dl {
			return old, nil // An automatic restore preference does not affect playback.
		}
		old.close()
		p.stack = nil
	}
	next, err := p.start(p.parent, cfg)
	if err == nil {
		return next, nil
	}
	p.fail(startupProblem(err))
	if old != nil {
		// Re-enumerate after startup: a USB endpoint may have vanished or
		// been replaced while the new receiver was opening.
		h, d := p.inputs(p.cfg)
		if p.saved.Network != "" && p.saved.Output != "" &&
			routeName(h, p.cfg.host) == p.saved.Network && routeName(d, p.cfg.device) == p.saved.Output {
			p.stack, _ = p.start(p.parent, p.cfg)
		}
		if p.stack != nil {
			p.fail(p.problem + "。已恢复原设置")
		} else {
			p.fail(p.problem + "。原服务也无法恢复，请检查设备后重新开启")
		}
	}
	return nil, err
}

// Caller holds p.mu across validation, handover and persistence. A failed
// handover never replaces the last saved route with the rejected one.
func (p *panel) configure(form url.Values) {
	cfg := p.cfg
	cfg.host, cfg.device = form.Get("host"), form.Get("device")
	cfg.auto = form.Get("auto") == "1"
	action := form.Get("action")
	switch action {
	case "start-all":
		// The master switch always enables all supported receivers, regardless
		// of the previously active subset or submitted checkbox values.
		cfg.mi, cfg.air, cfg.dl = true, true, true
	case "route":
		cfg.mi, cfg.air, cfg.dl = false, false, false
	default:
		cfg.mi, cfg.air, cfg.dl = form.Get("miplay") == "1", form.Get("airplay") == "1", form.Get("dlna") == "1"
		if !cfg.mi && !cfg.air && !cfg.dl {
			if action == "quick" {
				// Stopping the last listener also works after a USB unplug.
				p.disable()
			} else {
				p.fail("请至少选择一种接收协议")
			}
			return
		}
	}
	h, d := p.inputs(cfg)
	if !selected(h, cfg.host) || !selected(d, cfg.device) {
		p.fail("网卡或播放端点已变更，请重新选择")
		return
	}
	if action == "route" {
		next := preferenceFor(cfg, h, d)
		next.Enabled = false
		if err := persist(p.settingsFile(), next); err != nil {
			p.fail("无法保存设备设置，请重试")
			return
		}
		p.cfg, p.saved, p.message, p.problem = cfg, next, "设备设置已保存", ""
		return
	}
	s, err := p.startOrRestore(cfg)
	if err != nil {
		return
	}
	p.stack, p.cfg, p.saved = s, cfg, preferenceFor(cfg, h, d)
	p.message, p.problem = s.message, ""
	if cfg.auto && !p.saved.matches(h, d) {
		p.saved.Automatic, p.cfg.auto = false, false
		p.problem = "此输出缺少稳定标识，仅本次启用"
	}
	if err := persist(p.settingsFile(), p.saved); err != nil {
		p.problem = "设置写入失败，重启应用后可能恢复原设置"
	}
}

func (p *panel) control(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if r.ParseForm() != nil || p.csrf == "" || r.PostForm.Get("csrf") != p.csrf || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "请用管理员账号从飞牛重新打开 HeyPlay", 403)
		return
	}
	for _, values := range r.PostForm {
		if len(values) != 1 {
			http.Error(w, "重复的参数，请刷新页面后重试", 400)
			return
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if r.PostForm.Get("rev") != p.revisionLocked() {
		http.Error(w, "设置已变更，请刷新页面后重试", 409)
		return
	}
	switch action := r.PostForm.Get("action"); action {
	case "check-output":
		// Read the endpoint from the running stack, never from a request.
		// Re-check its identity, since a USB slot can be reused after unplug.
		if p.pending || p.stack == nil || p.stack.bus == nil {
			http.Error(w, "请先开启接收服务", 409)
			return
		}
		_, devices := p.inputs(p.cfg)
		msg := "音频输出已变化，请重新选择音箱。"
		if p.saved.Device == p.cfg.device && p.saved.Output != "" && routeName(devices, p.cfg.device) == p.saved.Output {
			msg = p.stack.bus.checkOutput(r.Context())
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{"result": msg})
		return
	case "stop":
		p.disable()
	case "start", "start-all", "apply", "quick", "automatic", "route":
		requiresRunning := action == "apply" || action == "automatic"
		requiresIdle := action == "start" || action == "start-all" || action == "route"
		if p.pending || (requiresRunning && p.stack == nil) || (requiresIdle && p.stack != nil) {
			http.Error(w, "接收状态已变更，请刷新页面后重试", 409)
			return
		}
		for _, key := range []string{"auto", "miplay", "airplay", "dlna"} {
			if v := r.PostForm.Get(key); v != "" && v != "0" && v != "1" {
				http.Error(w, "设置参数无效", 400)
				return
			}
		}
		if action == "automatic" {
			p.setAutomatic(r.PostForm.Get("auto") == "1")
		} else {
			p.configure(r.PostForm)
		}
	default:
		http.Error(w, "未知操作", 400)
		return
	}
	p.revision = rand.Text()
	http.Redirect(w, r, prefix, http.StatusSeeOther)
}

func (p *panel) snapshot() model {
	p.mu.Lock()
	cfg, s := p.cfg, p.stack
	m := model{Auto: cfg.auto, Pending: p.pending,
		CSRF: p.csrf, Revision: p.revisionLocked(), Message: p.message, Problem: p.problem, Running: s != nil}
	p.mu.Unlock()

	m.Inputs, m.Outputs = p.inputs(cfg)
	m.HostName, m.DeviceName = routeName(m.Inputs, cfg.host), routeName(m.Outputs, cfg.device)
	if m.Pending {
		m.MiPlay, m.AirPlay, m.DLNA = cfg.mi, cfg.air, cfg.dl
		if m.Problem == "" {
			m.Notice = "等待上次选定的网卡和音箱就绪"
		}
	}
	var problems []string
	if m.Problem != "" {
		problems = append(problems, m.Problem)
	}
	if s != nil {
		m.MiPlay, m.AirPlay, m.DLNA = s.protocols()
		m.Active = s.bus.active()
		if strings.HasPrefix(m.Active, "声卡写入失败") {
			problems = append(problems, m.Active)
			m.Active = ""
		}
		if cfg.mi && !m.MiPlay {
			if s.mi != nil {
				problems = append(problems, "小米妙播已中断，请刷新后重新开启")
			} else {
				problems = append(problems, miFailed)
			}
		}
		if cfg.air && !m.AirPlay {
			problems = append(problems, airFailed)
		}
		if cfg.dl && !m.DLNA {
			problems = append(problems, dlnaFailed)
		}
		if s.renderer != nil && s.renderer.Snapshot().Error != "" {
			hint := s.music.status()
			if hint == "" {
				hint = "DLNA 请求失败，请检查曲目格式和播放操作，或换一首重试"
			}
			problems = append(problems, hint)
		}
		if m.DeviceName == "" {
			problems = append(problems, "已选声卡离线，请重新连接或选择其他设备")
		}
		if m.HostName == "" {
			problems = append(problems, "已选网卡离线，请重新连接或选择其他网卡")
		}
	}
	m.Problem = strings.Join(problems, "。")
	m.Failed = m.Problem != ""
	if m.Failed {
		m.Message = m.Problem
	}
	return m
}

func (p *panel) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	nonce := rand.Text()
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; connect-src 'self'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'; form-action 'self'; base-uri 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	if r.Method == "GET" && r.URL.Path == prefix+"/health" {
		w.WriteHeader(204)
		return
	}
	if r.Header.Get("X-Trim-Isadmin") != "true" || r.Header.Get("X-Trim-Userid") == "" {
		http.Error(w, "请从飞牛桌面使用管理员账号打开 HeyPlay", 403)
		return
	}
	if r.URL.Path == prefix+"/diagnostics" {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		p.mu.Lock()
		v := playbackView{Source: "服务未开启", Signal: "未收到音频", Output: "未启用", Advice: "请先选择音箱和网卡，开启需要的接收协议。"}
		if p.pending {
			v.Source = "正在恢复"
			v.Advice = "请等待网卡和音箱就绪。"
		}
		if p.stack != nil && p.stack.bus != nil {
			v = p.stack.bus.playback()
		}
		rev := p.revisionLocked()
		p.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(struct {
			playbackView
			Revision string
		}{v, rev})
		return
	}
	if r.URL.Path == prefix+"/bluetooth" {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		p.btMu.Lock()
		if time.Since(p.btLast) >= time.Second {
			check := p.btCheck
			if check == nil {
				check = probeBluetooth
			}
			p.btReport = check(r.Context())
			p.btLast = time.Now()
		}
		report := p.btReport
		p.btMu.Unlock()
		h.Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(report)
		return
	}
	if r.Method == "POST" && r.URL.Path == prefix+"/control" {
		p.control(w, r)
		return
	}
	if r.URL.Path != prefix && r.URL.Path != prefix+"/" && r.URL.Path != prefix+"/state" {
		http.NotFound(w, r)
		return
	}
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	m := p.snapshot()
	if r.URL.Path == prefix+"/state" {
		h.Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"revision": m.Revision, "active": m.Active, "problem": m.Problem,
		})
		return
	}
	m.Nonce = nonce
	h.Set("Content-Type", "text/html; charset=utf-8")
	_ = htmlPage.Execute(w, m)
}

func servePanel(ctx context.Context, status bool) error {
	dest, data := os.Getenv("TRIM_APPDEST"), os.Getenv("TRIM_PKGVAR")
	if !filepath.IsAbs(dest) || filepath.Clean(dest) == "/" {
		return errors.New("invalid application directory")
	}
	socket := filepath.Join(dest, "heyplay.sock")
	if status {
		client := http.Client{Timeout: time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		}}}
		resp, err := client.Get("http://localhost" + prefix + "/health")
		if err != nil {
			return err
		}
		resp.Body.Close()
		if resp.StatusCode != 204 {
			return errors.New("not ready")
		}
		return nil
	}
	if os.Geteuid() == 0 || !filepath.IsAbs(data) || filepath.Clean(data) == "/" {
		return errors.New("expected fnOS package account")
	}
	if fi, err := os.Lstat(socket); err == nil {
		if fi.Mode()&os.ModeSocket == 0 {
			return errors.New("occupied socket path")
		}
		c, err := net.DialTimeout("unix", socket, time.Second)
		if err == nil {
			c.Close()
			return errors.New("already running")
		}
		if !errors.Is(err, syscall.ECONNREFUSED) || os.Remove(socket) != nil {
			return errors.New("socket unavailable")
		}
	}
	syscall.Umask(0077)
	ln, err := net.Listen("unix", socket)
	if err != nil {
		return err
	}
	defer ln.Close()
	root := filepath.Join(dest, "runtime")
	p := &panel{parent: ctx, csrf: rand.Text(), inputs: enumerate, start: startStack, cfg: setup{
		data: data, runtime: root, ffmpeg: filepath.Join(root, "bin", "ffmpeg"), mi: true, air: true, dl: true, auto: true,
	}}
	p.load()
	defer p.stop()
	if p.pending {
		go p.restore(ctx)
	}
	srv := &http.Server{Handler: p, ReadTimeout: 6 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 32768}
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			srv.Close()
		case <-done:
		}
	}()
	defer close(done)
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
