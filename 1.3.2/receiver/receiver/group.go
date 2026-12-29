package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxMembers = 6

type member struct{ ID, Name string }
type groupConfig struct {
	Members     []member
	Delay, Trim int
	Local       bool
}

func (g groupConfig) enabled() bool { return len(g.Members) != 0 }
func (g groupConfig) equal(h groupConfig) bool {
	return g.Local == h.Local && g.Delay == h.Delay && g.Trim == h.Trim && slices.Equal(g.Members, h.Members)
}

func (g groupConfig) advance() int {
	if !g.enabled() {
		return 0
	}
	// The pinned sender prewarms 3, 5 or 8 1024-sample AUs at 48 kHz.
	// Include their duration and a provisional 60 ms encoder/pipe budget.
	// Trim is a relative correction measured by the listener.
	frames := map[int]int{150: 3, 250: 5, 350: 8}[g.Delay]
	return g.Delay + (frames*1024+24)/48 + 60 + g.Trim
}
func cleanSpeakerName(name string) string {
	if !utf8.ValidString(name) {
		return ""
	}
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return -1
		}
		return r
	}, name))
	if utf8.RuneCountInString(name) > 40 {
		return ""
	}
	return name
}
func (m member) valid() bool {
	if len(m.ID) != 64 || m.Name == "" || cleanSpeakerName(m.Name) != m.Name {
		return false
	}
	_, err := hex.DecodeString(m.ID)
	return err == nil && strings.ToLower(m.ID) == m.ID
}
func (g groupConfig) valid() bool {
	if !g.enabled() {
		return g.equal(groupConfig{})
	}
	if len(g.Members) > maxMembers || (g.Delay != 150 && g.Delay != 250 && g.Delay != 350) || g.Trim < -100 || g.Trim > 200 || g.Trim%10 != 0 {
		return false
	}
	ids := map[string]bool{}
	for _, m := range g.Members {
		if !m.valid() || ids[m.ID] {
			return false
		}
		ids[m.ID] = true
	}
	return true
}

// A selection stores a pseudonymous identity, never a client-supplied
// address. Resolve again at the start of playback to handle DHCP changes.
type discovered struct {
	member
	IP string
}
type scanResult struct {
	host    string
	at      time.Time
	devices []discovered
}

func localSubnet(host string) (netip.Prefix, map[netip.Addr]bool) {
	var subnet netip.Prefix
	own := map[netip.Addr]bool{}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		p, err := netip.ParsePrefix(a.String())
		if err != nil || !p.Addr().Is4() {
			continue
		}
		own[p.Addr()] = true
		if p.Addr().String() == host && p.Addr().IsPrivate() {
			subnet = p.Masked()
		}
	}
	return subnet, own
}
func parseSpeakers(raw []byte, subnet netip.Prefix, own map[netip.Addr]bool) []discovered {
	result := []discovered{}
	ids, ips := map[string]int{}, map[string]int{}
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			continue
		}
		ip, e := netip.ParseAddr(f[1])
		if e != nil || !ip.Is4() || !ip.IsPrivate() || !subnet.Contains(ip) || own[ip] || ip == subnet.Addr() {
			continue
		}
		if subnet.Bits() < 31 && !subnet.Contains(ip.Next()) {
			continue
		}
		m := member{f[0], cleanSpeakerName(f[2])}
		if !m.valid() {
			continue
		}
		ids[m.ID]++
		ips[f[1]]++
		result = append(result, discovered{m, f[1]})
	}
	// A duplicate identity or address is ambiguous. Never guess.
	result = slices.DeleteFunc(result, func(d discovered) bool { return ids[d.ID] != 1 || ips[d.IP] != 1 })
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}
func groupTool(runtime, name string) string { return filepath.Join(runtime, "bin", "heyplay-"+name) }
func findSpeakers(ctx context.Context, runtime, host string, ms int) ([]discovered, error) {
	subnet, own := localSubnet(host)
	if !subnet.IsValid() || !filepath.IsAbs(runtime) {
		return nil, errors.New("网卡不可用")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(ms)*time.Millisecond+1500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, groupTool(runtime, "group"), "scan", host, strconv.Itoa(ms))
	var data bytes.Buffer
	cmd.Stdout = &data
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return parseSpeakers(data.Bytes(), subnet, own), nil
}

// Called with the panel lock held. Discovery must never hold up Stop.
func (p *panel) scanSpeakers(w http.ResponseWriter, r *http.Request) {
	host, runtime, rev := p.cfg.host, p.cfg.runtime, p.revisionLocked()
	if p.scanning || p.pending || host == "" {
		http.Error(w, "请先保存网卡设置，或稍后重试", 409)
		return
	}
	p.scanning = true
	p.mu.Unlock()
	found, err := findSpeakers(r.Context(), runtime, host, 2300)
	p.mu.Lock()
	p.scanning = false
	if rev != p.revisionLocked() || host != p.cfg.host {
		http.Error(w, "设置已变更，请刷新", 409)
		return
	}
	if err != nil {
		http.Error(w, "搜索失败，请检查网卡和发送组件", 503)
		return
	}
	p.scan = scanResult{host, time.Now(), found}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(found)
}

func (p *panel) selectedGroup(form url.Values) (groupConfig, bool) {
	var g groupConfig
	if !form.Has("members") {
		return g, false
	}
	if form.Get("members") == "" {
		return g, true
	}
	delay, e := strconv.Atoi(form.Get("delay"))
	trim, e2 := strconv.Atoi(form.Get("trim"))
	local := form.Get("local")
	if e != nil || e2 != nil || (local != "1" && local != "0") {
		return g, false
	}
	g.Delay, g.Trim, g.Local = delay, trim, local == "1"
	allowed := map[string]member{}
	for _, m := range p.cfg.group.Members {
		allowed[m.ID] = m
	}
	if p.scan.host == p.cfg.host && time.Since(p.scan.at) < 5*time.Minute {
		for _, d := range p.scan.devices {
			allowed[d.ID] = d.member
		}
	}
	for _, id := range strings.Split(form.Get("members"), ",") {
		m, ok := allowed[id]
		if !ok {
			return groupConfig{}, false
		}
		g.Members = append(g.Members, m)
	}
	return g, g.valid()
}

func groupStatus(cfg setup, s *stack) string {
	if !cfg.group.enabled() {
		return "将 AirPlay 2 投送到多台小爱"
	}
	if cfg.classic {
		return "AirPlay 1 下暂停 · 仅本机播放"
	}
	if s == nil || !cfg.air {
		return "已保存 · 等待开启 AirPlay"
	}
	if s.ap2 == nil || !s.ap2.Alive() {
		return "AirPlay 2 未就绪 · 组合暂停"
	}
	if s.group != nil {
		if msg := s.group.message(); msg != "" {
			return msg
		}
	}
	return fmt.Sprintf("已选 %d 台 · 等待 AirPlay 2", len(cfg.group.Members))
}

// Read fixed-format progress only. The sender never forwards upstream
// logs or remote metadata to the panel.
func readProgress(r io.Reader, ready chan<- struct{}, report func(int, int)) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 80), 128)
	if !scanner.Scan() || scanner.Text() != "ready" {
		return
	}
	close(ready)
	for scanner.Scan() {
		var mask, lost int
		if n, err := fmt.Sscanf(scanner.Text(), "sent %d %d", &mask, &lost); err != nil || n != 2 || mask < 0 || mask >= 1<<maxMembers || lost < 0 {
			return
		}
		report(mask, lost)
	}
}
