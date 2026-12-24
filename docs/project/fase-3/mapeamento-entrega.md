# Mapeamento: entrega da Fase 3, o que foi implementado e o que falta

- **Repositórios:** `automotive-workshop-api`, `automotive-workshop-lambda-auth`, `automotive-workshop-infra-k8s`, `automotive-workshop-infra-db`
- **Branch:** `feature/fase-3-implementacao` (`automotive-workshop-api`); `main` e `develop` nos outros três
- **Tickets:** épico FP-56, cards FP-57 a FP-73 (F3-01 a F3-17)
- **PR:** [#52](https://github.com/Os-Fiapudos/automotive-workshop-api/pull/52), aberto para `develop`, com a CI verde
- **Relacionado:** [plano da Fase 3](plano.md), [governança dos repositórios](governanca-repositorios.md), [RFCs](../../architecture/rfcs/README.md), [ADRs](../../architecture/adrs/README.md)

> Levantamento de 2026-12-24, feito sobre o código entregue no PR #52 e nos três repositórios novos.
> Tudo o que está marcado como feito foi executado e validado localmente: testes, Docker Compose, um
> cluster `kind` e um Postgres 16 descartável. **Nada foi aplicado na AWS.** Os cards foram comentados
> e movidos no Jira em 2026-12-24 (coluna na tabela abaixo). As decisões de referência são as do PR #51 (`plano.md` §6.4, D1 a D21).

## 1. Situação por card

| Card | Título | Situação | Coluna no Jira | Onde |
|---|---|---|---|---|
| FP-57 (F3-01) | Decisões técnicas | Feito (PR #51) | Concluído | `plano.md` §6.4, `docs/architecture/rfcs/`, `docs/architecture/adrs/` |
| FP-58 (F3-02) | Repositórios e governança | Feito: repositórios, proteção da `main`, Environments, variáveis e convite do `soat-architecture`. Falta gravar as credenciais AWS da sessão | Em andamento | [seção 7](#7-o-que-falta) |
| FP-59 (F3-03) | Specs SDD | Feito | Em análise | `specs/cpf-authentication/`, `specs/observability/`, `specs/cloud-deployment/` |
| FP-60 (F3-04) | Cluster gerenciado com Terraform | Código feito. Falta aplicar na AWS | Em andamento | `automotive-workshop-infra-k8s/stacks/cluster/` |
| FP-61 (F3-05) | PostgreSQL gerenciado com Terraform | Código feito. Falta aplicar na AWS | Em andamento | `automotive-workshop-infra-db/terraform/` |
| FP-62 (F3-06) | Deploy da API no cluster e no banco | Código feito. Falta rodar na AWS | Em andamento | `scripts/deploy.sh`, `k8s/`, `.github/workflows/ci.yml` |
| FP-63 (F3-07) | Lambda de autenticação por CPF | Código feito. Falta aplicar na AWS | Em andamento | `automotive-workshop-lambda-auth` |
| FP-64 (F3-08) | API Gateway | Código feito. Falta aplicar na AWS | Em andamento | `automotive-workshop-infra-k8s/stacks/edge/` |
| FP-65 (F3-09) | Rotas sensíveis com o token de CPF | Feito | Em análise | [seção 2](#2-autenticação-por-cpf-e-papéis-f3-07-f3-08-f3-09) |
| FP-66 (F3-10) | Logs JSON, correlação, latência e traces | Feito | Em análise | [seção 3](#3-observabilidade-f3-10-f3-11-f3-12) |
| FP-67 (F3-11) | Sinais de OS e de integrações | Feito | Em análise | [seção 3](#3-observabilidade-f3-10-f3-11-f3-12) |
| FP-68 (F3-12) | Agente, uptime, alerta e dashboard | Código feito. Falta a conta do New Relic | Em andamento | `automotive-workshop-infra-k8s/stacks/observability/` |
| FP-69 (F3-13) | Justificativa do banco e diagramas ER | Feito | Em análise | `docs/architecture/banco-de-dados.md` |
| FP-70 (F3-14) | Diagramas, RFCs e ADRs | Feito. RFCs e ADRs ainda como Rascunho | Em análise | `docs/architecture/diagramas.md` |
| FP-71 (F3-15) | READMEs dos 4 repositórios | Feito | Em análise | `README.md` de cada repositório |
| FP-72 (F3-16) | Verificação em homologação e produção | Falta: depende da AWS | A fazer | [seção 7](#7-o-que-falta) |
| FP-73 (F3-17) | Vídeo e PDF | Falta: depende do F3-16 | A fazer | [seção 7](#7-o-que-falta) |

## 2. Autenticação por CPF e papéis (F3-07, F3-08, F3-09)

O token JWT (HS256) passou a ter o claim `role`, com os valores `admin` ou `customer` (D2, ADR-001). A Lambda emite o token do cliente e a API só valida. As duas usam o mesmo `JWT_SECRET` (D4, D19).

| O que é | Caminho |
|---|---|
| Claim `role` e constantes `RoleAdmin`/`RoleCustomer` | `internal/shared/token/token.go` |
| Middleware por papel, com 403 `FORBIDDEN` no envelope `httpx` | `internal/shared/middleware/auth.go` (`RequireAuthWithRole`, linha 82) |
| Aplicação dos papéis nas rotas | `cmd/api/main.go` (linhas 105-106) |
| `GET /api/v1/customer/me` | `internal/features/customer/self_handler.go` (linha 20) |
| Listar e detalhar as próprias OS, aprovar e reprovar o próprio orçamento | `internal/features/service-order/adapter/httpapi/customer_handler.go` (linhas 26-29) |
| Casos de uso restritos ao dono | `internal/features/service-order/usecase/queries.go`, `quotes.go` |
| Consulta das OS por cliente | `internal/features/service-order/adapter/postgres/query_repository.go` |
| Lambda: `POST /api/v1/auth/customer/login` | `automotive-workshop-lambda-auth/internal/httpapi/httpapi.go` (linha 18) |
| Rota da Lambda no API Gateway | `automotive-workshop-infra-k8s/stacks/edge/main.tf` |

### Regras implementadas

| # | Regra |
|---|---|
| R1 | Todas as rotas JWT que já existiam exigem `role=admin`. Um token `customer` recebe 403. |
| R2 | As rotas `/api/v1/customer/me*` exigem `role=customer`. Um token `admin` recebe 403. |
| R3 | O cliente sai do `sub` do token, nunca de um parâmetro. A OS de outro cliente responde 404. |
| R4 | Na Lambda, um documento inválido recebe 400 `INVALID_DOCUMENT`. Cliente inexistente e cliente inativo recebem o mesmo 401 `UNAUTHORIZED`, para não revelar se o CPF existe. |
| R5 | A resposta da Lambda é `{access_token, token_type, expires_in: 3600}`. |
| R6 | O usuário de banco da Lambda só tem `SELECT` em `customers`. |
| R7 | Nenhum log registra CPF/CNPJ, token ou senha. |

## 3. Observabilidade (F3-10, F3-11, F3-12)

| O que é | Caminho |
|---|---|
| Logger JSON (`log/slog`) com o correlation id em cada linha | `internal/shared/observability/logger.go` |
| `X-Correlation-ID`: lido ou gerado, devolvido na resposta | `internal/shared/observability/correlation.go`, `middleware.go` |
| Log de acesso com rota, status e latência | `internal/shared/observability/middleware.go` (`HTTPMiddleware`, linha 19) |
| Traces OpenTelemetry (OTLP/HTTP), desligados sem `OTEL_EXPORTER_OTLP_ENDPOINT` | `internal/shared/observability/tracing.go` |
| `GET /ready`, que faz ping no banco (`/health` continua sem tocar no banco) | `internal/shared/observability/readiness.go`, `cmd/api/main.go` (linha 158) |
| Porta dos sinais de negócio (`Signals`) | `internal/features/service-order/usecase/signals.go` |
| Eventos de OS criada, mudança de status, falha de integração e falha de processamento | `internal/features/service-order/adapter/telemetry/slog.go` |
| Captura das falhas HTTP lendo o código de erro da resposta | `internal/features/service-order/adapter/httpapi/observe.go` |
| Collector local (profile `observability`) | `tools/otel/collector.yaml`, `docker-compose.yml` |
| Swagger UI em `GET /docs` (D17) | `internal/shared/apidocs/apidocs.go` |
| Dashboard, alertas e monitor de `/ready` no New Relic | `automotive-workshop-infra-k8s/stacks/observability/main.tf` |
| Agente do New Relic no cluster (`nri-bundle`, opcional) | `automotive-workshop-infra-k8s/stacks/cluster/newrelic.tf` |

Os alertas que já estão no Terraform:

| Alerta | Limite padrão |
|---|---|
| Respostas 5xx | 1 ou mais em 5 min |
| Respostas 409 | 10 ou mais em 5 min |
| Falhas no envio de e-mail (Resend) | 3 ou mais em 15 min |
| Monitor de `/ready` | 2 falhas seguidas |

## 4. Infraestrutura e deploy (F3-04, F3-05, F3-06, F3-08)

O `infra/` (Terraform do cluster `kind` local) saiu da API (D14) e continua disponível no histórico, em `4a76d16`. A infraestrutura da nuvem ficou nos repositórios novos.

| Repositório | Conteúdo | State no S3 |
|---|---|---|
| `automotive-workshop-infra-k8s` | `stacks/cluster`: VPC (2 AZs, 1 NAT), EKS 1.35 com a LabRole, node group `t3.medium` (2 a 4), metrics-server, namespaces com PSS `restricted`, segredos da aplicação no Secrets Manager | `infra-k8s/cluster.tfstate` |
| | `stacks/edge`, um por ambiente: NLB interno → NodePort, VPC link, API Gateway HTTP com throttling e log de acesso, rota opcional da Lambda | `infra-k8s/edge-<env>.tfstate` |
| | `stacks/observability`, um por ambiente: recursos do New Relic | `infra-k8s/observability-<env>.tfstate` |
| `automotive-workshop-infra-db` | RDS PostgreSQL 16 (`db.t3.micro`, criptografado, privado, `rds.force_ssl=1`), security groups do banco e da Lambda, segredos por ambiente, script que cria bancos e usuários | `infra-db/database.tfstate` |
| `automotive-workshop-lambda-auth` | Função Go (`provided.al2023`, arm64) e o Terraform dela | `lambda-auth/<env>.tfstate` |

Na API:

| O que é | Caminho |
|---|---|
| Deploy por ambiente (`homologacao`, `producao`, `local`). Etapas: check → kubeconfig → config → migração → bootstrap → rollout → smoke → evidência | `scripts/deploy.sh` (funções `stage_*`, linhas 473-671) |
| Smoke autenticado, que também testa `/ready` e `/docs` | `scripts/deploy-smoke.sh` |
| Service NodePort (30080 em homologação, 30081 em produção) e readiness em `/ready` | `k8s/service.yaml`, `k8s/deployment.yaml` |
| CI: `publish` a partir de `develop`/`main`; `deploy` só roda com `CLOUD_DEPLOY_ENABLED=true`, senão roda `deploy-skipped` | `.github/workflows/ci.yml` (linhas 151, 199 e 264) |
| Validação dos manifests (kubeconform) e dos scripts (shellcheck) | `scripts/iac-validate.sh`, `.github/workflows/iac.yml` |

Ambientes: `develop` → `homologacao` e `main` → `producao`, cada um com seu namespace, banco e usuário de banco no mesmo RDS e no mesmo cluster.

## 5. Documentação (F3-03, F3-13, F3-14, F3-15)

| O que é | Caminho |
|---|---|
| Specs SDD da Fase 3, com os desvios e o status registrados no `tasks.md` | `specs/cpf-authentication/`, `specs/observability/`, `specs/cloud-deployment/` |
| Justificativa do banco, diagrama ER, relacionamentos e índices | `docs/architecture/banco-de-dados.md` |
| Diagrama de componentes e as sequências de login por CPF e de abertura de OS | `docs/architecture/diagramas.md` |
| README da API com a seção da Fase 3 | `README.md` |
| READMEs dos repositórios novos, cada um com diagrama | `README.md` em cada repositório |
| Contexto permanente atualizado | `CLAUDE.md`, `specs/architecture.md` (decisão 23), `k8s/README.md` |
| Relatório de segurança, com o adendo da Fase 3 | `docs/security/security-report.md` §7.1 |
| Roteiro de governança dos repositórios (comandos `gh`) | `docs/project/fase-3/governanca-repositorios.md` |

## 6. Validação feita

| Verificação | Resultado |
|---|---|
| `go build`, `go vet` e `go test ./...`, com os testes de integração contra Postgres (Go 1.26.12) | Passam |
| `scripts/coverage.sh` (mínimo de 80%) | service-order 84,2%, product 88,3%, tracking 83,6% |
| `scripts/security-scan.sh` | gosec sem problemas, govulncheck sem vulnerabilidades |
| `scripts/iac-validate.sh` e shellcheck | Passam |
| Deploy completo num cluster `kind` | Funciona de ponta a ponta. Com a senha do banco errada, a migração falha e o rollout fica bloqueado |
| Lambda contra a API local | R1 a R5 confirmadas |
| Script de bancos e usuários num Postgres 16 descartável, com um master sem superusuário (igual ao do RDS) | Roda duas vezes sem erro, as migrations aplicam, o usuário da Lambda só lê `customers` e um ambiente não acessa o banco do outro |
| `terraform validate` nos três repositórios de infraestrutura | Passa |
| CI do PR #52 e dos três repositórios novos (`main` e `develop`) | Verde |

## 7. O que falta

### Pendências

Resolvidos em 2026-12-24 e fora da lista: a governança do GitHub (F1), o bucket de state (F3,
agora criado pelo job `cluster`) e as variáveis de repositório (F5). Ver
[governança dos repositórios](governanca-repositorios.md).

| # | Pendência | Card | Quem | Recomendação |
|---|---|---|---|---|
| F2 | Gravar as credenciais da sessão do Learner Lab nos Environments | F3-04 a F3-08 | Time | `automotive-workshop-infra-k8s/scripts/set-aws-credentials.sh`, no início de cada sessão (expiram em cerca de 4 h) |
| F4 | Confirmar região, versão do EKS e permissões da LabRole | F3-04 | Time | `us-east-1` e EKS 1.35 (os valores do código). O primeiro `apply` confirma a LabRole |
| F6 | Dar acesso do cluster à imagem no GHCR | F3-06 | Time | Tornar o pacote público depois do primeiro publish. O `first-deploy.sh` para e mostra o link quando precisa |
| F7 | Conta e chaves do New Relic; revisar os limites dos alertas | F3-12 | Time | Só se forem mostrar o painel no vídeo. Manter os limites da seção 3 até haver tráfego real |
| F8 | Chave do Resend, se for usar o e-mail de orçamento | F3-11 | Time | Sem chave, o envio fica desligado e a API sobe normalmente |
| F9 | Revisar as RFCs e os ADRs e mudar o estado de Rascunho | F3-14 | Time | Revisar junto com o PR #52 |
| F10 | Revisar e fazer o merge do PR #52 na `develop` | Todos | Time | É pré-requisito do primeiro deploy: o `first-deploy.sh` confere |
| F11 | Fazer o primeiro deploy e verificar homologação e produção | F3-16 | Time | `automotive-workshop-infra-k8s/scripts/first-deploy.sh`, depois de F2 e F10 |
| F12 | Gravar o vídeo e entregar o PDF | F3-17 | Time | [Roteiro do vídeo](roteiro-video.md) e [rascunho do PDF](entrega.md): falta só o link do vídeo e os endpoints |
| F13 | Mover cada card para Concluído quando a pendência dele fechar | Todos | Time | Os cards em "Em análise" vão para Concluído com o merge do PR #52; os de infraestrutura, depois do apply na AWS |
| F14 | Destravar a `main` da API (`lock_branch`) e fazer o merge `develop` → `main` | F3-06, F3-16 | Time | Sem isso, produção não recebe a Fase 3: a `main` da API é somente leitura. Depois do merge, `scripts/first-deploy.sh api` faz o deploy de produção |

### Ordem do primeiro deploy

Cada passo lê o state do anterior, então a ordem é obrigatória. O
`automotive-workshop-infra-k8s/scripts/first-deploy.sh` segue esta ordem sozinho, disparando
as workflows dos quatro repositórios e esperando cada uma; se uma falhar, ele mostra o link e
o comando para retomar daquela etapa:

```
infra-k8s/cluster (+ bucket de state) → infra-db + criação de bancos e usuários → lambda-auth
  → infra-k8s/edge → deploy da API → criação de bancos e usuários de novo
```

A criação de bancos e usuários roda duas vezes porque a tabela `customers` só existe depois que a migração da API roda. Só então dá para conceder o `SELECT` ao usuário da Lambda. O stack `observability` (New Relic) entra quando `NEW_RELIC_ENABLED=true`, junto com o edge.

## Fora do escopo

- **Permissões entre administradores:** qualquer token `admin` acessa todas as rotas de admin. A Fase 3 só separa `admin` de `customer`.
- **Envelope de erro único:** a escolha entre `httpx` e `apierror` continua em aberto (CLAUDE.md §8). As rotas novas do cliente usam o `apierror`, como o resto de `customer` e `service-order`; só o 401/403 do middleware sai no `httpx`.
- **Migrar o `auth` para Clean Architecture:** continua como dívida técnica registrada.

## Pontos de atenção

- **Credenciais do Learner Lab:** expiram em cerca de 4 h. Um deploy pela CI com credenciais vencidas falha na etapa de kubeconfig. Renovar o Environment antes de rodar.
- **`main` da API travada:** a proteção tem `lock_branch` ligado (já estava assim antes da Fase 3). Nenhum PR entra na `main` até o time destravar (F14).
- **`soat-architecture`:** o convite foi enviado nos quatro repositórios em 2026-12-24 e só vale depois que ele aceitar. Conferir antes de enviar o PDF.
- **Desvios das specs, registrados nelas:**
  - As falhas HTTP são capturadas lendo o código de erro da resposta (`observe.go`), e não por uma mudança em cada handler.
  - O endpoint OTLP fica no Secret, e não no ConfigMap.
  - Os recursos do New Relic ficaram num stack próprio, para o edge poder subir sem a conta.
  - O `k8s-evidence.sh` foi adaptado em vez de removido.
- **Correções na Lambda:** o primeiro push da Lambda falhou no govulncheck por causa do `golang.org/x/text` v0.29.0, uma dependência indireta do pgx. A Lambda já está na v0.45.0 e a API na v0.44.0, as duas sem vulnerabilidades. No mesmo push, os scripts dos três repositórios novos foram corrigidos para executáveis.
- **Senhas do seed:** são públicas. Os ambientes da nuvem não usam o seed. O primeiro admin é criado pelo `bootstrap-admin` com a senha gerada no Secrets Manager (`automotive-workshop/<env>/app`).
