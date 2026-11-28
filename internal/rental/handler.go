package rental

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	"lab4-rsoi/internal/server"
)

// Handler serves the rental HTTP API.
type Handler struct {
	repo   *Repo
	client *Client
}

func NewHandler(repo *Repo, client *Client) *Handler {
	return &Handler{repo: repo, client: client}
}

// Register adds rental routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/rental", h.list)
	mux.HandleFunc("POST /api/v1/rental", h.create)
	mux.HandleFunc("GET /api/v1/rental/{rentalUid}", h.get)
	mux.HandleFunc("POST /api/v1/rental/{rentalUid}/finish", h.finish)
	mux.HandleFunc("DELETE /api/v1/rental/{rentalUid}", h.cancel)
}

func username(r *http.Request) (string, bool) {
	u := r.Header.Get("X-User-Name")
	return u, u != ""
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	user, ok := username(r)
	if !ok {
		server.WriteError(w, http.StatusBadRequest, "empty X-User-Name")
		return
	}

	items, err := h.repo.List(r.Context(), user)
	if err != nil {
		log.Printf("list rentals: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	for i := range items {
		h.enrich(r, &items[i])
	}
	server.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username   string `json:"username"`
		CarUID     string `json:"carUid"`
		PaymentUID string `json:"paymentUid"`
		DateFrom   string `json:"dateFrom"`
		DateTo     string `json:"dateTo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
		uuid.Validate(req.CarUID) != nil || uuid.Validate(req.PaymentUID) != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	dateFrom, err := time.Parse(time.DateOnly, req.DateFrom)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid dateFrom")
		return
	}
	dateTo, err := time.Parse(time.DateOnly, req.DateTo)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid dateTo")
		return
	}

	rental, err := h.repo.Create(r.Context(), req.Username, req.CarUID, req.PaymentUID, dateFrom, dateTo)
	if err != nil {
		log.Printf("create rental: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	payment, _ := h.client.Payment(r.Context(), req.PaymentUID)
	if payment == nil {
		payment = &PaymentInfo{}
	}
	server.WriteJSON(w, http.StatusOK, CreatedRental{
		RentalUID: rental.RentalUID,
		Status:    rental.Status,
		CarUID:    req.CarUID,
		DateFrom:  rental.DateFrom,
		DateTo:    rental.DateTo,
		Payment:   payment,
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	user, ok := username(r)
	if !ok {
		server.WriteError(w, http.StatusBadRequest, "empty X-User-Name")
		return
	}
	uid := r.PathValue("rentalUid")
	if uuid.Validate(uid) != nil {
		server.WriteError(w, http.StatusNotFound, "rental not found")
		return
	}

	rental, err := h.repo.GetByUID(r.Context(), uid, user)
	if errors.Is(err, ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "rental not found")
		return
	}
	if err != nil {
		log.Printf("get rental: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	h.enrich(r, &rental)
	server.WriteJSON(w, http.StatusOK, rental)
}

func (h *Handler) finish(w http.ResponseWriter, r *http.Request) {
	h.setStatus(w, r, "FINISHED")
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	h.setStatus(w, r, "CANCELED")
}

func (h *Handler) setStatus(w http.ResponseWriter, r *http.Request, status string) {
	user, ok := username(r)
	if !ok {
		server.WriteError(w, http.StatusBadRequest, "empty X-User-Name")
		return
	}
	uid := r.PathValue("rentalUid")
	if uuid.Validate(uid) != nil {
		server.WriteError(w, http.StatusNotFound, "rental not found")
		return
	}

	err := h.repo.SetStatus(r.Context(), uid, user, status)
	if errors.Is(err, ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "rental not found")
		return
	}
	if err != nil {
		log.Printf("set rental status: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// enrich fills car and payment info through the gateway. An unavailable
// service degrades gracefully: the payment is reported as an empty object.
// A payment that stayed PAID because it was canceled while the payment
// service was down is compensated here, on the first read.
func (h *Handler) enrich(r *http.Request, rental *Rental) {
	car, err := h.client.Car(r.Context(), rental.CarUID)
	if err != nil {
		log.Printf("enrich car %s: %v", rental.CarUID, err)
	}
	rental.Car = car

	rental.Payment = &PaymentInfo{}
	payment, err := h.client.Payment(r.Context(), rental.PaymentUID)
	if err != nil {
		log.Printf("enrich payment %s: %v", rental.PaymentUID, err)
		return
	}
	if rental.Status == "CANCELED" && payment.Status != "CANCELED" {
		if err := h.client.Cancel(r.Context(), rental.PaymentUID); err != nil {
			log.Printf("compensate payment %s: %v", rental.PaymentUID, err)
		} else {
			payment.Status = "CANCELED"
		}
	}
	rental.Payment = payment
}
