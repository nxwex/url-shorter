package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"

	"github.com/nxwex/url-shorter/internal/storage"
)

type App struct {
	Storage *storage.URLStorage
}

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}

// сокращатель ссылок
func (app *App) ShortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		http.Error(w, "URL должен начинаться с http:// или https://", http.StatusBadRequest)
		return
	}

	shortCode := generateShortCode()
	app.Storage.Save(shortCode, req.URL)

	resp := ShortenResponse{
		ShortURL: fmt.Sprintf("http://localhost/%s", shortCode),
	}

	log.Printf("Пользователь сделал короткую ссылку: %s, Источник: %s\n", resp.ShortURL, req.URL)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// редиректим
func (app *App) RedirectHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := strings.TrimPrefix(r.URL.Path, "/")
	if shortCode == "" {
		http.Error(w, "Не указан короткий код", http.StatusBadRequest)
		return
	}

	longURL, exists := app.Storage.Get(shortCode)
	if !exists {
		http.Error(w, "Ссылка не найдена", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, longURL, http.StatusFound)
}

// логи
func (app *App) GetLogHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	user, pass, ok := r.BasicAuth()
	if !ok || user != "kata" || pass != "kata" {
		w.Header().Set("WWW-Authenticate", `Basic realm="restrictred"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if _, err := os.Stat("shorter.log"); os.IsNotExist(err) {
		http.Error(w, "Файл логов пуст или еще не создан", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.ServeFile(w, r, "shorter.log")
}

// генерим короткую ссылку
func generateShortCode() string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	code := make([]byte, 6)
	for i := range code {
		code[i] = letters[rand.Intn(len(letters))]
	}
	return string(code)
}
