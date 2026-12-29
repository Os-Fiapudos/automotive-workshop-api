package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"automotive-workshop-api/internal/features/service-order/domain"
)

// Unit tests for specs/observability/ (AC6–AC9) and the customer-scoped use
// cases of specs/cpf-authentication/ (BR12, BR13).

type recordingSignals struct {
	created     []OrderCreatedSignal
	changed     []StatusChangedSignal
	integration []IntegrationFailureSignal
	processing  []ProcessingFailureSignal
}

func (r *recordingSignals) OrderCreated(_ context.Context, s OrderCreatedSignal) {
	r.created = append(r.created, s)
}
func (r *recordingSignals) StatusChanged(_ context.Context, s StatusChangedSignal) {
	r.changed = append(r.changed, s)
}
func (r *recordingSignals) IntegrationFailed(_ context.Context, s IntegrationFailureSignal) {
	r.integration = append(r.integration, s)
}
func (r *recordingSignals) ProcessingFailed(_ context.Context, s ProcessingFailureSignal) {
	r.processing = append(r.processing, s)
}

// fakeTimeline answers StatusEnteredAt from a fixed time, or fails.
type fakeTimeline struct {
	entered time.Time
	err     error
}

func (f fakeTimeline) StatusEnteredAt(context.Context, uuid.UUID, domain.Status) (time.Time, error) {
	return f.entered, f.err
}

func newSignalingServices(repo *fakeRepository, signals Signals, timeline StatusTimeline) *testServices {
	services := newTestService(repo)
	services.Opening.WithSignals(signals)
	services.Lifecycle.WithSignals(signals, timeline)
	services.Quotes.WithSignals(signals, timeline)
	return services
}

func TestOpeningEmitsOrderCreated(t *testing.T) {
	repo := newFakeRepository()
	signals := &recordingSignals{}
	services := newSignalingServices(repo, signals, nil)
	customerID, vehicleID := seedActiveCustomerAndVehicle(repo)

	result, err := services.Create(context.Background(), CreateInput{CustomerID: customerID.String(), VehicleID: vehicleID.String()})
	require.NoError(t, err)

	require.Len(t, signals.created, 1)
	assert.Equal(t, result.Order.Code, signals.created[0].OrderCode)
	assert.Equal(t, domain.StatusReceived, signals.created[0].Status)
}

func TestOpeningFailureEmitsNothing(t *testing.T) {
	repo := newFakeRepository()
	signals := &recordingSignals{}
	services := newSignalingServices(repo, signals, nil)

	_, err := services.Create(context.Background(), CreateInput{CustomerID: uuid.NewString(), VehicleID: uuid.NewString()})
	require.Error(t, err)
	assert.Empty(t, signals.created)
}

// AC7: every status transition emits one StatusChanged with the time spent in
// the previous status.
func TestStatusTransitionsEmitStatusChanged(t *testing.T) {
	repo := newFakeRepository()
	signals := &recordingSignals{}
	services := newSignalingServices(repo, signals, fakeTimeline{entered: time.Now().Add(-90 * time.Second)})
	order := seedOrder(repo, domain.StatusReceived)

	_, err := services.StartDiagnosis(context.Background(), order.ID)
	require.NoError(t, err)
	composeQuoteForOrder(t, services, repo, order)
	_, err = services.SendQuote(context.Background(), order.ID)
	require.NoError(t, err)
	_, _, err = services.DecideQuoteForCustomer(context.Background(), order.CustomerID, order.ID, domain.QuoteStatusApproved)
	require.NoError(t, err)

	want := []struct{ from, to domain.Status }{
		{domain.StatusReceived, domain.StatusInDiagnosis},
		{domain.StatusInDiagnosis, domain.StatusAwaitingApproval},
		{domain.StatusAwaitingApproval, domain.StatusInProgress},
	}
	require.Len(t, signals.changed, len(want))
	for i, transition := range want {
		got := signals.changed[i]
		assert.Equal(t, order.Code, got.OrderCode)
		assert.Equal(t, transition.from, got.From)
		assert.Equal(t, transition.to, got.To)
		require.NotNil(t, got.SecondsInPrevious)
		assert.InDelta(t, 90, *got.SecondsInPrevious, 5)
	}
}

