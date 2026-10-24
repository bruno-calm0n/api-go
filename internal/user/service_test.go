package user_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"example.com/users-api/internal/database"
	"example.com/users-api/internal/user"
)

func newService(t *testing.T) *user.Service {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("abrir banco de teste: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return user.NewService(user.NewRepository(db))
}

func TestServiceCreateValidation(t *testing.T) {
	service := newService(t)
	futureDate := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	tests := []struct {
		name    string
		input   user.Input
		wantErr error
	}{
		{name: "válido", input: user.Input{Name: "Ana", Email: "ana@example.com", BirthDate: "1995-06-15"}},
		{name: "nome em branco", input: user.Input{Name: "  ", Email: "ana@example.com", BirthDate: "1995-06-15"}, wantErr: user.ErrInvalidName},
		{name: "e-mail inválido", input: user.Input{Name: "Ana", Email: "invalido", BirthDate: "1995-06-15"}, wantErr: user.ErrInvalidEmail},
		{name: "data inválida", input: user.Input{Name: "Ana", Email: "ana@example.com", BirthDate: "15/06/1995"}, wantErr: user.ErrInvalidBirthDate},
		{name: "data futura", input: user.Input{Name: "Ana", Email: "ana@example.com", BirthDate: futureDate}, wantErr: user.ErrFutureBirthDate},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			created, err := service.Create(context.Background(), test.input)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("esperava erro %v; recebeu %v", test.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Create() retornou erro: %v", err)
			}
			if created.ID <= 0 || created.Name != "Ana" {
				t.Fatalf("usuário criado inesperado: %+v", created)
			}
		})
	}
}
