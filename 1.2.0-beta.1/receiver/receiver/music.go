package main

import (
	"bufio"
	"github.com/BearHero520/miair-plus/internal/flvaudio"
	"io"
	"net/http"
	"strings"
	"sync"
)

// Preserve the upstream proxy's dial and redirect checks. Do not change
// request URLs, add credentials, or save a source URL or title in diagnostics.
type musicTransport struct {
	next http.RoundTripper
	mu   sync.Mutex
	last string
}

func (m *musicTransport) note(s string)  { m.mu.Lock(); m.last = s; m.mu.Unlock() }
func (m *musicTransport) status() string { m.mu.Lock(); defer m.mu.Unlock(); return m.last }

type musicBody struct {
	io.Reader
	io.Closer
}
type flvBody struct {
	*io.PipeReader
	src  io.ReadCloser
	once sync.Once
}

func (b *flvBody) release() { b.once.Do(func() { b.src.Close() }) }
func (b *flvBody) Close() error {
	err := b.PipeReader.Close()
	b.release()
	return err
}
func (m *musicTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r, err := m.next.RoundTrip(req)
	if err != nil {
		if req.Context().Err() == nil {
			m.note("DLNA 资源连接失败，请检查手机和 NAS 的网络")
		}
		return nil, err
	}
	if req.Method != "GET" {
		return r, nil
	}
	switch r.StatusCode {
	case 401, 403:
		m.note("DLNA 音源拒绝访问，链接可能已过期或需要授权。请重新投送或选用系统音频输出")
		return r, nil
	case 200, 206:
		m.note("")
	default:
		if r.StatusCode >= 400 {
			m.note("DLNA 音源暂时不可用，请重新选择曲目")
		}
		return r, nil
	}
	// FFmpeg normally probes with bytes=0-. Never reframe a middle range.
	if r.StatusCode == 206 && !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Range")), "bytes 0-") {
		return r, nil
	}
	buf := bufio.NewReader(r.Body)
	signature, _ := buf.Peek(3)
	if string(signature) != "FLV" {
		r.Body = musicBody{buf, r.Body}
		return r, nil
	}
	pr, pw := io.Pipe()
	out := &flvBody{PipeReader: pr, src: r.Body}
	go func() {
		defer out.release()
		err := flvaudio.Extract(pw, buf)
		if err != nil && req.Context().Err() == nil && err != io.ErrClosedPipe {
			m.note("DLNA 收到无法读取的 FLV 音频。仅支持纯音频 AAC-LC 或 MP3")
		}
		pw.CloseWithError(err)
	}()
	r.Body = out
	r.StatusCode, r.Status = 200, "200 OK"
	r.ContentLength = -1
	r.Header.Del("Content-Length")
	r.Header.Del("Content-Range")
	r.Header.Del("ETag")
	r.Header.Del("Last-Modified")
	r.Header.Set("Accept-Ranges", "none")
	r.Header.Set("Content-Type", "application/octet-stream")
	return r, nil
}