// AC8: an unknown entry time leaves the duration absent; a failing timeline
// never fails the transition (BR12).
func TestStatusChangedWithoutTimelineData(t *testing.T) {
	for name, timeline := range map[string]StatusTimeline{
		"no timeline":     nil,
		"timeline errors": fakeTimeline{err: errors.New("db down")},
		"no history row":  fakeTimeline{},
	} {
		t.Run(name, func(t *testing.T) {
			repo := newFakeRepository()
			signals := &recordingSignals{}
			services := newSignalingServices(repo, signals, timeline)
			order := seedOrder(repo, domain.StatusReceived)

			_, err := services.StartDiagnosis(context.Background(), order.ID)
			require.NoError(t, err)
			require.Len(t, signals.changed, 1)
			assert.Nil(t, signals.changed[0].SecondsInPrevious)
		})
	}
}

// A clock skew never yields a negative duration.
func TestStatusChangedClampsNegativeDuration(t *testing.T) {
	repo := newFakeRepository()
	signals := &recordingSignals{}
	services := newSignalingServices(repo, signals, fakeTimeline{entered: time.Now().Add(time.Hour)})
	order := seedOrder(repo, domain.StatusReceived)

	_, err := services.StartDiagnosis(context.Background(), order.ID)
	require.NoError(t, err)
	require.NotNil(t, signals.changed[0].SecondsInPrevious)
	assert.Zero(t, *signals.changed[0].SecondsInPrevious)
}

// AC9: a refused transition emits nothing.
func TestRefusedTransitionEmitsNothing(t *testing.T) {
	repo := newFakeRepository()
	signals := &recordingSignals{}
	services := newSignalingServices(repo, signals, nil)
	order := seedOrder(repo, domain.StatusDelivered)

	_, err := services.StartDiagnosis(context.Background(), order.ID)
	require.Error(t, err)
	assert.Empty(t, signals.changed)
}

func TestUnconfiguredSignalsAreSafe(t *testing.T) {
	repo := newFakeRepository()
	services := newTestService(repo)
	order := seedOrder(repo, domain.StatusReceived)

	_, err := services.StartDiagnosis(context.Background(), order.ID)
	require.NoError(t, err)
}

// ---- customer-scoped use cases (specs/cpf-authentication/) ----

func TestDecideQuoteForCustomerRejectsAnotherCustomersOrder(t *testing.T) {
	repo := newFakeRepository()
	services := newTestService(repo)
	order := seedSentQuote(t, services, repo, "token")

	_, _, err := services.DecideQuoteForCustomer(context.Background(), uuid.New(), order.ID, domain.QuoteStatusApproved)
	assert.ErrorIs(t, err, domain.ErrServiceOrderNotFound)
	assert.Equal(t, domain.StatusAwaitingApproval, order.Status, "no side effect")
}

func TestDecideQuoteForCustomerRejectsInvalidDecision(t *testing.T) {
	repo := newFakeRepository()
	services := newTestService(repo)
	order := seedSentQuote(t, services, repo, "token")

	_, _, err := services.DecideQuoteForCustomer(context.Background(), order.CustomerID, order.ID, domain.QuoteStatusPending)
	assert.ErrorIs(t, err, domain.ErrInvalidQuoteDecision)
}

func TestDecideQuoteForCustomerUnknownOrder(t *testing.T) {
	repo := newFakeRepository()
	services := newTestService(repo)

	_, _, err := services.DecideQuoteForCustomer(context.Background(), uuid.New(), uuid.New(), domain.QuoteStatusRejected)
	assert.ErrorIs(t, err, domain.ErrServiceOrderNotFound)
}

func TestDecideQuoteForCustomerRejectsOwnQuote(t *testing.T) {
	repo := newFakeRepository()
	services := newTestService(repo)
	order := seedSentQuote(t, services, repo, "token")

	updated, quote, err := services.DecideQuoteForCustomer(context.Background(), order.CustomerID, order.ID, domain.QuoteStatusRejected)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusCanceled, updated.Status)
	assert.Equal(t, domain.QuoteStatusRejected, quote.Status)
}

// fakeCustomerLister records the arguments ListForCustomer forwards.
type fakeCustomerLister struct {
	customerID     uuid.UUID
	page, pageSize int
	items          []*ServiceOrderListItem
}

