package platform

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// ReadJSON decodes a JSON request body into v. It rejects bodies over 1 MB,
// unknown fields and anything after the first JSON object, so a typo in a
// field name becomes an error instead of being silently ignored.
func ReadJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("body must contain a single JSON object")
	}
	return nil
}

// WriteJSON sends v as a JSON response with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status line is already sent, so an encode error cannot be reported to the client.
	_ = json.NewEncoder(w).Encode(v)
}

// ServerError logs the real error and answers 500 with a generic message.
// The client never sees err: it can reveal table names or other internals.
func ServerError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("internal error", "method", r.Method, "path", r.URL.Path, "err", err)
	WriteError(w, http.StatusInternalServerError, "terjadi kesalahan")
}

// WriteError sends the API's standard error shape: {"error": "<message>"}.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}
