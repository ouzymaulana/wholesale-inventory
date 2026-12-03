package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"github.com/ouzymaulana/wholesale-inventory/backend/internal/platform"
)

// Handler holds what the auth endpoints need.
type Handler struct {
	Repo         *Repository
	Mailer       platform.Mailer
	AppURL       string // frontend address, used to build email links
	SecureCookie bool

	// LoginLimiter caps login attempts; EmailLimiter caps endpoints that send email.
	// Both count per client IP and per email address.
	LoginLimiter   *platform.RateLimiter
	EmailLimiter   *platform.RateLimiter
	TrustedProxies []string // addresses allowed to set X-Forwarded-For (our Next.js server)
}

// limited records a hit for every key and answers 429 when any key is over
// its limit. It returns true when the request must stop.
func (h *Handler) limited(w http.ResponseWriter, l *platform.RateLimiter, keys ...string) bool {
	for _, key := range keys {
		if ok, retryAfter := l.Allow(key); !ok {
			platform.TooManyRequests(w, retryAfter)
			return true
		}
	}
	return false
}

// Routes registers the auth endpoints on mux.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/me", RequireLogin(h.Repo, http.HandlerFunc(h.Me)))
	mux.HandleFunc("POST /api/register", h.Register)
	mux.HandleFunc("POST /api/login", h.Login)
	mux.HandleFunc("POST /api/logout", h.Logout)
	mux.HandleFunc("POST /api/verify-email", h.VerifyEmail)
	mux.HandleFunc("POST /api/verify-email/resend", h.ResendVerification)
	mux.HandleFunc("POST /api/forgot-password", h.ForgotPassword)
	mux.HandleFunc("POST /api/reset-password", h.ResetPassword)
}

// Logout ends the current session: POST /api/logout.
// It always answers 204, even without a valid session, so pressing
// "logout" twice or with an expired session never shows an error.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := h.Repo.DeleteSession(r.Context(), platform.HashToken(c.Value)); err != nil {
			platform.ServerError(w, r, err)
			return
		}
	}
	clearSessionCookie(w, h.SecureCookie)
	w.WriteHeader(http.StatusNoContent)
}

// Me returns the logged-in user. The frontend calls it to know who is
// logged in and which menu to show.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	platform.WriteJSON(w, http.StatusOK, FromContext(r.Context()))
}

// Register signs up a new store owner: POST /api/register.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	// 1. Read: json tags must match the field names the frontend sends.
	var in struct {
		OwnerName string `json:"owner_name"`
		StoreName string `json:"store_name"`
		Email     string `json:"email"`
		Password  string `json:"password"`
	}
	if err := platform.ReadJSON(w, r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "format data salah")
		return
	}

	// 2. Validate: every violation answers 400 and returns.
	in.OwnerName = strings.TrimSpace(in.OwnerName)
	in.StoreName = strings.TrimSpace(in.StoreName)
	if in.OwnerName == "" || in.StoreName == "" {
		platform.WriteError(w, http.StatusBadRequest, "nama pemilik dan nama toko wajib diisi")
		return
	}

	if utf8.RuneCountInString(in.OwnerName) > 100 || utf8.RuneCountInString(in.StoreName) > 100 {
		platform.WriteError(w, http.StatusBadRequest, "nama pemilik dan nama toko maksimal 100 karakter")
		return
	}

	addr, err := mail.ParseAddress(in.Email)
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "format email tidak valid")
		return
	}
	email := strings.ToLower(addr.Address)
	ip := platform.ClientIP(r, h.TrustedProxies)
	if h.limited(w, h.EmailLimiter, "mail:ip:"+ip, "mail:email:"+email) {
		return
	}
	if len(in.Password) < 8 || len(in.Password) > 72 {
		platform.WriteError(w, http.StatusBadRequest, "password harus antara 8-72 karakter")
		return
	}

	// 3. Process: hash the password, then save.
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		platform.ServerError(w, r, err)
		return
	}
	id, err := h.Repo.Register(r.Context(), in.StoreName, in.OwnerName, email, string(hash))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		platform.WriteError(w, http.StatusConflict, "email sudah terdaftar")
		return
	}
	if err != nil {
		platform.ServerError(w, r, err)
		return
	}

	// 4. Send the verification email. The account already exists, so a mail
	// failure is logged instead of failing the sign-up.
	if err := h.sendVerificationEmail(r.Context(), id, in.OwnerName, email); err != nil {
		slog.Error("send verification email", "user_id", id, "err", err)
	}

	// 5. Reply: 201 Created with the new user id.
	platform.WriteJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

