# Design — Deploy em nuvem (AWS) por ambiente

## 1. Topologia

```mermaid
flowchart LR
    client["Cliente / Admin / n8n / sistema externo"] --> apigw
    subgraph aws["AWS (Learner Lab, us-east-1)"]
        apigw["API Gateway HTTP API<br/>(1 por ambiente)"]
        lambda["Lambda auth (Go, provided.al2023)"]
        subgraph vpc["VPC (subnets privadas + públicas)"]
            nlb["NLB interno<br/>listener :80 por ambiente"]
            subgraph eks["EKS (1 cluster)"]
                hml["ns automotive-workshop-hml<br/>NodePort 30080"]
                prd["ns automotive-workshop-prd<br/>NodePort 30081"]
                nr["agente New Relic (nri-bundle)"]
            end
            rds[("RDS PostgreSQL 16<br/>db hml + db prd")]
        end
        sm["Secrets Manager"]
    end
    apigw -- "POST /api/v1/auth/customer/login" --> lambda
    apigw -- "VPC link · ANY /{proxy+}" --> nlb --> hml & prd
    lambda --> rds
    hml & prd --> rds
    lambda -. lê .-> sm
    nr -. métricas/logs .-> newrelic[("New Relic")]
    hml & prd -. OTLP traces .-> newrelic
```

## 2. Contrato entre os repositórios

