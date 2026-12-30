package observability

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// DefaultReadinessTimeout bounds the database ping of /ready (BR6).
const DefaultReadinessTimeout = 2 * time.Second

// Pinger is what /ready checks; *pgxpool.Pool satisfies it.
type Pinger interface {
	Ping(ctx context.Context) error
}

// ReadinessHandler answers GET /ready: 200 {"status":"ready"} when pinger
// answers within timeout, otherwise 503 {"status":"unavailable"} (BR6). The
// failure reason is logged, never returned.
func ReadinessHandler(pinger Pinger, timeout time.Duration) http.HandlerFunc {
	if timeout <= 0 {
		timeout = DefaultReadinessTimeout
	}
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		status, body := http.StatusOK, "ready"
		if err := pinger.Ping(ctx); err != nil {
			slog.WarnContext(r.Context(), "readiness check failed", "event", "readiness.failed", "error", err.Error())
			status, body = http.StatusServiceUnavailable, "unavailable"
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(map[string]string{"status": body}); err != nil {
			slog.WarnContext(r.Context(), "readiness: encoding response failed", "error", err.Error())
		}
	}
}
