//go:build ignore

// Run from the repo root with go run scripts/preview-panel.go [-port 18763].
// The preview reloads the real template on every GET. All tabs share one
// simulated receiver. A ?state= link resets it. No NAS or sound card is used.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	panelPath = "/app/heyplay"
	page      = "lab/miair/panel.html"
	states    = "idle, pending, running, playing, partial, no-output, multi, multi-playing, disconnected, twins, replaced, interrupted"
)

type choice struct {
	ID, Name string
	Selected bool
}

func (c choice) Identity() string { return c.ID + "/" + c.Name }

type routes struct{ AirPlay, DLNA, MiPlay string }

type previewVolume struct {
	Key, Label string
	Level      int
}
type previewMember struct{ ID, Name, IP string }
type previewGroup struct {
	Members     []previewMember
	Delay, Trim int
	Local       bool
}

var speakers = []previewMember{{"one", "客厅 · 小爱音箱", "192.0.2.80"}, {"two", "书房 · 小爱触屏音箱", "192.0.2.81"}, {"three", "卧室 · Xiaomi Sound", "192.0.2.82"}}

type model struct {
	Replaced    map[string]bool
	Playing     string
	Inventory   string
	Group       previewGroup
	GroupStatus string
	Classic     bool
	AirLabel    string
	Volumes     []previewVolume
	levels      map[string]int

	Running, Pending, MiPlay, AirPlay, DLNA, Auto, Failed  bool
	Nonce, Revision, Notice, DeviceName, HostName, Problem string
	Message, Active, CSRF                                  string
	Inputs, Outputs                                        []choice
	Routes, RouteLabels                                    routes
	// Preview fixture only. Activity is keyed by output, just like diagnostics.
	playing map[string]string
}

func preset(state, token string) (model, bool) {
	// Documentation addresses only. Never enumerate the host's interfaces.
	m := model{Inventory: "preview-" + state, GroupStatus: "将 AirPlay 2 投送到多台小爱",
		levels: make(map[string]int), CSRF: token, Nonce: "preview", Revision: randomID(), Auto: true,
		Inputs: []choice{
			{"192.0.2.24", "eth0 · 192.0.2.24", false},
			{"198.51.100.42", "eth1 · 198.51.100.42", false},
		},
		Outputs: []choice{
			{"plughw:CARD=Speaker,DEV=0", "USB · Audioengine A2+ (hw:2,0)", false},
			{"plughw:CARD=PCH,DEV=0", "内置声卡 · 3.5 mm 模拟输出 (hw:0,0)", false},
			{"plughw:CARD=Studio,DEV=0", "USB · Studio Reference Digital Audio Interface Stereo Line Out 1–2 (hw:4,0)", false},
			{"plughw:CARD=DAC,DEV=0", "USB · FiiO K3 (hw:3,0)", false},
		},
	}
	switch state {
	case "idle", "start", "stopped":
		return m, true
	case "no-output", "empty":
		m.Outputs = nil
		m.Failed = true
		m.Message = "无可用音箱，请检查连接和声卡权限"
		return m, true
	case "interrupted":
		m.Running, m.Failed, m.Message = true, true, "AirPlay 2 已中断，请重新打开 AirPlay 或启用 AirPlay 1 兼容模式"
	case "pending", "starting":
		m.Pending = true
		m.MiPlay, m.AirPlay, m.DLNA = true, true, true
		m.Message = "等待上次选定的网卡和音箱就绪"
	case "running", "playing", "partial", "multi", "multi-playing", "disconnected", "twins", "replaced":
		m.Running = true
		m.MiPlay, m.AirPlay, m.DLNA = true, true, true
		if state == "playing" {
			m.Active = "小米妙播"
			m.Playing = "miplay"
			m.playing = map[string]string{m.Outputs[0].ID: m.Active}
		}
		if state == "twins" {
			m.Outputs[3].Name = "USB · Audioengine A2+ (hw:3,0)"
			m.setRoutes(routes{DLNA: m.Outputs[3].ID})
		}
		if state == "replaced" {
			m.setRoutes(routes{DLNA: m.Outputs[3].ID})
			m.Outputs[3].Name = "USB · Replacement (hw:3,0)"
			m.Replaced = map[string]bool{"dlna": true}
			m.Failed, m.Message = true, "DLNA 的音箱已变化，请重新选择输出"
		}
		if state == "multi" || state == "multi-playing" || state == "disconnected" {
			m.setRoutes(routes{DLNA: m.Outputs[1].ID, MiPlay: m.Outputs[3].ID})
			if state == "multi-playing" {
				m.playing = map[string]string{m.Outputs[0].ID: "AirPlay 1", m.Outputs[1].ID: "DLNA"}
				m.Active = "2 路播放中"
				m.Playing = "airplay dlna"
			}
			if state == "disconnected" {
				m.Outputs = m.Outputs[:3]
				m.Failed = true
				m.Message = "小米妙播音箱离线，请检查连接或重新分配"
			}
		}
		if state == "partial" {
			m.MiPlay = false
			m.Failed = true
			m.Message = "小米妙播启动失败，请检查 TCP 8899、UDP 55982 和 mDNS 占用"
		}
	default:
		return model{}, false
	}
	m.Inputs[0].Selected, m.Outputs[0].Selected = true, true
	return m, true
}

