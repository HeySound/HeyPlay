//go:build receiverlab

package main

import (
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLabAdministratorLoopback(t *testing.T) {
	// Each start of the package service owns its own sync.OnceValue.
	if os.Getenv("HEYPLAY_TEST_CHILD") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestLabAdministratorLoopback$")
		cmd.Env = append(os.Environ(), "HEYPLAY_TEST_CHILD=1")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated service: %v %s", err, b)
		}
		return
	}
	dest := t.TempDir()
	t.Setenv("TRIM_APPDEST", dest)
	stub := `#!/bin/sh
test "$#" = 2 && test "$1" = -mode && test "$2" = check || exit 1
echo start >> "$TRIM_APPDEST/calls"
`
	if err := os.WriteFile(filepath.Join(dest, "receiver-check"), []byte(stub), 0700); err != nil {
		t.Fatal(err)
	}
	calls := filepath.Join(dest, "calls")
	serve := handler(func() report { return report{Arch: "amd64", Checks: receiverChecks()} })
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", prefix+"?mode=classic", nil)
		if i != 0 {
			req.Header.Set("X-Trim-Userid", "1")
			req.Header.Set("X-Trim-Isadmin", "true")
		}
		w := httptest.NewRecorder()
		serve(w, req)
		if i == 0 {
			if _, err := os.Stat(calls); !os.IsNotExist(err) || w.Code != 403 {
				t.Fatal("anonymous request ran the check")
			}
			continue
		}
		if w.Code != 200 || !strings.Contains(w.Body.String(), ">通过<") {
			t.Fatalf("administrator check failed, code=%d", w.Code)
		}
	}
	data, err := os.ReadFile(calls)
	if err != nil || string(data) != "start\n" {
		t.Fatalf("unexpected child executions: %q %v", data, err)
	}
}
