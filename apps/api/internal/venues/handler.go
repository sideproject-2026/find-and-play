package venues

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/web"
)

const (
	defaultPageSize = 20
	maxPageSize     = 50
	maxPage         = 1000
	maxQueryLength  = 100
	maxPricePHP     = 100000
)

type Handler struct{ store *Store }

func NewHandler(store *Store) *Handler { return &Handler{store: store} }

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/cities", h.cities)
	mux.HandleFunc("GET /v1/amenities", h.amenities)
	mux.HandleFunc("GET /v1/venues", h.search)
	mux.HandleFunc("GET /v1/venues/{slug}", h.profile)
	mux.HandleFunc("GET /v1/venues/{slug}/availability", h.availability)
}

func (h *Handler) cities(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.Cities(r.Context())
	if err != nil {
		web.Internal(w, r, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) amenities(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.Amenities(r.Context())
	if err != nil {
		web.Internal(w, r, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	params, err := parseSearch(r.URL.Query())
	if err != nil {
		web.Error(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	res, err := h.store.Search(r.Context(), params)
	if err != nil {
		web.Internal(w, r, err)
		return
	}
	web.JSON(w, http.StatusOK, res)
}

func (h *Handler) profile(w http.ResponseWriter, r *http.Request) {
	p, err := h.store.Profile(r.Context(), r.PathValue("slug"))
	if errors.Is(err, ErrNotFound) {
		web.Error(w, http.StatusNotFound, "venue_not_found", "This venue is not listed.")
		return
	}
	if err != nil {
		web.Internal(w, r, err)
		return
	}
	web.JSON(w, http.StatusOK, p)
}

func (h *Handler) availability(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if !ValidDate(date) {
		web.Error(w, http.StatusBadRequest, "invalid_request", "date must be written as YYYY-MM-DD")
		return
	}
	a, err := h.store.Availability(r.Context(), r.PathValue("slug"), date)
	var outside DateRangeError
	switch {
	case errors.Is(err, ErrNotFound):
		web.Error(w, http.StatusNotFound, "venue_not_found", "This venue is not listed.")
	case errors.As(err, &outside):
		web.Error(w, http.StatusBadRequest, "date_out_of_range", outside.Error())
	case err != nil:
		web.Internal(w, r, err)
	default:
		web.JSON(w, http.StatusOK, a)
	}
}

func parseSearch(q url.Values) (SearchParams, error) {
	p := SearchParams{
		City:    strings.ToLower(strings.TrimSpace(q.Get("city"))),
		Query:   strings.TrimSpace(q.Get("q")),
		Setting: q.Get("setting"),
		Sort:    q.Get("sort"),
	}
	if p.Setting != "" && p.Setting != "indoor" && p.Setting != "outdoor" {
		return p, errors.New("setting must be indoor or outdoor")
	}
	if p.Sort == "" {
		p.Sort = "name"
	}
	if _, ok := orderBy[p.Sort]; !ok {
		return p, errors.New("sort must be name or courts")
	}
	// PostgreSQL rejects both of these, so catch them here as a bad request.
	for _, s := range []string{p.City, p.Query} {
		if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
			return p, errors.New("search text contains invalid characters")
		}
	}
	if utf8.RuneCountInString(p.Query) > maxQueryLength {
		return p, fmt.Errorf("q must be at most %d characters", maxQueryLength)
	}
	var err error
	if p.MaxPrice, err = intParam(q, "maxPrice", 0, maxPricePHP); err != nil {
		return p, err
	}
	if p.Page, err = intParam(q, "page", 1, maxPage); err != nil {
		return p, err
	}
	p.PageSize, err = intParam(q, "pageSize", defaultPageSize, maxPageSize)
	return p, err
}

func intParam(q url.Values, name string, fallback, max int) (int, error) {
	raw := q.Get(name)
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > max {
		return 0, fmt.Errorf("%s must be a whole number from 1 to %d", name, max)
	}
	return n, nil
}
