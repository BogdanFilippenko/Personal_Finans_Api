package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewRouter(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{
			name:       "GET /health — 200",
			method:     "GET",
			path:       "/health",
			wantStatus: http.StatusOK,
		},
		{
			name:       "POST /health — 405",
			method:     "POST",
			path:       "/health",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "GET /unknown — 404",
			method:     "GET",
			path:       "/unknown",
			wantStatus: http.StatusNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Создаем маршрутизатор
			router := NewRouter()
			// 2. Создаем HTTP-запрос,используя поля структуры tt
			req := httptest.NewRequest(tt.method, tt.path, nil)
			// 3. Создаем ResponseRecorder
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)
			resp := rec.Result()
			defer resp.Body.Close()
			got := resp.StatusCode

			if got != tt.wantStatus {
				t.Errorf("Ожидали %d получили %d", tt.wantStatus, got)
			}
		})
	}
}
