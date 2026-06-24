package rest

import (
	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/service/outgoingport"

	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// LoggerMiddleware — это middleware для структурированного логирования
func LoggerMiddleware(logger outgoingport.LoggerPort) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			traceID := r.Header.Get("X-Trace-ID")
			if traceID == "" {
				traceID = uuid.New().String()
			}

			// Логгер для бизнес-логики (use case, repository)
			coreLogger := logger.WithFields(outgoingport.Fields{
				"trace_id": traceID,
			})

			// Логгер для этого middleware
			httpLogger := coreLogger.WithFields(outgoingport.Fields{
				"http_method": r.Method,
				"http_path":   r.URL.Path,
				"remote_addr": r.RemoteAddr,
			})

			ctx := r.Context()
			ctx = contextkeys.ContextWithLogger(ctx, coreLogger)
			ctx = contextkeys.ContextWithTraceID(ctx, traceID)

			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			startTime := time.Now()

			httpLogger.Debug(ctx, "Request started", nil)

			next.ServeHTTP(ww, r.WithContext(ctx))

			duration := time.Since(startTime).Milliseconds()
			statusCode := ww.Status()
			bytesWritten := ww.BytesWritten()

			fields := outgoingport.Fields{
				"status_code": statusCode,
				"duration_ms": duration,
				"bytes_written": bytesWritten,
			}

			switch {
			case statusCode >= 500:
				httpLogger.Error(ctx, "Request failed with server error", nil, fields)
			case statusCode >= 400:
				httpLogger.Warn(ctx, "Request failed with client error", fields)
			default:
				httpLogger.Info(ctx, "Request completed successfully", fields)
			}
			
		})
	}
}
