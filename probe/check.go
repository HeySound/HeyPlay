// HeyPlay Check reads a small allowlist of local kernel status files. It never
// opens audio streams, binds network ports, or enumerates other processes.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

type row struct{ Label, State, Detail, Level string }
type report struct {
	Arch                     string
	Outputs, Network, Checks []row
}

// Only extract numerical device addresses and coarse device types. Do not
// forward device names, serial numbers, socket addresses or inode numbers.
var playback = regexp.MustCompile(`^([0-9]{1,3})-([0-9]{1,3}):.*: playback [1-9][0-9]*`)

func outputs(r io.Reader, permission func(string) error) []row {
	rows := []row{}
	s := bufio.NewScanner(r)
	for s.Scan() {
		line := strings.ToLower(s.Text())
		match := playback.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		c, _ := strconv.Atoi(match[1])
		d, _ := strconv.Atoi(match[2])
		name := fmt.Sprintf("pcmC%dD%dp", c, d)
		kind := "其他输出"
		switch {
		case strings.Contains(line, "hdmi"), strings.Contains(line, "displayport"):
			kind = "HDMI / DP"
		case strings.Contains(line, "usb"):
			kind = "USB 音频"
		case strings.Contains(line, "analog"):
			kind = "模拟输出候选"
		case strings.Contains(line, "digital"):
			kind = "数字输出"
		}
		item := row{kind, "有读写权限", fmt.Sprintf("hw:%d,%d", c, d), "ok"}
		err := permission(name)
		switch {
		case os.IsNotExist(err):
			item.State = "节点缺失"
			item.Level = "warn"
		case os.IsPermission(err):
			item.State = "缺少读写权限"
			item.Level = "warn"
		case err != nil:
			item.State = "权限未知"
			item.Level = "warn"
		}
		rows = append(rows, item)
	}
	if s.Err() != nil {
		rows = append(rows, row{"ALSA", "读取不完整", "稍后刷新重试", "warn"})
	}
	if len(rows) == 0 {
		rows = append(rows, row{"ALSA", "未发现播放设备", "检查声卡驱动或重新插入 USB 音箱", "warn"})
	}
	return rows
}

func collectPorts(r io.Reader, tcp bool, found map[int]bool) bool {
	s := bufio.NewScanner(r)
	if !s.Scan() || !strings.Contains(s.Text(), "local_address") {
		return false
	}
	for s.Scan() {
		fields := strings.Fields(s.Text())
		if len(fields) < 4 {
			return false
		}
		if tcp && fields[3] != "0A" {
			continue
		}
		_, port, ok := strings.Cut(fields[1], ":")
		n, err := strconv.ParseUint(port, 16, 16)
		if !ok || err != nil {
			return false
		}
		switch n {
		case 319, 320, 5353, 1900, 5000, 7000, 9000:
			found[int(n)] = true
		}
	}
	return s.Err() == nil
}

func network(proc string) []row {
	var rows []row
	data, err := os.ReadFile(filepath.Join(proc, "sys/net/ipv4/ip_unprivileged_port_start"))
	low, bad := strconv.Atoi(strings.TrimSpace(string(data)))
	switch {
	case err != nil || bad != nil || low < 0 || low > 65535:
		rows = append(rows, row{"低端口策略", "未知", "无法读取内核阈值", "warn"})
	case low > 319:
		rows = append(rows, row{"低端口策略", "需核对权限", fmt.Sprintf("普通进程起始端口 %d。需验证 NQPTP 的绑定权限。", low), "warn"})
	default:
		rows = append(rows, row{"低端口策略", "阈值允许", "仍需验证 PTP 实际收发", "info"})
	}
	for _, proto := range []string{"udp", "tcp"} {
		seen := map[int]bool{}
		complete := true
		for _, suffix := range []string{"", "6"} {
			f, err := os.Open(filepath.Join(proc, "net", proto+suffix))
			if err != nil {
				complete = false
				continue
			}
			if !collectPorts(f, proto == "tcp", seen) {
				complete = false
			}
			f.Close()
		}
		ports := []int{319, 320, 9000, 5353, 1900}
		if proto == "tcp" {
			ports = []int{7000, 5000}
		}
		for _, p := range ports {
			item := row{fmt.Sprintf("%s %d", strings.ToUpper(proto), p), "未见绑定", "PTP 时钟", "info"}
			switch p {
			case 9000:
				item.Detail = "NQPTP 本机控制"
			case 5353:
				item.Detail = "mDNS 发现，可共享"
			case 1900:
				item.Detail = "SSDP 发现，可共享"
			case 7000:
				item.Detail = "AirPlay 2 常用端口"
			case 5000:
				item.Detail = "经典 AirPlay 常用端口"
			}
			if proto == "tcp" {
				item.State = "未见监听"
			}
			if seen[p] {
				item.State = "已有绑定"
				if proto == "tcp" {
					item.State = "已有监听"
				}
				if p != 5353 && p != 1900 {
					item.Level = "warn"
				}
			} else if !complete {
				item.State = "信息不全"
				item.Level = "warn"
			}
			rows = append(rows, item)
		}
	}
	return rows
}

func inspect() report {
	result := report{Arch: runtime.GOARCH, Network: network("/proc"), Checks: receiverChecks()}
	f, err := os.Open("/proc/asound/pcm")
	if err != nil {
		result.Outputs = []row{{"ALSA", "无法读取设备列表", "检查内核驱动和 /proc/asound/pcm 可见性", "warn"}}
		return result
	}
	defer f.Close()
	result.Outputs = outputs(f, func(name string) error {
		// access(R_OK|W_OK) consults permissions without opening the PCM node.
		return syscall.Access(filepath.Join("/dev/snd", name), 6)
	})
	return result
}
