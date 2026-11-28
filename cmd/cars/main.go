package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"lab4-rsoi/internal/cars"
	"lab4-rsoi/internal/postgres"
	"lab4-rsoi/internal/server"
)

func main() {
	ctx := context.Background()

	pool, err := postgres.Connect(ctx, env("DATABASE_URL", "postgres://program:test@localhost:5432/cars?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := postgres.Migrate(ctx, pool, cars.Schema); err != nil {
		log.Fatal(err)
	}

	server.Run("cars", "8070", func(mux *http.ServeMux) {
		cars.NewHandler(cars.NewRepo(pool)).Register(mux)
	})
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
