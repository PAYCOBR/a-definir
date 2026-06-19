package telemetry

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
)

// InitOtelProvider sets up the OpenTelemetry TracerProvider and returns a shutdown function.
// If endpoint is empty, it does not enable exporting but still registers a noop-like or basic provider.
func InitOtelProvider(ctx context.Context, endpoint string) (func(context.Context) error, error) {
	if endpoint == "" {
		// Not enabled, do nothing. Returning an empty func.
		return func(context.Context) error { return nil }, nil
	}

	exp, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpoint))
	if err != nil {
		return nil, err
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String("data-api"),
		),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(tp)

	return tp.Shutdown, nil
}

// RecordError safely records an error to the current span in the context.
// If tracing is disabled or no span exists, trace.SpanFromContext returns a No-Op span,
// preventing panics while tracking errors.
func RecordError(ctx context.Context, err error) {
	if err == nil || ctx == nil {
		return
	}
	span := trace.SpanFromContext(ctx)
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}
