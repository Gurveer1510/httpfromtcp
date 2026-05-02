package httpx

import (
	"fmt"
	"net"
	"strings"
)

type ResponseWriter interface {
	WriteHeader(statusCode int)
	Header() map[string]string
	Write(b []byte) (int, error)
}

type responseWriter struct {
	conn       net.Conn
	headers    map[string]string
	statusCode int
	body       []byte
}

func newResponseWriter(conn net.Conn) *responseWriter {
	return &responseWriter{
		conn:       conn,
		headers:    make(map[string]string),
		statusCode: 200,
	}
}

func (rw *responseWriter) Header() map[string]string {
	return rw.headers
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
}

func (rw *responseWriter) Write(body []byte) (int, error) {
	rw.body = append(rw.body, body...)
	return len(rw.body), nil
}

func (rw *responseWriter) flush() error {
	if _, ok := rw.headers["Content-Type"]; !ok {
		rw.headers["Content-Type"] = "text/plain"
	}
	if _, ok := rw.headers["Connection"]; !ok {
		rw.headers["Connection"] = "close"
	}
	rw.headers["Content-Length"] = fmt.Sprintf("%d", len(rw.body))

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n", rw.statusCode, StatusText(rw.statusCode)))

	for k, v := range rw.headers {
		sb.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	sb.WriteString("\r\n")

	if _, err := fmt.Fprint(rw.conn, sb.String()); err != nil {
		return fmt.Errorf("failed to write headers : %w", err)
	}
	if len(rw.body) > 0 {
		if _, err := rw.conn.Write(rw.body); err != nil {
			return fmt.Errorf("failed to write body : %w", err)
		}
		
	}
	return nil
}
