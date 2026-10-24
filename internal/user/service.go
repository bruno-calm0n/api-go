package user

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
)

var (
	ErrInvalidName      = errors.New("o nome é obrigatório")
	ErrInvalidEmail     = errors.New("o e-mail é inválido")
	ErrInvalidBirthDate = errors.New("a data de nascimento deve estar no formato YYYY-MM-DD")
	ErrFutureBirthDate  = errors.New("a data de nascimento não pode estar no futuro")
)

// Service concentra validações e regras de negócio.
type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, input Input) (User, error) {
	validated, err := validate(input)
	if err != nil {
		return User{}, err
	}
	return s.repository.Create(ctx, validated)
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repository.List(ctx)
}

func (s *Service) Get(ctx context.Context, id int64) (User, error) {
	return s.repository.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input Input) (User, error) {
	validated, err := validate(input)
	if err != nil {
		return User{}, err
	}
	return s.repository.Update(ctx, id, validated)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.repository.Delete(ctx, id)
}

func validate(input Input) (Input, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(input.Email)
	input.BirthDate = strings.TrimSpace(input.BirthDate)

	if input.Name == "" {
		return Input{}, ErrInvalidName
	}
	address, err := mail.ParseAddress(input.Email)
	if err != nil || address.Address != input.Email || input.Email == "" {
		return Input{}, ErrInvalidEmail
	}
	birthDate, err := time.Parse("2006-01-02", input.BirthDate)
	if err != nil || birthDate.Format("2006-01-02") != input.BirthDate {
		return Input{}, ErrInvalidBirthDate
	}
	today := time.Now().UTC().Format("2006-01-02")
	if input.BirthDate > today {
		return Input{}, ErrFutureBirthDate
	}
	return input, nil
}
