# Plano da Fase 3 — Tech Challenge 13SOAT

## Aderência atual à Fase 3

```
GERAL                       [███████████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░]  22%

Autenticação e API Gateway  [██████░░░░░░░░░░░░░░]  30%   (R01–R03)
Repositórios e CI/CD        [██░░░░░░░░░░░░░░░░░░]  10%   (R04–R06)
Infraestrutura obrigatória  [████░░░░░░░░░░░░░░░░]  20%   (R07–R11)
Monitoramento/Observ.       [████░░░░░░░░░░░░░░░░]  22%   (R12–R14)
Documentação da Arquitetura [██████░░░░░░░░░░░░░░]  30%   (R15–R19)
Entregáveis                 [████░░░░░░░░░░░░░░░░]  20%   (R20–R24)
```

Cálculo: 34 itens verificáveis (os requisitos R01–R24 com os subitens R03a–c, R06a–c, R13a–e e
R14a–c contados separadamente), pontuados pela seção 2: ✅ = 1, 🟡 = 0,5, ❌ = 0.
Resultado: 0 ✅, 15 🟡 e 19 ❌ → 7,5 / 34 ≈ **22%**. Como o 🟡 vale metade, o número é uma
estimativa de ponto de partida, não de esforço restante. Atualize-o junto com a seção 2.

Fonte única dos requisitos: [`docs/project/fase-3/enunciado.pdf`](enunciado.pdf).
Estado do repositório analisado: `main` em `edaa0ab` (2026-12-01).

Legenda de situação: ✅ atende · 🟡 atende parcialmente · ❌ não atende.
Dúvidas do PDF estão na seção 6 (identificadas como **D1**, **D2**, …) e **devem ser decididas antes
da etapa do plano que as referencia** — D6, D7 (branches), D9 e D11 foram respondidas pelo código (seção 6.1);
**as demais foram decididas pelo time em 2026-12-16 (seção 6.4, F3-01)**.

---

## 1. Requisitos da Fase 3 (conforme o PDF)

### 1.1 Autenticação e API Gateway
- **R01** — Implementar um API Gateway (ex.: AWS API Gateway, Kong, Traefik ou outro).
- **R02** — Proteger rotas sensíveis da aplicação com autenticação via CPF.
- **R03** — Criar uma Function Serverless para:
  - **R03a** — validar o CPF do cliente;
  - **R03b** — consultar a existência e o status do cliente na base de dados;
  - **R03c** — gerar e devolver um token (JWT) válido para consumo das APIs protegidas.

### 1.2 Estrutura de Repositórios e CI/CD
- **R04** — Organizar o projeto em quatro repositórios separados:
  1. Lambda (Function Serverless);
  2. Infraestrutura Kubernetes (Terraform);
  3. Infraestrutura do Banco de Dados Gerenciado (Terraform);
  4. Aplicação principal executando em Kubernetes.
- **R05** — Cada repositório com CI/CD implementado (GitHub Actions, GitLab CI etc.), com deploy automático para a nuvem.
- **R06** — Regras de proteção:
  - **R06a** — branch `main`/`master` protegida (sem commits diretos);
  - **R06b** — uso obrigatório de Pull Requests para merge;
  - **R06c** — deploy automático das branches de homologação e produção.

### 1.3 Infraestrutura obrigatória (livre escolha de nuvem)
- **R07** — API Gateway para controle e roteamento.
- **R08** — Function Serverless para autenticação.
- **R09** — Banco de Dados Gerenciado (PostgreSQL, MySQL, SQL Server etc.).
- **R10** — Cluster Kubernetes com escalabilidade.
- **R11** — Terraform para provisionamento.

### 1.4 Monitoramento e Observabilidade
- **R12** — Integração com Datadog ou New Relic (escolha livre).
- **R13** — Monitorar:
  - **R13a** — latência das APIs;
  - **R13b** — consumo de recursos do Kubernetes (CPU, memória);
  - **R13c** — healthchecks e uptime;
  - **R13d** — alertas para falhas no processamento de ordens de serviço;
  - **R13e** — logs estruturados (JSON), incluindo correlação entre requisições.
- **R14** — Expor dashboards com:
  - **R14a** — volume diário de ordens de serviço;
  - **R14b** — tempo médio de execução por status (Diagnóstico, Execução, Finalização);
  - **R14c** — erros e falhas nas integrações.

### 1.5 Documentação da Arquitetura
- **R15** — Diagrama de Componentes (visão de nuvem, APIs, banco e monitoramento).
- **R16** — Diagrama de Sequência para o fluxo de autenticação e abertura de ordens de serviço.
- **R17** — RFCs para decisões técnicas relevantes (ex.: escolha da nuvem, do banco e da estratégia de autenticação).
- **R18** — ADRs para decisões arquiteturais permanentes (ex.: padrão de comunicação, uso de HPA).
- **R19** — Justificativa formal para a escolha do banco de dados e ajustes no modelo relacional, com diagramas ER e explicação dos relacionamentos.

### 1.6 Entregáveis
- **R20** — 4 repositórios separados com código, CI/CD e instruções claras no `README.md`.
- **R21** — Todos os repositórios incluem: Dockerfiles (quando aplicável); pipelines de CI/CD funcionais; links para os deploys ativos (se aplicável).
- **R22** — `README.md` de cada repositório com: descrição clara do propósito; tecnologias utilizadas; passos para execução e deploy; diagrama da arquitetura específica daquele repositório; link para o Swagger/Postman das APIs.
- **R23** — Vídeo (YouTube ou Vimeo, público ou não listado, até 15 min) demonstrando: autenticação com CPF; execução da pipeline CI/CD; deploy automatizado; consumo das APIs protegidas; dashboard de monitoramento com análise ao vivo; logs e traces em execução.
- **R24** — PDF único no Portal do Aluno com: links dos 4 repositórios; link do vídeo; links das documentações; confirmação do usuário `soat-architecture` adicionado a todos os repositórios.

> Contexto do PDF que **não** consta em "Requisitos obrigatórios": a seção "Desafio" cita
> "soluções serverless para autenticação **e notificações**" e "melhorar (...) a modelagem do banco
> (...) garantindo consistência e performance". Ver **D16** e **D12**.

---

## 2. Situação atual

