package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Only persist choices made by an administrator. Runtime paths, URLs,
// process identifiers, tokens and media metadata never come from settings.
type preferences struct {
	Host, Network, Device, Output string
	MiPlay, AirPlay, DLNA         bool
	Automatic, Enabled            bool
}

func (p *panel) settingsFile() string { return filepath.Join(p.cfg.data, "receiver.json") }

func persist(path string, v preferences) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".receiver-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(v)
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
	return preferences{Host: c.host, Device: c.device, Network: routeName(h, c.host), Output: routeName(d, c.device),
		MiPlay: c.mi, AirPlay: c.air, DLNA: c.dl, Automatic: c.auto, Enabled: true}
}

func (v preferences) matches(h, d []choice) bool {
	return strings.HasPrefix(v.Device, "plughw:CARD=") && v.Network != "" && v.Output != "" &&
		routeName(h, v.Host) == v.Network && routeName(d, v.Device) == v.Output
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
	f, err := os.Open(p.settingsFile())
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		p.fail("无法读取上次设置，请重新选择")
		return
	}
	defer f.Close()
	const maxSettings = 8192
	if st, e := f.Stat(); e != nil || !st.Mode().IsRegular() || st.Size() > maxSettings {
		p.fail("上次设置无效，请重新选择")
		return
	}
	// A valid prefix of a damaged file must never authorize auto-start.
	raw, err := io.ReadAll(io.LimitReader(f, maxSettings+1))
	var v preferences
	if err != nil || len(raw) > maxSettings || json.Unmarshal(raw, &v) != nil ||
		(v.Enabled && !(v.MiPlay || v.AirPlay || v.DLNA)) || v.Host == "" || v.Device == "" {
		p.fail("上次设置无效，请重新选择")
		return
	}
	p.saved = v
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
	if !p.saved.matches(h, d) {
		p.message, p.problem = "等待上次选定的网卡和音箱就绪", ""
		if last {
			p.pending = false
			p.cfg.host, p.cfg.device = "", ""
			p.fail("上次的网卡或音箱不可用，未自动切换输出，请重新选择")
		}
		return last
	}
	s, err := p.start(p.parent, p.cfg)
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
