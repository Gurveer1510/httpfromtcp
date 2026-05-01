package utils

import (
	"fmt"
	"httpfromtcp/internal/request"
)

func PrintReq(req request.Request) {
	fmt.Printf("\n\n%+v\n\n", req.RequestLine)

	for key, val := range req.Headers {
		fmt.Printf("%s:%s\n", key, val)
	}

	fmt.Println("BODYYYYYYY")
	fmt.Printf("%s\n", string(req.Body))
}
