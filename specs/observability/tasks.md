# Tasks — Observabilidade

| # | Tarefa | Requisitos | Situação |
|---|---|---|---|
| T1 | `internal/shared/observability`: logger JSON, correlação, middleware, tracing, `/ready` | BR1–BR4, BR6 | ✅ |
| T2 | Trocar todos os `log.Printf`/`log.Fatal` por `slog` | BR1, BR5 | ✅ |
| T3 | `cmd/api`: wrappers, `/ready`, shutdown gracioso com flush de spans | BR4, BR6, BR7 | ✅ |
| T4 | Porta `Signals`/`StatusTimeline`, adaptador `telemetry`, pontos de emissão | BR8–BR12 | ✅ |
| T5 | `httpapi`: `observe` lendo o `code` do envelope de erro (desvio do rascunho: `writeServiceError` não mudou — design §3) | BR10, BR11 | ✅ |
| T6 | Testes (AC1–AC10) | AC1–AC10 | ✅ unitários + integração; cobertura `service-order/...` 84,2 %, `observability` 91,7 %; Compose com `otel-collector`: `trace_id` do log igual ao span `METHOD /route`, `/ready` 503 com o banco parado |
| T7 | `k8s/` (readiness em `/ready`, ConfigMap OTel; endpoint no Secret — desvio, design §4) e Compose (perfil `observability`) | BR4, BR6 | ✅ |
| T8 | Terraform do New Relic (agente, synthetic, alertas, dashboard) em `automotive-workshop-infra-k8s` | BR13–BR16 | ✅ código (`stacks/observability` + `nri-bundle` no `stacks/cluster`; `terraform validate`) / ⏳ apply (conta New Relic) |
| T9 | Confirmar o limiar do alerta (§4 da requirements) | BR15 | ⏳ time |

Legenda (revisado em 2026-12-24, ao fim da implementação): ✅ implementado e validado localmente · ⏳ depende da AWS ou do time.
