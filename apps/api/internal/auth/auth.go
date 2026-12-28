// Package auth checks who is calling. Clerk signs people in on the website, and
// private endpoints accept the session token it issues.
package auth

import (
	"context"
	"net/http"

	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
	"github.com/clerk/clerk-sdk-go/v2/jwks"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/web"
)

// Require lets a request through only with a valid session token. The SDK checks
// the signature, expiry and issuer, and that the token was issued to webOrigin.
func Require(config *clerk.ClientConfig, webOrigin string) func(http.HandlerFunc) http.Handler {
	verify := clerkhttp.WithHeaderAuthorization(
		clerkhttp.JWKSClient(jwks.NewClient(config)),
		clerkhttp.AuthorizedPartyMatches(webOrigin),
		clerkhttp.AuthorizationFailureHandler(http.HandlerFunc(Unauthorized)),
	)
	return func(next http.HandlerFunc) http.Handler {
		// The SDK also calls this handler when there is no token at all.
		return verify(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if UserID(r.Context()) == "" {
				Unauthorized(w, r)
				return
			}
			next(w, r)
		}))
	}
}

// UserID is the Clerk ID of the signed-in caller, or "" when there is none.
func UserID(ctx context.Context) string {
	claims, ok := clerk.SessionClaimsFromContext(ctx)
	if !ok || claims == nil {
		return ""
	}
	return claims.Subject
}

func Unauthorized(w http.ResponseWriter, _ *http.Request) {
	web.Error(w, http.StatusUnauthorized, "not_signed_in", "Sign in to continue.")
}
