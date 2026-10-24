package user_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"example.com/users-api/internal/api"
	"example.com/users-api/internal/database"
	"example.com/users-api/internal/user"
)

func newUsersServer(t *testing.T) http.Handler {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "users.db"))
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return api.NewUsersHandler(user.NewService(user.NewRepository(db)))
}

func request(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestUsersCRUD(t *testing.T) {
	handler := newUsersServer(t)

	createdResponse := request(handler, http.MethodPost, "/users", `{"name":" Ana Silva ","email":"ana@example.com","birth_date":"1995-06-15"}`)
	if createdResponse.Code != http.StatusCreated {
		t.Fatalf("POST status = %d; body=%s", createdResponse.Code, createdResponse.Body.String())
	}
	var created user.User
	if err := json.Unmarshal(createdResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decodificar resposta: %v", err)
	}
	if created.ID <= 0 || created.Name != "Ana Silva" || created.BirthDate != "1995-06-15" {
		t.Fatalf("usuário criado inesperado: %+v", created)
	}
	userPath := fmt.Sprintf("/users/%d", created.ID)

	list := request(handler, http.MethodGet, "/users", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"id":`+fmt.Sprint(created.ID)) {
		t.Fatalf("GET /users inesperado: %d %s", list.Code, list.Body.String())
	}

	get := request(handler, http.MethodGet, userPath, "")
	if get.Code != http.StatusOK {
		t.Fatalf("GET por ID status = %d", get.Code)
	}

	updated := request(handler, http.MethodPut, userPath, `{"name":"Ana Souza","email":"ana.souza@example.com","birth_date":"1996-01-02"}`)
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), "Ana Souza") {
		t.Fatalf("PUT inesperado: %d %s", updated.Code, updated.Body.String())
	}

	deleted := request(handler, http.MethodDelete, userPath, "")
	if deleted.Code != http.StatusNoContent || deleted.Body.Len() != 0 {
		t.Fatalf("DELETE inesperado: %d %s", deleted.Code, deleted.Body.String())
	}
	if got := request(handler, http.MethodGet, userPath, "").Code; got != http.StatusNotFound {
		t.Fatalf("usuário excluído: status = %d; queria 404", got)
	}
}

func TestUsersEmptyListAndErrors(t *testing.T) {
	handler := newUsersServer(t)
	if response := request(handler, http.MethodGet, "/users", ""); response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("lista vazia inesperada: %d %s", response.Code, response.Body.String())
	}

	futureDate := "2999-01-01"
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"JSON malformado", http.MethodPost, "/users", `{"name":`, http.StatusBadRequest},
		{"campo desconhecido", http.MethodPost, "/users", `{"name":"Ana","email":"ana@example.com","birth_date":"1995-06-15","id":3}`, http.StatusBadRequest},
		{"nome vazio", http.MethodPost, "/users", `{"name":"  ","email":"ana@example.com","birth_date":"1995-06-15"}`, http.StatusBadRequest},
		{"e-mail inválido", http.MethodPost, "/users", `{"name":"Ana","email":"x","birth_date":"1995-06-15"}`, http.StatusBadRequest},
		{"data inválida", http.MethodPost, "/users", `{"name":"Ana","email":"ana@example.com","birth_date":"15/06/1995"}`, http.StatusBadRequest},
		{"data futura", http.MethodPost, "/users", `{"name":"Ana","email":"ana@example.com","birth_date":"` + futureDate + `"}`, http.StatusBadRequest},
		{"id não numérico", http.MethodGet, "/users/abc", "", http.StatusBadRequest},
		{"id negativo", http.MethodGet, "/users/-2", "", http.StatusBadRequest},
		{"id inexistente", http.MethodGet, "/users/999", "", http.StatusNotFound},
		{"atualização inválida", http.MethodPut, "/users/999", `{"name":"","email":"x","birth_date":""}`, http.StatusBadRequest},
		{"atualização inexistente", http.MethodPut, "/users/999", `{"name":"Ana","email":"ana@example.com","birth_date":"1995-06-15"}`, http.StatusNotFound},
		{"exclusão inexistente", http.MethodDelete, "/users/999", "", http.StatusNotFound},
		{"método não permitido", http.MethodPatch, "/users", "", http.StatusMethodNotAllowed},
		{"rota inexistente", http.MethodGet, "/other", "", http.StatusNotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := request(handler, test.method, test.path, test.body)
			if response.Code != test.want {
				t.Fatalf("status = %d; queria %d; body=%s", response.Code, test.want, response.Body.String())
			}
			if response.Code != http.StatusNoContent && response.Header().Get("Content-Type") != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type inconsistente: %q", response.Header().Get("Content-Type"))
			}
		})
	}
}
