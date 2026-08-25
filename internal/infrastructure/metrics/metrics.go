package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Registry struct {
	requests uint64
	errors   uint64
}

func New() *Registry            { return &Registry{} }
func (r *Registry) IncRequest() { atomic.AddUint64(&r.requests, 1) }
func (r *Registry) IncError()   { atomic.AddUint64(&r.errors, 1) }
func (r *Registry) Handler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("content-type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "release_http_requests_total %d\nrelease_http_errors_total %d\n", atomic.LoadUint64(&r.requests), atomic.LoadUint64(&r.errors))
}
