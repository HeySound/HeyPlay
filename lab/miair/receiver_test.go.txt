package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/config"
	"github.com/BearHero520/miair-plus/internal/localaudio"
	"github.com/BearHero520/miair-plus/internal/miplay"
)

type sampleWriter struct{ bytes.Buffer }

func (*sampleWriter) Close() error { return nil }

func TestMiPlayHandoff(t *testing.T) {
	var launches atomic.Int32
	ctx := t.Context()
	samples := new(sampleWriter)
	b := newBus(ctx, func(ctx context.Context) (*localaudio.PCMSink, error) {
		launches.Add(1)
		return localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{SampleRate: 44100, Channels: 2, CustomWriter: samples})
	})
	defer b.close()
	mi := miOptions(setup{quiet: true, data: t.TempDir()}, b, config.Speaker{DID: "local:test"})
	if !mi.NoDiscovery || mi.DeviceType != miplay.DeviceSpeaker || mi.DirectPCM == nil || mi.Publish != nil {
		t.Fatal("unexpected receiver settings")
	}
	raw := []byte{0, 64, 0, 64}
	d := b.begin(ctx, "DLNA")
	if _, err := d.Write(raw); err != nil {
		t.Fatal(err)
	}
	write, release, err := mi.DirectPCM(ctx, 44100, 2, "miplay")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if b.active() != "DLNA" {
		t.Fatal("MiPlay took over before data")
	}
	mi.Target.SetVolume(ctx, 100)
	if err := write(raw); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write(raw); !errors.Is(err, io.ErrClosedPipe) || b.active() != "小米妙播" {
		t.Fatal("failed handoff")
	}
	if peak := int(samples.Bytes()[5]); peak == 0 || peak > 19 {
		t.Fatalf("unexpected capped peak %d", peak)
	}
	mi.Target.SetVolume(ctx, 0)
	if err := write(raw); err != nil || !bytes.Equal(samples.Bytes()[8:12], make([]byte, 4)) {
		t.Fatal("mute")
	}
	ap := targetFor(b, "AirPlay 1")
	send, finish, err := ap.open(ctx, 44100, 2, "airplay")
	if err != nil {
		t.Fatal(err)
	}
	defer finish()
	if err := send(raw); err != nil {
		t.Fatal(err)
	}
	release()
	mi.Target.EndAirPlay(ctx)
	mi.Target.SetVolume(ctx, 0)
	if err := send(raw); err != nil || b.active() != "AirPlay 1" || launches.Load() != 1 || samples.Len() != 20 || samples.Bytes()[17] == 0 {
		t.Fatal("late MiPlay event affected successor")
	}
}

func TestFailedDLNAStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	s := &stack{cancel: cancel, bus: newBus(ctx, nil)}
	defer s.close()
	if err := s.startDLNA(ctx, setup{host: "::1", quiet: true}, config.Speaker{}); err == nil {
		t.Fatal("IPv6 address accepted for a tcp4-only listener")
	}
	if s.music != nil || s.renderer != nil || s.web != "" || len(s.stop) != 0 {
		t.Fatal("failed DLNA start left active components behind")
	}
}

