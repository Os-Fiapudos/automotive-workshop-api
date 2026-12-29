package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"automotive-workshop-api/internal/features/service-order/domain"
)

// Integration names carried by IntegrationFailureSignal
// (specs/observability/ BR10, R14c).
const (
	IntegrationResend               = "resend"
	IntegrationQuoteDecisionWebhook = "quote_decision_webhook"
	IntegrationStatusUpdate         = "n8n_status_update"
)

// OrderCreatedSignal feeds the daily service order volume (R14a, BR8).
type OrderCreatedSignal struct {
	OrderCode int64
	Status    domain.Status
}

// StatusChangedSignal feeds the average time per status (R14b, BR9).
// SecondsInPrevious is nil when the entry into From could not be determined.
type StatusChangedSignal struct {
	OrderCode         int64
	From              domain.Status
	To                domain.Status
	SecondsInPrevious *float64
}

// IntegrationFailureSignal feeds the integration failures panel (R14c, BR10).
// Status is the HTTP status answered to the caller, 0 when there is none
// (the outbound Resend call).
type IntegrationFailureSignal struct {
	Integration string
	Reason      string
	Status      int
	OrderCode   int64
}

// ProcessingFailureSignal is the base of the service order processing alert
// (R13d, D10, BR11): a 409 or 5xx answered by a service order route.
type ProcessingFailureSignal struct {
	Route  string
	Status int
	Code   string
}

// Signals is the observability port (specs/observability/design.md §3),
// declared here by its consumers like every other port. Implementations must
// never block or fail the operation that emits a signal (BR12): the methods
// return nothing on purpose.
type Signals interface {
	OrderCreated(ctx context.Context, signal OrderCreatedSignal)
	StatusChanged(ctx context.Context, signal StatusChangedSignal)
	IntegrationFailed(ctx context.Context, signal IntegrationFailureSignal)
	ProcessingFailed(ctx context.Context, signal ProcessingFailureSignal)
}

// StatusTimeline tells when an order entered a status, to measure how long it
// stayed there (BR9).
type StatusTimeline interface {
	StatusEnteredAt(ctx context.Context, orderID uuid.UUID, status domain.Status) (time.Time, error)
}

// NoSignals is the Signals implementation used when none is configured.
type NoSignals struct{}

func (NoSignals) OrderCreated(context.Context, OrderCreatedSignal)            {}
func (NoSignals) StatusChanged(context.Context, StatusChangedSignal)          {}
func (NoSignals) IntegrationFailed(context.Context, IntegrationFailureSignal) {}
func (NoSignals) ProcessingFailed(context.Context, ProcessingFailureSignal)   {}

// signaling is the shared emission helper embedded by the use cases that
// change an order's status. Its zero value emits nothing.
type signaling struct {
	signals  Signals
	timeline StatusTimeline
	now      func() time.Time
}

func newSignaling(signals Signals, timeline StatusTimeline) signaling {
	if signals == nil {
		signals = NoSignals{}
	}
	return signaling{signals: signals, timeline: timeline, now: time.Now}
}

func (s signaling) emitter() Signals {
	if s.signals == nil {
		return NoSignals{}
	}
	return s.signals
}

// enteredAt returns when orderID entered status, or nil when it cannot be
// told (no timeline configured, or the lookup failed — BR12: never an error).
func (s signaling) enteredAt(ctx context.Context, orderID uuid.UUID, status domain.Status) *time.Time {
	if s.timeline == nil {
		return nil
	}
	entered, err := s.timeline.StatusEnteredAt(ctx, orderID, status)
	if err != nil || entered.IsZero() {
		return nil
	}
	return &entered
}

// statusChanged emits StatusChanged for order, which just left from (entered
// at enteredAt) for its current status.
func (s signaling) statusChanged(ctx context.Context, order *domain.ServiceOrder, from domain.Status, enteredAt *time.Time) {
	signal := StatusChangedSignal{OrderCode: order.Code, From: from, To: order.Status}
	if enteredAt != nil {
		now := time.Now
		if s.now != nil {
			now = s.now
		}
		seconds := now().Sub(*enteredAt).Seconds()
		if seconds < 0 {
			seconds = 0
		}
		signal.SecondsInPrevious = &seconds
	}
	s.emitter().StatusChanged(ctx, signal)
}
