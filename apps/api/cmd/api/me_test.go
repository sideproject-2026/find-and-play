package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/players"
)

const testOrigin = "https://web.example.com"

// fakeClerk stands in for Clerk's API, so the real SDK checks real signatures.
type fakeClerk struct {
	db         *sql.DB
	mu         sync.Mutex
	key        *rsa.PrivateKey
	users      map[string]string // user ID to email address
	failDelete bool
}

func newMeAPI(t *testing.T) (http.Handler, *fakeClerk) {
	t.Helper()
	pool := testDB(t)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeClerk{db: pool, key: key, users: map[string]string{"user_ana": "ana@example.com", "user_ben": "ben@example.com"}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	secret := "sk_test_" + t.Name() // the SDK caches signing keys per secret
	cfg := &clerk.ClientConfig{BackendConfig: clerk.BackendConfig{Key: &secret, URL: &srv.URL}}
	return routes(pool, cfg, testOrigin), f
}

func (f *fakeClerk) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/jwks" {
		json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]string{
			"kty": "RSA", "use": "sig", "alg": "RS256", "kid": "key_1",
			"n": b64(f.key.N.Bytes()),
			"e": b64(big.NewInt(int64(f.key.E)).Bytes()),
		}}})
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	id := strings.TrimPrefix(r.URL.Path, "/users/")
	email, ok := f.users[id]
	switch {
	case !ok:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"errors":[{"code":"resource_not_found"}]}`)
	case r.Method == http.MethodDelete && f.failDelete:
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"errors":[{"code":"internal"}]}`)
	case r.Method == http.MethodDelete:
		delete(f.users, id)
		fmt.Fprintf(w, `{"id":%q,"deleted":true}`, id)
	default:
		fmt.Fprintf(w, `{"id":%q,"first_name":"Sample","last_name":"Player","primary_email_address_id":"e1",
			"email_addresses":[{"id":"e0","email_address":"old@example.com"},{"id":"e1","email_address":%q}]}`, id, email)
	}
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func signToken(t *testing.T, key *rsa.PrivateKey, sub, azp string, expires time.Time) string {
	t.Helper()
	claims, _ := json.Marshal(map[string]any{
		"sub": sub, "azp": azp, "iss": "https://clerk.example.com", "sid": "sess_1",
		"iat": time.Now().Add(-time.Hour).Unix(), "nbf": time.Now().Add(-time.Hour).Unix(), "exp": expires.Unix(),
	})
	signed := b64([]byte(`{"alg":"RS256","typ":"JWT","kid":"key_1"}`)) + "." + b64(claims)
	sum := sha256.Sum256([]byte(signed))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return signed + "." + b64(sig)
}

func (f *fakeClerk) token(t *testing.T, sub string) string {
	return signToken(t, f.key, sub, testOrigin, time.Now().Add(time.Minute))
}

func call(t *testing.T, h http.Handler, method, token, body string, wantStatus int) players.Player {
	t.Helper()
	req := httptest.NewRequest(method, "/v1/me", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("%s /v1/me = %d, want %d: %s", method, rec.Code, wantStatus, rec.Body)
	}
	var p players.Player
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func TestMeRefusesBadTokens(t *testing.T) {
	api, clerkAPI := newMeAPI(t)
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	soon := time.Now().Add(time.Minute)
	for name, token := range map[string]string{
		"none":          "",
		"not a token":   "hello",
		"wrong key":     signToken(t, otherKey, "user_ana", testOrigin, soon),
		"expired":       signToken(t, clerkAPI.key, "user_ana", testOrigin, time.Now().Add(-time.Minute)),
		"other website": signToken(t, clerkAPI.key, "user_ana", "https://evil.example.com", soon),
		"unknown user":  clerkAPI.token(t, "user_gone"),
	} {
		t.Run(name, func(t *testing.T) { call(t, api, http.MethodGet, token, "", http.StatusUnauthorized) })
	}
}

func TestMeSavesDetailsForTheCallerOnly(t *testing.T) {
	api, clerkAPI := newMeAPI(t)
	ana, ben := clerkAPI.token(t, "user_ana"), clerkAPI.token(t, "user_ben")

	if got, want := call(t, api, http.MethodGet, ana, "", 200), (players.Player{Name: "Sample Player", Email: "ana@example.com"}); got != want {
		t.Errorf("first visit = %+v, want %+v", got, want)
	}
	call(t, api, http.MethodPut, ana, `{"name":" Ana  Cruz ","mobileNumber":"0917 123 4567"}`, 200)

	// A changed sign-in email follows through, and the saved name stays.
	clerkAPI.users["user_ana"] = "ana.cruz@example.com"
	if got, want := call(t, api, http.MethodGet, ana, "", 200), (players.Player{Name: "Ana Cruz", Email: "ana.cruz@example.com", MobileNumber: "+639171234567"}); got != want {
		t.Errorf("after saving = %+v, want %+v", got, want)
	}
	if got := call(t, api, http.MethodGet, ben, "", 200); got.MobileNumber != "" || got.Email != "ben@example.com" {
		t.Errorf("another player sees %+v", got)
	}
	for _, body := range []string{``, `{"name":"","mobileNumber":"09171234567"}`, `{"name":"Ana","mobileNumber":"123"}`} {
		call(t, api, http.MethodPut, ana, body, http.StatusBadRequest)
	}
}

func TestDeleteMe(t *testing.T) {
	api, clerkAPI := newMeAPI(t)
	ana := clerkAPI.token(t, "user_ana")
	call(t, api, http.MethodPut, ana, `{"name":"Ana Cruz","mobileNumber":"09171234567"}`, 200)

	// When Clerk fails, nothing is lost and the player can try again.
	clerkAPI.failDelete = true
	call(t, api, http.MethodDelete, ana, "", http.StatusInternalServerError)
	if got := call(t, api, http.MethodGet, ana, "", 200); got.Name != "Ana Cruz" {
		t.Errorf("after a failed delete = %+v", got)
	}

	clerkAPI.failDelete = false
	call(t, api, http.MethodDelete, ana, "", http.StatusNoContent)
	// The token has not expired yet, but the account must not come back.
	call(t, api, http.MethodGet, ana, "", http.StatusUnauthorized)
}

func TestMeIsOffWithoutClerk(t *testing.T) {
	call(t, newAPI(t), http.MethodGet, "", "", http.StatusServiceUnavailable)
}
