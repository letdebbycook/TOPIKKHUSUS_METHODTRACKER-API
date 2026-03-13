package tracker

import (
	"log"
	"net/http"
	"time"

	"github.com/method-tracker-api/internal/middleware"
	"github.com/method-tracker-api/internal/models"
	"github.com/method-tracker-api/internal/repository"
)

// statusRecorder wraps http.ResponseWriter to capture the status code.
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func newStatusRecorder(w http.ResponseWriter) *statusRecorder {
	return &statusRecorder{
		ResponseWriter: w,
		statusCode:     http.StatusOK, // default if WriteHeader is never called
	}
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.statusCode = code
	sr.ResponseWriter.WriteHeader(code)
}

// Middleware returns an HTTP middleware that records every request's
// endpoint, method, status code, execution time, timestamp, and request ID
// into Redis via the TrackingRepository.
func Middleware(repo repository.TrackingRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := newStatusRecorder(w)

			next.ServeHTTP(rec, r)

			duration := time.Since(start).Milliseconds()
			requestID := middleware.GetRequestID(r.Context())

			entry := &models.TrackingEntry{
				Endpoint:   r.URL.Path,
				Method:     r.Method,
				StatusCode: rec.statusCode,
				DurationMs: duration,
				Timestamp:  time.Now().UTC(),
				RequestID:  requestID,
			}

			// Store asynchronously to avoid blocking the response.
			go func() {
				if err := repo.Store(r.Context(), entry); err != nil {
					log.Printf("[tracker] failed to store tracking entry: %v", err)
				}
			}()
		})
	}
}
