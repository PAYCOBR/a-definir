package handler

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"data-api/internal/telemetry"

	"github.com/google/uuid"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/trace"
)

type TelemetryMiddleware struct{}

func NewTelemetryMiddleware() *TelemetryMiddleware {
	return &TelemetryMiddleware{}
}

// Wrap applies Otel instrumentation and Request ID injection to the handler.
func (m *TelemetryMiddleware) Wrap(next http.Handler) http.Handler {
	// 1. Inject RequestID and Logger
	fn := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Extract or generate Request ID
		reqID := r.Header.Get("X-Request-Id")
		if reqID == "" {
			reqID = uuid.NewString()
		}

		// Inject Request ID into the response
		w.Header().Set("X-Request-Id", reqID)

		// Get default logger and enrich
		logger := slog.Default().With(slog.String("request_id", reqID))

		// If Otel tracing is active, link it to the logger
		if spanCtx := trace.SpanContextFromContext(ctx); spanCtx.IsValid() {
			logger = logger.With(slog.String("trace_id", spanCtx.TraceID().String()))
		}

		// Store logger and request ID in context
		ctx = telemetry.WithLogger(ctx, logger)
		ctx = telemetry.WithRequestID(ctx, reqID)

		// Create response recorder to capture status code
		rec := &responseRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK, // Default if WriteHeader is not called
		}

		start := time.Now()

		// Serve next with enriched context
		next.ServeHTTP(rec, r.WithContext(ctx))

		// Log access
		logger.Info("HTTP Access",
			slog.String("ip", getIP(r)),
			slog.String("method", r.Method),
			slog.String("route", r.URL.Path),
			slog.Int("status", rec.statusCode),
			slog.Duration("latency", time.Since(start)),
		)
	})

	// 2. Wrap with Otel HTTP middleware
	return otelhttp.NewMiddleware("data-api-server")(fn)
}

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rec *responseRecorder) WriteHeader(statusCode int) {
	rec.statusCode = statusCode
	rec.ResponseWriter.WriteHeader(statusCode)
}

func getIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		// X-Forwarded-For can contain multiple IPs, the first one is the client
		if i := strings.IndexByte(ip, ','); i > 0 {
			return ip[:i]
		}
		return ip
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	return r.RemoteAddr
}
