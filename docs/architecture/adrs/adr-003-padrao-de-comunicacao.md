# ADR-003 — Padrão de comunicação

- **Status:** Aprovado (2026-12-29)
- **Data:** 2026-12-16
- **Dúvidas:** D5, D16 (`docs/project/fase-3/plano.md` §6.4)

## Contexto
A Fase 3 acrescenta um API Gateway e uma function serverless. O enunciado cita o padrão de
comunicação como exemplo de ADR.

## Decisão
- **Síncrono, REST/JSON sobre HTTPS**, com o API Gateway (HTTP API) como ponto único de entrada:
  - cliente → gateway → Lambda de autenticação;
  - cliente/admin → gateway → API no EKS;
  - sistemas externos (webhook de decisão do orçamento, n8n) → gateway → API, cada um com o
    próprio segredo compartilhado, como hoje.
- A **Lambda lê o banco diretamente** (tabela `customers`, somente leitura) em vez de chamar a API.
- O e-mail continua **síncrono e best-effort** a partir da API, via Resend (D16). Não há fila nem
  mensageria nesta fase.
- O correlation ID entra pelo gateway (ou é gerado na borda) e é propagado em header e nos logs.

## Alternativas consideradas
- A Lambda chamar a API para consultar o cliente: cria dependência circular de autenticação
  e acrescenta um salto.
- Mensageria (SQS/SNS) para notificações: fica como evolução (D16).

## Consequências
- A Lambda fica acoplada ao schema de `customers`: uma mudança nessa tabela exige revisar a
  function (registrado no README dos dois repositórios).
- Sem fila, uma falha do Resend não é reprocessada; ela aparece como falha de integração (R14c).
