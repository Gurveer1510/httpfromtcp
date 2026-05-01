package request

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type StartLine struct {
	Method   string
	Target   string
	Protocol string
}

type Request struct {
	RequestLine StartLine
	Headers     map[string]string
	Body        []byte
}

func Parse(r io.Reader) (*Request, error) {
	reader := bufio.NewReader(r)
	newReq := &Request{}
	newReq.Headers = make(map[string]string)

	first := true
	for {
		str, err := reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("ERROR in reading request: %w", err)
		}
		if str == "\r\n" {
			break
		}
		if first {
			fieldSet := strings.Fields(str)
			if len(fieldSet) != 3 {
				return nil, fmt.Errorf("Invalid Start Line: %w", err)
			}
			firstLine := StartLine{
				Method:   fieldSet[0],
				Target:   fieldSet[1],
				Protocol: fieldSet[2],
			}
			newReq.RequestLine = firstLine
			first = false
			continue
		}

		parts := strings.SplitN(str, ": ", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("Headers with incorrect length: %w", err)

		}

		newReq.Headers[strings.ToLower(parts[0])] = strings.TrimRight(parts[1], "\r\n")
	}
	BodyParser(newReq, reader)

	return newReq, nil
}

func BodyParser(req *Request, reader *bufio.Reader) error {
	maxContentLength := 1 << 20 // ~1MB
	contentLength, ok := req.Headers["content-length"]
	if !ok || contentLength == "" {
		fmt.Println("here")
		return nil
	}
	contentLengthNumber, err := strconv.Atoi(contentLength)
	if err != nil {
		return fmt.Errorf("invalid content-length: %w", err)
	}

	if contentLengthNumber > maxContentLength {
		return fmt.Errorf("content-length too large: %w", err)
	}
	req.Body = make([]byte, contentLengthNumber)
	_, err = io.ReadFull(reader, req.Body)
	if err != nil {
		fmt.Println("ERROR:", err)
	}
	return err
}
