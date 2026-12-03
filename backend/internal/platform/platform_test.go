package platform

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadJSON(t *testing.T) {
	var v struct {
		Name string `json:"name"`
	}
	cases := map[string]bool{ // body → should succeed
		`{"name":"Store A"}`:       true,
		`{"name":"Store A","x":1}`: false, // unknown field
		`{"name":"A"}{"name":"B"}`: false, // two objects
		`not json`:                 false,
	}
	for body, wantOK := range cases {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		err := ReadJSON(httptest.NewRecorder(), req, &v)
		if (err == nil) != wantOK {
			t.Errorf("body %s: err = %v, want ok = %v", body, err, wantOK)
		}
	}
}

func TestRequireCSRFHeader(t *testing.T) {
	h := RequireCSRFHeader(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	cases := []struct {
		method, header string
		want           int
	}{
		{http.MethodGet, "", http.StatusOK},
		{http.MethodPost, "", http.StatusForbidden},
		{http.MethodPost, "fetch", http.StatusOK},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "/", nil)
		if c.header != "" {
			req.Header.Set("X-Requested-With", c.header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s with header %q: status = %d, want %d", c.method, c.header, rec.Code, c.want)
		}
	}
}

func TestHashTokenIsStable(t *testing.T) {
	token, hash := NewToken()
	if string(HashToken(token)) != string(hash) {
		t.Fatal("HashToken(token) differs from the hash NewToken returned")
	}
	if other, _ := NewToken(); other == token {
		t.Fatal("two tokens are equal")
	}
}
