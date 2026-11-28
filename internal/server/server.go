// Package server contains the shared HTTP server boilerplate:
// the /manage/health endpoint and logging. The port is fixed per service.
package server

import (
	"log"
	"net/http"
)

// Run starts a service on port with GET /manage/health registered
// plus any routes added by register.
func Run(name, port string, register func(mux *http.ServeMux)) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /manage/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	register(mux)

	log.Printf("%s service listening on :%s", name, port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
