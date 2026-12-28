package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
)

func TestGroupDiscoveryBoundaries(t *testing.T) {
	lan := netip.MustParsePrefix("192.168.7.0/24")
	own := map[netip.Addr]bool{netip.MustParseAddr("192.168.7.5"): true}
	id := strings.Repeat("d", 64)
	row := func(key, host string) string { return key + "\t" + host + "\t客厅\n" }
	for _, ip := range []string{"127.0.0.1", "192.168.7.5", "192.168.7.0", "192.168.7.255", "192.168.8.3", "::1", "8.8.8.8", "239.0.0.1", "10.4.1.1", "x"} {
		if found := parseSpeakers([]byte(row(id, ip)), lan, own); len(found) != 0 {
			t.Fatalf("off-network target accepted: %v", found)
		}
	}
	a := row(id, "192.168.7.7")
	for _, bad := range []string{a + row(id, "192.168.7.8"), a + row(strings.Repeat("a", 64), "192.168.7.7"), row("garbage", "192.168.7.9")} {
		if len(parseSpeakers([]byte(bad), lan, own)) > 0 {
			t.Fatal("ambiguous mapping")
		}
	}
	g := groupConfig{Members: []member{{id, "客厅"}}, Delay: 250}
	ips, _ := resolveGroup(g, parseSpeakers([]byte(row(id, "192.168.7.11")), lan, own))
	if !slices.Equal(ips, []string{"192.168.7.11"}) {
		t.Fatal(ips)
	}
}

