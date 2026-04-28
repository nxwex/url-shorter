package middleware

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

type ContextKey string

const RequestIDKey ContextKey = "RequestID"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := fmt.Sprintf("%x-%x", time.Now().UnixNano(), rand.Uint32())
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), RequestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
