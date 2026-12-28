package bookings

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/auth"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/players"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/venues"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/web"
)

const (
	maxSlots     = 4 // BR-06
	maxBodyBytes = 4 << 10
)

type Handler struct {
	store *Store
	// syncPlayer makes sure the caller has a player record to book with.
	syncPlayer func(context.Context) (players.Player, error)
}

func NewHandler(store *Store, syncPlayer func(context.Context) (players.Player, error)) *Handler {
	return &Handler{store: store, syncPlayer: syncPlayer}
}

func (h *Handler) Register(mux *http.ServeMux, requireAuth func(http.HandlerFunc) http.Handler) {
	mux.Handle("POST /v1/bookings", requireAuth(h.hold))
	mux.Handle("GET /v1/bookings/{reference}", requireAuth(h.get))
	mux.Handle("POST /v1/bookings/{reference}/confirm", requireAuth(h.confirm))
	mux.Handle("POST /v1/bookings/{reference}/release", requireAuth(h.release))
	mux.Handle("GET /v1/me/hold", requireAuth(h.activeHold))
}

func (h *Handler) hold(w http.ResponseWriter, r *http.Request) {
	var req HoldRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil {
		web.Error(w, http.StatusBadRequest, "invalid_request", "The request body must be JSON with venueSlug, courtId, date and hours.")
		return
	}
	slices.Sort(req.Hours)
	req.Hours = slices.Compact(req.Hours)
	switch {
	case len(req.Hours) == 0:
		web.Error(w, http.StatusBadRequest, "no_slots", "Pick a time slot.")
		return
	case len(req.Hours) > maxSlots:
		web.Error(w, http.StatusBadRequest, "too_many_slots", "Up to 4 hours per booking.")
		return
	case req.Date == "" || !venues.ValidDate(req.Date):
		web.Error(w, http.StatusBadRequest, "invalid_request", "date must be written as YYYY-MM-DD")
		return
	}
	if _, err := h.syncPlayer(r.Context()); err != nil {
		fail(w, r, err)
		return
	}
	reference, err := h.store.Hold(r.Context(), auth.UserID(r.Context()), req)
	if err != nil {
		fail(w, r, err)
		return
	}
	h.respond(w, r, reference, http.StatusCreated)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, r.PathValue("reference"), http.StatusOK)
}

func (h *Handler) activeHold(w http.ResponseWriter, r *http.Request) {
	reference, err := h.store.ActiveHold(r.Context(), auth.UserID(r.Context()))
	if err != nil {
		fail(w, r, err)
		return
	}
	h.respond(w, r, reference, http.StatusOK)
}

func (h *Handler) confirm(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("reference")
	if err := h.store.Confirm(r.Context(), auth.UserID(r.Context()), reference); err != nil {
		fail(w, r, err)
		return
	}
	h.respond(w, r, reference, http.StatusOK)
}

func (h *Handler) release(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("reference")
	if err := h.store.Release(r.Context(), auth.UserID(r.Context()), reference); err != nil {
		fail(w, r, err)
		return
	}
	h.respond(w, r, reference, http.StatusOK)
}

func (h *Handler) respond(w http.ResponseWriter, r *http.Request, reference string, status int) {
	b, err := h.store.Get(r.Context(), auth.UserID(r.Context()), reference)
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	web.JSON(w, status, b)
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	var outside venues.DateRangeError
	switch {
	case errors.Is(err, players.ErrAccountGone), errors.Is(err, ErrNoPlayer):
		auth.Unauthorized(w, r)
	case errors.Is(err, venues.ErrNotFound):
		web.Error(w, http.StatusNotFound, "venue_not_found", "This venue is not listed.")
	case errors.Is(err, ErrNotFound):
		web.Error(w, http.StatusNotFound, "booking_not_found", "There is no such booking on your account.")
	case errors.As(err, &outside):
		web.Error(w, http.StatusBadRequest, "date_out_of_range", "You can book from today to 14 days ahead.")
	case errors.Is(err, ErrNotOffered):
		web.Error(w, http.StatusBadRequest, "slot_not_offered", "The venue does not offer this slot.")
	case errors.Is(err, ErrStarted):
		web.Error(w, http.StatusConflict, "slot_started", "This slot has already started. Pick a later one.")
	case errors.Is(err, ErrSlotTaken):
		web.Error(w, http.StatusConflict, "slot_taken", "This slot was just taken. Pick another one.")
	case errors.Is(err, ErrHoldExists):
		web.Error(w, http.StatusConflict, "hold_exists", "You are already holding slots. Confirm or release them first.")
	case errors.Is(err, ErrHoldEnded):
		web.Error(w, http.StatusConflict, "hold_ended", "Your hold has ended. Pick your slots again.")
	case errors.Is(err, ErrDetailsMissing):
		web.Error(w, http.StatusConflict, "details_missing", "Add your name and mobile number first.")
	case errors.Is(err, ErrConfirmed):
		web.Error(w, http.StatusConflict, "already_confirmed", "This booking is already confirmed.")
	default:
		web.Internal(w, r, err)
	}
}
