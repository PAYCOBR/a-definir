package handler

import (
	"log/slog"
	"net/http"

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

		// Serve next with enriched context
		next.ServeHTTP(w, r.WithContext(ctx))
	})

	// 2. Wrap with Otel HTTP middleware
	return otelhttp.NewMiddleware("data-api-server")(fn)
}
