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
	a := p.stack.busFor(usbB).begin(t.Context(), "AirPlay 1")
	dl := p.stack.busFor(analog).begin(t.Context(), "DLNA")
	if _, err := a.Write([]byte{1, 2, 3, 4}); err != nil {
		t.Fatal(err)
	}
	if _, err := dl.Write([]byte{5, 6, 7, 8}); err != nil {
		t.Fatal(err)
	}
	if active := p.snapshot(); active.Active != "2 路播放中" || active.Playing != "airplay dlna" || p.diagnostic("airplay").Source != "AirPlay 1" || p.diagnostic("dlna").Source != "DLNA" {
		t.Fatal("simultaneous playback reported incorrectly")
	}
	if p.diagnostic("airplay").CanCheckAll || !p.diagnostic("miplay").CanCheck {
		t.Fatal("unrelated bus unavailable")
	}
	a.Close()
	if active := p.snapshot(); active.Active != "DLNA" || active.Playing != "dlna" {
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

// An ALSA name can be reused while the old listeners are still up. Re-selecting
// the replacement must bind a fresh identity check and reset the *live* gain.
func TestReselectLiveReplacement(t *testing.T) {
	cfg := multiConfig(t)
	cfg.routes = routes{}
	name := "USB · Original (hw:2,0)"
	inputs := func(c setup) ([]choice, []choice) {
		return []choice{{cfg.host, "Ethernet", true}}, []choice{{usbA, name, true}}
	}
	p := &panel{cfg: cfg, parent: t.Context(), inputs: inputs, start: startStack}
	defer p.stop()
	h, d := inputs(cfg)
	p.saved = preferenceFor(cfg, h, d)
	p.saved.Volumes = map[string]speakerVolume{usbA: {Level: 94}}
	old, err := p.launch(cfg, p.saved)
	if err != nil {
		t.Fatal(err)
	}
	p.stack = old
	f := url.Values{"action": {"apply"}, "host": {cfg.host}, "device": {usbA}, "airplay": {"1"}, "dlna": {"1"}, "miplay": {"1"}}
	p.configure(f)
	if p.stack != old || old.bus.volume.Load() != 94 {
		t.Fatal("no-op edit interrupted playback")
	}
	name = "USB · Replacement (hw:2,0)"
	if p.snapshot().DeviceName != "" {
		t.Fatal("replacement auto-selected")
	}
	p.configure(f)
	if p.problem != "" || p.stack == nil || p.saved.volume(usbA).Level != defaultOutputVolume {
		t.Fatal("replacement selection failed", p.problem)
	}
	if p.stack == old || p.stack.bus.volume.Load() != defaultOutputVolume {
		t.Fatalf("old live gain retained on new device: %d", p.stack.bus.volume.Load())
	}
	p.stop()
	p.load()
	if p.saved.Output != "USB · Replacement" || p.saved.volume(usbA).Level != defaultOutputVolume {
		t.Fatal("saved device or level incorrect")
	}
}

func TestRejectOversizedSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "receiver.json")
	saved := preferences{Device: usbA, Output: "DAC", Network: "Ethernet", Host: "127.0.0.1"}
	if err := persist(path, saved); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	saved.Output = strings.Repeat("X", 8193)
	if err := persist(path, saved); err == nil {
		t.Fatal("saved a file that cannot be read back")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("oversize write replaced existing settings")
	}
}

func TestInventoryFollowsHotplugNotSettings(t *testing.T) {
	cfg := multiConfig(t)
	cfg.routes = routes{}
	name := "USB · First (hw:2,0)"
	inputs := func(c setup) ([]choice, []choice) {
		return []choice{{cfg.host, "Ethernet", c.host == cfg.host}}, []choice{{usbA, name, c.device == usbA}}
	}
	p := &panel{cfg: cfg, parent: t.Context(), inputs: inputs, start: startStack}
	defer p.stop()
	before := p.snapshot()
	h, d := inputs(setup{})
	if before.Inventory == "" || inventory(h, d, false, false, false) != before.Inventory || inventory(h, d, false, false, true) == before.Inventory {
		t.Fatal("token must ignore selection but track listeners")
	}
	if p.snapshot().Inventory != before.Inventory {
		t.Fatal("inventory not stable across identical reads")
	}
	name = "USB · Second (hw:2,0)"
	after := p.snapshot()
	if after.Inventory == before.Inventory || after.Revision != before.Revision {
		t.Fatal("device replacement did not invalidate the device list independently of settings")
	}
	f := url.Values{"action": {"route"}, "host": {cfg.host}, "device": {usbA}, "inventory": {before.Inventory}}
	p.configure(f)
	if p.problem == "" || p.saved.Device != "" {
		t.Fatal("old selection accepted the new speaker")
	}
	f.Set("inventory", after.Inventory)
	p.configure(f)
	if p.problem != "" || p.saved.Output != "USB · Second" || p.saved.Enabled {
		t.Fatal("new selection did not commit or started reception")
	}
}

func TestPortOnlyReplacementAndNonRegularPreferences(t *testing.T) {
	orig := preferences{Device: usbA, Output: "USB · DAC", Ports: map[string]string{usbA: "3-1"}}
	moved := orig
	moved.Ports = map[string]string{usbA: "3-2"}
	if orig.sameEndpoints(moved) {
		t.Fatal("same ALSA card on a different port")
	}
	cfg := multiConfig(t)
	p := &panel{cfg: cfg}
	file := filepath.Join(cfg.data, "old.json")
	if err := persist(file, preferences{Host: cfg.host, Device: usbA, Output: "USB · DAC"}); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, p.settingsFile()); err != nil {
		t.Fatal(err)
	}
	p.load()
	if p.problem == "" || p.saved.Device != "" {
		t.Fatal("linked settings used")
	}
}

