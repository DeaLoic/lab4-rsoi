package gateway

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	"lab4-rsoi/internal/server"
)

// Handler serves the public gateway API.
type Handler struct {
	orch *Orchestrator
}

func NewHandler(orch *Orchestrator) *Handler {
	return &Handler{orch: orch}
}

// Register adds gateway routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/cars", h.carsList)
	mux.HandleFunc("GET /api/v1/cars/{carUid}", h.carGet)
	mux.HandleFunc("GET /api/v1/rental", h.rentalList)
	mux.HandleFunc("GET /api/v1/rental/{rentalUid}", h.rentalGet)
	mux.HandleFunc("POST /api/v1/rental", h.rentalCreate)
	mux.HandleFunc("POST /api/v1/rental/{rentalUid}/finish", h.rentalFinish)
	mux.HandleFunc("DELETE /api/v1/rental/{rentalUid}", h.rentalCancel)
	mux.HandleFunc("GET /api/v1/payment/{paymentUid}", h.paymentGet)
	mux.HandleFunc("DELETE /api/v1/payment/{paymentUid}", h.paymentCancel)
}

// forward proxies the request to a downstream service, retrying
// transport errors (e.g. the service is restarting), and copies the
// response back.
func (h *Handler) forward(w http.ResponseWriter, r *http.Request, method, url string) {
	status, body, err := h.orch.send(r.Context(), method, url, r.Header.Get("X-User-Name"), nil)
	if err != nil {
		log.Printf("forward %s: %v", url, err)
		server.WriteError(w, http.StatusServiceUnavailable, "service unavailable")
		return
	}
	if len(body) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}
	w.WriteHeader(status)
}

func (h *Handler) carsList(w http.ResponseWriter, r *http.Request) {
	h.forward(w, r, http.MethodGet, h.orch.carsURL+"/api/v1/cars?"+r.URL.RawQuery)
}

func (h *Handler) carGet(w http.ResponseWriter, r *http.Request) {
	h.forward(w, r, http.MethodGet, h.orch.carsURL+"/api/v1/cars/"+r.PathValue("carUid"))
}

func (h *Handler) rentalList(w http.ResponseWriter, r *http.Request) {
	h.forward(w, r, http.MethodGet, h.orch.rentalURL+"/api/v1/rental")
}

func (h *Handler) rentalGet(w http.ResponseWriter, r *http.Request) {
	h.forward(w, r, http.MethodGet, h.orch.rentalURL+"/api/v1/rental/"+r.PathValue("rentalUid"))
}

func (h *Handler) paymentGet(w http.ResponseWriter, r *http.Request) {
	h.forward(w, r, http.MethodGet, h.orch.paymentURL+"/api/v1/payment/"+r.PathValue("paymentUid"))
}

func (h *Handler) paymentCancel(w http.ResponseWriter, r *http.Request) {
	h.forward(w, r, http.MethodDelete, h.orch.paymentURL+"/api/v1/payment/"+r.PathValue("paymentUid"))
}

