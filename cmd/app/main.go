package main

import (
	"log"

	"github.com/nxwex/url-shorter/internal/handlers"
	"github.com/nxwex/url-shorter/internal/server"
	"github.com/nxwex/url-shorter/internal/storage"
)

func main() {
	store := storage.NewURLStorage()
	app := &handlers.App{Storage: store}

	cfg := server.Config{
		Address: ":8080",
	}

	srv := server.New(cfg, app)

	log.Println("Сервис запущен на http://localhost:8080")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("Сервер упал:", err)
	}
}
