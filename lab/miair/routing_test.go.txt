package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
)

func TestRouteAssignmentsAndRestore(t *testing.T) {
	cfg := multiConfig(t)
	cfg.auto = true
	cfg.routes = routes{}
	usbName := "USB · DAC (hw:2,0)"
	attached := true
	inputs := func(c setup) ([]choice, []choice) {
		ds := []choice{{usbA, usbName, c.device == usbA}, {analog, "PCH · Analog (hw:0,0)", c.device == analog}}
		if attached {
			ds = append(ds, choice{usbB, "USB · DAC (hw:3,0)", c.device == usbB})
		}
		return []choice{{cfg.host, "Ethernet", true}}, ds
	}
	// Start from an unmodified 1.0.1 preferences file.
	raw := `{"Host":"127.0.0.1","Network":"Ethernet","Device":"plughw:CARD=DAC,DEV=0","Output":"USB · DAC","MiPlay":true,"AirPlay":true,"DLNA":true,"Automatic":true,"Enabled":true}`
	if err := os.WriteFile(filepath.Join(cfg.data, "receiver.json"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	fresh := func() *panel {
		x := &panel{cfg: cfg, parent: t.Context(), csrf: "lab", inputs: inputs, start: startStack}
		x.load()
		t.Cleanup(x.stop)
		return x
	}
	p := fresh()
	if !p.pending || !p.restoreOnce(false) || p.stack == nil || len(p.stack.liveOutputs(p.cfg)) != 1 {
		t.Fatal("legacy single device did not recover")
	}
	f := url.Values{"csrf": {"lab"}, "host": {"untrusted"}, "device": {"bogus"}, "dlna_output": {analog}, "airplay_output": {usbB}, "miplay_output": {""}}
	send := func(action string, code int) string {
		t.Helper()
		f.Set("rev", p.snapshot().Revision)
		f.Set("action", action)
		r := httptest.NewRequest("POST", prefix+"/control", strings.NewReader(f.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-Trim-Isadmin", "true")
		r.Header.Set("X-Trim-Userid", "42")
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("unexpected %s status %d", action, w.Code)
		}
		return w.Body.String()
	}
	original := p.stack
	f.Add("dlna_output", usbA)
	send("assign", 400)
	f.Set("dlna_output", "../../not-an-output")
	send("assign", 303)
	if p.stack != original || p.problem == "" || p.saved.Routes != (routes{}) {
		t.Fatal("invalid endpoint changed live route")
	}
	f.Del("dlna_output")
	send("assign", 303)
	if p.stack != original || p.problem == "" {
		t.Fatal("partial assignment")
	}
	f.Set("dlna_output", analog)
	send("assign", 303)
	if p.problem != "" || p.cfg.host != cfg.host || p.cfg.device != usbA || !p.cfg.auto || p.stack == original || !p.saved.Enabled || len(p.stack.liveOutputs(p.cfg)) != 3 {
		t.Fatal("assignment lost state", p.problem)
	}
	if p.cfg.outputFor("airplay") != usbB || p.cfg.outputFor("dlna") != analog || p.cfg.outputFor("miplay") != usbA {
		t.Fatal("unexpected mapping")
	}
	if s := p.snapshot(); s.RouteLabels.DLNA != "PCH · Analog" || s.Routes.AirPlay != usbB || s.Failed {
		t.Fatal("wrong panel state", s.Problem)
	}
	page := httptest.NewRequest("GET", prefix, nil)
	page.Header.Set("X-Trim-Isadmin", "true")
	page.Header.Set("X-Trim-Userid", "42")
	w := httptest.NewRecorder()
	p.ServeHTTP(w, page)
	if html := w.Body.String(); !strings.Contains(html, "</html>") || !strings.Contains(html, `data-route="dlna"`) || !strings.Contains(html, "按协议分配") {
		t.Fatal("incomplete assignments panel")
	}
	writers := map[string]*sampleWriter{}
	for _, out := range p.stack.liveOutputs(p.cfg) {
		samples := new(sampleWriter)
		writers[out.id] = samples
		out.bus.open = func(ctx context.Context) (*localaudio.PCMSink, error) {
			return localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{CustomWriter: samples, Channels: 2, SampleRate: 44100})
		}
	}
	if v := p.diagnostic("dlna"); !v.CanCheckAll || v.Outputs != 3 || !strings.Contains(v.Device, "PCH") {
		t.Fatal(v)
	}
	if v := p.diagnostic("airplay"); !strings.Contains(v.Device, "hw:3,0") {
		t.Fatal(v)
	}
	f.Set("protocol", "invalid")
	send("check-output", 400)
	send("test-tone", 400)
	f.Set("protocol", "dlna")
	f.Set("mic", "/dev/arbitrary")
	if !strings.Contains(send("test-tone", 200), "重新选择") {
		t.Fatal("raw mic address")
	}
	f.Del("mic")
	f.Del("protocol")
	attached = false
	if p.diagnostic("miplay").CanCheckAll || p.diagnostic("airplay").CanCheck || !p.diagnostic("dlna").CanCheck {
		t.Fatal("offline device disabled the wrong checks")
	}
	if !strings.Contains(send("check-all", 200), "重新选择") {
		t.Fatal("opened an offline route")
	}
	for _, w := range writers {
		if w.Len() != 0 {
			t.Fatal("partial probe")
		}
	}
	attached = true
	if msg := send("check-all", 200); !strings.Contains(msg, "静音写入通过") {
		t.Fatal(msg)
	}
	for _, w := range writers {
		if !bytes.Equal(w.Bytes(), make([]byte, 6615*4)) {
			t.Fatalf("expected exactly one 150 ms silent probe, got %d", w.Len())
		}
	}
	f.Set("protocol", "dlna")
	p.stack.busFor(analog).checkedAt = time.Time{}
	if got := send("test-tone", 200); !strings.Contains(got, toneManual) {
		t.Fatal(got)
	}
	if writers[analog].Len() != 6615*4+len(testPCM()) || writers[usbA].Len() != 6615*4 || writers[usbB].Len() != 6615*4 {
		t.Fatal("wrong route")
	}
	f.Del("protocol")
	// Two active buses, one later stops. No closing the unrelated owner.
	a := p.stack.busFor(usbB).begin(t.Context(), "经典 AirPlay")
	dl := p.stack.busFor(analog).begin(t.Context(), "DLNA")
	if _, err := a.Write([]byte{1, 2, 3, 4}); err != nil {
		t.Fatal(err)
	}
	if _, err := dl.Write([]byte{5, 6, 7, 8}); err != nil {
		t.Fatal(err)
	}
	if p.snapshot().Active != "2 路播放中" || p.diagnostic("airplay").Source != "经典 AirPlay" || p.diagnostic("dlna").Source != "DLNA" {
		t.Fatal("simultaneous playback reported incorrectly")
	}
	if p.diagnostic("airplay").CanCheckAll || !p.diagnostic("miplay").CanCheck {
		t.Fatal("unrelated bus unavailable")
	}
	a.Close()
	if p.snapshot().Active != "DLNA" {
		t.Fatal("closed unrelated stream")
	}
	dl.Close()
	p.stop()
	p = fresh()
	if !p.pending || !p.restoreOnce(false) || p.stack == nil || len(p.stack.liveOutputs(p.cfg)) != 3 {
		t.Fatal("did not restore all three")
	}
	p.stop()
	attached = false
	p = fresh()
	if p.restoreOnce(false) || p.stack != nil {
		t.Fatal("did not wait for USB")
	}
	if !p.restoreOnce(true) || p.stack == nil || p.stack.ap != nil || len(p.stack.liveOutputs(p.cfg)) != 2 || !p.saved.AirPlay || !p.snapshot().Failed {
		t.Fatal("missing USB must not divert or block remaining rooms")
	}
	attached = true
	send("stop", 303)
	p = fresh()
	if p.pending || p.cfg.routes.AirPlay != usbB || p.cfg.routes.DLNA != analog {
		t.Fatal("stop lost mapping")
	}
	f.Set("airplay_output", "")
	f.Set("dlna_output", "")
	send("assign", 303)
	if p.stack != nil || p.saved.Enabled || p.saved.Routes != (routes{}) || !p.cfg.auto {
		t.Fatal("idle reset started a service or lost settings")
	}
	q := fresh()
	if q.pending || q.cfg.routes != (routes{}) || q.cfg.device != usbA {
		t.Fatal("did not persist reset")
	}
	usbName = "USB · different (hw:2,0)"
	_, devices := inputs(q.cfg)
	if q.saved.identifies(devices, usbA) || q.snapshot().DeviceName != "" {
		t.Fatal("accepted a replacement speaker")
	}
	p = q
	f.Set("device", usbA)
	f.Set("host", cfg.host)
	send("start-all", 303)
	if p.stack != nil || p.problem == "" {
		t.Fatal("unexpected recovery on a different speaker")
	}
	send("route", 303)
	if p.saved.Output != "USB · different" || p.problem != "" {
		t.Fatal("cannot reselect changed default speaker")
	}
}

func TestRouteIdentityAndObservation(t *testing.T) {
	d := []choice{{usbA, "USB · Speaker (hw:12,34)", true}}
	c, pcm, ok := pcmAddress(d, usbA)
	if !ok || c != 12 || pcm != 34 {
		t.Fatalf("bad hardware address %d %d", c, pcm)
	}
	v := preferences{Output: "USB · Speaker", Device: usbA, Ports: map[string]string{usbA: "different"}}
	if v.identifies(d, usbA) {
		t.Fatal("device changed ports")
	}
	root := t.TempDir()
	a, b := filepath.Join(root, "first"), filepath.Join(root, "second")
	files := [][]string{{a}, {b}}
	write := func(path, data string) {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(a, "state: RUNNING\n")
	write(b, "state: PREPARED\n")
	if allRunning(files) {
		t.Fatal("false positive")
	}
	write(b, "state: RUNNING\n")
	if !allRunning(files) || allRunning(files[:1]) {
		t.Fatal("wrong PCM concurrency")
	}
	write(b, "state: DRAINING\n")
	if !allRunning(files) {
		t.Fatal("ALSA drain was missed")
	}
	write(a, "closed\n")
	if allRunning(files) {
		t.Fatal("closed")
	}
	p := &panel{cfg: setup{data: root}}
	v.Host = "127.0.0.1"
	v.Routes = routes{AirPlay: analog}
	raw, _ := json.Marshal(v)
	if err := os.WriteFile(p.settingsFile(), raw, 0600); err != nil {
		t.Fatal(err)
	}
	p.load()
	if p.problem == "" || p.pending {
		t.Fatal("invalid restore")
	}
}
