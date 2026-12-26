// Package metrics exposes request and application metrics for Prometheus.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTPRequestsTotal counts HTTP requests by method, path, and status.
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// HTTPRequestDuration records HTTP request latency by method and path.
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// SpotifyAPIRequestsTotal counts Spotify API requests by endpoint and status.
	SpotifyAPIRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "spotify_api_requests_total",
			Help: "Total number of Spotify API requests",
		},
		[]string{"endpoint", "status"},
	)

	// SpotifyAPIRequestDuration records Spotify API request latency by endpoint.
	SpotifyAPIRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "spotify_api_request_duration_seconds",
			Help:    "Spotify API request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"endpoint"},
	)

	// ShareRedirectsTotal counts share redirects by platform and content type.
	ShareRedirectsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "share_redirects_total",
			Help: "Total number of share redirects by platform and content type",
		},
		[]string{"platform", "content_type"},
	)

	// OAuthCallbacksTotal counts OAuth callbacks by platform and status.
	OAuthCallbacksTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "oauth_callbacks_total",
			Help: "Total number of OAuth callbacks",
		},
		[]string{"platform", "status"},
	)
)
