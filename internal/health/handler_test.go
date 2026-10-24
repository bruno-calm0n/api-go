package health_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"example.com/users-api/internal/database"
	"example.com/users-api/internal/health"
)

func TestHealthCheck(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "health.db"))
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	defer db.Close()

	handler := health.NewHandler(db)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"ok"`) {
		t.Fatalf("health saudável inesperado: %d %s", response.Code, response.Body.String())
	}

	if err := db.Close(); err != nil {
		t.Fatalf("fechar banco: %v", err)
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
	if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), `"status":"unavailable"`) {
		t.Fatalf("health indisponível inesperado: %d %s", response.Code, response.Body.String())
	}
}

func TestHealthRejectsOtherMethods(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "health.db"))
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	defer db.Close()

	response := httptest.NewRecorder()
	health.NewHandler(db).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/health", nil))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d; queria 405", response.Code)
	}
}
