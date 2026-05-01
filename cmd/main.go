package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/utils"
	"net"
	"time"
)

func HandleConnection(conn net.Conn) {
	req, err := request.Parse(conn)
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10*time.Second))
	if err != nil {
		fmt.Printf("ERROR in received channel: %v\n", err)
	}

	utils.PrintReq(*req)
	err = response.SendResponse(conn, 200, "Hello, world!")
	if err != nil {
		fmt.Printf("ERROR sending response: %v\n", err)
	}
}

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:8080")
	if err != nil {
		fmt.Println("ERROR 1 :", err)
		return
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("ERROR 2:", err)
			continue
		}
		go HandleConnection(conn)
	}
}
