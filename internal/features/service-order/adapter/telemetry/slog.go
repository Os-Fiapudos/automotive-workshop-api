package telemetry

import (
	"context"
	"log/slog"

	"automotive-workshop-api/internal/features/service-order/usecase"
)

// Event names — the contract with the dashboards and alert conditions
// (specs/observability/design.md §5). Renaming one breaks a NRQL query.
const (
	EventOrderCreated      = "service_order.created"
	EventStatusChanged     = "service_order.status_changed"
	EventIntegrationFailed = "integration.failure"
	EventProcessingFailed  = "service_order.processing_failure"
)

// SlogSignals implements usecase.Signals with log/slog.
type SlogSignals struct {
	logger *slog.Logger
}

var _ usecase.Signals = (*SlogSignals)(nil)

// NewSlogSignals builds the adapter; a nil logger means slog.Default().
func NewSlogSignals(logger *slog.Logger) *SlogSignals {
	return &SlogSignals{logger: logger}
}

func (signals *SlogSignals) log() *slog.Logger {
	if signals.logger == nil {
		return slog.Default()
	}
	return signals.logger
}

func (signals *SlogSignals) OrderCreated(ctx context.Context, signal usecase.OrderCreatedSignal) {
	signals.log().InfoContext(ctx, "service order created",
		"event", EventOrderCreated,
		"order_code", signal.OrderCode,
		"status", string(signal.Status),
	)
}

func (signals *SlogSignals) StatusChanged(ctx context.Context, signal usecase.StatusChangedSignal) {
	attrs := []any{
		"event", EventStatusChanged,
		"order_code", signal.OrderCode,
		"from_status", string(signal.From),
		"to_status", string(signal.To),
	}
	if signal.SecondsInPrevious != nil {
		attrs = append(attrs, "seconds_in_previous_status", *signal.SecondsInPrevious)
	}
	signals.log().InfoContext(ctx, "service order status changed", attrs...)
}

func (signals *SlogSignals) IntegrationFailed(ctx context.Context, signal usecase.IntegrationFailureSignal) {
	attrs := []any{
		"event", EventIntegrationFailed,
		"integration", signal.Integration,
		"reason", signal.Reason,
	}
	if signal.Status != 0 {
		attrs = append(attrs, "status", signal.Status)
	}
	if signal.OrderCode != 0 {
		attrs = append(attrs, "order_code", signal.OrderCode)
	}
	signals.log().WarnContext(ctx, "integration failure", attrs...)
}

func (signals *SlogSignals) ProcessingFailed(ctx context.Context, signal usecase.ProcessingFailureSignal) {
	level := slog.LevelWarn
	if signal.Status >= 500 {
		level = slog.LevelError
	}
	signals.log().Log(ctx, level, "service order processing failure",
		"event", EventProcessingFailed,
		"route", signal.Route,
		"status", signal.Status,
		"code", signal.Code,
	)
}
