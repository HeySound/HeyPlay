package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash/maphash"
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
	Replaced                                               map[string]bool
	Playing                                                string
	Inventory                                              string
	Group                                                  groupConfig
	GroupStatus                                            string
	Classic                                                bool
	AirLabel                                               string
	Running, Pending, MiPlay, AirPlay, DLNA, Auto, Failed  bool
	Nonce, Revision, Notice, DeviceName, HostName, Problem string
	Message, Active, CSRF                                  string
	Inputs, Outputs                                        []choice
	Volumes                                                []volumeRow
	Routes, RouteLabels                                    routes
}
type panel struct {
	scan     scanResult
	scanning bool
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

// A revision changes on edits, not hotplug or a receiver exiting. Give the
// panel a small, process-local change token without exposing device paths in
// /state. Ignore Selected: it describes the requested route, not the hardware.
var inventorySeed = maphash.MakeSeed()

// Drafts in a partially completed form can outlive a device change. Match
// the individual speaker, including its USB port, without revealing the port.
func (item choice) Identity() string {
	return inventory(nil, []choice{item}, false, false, false)
}

func inventory(inputs, outputs []choice, mi, air, dl bool) string {
	var h maphash.Hash
	h.SetSeed(inventorySeed)
	fmt.Fprintf(&h, "%t %t %t\n", mi, air, dl)
	for _, item := range inputs {
		fmt.Fprintf(&h, "net %q %q\n", item.ID, item.Name)
	}
	for _, item := range outputs {
		fmt.Fprintf(&h, "out %q %q %q\n", item.ID, item.Name, portOf(outputs, item.ID))
	}
	return fmt.Sprintf("%016x", h.Sum64())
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
	return s.mi != nil && s.mi.Alive(), s.ap != nil || s.ap2 != nil && s.ap2.Alive(), s.web != ""
}

const (
	miFailed   = "小米妙播启动失败，请检查 TCP 8899、UDP 55982 和 mDNS 占用"
	airFailed  = "AirPlay 1 启动失败，请检查 mDNS"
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

func (p *panel) startOrRestore(cfg setup, v preferences) (*stack, error) {
	old := p.stack
	if old != nil {
		mi, air, dl := old.protocols()
		if v.sameEndpoints(p.saved) && cfg.group.equal(p.cfg.group) &&
			(!cfg.air || cfg.classic == p.cfg.classic) && cfg.mi == mi && cfg.air == air && cfg.dl == dl {
			return old, nil // An automatic restore preference does not affect playback.
		}
		old.close()
		p.stack = nil
	}
	next, err := p.launch(cfg, v)
	if err == nil {
		return next, nil
	}
	p.fail(startupProblem(err))
	if old != nil {
		// Re-enumerate after startup: a USB endpoint may have vanished or
		// been replaced while the new receiver was opening.
		h, d := p.inputs(p.cfg)
		if p.saved.Network != "" && routeName(h, p.cfg.host) == p.saved.Network {
			previous := p.cfg
			previous.air = previous.air && p.saved.identifies(d, previous.outputFor("airplay"))
			previous.dl = previous.dl && p.saved.identifies(d, previous.outputFor("dlna"))
			previous.mi = previous.mi && p.saved.identifies(d, previous.outputFor("miplay"))
			if previous.air || previous.dl || previous.mi {
				p.stack, _ = p.launch(previous, p.saved)
			}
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
	action := form.Get("action")
	if action != "assign" && action != "group" {
		cfg.host, cfg.device = form.Get("host"), form.Get("device")
		cfg.auto = form.Get("auto") == "1"
	}
	// The old interface may already be gone. Allow the admin to change it
	// without having to open a picker that requires a working interface.
	// Keep identities only. The next stream resolves them on the new LAN.
	if cfg.host != p.cfg.host {
		p.scan = scanResult{}
	}
	switch action {
	case "group":
		group, ok := p.selectedGroup(form)
		if !ok {
			p.fail("组合已过期或选项无效，请重新搜索音箱")
			return
		}
		cfg.group = group
		if group.enabled() {
			cfg.classic = false
		}
		if p.stack == nil {
			cfg.mi, cfg.air, cfg.dl = false, false, false
		}
	case "assign":
		// Changing routes is a single revision-checked edit. Other form
		// values cannot start a listener or change the default or network.
		for _, k := range protocolKeys {
			if !form.Has(k + "_output") {
				p.fail("分配信息不完整，请刷新重试")
				return
			}
		}
		if form.Has("classic") {
			cfg.classic = form.Get("classic") == "1"
		}
		cfg.routes = routes{form.Get("airplay_output"), form.Get("dlna_output"), form.Get("miplay_output")}
		if p.stack == nil {
			cfg.mi, cfg.air, cfg.dl = false, false, false
		}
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
	if form.Has("inventory") {
		var mi, air, dl bool
		if p.stack != nil {
			mi, air, dl = p.stack.protocols()
		}
		if form.Get("inventory") != inventory(h, d, mi, air, dl) {
			p.fail("设备或接收状态已变化，已刷新列表，请重新选择")
			return
		}
	}
	next, ok := p.validateRoutes(cfg, h, d, form)
	if !ok {
		return
	}
	if action == "route" || ((action == "assign" || action == "group") && p.stack == nil) {
		next.Enabled = false
		if err := persist(p.settingsFile(), next); err != nil {
			p.fail("无法保存设备设置，请重试")
			return
		}
		p.cfg, p.saved, p.message, p.problem = cfg, next, "设备设置已保存", ""
		return
	}
	s, err := p.startOrRestore(cfg, next)
	if err != nil {
		return
	}
	p.stack, p.cfg, p.saved = s, cfg, next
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
	case "scan-group":
		p.scanSpeakers(w, r)
		return
	case "volume":
		p.setVolume(w, r)
		return
	case "check-output", "check-all", "test-tone":
		if p.pending || p.stack == nil || p.stack.bus == nil {
			http.Error(w, "请先开启接收服务", 409)
			return
		}
		key := r.PostForm.Get("protocol")
		if key != "" && protocolName(key) == "" {
			http.Error(w, "未知协议", 400)
			return
		}
		var msg string
		if action == "test-tone" {
			msg = p.testTone(r.Context(), key, r.PostForm.Get("mic"))
		} else {
			msg = p.testAudio(r.Context(), key, action == "check-all")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{"result": msg})
		return
	case "stop":
		p.disable()
	case "start", "start-all", "apply", "quick", "automatic", "route", "assign", "group":
		requiresRunning := action == "apply" || action == "automatic"
		requiresIdle := action == "start" || action == "start-all" || action == "route"
		if p.pending || (requiresRunning && p.stack == nil) || (requiresIdle && p.stack != nil) {
			http.Error(w, "接收状态已变更，请刷新页面后重试", 409)
			return
		}
		for _, key := range []string{"auto", "classic", "miplay", "airplay", "dlna"} {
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

// Include only fixed local protocol names in the activity indicator. A title
// or a remote speaker name must never become a badge or device selector.
func (m *model) receiving(source string) {
	var key string
	switch source {
	case "AirPlay 1", "AirPlay 2", "AirPlay 2 · 小爱":
		key = "airplay"
	case "DLNA":
		key = "dlna"
	case "小米妙播":
		key = "miplay"
	default:
		return
	}
	if m.Playing != "" {
		m.Playing += " "
	}
	m.Playing += key
}
func (p *panel) snapshot() model {
	p.mu.Lock()
	cfg, s, saved := p.cfg, p.stack, p.saved
	m := model{Group: cfg.group, GroupStatus: groupStatus(cfg, s), Classic: cfg.classic, Volumes: p.volumeRows(), Auto: cfg.auto, Pending: p.pending, Routes: cfg.routes, RouteLabels: saved.RouteLabels,
		CSRF: p.csrf, Revision: p.revisionLocked(), Message: p.message, Problem: p.problem, Running: s != nil}
	p.mu.Unlock()

	if cfg.classic {
		m.AirLabel = airClassic
	}
	if s != nil && s.airLabel != "" {
		m.AirLabel = s.airLabel
	}
	m.Inputs, m.Outputs = p.inputs(cfg)
	m.HostName, m.DeviceName = routeName(m.Inputs, cfg.host), routeName(m.Outputs, cfg.device)
	if cfg.host == saved.Host && saved.Network != "" && m.HostName != saved.Network {
		m.HostName = ""
		for i := range m.Inputs {
			m.Inputs[i].Selected = false
		}
	}
	for _, key := range protocolKeys {
		if id := cfg.routes.get(key); selected(m.Outputs, id) && !saved.identifies(m.Outputs, id) {
			if m.Replaced == nil {
				m.Replaced = make(map[string]bool)
			}
			m.Replaced[key] = true
		}
	}
	if saved.Device == cfg.device && saved.Output != "" && !saved.identifies(m.Outputs, cfg.device) {
		m.DeviceName = ""
		for i := range m.Outputs {
			m.Outputs[i].Selected = false
		}
	}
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
		playing := 0
		outputs := s.liveOutputs(cfg)
		for _, out := range outputs {
			if out.bus == nil || !saved.identifies(m.Outputs, out.id) {
				problems = append(problems, out.label()+" 的音箱已离线或已变更，请重新分配输出")
				continue
			}
			active := out.bus.active()
			if strings.HasPrefix(active, "声卡写入失败") {
				problems = append(problems, out.label()+" · "+active)
			} else if active != "" {
				playing++
				m.Active = active
				m.receiving(active)
			}
		}
		if s.group != nil && !cfg.group.Local && s.group.active() {
			playing++
			m.Active = "AirPlay 2 · 小爱"
			m.receiving(m.Active)
		}
		if playing > 1 {
			m.Active = fmt.Sprintf("%d 路播放中", playing)
		}
		missing := func(key string) bool {
			if saved.identifies(m.Outputs, cfg.outputFor(key)) {
				return false
			}
			problems = append(problems, protocolName(key)+" 的音箱未就绪，请重新连接后打开该协议")
			return true
		}
		if cfg.mi && !m.MiPlay && !missing("miplay") {
			if s.mi != nil {
				problems = append(problems, "小米妙播已中断，请刷新后重新开启")
			} else {
				problems = append(problems, miFailed)
			}
		}
		if cfg.air && !m.AirPlay && !missing("airplay") {
			if cfg.group.enabled() && !cfg.classic && !cfg.group.Local {
				m.AirLabel = "小爱组合未就绪"
				problems = append(problems, "小爱组合需要 AirPlay 2，请检查时钟服务")
			} else if s.ap2 != nil {
				m.AirLabel = "AirPlay 2 已中断"
				problems = append(problems, "AirPlay 2 已中断，请重新打开 AirPlay 或启用 AirPlay 1 兼容模式")
			} else {
				problems = append(problems, airFailed)
			}
		}
		if cfg.dl && !m.DLNA && !missing("dlna") {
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
			problems = append(problems, "默认音箱已离线或已变化，请重新选择音频输出")
		}
		if m.HostName == "" {
			problems = append(problems, "已选网卡离线，请重新连接或选择其他网卡")
		}
	}
	m.Inventory = inventory(m.Inputs, m.Outputs, m.MiPlay, m.AirPlay, m.DLNA)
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
	if r.URL.Path == prefix+"/group-source" && r.Method == "GET" {
		p.mu.Lock()
		root := p.cfg.runtime
		p.mu.Unlock()
		if !filepath.IsAbs(root) {
			http.NotFound(w, r)
			return
		}
		h.Set("Content-Type", "application/gzip")
		h.Set("Content-Disposition", "attachment; filename=HeyPlay-Group-source.tar.gz")
		http.ServeFile(w, r, filepath.Join(root, "licenses", "HeyPlay-Group-source.tar.gz"))
		return
	}
	if r.URL.Path == prefix+"/diagnostics" {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		key := r.URL.Query().Get("protocol")
		if key != "" && protocolName(key) == "" {
			http.Error(w, "未知协议", 400)
			return
		}
		p.mu.Lock()
		v := p.diagnostic(key)
		p.mu.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(v)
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
		status := map[string]string{"revision": m.Revision, "inventory": m.Inventory, "active": m.Active, "playing": m.Playing, "problem": m.Problem}
		if m.Group.enabled() {
			status["group"] = m.GroupStatus
		}
		_ = json.NewEncoder(w).Encode(status)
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
	socket := filepath.Join(dest, "gateway", "heyplay.sock")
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
