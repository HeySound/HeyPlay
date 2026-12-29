package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var protocolKeys = [...]string{"airplay", "dlna", "miplay"}

func protocolName(key string) string {
	switch key {
	case "airplay":
		return "AirPlay"
	case "dlna":
		return "DLNA"
	case "miplay":
		return "小米妙播"
	}
	return ""
}
func (c setup) enabled(key string) bool {
	return key == "airplay" && c.air || key == "dlna" && c.dl || key == "miplay" && c.mi
}

// Extract numeric slot information only from the enumerator's own suffix,
// never from incoming form data. No recording nodes or hardware IDs are read.
func pcmAddress(devices []choice, id string) (int, int, bool) {
	for _, o := range devices {
		if id == "" || o.ID != id {
			continue
		}
		index := strings.LastIndex(o.Name, " (hw:")
		if index < 0 {
			break
		}
		var card, pcm int
		if n, e := fmt.Sscanf(o.Name[index:], " (hw:%d,%d)", &card, &pcm); e == nil && n == 2 && card >= 0 && pcm >= 0 {
			return card, pcm, true
		}
	}
	return 0, 0, false
}

var usbPortPattern = regexp.MustCompile(`^[0-9]+-[0-9]+(\.[0-9]+)*$`)

func portOf(devices []choice, id string) string {
	if !strings.HasPrefix(routeName(devices, id), "USB · ") {
		return ""
	}
	card, _, ok := pcmAddress(devices, id)
	if !ok {
		return ""
	}
	path, err := filepath.EvalSymlinks(fmt.Sprintf("/sys/class/sound/card%d/device", card))
	if err != nil {
		return ""
	}
	leaf, _, _ := strings.Cut(filepath.Base(path), ":")
	if !usbPortPattern.MatchString(leaf) {
		return ""
	}
	return leaf
}

// Never rewrite an offline or replaced output while saving an unrelated
// change. A disabled protocol keeps its route until explicitly reassigned.
func (p *panel) validateRoutes(c setup, h, d []choice, form url.Values) (preferences, bool) {
	action := form.Get("action")
	v := preferenceFor(c, h, d)
	// A moved default is shown unselected on the next panel render. An
	// explicit new device selection can accept it, an assignment or power
	// toggle must not authorize the change on a stale page.
	reselect := !form.Has("inventory") && (action == "apply" || action == "route") && c.host == p.cfg.host && c.device == p.saved.Device
	// Selecting the replacement as the default also confirms any pins to
	// that very same output. Only accept a deliberate choice from the
	// current inventory, including when the power button opened the picker.
	if action == "apply" || action == "route" || action == "start-all" || action == "quick" {
		reselect = reselect || form.Has("inventory") && form.Get("device_confirm") == "1" && form.Get("device") == c.device
	}
	if v.Network == "" || v.Output == "" {
		p.fail("网卡或播放端点已变更，请重新选择")
		return v, false
	}
	if c.host == p.saved.Host && p.saved.Network != "" && v.Network != p.saved.Network && action != "apply" && action != "route" {
		p.fail("网卡已变化，请重新选择网络接口")
		return v, false
	}
	for _, key := range protocolKeys {
		id := c.routes.get(key)
		if id == "" {
			continue
		}
		unchanged := p.saved.Routes.get(key) == id
		// The same ALSA ID can now refer to a different speaker. Accept it only
		// after a deliberate selection from the current inventory, separately for
		// each pinned output. Editing another route must not acknowledge it.
		confirmed := action == "assign" && form.Has("inventory") && form.Get(key+"_confirm") == "1"
		if !selected(d, id) || (unchanged && !confirmed && !(reselect && id == c.device) && !p.saved.identifies(d, id)) {
			// A disabled pin must never overwrite the default speaker's new
			// label or port. Two identities for one ID would break restore.
			if c.enabled(key) || !unchanged || action == "assign" || id == c.device {
				p.fail(protocolName(key) + " 的音箱已离线或已变更，请重新分配输出")
				return v, false
			}
			old := p.saved.RouteLabels.get(key)
			switch key {
			case "airplay":
				v.RouteLabels.AirPlay = old
			case "dlna":
				v.RouteLabels.DLNA = old
			case "miplay":
				v.RouteLabels.MiPlay = old
			}
			if port := p.saved.Ports[id]; port != "" {
				if v.Ports == nil {
					v.Ports = map[string]string{}
				}
				v.Ports[id] = port
			} else {
				delete(v.Ports, id)
			}
		}
	}
	if !reselect && c.device == p.saved.Device && !p.saved.identifies(d, c.device) && p.saved.Output != "" {
		p.fail("默认音箱已变化，请重新选择音频输出")
		return v, false
	}
	v.keepVolumes(p.saved)
	return v, true
}

// Only enabled listeners participate. Several protocols may intentionally
// share one output, in which case one check must open that device once.
type liveOutput struct {
	id   string
	keys []string
	bus  *audioBus
}

func (o liveOutput) label() string {
	var names []string
	for _, key := range o.keys {
		names = append(names, protocolName(key))
	}
	return strings.Join(names, " / ")
}
func (s *stack) liveOutputs(c setup) []liveOutput {
	c.mi, c.air, c.dl = s.protocols()
	return s.groupOutputs(c)
}

