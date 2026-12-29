# Tasks — Autenticação por CPF/CNPJ e papéis no JWT

| # | Tarefa | Requisitos | Situação |
|---|---|---|---|
| T1 | `token`: `Role`, `Claims`, `Generate(subject, role)`, `Verify` exigindo `role` | BR7, BR8 | ✅ |
| T2 | `middleware`: `Verify` com claims, `RoleFrom`, `RequireRole`, `RequireAuthWithRole` | BR9 | ✅ |
| T3 | `auth`: login emite `role=admin` | BR8 | ✅ |
| T4 | `cmd/api`: `requireAdmin` em todas as rotas JWT; `requireCustomer` nas rotas novas | BR9–BR12 | ✅ |
| T5 | `customer`: `GET /api/v1/customer/me` | BR11 | ✅ |
| T6 | `service-order`: porta, use cases e rotas `/customer/me/service-orders*` | BR11, BR13 | ✅ |
| T7 | Testes unitários e de integração (AC6–AC13) | AC6–AC13 | ✅ `internal/handlers_test/customer_auth_test.go`, `usecase/signals_test.go`, `httpapi/observe_test.go` |
| T8 | `docs/api/openapi.yaml`: esquema `customerBearerAuth`, rotas novas, 403 | — | ✅ |
| T9 | Repositório `automotive-workshop-lambda-auth`: código, testes, Terraform, pipeline | BR1–BR6, AC1–AC5 | ✅ local — testes unitários e de integração (banco do seed) passam; E2E com a API local: 400/401/200, token aceito em `/customer/me*` e recusado (403) nas rotas admin; `terraform validate`; zip de 4,5 MB. Repositório só local (sem commit nem remote) |
| T10 | Publicar a function na AWS e expor a rota no gateway | R03, R08 | ⏳ depende da AWS (F3-02/F3-04/F3-05) |
| T11 | Confirmar com o time os itens de §6 da requirements | — | ⏳ time |

Legenda (revisado em 2026-12-24, ao fim da implementação): ✅ implementado e validado localmente · ⏳ depende da AWS ou do time.