func TestOccupiedMiPlayPort(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	cfg := setup{host: "127.0.0.1", data: t.TempDir(), quiet: true, miPort: ln.Addr().(*net.TCPAddr).Port, mi: true, air: true, dl: true, ffmpeg: "/dev/null/disabled"}
	s, err := startStack(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	if s.mi != nil || s.ap == nil || s.web == "" || !strings.Contains(s.message, "小米妙播启动失败") {
		t.Fatal(s.message)
	}
	if err := check(s.web, s.dlnaID, s.ap.Port()); err != nil {
		t.Fatal(err)
	}
	cfg.dl, cfg.air = false, false
	if only, err := startStack(t.Context(), cfg); err == nil {
		only.close()
		t.Fatal("busy receiver reported success")
	}
}

func TestPanelAndMiPlayLifecycle(t *testing.T) {
	tmp := t.TempDir()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	cfg := setup{ffmpeg: "/dev/null/disabled", quiet: true, miPort: port, data: tmp, mi: true}
	p := &panel{parent: t.Context(), cfg: cfg, csrf: "testing", inputs: func(c setup) ([]choice, []choice) {
		return []choice{{"127.0.0.1", "Lab", c.host != ""}}, []choice{{"test", "<Audio>", c.device != ""}}
	}, start: startStack}
	defer p.stop()
	req := func(admin bool, f url.Values, want int) string {
		r := httptest.NewRequest("GET", prefix, nil)
		if f != nil {
			r = httptest.NewRequest("POST", prefix+"/control", strings.NewReader(f.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if admin {
			r.Header.Set("X-Trim-Userid", "1000")
			r.Header.Set("X-Trim-Isadmin", "true")
		}
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got %d want %d", w.Code, want)
		}
		return w.Body.String()
	}
	req(false, nil, 403)
	if s := req(true, nil, 200); !strings.Contains(s, "&lt;Audio&gt;") || !strings.Contains(s, "开启服务") || p.stack != nil {
		t.Fatal("invalid idle page")
	}
	f := url.Values{"host": {"127.0.0.1"}, "device": {"test"}, "miplay": {"1"}, "action": {"start"}}
	req(true, f, 403)
	f.Set("csrf", "testing")
	req(false, f, 403)
	req(true, f, 409) // Missing revision.
	f.Set("rev", p.snapshot().Revision)
	f.Set("device", "unknown")
	req(true, f, 303)
	if p.stack != nil {
		t.Fatal("unlisted device")
	}
	f.Set("device", "test")
	for i := 0; i < 2; i++ {
		f.Set("rev", p.snapshot().Revision)
		f.Set("action", "start")
		req(true, f, 303)
		if p.stack == nil || p.stack.mi == nil || !p.stack.mi.Alive() || p.stack.web != "" || p.stack.ap != nil {
			t.Fatal(p.message)
		}
		req(true, f, 409)
		if text := req(true, nil, 200); !strings.Contains(text, "停止服务") || !strings.Contains(p.snapshot().Message, "小米妙播已启动") || p.snapshot().Failed {
			t.Fatal("missing status")
		}
		f.Set("rev", p.snapshot().Revision)
		f.Set("action", "stop")
		req(true, f, 303)
		if p.stack != nil {
			t.Fatal("failed to stop")
		}
		test, err := net.Listen("tcp4", addr)
		if err != nil {
			t.Fatal(err)
		}
		test.Close()
	}
	if fi, err := os.Stat(tmp + "/miplay"); err != nil || fi.Mode().Perm()&0077 != 0 {
		t.Fatal("receiver state is not private")
	}
}

func TestInvalidNetwork(t *testing.T) {
	for _, host := range []string{"0.0.0.0", "::", "127.0.0.1", "8.8.8.8", "invalid"} {
		if s, err := startStack(t.Context(), setup{host: host, mi: true, ffmpeg: "/dev/null/disabled", data: t.TempDir()}); err == nil {
			s.close()
			t.Fatal("unexpected listener on " + host)
		}
	}
}

func TestPanelAutoRestore(t *testing.T) {
	const dev = "plughw:CARD=DAC,DEV=0"
	ctx := t.Context()
	data := t.TempDir()
	var calls int
	live := false
	fresh := func() *panel {
		p := &panel{cfg: setup{data: data, mi: true, air: true, dl: true, auto: true}, parent: ctx, csrf: "lab",
			inputs: func(c setup) ([]choice, []choice) {
				nic := []choice{{"127.0.0.1", "Lab", true}}
				if !live {
					return nic, []choice{{"plughw:CARD=HDMI,DEV=0", "HDMI", false}}
				}
				return nic, []choice{{dev, "DAC (hw:3,0)", true}}
			}, start: func(ctx context.Context, c setup) (*stack, error) {
				if c.device != dev || !c.mi || !c.air || !c.dl || !c.auto || c.host != "127.0.0.1" {
					t.Fatal("wrong saved choices")
				}
				calls++
				child, cancel := context.WithCancel(ctx)
				return &stack{cancel: cancel, bus: newBus(child, nil)}, nil
			}}
		p.load()
		return p
	}
	submit := func(p *panel, action string) {
		form := url.Values{"csrf": {"lab"}, "rev": {p.snapshot().Revision}, "action": {action}, "device": {dev}, "host": {"127.0.0.1"}, "auto": {"1"}, "airplay": {"1"}, "dlna": {"1"}, "miplay": {"1"}}
		req := httptest.NewRequest("POST", prefix+"/control", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Trim-Isadmin", "true")
		req.Header.Set("X-Trim-Userid", "9")
		result := httptest.NewRecorder()
		p.ServeHTTP(result, req)
		if result.Code != 303 {
			t.Fatal("control", result.Code)
		}
	}
	p := fresh()
	if p.pending || p.stack != nil || !p.cfg.mi || !p.cfg.air || !p.cfg.dl || !p.cfg.auto {
		t.Fatal("unsafe first boot")
	}
	live = true
	submit(p, "start")
	if p.stack == nil || calls != 1 {
		t.Fatal("cannot start")
	}
	st, e := os.Stat(p.settingsFile())
	if e != nil || st.Mode().Perm() != 0600 {
		t.Fatal("settings permissions")
	}
	p.stop() // system restart must preserve opt-in
	live = false
	reboot := fresh()
	if !reboot.pending || reboot.restoreOnce(false) || calls != 1 {
		t.Fatal("switched output or stopped retrying")
	}
	beforeRestore := reboot.snapshot().Revision
	live = true
	if !reboot.restoreOnce(false) || beforeRestore == reboot.snapshot().Revision || reboot.stack == nil || reboot.pending || calls != 2 {
		t.Fatal("not restored")
	}
	reboot.stop()
	pending := fresh()
	submit(pending, "stop")
	if !pending.restoreOnce(false) || calls != 2 || fresh().pending {
		t.Fatal("manual stop failed to override reboot")
	}
	v := reboot.saved
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.settingsFile(), append(raw, []byte("\n{}")...), 0600); err != nil {
		t.Fatal(err)
	}
	if invalid := fresh(); invalid.pending || invalid.problem == "" {
		t.Fatal("accepted trailing settings and scheduled an automatic start")
	}
	if v.matches([]choice{{v.Host, "other", true}}, []choice{{dev, "DAC", true}}) || v.matches([]choice{{v.Host, v.Network, true}}, []choice{{dev, "Another speaker", true}}) {
		t.Fatal("accepted changed endpoint")
	}
	v.Automatic = false
	if persist(p.settingsFile(), v) != nil || fresh().pending {
		t.Fatal("ignored opt-out")
	}
	if os.WriteFile(p.settingsFile(), []byte("{"), 0600) != nil || fresh().pending {
		t.Fatal("bad settings")
	}
}

func TestPanelSettingsAndState(t *testing.T) {
	const dev = "plughw:CARD=DAC,DEV=0"
	const other = "plughw:CARD=PCH,DEV=0"
	const host = "192.0.2.5"
	const leak = "https://fixture.invalid/music?private=1"
	starts, stops := 0, 0
	failNew, failOld := false, false
	p := &panel{parent: t.Context(), csrf: "test-csrf", cfg: setup{data: t.TempDir(), dl: true},
		inputs: func(c setup) ([]choice, []choice) {
			return []choice{{host, "eth0 · " + host, c.host == host}}, []choice{
				{dev, "USB · DAC (hw:2,0)", c.device == dev}, {other, "PCH (hw:0,0)", c.device == other},
			}
		}, start: func(ctx context.Context, c setup) (*stack, error) {
			starts++
			if c.device == other && failNew || c.device == dev && failOld {
				return nil, errors.New("failed " + leak)
			}
			child, cancel := context.WithCancel(ctx)
			s := &stack{cancel: cancel, bus: newBus(child, nil), web: leak, message: "DLNA 已启动"}
			s.stop = []func(){func() { stops++ }}
			if c.mi {
				s.message = "小米妙播启动失败。DLNA 已启动"
			}
			return s, nil
		}}
	defer p.stop()

	request := func(path, user string, form url.Values, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", prefix+path, nil)
		if form != nil {
			r = httptest.NewRequest("POST", prefix+path, strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		r.Header.Set("X-Trim-Isadmin", "true")
		if user != "" {
			r.Header.Set("X-Trim-Userid", user)
		}
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s returned %d, want %d", r.Method, path, w.Code, want)
		}
		return w
	}
	if !strings.Contains(request("/state", "", nil, 403).Body.String(), "管理员") {
		t.Fatal("missing admin hint")
	}
	request("/state", "42", url.Values{}, 405)
	calls := 0
	p.btCheck = func(ctx context.Context) bluetoothReport {
		calls++
		return bluetoothReport{Summary: "未检测到蓝牙", Checks: []bluetoothCheck{{Label: "蓝牙控制器", Detail: "设备不可用"}}}
	}
	request("/bluetooth", "", nil, 403)
	request("/bluetooth", "42", url.Values{}, 405)
	if calls != 0 {
		t.Fatal("invalid request probed hardware")
	}
	beforeBT := p.snapshot()
	for range 2 {
		report := request("/bluetooth", "42", nil, 200)
		body := report.Body.String()
		if !strings.Contains(body, "未检测到蓝牙") || strings.Contains(body, p.csrf) || strings.Contains(body, host) || strings.Contains(body, dev) {
			t.Fatal("unexpected bluetooth status")
		}
	}
	if calls != 1 || p.snapshot().Revision != beforeBT.Revision || starts != 0 || stops != 0 {
		t.Fatal("bluetooth check altered receiver or bypassed cooldown")
	}
	idle := p.snapshot()
	var last string
	for i := 0; i < 2; i++ {
		w := request("", "42", nil, 200)
		page := w.Body.String()
		if !strings.Contains(page, "蓝牙接收") || !strings.Contains(page, "重新检测") || strings.Contains(page, "模拟手机请求") || strings.Contains(page, "确认配对") || !strings.Contains(page, "</html>") {
			t.Fatal("invalid hardware-check panel")
		}
		if !strings.Contains(page, `id="hp-outer"`) || !strings.Contains(page, `id="hp-inner"`) || strings.Contains(page, "ZgotmplZ") {
			t.Fatal("embedded wireless icon missing or invalid")
		}
		csp := w.Header().Get("Content-Security-Policy")
		_, rest, _ := strings.Cut(csp, "script-src 'nonce-")
		nonce, _, _ := strings.Cut(rest, "'")
		if nonce == "" || nonce == last || !strings.Contains(csp, "connect-src 'self'") ||
			!strings.Contains(w.Body.String(), "nonce=\""+nonce+"\"") || !strings.Contains(w.Body.String(), idle.Revision) {
			t.Fatal("missing or reused script nonce, connect policy, or settings revision")
		}
		last = nonce
	}
	state := func() map[string]string {
		t.Helper()
		w := request("/state", "42", nil, 200)
		var fields map[string]string
		if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") ||
			json.Unmarshal(w.Body.Bytes(), &fields) != nil || len(fields) != 5 || fields["inventory"] == "" ||
			fields["revision"] == "" || strings.Contains(w.Body.String(), "fixture.invalid") ||
			strings.Contains(w.Body.String(), p.csrf) || strings.Contains(w.Body.String(), host) {
			t.Fatal("unexpected state response")
		}
		return fields
	}
	f := url.Values{"csrf": {p.csrf}, "host": {host}, "device": {dev}, "dlna": {"1"}}
	post := func(action string, want int) {
		t.Helper()
		f.Set("rev", state()["revision"])
		f.Set("action", action)
		request("/control", "42", f, want)
	}
	post("apply", 409)
	post("automatic", 409)
	post("start", 303)
	first := p.stack
	m := p.snapshot()
	if !m.Running || m.Failed || m.Problem != "" || m.DeviceName != "USB · DAC" || m.HostName != "eth0 · "+host || m.Revision == idle.Revision {
		t.Fatal("wrong running model")
	}
	post("start", 409)
	f.Set("auto", "1")
	post("automatic", 303)
	if p.stack != first || starts != 1 || stops != 0 || !p.saved.Automatic || p.snapshot().Failed {
		t.Fatal("automatic restore edit interrupted the receiver")
	}
	stale := f.Get("rev")
	f.Set("action", "stop")
	request("/control", "42", f, 409)
	if p.stack != first || state()["revision"] == stale {
		t.Fatal("stale tab stopped current receiver")
	}
	f.Del("dlna")
	post("apply", 303)
	if p.stack != first || !strings.Contains(state()["problem"], "至少") {
		t.Fatal("empty protocols interrupted receiver")
	}
	f.Set("dlna", "1")
	f.Set("device", "unlisted")
	post("apply", 303)
	if p.stack != first || stops != 0 || !p.snapshot().Failed {
		t.Fatal("invalid output interrupted receiver")
	}
	f.Set("device", other)
	failNew = true
	post("apply", 303)
	if p.stack == nil || p.stack == first || starts != 3 || stops != 1 || p.saved.Device != dev ||
		p.cfg.device != dev || !strings.Contains(state()["problem"], "已恢复原设置") {
		t.Fatal("did not restore the previous receiver")
	}
	cold := &panel{cfg: setup{data: p.cfg.data}}
	cold.load()
	if cold.cfg.device != dev || !cold.pending {
		t.Fatal("rejected configuration persisted")
	}
	failNew = false
	post("apply", 303)
	if starts != 4 || stops != 2 || p.cfg.device != other || state()["problem"] != "" {
		t.Fatal("failed to switch output")
	}
	f.Set("miplay", "1")
	post("apply", 303)
	m = p.snapshot()
	if starts != 5 || stops != 3 || !m.Running || m.MiPlay || !m.DLNA || !m.Failed ||
		!strings.Contains(m.Problem, "小米妙播") || strings.Contains(m.Problem, "已启动") {
		t.Fatal("partial start discarded working protocols or hid the error")
	}
	f.Del("miplay")
	f.Del("auto")
	post("automatic", 303)
	cold = &panel{cfg: setup{data: p.cfg.data}}
	cold.load()
	if starts != 5 || stops != 3 || p.cfg.auto || p.saved.Automatic || cold.pending ||
		!cold.cfg.mi || !cold.cfg.dl || cold.cfg.device != other || !strings.Contains(state()["problem"], "小米妙播") {
		t.Fatal("automatic restore edit restarted service or forgot unavailable protocol")
	}
	f.Set("miplay", "1") // still checked on a tab opened before the failure
	f.Set("auto", "1")
	post("automatic", 303)
	if starts != 5 || stops != 3 || !p.cfg.auto || !p.saved.MiPlay {
		t.Fatal("stale protocol list caused a restart")
	}
	f.Del("miplay")
	post("apply", 303) // explicitly remove the unavailable protocol
	if starts != 5 || stops != 3 || p.saved.MiPlay || !p.saved.DLNA {
		t.Fatal("explicit protocol edit failed")
	}
	b := p.stack.bus
	b.source = b.begin(t.Context(), "DLNA")
	before := state()
	if before["active"] != "DLNA" || before["playing"] != "dlna" || before["problem"] != "" {
		t.Fatal("missing current protocol")
	}
	b.lastError = true
	if now := state(); now["active"] != "" || now["playing"] != "" || now["problem"] == "" || now["revision"] != before["revision"] {
		t.Fatal("output failure leaked into protocol name or invalidated settings")
	}
	f.Set("device", dev)
	failOld, failNew = true, true
	post("apply", 303)
	if p.stack != nil || p.saved.Device != other || !strings.Contains(state()["problem"], "无法恢复") {
		t.Fatal("rollback failure reported as active or overwrote settings")
	}
}

// Exercise the master switch and individual toggles with real loopback
// listeners (no discovery and no audio device) and reload the saved state.
func TestPanelMasterAndQuickControls(t *testing.T) {
	const host, dev = "127.0.0.1", "plughw:CARD=DAC,DEV=0"
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	cfg := setup{ffmpeg: "/dev/null/disabled", quiet: true, miPort: port, data: t.TempDir(), mi: true, air: true, dl: true, auto: true}
	devAvailable := true
	fresh := func() *panel {
		p := &panel{parent: t.Context(), cfg: cfg, csrf: "lab", inputs: func(c setup) ([]choice, []choice) {
			nic := []choice{{host, "Lab", c.host == host}}
			if !devAvailable {
				return nic, nil
			}
			return nic, []choice{{dev, "USB · DAC (hw:2,0)", c.device == dev}}
		}, start: startStack}
		p.load()
		return p
	}
	p := fresh()
	defer p.stop()
	f := url.Values{"csrf": {"lab"}, "host": {host}, "device": {dev}, "auto": {"1"}}
	post := func(action string, want int) {
		t.Helper()
		f.Set("rev", p.snapshot().Revision)
		f.Set("action", action)
		req := httptest.NewRequest("POST", prefix+"/control", strings.NewReader(f.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Trim-Isadmin", "true")
		req.Header.Set("X-Trim-Userid", "9")
		w := httptest.NewRecorder()
		p.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s: got %d, want %d", action, w.Code, want)
		}
	}
	check := func(p *panel, air, dl, mi bool) {
		t.Helper()
		m := p.snapshot()
		if m.Running != (air || dl || mi) || m.Pending || m.AirPlay != air || m.DLNA != dl || m.MiPlay != mi || m.Failed {
			t.Fatalf("unexpected state: running %t, pending %t, air %t dl %t mi %t, %s", m.Running, m.Pending, m.AirPlay, m.DLNA, m.MiPlay, m.Problem)
		}
	}
	check(p, false, false, false)
	f.Set("device", "stale")
	post("route", 303)
	if !p.snapshot().Failed || p.saved.Device != "" {
		t.Fatal("stored unknown device")
	}
	f.Set("device", dev)
	post("route", 303)
	check(p, false, false, false)
	cold := fresh()
	check(cold, false, false, false)
	if cold.cfg.host != host || cold.cfg.device != dev || !cold.cfg.auto || cold.saved.Enabled {
		t.Fatal("lost idle route")
	}
	post("start-all", 303)
	check(p, true, true, true)
	post("start-all", 409)
	post("route", 409)
	f.Set("dlna", "1")
	post("quick", 303)
	check(p, false, true, false)
	if cold = fresh(); !cold.pending || !cold.cfg.dl || cold.cfg.mi || cold.cfg.air {
		t.Fatal("did not save current subset")
	}
	f.Del("dlna")
	devAvailable = false
	post("quick", 303)
	devAvailable = true
	check(p, false, false, false)
	cold = fresh()
	check(cold, false, false, false)
	if cold.cfg.device != dev || !cold.cfg.auto || cold.saved.Enabled {
		t.Fatal("stopping last listener lost settings")
	}
	f.Set("airplay", "1")
	post("quick", 303)
	check(p, true, false, false)
	post("stop", 303)
	check(p, false, false, false)
	check(fresh(), false, false, false)
	post("start-all", 303)
	check(p, true, true, true)
}

func TestRetryPlaybackProbe(t *testing.T) {
	path := t.TempDir() + "/ffmpeg"
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if localaudio.FFmpegSupportsALSA(path) {
		t.Fatal("failed launch considered ready")
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho ' E alsa ALSA output'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if !localaudio.FFmpegSupportsALSA(path) {
		t.Fatal("startup failure cached forever")
	}
}

func TestPlaybackDiagnostics(t *testing.T) {
	ctx := t.Context()
	var opens int
	w := new(sampleWriter)
	b := newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) {
		opens++
		return localaudio.OpenPCMSink(c, localaudio.SinkOptions{CustomWriter: w, Channels: 2, SampleRate: 44100})
	})
	defer b.close()
	if v := b.playback(); !v.CanCheck || v.Signal != "未收到音频" || opens != 0 {
		t.Fatal(v)
	}
	if result := b.checkOutput(ctx); result != checkOK || opens != 1 || w.Len() != 6615*4 || !bytes.Equal(w.Bytes(), make([]byte, 6615*4)) || b.active() != "" || b.received != "" {
		t.Fatalf("invalid silent probe: %s, %d", result, w.Len())
	}
	if b.checkOutput(ctx) == checkOK || opens != 1 {
		t.Fatal("rate limit missing")
	}
	d := b.begin(ctx, "DLNA")
	defer d.Close()
	if _, err := d.Write([]byte{0, 1, 0, 0}); err != nil {
		t.Fatal(err)
	}
	if v := b.playback(); v.CanCheck || v.Source != "DLNA" || v.Signal != "有音频信号" || b.checkOutput(ctx) != checkBusy || opens != 2 {
		t.Fatal(v)
	}
	a := b.begin(ctx, "AirPlay 1")
	defer a.Close()
	if _, err := a.Write(make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	if v := b.playback(); v.Source != "AirPlay 1" || v.Signal != "收到静音数据" || v.CanCheck {
		t.Fatal(v)
	}
	a.Close()
	if v := b.playback(); !strings.HasPrefix(v.Source, "上次") || v.CanCheck {
		t.Fatal(v)
	}
}

func TestPlaybackDiagnosticGateway(t *testing.T) {
	ctx := t.Context()
	const id = "plughw:CARD=USB,DEV=0"
	opens := 0
	b := newBus(ctx, func(context.Context) (*localaudio.PCMSink, error) {
		opens++
		return nil, errors.New("private driver message")
	})
	defer b.close()
	available := true
	p := &panel{parent: ctx, csrf: "csrf-check", revision: "v1", cfg: setup{device: id}, saved: preferences{Device: id, Output: "USB"}, stack: &stack{bus: b},
		inputs: func(c setup) ([]choice, []choice) {
			if !available {
				return nil, nil
			}
			return nil, []choice{{id, "USB (hw:1,0)", true}}
		}}
	request := func(method, path, csrf, revision string, auth bool, code int) string {
		t.Helper()
		form := url.Values{"action": {"check-output"}, "csrf": {csrf}, "rev": {revision}, "device": {"other"}}
		r := httptest.NewRequest(method, prefix+path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if auth {
			r.Header.Set("X-Trim-Isadmin", "true")
			r.Header.Set("X-Trim-Userid", "42")
		}
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		body := w.Body.String()
		if w.Code != code || strings.Contains(body, "private driver") || strings.Contains(body, "csrf-check") || strings.Contains(body, id) {
			t.Fatalf("diagnostic reply %d %s", w.Code, body)
		}
		return body
	}
	request("GET", "/diagnostics", "", "", false, 403)
	request("POST", "/diagnostics", "", "", true, 405)
	if !strings.Contains(request("GET", "/diagnostics", "", "", true, 200), "未收到音频") {
		t.Fatal("missing signal")
	}
	request("POST", "/control", p.csrf, "v1", false, 403)
	request("POST", "/control", "wrong", "v1", true, 403)
	request("POST", "/control", p.csrf, "stale", true, 409)
	available = false
	if !strings.Contains(request("POST", "/control", p.csrf, "v1", true, 200), "重新选择") || opens != 0 {
		t.Fatal("checked unverified route")
	}
	available = true
	if !strings.Contains(request("POST", "/control", p.csrf, "v1", true, 200), checkFailed) || p.revision != "v1" || opens != 1 {
		t.Fatal("probe failed or changed state")
	}
	d := b.begin(ctx, "DLNA")
	defer d.Close()
	if _, err := d.Write([]byte{1, 2, 3, 4}); err == nil {
		t.Fatal("bad device worked")
	}
	if v := b.playback(); v.Output != "上次投送写入失败" || v.Signal != "有音频信号" {
		t.Fatal(v)
	}
	p.stack = nil
	request("POST", "/control", p.csrf, "v1", true, 409)
}

func TestLiveAudioPreemptsSilentCheck(t *testing.T) {
	ctx := t.Context()
	entered := make(chan struct{})
	out := new(sampleWriter)
	b := newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) {
		select {
		case <-entered:
			return localaudio.OpenPCMSink(c, localaudio.SinkOptions{CustomWriter: out, Channels: 2, SampleRate: 44100})
		default:
			close(entered)
			<-c.Done()
			return nil, c.Err()
		}
	})
	defer b.close()
	check := make(chan string, 1)
	go func() { check <- b.checkOutput(ctx) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("check did not start")
	}
	s := b.begin(ctx, "DLNA")
	defer s.Close()
	if _, err := s.Write([]byte{5, 0, 5, 0}); err != nil {
		t.Fatal(err)
	}
	if result := <-check; result != checkBusy || b.active() != "DLNA" || out.Len() != 4 {
		t.Fatalf("probe blocked a real stream: %s", result)
	}
}
