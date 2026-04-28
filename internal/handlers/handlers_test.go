package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nxwex/url-shorter/internal/storage"
)

func TestHandleShorten(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/test_storage.json"

	app := &App{
		Storage: storage.NewURLStorage(tmpFile),
	}

	// Создаем тестовый запрос
	reqBody := `{"url": "https://example.com"}`
	req := httptest.NewRequest("POST", "/api/shorten", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// Создаем ResponseRecorder для записи ответа
	rr := httptest.NewRecorder()

	// Вызываем обработчик
	handler := http.HandlerFunc(app.ShortenHandler)
	handler.ServeHTTP(rr, req)

	// Проверяем статус
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("неверный статус: получили %v, ожидали %v", status, http.StatusOK)
	}

	// Проверяем ответ
	var resp ShortenResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Errorf("не удалось декодировать ответ: %v", err)
	}

	if resp.ShortURL == "" {
		t.Error("короткая ссылка не должна быть пустой")
	}
}

func TestHandleRedirect(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/test_storage.json"
	app := &App{
		Storage: storage.NewURLStorage(tmpFile),
	}

	// Добавляем тестовую ссылку
	app.Storage.Save("test123", "https://example.com")

	// Создаем запрос
	req := httptest.NewRequest("GET", "/test123", nil)
	rr := httptest.NewRecorder()

	// Вызываем обработчик
	app.RedirectHandler(rr, req)

	// Проверяем редирект
	if status := rr.Code; status != http.StatusFound {
		t.Errorf("неверный статус: получили %v, ожидали %v", status, http.StatusFound)
	}

	if location := rr.Header().Get("Location"); location != "https://example.com" {
		t.Errorf("неверный Location: получили %v, ожидали %v", location, "https://example.com")
	}
}
