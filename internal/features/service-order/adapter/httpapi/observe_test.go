package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"automotive-workshop-api/internal/features/service-order/domain"
	"automotive-workshop-api/internal/features/service-order/usecase"
	"automotive-workshop-api/internal/shared/middleware"
	"automotive-workshop-api/internal/shared/token"
)

// Unit tests for the route-level signals (specs/observability/ BR10, BR11)
// and the customer routes (specs/cpf-authentication/ BR11–BR13).

type recordingSignals struct {
	usecase.NoSignals
	integration []usecase.IntegrationFailureSignal
	processing  []usecase.ProcessingFailureSignal
}

func (r *recordingSignals) IntegrationFailed(_ context.Context, s usecase.IntegrationFailureSignal) {
	r.integration = append(r.integration, s)
}
func (r *recordingSignals) ProcessingFailed(_ context.Context, s usecase.ProcessingFailureSignal) {
	r.processing = append(r.processing, s)
}

func newObservedMux(store *fakeStore, signals usecase.Signals) *http.ServeMux {
	useCases := newTestUseCases(store)
	useCases.Signals = signals
	mux := http.NewServeMux()
	RegisterRoutes(mux, useCases, func(next http.Handler) http.Handler { return next })
	return mux
}

func TestObserveExternalDecisionWrongSecretIsIntegrationFailure(t *testing.T) {
	store := newFakeStore()
	signals := &recordingSignals{}
	order := seedSentQuote(t, store, "tok")

	response := postExternalDecision(newObservedMux(store, signals), order.ID.String(), "wrong", `{"decision":"approved"}`)
	require.Equal(t, http.StatusUnauthorized, response.Code)

	require.Len(t, signals.integration, 1)
	assert.Equal(t, usecase.IntegrationQuoteDecisionWebhook, signals.integration[0].Integration)
	assert.Equal(t, http.StatusUnauthorized, signals.integration[0].Status)
	assert.NotEmpty(t, signals.integration[0].Reason)
	assert.Empty(t, signals.processing, "a 401 is not a processing failure")
}

func TestObserveConflictIsProcessingFailure(t *testing.T) {
	store := newFakeStore()
	signals := &recordingSignals{}
	mux := newObservedMux(store, signals)
	order := seedSentQuote(t, store, "tok")

	require.Equal(t, http.StatusOK, postExternalDecision(mux, order.ID.String(), testExternalSecret, `{"decision":"approved"}`).Code)
	assert.Empty(t, signals.integration)
	assert.Empty(t, signals.processing)

	response := postExternalDecision(mux, order.ID.String(), testExternalSecret, `{"decision":"approved"}`)
	require.Equal(t, http.StatusConflict, response.Code)
	require.Len(t, signals.processing, 1)
	assert.Equal(t, "POST /api/v1/service-orders/{id}/quote/decision", signals.processing[0].Route)
	assert.Equal(t, http.StatusConflict, signals.processing[0].Status)
	assert.NotEmpty(t, signals.processing[0].Code)
	require.Len(t, signals.integration, 1)
}

func TestObserveAdministrativeNotFoundEmitsNothing(t *testing.T) {
	store := newFakeStore()
	signals := &recordingSignals{}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/service-orders/00000000-0000-0000-0000-000000000001/diagnosis", nil)
	recorder := httptest.NewRecorder()
	newObservedMux(store, signals).ServeHTTP(recorder, request)

	require.Equal(t, http.StatusNotFound, recorder.Code)
	assert.Empty(t, signals.integration)
	assert.Empty(t, signals.processing)
}

func TestObserve5xxWithoutEnvelope(t *testing.T) {
	signals := &recordingSignals{}
	handler := observe(signals, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	mux := http.NewServeMux()
	mux.Handle("GET /x", handler)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/x", nil))

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.Equal(t, "boom\n", recorder.Body.String(), "the response is untouched")
	require.Len(t, signals.processing, 1)
	assert.Equal(t, "GET /x", signals.processing[0].Route)
	assert.Equal(t, "", signals.processing[0].Code)
}

func TestObserveNilSignalsIsSafe(t *testing.T) {
	handler := observe(nil, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
	}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.Equal(t, http.StatusConflict, recorder.Code)
}

// ---- customer routes ----

type staticVerifier struct{ claims token.Claims }

func (v staticVerifier) Verify(string) (token.Claims, error) {
	if v.claims.Subject == "" {
		return token.Claims{}, errors.New("invalid")
	}
	return v.claims, nil
}

func newCustomerMux(store *fakeStore, subject string) *http.ServeMux {
	verifier := staticVerifier{claims: token.Claims{Subject: subject, Role: token.RoleCustomer}}
	mux := http.NewServeMux()
	RegisterCustomerRoutes(mux, newTestUseCases(store), middleware.RequireAuthWithRole(verifier, token.RoleCustomer))
	return mux
}

func customerRequest(mux *http.ServeMux, method, path string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(""))
	request.Header.Set("Authorization", "Bearer anything")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	return recorder
}

