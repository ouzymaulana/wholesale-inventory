// Package auth handles sign-up, login, sessions and role checks.
package auth

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ouzymaulana/wholesale-inventory/backend/internal/platform"
)

const (
	cookieName = "session"
	sessionTTL = 7 * 24 * time.Hour
)

// User is the logged-in user. RequireLogin attaches it to the request context.
type User struct {
	ID      int64  `json:"id"`
	StoreID int64  `json:"store_id"` // 0 for the platform admin, who belongs to no store
	Name    string `json:"name"`
	Role    string `json:"role"` // "owner", "cashier" or "admin"
	// EmailVerified lets the frontend show a "please confirm your email" banner.
	EmailVerified bool `json:"email_verified"`
}

// ctxKey is a private type, so no other package can overwrite the user in the context.
type ctxKey struct{}

// FromContext returns the logged-in user. Only call it behind RequireLogin.
func FromContext(ctx context.Context) User {
	u, _ := ctx.Value(ctxKey{}).(User)
	return u
}

// RequireLogin lets a request through only when its session cookie is valid,
// and makes the user available through FromContext.
func RequireLogin(repo *Repository, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			platform.WriteError(w, http.StatusUnauthorized, "silakan login")
			return
		}
		u, err := repo.UserBySession(r.Context(), platform.HashToken(c.Value))
		if errors.Is(err, pgx.ErrNoRows) {
			platform.WriteError(w, http.StatusUnauthorized, "sesi berakhir, silakan login lagi")
			return
		}
		if err != nil {
			platform.ServerError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	})
}

// RequireRole allows only the given roles. Put it inside RequireLogin.
func RequireRole(next http.Handler, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(roles, FromContext(r.Context()).Role) {
			platform.WriteError(w, http.StatusForbidden, "anda tidak punya akses")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// setSessionCookie sends the session token to the browser.
// HttpOnly: JavaScript cannot read it. SameSite=Lax: other sites cannot send it with their POSTs.
func setSessionCookie(w http.ResponseWriter, token string, expires time.Time, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure, // true once the app runs behind HTTPS
	})
}

// clearSessionCookie tells the browser to delete the session cookie.
// A cookie is deleted by sending it again, empty, with MaxAge -1.
func clearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
	})
}
