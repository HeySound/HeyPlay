package main

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BearHero520/miair-plus/internal/config"
	"github.com/BearHero520/miair-plus/internal/dlna"
	"github.com/BearHero520/miair-plus/internal/localaudio"
	"github.com/BearHero520/miair-plus/internal/media"
)

// Only substitute the upstream CDN. The proxy's redirect policy stays in place.
type musicOrigin func(http.ResponseWriter, *http.Request)

func (serve musicOrigin) RoundTrip(r *http.Request) (*http.Response, error) {
	w := httptest.NewRecorder()
	serve(w, r)
	resp := w.Result()
	resp.Request = r
	return resp, nil
}

type musicPCM struct {
	bytes.Buffer
	done chan struct{}
}

func TestDLNASourceAddresses(t *testing.T) {
	local := []net.Addr{
		&net.IPNet{IP: net.ParseIP("192.168.5.10"), Mask: net.CIDRMask(24, 32)},
		&net.IPNet{IP: net.ParseIP("fd00::10"), Mask: net.CIDRMask(64, 128)},
	}
	for _, raw := range []string{"192.168.5.10", "::ffff:192.168.5.10", "fd00::10", "127.0.0.1", "::1", "169.254.1.1", "fe80::1", "239.255.255.250", "0.0.0.0", "255.255.255.255"} {
		if media.CanDialAudioIP(net.ParseIP(raw), local) {
			t.Errorf("unexpected local or non-unicast source %s", raw)
		}
	}
	for _, raw := range []string{"192.168.5.11", "fd00::11", "192.0.2.1", "2001:db8::1"} {
		if !media.CanDialAudioIP(net.ParseIP(raw), local) {
			t.Errorf("expected peer or remote source %s", raw)
		}
	}
}

func (w *musicPCM) Close() error { close(w.done); return nil }

