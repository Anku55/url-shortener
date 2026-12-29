
package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Anku55/url-shortener/internal/requestid"
)

func LoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			sw := newStatusWriter(w)

			next.ServeHTTP(sw, r)

			duration := time.Since(start)

			requestID, hasRequestID := requestid.FromContext(r.Context())

			attrs := []slog.Attr{
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", sw.statusCode),
				slog.Duration("duration", duration),
			}

			if hasRequestID {
				attrs = append(attrs, slog.String("request_id", requestID))
			}

			switch {
			case sw.statusCode >= http.StatusInternalServerError:
				logger.LogAttrs(
					r.Context(),
					slog.LevelError,
					"HTTP request completed",
					attrs...,
				)

			case sw.statusCode >= http.StatusBadRequest:
				logger.LogAttrs(
					r.Context(),
					slog.LevelWarn,
					"HTTP request completed",
					attrs...,
				)

			default:
				logger.LogAttrs(
					r.Context(),
					slog.LevelInfo,
					"HTTP request completed",
					attrs...,
				)
			}
		})
	}
}
