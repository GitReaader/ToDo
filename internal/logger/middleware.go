package logger

import (
	"log/slog"
	"net/http"
)

type statusWriter struct {
	code int
	http.ResponseWriter
}

func (sw *statusWriter) WriteHeader(statusCode int) {
	sw.code = statusCode
	sw.ResponseWriter.WriteHeader(sw.code)
}

func Logging(next http.Handler, lg *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lg.Info("new http request", "method", r.Method, "url", r.URL)
		sw := &statusWriter{
			ResponseWriter: w,
			code:           http.StatusOK,
		}
		next.ServeHTTP(sw, r)
		lg.Info("response", "status", sw.code)
	})
}
