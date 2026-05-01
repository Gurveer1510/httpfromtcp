package response

import (
	"fmt"
	"io"
)

// type Response struct {
// 	StatusLine string
// 	Headers    map[string]string
// 	Body       []byte
// }

func parseStatusCode(status int) string {
	switch status {
	case 200:
		return "OK"
	case 400:
		return "Bad Request"
	case 404:
		return "Not Found"
	case 500:
		return "Internal Server Error"
	default:
		return "Unknown Status Code"
	}
}

func SendResponse(resp io.ReadWriteCloser, status int, body string) error {
	statuscode := parseStatusCode(status)
	statusLine := fmt.Sprintf("HTTP/1.1 %d %s\r\n", status, statuscode)
	headers := fmt.Sprintf("Content-Type: text/plain\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", len(body))
	_, err := resp.Write([]byte(statusLine + headers + body))
	if err != nil {
		return fmt.Errorf("failed to write response: %w", err)
	}
	return nil
}

