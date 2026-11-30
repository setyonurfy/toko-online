package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"toko-online/internal/adapter/delivery/http/httpx"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			if recovered == http.ErrAbortHandler {
				panic(recovered)
			}
			slog.Error("panic pada handler",
				"panic", recovered,
				"method", r.Method,
				"path", r.URL.Path,
				"ip", httpx.ClientIP(r),
				"stack", string(debug.Stack()),
			)
			httpx.WriteError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		}()
		next.ServeHTTP(w, r)
	})
}
