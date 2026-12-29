package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// An empty override follows the default output. A 1.0.x file decodes to
// three empty overrides without rewriting the administrator's preferences.
type routes struct {
	AirPlay, DLNA, MiPlay string
}

func (r routes) get(protocol string) string {
	switch protocol {
	case "airplay":
		return r.AirPlay
	case "dlna":
		return r.DLNA
	case "miplay":
		return r.MiPlay
	}
	return ""
}

func (c setup) outputFor(protocol string) string {
	if id := c.routes.get(protocol); id != "" {
		return id
	}
	return c.device
}

// Only persist choices made by an administrator. Runtime paths, URLs,
// process identifiers, tokens and media metadata never come from settings.
type preferences struct {
	Group                         groupConfig
	Classic                       bool `json:",omitempty"`
	Host, Network, Device, Output string
	MiPlay, AirPlay, DLNA         bool
	Automatic, Enabled            bool
	Routes, RouteLabels           routes
	// Physical USB path, never the serial number. Avoid routing to the wrong
	// speaker when two identical DACs exchange ALSA names across a reboot.
	Volumes map[string]speakerVolume `json:",omitempty"`
	Ports   map[string]string        `json:",omitempty"`
}

func (p *panel) settingsFile() string { return filepath.Join(p.cfg.data, "receiver.json") }

const maxSettings = 8192

// A running output captures its validator and gain when the stack starts.
// ALSA may recycle the same card name for a different device or USB port.
func (v preferences) sameEndpoints(old preferences) bool {
	return v.Host == old.Host && v.Network == old.Network &&
		v.Device == old.Device && v.Output == old.Output &&
		v.Routes == old.Routes && v.RouteLabels == old.RouteLabels && maps.Equal(v.Ports, old.Ports)
}

