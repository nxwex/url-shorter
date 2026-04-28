package middleware

import (
	"log"
	"net/http"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{w, http.StatusOK}
		next.ServeHTTP(rw, r)
		reqID, ok := r.Context().Value(RequestIDKey).(string)
		if !ok {
			reqID = "unknown"
		}
		duration := time.Since(start)
		log.Printf("[%s] code: %d, in %s, %s - %s\n", reqID, rw.status, duration, r.Method, r.URL.Path)
	})
}
