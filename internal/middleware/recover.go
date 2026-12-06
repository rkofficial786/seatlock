package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		defer func() {
			err := recover()

			if err != nil {
				reqID := RequestIDFrom(r.Context())

				slog.Error("panic_recovered", "request_id", reqID, "panic", err, "stack", string(debug.Stack()))

				http.Error(w, "internal server error", http.StatusInternalServerError)
			}

		}()

		next.ServeHTTP(w, r)

	})
}
