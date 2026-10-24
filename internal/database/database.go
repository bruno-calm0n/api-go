package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Open abre o banco, configura o SQLite e aplica as migrations embarcadas.
func Open(path string) (*sql.DB, error) {
	if path == "" {
		return nil, fmt.Errorf("caminho do banco não pode ser vazio")
	}
	if path != ":memory:" && !strings.HasPrefix(path, "file:") {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("criar diretório do banco: %w", err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("abrir banco SQLite: %w", err)
	}
	// Um único escritor/conector evita condições de locking comuns no SQLite local.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("conectar ao banco SQLite: %w", err)
	}

	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("ler migrations: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		migration, err := migrationFiles.ReadFile(filepath.ToSlash(filepath.Join("migrations", entry.Name())))
		if err != nil {
			db.Close()
			return nil, fmt.Errorf("ler migration %s: %w", entry.Name(), err)
		}
		if _, err := db.ExecContext(ctx, string(migration)); err != nil {
			db.Close()
			return nil, fmt.Errorf("aplicar migration %s: %w", entry.Name(), err)
		}
	}
	return db, nil
}