// Standard AVTransport control point, no proprietary client or real media URLs.
func TestHeyPlayDLNAMusic(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("no_proxy", "127.0.0.1,localhost")
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	for _, tc := range []struct {
		name, format, mime string
		redirect, expired  bool
	}{
		{"direct-flac", "flac", "audio/flac", false, false},
		{"direct-m4a", "mp4", "audio/mp4", false, false},
		{"redirect-mp3", "mp3", "audio/mpeg", true, false},
		{"flv-aac", "flv", "video/x-flv", false, false},
		{"flv-mp3", "flv", "application/octet-stream", true, false},
		{"expired-403", "mp3", "audio/mpeg", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
			defer cancel()
			var signal []byte
			if !tc.expired {
				args := []string{"-nostdin", "-v", "error", "-f", "lavfi", "-i",
					"sine=frequency=997:duration=0.2:sample_rate=44100", "-ac", "2"}
				if tc.format == "mp4" {
					args = append(args, "-c:a", "aac", "-movflags", "frag_keyframe+empty_moov")
				}
				if tc.format == "flv" {
					codec := "aac"
					if tc.name == "flv-mp3" {
						codec = "libmp3lame"
					}
					args = append(args, "-c:a", codec, "-flvflags", "no_duration_filesize")
				}
				cmd := exec.CommandContext(ctx, ffmpeg, append(args, "-f", tc.format, "pipe:1")...)
				var err error
				if signal, err = cmd.Output(); err != nil || len(signal) < 24 {
					t.Fatalf("encode %s test tone: %v", tc.format, err)
				}
			}

			// Fixed test clock. Any reordering, query decoding, or missing XML
			// escaping changes the URL and must fail even in the 403 case.
			const now = 1000
			expires := now + 60
			if tc.expired {
				expires = now - 1
			}
			query := fmt.Sprintf("?expires=%d&sig=fixture%%2F+x%%2B%%3D&part=2&part=1", expires)
			uri := "https://origin.invalid/data%2Fclip." + tc.format + query
			edge := "https://edge.invalid/clip." + tc.format + query
			var origin, redirected, ranged, forbidden atomic.Bool
			proxy := media.NewProxy("", "music-fixture")
			proxy.Client.Transport = musicOrigin(func(w http.ResponseWriter, r *http.Request) {
				if r.UserAgent() != "HeyPlay/1.2.0-beta.1" {
					t.Errorf("unexpected media user agent %q", r.UserAgent())
				}
				switch r.URL.String() {
				case uri:
					origin.Store(true)
					if expires < now {
						forbidden.Store(true)
						http.Error(w, "expired", http.StatusForbidden)
						return
					}
					if tc.redirect {
						w.Header().Set("Location", edge)
						w.WriteHeader(http.StatusFound)
						return
					}
				case edge:
					redirected.Store(true)
				default:
					t.Error("upstream URL changed")
					http.Error(w, "unknown fixture", http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", tc.mime)
				http.ServeContent(w, r, "clip."+tc.format, time.Time{}, bytes.NewReader(signal))
				if r.Method == "GET" && r.Header.Get("Range") != "" && w.Header().Get("Content-Range") != "" {
					ranged.Store(true)
				}
			})
			transport := &musicTransport{next: proxy.Client.Transport}
			proxy.Client.Transport = transport
			server := httptest.NewServer(proxy)
			defer server.Close()
			proxy.Base = server.URL
			pcm := &musicPCM{done: make(chan struct{})}
			ctrl := localaudio.NewController(func() string { return ffmpeg }, nil, nil, nil, func() int { return initialSenderVolume })
			defer ctrl.CloseAll()
			ctrl.SetOutput(func(localaudio.SinkOptions) (io.WriteCloser, error) { return pcm, nil })
			sp := config.Speaker{Name: "HeyPlay", DID: "local:alsa:DAC:0", Type: "local", AudioDevice: "plughw:CARD=DAC,DEV=0", Enabled: true}
			renderer := dlna.NewRenderer(ctx, sp, ctrl, proxy, initialSenderVolume)
			defer renderer.Close()
			desc := dlna.Description(renderer)
			if strings.Contains(desc, "QPlay") || !strings.Contains(desc, "<friendlyName>HeyPlay</friendlyName>") ||
				!strings.Contains(desc, "<manufacturer>HeySound</manufacturer>") || !strings.Contains(desc, "<modelNumber>1.2.0-beta.1</modelNumber>") {
				t.Fatal("wrong DLNA identity or capability claim")
			}
			h := &dlna.HTTPHandler{Lookup: func(string) *dlna.Renderer { return renderer }, Events: dlna.NewEvents(ctx)}
			soap := func(action, args string, want int) {
				t.Helper()
				const urn = "urn:schemas-upnp-org:service:AVTransport:1"
				body := fmt.Sprintf(`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:%s xmlns:u="%s"><InstanceID>0</InstanceID>%s</u:%s></s:Body></s:Envelope>`, action, urn, args, action)
				req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/dlna/dac/AVTransport/control", strings.NewReader(body))
				req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
				req.Header.Set("SOAPAction", `"`+urn+"#"+action+`"`)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, req)
				if !strings.HasSuffix(w.Header().Get("Server"), "HeyPlay/1.2.0-beta.1") {
					t.Fatal("unexpected DLNA server version")
				}
				if w.Code != want || (want == 500 && !strings.Contains(w.Body.String(), "<s:Fault>")) {
					t.Fatalf("%s HTTP %d, want %d: %s", action, w.Code, want, w.Body.String())
				}
			}
			didl := fmt.Sprintf(`<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/">
<item id="42" parentID="0" restricted="1"><dc:title>试音 &amp; 校验</dc:title><upnp:artist>合成信号</upnp:artist>
<upnp:class>object.item.audioItem.musicTrack</upnp:class><res protocolInfo="http-get:*:%s:*" duration="00:00:00.200">%s</res></item></DIDL-Lite>`, tc.mime, html.EscapeString(uri))
			args := "<CurrentURI>" + html.EscapeString(uri) + "</CurrentURI><CurrentURIMetaData>" + html.EscapeString(didl) + "</CurrentURIMetaData>"
			soap("SetAVTransportURI", args, 200)
			s := renderer.Snapshot()
			if s.URI != uri || s.Metadata != didl || s.NowPlaying.Title != "试音 & 校验" || s.NowPlaying.Artist != "合成信号" {
				t.Fatal("signed URI or UTF-8 DIDL-Lite metadata did not survive SOAP")
			}
			want := 200
			if tc.expired {
				want = 500
			}
			soap("Play", "<Speed>1</Speed>", want)
			select {
			case <-pcm.done:
			case <-ctx.Done():
				t.Fatal("output did not close")
			}
			t.Logf("Play %d, redirect=%t, decoder Range=%t, forbidden=%t, PCM=%d", want, redirected.Load(), ranged.Load(), forbidden.Load(), pcm.Len())
			if !origin.Load() || redirected.Load() != tc.redirect || forbidden.Load() != tc.expired {
				t.Fatal("unexpected upstream request path")
			}
			if tc.expired {
				if !strings.Contains(transport.status(), "拒绝访问") || strings.Contains(transport.status(), "sig=") {
					t.Fatal("unsafe or missing explanation")
				}
				if pcm.Len() != 0 || renderer.Snapshot().State == "PLAYING" {
					t.Fatal("expired resource played or claimed playback")
				}
				return
			}
			// MP3 encoders may add padding when writing to a non-seekable pipe.
			const size = 44100 / 5 * 4
			if pcm.Len() < size || (tc.format == "flac" && pcm.Len() != size) || pcm.Len()%4 != 0 || len(bytes.Trim(pcm.Bytes(), "\x00")) == 0 {
				t.Fatal("expected complete non-silent stereo PCM")
			}
			if tc.format == "flv" {
				if transport.status() != "" {
					t.Fatal(transport.status())
				}
				return
			}
			if tc.format == "flac" {
				pcm = &musicPCM{done: make(chan struct{})}
				soap("Seek", "<Unit>REL_TIME</Unit><Target>00:00:00.100</Target>", 200)
				select {
				case <-pcm.done:
				case <-ctx.Done():
					t.Fatal("seek stalled")
				}
				if pcm.Len() != size/2 {
					t.Fatalf("seek expected half the signal, got %d", pcm.Len())
				}
			}
			// FFmpeg's initial range probe depends on its version. Always verify
			// a nonzero bounded range and its exact bytes through the proxy.
			target, err := proxy.URL(uri)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, target, nil)
			req.Header.Set("Range", "bytes=7-23")
			w := httptest.NewRecorder()
			proxy.ServeHTTP(w, req)
			if w.Code != http.StatusPartialContent || w.Header().Get("Content-Range") != fmt.Sprintf("bytes 7-23/%d", len(signal)) || !bytes.Equal(w.Body.Bytes(), signal[7:24]) {
				t.Fatal("expected exact HTTP 206 range response")
			}
		})
	}
}

