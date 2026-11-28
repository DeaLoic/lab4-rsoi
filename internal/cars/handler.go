package cars

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"lab4-rsoi/internal/server"
)

// Handler serves the cars HTTP API.
type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler {
	return &Handler{repo: repo}
}

// Register adds cars routes to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/cars", h.list)
	mux.HandleFunc("GET /api/v1/cars/{carUid}", h.get)
	mux.HandleFunc("POST /api/v1/cars/{carUid}/reserve", h.reserve)
	mux.HandleFunc("POST /api/v1/cars/{carUid}/unreserve", h.unreserve)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	page, size, showAll, err := pagination(r)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	items, total, err := h.repo.List(r.Context(), page, size, showAll)
	if err != nil {
		log.Printf("list cars: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	server.WriteJSON(w, http.StatusOK, Page{
		Page:          page,
		PageSize:      size,
		TotalElements: total,
		Items:         items,
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("carUid")
	if uuid.Validate(uid) != nil {
		server.WriteError(w, http.StatusNotFound, "car not found")
		return
	}
	car, err := h.repo.GetByUID(r.Context(), uid)
	if errors.Is(err, pgx.ErrNoRows) {
		server.WriteError(w, http.StatusNotFound, "car not found")
		return
	}
	if err != nil {
		log.Printf("get car: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	server.WriteJSON(w, http.StatusOK, car)
}

func (h *Handler) reserve(w http.ResponseWriter, r *http.Request) {
	h.setAvailability(w, r, false)
}

func (h *Handler) unreserve(w http.ResponseWriter, r *http.Request) {
	h.setAvailability(w, r, true)
}

func (h *Handler) setAvailability(w http.ResponseWriter, r *http.Request, available bool) {
	uid := r.PathValue("carUid")
	if uuid.Validate(uid) != nil {
		server.WriteError(w, http.StatusNotFound, "car not found")
		return
	}
	err := h.repo.SetAvailability(r.Context(), uid, available)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			server.WriteError(w, http.StatusNotFound, "car not found")
			return
		}
		log.Printf("set availability: %v", err)
		server.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func pagination(r *http.Request) (page, size int, showAll bool, err error) {
	q := r.URL.Query()

	page = 1
	if v := q.Get("page"); v != "" {
		if page, err = strconv.Atoi(v); err != nil || page < 1 {
			return 0, 0, false, errors.New("invalid page")
		}
	}

	size = 10
	if v := q.Get("size"); v != "" {
		if size, err = strconv.Atoi(v); err != nil || size < 1 || size > 100 {
			return 0, 0, false, errors.New("invalid size")
		}
	}

	showAll = false
	if v := q.Get("showAll"); v != "" {
		if showAll, err = strconv.ParseBool(v); err != nil {
			return 0, 0, false, errors.New("invalid showAll")
		}
	}
	return page, size, showAll, nil
}
