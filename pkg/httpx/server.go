package httpx

import (
	"fmt"
	"httpfromtcp/internal/request"
	"net"
	"time"
)

type Server struct {
	Addr    string
	Handler Handler
}

func (s *Server) ListenAndServe() error {
	listner, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.Addr, err)
	}
	defer listner.Close()

	for {
		conn, err := listner.Accept()
		if err != nil {
			fmt.Printf("httpx: accept error: %v\n", err)
			continue
		}

		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))

	req, err := request.Parse(conn)
	if err != nil {
		rw := newResponseWriter(conn)
		rw.WriteHeader(400)
		rw.Write([]byte("Bad Request: " + err.Error()))
		rw.flush()
		return
	}

	rw := newResponseWriter(conn)
	s.Handler.ServeHTTP(rw, req)
	if err := rw.flush(); err != nil {
		fmt.Printf("httpx: flush error: %v\n", err)
	}
}

func ListenAndServe(addr string, handler Handler) error {
	s := &Server{Addr: addr, Handler: handler}
	return s.ListenAndServe()
}
