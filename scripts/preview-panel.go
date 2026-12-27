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
	"strings"
	"sync"
	"time"
)

const (
	panelPath = "/app/heyplay"
	page      = "lab/miair/panel.html"
	states    = "idle, pending, running, playing, partial, no-output"
)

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

func preset(state, token string) (model, bool) {
	// Documentation addresses only. Never enumerate the host's interfaces.
	m := model{
		CSRF: token, Nonce: "preview", Revision: randomID(), Auto: true,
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
		m.Message = "未找到可用的音频输出，请检查 USB 音箱连接和声卡权限"
		return m, true
	case "pending", "starting":
		m.Pending = true
		m.MiPlay, m.AirPlay, m.DLNA = true, true, true
		m.Message = "等待上次选定的网卡和音箱就绪"
	case "running", "playing", "partial":
		m.Running = true
		m.MiPlay, m.AirPlay, m.DLNA = true, true, true
		if state == "playing" {
			m.Active = "小米妙播"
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
	case "check-output":
		if !m.Running || m.Active != "" {
			http.Error(w, "not idle", 409)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{"result": "模拟检查通过，未访问实际声卡。"})
		return
	case "stop":
		m.stop()
	case "automatic":
		m.Auto = f("auto") == "1"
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
		if !selectChoice(next.Inputs, f("host")) || !selectChoice(next.Outputs, f("device")) {
			m.Failed, m.Message = true, "网卡或播放端点已变更，请重新选择"
			break
		}
		next.Auto, next.Running = f("auto") == "1", action != "route"
		next.Active, next.Message, next.Failed = "", "", false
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
		d := map[string]any{"Revision": p.m.Revision, "Source": "等待投送", "Signal": "未收到音频", "Output": "空闲", "CanCheck": p.m.Running && p.m.Active == "", "Advice": "确认手机已允许本地网络访问，且与所选网卡同网。"}
		if !p.m.Running {
			d["Source"] = "服务未开启"
			d["Advice"] = "请先开启服务。"
		}
		if p.m.Active != "" {
			d["Source"] = p.m.Active
			d["Signal"] = "有音频信号"
			d["Output"] = "已交给播放组件"
			d["Advice"] = "如果没声音，请核对音箱的 USB 或线路输入、硬件静音和音量。软件音量上限为 30%。"
		}
		_ = json.NewEncoder(w).Encode(d)
		return
	}
	if r.Method == "GET" && r.URL.Path == panelPath+"/state" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"revision": p.m.Revision, "active": p.m.Active, "problem": p.m.problem(),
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
