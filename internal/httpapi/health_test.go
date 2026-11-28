package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	HealthHandler(rec, req)

	resp := rec.Result()

	defer resp.Body.Close()

	got := resp.StatusCode
	want := http.StatusOK

	if got != want {
		t.Errorf("HTTP status: Ожидали %d получили %d", want, got)
	}

	gotContentType := resp.Header.Get("Content-Type")
	wantContentType := "application/json"

	if gotContentType != wantContentType {
		t.Errorf("Content-Type: Ожидали %q получили %q", wantContentType, gotContentType)
	}

	gotBody := rec.Body.String()
	wantBody := `{"status":"ok"}`

	if gotBody != wantBody {
		t.Errorf("Response body: Ожидали %q получили %q", wantBody, gotBody)
	}

}
