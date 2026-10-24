package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"example.com/users-api/internal/api"
	"example.com/users-api/internal/config"
	"example.com/users-api/internal/database"
	"example.com/users-api/internal/health"
	"example.com/users-api/internal/user"
)

func main() {
	settings := config.Load()
	db, err := database.Open(settings.Database)
	if err != nil {
		log.Fatalf("não foi possível iniciar o banco de dados: %v", err)
	}
	defer db.Close()

	service := user.NewService(user.NewRepository(db))
	usersHandler := api.NewUsersHandler(service)
	mux := http.NewServeMux()
	mux.Handle("/users", usersHandler)
	mux.Handle("/users/", usersHandler)
	mux.Handle("/health", health.NewHandler(db))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		api.WriteError(w, http.StatusNotFound, "rota não encontrada")
	})

	server := &http.Server{
		Addr:              ":" + settings.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("erro ao encerrar servidor: %v", err)
		}
	}()

	log.Printf("API disponível em http://localhost:%s (SQLite: %s)", settings.Port, settings.Database)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("erro no servidor HTTP: %v", err)
	}
}
