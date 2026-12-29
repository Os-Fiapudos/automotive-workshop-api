package observability

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func decodeLines(t *testing.T, buffer *bytes.Buffer) []map[string]any {
	t.Helper()
	var lines []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buffer.String()), "\n") {
		if raw == "" {
			continue
		}
		var line map[string]any
		require.NoError(t, json.Unmarshal([]byte(raw), &line), raw)
		lines = append(lines, line)
	}
	return lines
}

func newTestMux(handler http.HandlerFunc) *http.ServeMux {
	if handler == nil {
		handler = func(http.ResponseWriter, *http.Request) {}
	}
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/things/{id}", handler)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	return mux
}

// AC1 + AC3: no incoming id → a UUID in the response and in the log line,
// with the mux pattern as route.
func TestMiddlewareGeneratesCorrelationIDAndLogsRequest(t *testing.T) {
	var buffer bytes.Buffer
	logger := NewLogger(&buffer, LoggerConfig{Environment: "test"})
	var seenInHandler string
	handler := HTTPMiddleware(logger, newTestMux(func(w http.ResponseWriter, r *http.Request) {
		seenInHandler = CorrelationID(r.Context())
		_, _ = w.Write([]byte("hello"))
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/things/42", nil))

	id := recorder.Header().Get(HeaderCorrelationID)
	require.Len(t, id, 36)
	assert.Equal(t, id, seenInHandler)

	lines := decodeLines(t, &buffer)
	require.Len(t, lines, 1)
	line := lines[0]
	assert.Equal(t, "http.request", line["msg"])
	assert.Equal(t, "INFO", line["level"])
	assert.Equal(t, id, line["correlation_id"])
	assert.Equal(t, "GET /api/v1/things/{id}", line["route"])
	assert.Equal(t, "/api/v1/things/42", line["path"])
	assert.EqualValues(t, 200, line["status"])
	assert.EqualValues(t, 5, line["bytes"])
	assert.Contains(t, line, "duration_ms")
	assert.Equal(t, DefaultServiceName, line["service"])
	assert.Equal(t, "test", line["environment"])
}

// AC2: a valid id is echoed; an invalid one is replaced.
func TestMiddlewareCorrelationIDValidation(t *testing.T) {
	cases := map[string]bool{
		"abc-123":                               true,
		"Root=1-67891233-abcdef012345678912345": false, // '=' is not allowed
		"api-gw.req_id:01":                      true,
		strings.Repeat("a", 128):                true,
		strings.Repeat("a", 129):                false,
		"line\nbreak":                           false,
		"spaces here":                           false,
	}
	for incoming, kept := range cases {
		handler := HTTPMiddleware(NewLogger(&bytes.Buffer{}, LoggerConfig{}), newTestMux(func(http.ResponseWriter, *http.Request) {}))
		request := httptest.NewRequest(http.MethodGet, "/api/v1/things/1", nil)
		request.Header.Set(HeaderCorrelationID, incoming)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)

		got := recorder.Header().Get(HeaderCorrelationID)
		if kept {
			assert.Equal(t, incoming, got)
		} else {
			assert.NotEqual(t, incoming, got)
			assert.Len(t, got, 36)
		}
	}
}

func TestMiddlewareLevels(t *testing.T) {
	cases := []struct {
		path   string
		status int
		level  string
		logged bool
	}{
		{"/health", 200, "", false}, // DEBUG, below the default INFO
		{"/api/v1/things/1", 500, "ERROR", true},
		{"/api/v1/things/1", 404, "INFO", true},
		{"/nothing-here", 404, "INFO", true},
	}
	for _, tc := range cases {
		var buffer bytes.Buffer
		handler := HTTPMiddleware(NewLogger(&buffer, LoggerConfig{}), newTestMux(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
		}))
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, tc.path, nil))

		lines := decodeLines(t, &buffer)
		if !tc.logged {
			assert.Empty(t, lines, tc.path)
			continue
		}
		require.Len(t, lines, 1, tc.path)
		assert.Equal(t, tc.level, lines[0]["level"], tc.path)
	}
}

func TestDebugLevelLogsProbes(t *testing.T) {
	var buffer bytes.Buffer
	handler := HTTPMiddleware(NewLogger(&buffer, LoggerConfig{Level: "debug"}), newTestMux(nil))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))
	lines := decodeLines(t, &buffer)
	require.Len(t, lines, 1)
	assert.Equal(t, "DEBUG", lines[0]["level"])
}