const verifyEmailTTL = 24 * time.Hour
const resetPasswordTTL = 1 * time.Hour

// dummyHash is compared against when the email is unknown, so a login for an
// unknown email takes as long as one with a wrong password (no timing leak).
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-dummy-password"), bcrypt.DefaultCost)

// sendVerificationEmail creates a one-time token and emails a link to the
// frontend page that will send the token back to POST /api/verify-email.
func (h *Handler) sendVerificationEmail(ctx context.Context, userID int64, name, email string) error {
	token, err := h.Repo.CreateEmailToken(ctx, userID, "verify_email", verifyEmailTTL)
	if err != nil {
		return err
	}
	link := h.AppURL + "/verify-email?token=" + url.QueryEscape(token)
	body := "Halo " + name + ",\n\n" +
		"Terima kasih sudah mendaftar. Klik link berikut untuk mengonfirmasi email Anda:\n\n" +
		link + "\n\n" +
		"Link ini berlaku 24 jam. Abaikan email ini jika Anda tidak merasa mendaftar.\n"
	return h.Mailer.Send(email, "Konfirmasi email Anda", body)
}

// VerifyEmail confirms an email address with the token from the link:
// POST /api/verify-email {"token": "..."}.
//
// It is a POST, not a GET on the link itself, because email scanners and
// link previews open links automatically; a GET would use up the token.
func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if err := platform.ReadJSON(w, r, &in); err != nil || in.Token == "" {
		platform.WriteError(w, http.StatusBadRequest, "format data salah")
		return
	}
	err := h.Repo.VerifyEmail(r.Context(), platform.HashToken(in.Token))
	if errors.Is(err, pgx.ErrNoRows) {
		platform.WriteError(w, http.StatusBadRequest, "link tidak valid atau sudah kedaluwarsa")
		return
	}
	if err != nil {
		platform.ServerError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Login checks email and password, then starts a session: POST /api/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	// 1. Read.
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := platform.ReadJSON(w, r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "format data salah")
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))

	// Limit guesses before doing any expensive work (database, bcrypt).
	ip := platform.ClientIP(r, h.TrustedProxies)
	if h.limited(w, h.LoginLimiter, "login:ip:"+ip, "login:email:"+email) {
		return
	}

	// 2. Find the user. Unknown email and inactive user get the same answer as a wrong password.
	id, passwordHash, active, emailVerified, err := h.Repo.UserByEmail(r.Context(), email)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !active) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(in.Password))
		platform.WriteError(w, http.StatusUnauthorized, "email atau password salah")
		return
	}
	if err != nil {
		platform.ServerError(w, r, err)
		return
	}

	// 3. Check the password. CompareHashAndPassword returns nil only when it matches.
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(in.Password)); err != nil {
		platform.WriteError(w, http.StatusUnauthorized, "email atau password salah")
		return
	}

	if !emailVerified {
		platform.WriteError(w, http.StatusForbidden, "konfirmasi email Anda dulu, cek email Anda")
		return
	}

	// 4. Create the session.
	token, expires, err := h.Repo.CreateSession(r.Context(), id)
	if err != nil {
		platform.ServerError(w, r, err)
		return
	}

	// 5. Send the cookie, then reply.
	setSessionCookie(w, token, expires, h.SecureCookie)
	platform.WriteJSON(w, http.StatusOK, map[string]int64{"id": id})
}