| Req. | Situação | Evidência no repositório |
|---|---|---|
| R01 / R07 | ❌ | Nenhum gateway. O tráfego chega direto ao `Service` da API ([k8s/service.yaml](../../../k8s/service.yaml)); localmente, à porta 8080 do Compose. |
| R02 | ❌ | Toda rota protegida usa JWT do **login administrativo** (e-mail/senha na tabela `users`) — [internal/features/auth/](../../../internal/features/auth/), [cmd/api/main.go](../../../cmd/api/main.go). Não há autenticação por CPF. [middleware.RequireAuth](../../../internal/shared/middleware/auth.go) aceita qualquer token assinado com `JWT_SECRET` e injeta o `sub` como "user id". |
| R03a | 🟡 | A validação de CPF/CNPJ existe, mas dentro da API, em `internal/shared/document` (pacote `internal/`, não importável por outro repositório). Não há function. |
| R03b | 🟡 | O dado existe: `customers.document` (índice único `ux_customers_document`), `customers.status` `ACTIVE`/`INACTIVE` ([model.go](../../../internal/features/customer/model.go), [docs/data-model/schema.sql](../../../docs/data-model/schema.sql)). A consulta não existe fora da API. |
| R03c | 🟡 | A emissão de JWT HS256 existe em [internal/shared/token/token.go](../../../internal/shared/token/token.go) (`sub` = id do usuário admin, `exp` = TTL), só para administradores e só dentro da API. |
| R04 / R20 | ❌ | Monorepo único `Os-Fiapudos/automotive-workshop-api` contendo app, `infra/` e `k8s/`. |
| R05 | 🟡 | O [ci.yml](../../../.github/workflows/ci.yml) tem build, testes, cobertura, migrations, segurança, imagem e publish no GHCR. O `deploy` é **efêmero** (kind dentro do runner, destruído ao fim, `environment: ci-ephemeral`, [scripts/deploy.sh](../../../scripts/deploy.sh)) e **não chega a uma nuvem**. O [iac.yml](../../../.github/workflows/iac.yml) só faz validação estática. |
| R06a / R06b | ❌ (não verificável pelo código) | É configuração do GitHub. O histórico mostra merges por PR (`#45`–`#48`), mas não há evidência de branch protection. |
| R06c | ❌ | O deploy roda apenas em `push` na `main` ou `workflow_dispatch`. Não existe ambiente de homologação nem de produção persistente. Já existe a branch `develop`. |
| R08 | ❌ | Não há function serverless. |
| R09 | ❌ | Postgres roda como `StatefulSet` dentro do cluster ([infra/postgres.tf](https://github.com/Os-Fiapudos/automotive-workshop-api/blob/4a76d16/infra/postgres.tf)); localmente, no Compose. |
| R10 | 🟡 | O HPA existe (`minReplicas: 2`, `maxReplicas: 8`, CPU 70%, memória 80%, [k8s/hpa.yaml](../../../k8s/hpa.yaml)), com metrics-server ([infra/metrics-server.tf](https://github.com/Os-Fiapudos/automotive-workshop-api/blob/4a76d16/infra/metrics-server.tf)), mas o cluster é **kind local** com 1 nó ([infra/cluster.tf](https://github.com/Os-Fiapudos/automotive-workshop-api/blob/4a76d16/infra/cluster.tf)), não um cluster em nuvem. |
| R11 | 🟡 | Já há Terraform em [infra/](https://github.com/Os-Fiapudos/automotive-workshop-api/tree/4a76d16/infra), mas com backend local e provider `tehcyx/kind`. Não provisiona nuvem. |
| R12 | ❌ | Nenhuma integração com Datadog ou New Relic. |
| R13a | ❌ | Não há métrica nem APM de latência. |
| R13b | 🟡 | O metrics-server fornece CPU e memória ao HPA ([k8s/load-test/](../../../k8s/load-test/), [scripts/k8s-evidence.sh](../../../scripts/k8s-evidence.sh)), mas nada é enviado a uma ferramenta de monitoramento. |
| R13c | 🟡 | `GET /health` existe ([cmd/api/main.go](../../../cmd/api/main.go)), com startup/readiness/liveness probes ([k8s/deployment.yaml](../../../k8s/deployment.yaml)) e `HEALTHCHECK` no [Dockerfile](../../../Dockerfile). Não há monitoramento externo de uptime. |
| R13d | ❌ | Não há alertas. Hoje as falhas aparecem apenas em `log.Printf`. |
| R13e | ❌ | Os logs são texto livre (`log.Printf`): [cmd/api/main.go](../../../cmd/api/main.go), [auth/handler.go](../../../internal/features/auth/handler.go), [service-catalog/handler.go](../../../internal/features/service-catalog/handler.go), [usecase/quotes.go](../../../internal/features/service-order/usecase/quotes.go), [httpx/respond.go](../../../internal/shared/httpx/respond.go), [cmd/bootstrap-admin](../../../cmd/bootstrap-admin/main.go). Não há middleware de log de requisição nem request/correlation ID. |
| R14a | 🟡 (só os dados) | `service_orders` tem as datas de abertura. Não há dashboard. |
| R14b | 🟡 (só os dados) | `service_order_history` grava `occurred_at`, `previous_status` e `new_status` em cada transição (7 `INSERT`s em `adapter/postgres`). Existe o endpoint `GET /api/v1/service-orders/metrics/average-execution-time` ([specs/service-order-metrics/](../../../specs/service-order-metrics/)), mas ele mede o tempo **por serviço** (`audit_services`), não **por status**. Não há dashboard. |
| R14c | ❌ | As integrações existentes (e-mail via Resend em [adapter/notifier/resend.go](../../../internal/features/service-order/adapter/notifier/resend.go); webhook externo de decisão do orçamento; atualização de status pelo n8n em [tools/n8n/](../../../tools/n8n/)) não geram métrica nem dashboard. |
| R15 | 🟡 | Há o desenho dos componentes e da infraestrutura local no [README.md](../../../README.md) (seção Fase 2) e [docs/architecture/architecture-dependency-map.md](../../../docs/architecture/architecture-dependency-map.md). Não há visão de nuvem, gateway, function, banco gerenciado nem monitoramento. |
| R16 | ❌ | Não há diagrama de sequência de autenticação + abertura de OS. |
| R17 | ❌ | Não há RFCs. |
| R18 | 🟡 | Existe um log de decisões pontual ([docs/architecture/f2-us01-decision-log.md](../../../docs/architecture/f2-us01-decision-log.md)) e decisões espalhadas em `specs/*/design.md` e [specs/architecture.md](../../../specs/architecture.md). Não há ADRs formais (ex.: HPA, padrão de comunicação). |
| R19 | 🟡 | O modelo está documentado ([docs/data-model/entities.md](../../../docs/data-model/entities.md), [docs/data-model/schema.sql](../../../docs/data-model/schema.sql), [migrations/](../../../migrations/)), com índices de FK e de consultas frequentes. Faltam a justificativa formal da escolha do banco, a justificativa dos ajustes no modelo e os diagramas ER. |
| R21 | 🟡 | O repositório atual tem [Dockerfile](../../../Dockerfile) e pipeline funcional. Os outros 3 não existem, e não há link de deploy ativo (o ambiente é efêmero). |
| R22 | 🟡 | O [README.md](../../../README.md) atual tem propósito, tecnologias e passos locais. Faltam o deploy em nuvem, o diagrama específico do repositório já dividido e o link do Swagger/Postman ([docs/api/openapi.yaml](../../../docs/api/openapi.yaml) e [docs/api/postman-collection.json](../../../docs/api/postman-collection.json) existem, mas o Swagger UI só roda localmente). |
| R23 | ❌ | Não gravado (o vídeo da Fase 2 não cobre os itens da Fase 3). |
| R24 | ❌ | Não entregue. A pendência do `soat-architecture` já estava aberta na Fase 2 ([README.md](../../../README.md), "Pendências"). |

---

## 3. Mudanças necessárias

Nomes de repositório abaixo são provisórios (**D13**). "Repo App" = este repositório.

### 3.1 Repo Lambda (novo) — R03, R04, R05, R08, R21, R22
| Ação | Item |
|---|---|
| Criar | Handler da function: recebe o CPF → normaliza e valida os dígitos (R03a) → consulta `customers` por `document` e verifica `status` (R03b) → emite um JWT aceito pelas rotas protegidas (R03c). As respostas para CPF inválido, cliente inexistente e cliente `INACTIVE` dependem de **D20**. |
| Criar | Validação de CPF própria do repositório. Não dá para importar `internal/shared/document` (pacote `internal/`), então o algoritmo é portado com os mesmos casos de teste (**D19**). |
| Criar | Acesso ao banco gerenciado com query parametrizada (CLAUDE.md §13), credenciais e segredo do JWT vindos de um secret store da nuvem (nunca no código). |
| Criar | Testes unitários (CPF, cliente inexistente, cliente inativo, token emitido e verificável). |
| Criar | Terraform da function (runtime, IAM mínimo, rede para alcançar o banco, variáveis e segredos) e a integração com o API Gateway, se o gateway ficar neste repositório (**D5**). |
| Criar | Workflow de CI/CD: teste → build/pacote → deploy em homologação (`develop`) e produção (`main`) — D7. |
| Criar | `Dockerfile` apenas se o empacotamento for por imagem (R21, "quando aplicável"). |
| Criar | `README.md` completo (R22), com o diagrama do fluxo da function. |
| Configurar | Logs JSON com correlação (R13e) e envio à ferramenta escolhida (R12), cobrindo também as falhas da function, que é uma das integrações de R14c (D11). |

### 3.2 Repo Infra Kubernetes (novo, a partir de `infra/`) — R04, R05, R10, R11, R13b
| Ação | Item |
|---|---|
| Mover / adaptar | `infra/{providers,versions,variables,outputs,namespace,metrics-server}.tf`: trocar o provider `tehcyx/kind` pelo cluster gerenciado da nuvem escolhida (**D1**), com node group e rede (VPC/subnets). |
| Remover | `infra/cluster.tf` (kind) e `infra/postgres.tf` (o banco passa para o repositório próprio, R09). |
| Criar | Backend remoto do state (hoje é local) e separação homologação/produção (isolamento em aberto — **D7**). |
| Criar | API Gateway (R01/R07) roteando para a API no cluster e para a function de autenticação, se ficar neste repositório (**D5**), e a validação do JWT no gateway, se essa for a decisão (**D4**). |
| Criar | Instalação do agente Datadog ou New Relic no cluster via Terraform/Helm (R12, R13b, R13c). |
| Manter | metrics-server, que o HPA da app usa (R10). Avaliar **D15**. |
| Criar | Workflow: `fmt`/`validate`/`plan` em PR; `apply` em homologação e produção por branch (R05, R06c). Substitui a parte de `infra/**` do [iac.yml](../../../.github/workflows/iac.yml). |
| Criar | `README.md` completo (R22), com o diagrama da infraestrutura do cluster. |
| Contrato | Outputs consumidos pelo Repo App (nome do cluster, namespace, endpoint) e pelo Repo DB (rede). Hoje esse contrato está em [specs/ci-cd-pipeline/design.md](../../../specs/ci-cd-pipeline/design.md) §9 e precisa ser reescrito para repositórios separados. |

### 3.3 Repo Infra Banco Gerenciado (novo) — R04, R05, R09, R11
| Ação | Item |
|---|---|
| Criar | Terraform da instância PostgreSQL 16 gerenciada (mesma versão do [docs/data-model/schema.sql](../../../docs/data-model/schema.sql)), subnet group, security group (acesso só do cluster e da function), backup, `sslmode` exigido (CLAUDE.md §13) e segredo da senha. |
| Criar | Outputs (endpoint, nome do secret) para o Repo App e o Repo Lambda. |
| Fora deste repo | As migrations (`migrations/` + `golang-migrate`) continuam no Repo App, como Job no deploy da app (D6, respondida). |
| Criar | Workflow: `plan` em PR; `apply` em homologação e produção por branch. |
| Criar | `README.md` completo (R22), com o diagrama do banco e da rede. Os diagramas ER (R19) podem ficar aqui ou na documentação central (**D13**). |

### 3.4 Repo App (este repositório) — R02, R04, R05, R06c, R12–R14, R21, R22
**Remover / mover**
- `infra/` → Repos Infra K8s e DB (3.2/3.3).
- Partes do CI que só existem para o ambiente efêmero com kind: o job `deploy` do [ci.yml](../../../.github/workflows/ci.yml), as fases `infra`/`destroy` de [scripts/deploy.sh](../../../scripts/deploy.sh) e a parte `infra/**` de [scripts/iac-validate.sh](../../../scripts/iac-validate.sh) e do [iac.yml](../../../.github/workflows/iac.yml) — **D14**.

**Alterar — autenticação (R02)**
- [internal/shared/middleware/auth.go](../../../internal/shared/middleware/auth.go) e [internal/shared/token/token.go](../../../internal/shared/token/token.go): aceitar o JWT emitido pela function. A forma depende de **D2**/**D4** (o mesmo segredo HS256 vindo do secret store, ou a validação delegada ao gateway).
- [cmd/api/main.go](../../../cmd/api/main.go) e os `RegisterRoutes` das features: aplicar a proteção por CPF às rotas definidas como "sensíveis" (**D2**). Atenção: `GET /api/v1/auth/me` hoje consulta a tabela `users` com o `sub` do token, então um token de cliente nessa rota precisa de definição.
- **Risco (D4):** hoje `token.Verify` aceita qualquer token HS256 válido com `sub`, e não há perfis de acesso. Um token de cliente assinado com o mesmo `JWT_SECRET` passaria em todas as rotas protegidas, inclusive as administrativas. A mudança precisa tornar o token de cliente distinguível e restringi-lo às rotas definidas em D2.
- [docs/api/openapi.yaml](../../../docs/api/openapi.yaml): esquema de segurança do token de cliente e as rotas afetadas.

**Criar / alterar — observabilidade (R12, R13, R14)**
- Logs JSON: substituir os `log.Printf` (arquivos listados em R13e na seção 2) por `log/slog` com `JSONHandler` (stdlib, sem dependência nova).
- Novo middleware HTTP em `internal/shared/` (ex.: `internal/shared/observability/`): gera ou propaga o request/correlation ID (header vindo do gateway, quando houver), injeta no contexto e nos logs, e registra método, rota, status e latência por requisição (R13a, R13e).
- APM/traces (exigido pelo vídeo, R23 "logs e traces"): SDK do Datadog, do New Relic ou OpenTelemetry. **É uma dependência nova**, que precisa de alinhamento (CLAUDE.md §12) — **D8**.
- Eventos para os dashboards: na transição de status da OS (os 7 pontos que gravam `service_order_history` em `internal/features/service-order/adapter/postgres/`, ou o use case correspondente), emitir métrica ou log estruturado com o status anterior, o novo e a duração no status anterior (R14b; Diagnóstico = `IN_DIAGNOSIS`, Execução = `IN_PROGRESS`, Finalização = `COMPLETED` — D9), e a criação de OS (R14a).
- Falhas de integração (R14c, D11): log estruturado e métrica nos pontos de erro do Resend ([usecase/quotes.go](../../../internal/features/service-order/usecase/quotes.go)), do webhook de decisão do orçamento (`POST /api/v1/service-orders/{id}/quote/decision`) e da atualização de status pelo n8n (`POST /api/v1/service-orders/{id}/status`).
- Falhas no processamento de OS (R13d, **D10**): sinal (métrica ou log com campo próprio) que sirva de base para o alerta.

**Alterar — deploy (R05, R06c, R21)**
- [.github/workflows/ci.yml](../../../.github/workflows/ci.yml): manter build/coverage/migrations/security/image; `publish` para o registry escolhido; novo `deploy` no cluster de nuvem (`develop` → homologação, `main` → produção; isolamento dos ambientes em **D7**) aplicando [k8s/](../../../k8s/) na ordem já exigida (migration Job → bootstrap Job → rollout), seguida do smoke ([scripts/deploy-smoke.sh](../../../scripts/deploy-smoke.sh)).
- [k8s/](../../../k8s/): `configmap.yaml`/`templates/secrets.example.yaml` passam a apontar para o banco gerenciado; anotações/variáveis do agente de APM e de logs no [deployment.yaml](../../../k8s/deployment.yaml). As regras já vigentes continuam: sem `replicas`, HPA preservado.
- `.env.example`, [internal/shared/config](../../../internal/shared/config/): novas variáveis (ambiente, APM, segredo compartilhado do JWT, se for o caso).

**Documentação (R15–R19, R22)**
- `README.md`: reescrever para o repositório dividido — propósito, tecnologias, execução local (Compose continua), deploy em nuvem, diagrama da arquitetura da aplicação, link do Swagger/Postman e link do deploy ativo.
- Diagrama de componentes (R15) e de sequência (R16): local definido em **D13**.
- RFCs (R17): pelo menos nuvem, banco e estratégia de autenticação (exemplos do PDF).
- ADRs (R18): pelo menos padrão de comunicação e uso de HPA (exemplos do PDF) e as decisões permanentes tomadas em D2/D4/D6.
- R19: justificativa da escolha do banco, ajustes no modelo relacional (**D12**), diagramas ER e explicação dos relacionamentos, partindo de [docs/data-model/entities.md](../../../docs/data-model/entities.md) e [docs/data-model/schema.sql](../../../docs/data-model/schema.sql).

**Processo obrigatório do repositório (CLAUDE.md §17)**
- Specs SDD antes da implementação (`requirements.md` → `design.md` → `tasks.md`) para cada item de código: ex. `specs/cpf-authentication/`, `specs/observability/`, `specs/cloud-deployment/` (nomes a confirmar).
- Atualizar `CLAUDE.md` (§2 stack/infra/CI, §3 estrutura, §8/§13 autenticação), [specs/architecture.md](../../../specs/architecture.md) e [docs/security/security-report.md](../../../docs/security/security-report.md), se a superfície de segurança mudar.

### 3.5 Monitoramento na ferramenta (Datadog/New Relic) — R12, R13, R14
| Ação | Item |
|---|---|
| Configurar | Conta ou trial e chaves guardadas como secrets dos repositórios e do cluster. |
| Configurar | Monitor de uptime/healthcheck sobre `/health` exposto pelo gateway (R13c). |
| Configurar | Alerta de falhas no processamento de OS (R13d, **D10**). |
| Configurar | Dashboard com R13a (latência por rota), R13b (CPU/memória dos pods/nós), R14a, R14b e R14c. |
| Decidir | Dashboards e monitores como código (Terraform) ou configurados na UI e exportados — **D18**. |

### 3.6 Configurações fora do código — R06, R24
- Branch protection na `main` dos 4 repositórios: sem push direto, PR obrigatório (R06a/R06b).
- Branch de homologação `develop` (já existente) e GitHub Environments de homologação/produção com seus secrets (R06c, **D7**).
- Adicionar o usuário do GitHub `soat-architecture` como colaborador nos 4 repositórios (R24).
- Credenciais de nuvem para os pipelines (OIDC ou secrets) — **D1**.

---

## 4. Plano de implementação (ordem)

Cada etapa só começa com as dúvidas indicadas resolvidas.

| # | Etapa | Depende de | Dúvidas | Requisitos |
|---|---|---|---|---|
| 0 | **Decisões**: responder a seção 6 e registrar as decisões técnicas como rascunhos de RFC/ADR. | — | Abertas das seções 6.2 e 6.3 | R17, R18 |
| 1 | **Repositórios e governança**: criar os 3 repositórios novos na org; definir a divisão do repositório atual; branch protection, PR obrigatório, branch de homologação, Environments; convite ao `soat-architecture`. | 0 | D13 | R04, R06a, R06b, R24 (parte) |
| 2 | **Specs SDD** dos itens de código (autenticação por CPF, observabilidade, deploy em nuvem) neste repositório. | 0 | — | CLAUDE.md §17 |
| 3 | **Repo Infra K8s**: cluster gerenciado, rede, backend remoto, metrics-server, pipeline plan/apply por ambiente. | 1 | D1, D7, D15 | R10, R11, R05 |
| 4 | **Repo Infra DB**: PostgreSQL gerenciado na rede do passo 3, segredos e pipeline. | 3 (rede) | — | R09, R11, R05 |
| 5 | **Repo App, deploy em nuvem**: remover `infra/`; adaptar `k8s/`, `ci.yml` e `scripts/deploy.sh` para o cluster e o banco reais; migration Job no ambiente (D6); deploy por branch (`develop`/`main`); smoke. | 3, 4 | D7, D14 | R05, R06c, R21 |
| 6 | **Repo Lambda**: function (R03a/b/c), testes, Terraform e pipeline por ambiente. | 4 (banco), 2 | D2, D3, D19, D20 | R03, R08, R05 |
| 7 | **API Gateway**: roteamento para a API (cluster) e para a function; validação do token, se ela ficar no gateway. | 3, 5, 6 | D4, D5 | R01, R07 |
| 8 | **Repo App, autenticação por CPF**: middleware e token aceitando o JWT da function, rotas sensíveis protegidas, OpenAPI e testes. | 6, 7 | D2, D4 | R02 |
| 9 | **Repo App, observabilidade no código**: slog JSON, middleware de correlação e latência, APM/traces, eventos de transição de OS, falhas de integração e de processamento de OS, com testes. | 2 | D8, D10 | R13a, R13d, R13e, R14 (dados) |
| 10 | **Ferramenta de monitoramento**: agente no cluster (Repo Infra K8s), uptime, alertas e dashboards. | 3, 5, 9 | D8, D18, D21 | R12, R13, R14 |
| 11 | **Banco — R19**: se D12 definir ajustes no modelo, criar a migration (`make migrate-create`) com `docs/data-model/schema.sql`, `entities.md` e `seed.sql` atualizados juntos (CLAUDE.md §14); em seguida, a justificativa e os diagramas ER. | 4 | D12 | R19 |
| 12 | **Documentação**: diagrama de componentes, diagrama de sequência, RFCs, ADRs finais, os 4 READMEs com diagramas, Swagger/Postman e links de deploy; atualizar `CLAUDE.md` e `specs/architecture.md`. | 3–11 | D13, D17 | R15–R18, R20–R22 |
| 13 | **Verificação**: rodar o checklist da seção 5 em homologação e produção. | 12 | — | todos |
| 14 | **Vídeo e PDF**: gravar o vídeo (≤ 15 min) e montar o PDF de entrega. | 13 | — | R23, R24 |

---

## 5. Checklist de entrega

### Autenticação e API Gateway
- [ ] API Gateway implementado (R01).
- [ ] Rotas sensíveis protegidas com autenticação via CPF (R02).
- [ ] A function serverless valida o CPF (R03a).
- [ ] A function consulta a existência e o status do cliente na base (R03b).
- [ ] A function gera e devolve um JWT aceito pelas APIs protegidas (R03c).

### Repositórios e CI/CD
- [ ] Repositório da Lambda (R04.1).
- [ ] Repositório da Infra Kubernetes, em Terraform (R04.2).
- [ ] Repositório da Infra do Banco Gerenciado, em Terraform (R04.3).
- [ ] Repositório da aplicação rodando em Kubernetes (R04.4).
- [ ] Os 4 repositórios com CI/CD e deploy automático para a nuvem (R05).
- [ ] `main`/`master` protegida, sem commits diretos, nos 4 repositórios (R06a).
- [ ] Merge somente por PR nos 4 repositórios (R06b).
- [ ] Deploy automático da branch de homologação (R06c).
- [ ] Deploy automático da branch de produção (R06c).

### Infraestrutura
- [ ] API Gateway para controle e roteamento (R07).
- [ ] Function serverless para autenticação (R08).
- [ ] Banco de dados gerenciado (R09).
- [ ] Cluster Kubernetes com escalabilidade (R10).
- [ ] Provisionamento feito por Terraform (R11).

### Monitoramento e Observabilidade
- [ ] Integração com Datadog ou New Relic (R12).
- [ ] Latência das APIs monitorada (R13a).
- [ ] CPU e memória do Kubernetes monitoradas (R13b).
- [ ] Healthchecks e uptime monitorados (R13c).
- [ ] Alerta para falhas no processamento de OS (R13d).
- [ ] Logs em JSON com correlação entre requisições (R13e).
- [ ] Dashboard: volume diário de OS (R14a).
- [ ] Dashboard: tempo médio por status — Diagnóstico, Execução, Finalização (R14b).
- [ ] Dashboard: erros e falhas nas integrações (R14c).

### Documentação da Arquitetura
- [ ] Diagrama de componentes com nuvem, APIs, banco e monitoramento (R15).
- [ ] Diagrama de sequência de autenticação + abertura de OS (R16).
- [ ] RFCs (ex.: nuvem, banco, estratégia de autenticação) (R17).
- [ ] ADRs (ex.: padrão de comunicação, HPA) (R18).
- [ ] Justificativa do banco e dos ajustes no modelo relacional, com diagramas ER e explicação dos relacionamentos (R19).

### Repositórios — conteúdo (os 4)
- [ ] Código, CI/CD e instruções claras no README (R20).
- [ ] Dockerfile, quando aplicável (R21).
- [ ] Pipelines de CI/CD funcionais (R21).
- [ ] Links para os deploys ativos, se aplicável (R21).
- [ ] README: descrição clara do propósito (R22).
- [ ] README: tecnologias utilizadas (R22).
- [ ] README: passos para execução e deploy (R22).
- [ ] README: diagrama da arquitetura específica do repositório (R22).
- [ ] README: link para o Swagger/Postman das APIs (R22).

### Vídeo (YouTube/Vimeo, público ou não listado, ≤ 15 min) — R23
- [ ] Autenticação com CPF.
- [ ] Execução da pipeline CI/CD.
- [ ] Deploy automatizado.
- [ ] Consumo das APIs protegidas.
- [ ] Dashboard de monitoramento com análise ao vivo.
- [ ] Logs e traces em execução.

### PDF único no Portal do Aluno — R24
- [ ] Links dos 4 repositórios.
- [ ] Link do vídeo.
- [ ] Links das documentações.
- [ ] Confirmação de que o `soat-architecture` foi adicionado aos 4 repositórios.

---

## 6. Dúvidas e decisões

### 6.1 Respondidas pelo código

Estas dúvidas foram fechadas com evidência do repositório. As seções 3 e 4 já as refletem.

| ID | Dúvida | Resposta | Evidência |
|---|---|---|---|
| **D6** | Onde ficam as migrations? | **No Repo App.** O Repo DB só provisiona a instância gerenciada. | As migrations rodam como Job no deploy da app (`migrate/migrate:v4.20.1` + ConfigMap gerado de `migrations/` em [k8s/migration-job.yaml](../../../k8s/migration-job.yaml)). A regra "migration que falha bloqueia o rollout" (CLAUDE.md §14) e o código depender do schema que vem junto com ele mantêm as duas coisas no mesmo pipeline. |
| **D7** (branches) | Quais são as branches de homologação e produção? | **Homologação = `develop`; produção = `main`.** | O fluxo já praticado é `feature/*` → `develop` → `main`, sempre por PR (#45 e #48 foram `develop` → `main`; #37–#43 foram feature → `develop`). O isolamento dos ambientes continua aberto (ver D7 em 6.3). |
| **D9** | "Tempo médio por status (Diagnóstico, Execução, Finalização)" | **Diagnóstico = `IN_DIAGNOSIS`, Execução = `IN_PROGRESS`, Finalização = `COMPLETED`.** O tempo em cada status é a diferença entre a entrada nele e a transição seguinte, calculável sem mudar o schema. | São os antigos nomes em português dos status: `EM_DIAGNOSTICO`, `EM_EXECUCAO`, `FINALIZADA` (CLAUDE.md §8, renomeação de 2026-08-26). Todas as transições gravam `service_order_history` com `occurred_at`, `previous_status` e `new_status` (`internal/features/service-order/adapter/postgres/`): `creation` (→ `RECEIVED`), `diagnosis_started` (`RECEIVED` → `IN_DIAGNOSIS`), `quote_sent` (`IN_DIAGNOSIS` → `AWAITING_APPROVAL`), aprovação/rejeição (`AWAITING_APPROVAL` → `IN_PROGRESS`/`CANCELED`), `completion` (`IN_PROGRESS` → `COMPLETED`), `delivery` (`COMPLETED` → `DELIVERED`). Pela mesma lógica, o tempo em `COMPLETED` vai até `DELIVERED`. |
| **D11** | Quais são as "integrações" do R14c? | **E-mail via Resend** (saída), **webhook de decisão do orçamento** (entrada, `X-External-Notification-Secret`), **atualização de status pelo n8n** (entrada, `X-External-Status-Secret`) e, após a Fase 3, a **function de autenticação**. | [adapter/notifier/resend.go](../../../internal/features/service-order/adapter/notifier/resend.go); `POST /api/v1/service-orders/{id}/quote/decision` e `POST /api/v1/service-orders/{id}/status` (CLAUDE.md §8); [tools/n8n/](../../../tools/n8n/). |

### 6.2 Em aberto — o código responde em parte

> **Todas decididas em 2026-12-16 — ver seção 6.4.** A tabela abaixo fica como registro da análise
> que embasou cada decisão.

O código fecha parte da pergunta; a última coluna é o que ainda precisava de decisão. Cada uma bloqueia as etapas indicadas na seção 4.

| ID | Dúvida | Por que importa | O que o código já responde | O que falta decidir |
|---|---|---|---|---|
| **D2** | Quais rotas são "sensíveis" e passam a exigir o token por CPF? | O PDF não lista as rotas. **Decisão obrigatória antes de implementar** — ver o risco em D4. | O inventário está fechado. Voltadas ao cliente hoje: `GET /api/v1/acompanhamento/{codigo}` e `POST .../orcamento/aprovar` e `.../orcamento/reprovar`, com token de acompanhamento próprio. Sem JWT também: `/health`, o login e as duas rotas externas com segredo compartilhado (`.../quote/decision` e `.../status`). Todas as demais exigem o JWT administrativo ([cmd/api/main.go](../../../cmd/api/main.go), [router.go](../../../internal/features/service-order/adapter/httpapi/router.go)). | Quais rotas aceitam o token por CPF, se o login administrativo continua para as demais e como impedir que o token de cliente acesse rotas administrativas. `GET /api/v1/auth/me` consulta a tabela `users` com o `sub`, então precisa de definição para token de cliente. |
| **D3** | Apenas CPF, ou também CNPJ? | Escopo da validação da function. | A base e a API aceitam CPF e CNPJ, inclusive alfanumérico ([internal/shared/document](../../../internal/shared/document/)); o seed tem clientes dos dois tipos. | Se a function atende só CPF (texto do PDF) ou também CNPJ. Só CPF deixa os clientes PJ sem autenticação. |
| **D4** | O JWT é validado no gateway (authorizer), na API (`RequireAuth`) ou nos dois? Qual algoritmo e segredo são compartilhados? | Define as mudanças em `middleware`/`token` e no gateway. | Hoje só a API valida: HS256, segredo `JWT_SECRET` (mínimo de 32 bytes). [token.go](../../../internal/shared/token/token.go) confere assinatura, expiração e `sub` preenchido; não confere emissor, audiência nem perfil, e não há autorização por papel (CLAUDE.md §13). **Risco:** um token da function assinado com o mesmo segredo passaria em **todas** as rotas protegidas; acrescentar um claim de tipo sem mudar `Verify` não resolve, porque o claim é ignorado. | Onde validar, se o algoritmo continua HS256 e como distinguir o token de cliente (conforme D2). |
| **D10** | O que conta como "falha no processamento de ordens de serviço" para o alerta? | Define o sinal emitido pela app e a regra do alerta. | Os candidatos existem: erros de negócio respondem 409 (`INVALID_STATUS_TRANSITION`, `INSUFFICIENT_STOCK`, `EXECUTIONS_NOT_COMPLETED` etc.) e o que não é mapeado vira 500 ([errors.go](../../../internal/features/service-order/adapter/httpapi/errors.go)). A falha de envio do e-mail só é logada e não falha a requisição ([quotes.go](../../../internal/features/service-order/usecase/quotes.go)). | Quais desses disparam o alerta (só 5xx, ou também 409 de transição e estoque) e com qual limiar. |
| **D12** | R19 pede justificativa dos "ajustes no modelo relacional". Algum ajuste de schema é esperado? | Se houver ajuste, é necessária uma migration nova (CLAUDE.md §14). | Os dashboards do R14 não precisam de ajuste: os dados já existem (ver D9). Já houve um ajuste depois da baseline, a tabela `service_order_requested_products` ([0002](../../../migrations/0002_service_order_requested_products.up.sql)), que pode ser justificado. | Se os avaliadores esperam um ajuste novo na Fase 3 ou se basta justificar o modelo atual. |
| **D14** | O que fazer com o kind/`infra/`, o deploy efêmero e o `scripts/deploy.sh` da Fase 2? | Evita apagar algo que ainda é usado. | As dependências são conhecidas: o job `deploy` do [ci.yml](../../../.github/workflows/ci.yml), o [iac.yml](../../../.github/workflows/iac.yml), `scripts/iac-validate.sh`, `scripts/k8s-evidence.sh`, os alvos `infra-*`/`deploy-*` do [Makefile](../../../Makefile) e o [README.md](../../../README.md). **O n8n fica:** é parte de uma funcionalidade implementada e de uma integração de R14c. | Remover ou manter para demonstração local. |
| **D19** | Linguagem da function e como manter a validação de CPF sincronizada. | Duplicação de código entre repositórios. | O projeto é todo em Go e `internal/shared/document` usa só `fmt` e `strings`: copiar o algoritmo e os testes é simples. Recomendação: Go. | Confirmar Go. A sincronização será por cópia com os mesmos casos de teste, sem garantia automática. |
| **D20** | O que a function responde para CPF inválido, cliente inexistente e cliente `INACTIVE`? Qual o TTL do token de cliente? | Contrato da function e cenário do vídeo. | Há dois precedentes que divergem: o login responde o mesmo 401 para usuário inexistente e senha errada ([service.go](../../../internal/features/auth/service.go)); a abertura de OS distingue 404 (cliente não encontrado) de 409 `CUSTOMER_INACTIVE` ([errors.go](../../../internal/features/service-order/adapter/httpapi/errors.go)). O TTL administrativo é `1h`. | Qual precedente seguir. Como a autenticação é só por CPF, respostas distintas revelam quem é cliente. Definir também o TTL do token de cliente. |
| **D21** | "Healthchecks e uptime": basta um uptime check da ferramenta sobre `/health` via gateway, além das probes? | Escopo de R13c. | `/health` e as probes startup/readiness/liveness existem ([k8s/deployment.yaml](../../../k8s/deployment.yaml)). Porém `/health` devolve sempre `ok`, **sem consultar o banco** ([cmd/api/main.go](../../../cmd/api/main.go)): com o banco fora, o uptime continua verde. | Se o check simples basta ou se a readiness passa a verificar o banco. |

### 6.3 Em aberto — o código não responde

> **Todas decididas em 2026-12-16 — ver seção 6.4.**

Dependem de escolha da equipe, de custo/conta ou da expectativa dos avaliadores.

| ID | Dúvida | Por que importa | Contexto do repositório (não decide) |
|---|---|---|---|
| **D1** | Qual nuvem? Qual conta/crédito será usada (ex.: AWS Academy tem restrições de IAM e sessão)? | Define gateway, function, cluster, banco gerenciado, providers Terraform e autenticação dos pipelines. | Nenhuma referência a nuvem; o Terraform usa `kind` local. O PDF diz "livre escolha", mas usa o termo "Lambda" (AWS). |
| **D5** | Em qual repositório fica o Terraform do API Gateway (Infra K8s ou Lambda)? | Contrato entre repositórios e ordem dos deploys. | — |
| **D7** (ambientes) | Homologação e produção terão cluster e banco próprios, ou namespace/database separados? | Custo e estrutura do Terraform. | As branches já estão definidas em 6.1. |
| **D8** | Datadog ou New Relic? Qual SDK de APM entra no `go.mod` (do fornecedor ou OpenTelemetry)? | Dependência nova exige alinhamento (CLAUDE.md §12). | Não há nenhum SDK de métricas ou tracing. |
| **D13** | Nomes dos 3 repositórios novos; o atual vira o Repo App (mantendo o histórico)? Onde fica a documentação transversal (R15–R19)? | R22 e R24 pedem links. | — |
| **D15** | O HPA atual basta, ou espera-se também escalonamento de nós? | Escopo do Repo Infra K8s. | HPA de 2 a 8 réplicas ([k8s/hpa.yaml](../../../k8s/hpa.yaml)); cluster de 1 nó. |
| **D16** | A notificação por e-mail deve virar serverless? A seção "Desafio" cita "notificações", mas os requisitos obrigatórios só pedem a function de autenticação. | Fora do plano até a decisão. | O e-mail é enviado de dentro da API, via Resend. |
| **D17** | O "link para o Swagger/Postman" pode ser o arquivo no repositório, ou precisa de Swagger UI hospedado? E os repositórios sem API? | R22 aplicado a cada repositório. | Existem [docs/api/openapi.yaml](../../../docs/api/openapi.yaml) e [docs/api/postman-collection.json](../../../docs/api/postman-collection.json); o Swagger UI só roda no Compose local. |
| **D18** | Dashboards e monitores como código (Terraform) ou configurados na UI? | Reprodutibilidade × esforço; afeta o Repo Infra K8s. | — |

### 6.4 Decisões tomadas (F3-01, 2026-12-16)

Decididas pelo time a partir das recomendações das seções 6.2 e 6.3. São **rascunhos**: viram RFC/ADR
finais no F3-14. Os rascunhos estão em [`docs/architecture/rfcs/`](../../architecture/rfcs/) e
[`docs/architecture/adrs/`](../../architecture/adrs/).

| ID | Decisão | Consequências e riscos | Registro |
|---|---|---|---|
| **D1** | **AWS, via AWS Academy (Learner Lab).** EKS, RDS for PostgreSQL, Lambda e API Gateway (HTTP API). | Não há IAM próprio: cluster, node group e Lambda usam a `LabRole`, e não há OIDC no GitHub Actions. Os pipelines usam `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY`/`AWS_SESSION_TOKEN` como secrets, que **expiram com a sessão (~4h) e precisam ser renovados à mão antes de cada deploy**. Isso tensiona o "deploy automático" do R05/R06c, então o risco precisa ser declarado na RFC e no vídeo. A sessão encerrada desliga os recursos, e o crédito é limitado. | RFC-001 |
| **D2** | Token de cliente com `role=customer` (`sub` = id do cliente) **só em rotas novas** do cliente: `GET /api/v1/customer/me`, `GET /api/v1/customer/me/service-orders`, `GET .../service-orders/{id}` e aprovar/reprovar o orçamento da própria OS. O cliente só acessa o que é dele. **Todas as rotas atuais com JWT passam a exigir `role=admin`.** As rotas de acompanhamento com token por posse (RF12) **não mudam**. O login administrativo (e-mail/senha) continua. | Os caminhos exatos e os contratos das rotas novas são fechados na spec `specs/cpf-authentication/`. | ADR-001 |
| **D2** (`/auth/me`) | `GET /api/v1/auth/me` com token de cliente → **403**. O cliente usa `GET /api/v1/customer/me`. | Introduz o primeiro 403 da API. A autorização por papel deixa de ser "a definir" (CLAUDE.md §8/§13 serão atualizados). | ADR-001 |
| **D3** | A function aceita **CPF e CNPJ** (inclusive o alfanumérico), como a API. | Porta toda a validação de `internal/shared/document`. | RFC-003 |
| **D4** | **A API valida o JWT** (`RequireAuth` + checagem de `role` por rota); o gateway só roteia. Continua **HS256** com o mesmo `JWT_SECRET` (secret store da AWS), compartilhado entre API e function. Tokens sem `role` ou com `role` desconhecido são recusados. | `token.Verify` passa a exigir o claim `role`, e os tokens admin emitidos antes do deploy deixam de valer (TTL de 1h, impacto baixo). | ADR-001, RFC-003 |
| **D5** | Terraform do API Gateway no **Repo Infra K8s**. Ordem: infra-k8s → lambda → rotas do gateway (o ARN da function vem por variável/remote state). | | RFC-001 |
| **D7** (ambientes) | **1 cluster EKS** com namespaces de homologação e produção, e **1 instância RDS** com dois databases e usuários separados. | Isolamento lógico, não físico: um incidente na instância atinge os dois ambientes. É aceito pelo custo do Academy. | RFC-001, RFC-002 |
| **D8** | **New Relic** (free tier permanente) com instrumentação **OpenTelemetry** (`go.opentelemetry.io/otel` + `otelhttp`) exportando por OTLP. | Dependência nova no `go.mod`, alinhada aqui (CLAUDE.md §12). As versões são escolhidas na spec respeitando o Go 1.26. | RFC-004 |
| **D10** | Contam como falha no processamento de OS: **respostas 5xx e 409 de negócio** (`INVALID_STATUS_TRANSITION`, `INSUFFICIENT_STOCK`, `EXECUTIONS_NOT_COMPLETED` etc.) nas rotas de OS, e a falha de envio do e-mail do orçamento. | O limiar do alerta (janela e contagem) é definido em `specs/observability/`. Os 409 tendem a gerar ruído; recalibrar se for o caso. | RFC-004 |
| **D12** | **Sem migration nova.** O R19 justifica o modelo atual, o ajuste já feito (`0002_service_order_requested_products`) e os índices existentes. | | RFC-002 |
| **D13** | Repositórios novos: `automotive-workshop-lambda-auth`, `automotive-workshop-infra-k8s` e `automotive-workshop-infra-db`. O atual continua como Repo App, com o histórico. A documentação transversal (R15–R19) fica em `docs/architecture/` do Repo App, e os outros READMEs apontam para lá. | | — |
| **D14** | **Remover do Repo App** o `infra/` (vira a base do Repo Infra K8s), o job `deploy` efêmero, as fases `infra`/`destroy` do `scripts/deploy.sh`, os alvos `infra-*` do `Makefile` e a parte `infra/**` do `iac.yml`/`iac-validate.sh`. O `deploy.sh` mantém as fases de app (migration → bootstrap → rollout → smoke) para o deploy em nuvem. **O Compose local e o n8n ficam.** | | — |
| **D15** | **HPA (2–8) + managed node group elástico** (min/max no Terraform). Sem Cluster Autoscaler/Karpenter, que exigem IRSA, incompatível com a `LabRole`. | Os nós não escalam sozinhos por pressão de pods; o limite fica documentado. | ADR-002 |
| **D16** | O e-mail **continua na API** (Resend). A notificação serverless fica registrada como evolução futura. | | RFC-004 |
| **D17** | A API passa a servir o Swagger UI + `openapi.yaml` em `/docs` (sem dependência Go), acessível pelo gateway. O Repo Lambda documenta o próprio endpoint; os repos de infra apontam para a API. | Rota pública nova, a ser listada junto das públicas em `cmd/api/main.go`. | — |
| **D18** | Dashboard, alert policy/conditions e synthetic monitor do New Relic **como código** (provider `newrelic`) no **Repo Infra K8s**. | | RFC-004 |
| **D19** | Function em **Go** (runtime `provided.al2023`, zip). Validação de CPF/CNPJ **copiada** de `internal/shared/document` com os mesmos casos de teste. | Sem garantia automática de sincronia: README e ADR registram que as duas cópias mudam juntas. | RFC-003 |
| **D20** | Documento malformado/dígito inválido → **400**. Cliente inexistente **e** cliente `INACTIVE` → o mesmo **401 genérico** (não revela quem é cliente). TTL do token de cliente: **1h**. | | RFC-003 |
| **D21** | Novo **`/ready`** com `pool.Ping` (timeout curto), usado pela readinessProbe e pelo synthetic monitor via gateway. O `/health` continua `ok` para a liveness. | Rota pública nova. | RFC-004 |
