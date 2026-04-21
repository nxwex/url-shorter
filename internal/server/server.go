package server

import (
	"net/http"
	"time"

	"github.com/nxwex/url-shorter/internal/handlers"
)

type Config struct {
	Address string
}

func New(cfg Config, app *handlers.App) *http.Server {
	mux := http.NewServeMux()

	// Переносим регистрацию роутов сюда
	mux.HandleFunc("POST /api/shorten", app.ShortenHandler)
	mux.HandleFunc("GET /", app.RedirectHandler)
	mux.HandleFunc("GET /logs", app.GetLogHandler)

	// Оборачиваем в CORS
	handlerWithCORS := enableCORS(mux)

	return &http.Server{
		Addr:         cfg.Address,
		Handler:      handlerWithCORS,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// браузер отправляет options должны ответить на него 200
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
