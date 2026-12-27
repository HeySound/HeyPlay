//go:build receiverlab

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// The administrator's first page load runs a single local check. No
// user-provided options reach the child. Refreshes reuse the result.
var receiverChecks = sync.OnceValue(func() []row {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	status := row{"经典 AirPlay + DLNA", "未通过", "RTSP 与 SOAP 回环检查", "warn"}
	command := exec.CommandContext(ctx, filepath.Join(os.Getenv("TRIM_APPDEST"), "receiver-check"), "-mode", "check")
	if command.Run() == nil {
		status.State, status.Level = "通过", "ok"
	} else if ctx.Err() != nil {
		status.State = "超时"
	}
	result := []row{status}
	for _, name := range []string{"ffmpeg", "aplay"} {
		r := row{name, "未找到", "系统命令路径", "info"}
		if _, err := exec.LookPath(name); err == nil {
			r.State, r.Level = "已找到", "ok"
		}
		result = append(result, r)
	}
	return result
})
