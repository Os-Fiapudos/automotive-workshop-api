package observability

import (
	"context"
	"net/http"
	"os"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// TracingEnabled reports whether an OTLP endpoint is configured — the only
// switch for tracing (BR4): without one, nothing is exported and the global
// tracer provider stays the no-op default.
func TracingEnabled() bool {
	return os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" || os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") != ""
}

// SetupTracing installs the global tracer provider and the W3C propagators.
// The exporter reads the standard OTEL_EXPORTER_OTLP_* variables (endpoint,
// headers — the New Relic api-key —, protocol, timeout). environment becomes
// deployment.environment. The returned shutdown flushes pending spans and is
// safe to call when tracing is disabled.
func SetupTracing(ctx context.Context, environment string) (shutdown func(context.Context) error, enabled bool, err error) {
	noop := func(context.Context) error { return nil }
	if !TracingEnabled() {
		return noop, false, nil
	}

	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return noop, false, err
	}

	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = DefaultServiceName
	}
	attributes := []attribute.KeyValue{attribute.String("service.name", serviceName)}
	if environment != "" {
		attributes = append(attributes, attribute.String("deployment.environment", environment))
	}
	// resource.Default() adds the SDK attributes and OTEL_RESOURCE_ATTRIBUTES;
	// a schemaless resource merges with it without a schema URL conflict.
	res, err := resource.Merge(resource.Default(), resource.NewSchemaless(attributes...))
	if err != nil {
		return noop, false, err
	}

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	return provider.Shutdown, true, nil
}

// WrapHandler creates the server span of each request (extracting an
// incoming traceparent). With tracing disabled it is a cheap pass-through
// over the no-op provider.
func WrapHandler(handler http.Handler) http.Handler {
	return otelhttp.NewHandler(handler, "http.server")
}
