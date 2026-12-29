package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/localaudio"
)

func TestPanelVolumeAndRestore(t *testing.T) {
	cfg := multiConfig(t)
	cfg.auto = true
	name := "USB · DAC (hw:2,0)"
	inputs := func(c setup) ([]choice, []choice) {
		return []choice{{cfg.host, "Ethernet", true}}, []choice{{usbA, name, true}, {usbB, "USB · B (hw:3,0)", false}, {analog, "Analog (hw:0,0)", false}}
	}
	p := &panel{cfg: cfg, parent: t.Context(), csrf: "lab", inputs: inputs, start: startStack}
	defer p.stop()
	hosts, devices := inputs(cfg)
	p.saved = preferenceFor(cfg, hosts, devices)
	before := p.snapshot().Revision
	post := func(key, value, rev string, want int) {
		t.Helper()
		f := url.Values{"action": {"volume"}, "protocol": {key}, "value": {value}, "csrf": {"lab"}, "rev": {rev}, "device": {usbB}}
		r := httptest.NewRequest("POST", prefix+"/control", strings.NewReader(f.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-Trim-Isadmin", "true")
		r.Header.Set("X-Trim-Userid", "42")
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: got %d want %d: %s", value, w.Code, want, w.Body)
		}
		if want == 200 {
			var result struct {
				Revision string
				Level    int
			}
			if json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Revision != p.snapshot().Revision || result.Level != p.saved.volume(cfg.outputFor(key)).effective() {
				t.Fatal("wrong volume response")
			}
		}
	}
	set := func(key, value string) { t.Helper(); post(key, value, p.snapshot().Revision, 200) }
	for _, raw := range []string{"", "-1", "101", "1.5", "+40", " 22", "00", "9999999999999999999999999"} {
		post("dlna", raw, before, 400)
	}
	post("other", "20", before, 400)
	set("dlna", "62")
	if p.stack != nil || len(p.snapshot().Volumes) != 3 {
		t.Fatal("idle edit started service or lost outputs")
	}
	post("dlna", "99", before, 409)
	s, err := p.launch(cfg, p.saved)
	if err != nil {
		t.Fatal(err)
	}
	p.stack = s
	if s.busFor(analog).volume.Load() != 62 || s.busFor(usbB).volume.Load() != 30 {
		t.Fatal("incorrect startup gain")
	}
	set("airplay", "79")
	set("dlna", "0")
	if s.busFor(analog).volume.Load() != 0 || s.busFor(usbB).volume.Load() != 79 || s.bus.volume.Load() != 30 || p.stack != s || !strings.Contains(s.busFor(analog).playback().Advice, "静音") {
		t.Fatal("mute leaked or restarted receiver")
	}
	name = "USB · Replacement (hw:2,0)"
	post("miplay", "100", p.snapshot().Revision, 409)
	name = "USB · DAC (hw:2,0)"
	p.configure(url.Values{"action": {"assign"}, "airplay_output": {usbB}, "dlna_output": {analog}, "miplay_output": {""}})
	if p.stack != s {
		t.Fatal("unnecessary restart")
	}
	p.stop()
	p.load()
	if !p.pending || !p.restoreOnce(true) || p.stack == nil || p.stack.busFor(analog).volume.Load() != 0 || p.stack.busFor(usbB).volume.Load() != 79 {
		t.Fatal("volume or mute lost on restart")
	}
	set("dlna", "restore")
	if p.stack.busFor(analog).volume.Load() != 62 {
		t.Fatal("lost pre-mute level")
	}
	p.cfg.data = t.TempDir() + "/missing"
	post("dlna", "100", p.snapshot().Revision, 500)
	if p.stack.busFor(analog).volume.Load() != 62 {
		t.Fatal("uncommitted setting applied")
	}
	v := preferences{Device: usbB, Output: "Other DAC"}
	v.keepVolumes(p.saved)
	if len(v.Volumes) != 0 {
		t.Fatal("gain leaked into replacement device")
	}
}

func TestOutputVolumeLivePCM(t *testing.T) {
	for _, label := range []string{"AirPlay 1", "小米妙播"} {
		t.Run(label, func(t *testing.T) {
			ctx := t.Context()
			samples := new(sampleWriter)
			opens := 0
			b := newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) {
				opens++
				return localaudio.OpenPCMSink(c, localaudio.SinkOptions{CustomWriter: samples})
			})
			defer b.close()
			input := targetFor(b, label)
			send, finish, err := input.open(ctx, 44100, 2, label)
			if err != nil {
				t.Fatal(err)
			}
			defer finish()
			frame := []byte{0, 64, 0, 192}
			check := func(level float64) {
				t.Helper()
				samples.Reset()
				if err := send(frame); err != nil {
					t.Fatal(err)
				}
				gain := math.Pow(level/100, 1.8)
				for i, base := range []float64{16384, -16384} {
					got := int16(binary.LittleEndian.Uint16(samples.Bytes()[i*2:]))
					if math.Abs(float64(got)-base*gain) > 1 {
						t.Fatalf("level %.1f: got %d want %.2f", level, got, base*gain)
					}
				}
			}
			check(15)
			for _, master := range []int{30, 80, 100, 0, 45} {
				b.volume.Store(int32(master))
				for _, sender := range []int{0, 15, 30, 40, 70, 100} {
					if err := input.SetVolume(ctx, sender); err != nil {
						t.Fatal(err)
					}
					check(float64(master*sender) / 100)
				}
			}
			if opens != 1 {
				t.Fatalf("reopened %d times", opens)
			}
		})
	}
}

