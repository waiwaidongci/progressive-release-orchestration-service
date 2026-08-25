package idempotency

import (
	"net/http"
	"reflect"
)

type Middleware struct{ store Store }

func New(store Store) *Middleware {
	if isNil(store) {
		return nil
	}
	return &Middleware{store: store}
}

func isNil(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	return rv.Kind() == reflect.Ptr && rv.IsNil()
}

func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("idempotency-key")
		if key == "" || m == nil || isNil(m.store) {
			next.ServeHTTP(w, r)
			return
		}
		if cached, ok := m.store.Get(key); ok {
			for name, values := range cached.Header {
				for _, value := range values {
					w.Header().Add(name, value)
				}
			}
			w.WriteHeader(cached.Status)
			_, _ = w.Write(cached.Body)
			return
		}
		record := newRecorder()
		next.ServeHTTP(record, r)
		response := record.response()
		m.store.Put(key, response)
		for name, values := range response.Header {
			for _, value := range values {
				w.Header().Add(name, value)
			}
		}
		w.WriteHeader(response.Status)
		_, _ = w.Write(response.Body)
	})
}
