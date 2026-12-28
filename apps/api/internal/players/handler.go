package players

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/user"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/auth"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/web"
)

const (
	maxNameLength = 100
	maxBodyBytes  = 4 << 10
)

type Handler struct {
	store *Store
	users *user.Client
}

func NewHandler(store *Store, users *user.Client) *Handler {
	return &Handler{store: store, users: users}
}

// Register adds the endpoints behind requireAuth. The account is always the
// caller's own, so no path or parameter names a player.
func (h *Handler) Register(mux *http.ServeMux, requireAuth func(http.HandlerFunc) http.Handler) {
	mux.Handle("GET /v1/me", requireAuth(h.get))
	mux.Handle("PUT /v1/me", requireAuth(h.update))
	mux.Handle("DELETE /v1/me", requireAuth(h.delete))
}

var ErrAccountGone = errors.New("the sign-in no longer exists")

// Sync loads the caller from Clerk rather than trusting only the token, which
// stays valid for up to a minute after the account is deleted.
func (h *Handler) Sync(ctx context.Context) (Player, error) {
	id := auth.UserID(ctx)
	u, err := h.users.Get(ctx, id)
	if isNotFound(err) {
		return Player{}, ErrAccountGone
	}
	if err != nil {
		return Player{}, err
	}
	email := primaryEmail(u)
	if email == "" {
		return Player{}, errors.New("the Clerk user has no primary email address")
	}
	return h.store.Sync(ctx, id, fullName(u), email)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.Sync(r.Context())
	respond(w, r, p, err)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var d Details
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&d); err != nil {
		web.Error(w, http.StatusBadRequest, "invalid_request", "The request body must be JSON with name and mobileNumber.")
		return
	}
	d.Name = strings.Join(strings.Fields(d.Name), " ")
	if d.Name == "" || utf8.RuneCountInString(d.Name) > maxNameLength || strings.ContainsFunc(d.Name, unicode.IsControl) {
		web.Error(w, http.StatusBadRequest, "invalid_name", "Enter your name, up to 100 characters.")
		return
	}
	mobile, ok := normalizeMobile(d.MobileNumber)
	if !ok {
		web.Error(w, http.StatusBadRequest, "invalid_mobile_number", "Enter a Philippine mobile number, such as 0917 123 4567.")
		return
	}
	d.MobileNumber = mobile

	if _, err := h.Sync(r.Context()); err != nil {
		respond(w, r, Player{}, err)
		return
	}
	p, err := h.store.Update(r.Context(), auth.UserID(r.Context()), d)
	respond(w, r, p, err)
}

// delete removes the player here and their sign-in at Clerk.
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := auth.UserID(ctx)
	err := h.store.Delete(ctx, id, func() error {
		if _, err := h.users.Delete(ctx, id); err != nil && !isNotFound(err) {
			return err
		}
		return nil
	})
	if errors.Is(err, ErrUpcomingBooking) {
		web.Error(w, http.StatusConflict, "upcoming_booking", "You have an upcoming booking. You can delete your account after it ends.")
		return
	}
	if err != nil {
		web.Internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func respond(w http.ResponseWriter, r *http.Request, p Player, err error) {
	switch {
	case errors.Is(err, ErrAccountGone):
		auth.Unauthorized(w, r)
	case err != nil:
		web.Internal(w, r, err)
	default:
		w.Header().Set("Cache-Control", "no-store")
		web.JSON(w, http.StatusOK, p)
	}
}

func isNotFound(err error) bool {
	var apiErr *clerk.APIErrorResponse
	return errors.As(err, &apiErr) && apiErr.HTTPStatusCode == http.StatusNotFound
}

func primaryEmail(u *clerk.User) string {
	if u.PrimaryEmailAddressID == nil {
		return ""
	}
	for _, e := range u.EmailAddresses {
		if e != nil && e.ID == *u.PrimaryEmailAddressID {
			return e.EmailAddress
		}
	}
	return ""
}

// fullName is the name from Google, or "" for someone who registered by email.
func fullName(u *clerk.User) string {
	var parts []string
	for _, p := range []*string{u.FirstName, u.LastName} {
		if p != nil {
			parts = append(parts, strings.Fields(*p)...)
		}
	}
	return strings.Join(parts, " ")
}

var (
	mobileSeparators = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
	mobilePattern    = regexp.MustCompile(`^(?:\+?63|0)(9[0-9]{9})$`)
)

// normalizeMobile accepts the usual ways to write a Philippine mobile number and
// returns it as +639XXXXXXXXX.
func normalizeMobile(s string) (string, bool) {
	m := mobilePattern.FindStringSubmatch(mobileSeparators.Replace(s))
	if m == nil {
		return "", false
	}
	return "+63" + m[1], true
}
