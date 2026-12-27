package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
)

type bluetoothReport struct {
	Summary, Advice string
	Checks          []bluetoothCheck
}

type bluetoothCheck struct {
	Label, Detail string
	OK            bool
}

// Only query well-known names and individual local properties. GetAll and
// GetManagedObjects could also return device names, addresses and paired peers.
const btProbeLimit = 16 << 10

type btProbeOutput []byte

func (b *btProbeOutput) Write(p []byte) (int, error) {
	if len(p) > btProbeLimit-len(*b) {
		return 0, io.ErrShortWrite
	}
	*b = append(*b, p...)
	return len(p), nil
}

type btProbeCall func(context.Context, ...string) []byte

func btProbeBus(ctx context.Context, args ...string) []byte {
	ctx, cancel := context.WithTimeout(ctx, 450*time.Millisecond)
	defer cancel()
	opts := []string{"--system", "--no-pager", "--auto-start=no",
		"--allow-interactive-authorization=no", "--json=short", "call"}
	cmd := exec.CommandContext(ctx, "/usr/bin/busctl", append(opts, args...)...)
	cmd.Env = []string{"LC_ALL=C"}
	cmd.WaitDelay = 100 * time.Millisecond
	var out btProbeOutput
	cmd.Stdout = &out
	// stderr is discarded, including any object paths in diagnostics.
	if cmd.Run() != nil || ctx.Err() != nil {
		return nil
	}
	return out
}

// busctl call wraps its return arguments in an array. Get returns a variant.
// Missing, malformed or denied replies must stay unknown, never "powered off".
func (call btProbeCall) read(ctx context.Context, signature string, dest any, args ...string) bool {
	var reply struct {
		Type string
		Data []json.RawMessage
	}
	if ctx.Err() != nil || json.Unmarshal(call(ctx, args...), &reply) != nil || len(reply.Data) != 1 {
		return false
	}
	data := reply.Data[0]
	if args[3] == "Get" {
		var value struct {
			Type string
			Data json.RawMessage
		}
		if reply.Type != "v" || json.Unmarshal(data, &value) != nil || value.Type != signature {
			return false
		}
		data = value.Data
	} else if reply.Type != signature {
		return false
	}
	return string(data) != "null" && json.Unmarshal(data, dest) == nil
}

func (call btProbeCall) service(ctx context.Context, name string) (bluetoothCheck, bool) {
	c := bluetoothCheck{Label: name, Detail: "无法确认服务状态或访问权限"}
	var running bool
	visible := call.read(ctx, "b", &running, "org.freedesktop.DBus", "/org/freedesktop/DBus",
		"org.freedesktop.DBus", "NameHasOwner", "s", "org."+strings.ToLower(name))
	if visible {
		c.OK, c.Detail = running, "服务未运行"
		if running {
			c.Detail = "服务已运行"
		}
	}
	return c, visible
}

func (call btProbeCall) property(ctx context.Context, path, key string, dest any) bool {
	service, iface := "org.bluez", "org.bluez.Adapter1"
	if path == "/org/bluealsa" {
		service, iface = "org.bluealsa", "org.bluealsa.Manager1"
	}
	sig := "as"
	if key == "Powered" {
		sig = "b"
	}
	return call.read(ctx, sig, dest, service, path, "org.freedesktop.DBus.Properties", "Get", "ss", iface, key)
}

var btProbeHCI = regexp.MustCompile(`^hci(0|[1-9][0-9]{0,4})$`)

func probeBluetooth(ctx context.Context) bluetoothReport {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	entries, err := os.ReadDir("/sys/class/bluetooth")
	var names []string
	for _, entry := range entries {
		if btProbeHCI.MatchString(entry.Name()) && (entry.IsDir() || entry.Type()&os.ModeSymlink != 0) {
			names = append(names, entry.Name())
		}
	}
	return btProbeReport(ctx, names, err, btProbeBus)
}

