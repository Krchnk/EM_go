package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type contextKey string

const loggerKey contextKey = "logger"

// Logger injects a request-scoped slog.Logger (with request_id) into the context
// and logs a structured summary of every request on completion.
func Logger(base *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// chi's RequestID middleware sets this header; fall back to a generated one.
			reqID := middleware.GetReqID(r.Context())

			// Build a logger that carries request_id on every line emitted from handlers.
			reqLog := base.With(
				slog.String("request_id", reqID),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("remote_addr", r.RemoteAddr),
			)

			// Store in context so handlers can retrieve it via FromContext.
			ctx := context.WithValue(r.Context(), loggerKey, reqLog)

			// Wrap ResponseWriter to capture status code.
			rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			reqLog.Info("request started")

			next.ServeHTTP(rw, r.WithContext(ctx))

			reqLog.Info("request completed",
				slog.Int("status", rw.statusCode),
				slog.String("duration", time.Since(start).String()),
				slog.Int64("bytes_written", rw.bytesWritten),
			)
		})
	}
}

// FromContext returns the request-scoped logger stored by the Logger middleware.
// Falls back to the default slog logger if not found.
func FromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(loggerKey).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default()
}

// responseWriter wraps http.ResponseWriter to capture status code and bytes written.
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int64
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.bytesWritten += int64(n)
	return n, err
}
