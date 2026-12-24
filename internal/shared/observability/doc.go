// Package observability holds the API's cross-cutting telemetry
// (specs/observability/, F3-10): the JSON slog logger that stamps every line
// with the request's correlation and trace ids, the HTTP middleware that
// resolves the X-Correlation-ID and logs one http.request line per request,
// the OpenTelemetry tracing setup (a no-op unless an OTLP endpoint is
// configured) and the /ready handler.
package observability
