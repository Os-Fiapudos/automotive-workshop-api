# Requirements — Observabilidade (logs, correlação, traces, sinais de OS) — Fase 3

Status: **Rascunho para revisão do time** (2026-12-24). Cards: FP-59 (spec), FP-66 (F3-10),
FP-67 (F3-11), FP-68 (F3-12). Decisões de origem: `docs/project/fase-3/plano.md` §6.4 (D8, D9, D10, D11,
D18, D21) e [RFC-004](../../docs/architecture/rfcs/rfc-004-observabilidade.md).

## 1. Contexto

R12–R14 pedem integração com New Relic (D8), latência das APIs, CPU/memória do cluster,
healthcheck/uptime, alerta de falhas no processamento de OS, logs JSON com correlação e três
dashboards (volume diário de OS, tempo médio por status, falhas de integração). O vídeo (R23)
mostra logs **e traces**. Hoje a API só escreve `log.Printf` em texto livre.

## 2. Regras

### F3-10 — logs, correlação, latência e traces
- **BR1:** todo log da API (e do `cmd/bootstrap-admin`) é **uma linha JSON** (`log/slog` +
  `JSONHandler`, stdlib). Nenhum `log.Printf` sobra no código de produção.
- **BR2:** toda requisição HTTP tem um **correlation ID**: o header `X-Correlation-ID` recebido
  (o API Gateway o injeta com o `requestId`, ADR-003), se for válido (1–128 caracteres
  `[A-Za-z0-9._:-]`); senão a API gera um UUID. O valor volta no header `X-Correlation-ID`
  da resposta e entra em **todo** log emitido durante a requisição (`correlation_id`).
- **BR3:** cada requisição gera um log `http.request` com `method`, `route` (o padrão do
  `ServeMux`, ex. `GET /api/v1/service-orders/{id}`), `path`, `status`, `duration_ms`,
  `bytes` e `correlation_id`. `/health` e `/ready` registram em nível `DEBUG` (não poluem o
  log com as probes); 5xx registra em `ERROR`.
- **BR4 (D8):** traces com **OpenTelemetry** (`otelhttp`), exportados por OTLP/HTTP. A
  exportação é configurada só pelas variáveis padrão do OTel (`OTEL_EXPORTER_OTLP_ENDPOINT`,
  `OTEL_EXPORTER_OTLP_HEADERS`, `OTEL_SERVICE_NAME`…). **Sem endpoint configurado o tracing
  fica desligado** (no-op) e a API funciona igual. O span de cada requisição tem o nome
  `MÉTODO rota` e o atributo `http.route`; o log da requisição leva `trace_id`/`span_id`.
- **BR5:** nunca logar senha, hash, token, segredo, documento completo, e-mail ou nome de
  cliente (BR5 de `specs/auth/`, `specs/service-order-email-notification/`).
- **BR6 (D21):** novo `GET /ready` público: `200 {"status":"ready"}` quando `pool.Ping`
  responde em até 2 s; senão `503 {"status":"unavailable"}`. `/health` continua `ok` sem
  tocar no banco (liveness).
- **BR7:** SIGTERM encerra a API com `http.Server.Shutdown` (até 20 s) e descarrega os spans
  pendentes antes de sair.

### F3-11 — sinais de OS e de integrações
Cada sinal é um log JSON com o campo `event` (o New Relic consulta os logs por NRQL):
- **BR8 (R14a):** `service_order.created` com `order_code` e `status`.
- **BR9 (R14b, D9):** `service_order.status_changed` em toda transição de status, com
  `order_code`, `from_status`, `to_status` e `seconds_in_previous_status` (tempo desde a
  entrada no status anterior; omitido se não puder ser calculado). Diagnóstico =
  `IN_DIAGNOSIS`, Execução = `IN_PROGRESS`, Finalização = `COMPLETED`.
- **BR10 (R14c, D11):** `integration.failure` com `integration` ∈ {`resend`,
  `quote_decision_webhook`, `n8n_status_update`} e `reason` (código do erro, ex.
  `INVALID_EXTERNAL_SECRET`, `INVALID_STATUS_TRANSITION`, `send_failed`), mais `status` HTTP
  quando houver.
- **BR11 (R13d, D10):** `service_order.processing_failure` para toda resposta **409 ou 5xx**
  das rotas de OS (`/api/v1/service-orders*`, `/api/v1/acompanhamento*`,
  `/api/v1/customer/me/service-orders*`), com `route`, `status` e `code`. A falha de envio do
  e-mail do orçamento já é sinalizada por BR10 (`integration=resend`) e entra no alerta.
- **BR12:** um sinal nunca altera o resultado da operação (falha ao calcular a duração não
  falha a transição).

### F3-12 — ferramenta (Terraform no repositório `automotive-workshop-infra-k8s`, D18)
- **BR13:** agente do New Relic no cluster (CPU/memória de pods e nós, R13b; logs dos pods).
- **BR14 (D21):** synthetic monitor sobre `GET /ready` pelo gateway (R13c).
- **BR15 (D10):** alerta de falha no processamento de OS (limiar em §4).
- **BR16:** dashboard com latência por rota (R13a), CPU/memória (R13b), volume diário de OS
  (R14a), tempo médio por status (R14b) e falhas de integração (R14c).

## 3. Critérios de aceite

| # | Critério |
|---|---|
| AC1 | Uma requisição sem `X-Correlation-ID` recebe um UUID no header de resposta, e o mesmo valor aparece no log `http.request`. |
| AC2 | Um `X-Correlation-ID` válido é devolvido igual; um inválido (ex. 200 caracteres) é substituído. |
| AC3 | O log `http.request` tem `route` com o padrão do mux, `status` e `duration_ms`. |
| AC4 | `grep -rn "log.Print\|log.Fatal" --include=*.go cmd internal` não encontra uso fora de testes. |
| AC5 | Sem `OTEL_EXPORTER_OTLP_ENDPOINT`, a API sobe e responde normalmente; com ele, os spans chegam ao coletor (validado localmente com o perfil `observability` do Compose). |
| AC6 | `/ready` → 200 com o banco no ar e 503 com o banco fora. |
| AC7 | Abrir uma OS emite `service_order.created`; diagnóstico → envio → aprovação → finalização → entrega emitem cinco `service_order.status_changed` com `from_status`/`to_status` corretos e duração ≥ 0. |
| AC8 | Webhook de decisão com segredo errado e atualização pelo n8n com transição inválida emitem `integration.failure` com o `reason` correspondente. |
| AC9 | Uma resposta 409 em rota de OS emite `service_order.processing_failure`; um 404 não emite. |
| AC10 | Nenhum log de teste contém e-mail, nome, documento ou token de cliente. |

## 4. Limiar do alerta (D10 — proposta para o time confirmar)

| Condição (NRQL sobre `Log`) | Janela | Crítico |
|---|---|---|
| `event = 'service_order.processing_failure' AND status >= 500` | 5 min | ≥ 1 |
| `event = 'service_order.processing_failure' AND status = 409` | 5 min | ≥ 10 (ruído esperado de erro do usuário) |
| `event = 'integration.failure' AND integration = 'resend'` | 15 min | ≥ 3 |
| synthetic `/ready` falhou | 2 checagens seguidas | 1 |

## 5. Fora de escopo
- Métricas OTel (contadores/histogramas): os dashboards usam `Span` (latência) e `Log`
  (sinais), o que evita uma terceira dependência de exportador. Pode virar evolução.
- Instrumentar o pgx (spans de SQL).
- Notificação por e-mail serverless (D16).
