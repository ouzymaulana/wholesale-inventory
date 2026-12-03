package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ouzymaulana/wholesale-inventory/backend/internal/platform"
)

// ponytail: tests write to the development database and clean up after themselves;
// move to a separate test database once tests start to collide.
func testRepo(t *testing.T) *Repository {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL is not set (run `make test`)")
	}
	db, err := platform.OpenDB(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return &Repository{DB: db}
}

// createTestUser inserts a store and an owner, and removes them when the test ends.
func createTestUser(t *testing.T, repo *Repository) int64 {
	t.Helper()
	ctx := context.Background()
	var storeID, userID int64
	err := repo.DB.QueryRow(ctx, `insert into stores (name) values ('Test Store') returning id`).Scan(&storeID)
	if err != nil {
		t.Fatal(err)
	}
	err = repo.DB.QueryRow(ctx, `
		insert into users (store_id, name, email, password_hash, role)
		values ($1, 'Test Owner', $2, 'x', 'owner')
		returning id`, storeID, fmt.Sprintf("test-%d@example.test", storeID)).Scan(&userID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		repo.DB.Exec(ctx, `delete from users where id = $1`, userID) // cascades to sessions
		repo.DB.Exec(ctx, `delete from stores where id = $1`, storeID)
	})
	return userID
}

func TestRequireLogin(t *testing.T) {
	repo := testRepo(t)
	h := &Handler{Repo: repo}
	mux := http.NewServeMux()
	h.Routes(mux)

	userID := createTestUser(t, repo)
	token, _, err := repo.CreateSession(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		cookie string
		want   int
	}{
		{"no cookie", "", http.StatusUnauthorized},
		{"unknown token", "not-a-real-token", http.StatusUnauthorized},
		{"valid session", token, http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
			if c.cookie != "" {
				req.AddCookie(&http.Cookie{Name: cookieName, Value: c.cookie})
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, c.want, rec.Body)
			}
		})
	}

	// An expired session must be refused too.
	repo.DB.Exec(context.Background(), `update sessions set expires_at = now() - interval '1 minute' where user_id = $1`, userID)
	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: token})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired session: status = %d, want 401", rec.Code)
	}
}

func TestLogout(t *testing.T) {
	repo := testRepo(t)
	h := &Handler{Repo: repo}
	mux := http.NewServeMux()
	h.Routes(mux)

	userID := createTestUser(t, repo)
	token, _, err := repo.CreateSession(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	send := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.AddCookie(&http.Cookie{Name: cookieName, Value: token})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	rec := send(http.MethodPost, "/api/logout")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout: status = %d, want 204", rec.Code)
	}
	if c := rec.Result().Cookies(); len(c) != 1 || c[0].MaxAge != -1 {
		t.Fatalf("logout did not tell the browser to delete the cookie: %v", c)
	}
	// The old token must be useless now, even if someone kept a copy.
	if rec := send(http.MethodGet, "/api/me"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("after logout: /api/me status = %d, want 401", rec.Code)
	}
	// Logging out again is harmless.
	if rec := send(http.MethodPost, "/api/logout"); rec.Code != http.StatusNoContent {
		t.Fatalf("second logout: status = %d, want 204", rec.Code)
	}
}

func TestVerifyEmail(t *testing.T) {
	repo := testRepo(t)
	h := &Handler{Repo: repo}
	mux := http.NewServeMux()
	h.Routes(mux)
	ctx := context.Background()
	userID := createTestUser(t, repo)

	verify := func(token string) int {
		body := strings.NewReader(`{"token":"` + token + `"}`)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/verify-email", body))
		return rec.Code
	}

	token, err := repo.CreateEmailToken(ctx, userID, "verify_email", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if code := verify(token); code != http.StatusNoContent {
		t.Fatalf("first use: status = %d, want 204", code)
	}
	var verified bool
	repo.DB.QueryRow(ctx, `select email_verified_at is not null from users where id = $1`, userID).Scan(&verified)
	if !verified {
		t.Fatal("email_verified_at was not set")
	}
	if code := verify(token); code != http.StatusBadRequest {
		t.Fatalf("second use of the same token: status = %d, want 400", code)
	}

	expired, _ := repo.CreateEmailToken(ctx, userID, "verify_email", -time.Minute)
	if code := verify(expired); code != http.StatusBadRequest {
		t.Fatalf("expired token: status = %d, want 400", code)
	}
	reset, _ := repo.CreateEmailToken(ctx, userID, "reset_password", time.Hour)
	if code := verify(reset); code != http.StatusBadRequest {
		t.Fatalf("reset_password token used to verify: status = %d, want 400", code)
	}
}

func TestRequireRole(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	h := RequireRole(ok, "owner")

	for role, want := range map[string]int{"owner": http.StatusOK, "cashier": http.StatusForbidden} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req = req.WithContext(context.WithValue(req.Context(), ctxKey{}, User{Role: role}))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s: status = %d, want %d", role, rec.Code, want)
		}
	}
}
