# ADR-001 — Papéis no JWT (admin × cliente)

- **Status:** Aprovado (2026-12-29)
- **Data:** 2026-12-16
- **Dúvidas:** D2, D4 (`docs/project/fase-3/plano.md` §6.4)

## Contexto
Hoje `token.Verify` aceita qualquer JWT HS256 válido com `sub`, e não há autorização por papel
(CLAUDE.md §13). Um token de cliente assinado com o mesmo `JWT_SECRET` passaria em **todas** as
rotas protegidas, inclusive as administrativas.

## Decisão
- Todo JWT carrega o claim **`role`**: `admin` (login por e-mail/senha) ou `customer` (function de
  CPF/CNPJ, `sub` = id do cliente). `Verify` recusa token sem `role` ou com `role` desconhecido.
- A **API** decide o acesso por rota (o gateway não valida o token):
  - **todas as rotas atuais com JWT** exigem `role=admin`;
  - **rotas novas do cliente** aceitam só `role=customer` e restringem os dados ao próprio
    cliente: `GET /api/v1/customer/me`, `GET /api/v1/customer/me/service-orders`,
    `GET .../service-orders/{id}` e aprovar/reprovar o orçamento da própria OS (caminhos finais
    na spec `specs/cpf-authentication/`);
  - `GET /api/v1/auth/me` com token de cliente → **403**.
- As rotas de acompanhamento com token por posse (RF12), as rotas externas com segredo
  compartilhado, `/health`, `/ready`, `/docs` e o login **não mudam**.
- Papel errado → **403** (primeiro uso de 403 na API); token ausente ou inválido → 401, como hoje.

## Alternativas consideradas
- As rotas de acompanhamento aceitarem os dois tokens: mistura dois mecanismos na mesma rota.
- Trocar o token por posse pelo JWT: quebra o link do e-mail e muda o RF12.
- Proteger tudo por CPF: qualquer cliente teria acesso administrativo.

## Consequências
- Os tokens admin emitidos antes do deploy (sem `role`) deixam de valer: impacto de no máximo 1h.
- CLAUDE.md §8/§13 deixam de listar a autorização por papel como "a definir".
- O formato do corpo do 403 segue o envelope já usado pelo `RequireAuth` (`httpx`), sem
  resolver a decisão aberta `httpx` × `apierror` (CLAUDE.md §17).
