package server

import (
	"net/http"
	"time"

	"github.com/nxwex/url-shorter/internal/handlers"
	"github.com/nxwex/url-shorter/internal/middleware"
)

type Config struct {
	Address string
}

func New(cfg Config, app *handlers.App) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/shorten/", app.ShortenHandler)

	mux.HandleFunc("GET /api/logs/", app.GetLogsHandler)
	mux.HandleFunc("GET /api/stats/", app.GetStatsHandler)
	mux.HandleFunc("GET /health", app.HealthHandler)

	// главная страницы
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/var/www/shorter/index.html")
	})
	mux.HandleFunc("GET /{id}", app.RedirectHandler)

	muxRoutes := middleware.Common(mux)

	// Оборачиваем в CORS
	handlerWithCORS := enableCORS(muxRoutes)

	return &http.Server{
		Addr:         cfg.Address,
		Handler:      handlerWithCORS,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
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
