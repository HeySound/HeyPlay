package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

// Mock busctl's call output, including the outer argument array and inner
// property variant. Reject any requests for names, addresses, peers or writes.
func TestBluetoothProbe(t *testing.T) {
	const (
		up        = `{"type":"b","data":[true]}`
		down      = `{"type":"b","data":[false]}`
		on        = `{"type":"v","data":[{"type":"b","data":true}]}`
		off       = `{"type":"v","data":[{"type":"b","data":false}]}`
		sink      = `{"type":"v","data":[{"type":"as","data":["0000110B-0000-1000-8000-00805F9B34FB"]}]}`
		source    = `{"type":"v","data":[{"type":"as","data":["0000110a-0000-1000-8000-00805f9b34fb"]}]}`
		supported = `{"type":"v","data":[{"type":"as","data":["A2DP-sink"]}]}`
		adapters  = `{"type":"v","data":[{"type":"as","data":["hci0"]}]}`
		denied    = "denied: Private-Phone 02:00:00:00:00:01"
	)
	for _, tc := range []struct {
		name   string
		names  []string
		err    error
		change map[string]string
		want   string
	}{
		{"ready", []string{"hci0"}, nil, nil, "接收后端已就绪"},
		{"absent", nil, nil, nil, "未检测到蓝牙"},
		{"missing class", nil, os.ErrNotExist, nil, "未检测到蓝牙"},
		{"hidden sysfs", nil, os.ErrPermission, nil, "硬件状态未知"},
		{"no BlueZ", []string{"hci0"}, nil, map[string]string{"org.bluez": down}, "蓝牙服务未运行"},
		{"hidden bus", []string{"hci0"}, nil, map[string]string{"org.bluez": denied}, "蓝牙状态未确认"},
		{"power denied", []string{"hci0"}, nil, map[string]string{"hci0/Powered": denied}, "蓝牙状态未确认"},
		{"bad power", []string{"hci0"}, nil, map[string]string{"hci0/Powered": `{"type":"v","data":[{"type":"b","data":null}]}`}, "蓝牙状态未确认"},
		{"power off", []string{"hci0"}, nil, map[string]string{"hci0/Powered": off}, "蓝牙未开启"},
		{"missing BlueALSA", []string{"hci0"}, nil, map[string]string{"org.bluealsa": down}, "接收服务未运行"},
		{"missing profile", []string{"hci0"}, nil, map[string]string{"Profiles": `{"type":"v","data":[{"type":"as","data":["A2DP-source"]}]}`}, "接收模式未启用"},
		{"profile denied", []string{"hci0"}, nil, map[string]string{"Profiles": denied}, "接收能力未确认"},
		{"adapter denied", []string{"hci0"}, nil, map[string]string{"Adapters": denied}, "接收能力未确认"},
		{"source only", []string{"hci0"}, nil, map[string]string{"hci0/UUIDs": source}, "接收能力未确认"},
		{"UUID denied", []string{"hci0"}, nil, map[string]string{"hci0/UUIDs": denied}, "接收能力未确认"},
		{"split adapters", []string{"hci0", "hci1"}, nil, map[string]string{"hci0/UUIDs": source}, "控制器不匹配"},
		{"one hidden", []string{"hci0", "hci1"}, nil, map[string]string{"hci0/Powered": denied}, "接收能力未确认"},
		{"second ready", []string{"hci1", "hci0"}, nil, map[string]string{"hci1/Powered": off}, "接收后端已就绪"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			replies := map[string]string{
				"org.bluez": up, "org.bluealsa": up, "Profiles": supported, "Adapters": adapters,
				"hci0/Powered": on, "hci1/Powered": on, "hci0/UUIDs": sink, "hci1/UUIDs": sink,
			}
			for k, v := range tc.change {
				replies[k] = v
			}
			call := func(_ context.Context, args ...string) []byte {
				var key string
				switch {
				case len(args) == 6 && strings.Join(args[:5], " ") == "org.freedesktop.DBus /org/freedesktop/DBus org.freedesktop.DBus NameHasOwner s":
					key = args[5]
				case len(args) == 7 && strings.Join(args[2:5], " ") == "org.freedesktop.DBus.Properties Get ss":
					if args[0] == "org.bluealsa" && args[1] == "/org/bluealsa" && args[5] == "org.bluealsa.Manager1" {
						key = args[6]
					} else if args[0] == "org.bluez" && strings.HasPrefix(args[1], "/org/bluez/") && args[5] == "org.bluez.Adapter1" {
						key = strings.TrimPrefix(args[1], "/org/bluez/") + "/" + args[6]
					}
				}
				value, ok := replies[key]
				if !ok {
					t.Fatal("unexpected D-Bus request")
				}
				return []byte(value)
			}
			r := btProbeReport(context.Background(), tc.names, tc.err, call)
			if r.Summary != tc.want || utf8.RuneCountInString(r.Summary) > 12 || r.Advice == "" || len(r.Checks) != 4 {
				t.Fatalf("unexpected report %+v", r)
			}
			all := true
			for _, c := range r.Checks {
				all = all && c.OK
			}
			if all != (r.Summary == "接收后端已就绪") {
				t.Fatal("checks disagree with readiness")
			}
			data, _ := json.Marshal(r)
			for _, private := range []string{"Private-Phone", "02:00:00:00:00:01", "denied", "hci0", "hci1", "0000110"} {
				if strings.Contains(string(data), private) {
					t.Fatal("private data in report")
				}
			}
		})
	}
}

func TestBluetoothProbeBounds(t *testing.T) {
	for _, invalid := range []string{"hci", "hci0:1", "hci1/dev_02", "hci0\n", "hci01", "hci123456", "--help"} {
		if btProbeHCI.MatchString(invalid) {
			t.Fatal("invalid controller accepted")
		}
	}
	if !btProbeHCI.MatchString("hci0") || !btProbeHCI.MatchString("hci12") {
		t.Fatal("controller rejected")
	}
	var out btProbeOutput
	if _, err := out.Write(make([]byte, btProbeLimit)); err != nil {
		t.Fatal(err)
	}
	if _, err := out.Write([]byte("x")); err != io.ErrShortWrite || len(out) != btProbeLimit {
		t.Fatal("output limit not enforced")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := btProbeReport(ctx, []string{"hci0"}, nil, func(context.Context, ...string) []byte { t.Fatal("call after cancellation"); return nil })
	if r.Summary == "接收后端已就绪" {
		t.Fatal("cancelled probe reported success")
	}
}
