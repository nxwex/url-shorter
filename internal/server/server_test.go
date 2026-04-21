package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerMiddleware(t *testing.T) {
	// создаем стаб
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})

	t.Run("Проверка обработки OPTIONS", func(t *testing.T) {
		handler := enableCORS(nextHandler)

		req := httptest.NewRequest(http.MethodOptions, "/any-path", nil)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("ожидался статус 200 для OPTIONS, получили %d", rr.Code)
		}

		if rr.Code == http.StatusTeapot {
			t.Error("запрос OPTIONS не должен пробрасываться дальше в основной код")
		}
	})

	t.Run("Проверка CORS заголовков", func(t *testing.T) {
		handler := enableCORS(nextHandler)

		req := httptest.NewRequest(http.MethodPost, "/api/shorten", nil)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		methods := rr.Header().Get("Access-Control-Allow-Methods")
		expectedMethods := "POST, GET, OPTIONS"
		if methods != expectedMethods {
			t.Errorf("ожидались методы %s, получили %s", expectedMethods, methods)
		}

		if rr.Code != http.StatusTeapot {
			t.Errorf("запрос не дошел до основного обработчика, статус: %d", rr.Code)
		}
	})
}