// The replacement inherits neither a high gain nor an implicit selection.
// Changing a different route, the interface, or the inventory invalidates it.
func TestPinnedReplacementNeedsCurrentInventory(t *testing.T) {
	cfg := multiConfig(t)
	network := "Ethernet"
	second := "USB · Second (hw:3,0)"
	inputs := func(c setup) ([]choice, []choice) {
		return []choice{{cfg.host, network, true}}, []choice{{usbA, "USB · First (hw:2,0)", true}, {usbB, second, false}, {analog, "3.5 mm (hw:0,0)", false}}
	}
	p := &panel{cfg: cfg, parent: t.Context(), inputs: inputs, start: startStack}
	defer p.stop()
	h, d := inputs(cfg)
	p.saved = preferenceFor(cfg, h, d)
	p.saved.Volumes = map[string]speakerVolume{usbA: {Level: 52}, usbB: {Level: 90}, analog: {Level: 61, Muted: true}}
	old, err := p.launch(cfg, p.saved)
	if err != nil {
		t.Fatal(err)
	}
	p.stack = old
	f := url.Values{"action": {"assign"}, "airplay_output": {usbB}, "dlna_output": {analog}, "miplay_output": {""}}
	second = "USB · Other (hw:3,0)"
	model := p.snapshot()
	if !model.Replaced["airplay"] || model.Replaced["dlna"] {
		t.Fatal("wrong changed route")
	}
	expectRejected := func() {
		t.Helper()
		p.configure(f)
		if p.problem == "" || p.stack != old || p.saved.volume(usbB).Level != 90 || p.saved.RouteLabels.AirPlay != "USB · Second" {
			t.Fatal("replacement accepted unintentionally")
		}
	}
	f.Set("airplay_confirm", "1")
	expectRejected()
	f.Set("inventory", model.Inventory)
	f.Del("airplay_confirm")
	f.Set("dlna_confirm", "1")
	expectRejected()
	second = "USB · Latest (hw:3,0)"
	f.Set("airplay_confirm", "1")
	expectRejected()
	f.Set("inventory", p.snapshot().Inventory)
	p.configure(f)
	if p.problem != "" || p.stack == nil || p.stack == old || p.snapshot().Replaced["airplay"] {
		t.Fatal("could not reselect the replacement", p.problem)
	}
	if p.stack.busFor(usbB).volume.Load() != defaultOutputVolume || p.stack.busFor(usbA).volume.Load() != 52 || p.stack.busFor(analog).volume.Load() != 0 {
		t.Fatal("wrong level after replacement")
	}
	network = "Different LAN"
	model = p.snapshot()
	if model.HostName != "" || model.Inputs[0].Selected {
		t.Fatal("replacement network selected automatically")
	}
	f.Set("inventory", model.Inventory)
	p.configure(f)
	if p.saved.Network == network || p.problem == "" {
		t.Fatal("unrelated edit accepted changed network")
	}
}

// A stopped receiver may pin an output that ALSA later reuses. Explicitly
// selecting this replacement as the new default must not leave two labels for
// one hardware address, or load() rejects the entire file at the next boot.
func TestPromoteReusedPinnedOutput(t *testing.T) {
	cfg := multiConfig(t)
	cfg.auto = true
	name := "USB · Second (hw:3,0)"
	inputs := func(c setup) ([]choice, []choice) {
		return []choice{{cfg.host, "Ethernet", true}}, []choice{
			{usbA, "USB · First (hw:2,0)", c.device == usbA}, {usbB, name, c.device == usbB}, {analog, "3.5 mm (hw:0,0)", c.device == analog}}
	}
	p := &panel{cfg: cfg, parent: t.Context(), inputs: inputs, start: startStack}
	h, d := inputs(cfg)
	p.saved = preferenceFor(cfg, h, d)
	p.saved.Volumes = map[string]speakerVolume{usbB: {Level: 98}, analog: {Level: 51, Muted: true}}
	p.disable()
	name = "USB · New (hw:3,0)"
	form := url.Values{"action": {"route"}, "host": {cfg.host}, "device": {usbB}, "auto": {"1"}, "inventory": {p.snapshot().Inventory}}
	// A network edit, stale intent or unrelated power toggle cannot
	// implicitly promote a replacement even when the pin is disabled.
	p.configure(form)
	if p.problem == "" || p.saved.Device != usbA || p.saved.RouteLabels.AirPlay != "USB · Second" {
		t.Fatal("accepted an unacknowledged change to the pinned speaker")
	}
	form.Set("device_confirm", "1")
	form.Set("inventory", "outdated")
	p.configure(form)
	if p.problem == "" || p.saved.Device != usbA {
		t.Fatal("stale replacement intent was accepted")
	}
	form.Set("inventory", p.snapshot().Inventory)
	p.configure(form)
	if p.problem != "" || p.saved.Enabled || p.saved.Device != usbB {
		t.Fatal("explicit default change did not commit while stopped", p.problem)
	}
	restored := &panel{cfg: setup{data: cfg.data}, parent: t.Context(), inputs: inputs, start: startStack}
	restored.load()
	if restored.problem != "" || restored.pending || restored.saved.Device != usbB || !restored.saved.Automatic || restored.saved.Output != "USB · New" {
		t.Fatal("valid speaker change broke saved settings", restored.problem)
	}
	v := restored.saved
	if v.Routes.AirPlay != usbB || v.RouteLabels.AirPlay != v.Output || v.volume(usbB).Level != defaultOutputVolume || !v.volume(analog).Muted {
		t.Fatal("wrong pin, inherited volume or lost unrelated mute")
	}
}