func persist(path string, v preferences) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(raw)+1 > maxSettings {
		return errors.New("receiver settings too large")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".receiver-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(raw, '\n'))
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func routeName(options []choice, id string) string {
	if !selected(options, id) {
		return ""
	}
	for _, o := range options {
		if o.ID == id {
			// The display index can change when a USB device is reconnected.
			label, _, _ := strings.Cut(o.Name, " (hw:")
			return label
		}
	}
	return ""
}

func preferenceFor(c setup, h, d []choice) preferences {
	label := func(id string) string { return routeName(d, id) }
	r := c.routes
	v := preferences{Group: c.group, Classic: c.classic, Host: c.host, Device: c.device, Network: routeName(h, c.host), Output: label(c.device),
		Routes: r, RouteLabels: routes{label(r.AirPlay), label(r.DLNA), label(r.MiPlay)},
		MiPlay: c.mi, AirPlay: c.air, DLNA: c.dl, Automatic: c.auto, Enabled: true}
	for _, id := range []string{c.device, r.AirPlay, r.DLNA, r.MiPlay} {
		if port := portOf(d, id); port != "" {
			if v.Ports == nil {
				v.Ports = map[string]string{}
			}
			v.Ports[id] = port
		}
	}
	return v
}

func (v preferences) deviceLabel(id string) string {
	if id == "" {
		return ""
	}
	if id == v.Device {
		return v.Output
	}
	for _, k := range protocolKeys {
		if v.Routes.get(k) == id {
			return v.RouteLabels.get(k)
		}
	}
	return ""
}

func (v preferences) identifies(d []choice, id string) bool {
	name := v.deviceLabel(id)
	if name == "" || name != routeName(d, id) {
		return false
	}
	if port := v.Ports[id]; port != "" {
		return port == portOf(d, id)
	}
	return true
}

func (v preferences) readyFor(d []choice, key string) bool {
	id := v.Routes.get(key)
	if id == "" {
		id = v.Device
	}
	return strings.HasPrefix(id, "plughw:CARD=") && v.identifies(d, id)
}

func (v preferences) matches(h, d []choice) bool {
	if v.Network == "" || routeName(h, v.Host) != v.Network {
		return false
	}
	if !v.AirPlay && !v.DLNA && !v.MiPlay {
		return v.readyFor(d, "")
	}
	return (!v.AirPlay || v.readyFor(d, "airplay")) && (!v.DLNA || v.readyFor(d, "dlna")) && (!v.MiPlay || v.readyFor(d, "miplay"))
}

// Capture an immutable view of this stack's device identities. Opening a
// stream holds its audio lock and must never take the panel mutex.
func (p *panel) launch(c setup, v preferences) (*stack, error) {
	c.volumes = v.Volumes
	enumerate, snapshot := p.inputs, c
	c.verifyDevice = func(id string) bool {
		_, devices := enumerate(snapshot)
		return v.identifies(devices, id)
	}
	return p.start(p.parent, c)
}

// The switches show live listeners. A failed listener can be unchecked on the
// page even if the user wants it back at boot. Ignore all other form fields
// when the only edit was automatic restore, including a stale listener list.
func (p *panel) setAutomatic(on bool) {
	next := p.saved
	if on && !next.matches(p.inputs(p.cfg)) {
		p.fail("网卡或音箱已变化，无法开启自动恢复，请重新选择")
		return
	}
	next.Automatic = on
	if err := persist(p.settingsFile(), next); err != nil {
		p.fail("无法保存自动恢复设置，请重试")
		return
	}
	p.saved, p.cfg.auto, p.problem = next, on, ""
}

// Read before serving the first HTTP request. Only an explicitly enabled
// receiver may resume. A user's Stop takes precedence over any pending retry.
func (p *panel) load() {
	// A damaged settings entry must not stall startup while opening a FIFO.
	f, err := os.OpenFile(p.settingsFile(), os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		p.fail("无法读取上次设置，请重新选择")
		return
	}
	defer f.Close()
	if st, e := f.Stat(); e != nil || !st.Mode().IsRegular() || st.Size() > maxSettings {
		p.fail("上次设置无效，请重新选择")
		return
	}
	// A valid prefix of a damaged file must never authorize auto-start.
	raw, err := io.ReadAll(io.LimitReader(f, maxSettings+1))
	var v preferences
	if err != nil || len(raw) > maxSettings || json.Unmarshal(raw, &v) != nil || !v.Group.valid() ||
		(v.Enabled && !(v.MiPlay || v.AirPlay || v.DLNA)) || v.Host == "" || v.Device == "" {
		p.fail("上次设置无效，请重新选择")
		return
	}
	for _, key := range protocolKeys {
		id, label := v.Routes.get(key), v.RouteLabels.get(key)
		if (id == "") != (label == "") || len(id) > 96 || (id != "" && label != v.deviceLabel(id)) {
			p.fail("上次的协议分配无效，请重新选择")
			return
		}
	}
	for id, level := range v.Volumes {
		if v.deviceLabel(id) == "" || level.Level < 1 || level.Level > 100 {
			p.fail("音量设置无效，请重新选择音箱")
			return
		}
	}
	p.saved = v
	p.cfg.group = v.Group
	p.cfg.routes = v.Routes
	p.cfg.classic = v.Classic
	p.cfg.mi, p.cfg.air, p.cfg.dl, p.cfg.auto = v.MiPlay, v.AirPlay, v.DLNA, v.Automatic
	p.cfg.host, p.cfg.device = v.Host, v.Device
	p.pending = v.Automatic && v.Enabled
}

// NAS boot can precede both DHCP and USB enumeration. Never fall back to
// another sound card, a bridge or a different IP if the saved route is absent.
func (p *panel) restoreOnce(last bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.pending || p.parent.Err() != nil || p.stack != nil {
		return true
	}
	defer func() {
		if !p.pending {
			p.revision = ""
		}
	}()
	h, d := p.inputs(p.cfg)
	next := p.cfg
	if !p.saved.matches(h, d) {
		p.message, p.problem = "等待上次选定的网卡和音箱就绪", ""
		if !last {
			return false
		}
		// One disconnected device must not keep other rooms offline after
		// the normal boot grace period. Keep the original mapping on disk.
		next.air = next.air && p.saved.readyFor(d, "airplay")
		next.dl = next.dl && p.saved.readyFor(d, "dlna")
		next.mi = next.mi && p.saved.readyFor(d, "miplay")
		if p.saved.Network == "" || routeName(h, next.host) != p.saved.Network || !(next.air || next.dl || next.mi) {
			p.pending = false
			p.fail("上次的网卡或音箱不可用，未自动切换输出，请重新选择")
			return true
		}
	}
	s, err := p.launch(next, p.saved)
	if err != nil {
		p.fail(startupProblem(err))
		p.pending = !last
		return last
	}
	p.stack, p.message, p.pending, p.problem = s, s.message, false, ""
	return true
}

func (p *panel) restore(ctx context.Context) {
	for n := 0; n <= 20; n++ {
		if p.restoreOnce(n == 20) {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}
