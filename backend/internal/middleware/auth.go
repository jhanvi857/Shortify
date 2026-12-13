package middleware

import (
	"context"
	"net/http"

	"github.com/jhanvi857/Shortify/backend/internal/auth"
)

const SessionCookieName = "shortify_session"

type contextKey string

const userContextKey contextKey = "auth_user"

type AuthUser struct {
	ID       int
	Username string
}

// OptionalAuth attaches the authenticated user to the request context if a valid session cookie is present.
func OptionalAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(SessionCookieName)
			if err == nil && cookie.Value != "" {
				if id, username, ok := auth.VerifyToken(cookie.Value, secret); ok {
					ctx := context.WithValue(r.Context(), userContextKey, AuthUser{
						ID:       id,
						Username: username,
					})
					r = r.WithContext(ctx)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func UserFromContext(ctx context.Context) (AuthUser, bool) {
	u, ok := ctx.Value(userContextKey).(AuthUser)
	return u, ok
}
