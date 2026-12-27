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
		CSRF: token, Nonce: "preview", Revision: "preview", MiPlay: true, AirPlay: true, DLNA: true, Auto: true,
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
		m.Message = "等待上次选定的网卡和音箱就绪"
	case "running", "playing", "partial":
		m.Running = true
		m.Message = "小米妙播已启动。经典 AirPlay 已启动。DLNA 已启动"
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
			return item.Name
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

func (p *preview) control(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if r.ParseForm() != nil || r.PostForm.Get("csrf") != p.m.CSRF || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "请刷新预览后重试", http.StatusForbidden)
		return
	}
	f := r.PostForm.Get
	m := &p.m
	switch action := f("action"); action {
	case "stop":
		m.Running, m.Pending, m.Active, m.Failed = false, false, "", false
		m.Message = "接收服务已关闭，重启应用也会保持关闭"
	case "automatic":
		if !m.Running {
			http.Error(w, "接收状态已变更", http.StatusConflict)
			return
		}
		m.Auto = f("auto") == "1"
	case "start", "apply":
		if m.Pending || (action == "apply") != m.Running {
			http.Error(w, "请先停止当前接收器", http.StatusConflict)
			return
		}
		next := *m
		next.Inputs = append([]choice(nil), m.Inputs...)
		next.Outputs = append([]choice(nil), m.Outputs...)
		if !selectChoice(next.Inputs, f("host")) || !selectChoice(next.Outputs, f("device")) {
			m.Failed = true
			m.Message = "网卡或播放端点已变更，请重新选择"
			break
		}
		next.MiPlay, next.AirPlay, next.DLNA = f("miplay") == "1", f("airplay") == "1", f("dlna") == "1"
		var status []string
		if next.MiPlay {
			status = append(status, "小米妙播已启动")
		}
		if next.AirPlay {
			status = append(status, "经典 AirPlay 已启动")
		}
		if next.DLNA {
			status = append(status, "DLNA 已启动")
		}
		if len(status) == 0 {
			m.Failed = true
			m.Message = "请至少选择一种接收协议"
			break
		}
		next.Auto, next.Active, next.Failed = f("auto") == "1", "", false
		next.Running = m.Running || action == "start"
		next.Message = "接收设置已保存"
		if next.Running {
			next.Message = strings.Join(status, "。")
		}
		*m = next
	default:
		http.Error(w, "未知操作", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, panelPath, http.StatusSeeOther)
}

func (p *preview) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-preview'; connect-src 'self'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'; form-action 'self'; base-uri 'none'")
	p.mu.Lock()
	defer p.mu.Unlock()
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
	t, err := template.ParseFiles(page)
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

func main() {
	port := flag.Int("port", 18763, "本机预览端口，0 表示自动分配")
	flag.Parse()
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		log.Fatal(err)
	}
	m, _ := preset("idle", hex.EncodeToString(token[:]))
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("HeyPlay 本地模拟预览 http://%s%s?state=idle\n可选状态 %s\n", ln.Addr(), panelPath, states)
	s := http.Server{Handler: &preview{m: m}, ReadTimeout: 6 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 15 * time.Second}
	log.Fatal(s.Serve(ln))
}
