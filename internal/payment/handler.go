package payment

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"

	"lab4-rsoi/internal/server"
)

// Handler serves the payment HTTP API.
type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler {
	return &Handler{repo: repo}
}

// Register adds payment routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/payment", h.create)
	mux.HandleFunc("GET /api/v1/payment/{paymentUid}", h.get)
	mux.HandleFunc("DELETE /api/v1/payment/{paymentUid}", h.cancel)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Price int `json:"price"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Price <= 0 {
		server.WriteError(w, http.StatusBadRequest, "invalid price")
		return
	}

	p, err := h.repo.Create(r.Context(), req.Price)
	if err != nil {
		log.Printf("create payment: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	server.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("paymentUid")
	if uuid.Validate(uid) != nil {
		server.WriteError(w, http.StatusNotFound, "payment not found")
		return
	}

	p, err := h.repo.GetByUID(r.Context(), uid)
	if errors.Is(err, ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "payment not found")
		return
	}
	if err != nil {
		log.Printf("get payment: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	server.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("paymentUid")
	if uuid.Validate(uid) != nil {
		server.WriteError(w, http.StatusNotFound, "payment not found")
		return
	}

	err := h.repo.Cancel(r.Context(), uid)
	if errors.Is(err, ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "payment not found")
		return
	}
	if err != nil {
		log.Printf("cancel payment: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