func (f *fakeCustomerLister) ListServiceOrdersByCustomer(_ context.Context, customerID uuid.UUID, page, pageSize int) ([]*ServiceOrderListItem, int, error) {
	f.customerID, f.page, f.pageSize = customerID, page, pageSize
	return f.items, len(f.items), nil
}

func TestListForCustomerForwardsTheCustomer(t *testing.T) {
	repo := newFakeRepository()
	lister := &fakeCustomerLister{items: []*ServiceOrderListItem{{}}}
	queries := NewQueries(repo, repo, repo, repo, repo, repo).WithCustomerOrders(lister)
	customerID := uuid.New()

	items, total, err := queries.ListForCustomer(context.Background(), customerID, 2, 5)
	require.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, 1, total)
	assert.Equal(t, customerID, lister.customerID)
	assert.Equal(t, 2, lister.page)
	assert.Equal(t, 5, lister.pageSize)
}

func TestListForCustomerUnconfiguredFails(t *testing.T) {
	repo := newFakeRepository()
	_, _, err := NewQueries(repo, repo, repo, repo, repo, repo).ListForCustomer(context.Background(), uuid.New(), 1, 10)
	assert.Error(t, err)
}

func TestGetDetailForCustomerChecksOwnership(t *testing.T) {
	repo := newFakeRepository()
	services := newTestService(repo)
	order := seedOrder(repo, domain.StatusReceived)
	repo.addCustomer(&CustomerRef{ID: order.CustomerID, Code: 1, Name: "Maria Silva", Active: true}, "")
	repo.addVehicle(&VehicleRef{ID: order.VehicleID, Code: 1, LicensePlate: "ABC1D23", CustomerID: order.CustomerID, Active: true})

	detail, err := services.GetDetailForCustomer(context.Background(), order.CustomerID, order.ID)
	require.NoError(t, err)
	assert.Equal(t, order.ID, detail.Order.ID)

	_, err = services.GetDetailForCustomer(context.Background(), uuid.New(), order.ID)
	assert.ErrorIs(t, err, domain.ErrServiceOrderNotFound)

	_, err = services.GetDetailByCodeForCustomer(context.Background(), order.CustomerID, order.Code)
	require.NoError(t, err)
	_, err = services.GetDetailByCodeForCustomer(context.Background(), uuid.New(), order.Code)
	assert.ErrorIs(t, err, domain.ErrServiceOrderNotFound)
}

// AC7 (second half): finalization and delivery emit too.
func TestFinalizeAndDeliverEmitStatusChanged(t *testing.T) {
	repo := newFakeRepository()
	signals := &recordingSignals{}
	services := newSignalingServices(repo, signals, fakeTimeline{entered: time.Now().Add(-time.Minute)})
	order := seedOrder(repo, domain.StatusInProgress)

	_, err := services.UpdateStatusExternal(context.Background(), order.ID, domain.StatusCompleted, "")
	require.NoError(t, err)
	_, err = services.UpdateStatusExternal(context.Background(), order.ID, domain.StatusDelivered, "")
	require.NoError(t, err)

	require.Len(t, signals.changed, 2)
	assert.Equal(t, domain.StatusInProgress, signals.changed[0].From)
	assert.Equal(t, domain.StatusCompleted, signals.changed[0].To)
	assert.Equal(t, domain.StatusCompleted, signals.changed[1].From)
	assert.Equal(t, domain.StatusDelivered, signals.changed[1].To)
}

// BR10: a failed Resend delivery is an integration failure.
func TestResendFailureEmitsIntegrationFailure(t *testing.T) {
	repo := newFakeRepository()
	signals := &recordingSignals{}
	services := newTestServices(repo, failingNotifier{})
	services.Quotes.WithSignals(signals, nil)
	email := "x@example.com"
	order := seedQuoteReadyOrder(t, repo, services, &email)

	_, err := services.SendQuote(context.Background(), order.ID)
	require.NoError(t, err, "a notification failure never fails the send")
	require.Len(t, signals.integration, 1)
	assert.Equal(t, IntegrationResend, signals.integration[0].Integration)
	assert.Equal(t, "send_failed", signals.integration[0].Reason)
	assert.Equal(t, order.Code, signals.integration[0].OrderCode)
}

type failingNotifier struct{}

func (failingNotifier) NotifyQuoteSent(context.Context, QuoteNotification) error {
	return errors.New("resend down")
}
