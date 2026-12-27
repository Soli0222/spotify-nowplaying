package metrics

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrometheusMiddlewareUsesBoundedRouteLabels(t *testing.T) {
	e := echo.New()
	e.Use(PrometheusMiddleware())
	e.GET("/metrics-test/:id", func(_ echo.Context) error {
		return echo.ErrNotFound
	})

	for _, path := range []string{"/missed-metrics-path-one", "/missed-metrics-path-two", "/metrics-test/missing-id"} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, http.StatusNotFound, rec.Code)
	}

	registry := prometheus.NewRegistry()
	registry.MustRegister(HTTPRequestsTotal, HTTPRequestDuration)
	t.Cleanup(func() {
		for _, path := range []string{"unmatched", "/metrics-test/:id", "/missed-metrics-path-one", "/missed-metrics-path-two", "/metrics-test/missing-id"} {
			HTTPRequestsTotal.DeleteLabelValues("GET", path, "404")
			HTTPRequestDuration.DeleteLabelValues("GET", path)
		}
	})
	families, err := registry.Gather()
	require.NoError(t, err)
	counts := map[string]float64{}
	observations := map[string]uint64{}
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			labels := map[string]string{}
			for _, label := range metric.GetLabel() {
				labels[label.GetName()] = label.GetValue()
			}
			if labels["method"] != "GET" {
				continue
			}
			switch family.GetName() {
			case "http_requests_total":
				if labels["status"] == "404" {
					counts[labels["path"]] = metric.GetCounter().GetValue()
				}
			case "http_request_duration_seconds":
				observations[labels["path"]] = metric.GetHistogram().GetSampleCount()
			}
		}
	}
	assert.Equal(t, float64(2), counts["unmatched"])
	assert.Equal(t, float64(1), counts["/metrics-test/:id"])
	assert.Equal(t, uint64(2), observations["unmatched"])
	assert.Equal(t, uint64(1), observations["/metrics-test/:id"])
	for _, path := range []string{"/missed-metrics-path-one", "/missed-metrics-path-two", "/metrics-test/missing-id"} {
		assert.NotContains(t, counts, path)
		assert.NotContains(t, observations, path)
	}
}

func TestPrometheusMiddleware(t *testing.T) {
	e := echo.New()
	e.Use(PrometheusMiddleware())

	e.GET("/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "OK", rec.Body.String())
}

func TestPrometheusMiddleware_DifferentStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		path       string
	}{
		{"OK", http.StatusOK, "/ok"},
		{"NotFound", http.StatusNotFound, "/notfound"},
		{"InternalError", http.StatusInternalServerError, "/error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.Use(PrometheusMiddleware())

			e.GET(tt.path, func(c echo.Context) error {
				return c.String(tt.statusCode, "")
			})

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			assert.Equal(t, tt.statusCode, rec.Code)
		})
	}
}

func TestHTTPRequestsTotal(t *testing.T) {
	require.NotNil(t, HTTPRequestsTotal)

	assert.NotPanics(t, func() {
		HTTPRequestsTotal.WithLabelValues("GET", "/test", "200").Inc()
	})
}

func TestHTTPRequestDuration(t *testing.T) {
	require.NotNil(t, HTTPRequestDuration)

	assert.NotPanics(t, func() {
		HTTPRequestDuration.WithLabelValues("GET", "/test").Observe(0.5)
	})
}

func TestSpotifyAPIMetrics(t *testing.T) {
	require.NotNil(t, SpotifyAPIRequestsTotal)
	require.NotNil(t, SpotifyAPIRequestDuration)

	assert.NotPanics(t, func() {
		SpotifyAPIRequestsTotal.WithLabelValues("player", "200").Inc()
		SpotifyAPIRequestDuration.WithLabelValues("player").Observe(0.1)
	})
}

func TestShareRedirectsTotal(t *testing.T) {
	require.NotNil(t, ShareRedirectsTotal)

	assert.NotPanics(t, func() {
		ShareRedirectsTotal.WithLabelValues("misskey", "track").Inc()
		ShareRedirectsTotal.WithLabelValues("twitter", "episode").Inc()
	})
}

func TestOAuthCallbacksTotal(t *testing.T) {
	require.NotNil(t, OAuthCallbacksTotal)

	assert.NotPanics(t, func() {
		OAuthCallbacksTotal.WithLabelValues("misskey", "success").Inc()
		OAuthCallbacksTotal.WithLabelValues("twitter", "error").Inc()
	})
}
