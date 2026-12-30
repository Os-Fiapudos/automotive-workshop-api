package observability

import (
	"log/slog"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// quietPaths are the probe routes logged at DEBUG instead of INFO (BR3).
var quietPaths = map[string]bool{"/health": true, "/ready": true}

// HTTPMiddleware resolves the request's correlation id (BR2), and after the
// handler answered renames the active span to "METHOD route", sets
// http.route (BR4) and logs one http.request line (BR3). logger nil means
// slog.Default().
func HTTPMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		correlationID := resolveCorrelationID(r.Header.Get(HeaderCorrelationID))
		w.Header().Set(HeaderCorrelationID, correlationID)

		ctx := WithCorrelationID(r.Context(), correlationID)
		r = r.WithContext(ctx)
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(recorder, r)

		// ServeMux writes the matched pattern into the *http.Request it was
		// given — the same pointer as r here, since the mux is next.
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}
		span := trace.SpanFromContext(ctx)
		if span.IsRecording() {
			span.SetName(r.Method + " " + routeWithoutMethod(route))
			span.SetAttributes(attribute.String("http.route", routeWithoutMethod(route)))
		}

		level := slog.LevelInfo
		switch {
		case recorder.status >= http.StatusInternalServerError:
			level = slog.LevelError
		case quietPaths[r.URL.Path]:
			level = slog.LevelDebug
		}
		active := logger
		if active == nil {
			active = slog.Default()
		}
		active.LogAttrs(ctx, level, "http.request",
			slog.String("event", "http.request"),
			slog.String("method", r.Method),
			slog.String("route", route),
			slog.String("path", r.URL.Path),
			slog.Int("status", recorder.status),
			slog.Float64("duration_ms", float64(time.Since(started).Microseconds())/1000),
			slog.Int64("bytes", recorder.bytes),
		)
	})
}

// routeWithoutMethod turns "GET /api/v1/x/{id}" into "/api/v1/x/{id}", the
// http.route semantic convention (the method is already its own attribute).
func routeWithoutMethod(pattern string) string {
	for index := 0; index < len(pattern); index++ {
		if pattern[index] == ' ' {
			return pattern[index+1:]
		}
	}
	return pattern
}

// statusRecorder captures the status code and the bytes written.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int64
	wroteHeader bool
}

func (recorder *statusRecorder) WriteHeader(status int) {
	if !recorder.wroteHeader {
		recorder.status = status
		recorder.wroteHeader = true
	}
	recorder.ResponseWriter.WriteHeader(status)
}

func (recorder *statusRecorder) Write(payload []byte) (int, error) {
	if !recorder.wroteHeader {
		recorder.WriteHeader(http.StatusOK)
	}
	written, err := recorder.ResponseWriter.Write(payload)
	recorder.bytes += int64(written)
	return written, err
}

// Flush keeps http.Flusher working through the recorder.
func (recorder *statusRecorder) Flush() {
	if flusher, ok := recorder.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (recorder *statusRecorder) Unwrap() http.ResponseWriter {
	return recorder.ResponseWriter
}
