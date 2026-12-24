package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"

	"automotive-workshop-api/internal/features/service-order/usecase"
)

// maxSniffedErrorBody bounds how much of an error response observe keeps to
// read its error code. The envelope is a few dozen bytes.
const maxSniffedErrorBody = 2048

// integrationRoutes maps the externally-authenticated routes to the
// integration name their failures are reported under (specs/observability/
// BR10, D11). The keys are ServeMux patterns, exactly as registered.
var integrationRoutes = map[string]string{
	"POST /api/v1/service-orders/{id}/quote/decision": usecase.IntegrationQuoteDecisionWebhook,
	"POST /api/v1/service-orders/{id}/status":         usecase.IntegrationStatusUpdate,
}

// observe wraps one service order route and emits, after it answered:
//   - ProcessingFailed for a 409 or 5xx (BR11, D10 — every route registered by
//     this package is a service order route);
//   - IntegrationFailed for any 4xx/5xx of an external integration route
//     (BR10), with the error code as the reason.
//
// The error code is read back from the response envelope, so no handler needs
// to know about observability. The signal is emitted after the response is
// written and never changes it (BR12).
func observe(signals usecase.Signals, next http.Handler) http.Handler {
	if signals == nil {
		signals = usecase.NoSignals{}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &errorRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)

		status := recorder.status
		if status < http.StatusBadRequest {
			return
		}
		code := recorder.errorCode()
		route := r.Pattern

		if integration, ok := integrationRoutes[route]; ok {
			reason := code
			if reason == "" {
				reason = http.StatusText(status)
			}
			signals.IntegrationFailed(r.Context(), usecase.IntegrationFailureSignal{
				Integration: integration,
				Reason:      reason,
				Status:      status,
			})
		}
		if status == http.StatusConflict || status >= http.StatusInternalServerError {
			signals.ProcessingFailed(r.Context(), usecase.ProcessingFailureSignal{Route: route, Status: status, Code: code})
		}
	})
}

// errorRecorder captures the status and, for error responses only, the first
// bytes of the body.
type errorRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	body        bytes.Buffer
}

func (recorder *errorRecorder) WriteHeader(status int) {
	if !recorder.wroteHeader {
		recorder.status = status
		recorder.wroteHeader = true
	}
	recorder.ResponseWriter.WriteHeader(status)
}

func (recorder *errorRecorder) Write(payload []byte) (int, error) {
	if !recorder.wroteHeader {
		recorder.WriteHeader(http.StatusOK)
	}
	if recorder.status >= http.StatusBadRequest && recorder.body.Len() < maxSniffedErrorBody {
		remaining := maxSniffedErrorBody - recorder.body.Len()
		if len(payload) < remaining {
			remaining = len(payload)
		}
		recorder.body.Write(payload[:remaining])
	}
	return recorder.ResponseWriter.Write(payload)
}

// errorCode extracts error.code from the {"error": {"code": ...}} envelope
// both apierror and httpx write; "" when the body is not that envelope.
func (recorder *errorRecorder) errorCode() string {
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.body.Bytes(), &envelope); err != nil {
		return ""
	}
	return envelope.Error.Code
}
