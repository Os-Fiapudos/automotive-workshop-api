# Design — Autenticação por CPF/CNPJ e papéis no JWT

Referências: [requirements.md](requirements.md), ADR-001, RFC-003, ADR-003.

## 1. Visão geral

```mermaid
sequenceDiagram
    autonumber
    actor C as Cliente
    participant G as API Gateway (HTTP API)
    participant L as Lambda auth (Go)
    participant DB as RDS PostgreSQL
    participant A as API (EKS)

    C->>G: POST /api/v1/auth/customer/login {document}
    G->>L: invoca (payload 2.0)
    L->>L: normaliza + valida CPF/CNPJ (400 se inválido)
    L->>DB: SELECT id, status FROM customers WHERE document = $1
    alt inexistente ou INACTIVE
        L-->>C: 401 UNAUTHORIZED (genérico)
    else ACTIVE
        L-->>C: 200 {access_token (role=customer, sub=id, exp=1h)}
    end
    C->>G: GET /api/v1/customer/me/service-orders (Bearer)
    G->>A: roteia (VPC link → NLB → NodePort)
    A->>A: RequireAuth (assinatura/exp/role) → RequireRole(customer)
    A->>DB: OS WHERE customer_id = sub
    A-->>C: 200 {data: [...]}
```

## 2. Token (`internal/shared/token`)

- `type Role string` com `RoleAdmin = "admin"` e `RoleCustomer = "customer"`;
  `ParseRole(string) (Role, bool)`.
- `type Claims struct { Subject string; Role Role }`.
- `Manager.Generate(subject string, role Role) (string, error)`: recusa papel desconhecido.
  Claims JWT: `jwt.RegisteredClaims` + `role`.
- `Manager.Verify(token) (Claims, error)`: HS256 apenas (como hoje); `ErrInvalidToken` para
  assinatura/expiração/forma inválidas, `sub` vazio, `role` ausente ou desconhecido (BR7).
- O contrato do token (nome do claim `role`, valores, HS256, `sub`) é o **contrato com a
  Lambda**: a cópia do lado da function tem um teste que verifica um token emitido por ela
  com a mesma lógica de `Verify` (ver o README do repositório da Lambda).

## 3. Middleware (`internal/shared/middleware`)

- `TokenVerifier.Verify(string) (token.Claims, error)` (era `(string, error)`).
- `RequireAuth` mantém o comportamento de 401 e passa a injetar também o papel.
  `UserID(ctx)` continua devolvendo o `sub`; novo `RoleFrom(ctx) (token.Role, bool)`.
- Novo `RequireRole(role token.Role)`: 403 `FORBIDDEN` (`httpx.Error`) quando o papel do
  contexto é outro. Sempre usado **depois** de `RequireAuth`.
- Novo `Chain(requireAuth, RequireRole(r))` helper (`RequireAuthWithRole(tokens, role)`),
  usado por `cmd/api/main.go` para montar `requireAdmin` e `requireCustomer`.

## 4. Composição (`cmd/api/main.go`)

- `requireAdmin` substitui o antigo `requireAuth` em **todos** os `RegisterRoutes` e rotas
  avulsas (BR9/BR10). Nenhuma feature muda a sua lista de rotas administrativas.
- `requireCustomer` é passado aos dois novos registradores:
  - `customer.RegisterSelfRoutes(mux, service, requireCustomer)` →
    `GET /api/v1/customer/me`;
  - `httpapi.RegisterCustomerRoutes(mux, useCases, requireCustomer)` →
    `GET /api/v1/customer/me/service-orders`,
    `GET /api/v1/customer/me/service-orders/{id}` (UUID ou código, como a rota admin; um
    `{id}` que não é nenhum dos dois → 404),
    `POST /api/v1/customer/me/service-orders/{id}/quote/approve`,
    `POST /api/v1/customer/me/service-orders/{id}/quote/reject` — as duas decisões aceitam
    **só UUID** (como `POST /api/v1/service-orders/{id}/quote/decision`, a rota de decisão
    existente que elas espelham); outro valor → 404.

## 5. Customer (`internal/features/customer`)

