package auth

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"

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
}

// Routes registers the auth endpoints on mux.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /api/me", RequireLogin(h.Repo, http.HandlerFunc(h.Me)))
	mux.HandleFunc("POST /api/register", h.Register)
	mux.HandleFunc("POST /api/login", h.Login)
	mux.HandleFunc("POST /api/logout", h.Logout)
}

// Logout ends the current session: POST /api/logout.
// It always answers 204, even without a valid session, so pressing
// "logout" twice or with an expired session never shows an error.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := h.Repo.DeleteSession(r.Context(), platform.HashToken(c.Value)); err != nil {
			platform.WriteError(w, http.StatusInternalServerError, "terjadi kesalahan")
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
	addr, err := mail.ParseAddress(in.Email)
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "format email tidak valid")
		return
	}
	email := strings.ToLower(addr.Address)
	if len(in.Password) < 8 || len(in.Password) > 72 {
		platform.WriteError(w, http.StatusBadRequest, "password harus antara 8-72 karakter")
		return
	}

	// 3. Process: hash the password, then save.
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "terjadi kesalahan")
		return
	}
	id, err := h.Repo.Register(r.Context(), in.StoreName, in.OwnerName, email, string(hash))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		platform.WriteError(w, http.StatusConflict, "email sudah terdaftar")
		return
	}
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "terjadi kesalahan")
		return
	}

	// 4. Reply: 201 Created with the new user id.
	platform.WriteJSON(w, http.StatusCreated, map[string]int64{"id": id})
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

	// 2. Find the user. Unknown email and inactive user get the same answer as a wrong password.
	id, passwordHash, active, err := h.Repo.UserByEmail(r.Context(), email)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !active) {
		platform.WriteError(w, http.StatusUnauthorized, "email atau password salah")
		return
	}
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "terjadi kesalahan")
		return
	}

	// 3. Check the password. CompareHashAndPassword returns nil only when it matches.
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(in.Password)); err != nil {
		platform.WriteError(w, http.StatusUnauthorized, "email atau password salah")
		return
	}

	// 4. Create the session.
	token, expires, err := h.Repo.CreateSession(r.Context(), id)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "terjadi kesalahan")
		return
	}

	// 5. Send the cookie, then reply.
	setSessionCookie(w, token, expires, h.SecureCookie)
	platform.WriteJSON(w, http.StatusOK, map[string]int64{"id": id})
}
