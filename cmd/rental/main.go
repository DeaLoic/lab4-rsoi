package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"lab4-rsoi/internal/postgres"
	"lab4-rsoi/internal/rental"
	"lab4-rsoi/internal/server"
)

func main() {
	ctx := context.Background()

	pool, err := postgres.Connect(ctx, env("DATABASE_URL", "postgres://program:test@localhost:5432/rentals?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, rental.Schema); err != nil {
		log.Fatal(err)
	}

	// По умолчанию адрес gateway в Render; локально переопределяется через GATEWAY_URL.
	client := rental.NewClient(env("GATEWAY_URL", "https://lab4-rsoi-gateway.onrender.com"))

	server.Run("rental", "8060", func(mux *http.ServeMux) {
		rental.NewHandler(rental.NewRepo(pool), client).Register(mux)
	})
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
