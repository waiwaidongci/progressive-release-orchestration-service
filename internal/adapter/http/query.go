package httpadapter

import (
	"net/http"
	"strings"
)

func queryMap(r *http.Request) map[string]string {
	m := map[string]string{}
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			m[k] = strings.TrimSpace(v[0])
		}
	}
	return m
}
func acceptsJSON(r *http.Request) bool {
	a := r.Header.Get("accept")
	return a == "" || strings.Contains(a, "application/json") || strings.Contains(a, "*/*")
}
func methodIs(r *http.Request, method string) bool { return r.Method == method }
func contentTypeJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("content-type"), "application/json")
}
func hasRequestID(r *http.Request) bool { return strings.TrimSpace(r.Header.Get("x-request-id")) != "" }
func routeName(r *http.Request) string  { return strings.Trim(r.URL.Path, "/") }
func isMutation(r *http.Request) bool {
	return r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete
}
