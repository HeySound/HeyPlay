// HeyPlay development receiver. Compiled only inside the pinned GPL lab tree.
// The fnOS panel starts idle and stores only the MiPlay receiver identity.
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/BearHero520/miair-plus/internal/airplay"
	"github.com/BearHero520/miair-plus/internal/airplay2"
	"github.com/BearHero520/miair-plus/internal/config"
	"github.com/BearHero520/miair-plus/internal/dlna"
	"github.com/BearHero520/miair-plus/internal/localaudio"
	"github.com/BearHero520/miair-plus/internal/media"
)

const name = "HeyPlay"
const initialVolume = 15
const limit = 30

// Only the standalone CLI experiment uses this limit. The fnOS application
// uses independent sender and output volumes in stack.go. Never
// touch the hardware mixer or redirect to the system's default sound card.
type limited struct{ *localaudio.Controller }

func (c limited) Volume(ctx context.Context, s config.Speaker, v int) error {
	return c.Controller.Volume(ctx, s, min(limit, max(0, v)))
}

type options struct {
	host, device, runtime, mode string
}

func main() {
	var o options
	flag.StringVar(&o.mode, "mode", "check", "check (loopback), check-all (includes MiPlay listener), list, classic (AirPlay + DLNA), or ap2 (AirPlay 2 + DLNA)")
	flag.StringVar(&o.host, "bind", "", "explicit LAN IPv4 address for reception")
	flag.StringVar(&o.device, "device", "", "exact playback endpoint from list")
	flag.StringVar(&o.runtime, "runtime", "", "trusted native component directory for AP2")
	flag.Parse()
	// Avoid writing request URLs, metadata or raw third-party logs to disk.
	log.SetOutput(io.Discard)
	if o.mode == "mic-probe" {
		if !captureTone(o.device) {
			os.Exit(1)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if os.Getenv("TRIM_APPDEST") != "" && (len(os.Args) == 1 || len(os.Args) == 2 && os.Args[1] == "status") {
		if err := servePanel(ctx, len(os.Args) == 2); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if o.mode == "check-all" {
		if err := checkStack(ctx, "/dev/null/disabled"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(ctx, o); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, o options) error {
	test := o.mode == "check"
	sp := config.Speaker{DID: "local:heyplay:loopback", Name: name, Type: "local", Enabled: true}
	if !test {
		if runtime.GOOS != "linux" || os.Geteuid() == 0 {
			return errors.New("use an unprivileged Linux account")
		}
		if o.mode != "classic" && o.mode != "ap2" && o.mode != "list" {
			return errors.New("unknown mode")
		}
		if o.mode != "list" {
			ip := net.ParseIP(o.host)
			if ip.To4() == nil || !ip.IsPrivate() || strings.Contains(o.host, ":") || o.device == "" {
				return errors.New("an explicit private IPv4 and playback device are required")
			}
		}
	} else {
		o.host, o.runtime = "127.0.0.1", ""
	}
	ffmpeg, _ := exec.LookPath("ffmpeg")
	if o.runtime != "" {
		if !filepath.IsAbs(o.runtime) {
			return errors.New("runtime must be an absolute path")
		}
		ffmpeg, _ = exec.LookPath(filepath.Join(o.runtime, "bin", "ffmpeg"))
	}
	if !test {
		d := localaudio.Discover(localaudio.DiscoverOptions{FFmpegPath: ffmpeg, RuntimeDir: o.runtime})
		for _, dev := range d.Devices {
			if o.mode == "list" {
				fmt.Printf("%s %s %s\n", dev.ALSAName, dev.Bus, dev.PlaybackAccess)
			}
			if dev.ALSAName == o.device && dev.PlaybackAccess == "ready" {
				if sp.AudioDevice != "" {
					return errors.New("ambiguous device")
				}
				sp.AudioDevice = dev.ALSAName
				sp.DID = "local:heyplay:" + o.host + ":" + dev.DID
			}
		}
		if o.mode == "list" {
			fmt.Println("backend:", d.Backend)
			return nil
		}
		if sp.AudioDevice == "" || !d.BackendReady {
			return errors.New("selected playback device or ALSA backend unavailable")
		}
	}
	// OPTIONS uses no decoder. Deliberately disable process execution
	// during the control-plane test, even when FFmpeg is installed.
	if test {
		ffmpeg = "/dev/null/disabled"
	}
	if ffmpeg == "" {
		return errors.New("FFmpeg missing")
	}
	if o.mode == "ap2" && o.runtime == "" {
		return errors.New("AP2 requires a separate verified runtime")
	}
	return receive(ctx, o, sp, ffmpeg, test)
}

func receive(parent context.Context, o options, sp config.Speaker, ffmpeg string, test bool) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	local := limited{localaudio.NewController(func() string { return ffmpeg }, func() string { return o.runtime }, nil, nil, func() int { return initialVolume })}
	defer local.CloseAll()
	// Expose the media fetch proxy only on loopback. The LAN gets the DLNA routes.
	mediaLn, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	proxy := media.NewProxy("http://"+mediaLn.Addr().String(), rand.Text())
	proxySrv := &http.Server{Handler: proxy, ReadHeaderTimeout: 3 * time.Second}
	defer proxySrv.Close()
	failed := make(chan error, 2)
	go func() { failed <- proxySrv.Serve(mediaLn) }()
	events := dlna.NewEvents(ctx)
	target := dlna.NewRenderer(ctx, sp, local, proxy, initialVolume)
	defer target.Close()
	target.Notify = func() { events.Changed(target) }
	id := dlna.UUID(sp.DID)
	routes := http.NewServeMux()
	routes.Handle("/dlna/", &dlna.HTTPHandler{Lookup: func(key string) *dlna.Renderer {
		if key == id {
			return target
		}
		return nil
	}, Events: events})
	srv := &http.Server{Handler: routes, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 12 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 32 << 10}
	ln, err := net.Listen("tcp4", net.JoinHostPort(o.host, "0"))
	if err != nil {
		return err
	}
	defer srv.Close()
	go func() { failed <- srv.Serve(ln) }()
	if !test {
		disc := dlna.NewDiscovery(o.host, ln.Addr().(*net.TCPAddr).Port)
		disc.Set([]string{id})
		if err := disc.Start(ctx); err != nil {
			return err
		}
		defer disc.Stop()
		fmt.Println("DLNA discovery started")
	}
	direct := func(ctx context.Context, rate, ch int, source string) (func([]byte) error, func(), error) {
		if test {
			return nil, nil, errors.New("loopback does not open audio devices")
		}
		sink, closeFn, err := local.OpenDirectPCM(ctx, sp, rate, ch, source, false)
		if err != nil {
			return nil, nil, err
		}
		return sink.WritePCM16LE, closeFn, nil
	}
	if o.mode == "ap2" {
		work, err := os.MkdirTemp("", "heyplay-ap2-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(work)
		receiver, err := airplay2.Start(ctx, airplay2.Options{Host: o.host, Name: name, Directory: work, Runtime: o.runtime, FFmpeg: ffmpeg, Target: target, DirectPCM: direct, SpeakerDID: sp.DID})
		if err != nil {
			fmt.Fprintln(os.Stderr, "AirPlay 2 unavailable, DLNA remains active")
		} else {
			defer receiver.Close()
			fmt.Println("AirPlay 2 process started, clock and audio unverified")
			go func() {
				for {
					select {
					case <-ctx.Done():
						return
					case <-time.After(time.Second):
						if !receiver.Alive() {
							fmt.Fprintln(os.Stderr, "AirPlay 2 stopped, DLNA remains active")
							return
						}
					}
				}
			}()
		}
	} else {
		ap, err := airplay.Start(ctx, o.host, name, sp.DID, ffmpeg, target, func(*media.Live) (string, func()) { return "", func() {} }, !test)
		if err != nil {
			return err
		}
		defer ap.Close()
		ap.SetDirectPCM(direct, nil)
		if test {
			return check(ln.Addr().String(), id, ap.Port())
		}
		fmt.Println("Classic AirPlay listener started")
	}
	select {
	case <-ctx.Done():
		return nil
	case err := <-failed:
		return err
	}
}

func check(addr, id string, port int) error {
	client := &http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	base := "http://" + addr + "/dlna/" + id
	resp, err := client.Get(base + "/description.xml")
	if err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 65536))
	resp.Body.Close()
	if err != nil || resp.StatusCode != 200 || !strings.Contains(string(data), name) || !strings.Contains(string(data), "MediaRenderer") {
		return errors.New("invalid DLNA description")
	}
	const urn = "urn:schemas-upnp-org:service:AVTransport:1"
	body := `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:GetTransportInfo xmlns:u="` + urn + `"><InstanceID>0</InstanceID></u:GetTransportInfo></s:Body></s:Envelope>`
	req, err := http.NewRequest("POST", base+"/AVTransport/control", strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("SOAPAction", `"`+urn+`#GetTransportInfo"`)
	resp, err = client.Do(req)
	if err != nil {
		return err
	}
	data, err = io.ReadAll(io.LimitReader(resp.Body, 65536))
	resp.Body.Close()
	if err != nil || resp.StatusCode != 200 || !strings.Contains(string(data), "<CurrentTransportState>STOPPED</CurrentTransportState>") {
		return errors.New("DLNA transport check failed")
	}
	c, err := net.DialTimeout("tcp4", "127.0.0.1:"+strconv.Itoa(port), 3*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err = io.WriteString(c, "OPTIONS * RTSP/1.0\r\nCSeq: 1\r\n\r\n"); err != nil {
		return err
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "RTSP/1.0 200 ") {
		return errors.New("AirPlay RTSP check failed")
	}
	fmt.Println("OK: loopback DLNA description, SOAP GetTransportInfo, classic AirPlay RTSP OPTIONS")
	return nil
}
