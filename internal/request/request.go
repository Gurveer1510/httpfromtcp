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

func RequestParser(f io.ReadWriteCloser) <-chan *Request {
	reqChan := make(chan *Request)

	reader := bufio.NewReader(f)
	newReq := &Request{}
	newReq.Headers = make(map[string]string)
	go func() {
		defer close(reqChan)
		first := true
		for {
			str, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("ERROR in reading request:", err)
				return
			}
			if str == "\r\n" {
				break
			}
			if first {
				fieldSet := strings.Fields(str)
				if len(fieldSet) > 3 {
					fmt.Println("Invalid Start Line", err)
					return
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
				fmt.Printf("Headers with incorrect length: %s", err)
				return
			}

			newReq.Headers[parts[0]] = strings.TrimRight(parts[1], "\r\n")
		}
		BodyParser(newReq, reader)
		reqChan <- newReq
	}()
	return reqChan
}

func BodyParser(req *Request, reader *bufio.Reader) {
	contentLength := req.Headers["Content-Length"]
	contentLengthNumber, err := strconv.Atoi(contentLength)
	if err != nil {
		fmt.Println("ERROR:", err)
	}

	req.Body = make([]byte, contentLengthNumber)
	_, err = io.ReadFull(reader, req.Body)
	if err != nil {
		fmt.Println("ERROR:", err)
	}
}