func TestRegisterCustomerRoutesDoesNotConflict(t *testing.T) {
	passThrough := func(next http.Handler) http.Handler { return next }
	assert.NotPanics(t, func() {
		mux := http.NewServeMux()
		RegisterRoutes(mux, newTestUseCases(newFakeStore()), passThrough)
		RegisterCustomerRoutes(mux, newTestUseCases(newFakeStore()), passThrough)
	})
}

func TestCustomerApprovesOwnQuote(t *testing.T) {
	store := newFakeStore()
	order := seedSentQuote(t, store, "tok")

	response := customerRequest(newCustomerMux(store, order.CustomerID.String()), http.MethodPost,
		"/api/v1/customer/me/service-orders/"+order.ID.String()+"/quote/approve")
	require.Equal(t, http.StatusOK, response.Code)
	assert.Contains(t, response.Body.String(), `"orderStatus":"IN_PROGRESS"`)
}

func TestCustomerRejectsOwnQuote(t *testing.T) {
	store := newFakeStore()
	order := seedSentQuote(t, store, "tok")

	response := customerRequest(newCustomerMux(store, order.CustomerID.String()), http.MethodPost,
		"/api/v1/customer/me/service-orders/"+order.ID.String()+"/quote/reject")
	require.Equal(t, http.StatusOK, response.Code)
	assert.Contains(t, response.Body.String(), `"orderStatus":"`+string(domain.StatusCanceled)+`"`)
}

func TestCustomerDecisionOnAnotherCustomersOrderIs404(t *testing.T) {
	store := newFakeStore()
	order := seedSentQuote(t, store, "tok")
	mux := newCustomerMux(store, "7a1f6a4e-0000-4000-8000-000000000001")

	for _, path := range []string{order.ID.String(), "not-a-uuid"} {
		response := customerRequest(mux, http.MethodPost, "/api/v1/customer/me/service-orders/"+path+"/quote/approve")
		assert.Equal(t, http.StatusNotFound, response.Code, path)
	}
	assert.Equal(t, domain.StatusAwaitingApproval, store.orders[order.ID].Status)
}

func TestCustomerRoutesRejectNonUUIDSubject(t *testing.T) {
	store := newFakeStore()
	mux := newCustomerMux(store, "not-a-uuid")

	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/customer/me/service-orders"},
		{http.MethodGet, "/api/v1/customer/me/service-orders/1"},
		{http.MethodPost, "/api/v1/customer/me/service-orders/00000000-0000-0000-0000-000000000001/quote/approve"},
	} {
		response := customerRequest(mux, route.method, route.path)
		assert.Equal(t, http.StatusUnauthorized, response.Code, route.path)
	}
}

func TestCustomerDetailUnparseableIDIs404(t *testing.T) {
	mux := newCustomerMux(newFakeStore(), "7a1f6a4e-0000-4000-8000-000000000001")
	response := customerRequest(mux, http.MethodGet, "/api/v1/customer/me/service-orders/abc")
	assert.Equal(t, http.StatusNotFound, response.Code)
}

// AC8: an invalid transition requested by the n8n tool is an integration
// failure with the error code as reason (and, being a 409, a processing one).
func TestObserveStatusUpdateInvalidTransition(t *testing.T) {
	store := newFakeStore()
	signals := &recordingSignals{}
	order := seedOrder(store, domain.StatusReceived)

	response := postStatusUpdate(newObservedMux(store, signals), order.ID.String(), testStatusSecret, `{"status":"DELIVERED"}`)
	require.Equal(t, http.StatusConflict, response.Code)

	require.Len(t, signals.integration, 1)
	assert.Equal(t, usecase.IntegrationStatusUpdate, signals.integration[0].Integration)
	assert.Equal(t, "INVALID_STATUS_TRANSITION", signals.integration[0].Reason)
	require.Len(t, signals.processing, 1)
	assert.Equal(t, "POST /api/v1/service-orders/{id}/status", signals.processing[0].Route)
}
