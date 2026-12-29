# Design — Observabilidade

## 1. Pacote `internal/shared/observability`

| Arquivo | Conteúdo |
|---|---|
| `logger.go` | `NewLogger(w io.Writer, cfg LoggerConfig) *slog.Logger`: `JSONHandler` envolvido por um `contextHandler` que acrescenta `correlation_id`, `trace_id` e `span_id` lidos do `context.Context`. Atributos fixos: `service`, `environment` (`APP_ENV`). Nível por `LOG_LEVEL` (`debug`, `info` padrão, `warn`, `error`). |
| `correlation.go` | `HeaderCorrelationID = "X-Correlation-ID"`, `WithCorrelationID`, `CorrelationID(ctx)`, `validCorrelationID`. |
| `middleware.go` | `HTTPMiddleware(logger, next)`: resolve o correlation ID, grava no contexto e no header da resposta, mede a duração e captura status/bytes (`statusRecorder`, preserva `http.Flusher`). Depois de `next.ServeHTTP`, lê `r.Pattern` (o `ServeMux` grava o padrão no próprio `*http.Request`), renomeia o span ativo para `MÉTODO rota`, seta `http.route` e emite o log `http.request`. |
| `tracing.go` | `SetupTracing(ctx) (shutdown func(context.Context) error, enabled bool, err error)`: sem `OTEL_EXPORTER_OTLP_ENDPOINT`/`OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` → no-op. Com ele → `otlptracehttp.New` (lê as variáveis padrão), `sdktrace.NewTracerProvider` com `BatchSpanProcessor` e resource (`service.name` de `OTEL_SERVICE_NAME`, padrão `automotive-workshop-api`; `deployment.environment` de `APP_ENV`), propagador W3C TraceContext + Baggage. `WrapHandler(h)` = `otelhttp.NewHandler`. |
| `readiness.go` | `ReadinessHandler(pinger, timeout)`: `/ready` (BR6). |

Ordem dos wrappers em `cmd/api`: `otelhttp` (cria o span e extrai `traceparent`) →
`HTTPMiddleware` (correlação + log, já com o span no contexto) → `ServeMux`.

**Dependências novas (D8, alinhadas na RFC-004):** `go.opentelemetry.io/otel`,
`go.opentelemetry.io/otel/sdk`, `go.opentelemetry.io/otel/trace`,
`go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp` e
`go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp`, com versões fixadas no
`go.mod`, todas com diretiva `go` ≤ 1.26 (verificado com `go list -m -json`).

**New Relic:** o endpoint OTLP é `https://otlp.nr-data.net` (US) ou
`https://otlp.eu01.nr-data.net` (EU), com `OTEL_EXPORTER_OTLP_HEADERS=api-key=<license key>`.
A chave vem do Secret da API no cluster (nunca do Git). Localmente o perfil `observability`
do Compose sobe um OpenTelemetry Collector com exportador `debug`, que imprime os spans.

## 2. Logs (`log.Printf` → `slog`)

`cmd/api/main.go` chama `slog.SetDefault(observability.NewLogger(os.Stdout, ...))`; os pacotes
usam `slog.InfoContext/WarnContext/ErrorContext` com o `ctx` da requisição quando há um
(para herdar o correlation ID). Erros fatais de startup: `slog.Error` + `os.Exit(1)`.
Arquivos: `cmd/api/main.go`, `cmd/bootstrap-admin/main.go`, `auth/handler.go`,
`service-catalog/handler.go`, `service-order/usecase/quotes.go`, `shared/httpx/respond.go`.

## 3. Sinais de OS (F3-11)

Porta em `usecase/signals.go` (declarada pelo consumidor, CLAUDE.md §9.1 — num arquivo
próprio, junto dos tipos dos sinais e de `NoSignals`, em vez de `ports.go`):

```go
type Signals interface {
    OrderCreated(ctx context.Context, signal OrderCreatedSignal)
    StatusChanged(ctx context.Context, signal StatusChangedSignal)
    IntegrationFailed(ctx context.Context, signal IntegrationFailureSignal)
    ProcessingFailed(ctx context.Context, signal ProcessingFailureSignal)
}
type StatusTimeline interface {
    StatusEnteredAt(ctx context.Context, orderID uuid.UUID, status domain.Status) (time.Time, error)
}
```

- `StatusEnteredAt`: `SELECT min(occurred_at) FROM service_order_history WHERE
  service_order_id = $1 AND new_status = $2` — cada status é alcançado uma única vez no
  ciclo de vida (não há volta), então o primeiro registro com `new_status` = status é a
  entrada nele. `quote_composed` (`IN_DIAGNOSIS → IN_DIAGNOSIS`) nunca é o mínimo.
