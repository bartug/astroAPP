package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/stellara/backend/pkg/metrics"
)

// statusRecorder wraps http.ResponseWriter to capture the response status code.
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func newStatusRecorder(w http.ResponseWriter) *statusRecorder {
	return &statusRecorder{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap returns the underlying ResponseWriter for compatibility with
// http.Flusher, http.Hijacker, etc.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// MetricsMiddleware returns a chi-compatible middleware that records HTTP
// request duration and request count using Prometheus metrics.
func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := newStatusRecorder(w)

		next.ServeHTTP(rec, r)

		duration := time.Since(start)

		// Prefer the chi route pattern so metric labels stay low-cardinality.
		path := r.URL.Path
		if rctx := chi.RouteContext(r.Context()); rctx != nil {
			if pattern := rctx.RoutePattern(); pattern != "" {
				path = pattern
			}
		}

		metrics.RecordHTTPRequest(r.Method, path, rec.statusCode, duration)
	})
}

// MetricsHandler returns the Prometheus scrape endpoint handler.
// Usage:  r.Handle("/metrics", middleware.MetricsHandler())
func MetricsHandler() http.Handler {
	return metrics.Handler()
}

// responseStatusString is a small helper kept unexported; the metrics package
// already handles status-to-string conversion.
func responseStatusString(code int) string {
	return fmt.Sprintf("%d", code)
}
