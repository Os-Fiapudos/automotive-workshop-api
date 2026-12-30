# Requirements — Deploy em nuvem (AWS) por ambiente — Fase 3

Status: **Rascunho para revisão do time** (2026-12-24). Cards: FP-59 (spec), FP-60 (F3-04),
FP-61 (F3-05), FP-62 (F3-06), FP-64 (F3-08). Decisões de origem: `docs/project/fase-3/plano.md` §6.4
(D1, D5, D6, D7, D13, D14, D15, D17), [RFC-001](../../docs/architecture/rfcs/rfc-001-nuvem.md),
[RFC-002](../../docs/architecture/rfcs/rfc-002-banco-de-dados.md), ADR-002, ADR-003, ADR-004.

## 1. Contexto

A Fase 2 implanta num `kind` efêmero dentro do runner, com Postgres em StatefulSet, e destrói
tudo no fim. A Fase 3 exige cluster gerenciado, banco gerenciado, API Gateway e Lambda na
nuvem (AWS Academy, D1), com deploy automático de `develop` (homologação) e `main`
(produção), e quatro repositórios (D13).

## 2. Divisão dos repositórios (D13, D14)

| Repositório | Conteúdo | Deploy |
|---|---|---|
| `automotive-workshop-api` (este) | código, `migrations/`, `k8s/`, Compose local, n8n, docs transversais | imagem + migration Job + bootstrap Job + rollout + smoke no namespace do ambiente |
| `automotive-workshop-infra-k8s` | VPC, EKS + managed node group, metrics-server, namespaces, segredos da aplicação, agente New Relic, NLB + API Gateway + rotas, recursos New Relic | `terraform apply` |
| `automotive-workshop-infra-db` | RDS PostgreSQL 16, subnet group, security group, parameter group (`rds.force_ssl`), backup, segredos de conexão, script de criação dos databases/usuários por ambiente | `terraform apply` + bootstrap SQL |
| `automotive-workshop-lambda-auth` | function de autenticação por CPF/CNPJ (Go) | build zip + `terraform apply` |

## 3. Regras

- **BR1 (D14):** sai do Repo App: `infra/`, o job `deploy` efêmero, as fases `infra`/`destroy`
  do `scripts/deploy.sh`, os alvos `infra-*`/`deploy-destroy` do `Makefile`, a parte `infra/**`
  do `iac.yml`/`iac-validate.sh`, o `scripts/k8s-evidence.sh` (dependia do kind/Terraform
  local). O Compose e o n8n ficam.
  - **Desvio na implementação (2026-12-24):** o `scripts/k8s-evidence.sh` foi **adaptado**,
    não removido. Só a verificação `db-persistence` dependia do Postgres no cluster e saiu;
    `hpa-load` e `pod-recovery` funcionam em qualquer cluster (exigem `KUBECONFIG` e aceitam
    `NAMESPACE`) e continuam úteis como evidência do HPA no EKS (R10, vídeo).
- **BR2 (D7):** `develop` → homologação; `main` → produção. Um cluster EKS com um namespace
  por ambiente; uma instância RDS com um database e um usuário por ambiente.
- **BR3 (D6, ADR-004):** a ordem do deploy da app não muda: migration Job → bootstrap Job →
  rollout → smoke. Migration com falha bloqueia o rollout.
- **BR4:** credenciais nunca no Git. O deploy lê os segredos da aplicação do **AWS Secrets
  Manager** (criados pelos repositórios de infra) e cria os `Secret` do Kubernetes na hora,
  como já faz hoje.
- **BR5 (D1):** os pipelines usam as credenciais temporárias do Learner Lab
  (`AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY`/`AWS_SESSION_TOKEN`) guardadas como secrets dos
  GitHub Environments `homologacao` e `producao`. Elas expiram (~4h) e precisam ser
  renovadas antes de cada deploy: **risco declarado**.
- **BR6:** enquanto a AWS não estiver configurada, o pipeline **não pode quebrar** os pushes
  em `develop`/`main`. O deploy em nuvem só roda com a variável de repositório
  `CLOUD_DEPLOY_ENABLED=true`; sem ela o job é pulado e o motivo aparece no resumo.
- **BR7 (D17):** a API serve `GET /docs` (Swagger UI) e `GET /docs/openapi.yaml`, públicos,
  acessíveis pelo gateway.
- **BR8 (D15, ADR-002):** o `Deployment` continua sem `replicas`; HPA 2–8; node group com
  mínimo/máximo no Terraform; sem Cluster Autoscaler.
- **BR9 (ADR-003):** a entrada é o API Gateway HTTP API. O gateway encaminha para a API no
  EKS por **VPC link → NLB interno → NodePort** e para a Lambda por integração
  `AWS_PROXY`. O gateway injeta `X-Correlation-ID` com o `$context.requestId`.
- **BR10:** o smoke do deploy continua autenticado (login admin → rota protegida) e passa a
  verificar `/ready`.

## 4. Critérios de aceite

| # | Critério | Verificável localmente? |
|---|---|---|
| AC1 | `go build/vet/test ./...` e os jobs `coverage`, `migrations`, `security`, `image` continuam verdes. | sim |
| AC2 | `scripts/deploy.sh check` renderiza os manifestos para homologação e produção (namespace, NodePort, imagem) sem cluster. | sim |
| AC3 | `scripts/iac-validate.sh manifests` aprova os manifestos com `kubeconform -strict` e as regras do repositório. | sim (com kubeconform) |
| AC4 | O deploy completo (`scripts/deploy.sh up`) funciona num cluster qualquer com `SECRETS_SOURCE=env`. | sim (kind local) |
| AC5 | Push em `develop` com `CLOUD_DEPLOY_ENABLED=true` publica a imagem e implanta em homologação; push em `main`, em produção. | não — AWS |
| AC6 | `terraform validate` passa nos três repositórios de infra/Lambda. | sim |
| AC7 | Sem `CLOUD_DEPLOY_ENABLED`, push em `develop`/`main` termina verde, com o deploy pulado. | após o merge |

## 5. Pontos para o time confirmar (propostas desta spec)

1. **Nomes dos namespaces:** `automotive-workshop-hml` e `automotive-workshop-prd`.
2. **NodePorts:** 30080 (homologação) e 30081 (produção), alvo do NLB de cada ambiente.
3. **Registry:** o card F3-06 fala do "registry escolhido" e nenhuma decisão o fixou. A
   implementação mantém o **GHCR** (já funciona, com pull secret no cluster). Trocar para o
   ECR é uma mudança pequena no job `publish` e no `IMAGE`. No cluster persistente, o pull
   **não** pode usar o `GITHUB_TOKEN` (como fazia o ambiente efêmero): ele expira no fim do
   job, e um pod recriado depois não baixaria a imagem. Opções: tornar o pacote público, ou
   um token somente leitura (`read:packages`) em `GHCR_PULL_USERNAME` (variável) +
   `GHCR_PULL_TOKEN` (secret).
4. **Região:** `us-east-1` (padrão do Learner Lab) — confirmar no laboratório.
5. **Bucket do state remoto:** criado uma vez à mão (ou pelo script `bootstrap-state.sh` do
   repositório infra-k8s), nome passado por variável aos pipelines.
6. **Versão do Kubernetes:** proposta `1.35` no EKS (`kubernetes_version` do infra-k8s e
   `KUBERNETES_VERSION` do `iac.yml`, que precisam andar juntos) — confirmar com
   `aws eks describe-cluster-versions` no laboratório.