- `Lifecycle` e `Quotes` recebem os dois com `WithSignals(signals, timeline)`; `Opening`,
  que só emite "criado", recebe `WithSignals(signals)`. Mesmo estilo de
  `WithExternalNotificationSecret`, sem mudar os construtores. Sem configuração → no-op.
- Pontos de emissão: `Opening.Create` (criado); `Lifecycle.startDiagnosis/finalizeOrder/
  deliverOrder`, `Quotes.SendQuote` e `Quotes.decideQuote` (transições); `notifyQuoteSent`
  (falha do Resend). O instante de entrada é lido **antes** da transição; a duração é
  calculada **depois** do commit, e só então o sinal é emitido.
- Adaptador `adapter/telemetry` (`SlogSignals`) grava os logs com `slog`. O
  `architecture_test.go` passa a conhecer o quarto adaptador.

### HTTP (`adapter/httpapi`, `observe.go`)
- `RegisterRoutes`/`RegisterCustomerRoutes` envolvem cada rota com `observe(signals, h)`
  (por fora do `requireAuth`, para também ver os 401/403), que troca o `ResponseWriter` por
  um gravador de status. Em respostas de erro, o gravador guarda até 2 KiB do corpo e lê o
  `error.code` do envelope — dos dois envelopes, `apierror` e `httpx`, que têm o mesmo
  formato nesse campo.
- **Desvio do rascunho anterior** (que previa um `failureCapture` no contexto preenchido por
  `writeServiceError(w, r, err)`): ler o envelope já escrito evita mudar a assinatura de
  `writeServiceError` em todos os handlers e também pega os erros que não passam por ele
  (o 401 do `RequireAuth`, os 400 de corpo inválido).
- Ao fim: status 409/≥500 → `ProcessingFailed` (`route` = padrão do mux, `code`); rota de
  decisão externa ou de status externo com status ≥ 400 → `IntegrationFailed`
  (`quote_decision_webhook` / `n8n_status_update`, `reason` = código do erro ou, sem
  envelope, o texto do status HTTP).

## 4. Kubernetes e Compose
- `k8s/deployment.yaml`: `readinessProbe` → `/ready`; `startupProbe`/`livenessProbe`
  continuam em `/health`; `preStop` mantém o `sleep 5`.
- `k8s/configmap.yaml`: `LOG_LEVEL`, `OTEL_SERVICE_NAME`,
  `OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf`; `APP_ENV` é definido no deploy por ambiente.
- Secret da API: `OTEL_EXPORTER_OTLP_ENDPOINT` e `OTEL_EXPORTER_OTLP_HEADERS`
  (`api-key=<license key>`), os dois **só** quando `NEW_RELIC_LICENSE_KEY` (ou um endpoint)
  é informado ao deploy (padrão `https://otlp.nr-data.net`). **Desvio do rascunho
  anterior** (endpoint no ConfigMap): com o endpoint fixo no ConfigMap, um ambiente sem a
  chave do New Relic exportaria spans sem autenticação e registraria erro a cada lote;
  mantendo o par no Secret, sem chave o tracing fica desligado.
- Compose: `otel-collector` (perfil `observability`), e a API recebe
  `OTEL_EXPORTER_OTLP_ENDPOINT` do `.env` (vazio por padrão = desligado).

## 5. NRQL dos dashboards (implementados em `automotive-workshop-infra-k8s`)

| Painel | NRQL |
|---|---|
| Latência por rota (R13a) | `SELECT percentile(duration.ms, 50, 95, 99) FROM Span WHERE service.name = 'automotive-workshop-api' AND span.kind = 'server' FACET http.route TIMESERIES` |
| CPU/memória (R13b) | `SELECT average(cpuUsedCores), average(memoryWorkingSetBytes) FROM K8sContainerSample WHERE namespaceName = '<ns>' FACET podName TIMESERIES` |
| Volume diário de OS (R14a) | `SELECT count(*) FROM Log WHERE event = 'service_order.created' TIMESERIES 1 day SINCE 30 days ago` |
| Tempo médio por status (R14b) | `SELECT average(numeric(seconds_in_previous_status))/60 AS 'minutos' FROM Log WHERE event = 'service_order.status_changed' AND from_status IN ('IN_DIAGNOSIS','IN_PROGRESS','COMPLETED') FACET from_status` |
| Falhas de integração (R14c) | `SELECT count(*) FROM Log WHERE event = 'integration.failure' FACET integration, reason TIMESERIES` |
