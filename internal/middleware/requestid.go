package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type contextKey string

const requestIDKey contextKey = "requestID"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		reqID := r.Header.Get("X-Request-ID")

		if !isValidID(reqID) {
			reqID = uuid.NewString()
		}

		ctx := context.WithValue(r.Context(), requestIDKey, reqID)

		r = r.WithContext(ctx)

		w.Header().Set("X-Request-ID", reqID)

		next.ServeHTTP(w, r)

	})
}

func RequestIDFrom(ctx context.Context) string {

	id, ok := ctx.Value(requestIDKey).(string)

	if !ok {
		return ""
	}

	return id
}

// isValidID reports whether an incoming request ID is safe to reuse:
// 1 to 64 characters, ASCII letters, digits or '-' only.
func isValidID(id string) bool {

	if len(id) < 1 || len(id) > 64 {
		return false
	}

	for _, c := range id {
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isLetter && !isDigit && c != '-' {
			return false
		}
	}
	return true
}
