package httpx

import "httpfromtcp/internal/request"

type Handler interface {
	ServeHTTP(w ResponseWriter, r *request.Request)
}

type HandlerFunc func(ResponseWriter, *request.Request)

func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *request.Request) {
	f(w, r)
}