func TestUnmatchedRouteIsLabelled(t *testing.T) {
	var buffer bytes.Buffer
	handler := HTTPMiddleware(NewLogger(&buffer, LoggerConfig{}), newTestMux(nil))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/nothing", nil))
	assert.Equal(t, "unmatched", decodeLines(t, &buffer)[0]["route"])
}

// Logs written by handlers with the request context inherit correlation_id.
func TestLoggerAddsCorrelationIDFromContext(t *testing.T) {
	var buffer bytes.Buffer
	logger := NewLogger(&buffer, LoggerConfig{})
	logger.InfoContext(WithCorrelationID(context.Background(), "corr-1"), "something", "k", "v")
	logger.With("a", 1).WithGroup("g").InfoContext(WithCorrelationID(context.Background(), "corr-2"), "grouped")

	lines := decodeLines(t, &buffer)
	require.Len(t, lines, 2)
	assert.Equal(t, "corr-1", lines[0]["correlation_id"])
	assert.NotContains(t, lines[0], "trace_id")
	assert.Contains(t, buffer.String(), "corr-2")
}

// BR4: with a recording span, the middleware renames it "METHOD route", sets
// http.route, and the log line carries trace_id/span_id.
func TestMiddlewareNamesSpanAndLogsTraceIDs(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	defer func() { _ = provider.Shutdown(context.Background()) }()

	var buffer bytes.Buffer
	inner := HTTPMiddleware(NewLogger(&buffer, LoggerConfig{}), newTestMux(func(http.ResponseWriter, *http.Request) {}))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, span := provider.Tracer("test").Start(r.Context(), "http.server")
		inner.ServeHTTP(w, r.WithContext(ctx))
		span.End()
	})
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/things/9", nil))

	spans := exporter.GetSpans()
	require.Len(t, spans, 1)
	assert.Equal(t, "GET /api/v1/things/{id}", spans[0].Name)
	var route string
	for _, attribute := range spans[0].Attributes {
		if attribute.Key == "http.route" {
			route = attribute.Value.AsString()
		}
	}
	assert.Equal(t, "/api/v1/things/{id}", route)

	line := decodeLines(t, &buffer)[0]
	assert.Equal(t, spans[0].SpanContext.TraceID().String(), line["trace_id"])
	assert.Equal(t, spans[0].SpanContext.SpanID().String(), line["span_id"])
}

// AC5 (no-op half): without an endpoint, tracing is disabled and harmless.
func TestSetupTracingDisabledWithoutEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")

	shutdown, enabled, err := SetupTracing(context.Background(), "test")
	require.NoError(t, err)
	assert.False(t, enabled)
	assert.NoError(t, shutdown(context.Background()))

	recorder := httptest.NewRecorder()
	WrapHandler(newTestMux(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })).
		ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/things/1", nil))
	assert.Equal(t, http.StatusTeapot, recorder.Code)
}

func TestSetupTracingEnabledWithEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:1")
	shutdown, enabled, err := SetupTracing(context.Background(), "test")
	require.NoError(t, err)
	assert.True(t, enabled)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = shutdown(ctx) // nothing to flush; an unreachable collector must not hang
}

func TestParseLevel(t *testing.T) {
	assert.Equal(t, slog.LevelDebug, ParseLevel("DEBUG"))
	assert.Equal(t, slog.LevelWarn, ParseLevel("warn"))
	assert.Equal(t, slog.LevelError, ParseLevel(" error "))
	assert.Equal(t, slog.LevelInfo, ParseLevel(""))
	assert.Equal(t, slog.LevelInfo, ParseLevel("verbose"))
}

type fakePinger struct {
	err   error
	delay time.Duration
}

func (p fakePinger) Ping(ctx context.Context) error {
	if p.delay > 0 {
		select {
		case <-time.After(p.delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return p.err
}

// AC6.
func TestReadinessHandler(t *testing.T) {
	cases := map[string]struct {
		pinger fakePinger
		status int
		body   string
	}{
		"ready":       {fakePinger{}, http.StatusOK, `{"status":"ready"}`},
		"db down":     {fakePinger{err: errors.New("connection refused")}, http.StatusServiceUnavailable, `{"status":"unavailable"}`},
		"db too slow": {fakePinger{delay: time.Second}, http.StatusServiceUnavailable, `{"status":"unavailable"}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ReadinessHandler(tc.pinger, 50*time.Millisecond).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ready", nil))
			assert.Equal(t, tc.status, recorder.Code)
			assert.JSONEq(t, tc.body, recorder.Body.String())
			assert.NotContains(t, recorder.Body.String(), "connection refused")
		})
	}
}
