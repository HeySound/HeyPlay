package main

import (
	"crypto/rand"
	"encoding/json"
	"maps"
	"net/http"
	"strconv"
)

// Two independent gain stages use the same perceptual curve. A fresh sender
// starts at 50% of 30%, preserving the old effective starting level of 15%.
// Only a panel administrator may raise the output above the old ceiling.
const defaultOutputVolume = 30
const initialSenderVolume = 50

type speakerVolume struct {
	Level int
	Muted bool
}

func (v speakerVolume) effective() int {
	if v.Muted {
		return 0
	}
	return v.Level
}

func (v preferences) volume(id string) speakerVolume {
	if level, ok := v.Volumes[id]; ok {
		return level
	}
	return speakerVolume{Level: defaultOutputVolume}
}

// A replacement device must never inherit a previous speaker's high level.
// Keep settings only for the default and explicitly assigned identities.
func (v *preferences) keepVolumes(old preferences) {
	for id, level := range old.Volumes {
		if old.deviceLabel(id) != "" && old.deviceLabel(id) == v.deviceLabel(id) && old.Ports[id] == v.Ports[id] {
			if v.Volumes == nil {
				v.Volumes = make(map[string]speakerVolume)
			}
			v.Volumes[id] = level
		}
	}
}

type volumeRow struct {
	Key, Label string
	Level      int
}

func (p *panel) volumeOutputs() []liveOutput {
	if p.pending || p.saved.Device == "" {
		return nil
	}
	if p.stack != nil {
		return p.stack.liveOutputs(p.cfg)
	}
	// Allow setting a safe level before starting any listener.
	c := p.cfg
	c.mi, c.air, c.dl = true, true, true
	return (*stack)(nil).groupOutputs(c)
}

func (p *panel) volumeRows() []volumeRow {
	outputs := p.volumeOutputs()
	rows := make([]volumeRow, 0, len(outputs))
	for _, o := range outputs {
		if len(o.keys) == 0 {
			continue
		}
		label := "音箱音量"
		if len(outputs) > 1 {
			label = o.label()
		}
		rows = append(rows, volumeRow{Key: o.keys[0], Label: label, Level: p.saved.volume(o.id).effective()})
	}
	return rows
}

// Called under the existing admin, CSRF, revision and panel lock checks.
// Resolve by the current route, never trust a client-provided ALSA name.
func (p *panel) setVolume(w http.ResponseWriter, r *http.Request) {
	key, raw := r.PostForm.Get("protocol"), r.PostForm.Get("value")
	n, err := strconv.Atoi(raw)
	if protocolName(key) == "" || (raw != "restore" && (err != nil || n < 0 || n > 100 || strconv.Itoa(n) != raw)) {
		http.Error(w, "音量参数无效", 400)
		return
	}
	outputs := p.volumeOutputs()
	idx := liveIndex(outputs, key)
	if idx < 0 || (p.stack != nil && outputs[idx].bus == nil) {
		http.Error(w, "音频输出已变化，请刷新重试", 409)
		return
	}
	o := outputs[idx]
	_, devices := p.inputs(p.cfg)
	if !p.saved.identifies(devices, o.id) {
		http.Error(w, "音箱已离线或已变化，请重新选择", 409)
		return
	}
	level := p.saved.volume(o.id)
	switch {
	case raw == "restore":
		level.Muted = false
	case n == 0:
		level.Muted = true
	default:
		level = speakerVolume{Level: n}
	}
	if level != p.saved.volume(o.id) {
		next := p.saved
		next.Volumes = maps.Clone(next.Volumes)
		if next.Volumes == nil {
			next.Volumes = make(map[string]speakerVolume)
		}
		next.Volumes[o.id] = level
		if err := persist(p.settingsFile(), next); err != nil {
			http.Error(w, "无法保存音量", 500)
			return
		}
		if o.bus != nil {
			o.bus.volume.Store(int32(level.effective()))
		}
		p.saved = next
		p.revision = rand.Text()
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"revision": p.revisionLocked(), "level": level.effective()})
}
