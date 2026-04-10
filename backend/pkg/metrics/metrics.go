package metrics

import (
	"fmt"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// HTTPRequestDuration tracks the duration of HTTP requests.
	HTTPRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "stellara",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "Duration of HTTP requests in seconds.",
			Buckets:   []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"method", "path", "status"},
	)

	// HTTPRequestsTotal counts HTTP requests.
	HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "stellara",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total number of HTTP requests.",
		},
		[]string{"method", "path", "status"},
	)

	// WebSocketActiveConnections tracks the number of active WebSocket connections.
	WebSocketActiveConnections = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: "stellara",
			Subsystem: "websocket",
			Name:      "active_connections",
			Help:      "Number of active WebSocket connections.",
		},
	)

	// KafkaMessagesProcessed counts Kafka messages processed.
	KafkaMessagesProcessed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "stellara",
			Subsystem: "kafka",
			Name:      "messages_processed_total",
			Help:      "Total number of Kafka messages processed.",
		},
		[]string{"topic", "consumer_group"},
	)

	// KafkaProcessingDuration tracks the duration of Kafka message processing.
	KafkaProcessingDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "stellara",
			Subsystem: "kafka",
			Name:      "processing_duration_seconds",
			Help:      "Duration of Kafka message processing in seconds.",
			Buckets:   []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"topic", "consumer_group"},
	)

	// PushNotificationsSent counts push notifications sent.
	PushNotificationsSent = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "stellara",
			Subsystem: "push",
			Name:      "notifications_sent_total",
			Help:      "Total number of push notifications sent.",
		},
		[]string{"platform", "status"},
	)

	// AIGenerationDuration tracks the duration of AI content generation.
	AIGenerationDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "stellara",
			Subsystem: "ai",
			Name:      "generation_duration_seconds",
			Help:      "Duration of AI content generation in seconds.",
			Buckets:   []float64{0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60},
		},
		[]string{"type", "provider"},
	)

	// CacheAccesses counts cache hits and misses.
	CacheAccesses = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "stellara",
			Subsystem: "cache",
			Name:      "accesses_total",
			Help:      "Total number of cache accesses (hit/miss).",
		},
		[]string{"key_prefix", "result"},
	)

	// ActiveUsers tracks the number of active users.
	ActiveUsers = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: "stellara",
			Name:      "active_users",
			Help:      "Number of currently active users.",
		},
	)

	// HoroscopeGenerationDuration tracks the duration of horoscope generation.
	HoroscopeGenerationDuration = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Namespace: "stellara",
			Subsystem: "horoscope",
			Name:      "generation_duration_seconds",
			Help:      "Duration of horoscope generation in seconds.",
			Buckets:   []float64{0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30},
		},
	)
)

func init() {
	prometheus.MustRegister(
		HTTPRequestDuration,
		HTTPRequestsTotal,
		WebSocketActiveConnections,
		KafkaMessagesProcessed,
		KafkaProcessingDuration,
		PushNotificationsSent,
		AIGenerationDuration,
		CacheAccesses,
		ActiveUsers,
		HoroscopeGenerationDuration,
	)
}

// Handler returns the Prometheus HTTP handler for the /metrics endpoint.
func Handler() http.Handler {
	return promhttp.Handler()
}

// RecordHTTPRequest records the duration and count of an HTTP request.
func RecordHTTPRequest(method, path string, statusCode int, duration time.Duration) {
	status := fmt.Sprintf("%d", statusCode)
	HTTPRequestDuration.WithLabelValues(method, path, status).Observe(duration.Seconds())
	HTTPRequestsTotal.WithLabelValues(method, path, status).Inc()
}

// RecordKafkaMessage records a processed Kafka message with its duration and error status.
func RecordKafkaMessage(topic, group string, duration time.Duration, err error) {
	KafkaMessagesProcessed.WithLabelValues(topic, group).Inc()
	KafkaProcessingDuration.WithLabelValues(topic, group).Observe(duration.Seconds())
}

// RecordPushSent records a push notification send attempt.
func RecordPushSent(platform string, success bool) {
	status := "success"
	if !success {
		status = "failure"
	}
	PushNotificationsSent.WithLabelValues(platform, status).Inc()
}

// RecordCacheAccess records a cache hit or miss.
func RecordCacheAccess(prefix string, hit bool) {
	result := "hit"
	if !hit {
		result = "miss"
	}
	CacheAccesses.WithLabelValues(prefix, result).Inc()
}