func (m model) volumeDevices() map[string]string {
	ids := map[string]string{}
	if m.Pending {
		return ids
	}
	for _, o := range m.Outputs {
		if o.Selected {
			for k, id := range map[string]string{"airplay": m.Routes.AirPlay, "dlna": m.Routes.DLNA, "miplay": m.Routes.MiPlay} {
				if m.Running && !(k == "airplay" && m.AirPlay || k == "miplay" && m.MiPlay || k == "dlna" && m.DLNA) {
					continue
				}
				if id == "" {
					id = o.ID
				}
				ids[k] = id
			}
		}
	}
	return ids
}

func (m model) volumes() []previewVolume {
	ids := m.volumeDevices()
	rows := []previewVolume{}
	seen := map[string]int{}
	for _, k := range []string{"airplay", "dlna", "miplay"} {
		id := ids[k]
		if id == "" {
			continue
		}
		label := map[string]string{"airplay": "AirPlay", "dlna": "DLNA", "miplay": "小米妙播"}[k]
		if i, ok := seen[id]; ok {
			rows[i].Label += " / " + label
			continue
		}
		n, ok := m.levels[id]
		if !ok {
			n = 30
		}
		seen[id] = len(rows)
		rows = append(rows, previewVolume{k, label, max(n, 0)})
	}
	if len(rows) == 1 {
		rows[0].Label = "音箱音量"
	}
	return rows
}

func (m model) problem() string {
	if m.Failed {
		return m.Message
	}
	return ""
}

func selectedName(items []choice) string {
	for _, item := range items {
		if item.Selected {
			label, _, _ := strings.Cut(item.Name, " (hw:")
			return label
		}
	}
	return ""
}

func selectChoice(items []choice, id string) bool {
	for i := range items {
		if items[i].ID == id {
			for j := range items {
				items[j].Selected = j == i
			}
			return true
		}
	}
	return false
}

type preview struct {
	mu sync.Mutex
	m  model
}

func (m *model) stop() {
	m.Running, m.Pending, m.Active, m.Failed = false, false, "", false
	m.MiPlay, m.AirPlay, m.DLNA = false, false, false
	m.Message = ""
	m.playing = nil
	m.Playing = ""
}

func (m *model) setRoutes(r routes) bool {
	var labels routes
	for _, entry := range []struct {
		id    string
		label *string
	}{
		{r.AirPlay, &labels.AirPlay}, {r.DLNA, &labels.DLNA}, {r.MiPlay, &labels.MiPlay},
	} {
		if entry.id == "" {
			continue
		}
		for _, item := range m.Outputs {
			if item.ID == entry.id {
				*entry.label, _, _ = strings.Cut(item.Name, " (hw:")
				break
			}
		}
		if *entry.label == "" {
			return false
		}
	}
	m.Routes, m.RouteLabels = r, labels
	return true
}

