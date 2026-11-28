package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"lab4-rsoi/internal/payment"
	"lab4-rsoi/internal/postgres"
	"lab4-rsoi/internal/server"
)

func main() {
	ctx := context.Background()

	pool, err := postgres.Connect(ctx, env("DATABASE_URL", "postgres://program:test@localhost:5432/payments?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, payment.Schema); err != nil {
		log.Fatal(err)
	}

	server.Run("payment", "8050", func(mux *http.ServeMux) {
		payment.NewHandler(payment.NewRepo(pool)).Register(mux)
	})
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
