# RFC-002 — Banco de dados gerenciado

- **Status:** Aprovado (2026-12-29)
- **Data:** 2026-12-16
- **Dúvidas:** D7, D12 (`docs/project/fase-3/plano.md` §6.4)

## Contexto
O R09 pede banco gerenciado, e o R19 pede a justificativa da escolha e dos ajustes no modelo
relacional. Hoje o PostgreSQL 16 roda no Compose e como StatefulSet no kind; o schema evolui
só pelas migrations em `migrations/` (golang-migrate).

## Decisão
- **Amazon RDS for PostgreSQL 16**, a mesma versão de `docs/data-model/schema.sql`, provisionado
  pelo repositório `automotive-workshop-infra-db`. Rede privada: acesso só do cluster e da Lambda,
  `sslmode` obrigatório, backup automático e senha num secret.
- **Uma instância, dois databases** (homologação e produção), com usuários separados (D7).
- **Sem migration nova na Fase 3 (D12).** O R19 justifica o modelo atual, o ajuste já feito
  (`0002_service_order_requested_products`) e os índices de FK e de consultas frequentes.
- As migrations continuam no Repo App, como Job do deploy (D6, ADR-004).

## Alternativas consideradas
- Manter o Postgres no cluster (StatefulSet): não atende o R09.
- Aurora PostgreSQL: mais caro e sem ganho para o volume do projeto.
- Outro SGBD: o modelo usa enums nativos, `pgcrypto` e identity, e trocar exigiria reescrever o schema.

## Consequências
- Nenhuma mudança de código além da string de conexão (`DATABASE_URL` com `sslmode=require`).
- Os dados dos dashboards (R14) já existem em `service_orders` e `service_order_history` (D9).