type measuredFrames chan int16

func (m measuredFrames) Write(frame []byte) (int, error) {
	m <- int16(binary.LittleEndian.Uint16(frame))
	return len(frame), nil
}
func (measuredFrames) Close() error { return nil }

func TestDLNAVolumeSOAP(t *testing.T) {
	cfg := multiConfig(t)
	cfg.mi, cfg.air = false, false
	// Replace the decoder with a single fixed stereo frame, not a sound card.
	cfg.ffmpeg = cfg.data + "/decoder"
	if err := os.WriteFile(cfg.ffmpeg, []byte(`#!/bin/sh
printf '\000\100\000\100'
`), 0700); err != nil {
		t.Fatal(err)
	}
	s, err := startStack(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	frames := make(measuredFrames, 16)
	bus := s.busFor(analog)
	bus.open = func(ctx context.Context) (*localaudio.PCMSink, error) {
		return localaudio.OpenPCMSink(ctx, localaudio.SinkOptions{CustomWriter: frames})
	}
	measure := func(n int) {
		t.Helper()
		if err := s.renderer.SetURI("https://fixture.invalid/volume.wav", ""); err != nil {
			t.Fatal(err)
		}
		if err := s.renderer.Play(t.Context()); err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-frames:
			want := 16384 * math.Pow(float64(n)*0.30/100, 1.8)
			if math.Abs(float64(got)-want) > 1 {
				t.Fatalf("sender %d: got %d want %.2f", n, got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no decoded frame")
		}
		if err := s.renderer.Stop(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	call := func(action, args string) string {
		t.Helper()
		const urn = "urn:schemas-upnp-org:service:RenderingControl:1"
		body := fmt.Sprintf(`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:%s xmlns:u="%s"><InstanceID>0</InstanceID><Channel>Master</Channel>%s</u:%s></s:Body></s:Envelope>`, action, urn, args, action)
		req, err := http.NewRequestWithContext(t.Context(), "POST", "http://"+s.web+"/dlna/"+s.dlnaID+"/RenderingControl/control", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "text/xml")
		req.Header.Set("SOAPAction", `"`+urn+"#"+action+`"`)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			t.Fatalf("%s: %d %s", action, resp.StatusCode, data)
		}
		return string(data)
	}
	for _, n := range []int{0, 20, 40, 75, 100} {
		call("SetVolume", fmt.Sprintf("<DesiredVolume>%d</DesiredVolume>", n))
		if !strings.Contains(call("GetVolume", ""), fmt.Sprintf("<CurrentVolume>%d</CurrentVolume>", n)) {
			t.Fatal("volume not reflected")
		}
		measure(n)
	}
	call("SetMute", "<DesiredMute>1</DesiredMute>")
	if !strings.Contains(call("GetMute", ""), "<CurrentMute>1</CurrentMute>") {
		t.Fatal("mute ignored")
	}
	measure(0)
	if s.busFor(analog).volume.Load() != 30 {
		t.Fatal("remote sender changed speaker level")
	}
}

// Two panels can control the same physical speaker through different
// protocol names. Changing a volume consumes the shared edit revision once.
func TestConcurrentPanelGainSingleRevision(t *testing.T) {
	cfg := multiConfig(t)
	cfg.routes = routes{}
	inputs := func(c setup) ([]choice, []choice) {
		return []choice{{c.host, "Ethernet", true}}, []choice{{c.device, "USB · Shared (hw:2,0)", true}}
	}
	p := &panel{cfg: cfg, parent: t.Context(), csrf: "lab", inputs: inputs}
	h, d := inputs(cfg)
	p.saved = preferenceFor(cfg, h, d)
	initial := p.snapshot()
	type result struct{ level, code int }
	start := make(chan struct{})
	const clients = 6
	results := make(chan result, clients)
	for i := 0; i < clients; i++ {
		go func(i int) {
			level := 41 + i
			f := url.Values{"action": {"volume"}, "protocol": {protocolKeys[i%len(protocolKeys)]}, "value": {fmt.Sprint(level)}, "csrf": {"lab"}, "rev": {initial.Revision}}
			r := httptest.NewRequest(http.MethodPost, prefix+"/control", strings.NewReader(f.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("X-Trim-Isadmin", "true")
			r.Header.Set("X-Trim-Userid", "42")
			w := httptest.NewRecorder()
			<-start
			p.ServeHTTP(w, r)
			results <- result{level, w.Code}
		}(i)
	}
	close(start)
	winner, conflicts := 0, 0
	for i := 0; i < clients; i++ {
		r := <-results
		switch r.code {
		case http.StatusOK:
			winner = r.level
		case http.StatusConflict:
			conflicts++
		default:
			t.Errorf("volume status %d", r.code)
		}
	}
	if winner == 0 || conflicts != clients-1 {
		t.Fatalf("winner=%d conflicts=%d", winner, conflicts)
	}
	after := p.snapshot()
	if after.Inventory != initial.Inventory || after.Revision == initial.Revision || len(after.Volumes) != 1 || after.Volumes[0].Level != winner {
		t.Fatal("shared speaker or panel revision does not match the accepted edit")
	}
	restored := &panel{cfg: cfg}
	restored.load()
	if restored.problem != "" || len(restored.saved.Volumes) != 1 || restored.saved.volume(cfg.device).effective() != winner {
		t.Fatal("a stale write replaced the accepted value on disk")
	}
}
