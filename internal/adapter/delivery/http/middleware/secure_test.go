package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecureHeaders(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	SecureHeaders(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	want := [][2]string{
		{"X-Content-Type-Options", "nosniff"},
		{"Cache-Control", "no-store"},
		{"Referrer-Policy", "no-referrer"},
		{"Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'"},
	}
	for _, h := range want {
		if got := rec.Header().Get(h[0]); got != h[1] {
			t.Errorf("header %s = %q, ingin %q", h[0], got, h[1])
		}
	}
}

func TestSecureHeaders_HandlerBisaMenimpa(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=60")
	})

	rec := httptest.NewRecorder()
	SecureHeaders(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=60" {
		t.Errorf("Cache-Control = %q, ingin nilai dari handler", got)
	}
}