| Produz | Consome | Item |
|---|---|---|
| infra-k8s (`stacks/cluster`) | infra-db, lambda, edge, observability | outputs `vpc_id`, `vpc_cidr`, `private_subnet_ids`, `public_subnet_ids`, `cluster_security_group_id`, `cluster_name`, `node_group_asg_name`, `environments` (namespace e NodePort por ambiente), `app_secret_arns` |
| infra-k8s (`stacks/cluster`) | app (deploy), lambda | segredo `automotive-workshop/<env>/app` (JSON: `JWT_SECRET`, `EXTERNAL_NOTIFICATION_SECRET`, `EXTERNAL_STATUS_UPDATE_SECRET`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`) |
| infra-db | app (deploy) | segredo `automotive-workshop/<env>/database` (JSON: `DATABASE_URL` do usuário da app, `sslmode=require`) |
| infra-db | lambda | segredo `automotive-workshop/<env>/database-lambda` (JSON: `DATABASE_URL` do usuário somente leitura) e output `lambda_security_group_id` |
| lambda | infra-k8s (`stacks/edge`) | output `function_arn`, `invoke_arn`, `function_name` |
| app (`k8s/`) | infra-k8s (`stacks/edge`) | `Service` NodePort no `NODE_PORT` do ambiente |
| infra-k8s (`stacks/edge`) | infra-k8s (`stacks/observability`), app (smoke manual, vídeo) | output `api_endpoint` |

Chaves de state no bucket: `infra-k8s/cluster.tfstate`, `infra-k8s/edge-<env>.tfstate`,
`infra-k8s/observability-<env>.tfstate`, `infra-db/database.tfstate`,
`lambda-auth/<env>.tfstate`.

Os outputs são lidos por `terraform_remote_state` (backend S3) ou passados por variável;
cada stack aceita os dois, para poder ser testado isolado.

## 3. Repo App

### 3.1 `scripts/deploy.sh`
Fases: `check`, `kubeconfig`, `config`, `migrate`, `bootstrap`, `rollout`, `smoke`,
`evidence`, `up` (todas em sequência). Saem `infra` e `destroy`.

| Variável | Uso |
|---|---|
| `DEPLOY_ENV` | `homologacao` \| `producao` \| `local` — define `NAMESPACE` e `NODE_PORT` padrão |
| `NAMESPACE`, `NODE_PORT` | sobrescrevem o padrão do ambiente |
| `EKS_CLUSTER_NAME`, `AWS_REGION` | fase `kubeconfig` (`aws eks update-kubeconfig` num arquivo temporário, `DEPLOY_KUBECONFIG`) |
| `KUBE_CONTEXT` | sem `EKS_CLUSTER_NAME`: o contexto do kubeconfig a usar, **obrigatório** — o script copia só esse contexto para um arquivo temporário e nunca implanta no contexto que estiver selecionado por acaso (nem altera o kubeconfig do usuário) |
| `SECRETS_SOURCE` | `aws` (padrão quando `EKS_CLUSTER_NAME` está definido) lê do Secrets Manager; `env` lê do ambiente (testes locais, como na Fase 2) |
| `APP_SECRET_ID`, `DATABASE_SECRET_ID` | ids dos segredos (padrão `automotive-workshop/<env>/app` e `.../database`) |
| `NEW_RELIC_LICENSE_KEY`, `OTEL_EXPORTER_OTLP_ENDPOINT` | opcionais: viram `OTEL_EXPORTER_OTLP_HEADERS`/`ENDPOINT` no Secret |
| `RESEND_API_KEY`, `RESEND_FROM_EMAIL`, `REGISTRY_USERNAME`, `REGISTRY_PASSWORD`, `IMAGE` | como na Fase 2 |

A renderização continua com o kustomize do `kubectl`, agora com `namespace`, imagem, sufixo
de Job e dois patches: `nodePort` do `Service` e `APP_ENV` no ConfigMap.

### 3.2 `.github/workflows/ci.yml`
- `build`, `coverage`, `migrations`, `security`, `image`: sem mudança.
- `publish`: push em `develop` ou `main` (e `workflow_dispatch`).
- `deploy`: `needs` os seis jobs; `if: vars.CLOUD_DEPLOY_ENABLED == 'true'`;
  `environment` = `homologacao` (develop) ou `producao` (main); passos: setup kubectl →
  `scripts/deploy.sh check kubeconfig config migrate bootstrap rollout smoke evidence`.
- `deploy-skipped`: quando a variável não está ligada, escreve no resumo o motivo (BR6).
- O `simulate_migration_failure` é removido: ele só era aceito no ambiente efêmero, que deixa
  de existir.

### 3.3 `k8s/`
- `service.yaml`: `type: NodePort`, `nodePort: 30080` (o deploy troca por ambiente).
- `deployment.yaml`: readiness em `/ready` (observability).
- `configmap.yaml`: `LOG_LEVEL`, `OTEL_SERVICE_NAME`, `OTEL_EXPORTER_OTLP_PROTOCOL`. O
  endpoint OTLP **não** fica no ConfigMap (ver `specs/observability/design.md` §4).
- `templates/secrets.example.yaml`: novas chaves opcionais (`OTEL_EXPORTER_OTLP_ENDPOINT`,
  `OTEL_EXPORTER_OTLP_HEADERS`).
- O `Namespace` continua fora de `k8s/` (o Terraform do infra-k8s é o dono).

### 3.4 `/docs` (D17)
`internal/shared/apidocs`: `GET /docs` serve um HTML com o Swagger UI `5.33.1` (mesma versão
do Compose) carregado do CDN jsDelivr, e `GET /docs/openapi.yaml` lê o arquivo do caminho
`OPENAPI_SPEC_PATH` (padrão `docs/api/openapi.yaml`; na imagem, `/docs/openapi.yaml`). Sem
dependência Go nova. O `.dockerignore` reinclui só `docs/api/openapi.yaml`.

## 4. infra-k8s
- `stacks/cluster` (um state): VPC (2 AZs, subnets públicas e privadas, 1 NAT), EKS com
  `LabRole`, managed node group (`t3.medium`, min 2 / desired 2 / max 4), addons padrão,
  metrics-server (Helm), namespaces `-hml`/`-prd` com Pod Security `restricted`, segredos
  `automotive-workshop/<env>/app` (`random_password`), New Relic `nri-bundle` (Helm, opcional
  por variável).
- `stacks/edge` (um state por ambiente, `-backend-config` com a chave do ambiente): target
  group (instância, `NODE_PORT`) anexado ao ASG do node group, NLB interno + listener, VPC
  link, HTTP API com stage `$default`, integração HTTP_PROXY → NLB (`ANY /{proxy+}`, `GET /`)
  com parameter mapping do `X-Correlation-ID`, integração `AWS_PROXY` → Lambda
  (`POST /api/v1/auth/customer/login`), `aws_lambda_permission`. O health check do target
  group usa `/ready`, como o readinessProbe.
- `stacks/observability` (um state por ambiente) — **desvio do rascunho**, que punha os
  recursos New Relic no `stacks/edge`: dashboard, alert policy, NRQL conditions e synthetic
  `/ready` usam outro provider (`newrelic`) com outra credencial (User API key) e são
  opcionais até o time ter a conta. Num stack próprio, o `edge` pode ser aplicado sem o New
  Relic e um erro de credencial do New Relic não bloqueia o gateway.

## 5. infra-db
RDS `db.t3.micro` PostgreSQL 16, `storage_encrypted`, `backup_retention_period = 1`,
`rds.force_ssl = 1`, senha mestre em `random_password` guardada no Secrets Manager, SG com
entrada 5432 só do SG do cluster e do SG da Lambda (criado aqui). `random_password` para os
usuários `workshop_hml`, `workshop_prd`, `lambda_auth_hml`, `lambda_auth_prd` e os segredos
de conexão. `scripts/bootstrap-databases.sh` roda, dentro do cluster (um `Pod` efêmero com
`postgres:16.15-alpine3.24` fixado por digest, compatível com `restricted`; o SQL e a senha
mestre vão num `Secret` temporário, nunca na linha de comando), o SQL idempotente que cria os
databases, os usuários e os grants (o RDS é privado; o runner não o alcança). Como o master
do RDS não é superuser, o script dá a ele `SET` sobre o usuário da app de cada ambiente (para
criar o banco com esse dono e conceder `SELECT` em `customers`) e `CONNECT` explícito depois
do `REVOKE … FROM PUBLIC`. O `GRANT SELECT ON customers` precisa da tabela: o script roda de
novo depois da primeira migração.

## 6. Lambda
`terraform/`: `aws_lambda_function` (`provided.al2023`, `arm64`, zip, `role = LabRole`),
`vpc_config` (subnets privadas + SG da Lambda), variáveis `JWT_SECRET_ARN`,
`DATABASE_URL_SECRET_ARN`, `TOKEN_TTL=1h`, log group com retenção de 7 dias. A permissão do
gateway e a rota ficam no `stacks/edge` (D5).
