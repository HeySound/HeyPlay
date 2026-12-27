package main

import (
	"context"
	_ "embed"
	"errors"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

const prefix = "/app/heyplaycheck"

//go:embed index.html
var markup string
var page = template.Must(template.New("check").Parse(markup))

func handler(scan func() report) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'; base-uri 'none'")
		if r.Method != http.MethodGet {
			w.WriteHeader(405)
			return
		}
		if r.URL.Path == prefix+"/health" {
			w.WriteHeader(204)
			return
		}
		if r.URL.Path != prefix && r.URL.Path != prefix+"/" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Trim-Isadmin") != "true" || r.Header.Get("X-Trim-Userid") == "" {
			http.Error(w, "请从飞牛桌面使用管理员账号打开。", 403)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, scan()); err != nil {
			log.Print("render failed")
		}
	}
}

func healthy(name string) bool {
	c := http.Client{Timeout: time.Second, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", name)
		},
	}}
	res, err := c.Get("http://localhost" + prefix + "/health")
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == 204
}

func main() {
	dest := os.Getenv("TRIM_APPDEST")
	if !filepath.IsAbs(dest) || filepath.Clean(dest) == "/" {
		log.Fatal("invalid app directory")
	}
	socket := filepath.Join(dest, "check.sock")
	if len(os.Args) == 2 && os.Args[1] == "status" {
		if !healthy(socket) {
			os.Exit(3)
		}
		return
	}
	if len(os.Args) != 1 || os.Geteuid() == 0 {
		log.Fatal("expected package user")
	}
	if info, err := os.Lstat(socket); err == nil {
		if info.Mode()&os.ModeSocket == 0 || healthy(socket) {
			log.Fatal("socket path occupied")
		}
		// Only remove a stale listener, never a file, symlink, or slow server.
		c, err := net.DialTimeout("unix", socket, time.Second)
		if err == nil {
			c.Close()
			log.Fatal("listener active")
		}
		if !errors.Is(err, syscall.ECONNREFUSED) || os.Remove(socket) != nil {
			log.Fatal("socket unavailable")
		}
	}
	syscall.Umask(0177)
	listener, err := net.Listen("unix", socket)
	if err != nil {
		log.Fatal("cannot bind local socket")
	}
	defer listener.Close()
	srv := &http.Server{Handler: handler(inspect), ReadTimeout: 4 * time.Second, WriteTimeout: 6 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 16384}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan struct{})
	go func() {
		<-ctx.Done()
		limit, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		srv.Shutdown(limit)
		close(done)
	}()
	if err := srv.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal("server unavailable")
	}
	<-done
}