func (m model) diagnostic(protocol string) map[string]any {
	var fallback, current string
	names := map[string]string{}
	for _, item := range m.Outputs {
		names[item.ID] = item.Name
		if item.Selected {
			fallback = item.ID
		}
	}
	inUse := map[string]bool{}
	for _, route := range []struct {
		key, id string
		enabled bool
	}{
		{"airplay", m.Routes.AirPlay, m.AirPlay}, {"dlna", m.Routes.DLNA, m.DLNA}, {"miplay", m.Routes.MiPlay, m.MiPlay},
	} {
		if !m.Running || !route.enabled {
			continue
		}
		if route.id == "" {
			route.id = fallback
		}
		if protocol == route.key || protocol == "" && current == "" {
			current = route.id
		}
		inUse[route.id] = true
	}
	canAll := len(inUse) > 1 && len(m.playing) == 0
	for id := range inUse {
		canAll = canAll && names[id] != ""
	}
	d := map[string]any{
		"Revision": m.Revision, "Source": "等待投送", "Signal": "未收到音频", "Output": "空闲",
		"Device": names[current], "Outputs": len(inUse), "CanCheck": m.Running && m.playing[current] == "" && names[current] != "", "CanCheckAll": canAll,
		"Advice": "确认手机已允许本地网络访问，且与所选网卡同网。",
	}
	if d["CanCheck"] == true {
		level, ok := m.levels[current]
		if !ok {
			level = 30
		}
		d["TestLevel"] = max(0, min(30, level))
		if len(m.Outputs) > 3 {
			d["Microphones"] = []map[string]string{{"Name": "USB · Studio Mic (2,0)", "ID": "demo-usb"}, {"Name": "PCH · Analog (0,0)", "ID": "demo-pch"}}
		}
	}
	switch {
	case !m.Running:
		d["Source"] = "服务未开启"
		d["Advice"] = "请先开启服务。"
	case names[current] == "":
		d["Device"] = "设备离线"
		d["Advice"] = "请检查连接或重新分配。"
	case m.playing[current] != "":
		d["Source"] = m.playing[current]
		d["Signal"] = "有音频信号"
		d["Output"] = "已交给播放组件"
		d["Advice"] = "如果没声音，请核对音箱的 USB 或线路输入、硬件静音和音量。"
	}
	return d
}

func (p *preview) control(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if r.ParseForm() != nil || r.PostForm.Get("csrf") != p.m.CSRF || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "请刷新预览后重试", http.StatusForbidden)
		return
	}
	f := r.PostForm.Get
	m := &p.m
	action := f("action")
	if f("rev") != m.Revision || (m.Pending && action != "stop") ||
		((action == "start" || action == "start-all" || action == "route") && m.Running) ||
		((action == "apply" || action == "automatic") && !m.Running) {
		http.Error(w, "接收状态已变更，请刷新后重试", http.StatusConflict)
		return
	}
	switch action {
	case "scan-group":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(speakers)
		return
	case "group":
		g := previewGroup{Local: f("local") == "1"}
		g.Delay, _ = strconv.Atoi(f("delay"))
		g.Trim, _ = strconv.Atoi(f("trim"))
		for _, id := range strings.Split(f("members"), ",") {
			for _, peer := range speakers {
				if peer.ID == id {
					g.Members = append(g.Members, peer)
				}
			}
		}
		m.Group = g
		m.GroupStatus = "将 AirPlay 2 投送到多台小爱"
		if len(g.Members) > 0 {
			m.Classic = false
			m.AirLabel = "AirPlay 2"
			m.GroupStatus = fmt.Sprintf("已选 %d 台 · 等待 AirPlay 2", len(g.Members))
		}
	case "volume":
		id := m.volumeDevices()[f("protocol")]
		n, err := strconv.Atoi(f("value"))
		old := m.levels[id]
		if old == 0 {
			old = 30
		}
		if old < 0 {
			old = -old
		}
		if id == "" || f("value") != "restore" && (err != nil || n < 0 || n > 100) {
			http.Error(w, "invalid", 400)
			return
		}
		if f("value") == "restore" {
			n = old
		} else if n == 0 {
			n = -old
		}
		m.levels[id] = n
		m.Revision = randomID()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{"revision": m.Revision, "level": max(n, 0)})
		return
	case "check-output", "check-all", "test-tone":
		d := m.diagnostic(f("protocol"))
		if (action != "check-all" && d["CanCheck"] != true) || (action == "check-all" && d["CanCheckAll"] != true) {
			http.Error(w, "not idle", 409)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		result := "模拟检查通过，未访问实际声卡。"
		if action == "test-tone" {
			result = "模拟试听，未实际发声。"
			if f("mic") != "" {
				result = "模拟检测完成，未使用实际麦克风。"
			}
		}
		if action == "check-all" {
			result = fmt.Sprintf("模拟检查通过，共 %d 路，未访问实际声卡。", d["Outputs"])
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"result": result})
		return
	case "stop":
		m.stop()
	case "automatic":
		m.Auto = f("auto") == "1"
	case "assign":
		if selectedName(m.Inputs) == "" || selectedName(m.Outputs) == "" || !m.setRoutes(routes{f("airplay_output"), f("dlna_output"), f("miplay_output")}) {
			m.Failed, m.Message = true, "请重新选择音箱和网卡"
			break
		}
		m.Replaced = nil
		m.Classic = f("classic") == "1"
		if m.Classic {
			m.AirLabel = "AirPlay 1 · 兼容模式"
		} else {
			m.AirLabel = "AirPlay 2"
		}
		m.Active, m.Message, m.Failed, m.playing, m.Playing = "", "", false, nil, ""
	case "start", "start-all", "quick", "apply", "route":
		next := *m
		next.AirPlay, next.DLNA, next.MiPlay = f("airplay") == "1", f("dlna") == "1", f("miplay") == "1"
		switch action {
		case "start-all":
			next.MiPlay, next.AirPlay, next.DLNA = true, true, true
		case "route":
			next.stop()
		}
		if !next.AirPlay && !next.DLNA && !next.MiPlay && action != "route" {
			if action == "quick" {
				m.stop()
			} else {
				m.Failed, m.Message = true, "请至少选择一种接收协议"
			}
			break
		}
		next.Inputs = append([]choice(nil), m.Inputs...)
		next.Outputs = append([]choice(nil), m.Outputs...)
		if !selectChoice(next.Inputs, f("host")) || !selectChoice(next.Outputs, f("device")) || !next.setRoutes(routes{f("airplay_output"), f("dlna_output"), f("miplay_output")}) {
			m.Failed, m.Message = true, "网卡或播放端点已变更，请重新选择"
			break
		}
		next.Classic = f("classic") == "1"
		if next.Classic {
			next.AirLabel = "AirPlay 1 · 兼容模式"
		} else {
			next.AirLabel = "AirPlay 2"
		}
		next.Auto, next.Running = f("auto") == "1", action != "route"
		if f("device_confirm") == "1" {
			for key, id := range map[string]string{"airplay": next.Routes.AirPlay, "dlna": next.Routes.DLNA, "miplay": next.Routes.MiPlay} {
				if next.Replaced[key] && id == f("device") {
					delete(next.Replaced, key)
					delete(next.levels, id)
				}
			}
		}
		next.Active, next.Message, next.Failed, next.playing = "", "", false, nil
		*m = next
	default:
		http.Error(w, "未知操作", http.StatusBadRequest)
		return
	}
	m.Revision = randomID()
	http.Redirect(w, r, panelPath, http.StatusSeeOther)
}

