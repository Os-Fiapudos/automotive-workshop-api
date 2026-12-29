package observability

import (
	"context"

	"github.com/google/uuid"
)

// HeaderCorrelationID is read from the request (the API Gateway sets it from
// its requestId, ADR-003) and always written back on the response (BR2).
const HeaderCorrelationID = "X-Correlation-ID"

// maxCorrelationIDLength bounds an accepted correlation id (BR2).
const maxCorrelationIDLength = 128

type correlationKey struct{}

// WithCorrelationID returns a context carrying id.
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, correlationKey{}, id)
}

// CorrelationID returns the correlation id carried by ctx, or "".
func CorrelationID(ctx context.Context) string {
	id, _ := ctx.Value(correlationKey{}).(string)
	return id
}

// resolveCorrelationID keeps a valid incoming id, otherwise generates one.
func resolveCorrelationID(incoming string) string {
	if validCorrelationID(incoming) {
		return incoming
	}
	return uuid.NewString()
}

// validCorrelationID accepts 1–128 characters of [A-Za-z0-9._:-] — enough
// for a UUID or an API Gateway request id, and nothing that could forge a
// log line or a header.
func validCorrelationID(id string) bool {
	if id == "" || len(id) > maxCorrelationIDLength {
		return false
	}
	for _, character := range id {
		switch {
		case character >= 'a' && character <= 'z',
			character >= 'A' && character <= 'Z',
			character >= '0' && character <= '9',
			character == '.', character == '_', character == ':', character == '-':
		default:
			return false
		}
	}
	return true
}
