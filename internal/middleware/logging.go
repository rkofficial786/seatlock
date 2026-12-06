package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		s := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		ctx := r.Context()

		reqID := RequestIDFrom(ctx)

		start := time.Now()

		next.ServeHTTP(s, r)

		durationMs := float64(time.Since(start).Microseconds()) / 1000

		level := slog.LevelInfo

		if s.status >= 500 {
			level = slog.LevelError
		} else if s.status >= 400 {
			level = slog.LevelWarn
		}

		slog.Log(
			ctx,
			level,
			"request",
			"duration_ms", durationMs,
			"status", s.status,
			"request_id", reqID,
			"method", r.Method,
			"path", r.URL.Path,
		)

	})
}
