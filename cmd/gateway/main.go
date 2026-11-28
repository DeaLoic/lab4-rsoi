package main

import (
	"net/http"
	"os"

	"lab4-rsoi/internal/gateway"
	"lab4-rsoi/internal/server"
)

func main() {
	// По умолчанию адреса сервисов в Render; локально переопределяются через *_SERVICE_URL.
	orch := gateway.New(
		env("CARS_SERVICE_URL", "https://lab4-rsoi.onrender.com"),
		env("RENTAL_SERVICE_URL", "https://lab4-rsoi-rental.onrender.com"),
		env("PAYMENT_SERVICE_URL", "https://lab4-rsoi-payment.onrender.com"),
	)

	server.Run("gateway", "8080", func(mux *http.ServeMux) {
		gateway.NewHandler(orch).Register(mux)
	})
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