- `handler.me`: lê `middleware.UserID`, faz `uuid.Parse` (falha → 401, o token é de outro
  emissor), `service.Get`. `ErrNotFound` → 401 `UNAUTHORIZED` (mesmo tratamento do
  `/auth/me` para usuário inexistente). Resposta: o `Response` já existente.

## 6. Service order (`internal/features/service-order`)

- **Porta nova** em `usecase/ports.go`: `CustomerOrderLister.ListServiceOrdersByCustomer(ctx,
  customerID, page, pageSize) ([]*ServiceOrderListItem, int, error)` — todas as OS do
  cliente, todos os status, mais recentes primeiro (`opened_at DESC, code DESC`).
- `Queries.WithCustomerOrders(lister)`, `Queries.ListForCustomer`,
  `Queries.GetDetailForCustomer(ctx, customerID, id uuid.UUID)` e
  `Queries.GetDetailByCodeForCustomer(ctx, customerID, code int64)` — duas funções, como o
  par `GetDetail`/`GetDetailByCode` da rota admin; o handler decide pelo formato do `{id}`.
  Ambas devolvem `domain.ErrServiceOrderNotFound` quando `order.CustomerID != customerID`
  (BR11).
- `Quotes.DecideQuoteForCustomer(ctx, customerID, orderID, decision)`: carrega a OS,
  checa a posse (BR11) e chama o núcleo `decideQuote` (BR13).
- `adapter/httpapi/customer_handler.go`: os quatro handlers; respostas reaproveitam
  `ListResponse`, `DetailResponse` e `quoteDecisionResponse`.
- `adapter/postgres`: `ListServiceOrdersByCustomer` com query parametrizada.

## 7. Function (`automotive-workshop-lambda-auth`)

| Pacote | Responsabilidade |
|---|---|
| `internal/document` | cópia de `internal/shared/document` + testes (D19) |
| `internal/authn` | caso de uso: valida → busca → decide → emite token; erros `ErrInvalidDocument`, `ErrUnauthorized` |
| `internal/token` | emissão HS256 com `sub`, `role=customer`, `iat`, `exp` |
| `internal/store` | `CustomerFinder` em pgx (`SELECT id::text, status = 'ACTIVE' FROM customers WHERE document = $1`) |
| `internal/secrets` | resolve `JWT_SECRET`/`DATABASE_URL` do Secrets Manager (`*_SECRET_ARN`) ou do ambiente (dev) |
| `internal/httpapi` | `http.Handler` único (`POST /api/v1/auth/customer/login`) com envelope `{"error":{code,message}}` |
| `internal/lambdaadapter` | evento API Gateway HTTP API (payload 2.0) → `http.Handler` → resposta; `requestContext.requestId` vira `X-Correlation-ID` |
| `internal/app` | montagem comum (segredos, pool, serviço, logger JSON) |
| `cmd/lambda` | entrypoint da Lambda (`lambda.Start` com o adaptador) |
| `cmd/local` | o mesmo `http.Handler` em `net/http` para desenvolvimento e testes locais (`LISTEN_ADDR`, padrão `:8090`) |
| `terraform/` | função `provided.al2023` arm64 com a `LabRole`, na VPC (subnets do `infra-k8s`, security group do `infra-db`), segredos por nome; saídas `function_name`, `function_arn`, `invoke_arn` lidas pelo stack `edge` do `infra-k8s` |

Respostas: 200 `{access_token, token_type: "Bearer", expires_in: 3600}`; 400
`INVALID_DOCUMENT`; 401 `UNAUTHORIZED` "invalid credentials"; 405 para outro método; 500
`INTERNAL_ERROR`.

## 8. Testes

- `token`: papel no round-trip, recusa sem papel, papel desconhecido, `Generate` com papel
  inválido.
- `middleware`: 403 de `RequireRole`, papel injetado no contexto.
- `handlers_test/customer_auth_test.go` (integração): AC6–AC13 contra Postgres real.
- `usecase`: posse no detalhe e na decisão (404 para OS alheia), lista só do cliente.
- Lambda: unitários do caso de uso (fakes), do handler HTTP e do adaptador Lambda; teste de
  integração do `store` com `DATABASE_URL` (pula sem banco).
