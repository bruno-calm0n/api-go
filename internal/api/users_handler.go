package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"example.com/users-api/internal/user"
)

const maxJSONBody = 1 << 20

type UsersHandler struct {
	service *user.Service
}

func NewUsersHandler(service *user.Service) *UsersHandler {
	return &UsersHandler{service: service}
}

func (h *UsersHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/users" {
		switch r.Method {
		case http.MethodPost:
			h.create(w, r)
		case http.MethodGet:
			h.list(w, r)
		default:
			methodNotAllowed(w, "GET, POST")
		}
		return
	}

	if !strings.HasPrefix(r.URL.Path, "/users/") {
		writeError(w, http.StatusNotFound, "rota não encontrada")
		return
	}
	idText := strings.TrimPrefix(r.URL.Path, "/users/")
	if idText == "" || strings.Contains(idText, "/") {
		writeError(w, http.StatusNotFound, "rota não encontrada")
		return
	}
	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id deve ser um número inteiro positivo")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.get(w, r, id)
	case http.MethodPut:
		h.update(w, r, id)
	case http.MethodDelete:
		h.delete(w, r, id)
	default:
		methodNotAllowed(w, "GET, PUT, DELETE")
	}
}

func (h *UsersHandler) create(w http.ResponseWriter, r *http.Request) {
	var input user.Input
	if !decodeInput(w, r, &input) {
		return
	}
	created, err := h.service.Create(r.Context(), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *UsersHandler) list(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "não foi possível listar usuários")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (h *UsersHandler) get(w http.ResponseWriter, r *http.Request, id int64) {
	result, err := h.service.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *UsersHandler) update(w http.ResponseWriter, r *http.Request, id int64) {
	var input user.Input
	if !decodeInput(w, r, &input) {
		return
	}
	updated, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *UsersHandler) delete(w http.ResponseWriter, r *http.Request, id int64) {
	if err := h.service.Delete(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeInput(w http.ResponseWriter, r *http.Request, input *user.Input) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		writeError(w, http.StatusBadRequest, "corpo JSON inválido ou campos obrigatórios ausentes")
		return false
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "corpo JSON inválido ou campos obrigatórios ausentes")
		return false
	}
	return true
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, user.ErrInvalidName), errors.Is(err, user.ErrInvalidEmail),
		errors.Is(err, user.ErrInvalidBirthDate), errors.Is(err, user.ErrFutureBirthDate):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, user.ErrNotFound):
		writeError(w, http.StatusNotFound, "usuário não encontrado")
	default:
		writeError(w, http.StatusInternalServerError, "erro interno ao processar a solicitação")
	}
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	writeError(w, http.StatusMethodNotAllowed, "método HTTP não permitido")
}
