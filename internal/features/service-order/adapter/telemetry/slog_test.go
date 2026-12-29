package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"automotive-workshop-api/internal/features/service-order/usecase"
)

func capture(t *testing.T) (*SlogSignals, func() map[string]any) {
	t.Helper()
	var buffer bytes.Buffer
	signals := NewSlogSignals(slog.New(slog.NewJSONHandler(&buffer, nil)))
	return signals, func() map[string]any {
		t.Helper()
		var record map[string]any
		if err := json.Unmarshal(buffer.Bytes(), &record); err != nil {
			t.Fatalf("not one JSON line: %v\n%s", err, buffer.String())
		}
		buffer.Reset()
		return record
	}
}

func TestSignalsAreJSONEventsWithTheContractFields(t *testing.T) {
	signals, last := capture(t)
	ctx := context.Background()
	seconds := 90.5

	signals.OrderCreated(ctx, usecase.OrderCreatedSignal{OrderCode: 7, Status: "RECEIVED"})
	record := last()
	if record["event"] != EventOrderCreated || record["order_code"] != float64(7) || record["status"] != "RECEIVED" {
		t.Fatalf("created = %v", record)
	}

	signals.StatusChanged(ctx, usecase.StatusChangedSignal{OrderCode: 7, From: "IN_DIAGNOSIS", To: "AWAITING_APPROVAL", SecondsInPrevious: &seconds})
	record = last()
	if record["event"] != EventStatusChanged || record["from_status"] != "IN_DIAGNOSIS" ||
		record["to_status"] != "AWAITING_APPROVAL" || record["seconds_in_previous_status"] != 90.5 {
		t.Fatalf("status changed = %v", record)
	}

	signals.StatusChanged(ctx, usecase.StatusChangedSignal{OrderCode: 7, From: "RECEIVED", To: "IN_DIAGNOSIS"})
	if _, present := last()["seconds_in_previous_status"]; present {
		t.Fatal("an unknown duration must be omitted, not reported as 0")
	}

	signals.IntegrationFailed(ctx, usecase.IntegrationFailureSignal{Integration: usecase.IntegrationStatusUpdate, Reason: "INVALID_EXTERNAL_SECRET", Status: 401})
	record = last()
	if record["event"] != EventIntegrationFailed || record["integration"] != "n8n_status_update" ||
		record["reason"] != "INVALID_EXTERNAL_SECRET" || record["status"] != float64(401) || record["level"] != "WARN" {
		t.Fatalf("integration = %v", record)
	}

	signals.ProcessingFailed(ctx, usecase.ProcessingFailureSignal{Route: "POST /api/v1/service-orders/{id}/finalize", Status: 500, Code: "INTERNAL_ERROR"})
	record = last()
	if record["event"] != EventProcessingFailed || record["status"] != float64(500) || record["level"] != "ERROR" ||
		record["route"] != "POST /api/v1/service-orders/{id}/finalize" || record["code"] != "INTERNAL_ERROR" {
		t.Fatalf("processing = %v", record)
	}
}

func TestNilLoggerFallsBackToDefault(t *testing.T) {
	NewSlogSignals(nil).OrderCreated(context.Background(), usecase.OrderCreatedSignal{OrderCode: 1})
}
