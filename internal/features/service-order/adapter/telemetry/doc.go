// Package telemetry is the service-order adapter that turns the use cases'
// observability signals (usecase.Signals) into structured JSON log events
// (specs/observability/ BR8-BR11). The New Relic dashboards and alerts query
// these events by their "event" attribute; nothing here may carry customer
// personal data, tokens or secrets (BR5).
package telemetry
