package handlers

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"math/rand"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/nxwex/url-shorter/internal/middleware"
	"github.com/nxwex/url-shorter/internal/storage"
	"github.com/shirou/gopsutil/v3/cpu"
)

var startTime = time.Now()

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
		ShortURL: fmt.Sprintf("https://wexcore.ru/%s", shortCode),
	}

	// потом вынести в отдельную функцию
	reqID := r.Context().Value(middleware.RequestIDKey).(string)
	log.Printf("[%s] [INFO] Пользователь сгенерировал короткую ссылку: %s, источник: %s\n", reqID, resp.ShortURL, req.URL)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// редиректим
func (app *App) RedirectHandler(w http.ResponseWriter, r *http.Request) {
	//shortCode := strings.TrimPrefix(r.URL.Path, "/")
	shortCode := r.PathValue("id")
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
func (app *App) GetLogsHandler(w http.ResponseWriter, r *http.Request) {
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
	file, err := os.Open("shorter.log")
	if err != nil {
		slog.Error("ошибка при открытии файла", "error", err)
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		_, err = fmt.Fprintln(w, scanner.Text())
		if err != nil {
			slog.Error("ошибка при чтении файла", "error", err)
			return
		}
	}

	if err := scanner.Err(); err != nil {
		slog.Error("ошибка в процессе сканирования", "error", err)
		return
	}
}

func (app *App) GetStatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	type links struct {
		Short string `json:"short_url"`
		Long  string `json:"url"`
	}

	type stats struct {
		TotalLinks int     `json:"total_links"`
		Goroutines int     `json:"goroutines"`
		CPU        float64 `json:"cpu_usage"`
		Memory     string  `json:"memory"`
		Links      []links `json:"links"`
	}

	allLinks := app.Storage.GetAll()

	var linksStats []links
	for short, long := range allLinks {
		linksStats = append(linksStats, links{
			Short: "https://wexcore.ru/" + short,
			Long:  long.LongURL,
		})
	}

	final := stats{
		TotalLinks: len(linksStats),
		Goroutines: runtime.NumGoroutine(),
		CPU:        getCPUUsage(),
		Memory:     getMemUsage(),
		Links:      linksStats,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(final)
}

// healtcheck
func (app *App) HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	duration := time.Since(startTime)
	uptime := fmt.Sprintf("%dh %dm", int(duration.Hours()), int(duration.Minutes())%60)

	status := map[string]any{
		"status": "ok",
		"uptime": uptime,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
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

func getMemUsage() string {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return fmt.Sprintf("%.2f MB", float64(m.Alloc)/1024/1024)
}

func getCPUUsage() float64 {
	prec, err := cpu.Percent(1*time.Second, false)
	if err != nil || len(prec) == 0 {
		return 0.0
	}
	return prec[0]
}
