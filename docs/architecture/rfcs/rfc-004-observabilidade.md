# RFC-004 — Observabilidade e monitoramento

- **Status:** Aprovado (2026-12-29)
- **Data:** 2026-12-16
- **Dúvidas:** D8, D10, D16, D18, D21 (`docs/project/fase-3/plano.md` §6.4)

## Contexto
R12–R14 pedem integração com Datadog ou New Relic, latência, CPU/memória, uptime, alerta de
falha no processamento de OS, logs JSON com correlação e dashboards de volume diário de OS,
tempo médio por status e falhas de integração. O R23 pede logs **e traces** no vídeo. Hoje os
logs são `log.Printf` em texto livre e não há métricas nem traces.

## Decisão
- **New Relic** (free tier permanente, não expira antes do vídeo).
- **Instrumentação com OpenTelemetry** (`go.opentelemetry.io/otel` + `otelhttp`), exportando por
  OTLP para o New Relic. É dependência nova, alinhada aqui (CLAUDE.md §12); as versões são fixadas
  na spec respeitando o Go 1.26.
- **Logs** em `log/slog` com `JSONHandler` (stdlib), com correlation ID propagado por middleware.
- **Falha no processamento de OS (D10):** respostas 5xx e 409 de negócio nas rotas de OS, e a falha
  de envio do e-mail do orçamento. O limiar do alerta é definido em `specs/observability/`.
- **Uptime (D21):** novo `/ready` com `pool.Ping`, usado pela readinessProbe e pelo synthetic
  monitor via gateway. O `/health` continua para a liveness.
- **Como código (D18):** dashboard, alert policy/conditions e synthetic monitor no Terraform
  (provider `newrelic`) do repositório `automotive-workshop-infra-k8s`, junto da instalação do
  agente/collector no cluster.
- **Notificação por e-mail (D16):** continua na API (Resend). A versão serverless fica como
  evolução futura.

## Alternativas consideradas
- Datadog: o trial de 14 dias pode expirar antes do vídeo.
- SDK proprietário (New Relic Go agent / dd-trace-go): acopla o código ao fornecedor.
- Dashboards configurados na UI: mais rápido, mas não reprodutível.
- Uptime só sobre `/health`: fica verde com o banco fora do ar.

## Consequências
- Os 409 no alerta podem gerar ruído (erro do usuário); recalibrar o limiar se necessário.
- Uma rota pública nova (`/ready`) a listar em `cmd/api/main.go`.
