package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"httpfromtcp/pkg/httpx"
)

func main() {
	mux := httpx.NewServeMux()

	mux.HandleFunc("GET", "/", func(rw httpx.ResponseWriter, r *request.Request) {
		rw.Write([]byte("HELLO WORLD"))
	})

	mux.HandleFunc("GET", "/health", func(w httpx.ResponseWriter, r *request.Request) {
		w.Header()["Content-Type"] = "application/json"
		w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("POST", "/echo", func(w httpx.ResponseWriter, r *request.Request) {
		w.Header()["Content-Type"] = r.Headers["content-type"]
		w.Write(r.Body)
	})

	// prefix route — catches /files/anything
	mux.HandleFunc("GET", "/files/", func(w httpx.ResponseWriter, r *request.Request) {
		w.Write([]byte("file: " + r.RequestLine.Target))
	})

	if err := httpx.ListenAndServe("0.0.0.0:8080", mux); err != nil {
		fmt.Println("server error:", err)
	}
}
