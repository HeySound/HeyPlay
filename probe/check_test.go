package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutputs(t *testing.T) {
	pcm := `00-00: ALC Analog : ALC Analog : playback 1 : capture 1
00-03: HDMI 0 : HDMI 0 : playback 1
00-04: Front : capture 1
09-11: USB Audio : PrivateDeviceName : playback 1
../../dev/null: playback 1`
	states := map[string]error{"pcmC0D0p": nil, "pcmC0D3p": os.ErrPermission, "pcmC9D11p": os.ErrNotExist}
	got := outputs(strings.NewReader(pcm), func(name string) error {
		err, ok := states[name]
		if !ok {
			t.Fatalf("unexpected device %q", name)
		}
		return err
	})
	if len(got) != 3 || got[0].Label != "模拟输出候选" || got[0].Level != "ok" ||
		got[1].State != "缺少读写权限" || got[2].State != "节点缺失" ||
		strings.Contains(fmt.Sprint(got), "PrivateDeviceName") {
		t.Fatal(got)
	}
}

func TestNoPlayback(t *testing.T) {
	got := outputs(strings.NewReader("00-01: USB Audio : capture 1\n"), nil)
	if len(got) != 1 || got[0].State != "未发现播放设备" {
		t.Fatal(got)
	}
}

func TestMissingProc(t *testing.T) {
	for _, r := range network(t.TempDir()) {
		if r.Level != "warn" || r.State == "未见绑定" {
			t.Fatal(r)
		}
	}
}

func TestProtocolPorts(t *testing.T) {
	dir := t.TempDir()
	put := func(name, data string) {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	h := " sl local_address rem_address st\n"
	put("sys/net/ipv4/ip_unprivileged_port_start", "1024\n")
	put("net/udp", h+"0: 00000000:013F 00000000:0000 07\n")
	put("net/udp6", h+"1: 00000000000000000000000000000000:14E9 00000000000000000000000000000000:0000 07\n")
	put("net/tcp", h+"0: 0100007F:1B58 00000000:0000 01\n")
	put("net/tcp6", h)
	got := network(dir)
	if len(got) != 8 || got[0].Level != "warn" || got[1].State != "已有绑定" ||
		got[2].State != "未见绑定" || got[4].State != "已有绑定" || got[4].Level == "warn" ||
		got[6].State != "未见监听" {
		t.Fatal(got)
	}
	put("sys/net/ipv4/ip_unprivileged_port_start", "0\n")
	put("net/tcp6", h+"0: 00000000000000000000000000000000:1B58 00000000000000000000000000000000:0000 0A\n")
	put("net/udp", "truncated")
	got = network(dir)
	if got[0].Level == "warn" || got[1].State != "信息不全" || got[6].State != "已有监听" {
		t.Fatal(got)
	}
}

func TestGateway(t *testing.T) {
	for _, tc := range []struct {
		method, path, uid, admin string
		want                     int
	}{
		{"GET", prefix, "1000", "true", 200},
		{"GET", prefix + "/", "1000", "true", 200},
		{"GET", prefix + "/health", "", "", 204},
		{"GET", prefix + "?admin=true", "", "", 403},
		{"GET", prefix, "1000", "false", 403},
		{"GET", prefix, "", "true", 403},
		{"POST", prefix, "1000", "true", 405},
		{"GET", prefix + "/other", "1000", "true", 404},
	} {
		called := false
		mock := func() report {
			called = true
			return report{Arch: "<script>", Outputs: []row{{"USB 音频", "缺少读写权限", "hw:1,0", "warn"}}}
		}
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("X-Trim-Userid", tc.uid)
		r.Header.Set("X-Trim-Isadmin", tc.admin)
		w := httptest.NewRecorder()
		handler(mock).ServeHTTP(w, r)
		if w.Code != tc.want || called != (tc.want == 200) || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%+v got %d, scan %v", tc, w.Code, called)
		}
		if called && (strings.Contains(w.Body.String(), "<script>") || !strings.Contains(w.Body.String(), "USB 音频")) {
			t.Fatal("template output mismatch")
		}
	}
}