func (s *stack) groupOutputs(c setup) []liveOutput {
	var list []liveOutput
	for _, key := range protocolKeys {
		if !c.enabled(key) {
			continue
		}
		id := c.outputFor(key)
		found := false
		for i := range list {
			if list[i].id == id {
				list[i].keys = append(list[i].keys, key)
				found = true
				break
			}
		}
		if !found {
			var bus *audioBus
			if s != nil {
				bus = s.busFor(id)
			}
			list = append(list, liveOutput{id, []string{key}, bus})
		}
	}
	if len(list) == 0 && s != nil && s.buses == nil && s.bus != nil {
		list = append(list, liveOutput{c.device, nil, s.bus})
	}
	return list
}
func liveIndex(list []liveOutput, key string) int {
	if key == "" && len(list) > 0 {
		return 0
	}
	for i, o := range list {
		for _, k := range o.keys {
			if k == key {
				return i
			}
		}
	}
	return -1
}

type diagnostics struct {
	playbackView
	Revision, Device string
	Outputs          int
	CanCheckAll      bool
	TestLevel        int
	Microphones      []micInput
}

func (p *panel) diagnostic(key string) diagnostics {
	v := diagnostics{Revision: p.revisionLocked(), playbackView: playbackView{Source: "服务未开启", Signal: "未收到音频", Output: "未启用", Advice: "请先选择音箱和网卡，开启需要的接收协议。"}}
	if p.pending {
		v.Source = "正在恢复"
		v.Advice = "请等待网卡和音箱就绪。"
	}
	if p.stack == nil {
		return v
	}
	list := p.stack.liveOutputs(p.cfg)
	v.Outputs = len(list)
	idx := liveIndex(list, key)
	if idx < 0 || list[idx].bus == nil {
		v.Source = "协议未开启"
		v.Advice = "请刷新面板并检查协议开关。"
		return v
	}
	_, d := p.inputs(p.cfg)
	v.CanCheckAll = len(list) > 1
	for i, out := range list {
		if out.bus == nil {
			v.CanCheckAll = false
			continue
		}
		info := out.bus.playback()
		verified := p.saved.identifies(d, out.id)
		if !verified {
			info.CanCheck = false
			info.Output = "音箱已离线或已变更"
			info.Advice = "请重新连接音箱或分配其他输出。"
		}
		v.CanCheckAll = v.CanCheckAll && info.CanCheck
		if i == idx {
			v.playbackView = info
			v.TestLevel = out.bus.testLevel()
			v.Microphones = microphones()
			v.Device = p.saved.deviceLabel(out.id)
			if verified {
				for _, o := range d {
					if o.ID == out.id {
						v.Device = o.Name
						break
					}
				}
			}
		}
	}
	if g := p.stack.group; g != nil && (key == "airplay" || key == "") {
		if !p.cfg.group.Local {
			v.Advice = "小爱单独播放时，本页试音只检查 NAS 音箱。"
			if g.active() {
				v.Source = "AirPlay 2"
				v.Signal = "正在发送音频帧"
				v.Output = g.message()
			}
		} else {
			v.Advice = "同时投送小爱。" + v.Advice
		}
	}
	return v
}

func (p *panel) testAudio(ctx context.Context, key string, all bool) string {
	list := p.stack.liveOutputs(p.cfg)
	if all {
		if len(list) < 2 {
			return "请先为已开启的协议分配至少两路输出。"
		}
	} else {
		i := liveIndex(list, key)
		if i < 0 {
			return "所选协议未启用，请刷新后重试。"
		}
		list = list[i : i+1]
	}
	_, d := p.inputs(p.cfg)
	var buses []*audioBus
	var labels []string
	for i, out := range list {
		if out.bus == nil || !p.saved.identifies(d, out.id) {
			return "音频输出已变化，请重新选择音箱。"
		}
		buses = append(buses, out.bus)
		labels = append(labels, fmt.Sprintf("第 %d 路 %s", i+1, out.label()))
	}
	if !all {
		return buses[0].checkOutput(ctx)
	}
	result, parallel := observeOutputOverlap(ctx, d, list, func() string { return checkOutputs(ctx, buses) })
	if strings.Contains(result, "静音写入通过") {
		if parallel {
			return result + " 已观测到各输出同时播放或排空缓冲。"
		}
		return result + " 未采集到全部声卡同时运行的状态。"
	}
	return result + " " + strings.Join(labels, "，") + "。"
}

// An optional observation, never the success criterion. Sample only each
// chosen playback node's state during the explicit group test. A short
// overlap can be missed or hidden by permissions. Do not persist proc data.
func observeOutputOverlap(ctx context.Context, d []choice, list []liveOutput, run func() string) (string, bool) {
	var paths [][]string
	for _, o := range list {
		card, pcm, ok := pcmAddress(d, o.id)
		if !ok {
			return run(), false
		}
		files, _ := filepath.Glob(fmt.Sprintf("/proc/asound/card%d/pcm%dp/sub*/status", card, pcm))
		if len(files) == 0 {
			return run(), false
		}
		paths = append(paths, files)
	}
	done := make(chan struct{})
	observed := make(chan bool, 1)
	go func() {
		matches := 0
		ticker := time.NewTicker(6 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				observed <- false
				return
			case <-done:
				observed <- false
				return
			case <-ticker.C:
				if allRunning(paths) {
					matches++
				} else {
					matches = 0
				}
				if matches >= 2 {
					observed <- true
					return
				}
			}
		}
	}()
	result := run()
	close(done)
	return result, <-observed
}

func allRunning(paths [][]string) bool {
	for _, group := range paths {
		active := false
		for _, path := range group {
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			first, _, _ := strings.Cut(string(data), "\n")
			if k, v, ok := strings.Cut(first, ":"); ok && strings.TrimSpace(k) == "state" && (strings.TrimSpace(v) == "RUNNING" || strings.TrimSpace(v) == "DRAINING") {
				active = true
				break
			}
		}
		if !active {
			return false
		}
	}
	return len(paths) > 1
}
