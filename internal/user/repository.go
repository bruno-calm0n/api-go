package user

import (
	"context"
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("usuário não encontrado")

// Repository executa operações de persistência de usuários.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, input Input) (User, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO users (name, email, birth_date) VALUES (?, ?, ?)`,
		input.Name, input.Email, input.BirthDate,
	)
	if err != nil {
		return User{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return User{}, err
	}
	return User{ID: id, Name: input.Name, Email: input.Email, BirthDate: input.BirthDate}, nil
}

func (r *Repository) List(ctx context.Context) ([]User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, email, birth_date FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.BirthDate); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *Repository) Get(ctx context.Context, id int64) (User, error) {
	var user User
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, email, birth_date FROM users WHERE id = ?`, id,
	).Scan(&user.ID, &user.Name, &user.Email, &user.BirthDate)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return user, err
}

func (r *Repository) Update(ctx context.Context, id int64, input Input) (User, error) {
	result, err := r.db.ExecContext(ctx,
		`UPDATE users SET name = ?, email = ?, birth_date = ? WHERE id = ?`,
		input.Name, input.Email, input.BirthDate, id,
	)
	if err != nil {
		return User{}, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return User{}, err
	}
	if rows == 0 {
		return User{}, ErrNotFound
	}
	return User{ID: id, Name: input.Name, Email: input.Email, BirthDate: input.BirthDate}, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