func (p *preview) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-preview'; connect-src 'self'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'; form-action 'self'; base-uri 'none'")
	p.mu.Lock()
	defer p.mu.Unlock()
	if r.Method == "GET" && r.URL.Path == panelPath+"/bluetooth" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"Summary":"未检测到蓝牙","Advice":"本机模拟预览，不查询实际硬件。","Checks":[{"Label":"蓝牙控制器","Detail":"系统未识别到蓝牙控制器","OK":false},{"Label":"BlueZ","Detail":"服务未运行","OK":false},{"Label":"音频接收端","Detail":"尚未确认","OK":false},{"Label":"BlueALSA","Detail":"服务未运行","OK":false}]}`))
		return
	}
	if r.Method == "GET" && r.URL.Path == panelPath+"/diagnostics" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(p.m.diagnostic(r.URL.Query().Get("protocol")))
		return
	}
	if r.Method == "GET" && r.URL.Path == panelPath+"/state" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"revision": p.m.Revision, "inventory": p.m.Inventory, "active": p.m.Active, "playing": p.m.Playing, "problem": p.m.problem(), "group": p.m.GroupStatus,
		})
		return
	}
	if r.Method == "POST" && r.URL.Path == panelPath+"/control" {
		p.control(w, r)
		return
	}
	if r.URL.Path != "/" && r.URL.Path != panelPath && r.URL.Path != panelPath+"/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if state := r.URL.Query().Get("state"); state != "" {
		m, ok := preset(state, p.m.CSRF)
		if !ok {
			http.Error(w, "可用状态为 "+states, http.StatusBadRequest)
			return
		}
		p.m = m
	}
	var out bytes.Buffer
	t, err := template.ParseFiles(page, "lab/miair/symbols.html", "packaging/receiver/icons/heyplay.svg")
	if err == nil {
		m := p.m
		m.DeviceName, m.HostName = selectedName(m.Outputs), selectedName(m.Inputs)
		m.Volumes = m.volumes()
		m.Problem = m.problem()
		if m.Pending {
			m.Notice = m.Message
		}
		err = t.Execute(&out, m)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	out.WriteTo(w)
}

func randomID() string {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		log.Fatal(err)
	}
	return hex.EncodeToString(token[:])
}

func main() {
	port := flag.Int("port", 18763, "本机预览端口，0 表示自动分配")
	flag.Parse()
	m, _ := preset("idle", randomID())
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("HeyPlay 本地模拟预览 http://%s%s?state=idle\n可选状态 %s\n", ln.Addr(), panelPath, states)
	s := http.Server{Handler: &preview{m: m}, ReadTimeout: 6 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 15 * time.Second}
	log.Fatal(s.Serve(ln))
}
