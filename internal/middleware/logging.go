package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logging is middleware that logs incoming requests and their completion time.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := GetRequestID(r.Context())

		log.Printf("[%s] --> %s %s", requestID, r.Method, r.URL.Path)

		next.ServeHTTP(w, r)

		log.Printf("[%s] <-- %s %s completed in %v",
			requestID, r.Method, r.URL.Path, time.Since(start))
	})
}
