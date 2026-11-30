package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func tangkapLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	lama := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(lama) })
	return &buf
}

func TestRecover_PanicMenjadi500(t *testing.T) {
	buf := tangkapLog(t)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("kesalahan uji")
	})

	rec := httptest.NewRecorder()
	Recover(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/produk", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, ingin 500", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, ingin application/json", got)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "terjadi kesalahan pada server") {
		t.Errorf("body = %q, ingin pesan umum", body)
	}
	if strings.Contains(body, "kesalahan uji") {
		t.Errorf("body membocorkan isi panic: %q", body)
	}

	log := buf.String()
	for _, s := range []string{"panic pada handler", "kesalahan uji", "/produk"} {
		if !strings.Contains(log, s) {
			t.Errorf("log tidak memuat %q: %s", s, log)
		}
	}
}

func TestRecover_TanpaPanicTidakMengubahRespons(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})

	rec := httptest.NewRecorder()
	Recover(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusTeapot {
		t.Errorf("status = %d, ingin %d", rec.Code, http.StatusTeapot)
	}
}

func TestRecover_ErrAbortHandlerDilemparUlang(t *testing.T) {
	tangkapLog(t)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	})

	defer func() {
		if got := recover(); got != http.ErrAbortHandler {
			t.Errorf("recover = %v, ingin http.ErrAbortHandler", got)
		}
	}()
	Recover(next).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	t.Error("seharusnya panic dilempar ulang")
}