func TestGroupControlAndRestore(t *testing.T) {
	cfg := multiConfig(t)
	cfg.mi, cfg.air, cfg.dl = false, false, false
	cfg.routes = routes{}
	inputs := func(c setup) ([]choice, []choice) {
		return []choice{{cfg.host, "网卡", true}}, []choice{{usbA, "USB", true}}
	}
	p := &panel{cfg: cfg, csrf: "test", inputs: inputs, parent: t.Context()}
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	p.scan = scanResult{cfg.host, time.Now(), []discovered{{member{a, "客厅"}, "10.0.0.10"}, {member{b, "书房"}, "10.0.0.11"}}}
	form := url.Values{"members": {a + "," + b}, "local": {"1"}, "delay": {"250"}, "trim": {"0"}, "host": {"bad"}, "device": {"bad"}, "action": {"group"}, "csrf": {"test"}}
	send := func(admin bool) int {
		r := httptest.NewRequest("POST", prefix+"/control", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if admin {
			r.Header.Set("X-Trim-Isadmin", "true")
			r.Header.Set("X-Trim-Userid", "test")
		}
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		return w.Code
	}
	form.Set("rev", p.snapshot().Revision)
	if send(false) != 403 {
		t.Fatal("non-admin accepted")
	}
	form.Set("csrf", "invalid")
	if send(true) != 403 {
		t.Fatal("missing CSRF check")
	}
	form.Set("csrf", "test")
	if send(true) != 303 || p.problem != "" || p.stack != nil || p.cfg.host != cfg.host || p.cfg.device != cfg.device || !p.cfg.group.enabled() {
		t.Fatal(p.problem)
	}
	if send(true) != 409 {
		t.Fatal("stale group accepted")
	}
	q := &panel{cfg: cfg, inputs: inputs}
	q.load()
	if !q.cfg.group.equal(p.cfg.group) || q.pending || q.cfg.air || q.cfg.dl || q.cfg.mi {
		t.Fatal("bad restore")
	}
	data, err := os.ReadFile(p.settingsFile())
	if err != nil || bytes.Contains(data, []byte("10.0.0.")) {
		t.Fatal("saved transient IP")
	}
	for key, bad := range map[string]string{"members": a + "," + a, "delay": "-1", "local": "true", "trim": "201"} {
		tmp := form.Get(key)
		form.Set(key, bad)
		if _, ok := p.selectedGroup(form); ok {
			t.Error("bad input accepted", key)
		}
		form.Set(key, tmp)
	}
	for _, id := range []string{"10.0.0.1", "https://host", strings.Repeat("f", 64)} {
		form.Set("members", id)
		if _, ok := p.selectedGroup(form); ok {
			t.Error("undiscovered target")
		}
	}
	p.scan.at = time.Now().Add(-6 * time.Minute)
	p.cfg.group = groupConfig{}
	form.Set("members", a)
	if _, ok := p.selectedGroup(form); ok {
		t.Fatal("expired scan")
	}
	form.Set("members", "")
	if group, ok := p.selectedGroup(form); !ok || group.enabled() {
		t.Fatal("cannot clear")
	}
}

func TestGroupGenerationsAndQueue(t *testing.T) {
	g := &miGroup{}
	ctx, cancel := context.WithCancel(t.Context())
	old := &groupStream{group: g, ctx: ctx, cancel: cancel, audio: make(chan []byte, 1)}
	newer := &groupStream{group: g, ctx: t.Context()}
	g.current = newer
	old.ready.Store(true)
	raw := []byte{42, 1, 2, 3}
	for i := 0; i < 20; i++ {
		raw[0] = byte(i)
		old.Write(raw)
	}
	clear(raw)
	if (<-old.audio)[0] != 19 || old.dropped.Load() != 19 {
		t.Fatal("unbounded or stale queue")
	}
	newer.report("new", true)
	old.report("late", false)
	old.Close()
	old.Write(raw)
	if g.message() != "new" || !g.active() || len(old.audio) > 0 {
		t.Fatal("stale sender affected new group")
	}
}
func TestGroupNetworkOnlyDoesNotTakeLocalBus(t *testing.T) {
	b := newBus(t.Context(), func(context.Context) (*localaudio.PCMSink, error) { t.Fatal("opened local device"); return nil, nil })
	defer b.close()
	target := targetFor(b, "AirPlay 2")
	g := &miGroup{cfg: groupConfig{Members: []member{{strings.Repeat("a", 64), "A"}}, Delay: 250}}
	target.group = g
	send, closeFn, err := target.open(t.Context(), 44100, 2, "airplay2")
	if err != nil {
		t.Fatal(err)
	}
	if err := send(make([]byte, 4096)); err != nil || b.port.Busy() {
		t.Fatal("unexpected local claim", err)
	}
	closeFn()
	g.wg.Wait()
	if g.message() != "" || g.active() {
		t.Fatal("late error")
	}
}
func TestGroupReadProgress(t *testing.T) {
	ready := make(chan struct{})
	var seen []int
	readProgress(strings.NewReader("ready\nsent 3 0\nsent 1 1\nsent 3 1\nsent 64 0\n"), ready, func(n, lost int) { seen = append(seen, n) })
	select {
	case <-ready:
	default:
		t.Fatal("not ready")
	}
	if !slices.Equal(seen, []int{3, 1, 3}) {
		t.Fatal(seen)
	}
}
func TestGroupLatencyBudget(t *testing.T) {
	for delay, want := range map[int]int{150: 274, 250: 417, 350: 581} {
		g := groupConfig{Members: []member{{strings.Repeat("b", 64), "B"}}, Delay: delay}
		if !g.valid() || g.advance() != want {
			t.Fatal(g.advance())
		}
	}
	if (groupConfig{}).advance() != 0 {
		t.Fatal("disabled group changed playback")
	}
}

func TestGroupMissingInterfaceCanBeReplaced(t *testing.T) {
	cfg := multiConfig(t)
	cfg.routes = routes{}
	cfg.air, cfg.mi, cfg.dl = false, false, false
	cfg.group = groupConfig{Members: []member{{strings.Repeat("c", 64), "书房"}}, Delay: 250}
	nextHost := "192.168.7.5"
	inputs := func(c setup) ([]choice, []choice) {
		return []choice{{nextHost, "LAN", true}}, []choice{{usbA, "USB", true}}
	}
	p := &panel{cfg: cfg, inputs: inputs, scan: scanResult{host: cfg.host}}
	p.configure(url.Values{"action": {"route"}, "host": {nextHost}, "device": {usbA}})
	if p.problem != "" || p.cfg.host != nextHost || p.scan.host != "" || !cfg.group.equal(p.saved.Group) || p.saved.Enabled {
		t.Fatal("blocked interface recovery", p.problem)
	}
}
