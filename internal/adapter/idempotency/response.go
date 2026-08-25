package idempotency

import "net/http"

type CachedResponse struct {
	Status int
	Header http.Header
	Body   []byte
}

func (r CachedResponse) Clone() CachedResponse {
	return CachedResponse{Status: r.Status, Header: r.Header.Clone(), Body: append([]byte(nil), r.Body...)}
}

type recorder struct {
	header http.Header
	status int
	body   []byte
}

func newRecorder() *recorder            { return &recorder{header: make(http.Header)} }
func (r *recorder) Header() http.Header { return r.header }
func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
}
func (r *recorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	r.body = append(r.body, body...)
	return len(body), nil
}
func (r *recorder) response() CachedResponse {
	return CachedResponse{Status: r.status, Header: r.header.Clone(), Body: append([]byte(nil), r.body...)}
}
