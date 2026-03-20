// Package msglog logs raw JSON message bodies for all REST and WebSocket traffic.
package msglog

import (
	"bufio"
	"bytes"
	"io"
	"log"
	"net"
	"net/http"
)

// maxLogBytes is the maximum number of body bytes written to the log.
// Bodies larger than this are truncated with a suffix.
const maxLogBytes = 4096

// write emits a single structured log line.
func write(dir, transport, id, body string) {
	if len(body) > maxLogBytes {
		body = body[:maxLogBytes] + "...[truncated]"
	}
	log.Printf("[msg] dir=%s transport=%s %s body=%s", dir, transport, id, body)
}

// REST is a chi-compatible middleware that logs the raw request body and raw
// response body for every HTTP handler it wraps.
func REST(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := "path=" + r.URL.Path

		// Buffer and restore the request body so the handler can still read it.
		var reqBody []byte
		if r.Body != nil && r.Body != http.NoBody {
			reqBody, _ = io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(reqBody))
		}
		if len(reqBody) > 0 {
			write("recv", "rest", id, string(reqBody))
		}

		// Wrap the ResponseWriter to capture what the handler writes.
		cw := &capturingWriter{ResponseWriter: w}
		next.ServeHTTP(cw, r)
		if cw.buf.Len() > 0 {
			write("send", "rest", id, cw.buf.String())
		}
	})
}

// capturingWriter tees all Write calls into an internal buffer.
// It also forwards http.Hijacker so WebSocket upgrades work correctly.
type capturingWriter struct {
	http.ResponseWriter
	buf bytes.Buffer
}

func (cw *capturingWriter) Write(b []byte) (int, error) {
	cw.buf.Write(b)
	return cw.ResponseWriter.Write(b)
}

func (cw *capturingWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return cw.ResponseWriter.(http.Hijacker).Hijack()
}

// WS logs a raw WebSocket message body (dir should be "recv" or "send").
func WS(dir, userID string, body []byte) {
	write(dir, "ws", "user="+userID, string(body))
}
