package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
)

// Recovery is middleware that catches panics, logs the stack trace, and returns
// a 500 Internal Server Error instead of crashing the server.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				requestID := GetRequestID(r.Context())
				log.Printf("[%s] PANIC: %v\n%s", requestID, err, debug.Stack())

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"success":false,"error":{"message":"internal server error"}}`))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
