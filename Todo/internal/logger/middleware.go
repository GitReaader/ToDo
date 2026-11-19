package logger

import (
	"log/slog"
	"net/http"
)

func Logging(next http.Handler, lg *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lg.Info("new http request", "method", r.Method, "url", r.URL)
		next.ServeHTTP(w, r)
	})
}