func btProbeReport(ctx context.Context, names []string, readErr error, call btProbeCall) bluetoothReport {
	hw := bluetoothCheck{"蓝牙控制器", "系统已识别", true}
	blocked := readErr != nil && !os.IsNotExist(readErr)
	if blocked {
		hw.Detail, hw.OK = "无法读取系统硬件列表", false
	} else if len(names) == 0 {
		hw.Detail, hw.OK = "系统未识别到蓝牙控制器", false
	}
	bluez, zVisible := call.service(ctx, "BlueZ")
	alsa, aVisible := call.service(ctx, "BlueALSA")
	zStopped, aStopped := zVisible && !bluez.OK, aVisible && !alsa.OK
	var disabled bool
	var adapters, profiles []string
	if alsa.OK {
		if !call.property(ctx, "/org/bluealsa", "Adapters", &adapters) ||
			!call.property(ctx, "/org/bluealsa", "Profiles", &profiles) {
			alsa.Detail, alsa.OK = "无法读取接收配置", false
		} else if !slices.Contains(profiles, "A2DP-sink") {
			disabled = true
			alsa.Detail, alsa.OK = "未启用 A2DP 接收", false
		} else {
			alsa.Detail = "已启用 A2DP 接收"
		}
	}

	sink := bluetoothCheck{"音频接收端", "尚未确认", false}
	var powered, unknown, matched bool
	if hw.OK && bluez.OK {
		for i, name := range names {
			if i >= 8 || ctx.Err() != nil {
				unknown = true
				break
			}
			path := "/org/bluez/" + name
			var on bool
			if !call.property(ctx, path, "Powered", &on) {
				unknown = true
				continue
			}
			if !on {
				continue
			}
			powered = true
			var uuids []string
			if !call.property(ctx, path, "UUIDs", &uuids) {
				unknown = true
				continue
			}
			for _, uuid := range uuids {
				if strings.EqualFold(uuid, "0000110b-0000-1000-8000-00805f9b34fb") {
					sink.OK, sink.Detail = true, "已注册 A2DP 接收端"
					matched = matched || (alsa.OK && slices.Contains(adapters, name))
				}
			}
			if matched {
				break
			}
		}
		switch {
		case powered:
			bluez.Detail = "蓝牙已开启"
			if !sink.OK && !unknown {
				sink.Detail = "未注册 A2DP 接收端"
			}
		case unknown:
			bluez.Detail, bluez.OK = "无法读取控制器状态", false
		default:
			bluez.Detail, bluez.OK = "蓝牙未开启", false
		}
	}
	mismatch := alsa.OK && !matched && !unknown && sink.OK
	if alsa.OK && !matched {
		alsa.Detail, alsa.OK = "已启用接收，未确认控制器", false
		if mismatch {
			alsa.Detail = "未使用同一控制器"
		}
	}
	r := bluetoothReport{Checks: []bluetoothCheck{hw, bluez, sink, alsa}}
	switch {
	case blocked:
		r.Summary, r.Advice = "硬件状态未知", "请检查应用读取系统硬件列表的权限。"
	case !hw.OK:
		r.Summary, r.Advice = "未检测到蓝牙", "请检查内置蓝牙或 USB 蓝牙适配器及其驱动。"
	case !bluez.OK:
		r.Summary, r.Advice = "蓝牙状态未确认", "请检查系统蓝牙服务和应用的系统总线读取权限。"
		if zStopped {
			r.Summary = "蓝牙服务未运行"
		} else if zVisible && !powered && !unknown {
			r.Summary, r.Advice = "蓝牙未开启", "请在系统中开启蓝牙后重新检测。"
		}
	case matched && ctx.Err() == nil:
		r.Summary, r.Advice = "接收后端已就绪", "同一控制器具备接收条件。尚未验证手机配对和实际播放。"
	case aStopped:
		r.Summary, r.Advice = "接收服务未运行", "请检查系统是否已配置并运行 BlueALSA。"
	case disabled:
		r.Summary, r.Advice = "接收模式未启用", "请检查 BlueALSA 的 A2DP 接收配置。"
	case mismatch:
		r.Summary, r.Advice = "控制器不匹配", "请检查 BlueALSA 是否使用已注册音频接收端的控制器。"
	default:
		r.Summary, r.Advice = "接收能力未确认", "请检查音频接收端、BlueALSA 和系统总线读取权限。"
	}
	return r
}
