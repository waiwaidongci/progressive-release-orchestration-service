package idempotency

import "net/http"

type Middleware struct{ store Store }

func New(store Store) *Middleware {
	if store == nil {
		return nil
	}
	return &Middleware{store: store}
}

func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("idempotency-key")
		if key == "" || m == nil || m.store == nil {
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
		for name, values := range response.Header {
			for _, value := range values {
				w.Header().Add(name, value)
			}
		}
		w.WriteHeader(response.Status)
		_, _ = w.Write(response.Body)
	})
}