// Exercise real decoder ownership, including a paused DLNA source which
// would never notice a revoked output by attempting another PCM write.
type pacedOutput struct{}

func (pacedOutput) Write(b []byte) (int, error) { time.Sleep(time.Millisecond * 3); return len(b), nil }
func (pacedOutput) Close() error                { return nil }

func TestDecoderExitStatus(t *testing.T) {
	// The same one-frame prefix precedes both a clean and a failed decode.
	for _, code := range []string{"0", "1"} {
		t.Run("exit-"+code, func(t *testing.T) {
			ff := filepath.Join(t.TempDir(), "decoder")
			if err := os.WriteFile(ff, []byte("#!/bin/sh\nprintf xxxx\nexit "+code+"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			ctx := t.Context()
			b := newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) {
				return localaudio.OpenPCMSink(c, localaudio.SinkOptions{SampleRate: 44100, Channels: 2, CustomWriter: new(sampleWriter)})
			})
			defer b.close()
			ctrl := localaudio.NewController(func() string { return ff }, nil, nil, nil, nil)
			defer ctrl.CloseAll()
			var out *stream
			ctrl.SetOutput(func(localaudio.SinkOptions) (io.WriteCloser, error) {
				out = b.begin(ctx, "DLNA")
				return out, nil
			})
			sp := config.Speaker{DID: "local:dac", Type: "local", AudioDevice: "plughw:CARD=DAC,DEV=0", Enabled: true}
			if err := ctrl.Play(ctx, sp, "http://127.0.0.1/media/fixture"); err != nil {
				t.Fatal(err)
			}
			select {
			case <-out.Done():
				if b.endedNormally() != (code == "0") {
					t.Fatal("incorrect decision to advance the DLNA queue")
				}
			case <-time.After(3 * time.Second):
				t.Fatal("decoder did not close")
			}
		})
	}
}

func TestMusicResumeAfterHandoff(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	data, err := exec.CommandContext(ctx, ff, "-v", "error", "-f", "lavfi", "-i", "anullsrc=channel_layout=stereo:sample_rate=44100", "-t", "5", "-f", "wav", "pipe:1").Output()
	if err != nil {
		t.Fatal(err)
	}
	b := newBus(ctx, func(c context.Context) (*localaudio.PCMSink, error) {
		return localaudio.OpenPCMSink(c, localaudio.SinkOptions{SampleRate: 44100, Channels: 2, CustomWriter: pacedOutput{}})
	})
	defer b.close()
	proxy := media.NewProxy("", "test")
	var requests atomic.Int32
	proxy.Client.Transport = &musicTransport{next: musicOrigin(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.ServeContent(w, r, "tone.wav", time.Time{}, bytes.NewReader(data))
	})}
	web := httptest.NewServer(proxy)
	defer web.Close()
	proxy.Base = web.URL
	ctrl := limited{localaudio.NewController(func() string { return ff }, nil, nil, nil, func() int { return 15 })}
	defer ctrl.CloseAll()
	ctrl.SetOutput(func(localaudio.SinkOptions) (io.WriteCloser, error) { return b.begin(ctx, "DLNA"), nil })
	sp := config.Speaker{DID: "local:dac", Type: "local", AudioDevice: "plughw:CARD=DAC,DEV=0", Enabled: true}
	r := dlna.NewRenderer(ctx, sp, ctrl, proxy, 15)
	defer r.Close()
	go r.ObserveLocal(ctx, b.endedNormally)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	wait := func(ok func() bool) {
		t.Helper()
		for !ok() {
			select {
			case <-ctx.Done():
				t.Fatalf("timeout, state=%s active=%s", r.Snapshot().State, b.active())
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
	const uri = "https://fixture.invalid/tone.wav"
	check(r.SetURI(uri, ""))
	check(r.Play(ctx))
	wait(func() bool { return b.active() == "DLNA" })
	check(r.Pause(ctx))
	check(r.SetNext("https://fixture.invalid/next.wav", ""))
	micast := b.begin(ctx, "MiPlay")
	_, err = micast.Write([]byte{0, 1, 0, 1})
	check(err)
	wait(func() bool { return r.Snapshot().State == "STOPPED" })
	if b.active() != "MiPlay" || r.Snapshot().URI != uri {
		t.Fatal("stale stop or automatic next after loss")
	}
	before := requests.Load()
	check(r.Play(ctx))
	wait(func() bool { return b.active() == "DLNA" })
	if requests.Load() <= before {
		t.Fatal("no new source after handoff")
	}
	check(r.Stop(ctx))
}