// ResendVerification emails a new verification link:
// POST /api/verify-email/resend {"email": "..."}.
// It always answers 204, so nobody can use it to find out which emails have an account.
func (h *Handler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := platform.ReadJSON(w, r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "format data salah")
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	ip := platform.ClientIP(r, h.TrustedProxies)
	if h.limited(w, h.EmailLimiter, "mail:ip:"+ip, "mail:email:"+email) {
		return
	}

	// 2. Find the user.
	id, name, active, emailVerified, err := h.Repo.UserForEmailLink(r.Context(), email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		platform.ServerError(w, r, err)
		return
	}

	// 3. Send only when it makes sense: user found, active, and not verified yet.
	if err == nil && active && !emailVerified {
		if err := h.sendVerificationEmail(r.Context(), id, name, email); err != nil {
			slog.Error("resend verification email", "user_id", id, "err", err)
		}
	}

	// 4. Same answer in every case.
	w.WriteHeader(http.StatusNoContent)
}

// sendPasswordResetEmail creates a one-time token and emails a link to the
// frontend page that will send the token and a new password to POST /api/reset-password.
func (h *Handler) sendPasswordResetEmail(ctx context.Context, userID int64, name, email string) error {
	token, err := h.Repo.CreateEmailToken(ctx, userID, "reset_password", resetPasswordTTL)
	if err != nil {
		return err
	}
	link := h.AppURL + "/reset-password?token=" + url.QueryEscape(token)
	body := "Halo " + name + ",\n\n" +
		"Klik link berikut untuk mengatur ulang password Anda:\n\n" +
		link + "\n\n" +
		"Link ini berlaku 1 jam. Abaikan email ini jika Anda tidak merasa meminta pengaturan ulang password.\n"
	return h.Mailer.Send(email, "Atur ulang password Anda", body)
}

// ForgotPassword emails a password reset link:
// POST /api/forgot-password {"email": "..."}.
// It always answers 204, so nobody can use it to find out which emails have an account.
func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := platform.ReadJSON(w, r, &in); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "format data salah")
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	ip := platform.ClientIP(r, h.TrustedProxies)
	if h.limited(w, h.EmailLimiter, "mail:ip:"+ip, "mail:email:"+email) {
		return
	}

	// 2. Find the user.
	id, name, active, emailVerified, err := h.Repo.UserForEmailLink(r.Context(), email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		platform.ServerError(w, r, err)
		return
	}

	// 3. Send only to an active user whose email is verified:
	// a reset link must only go to an address proven to be theirs.
	if err == nil && active && emailVerified {
		if err := h.sendPasswordResetEmail(r.Context(), id, name, email); err != nil {
			slog.Error("send password reset email", "user_id", id, "err", err)
		}
	}

	// 4. Same answer in every case.
	w.WriteHeader(http.StatusNoContent)
}

// ResetPassword sets a new password with the token from the reset email:
// POST /api/reset-password {"token": "...", "password": "..."}.
func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	// 1. Read.
	var in struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := platform.ReadJSON(w, r, &in); err != nil || in.Token == "" {
		platform.WriteError(w, http.StatusBadRequest, "format data salah")
		return
	}

	// 2. Validate the new password (same rule as Register).
	if len(in.Password) < 8 || len(in.Password) > 72 {
		platform.WriteError(w, http.StatusBadRequest, "password harus antara 8-72 karakter")
		return
	}

	// 3. Hash it (same as Register).
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		platform.ServerError(w, r, err)
		return
	}

	// 4. Use the token and save the new password.
	err = h.Repo.ResetPassword(r.Context(), platform.HashToken(in.Token), string(hash))
	if errors.Is(err, pgx.ErrNoRows) {
		platform.WriteError(w, http.StatusBadRequest, "link tidak valid atau sudah kedaluwarsa")
		return
	}
	if err != nil {
		platform.ServerError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
