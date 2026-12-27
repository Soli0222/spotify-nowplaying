package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
)

// PrometheusMiddleware はHTTPリクエストのメトリクスを収集するミドルウェア
func PrometheusMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			err := next(c)

			duration := time.Since(start).Seconds()
			status := responseStatus(c.Response(), err)
			method := c.Request().Method
			path := c.Path()

			if path == "" {
				path = "unmatched"
			}

			HTTPRequestsTotal.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
			HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)

			return err
		}
	}
}

func responseStatus(resp *echo.Response, err error) int {
	if err == nil || resp.Committed {
		return resp.Status
	}
	// Echo turns returned errors into responses after the middleware unwinds.
	if httpErr, ok := err.(*echo.HTTPError); ok {
		if internal, ok := httpErr.Internal.(*echo.HTTPError); ok {
			return internal.Code
		}
		return httpErr.Code
	}
	return http.StatusInternalServerError
}
