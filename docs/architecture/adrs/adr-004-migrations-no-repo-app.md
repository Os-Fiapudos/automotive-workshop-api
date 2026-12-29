# ADR-004 — Migrations no Repo App

- **Status:** Aprovado (2026-12-29)
- **Data:** 2026-12-16
- **Dúvidas:** D6 (`docs/project/fase-3/plano.md` §6.1)

## Contexto
Com o banco provisionado por um repositório próprio (`automotive-workshop-infra-db`), é preciso
decidir quem aplica o schema.

## Decisão
- As migrations (`migrations/`, golang-migrate `v4.20.1`) **continuam no Repo App** e rodam como
  Job no deploy da aplicação, antes do rollout: migration Job → bootstrap Job → rollout → smoke.
- O repositório de banco só provisiona a instância, a rede, o backup e os segredos.

## Alternativas consideradas
- Migrations no repositório do banco: separa o schema do código que depende dele, e uma migration
  com falha não bloquearia o rollout da versão incompatível.

## Consequências
- Mantém a regra da Fase 2: migration com falha bloqueia o rollout (CLAUDE.md §14).
- O deploy da app precisa de credencial com permissão de DDL no database do ambiente.
