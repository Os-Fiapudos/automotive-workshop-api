package observability

import (
	"context"
	"io"
	"log/slog"
	"strings"

	"go.opentelemetry.io/otel/trace"
)

// DefaultServiceName is the service attribute of every log line and the
// OpenTelemetry service.name when OTEL_SERVICE_NAME is unset.
const DefaultServiceName = "automotive-workshop-api"

// LoggerConfig configures NewLogger.
type LoggerConfig struct {
	// Service is the service attribute; empty means DefaultServiceName.
	Service string
	// Environment is the environment attribute (APP_ENV); omitted when empty.
	Environment string
	// Level is LOG_LEVEL: debug, info (default), warn or error.
	Level string
}

// ParseLevel maps LOG_LEVEL to a slog level; anything unknown is info.
func ParseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// NewLogger returns a JSON logger writing one line per record to w (BR1),
// adding correlation_id, trace_id and span_id from the record's context.
func NewLogger(w io.Writer, cfg LoggerConfig) *slog.Logger {
	service := cfg.Service
	if service == "" {
		service = DefaultServiceName
	}
	var handler slog.Handler = slog.NewJSONHandler(w, &slog.HandlerOptions{Level: ParseLevel(cfg.Level)})
	handler = contextHandler{Handler: handler}

	logger := slog.New(handler).With("service", service)
	if cfg.Environment != "" {
		logger = logger.With("environment", cfg.Environment)
	}
	return logger
}

// contextHandler enriches each record with the ids its context carries, so
// a package only has to log with the request's ctx (slog.InfoContext…).
type contextHandler struct {
	slog.Handler
}

func (handler contextHandler) Handle(ctx context.Context, record slog.Record) error {
	if ctx != nil {
		if id := CorrelationID(ctx); id != "" {
			record.AddAttrs(slog.String("correlation_id", id))
		}
		if spanContext := trace.SpanContextFromContext(ctx); spanContext.IsValid() {
			record.AddAttrs(
				slog.String("trace_id", spanContext.TraceID().String()),
				slog.String("span_id", spanContext.SpanID().String()),
			)
		}
	}
	return handler.Handler.Handle(ctx, record)
}

func (handler contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return contextHandler{Handler: handler.Handler.WithAttrs(attrs)}
}

func (handler contextHandler) WithGroup(name string) slog.Handler {
	return contextHandler{Handler: handler.Handler.WithGroup(name)}
}