// rentalCreate books a car:
// check car -> reserve -> create payment -> create rental (with compensation).
func (h *Handler) rentalCreate(w http.ResponseWriter, r *http.Request) {
	user := r.Header.Get("X-User-Name")
	if user == "" {
		server.WriteError(w, http.StatusBadRequest, "empty X-User-Name")
		return
	}

	var req struct {
		CarUID   string `json:"carUid"`
		DateFrom string `json:"dateFrom"`
		DateTo   string `json:"dateTo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || uuid.Validate(req.CarUID) != nil {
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

	car, status, err := h.orch.car(r.Context(), req.CarUID)
	if err != nil {
		log.Printf("get car: %v", err)
		server.WriteError(w, http.StatusServiceUnavailable, "Cars Service unavailable")
		return
	}
	if status != http.StatusOK {
		server.WriteError(w, http.StatusNotFound, "car not found")
		return
	}
	if !car.Available {
		server.WriteError(w, http.StatusBadRequest, "car is not available")
		return
	}

	if status, err := h.orch.setCarAvailability(r.Context(), req.CarUID, false); err != nil || status != http.StatusNoContent {
		if status == http.StatusNotFound {
			server.WriteError(w, http.StatusNotFound, "car not found")
			return
		}
		log.Printf("reserve car: status %d, err %v", status, err)
		server.WriteError(w, http.StatusServiceUnavailable, "Cars Service unavailable")
		return
	}

	days := rentalDays(dateFrom, dateTo)
	payment, status, err := h.orch.createPayment(r.Context(), days*car.Price)
	if err != nil || status != http.StatusOK {
		log.Printf("create payment: status %d, err %v", status, err)
		_, _ = h.orch.setCarAvailability(r.Context(), req.CarUID, true) // компенсация
		if status == http.StatusBadRequest {
			server.WriteError(w, http.StatusBadRequest, "invalid dates")
			return
		}
		server.WriteError(w, http.StatusServiceUnavailable, "Payment Service unavailable")
		return
	}

	status, body, err := h.orch.createRental(r.Context(), user, createRentalRequest{
		Username:   user,
		CarUID:     req.CarUID,
		PaymentUID: payment.PaymentUID,
		DateFrom:   req.DateFrom,
		DateTo:     req.DateTo,
	})
	if err != nil || status != http.StatusOK {
		log.Printf("create rental: status %d, err %v", status, err)
		_ = h.orch.cancelPayment(r.Context(), payment.PaymentUID)       // компенсация
		_, _ = h.orch.setCarAvailability(r.Context(), req.CarUID, true) // компенсация
		server.WriteError(w, http.StatusServiceUnavailable, "Rental Service unavailable")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// rentalFinish releases the car and finishes the rental.
func (h *Handler) rentalFinish(w http.ResponseWriter, r *http.Request) {
	user := r.Header.Get("X-User-Name")
	uid := r.PathValue("rentalUid")

	rental, status, err := h.orch.rental(r.Context(), uid, user)
	if err != nil {
		log.Printf("get rental: %v", err)
		server.WriteError(w, http.StatusServiceUnavailable, "Rental Service unavailable")
		return
	}
	if status != http.StatusOK {
		server.WriteError(w, http.StatusNotFound, "rental not found")
		return
	}

	if _, err := h.orch.setCarAvailability(r.Context(), rental.Car.CarUID, true); err != nil {
		log.Printf("unreserve car %s: %v", rental.Car.CarUID, err)
	}

	status, err = h.orch.finishRental(r.Context(), uid, user)
	if err != nil || status != http.StatusNoContent {
		if status == http.StatusNotFound {
			server.WriteError(w, http.StatusNotFound, "rental not found")
			return
		}
		log.Printf("finish rental: status %d, err %v", status, err)
		server.WriteError(w, http.StatusServiceUnavailable, "Rental Service unavailable")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// rentalCancel cancels the rental, the payment and releases the car.
func (h *Handler) rentalCancel(w http.ResponseWriter, r *http.Request) {
	user := r.Header.Get("X-User-Name")
	uid := r.PathValue("rentalUid")

	rental, status, err := h.orch.rental(r.Context(), uid, user)
	if err != nil {
		log.Printf("get rental: %v", err)
		server.WriteError(w, http.StatusServiceUnavailable, "Rental Service unavailable")
		return
	}
	if status != http.StatusOK {
		server.WriteError(w, http.StatusNotFound, "rental not found")
		return
	}

	status, err = h.orch.cancelRental(r.Context(), uid, user)
	if err != nil || status != http.StatusNoContent {
		if status == http.StatusNotFound {
			server.WriteError(w, http.StatusNotFound, "rental not found")
			return
		}
		log.Printf("cancel rental: status %d, err %v", status, err)
		server.WriteError(w, http.StatusServiceUnavailable, "Rental Service unavailable")
		return
	}

	// Payment cancellation and car release are best-effort: the rental is
	// already canceled, so a temporarily unavailable service must not fail
	// the request. A payment left PAID is compensated on the next read.
	if err := h.orch.cancelPayment(r.Context(), rental.Payment.PaymentUID); err != nil {
		log.Printf("cancel payment %s: %v", rental.Payment.PaymentUID, err)
	}
	if _, err := h.orch.setCarAvailability(r.Context(), rental.Car.CarUID, true); err != nil {
		log.Printf("unreserve car %s: %v", rental.Car.CarUID, err)
	}
	w.WriteHeader(http.StatusNoContent)
}
