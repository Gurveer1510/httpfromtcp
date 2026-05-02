package httpx

import (
	"httpfromtcp/internal/request"
	"strings"
)

type ServeMux struct {
	routes map[string]Handler
}

func NewServeMux() *ServeMux {
	return &ServeMux{
		routes: make(map[string]Handler),
	}
}

func (mux *ServeMux) handle (method, pattern string, handler Handler){
	mux.routes[method+" "+pattern] = handler
}

func (mux *ServeMux) HandleFunc(method, pattern string, fn func(rw ResponseWriter, r *request.Request)) {
	mux.handle(method, pattern, HandlerFunc(fn))
}

func (mux *ServeMux) ServeHTTP(rw ResponseWriter, r *request.Request) {
	method := r.RequestLine.Method
	target := r.RequestLine.Target

	if h, ok := mux.routes[method+" "+target]; ok {
		h.ServeHTTP(rw, r)
		return
	}

	var bestLen int
	var bestHandler Handler
	for pattern, h := range mux.routes {
		parts := strings.SplitN(pattern, " ", 2)
		if len(parts) != 2 {
			continue
		}
		partMethod, partPath := parts[0], parts[1]
		if partMethod != method { 
			continue
		}

		if !strings.HasSuffix(partPath, "/") {
			continue
		}

		if strings.HasPrefix(target, partPath) && len(partPath) > bestLen {
			bestLen = len(partPath)
			bestHandler = h
		}
	}
	if bestHandler != nil {
		bestHandler.ServeHTTP(rw, r)
		return
	}

	rw.WriteHeader(404)
	rw.Write([]byte("404 not found"))
}