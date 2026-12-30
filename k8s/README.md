# Manifests Kubernetes (`/k8s`)

Deploy da API num cluster que já existe: na Fase 3, o EKS criado por
`automotive-workshop-infra-k8s`, com homologação e produção em namespaces separados (D7). Para
testes, qualquer cluster serve (kind, por exemplo). Especificações:
[`specs/cloud-deployment/`](../specs/cloud-deployment/) (Fase 3) e
[`specs/kubernetes-deployment/`](../specs/kubernetes-deployment/) (FP-34).

| Arquivo | Objeto | Papel |
| --- | --- | --- |
| `configmap.yaml` | ConfigMap `automotive-workshop-api-config` | configuração não sensível (`PORT`, `JWT_TTL`, `LOG_LEVEL`, `OTEL_SERVICE_NAME`, `OTEL_EXPORTER_OTLP_PROTOCOL`); `APP_ENV` é acrescentado pelo deploy |
| `deployment.yaml` | Deployment `automotive-workshop-api` | API stateless; startup/liveness em `/health`, readiness em `/ready` (testa o banco); requests 100m/128Mi, limits 500m/256Mi; perfil `restricted`; **sem `replicas`** (o HPA é o dono) |
| `service.yaml` | Service `automotive-workshop-api` | `NodePort` (30080 em homologação, 30081 em produção): o NLB interno do API Gateway aponta para essa porta nos nós |
| `hpa.yaml` | HorizontalPodAutoscaler | 2–8 réplicas, CPU 70 % / memória 80 %, scale-down estabilizado em 120 s |
| `migration-job.yaml` | Job `automotive-workshop-api-migrate-<id>` | `migrate/migrate:v4.20.1 up`, migrations de um ConfigMap gerado de `migrations/`, `backoffLimit: 0` |
| `bootstrap-admin-job.yaml` | Job `automotive-workshop-api-bootstrap-admin-<id>` | `/bootstrap-admin` com a imagem da API: cria o primeiro administrador (idempotente) |
| `templates/secrets.example.yaml` | — | **referência das chaves, nunca aplicar** |
| `load-test/load-generator-job.yaml` | Job de carga | evidência do HPA, nunca parte do deploy |

Os arquivos declaram o namespace `automotive-workshop` e a porta 30080. O deploy troca os dois
pelos do ambiente ao renderizar (kustomize embutido no `kubectl`). Namespaces, metrics-server,
banco e segredos de aplicação pertencem aos repositórios de infraestrutura. Os Secrets do
Kubernetes e o ConfigMap de migrations são criados no deploy e nunca vão para o Git com valores.

## Regras

1. **Nunca `kubectl apply -f k8s/`.** A ordem importa, os Jobs precisam de nome único por
   execução e o namespace e a porta dependem do ambiente. O template de Secret fica em
   `templates/` para que um `apply -f k8s/` (não recursivo) não sobrescreva credenciais reais
   com `REPLACE_ME`.
2. **Imagem imutável.** Os arquivos nomeiam `ghcr.io/os-fiapudos/automotive-workshop-api`
   sem tag; o deploy injeta `:<sha>@sha256:<digest>` de uma imagem publicada pelo pipeline.
3. **Ordem:** Secrets + ConfigMap de migrations → Job de migração `Complete` → Job de
   bootstrap `Complete` → ConfigMap/Deployment/Service/HPA → rollout. Se a migração falhar,
   nada da aplicação é aplicado.

## Deploy: `scripts/deploy.sh`

O mesmo script roda na CI (uma etapa por vez) e na máquina local:

```bash
# EKS (segredos do Secrets Manager; credenciais do Learner Lab nas variáveis AWS_*)
export DEPLOY_ENV=homologacao EKS_CLUSTER_NAME=automotive-workshop AWS_REGION=us-east-1
export IMAGE='ghcr.io/os-fiapudos/automotive-workshop-api:<sha>@sha256:<digest>'
scripts/deploy.sh up      # check → kubeconfig → config → migrate → bootstrap → rollout → smoke → evidence

# Cluster de teste (kind), segredos por variável de ambiente
export DEPLOY_ENV=local KUBE_CONTEXT=kind-teste SECRETS_SOURCE=env \
       DATABASE_URL=... JWT_SECRET=... EXTERNAL_NOTIFICATION_SECRET=... \
       EXTERNAL_STATUS_UPDATE_SECRET=... ADMIN_EMAIL=... ADMIN_PASSWORD=...
scripts/deploy.sh up

scripts/deploy.sh check   # só renderiza e valida, sem cluster (make deploy-check)
```

Todas as variáveis estão no cabeçalho de [`scripts/deploy.sh`](../scripts/deploy.sh). O
script nunca usa o contexto do `kubectl` selecionado por acaso (exige `EKS_CLUSTER_NAME` ou
`KUBE_CONTEXT`), nunca imprime um segredo e nunca destrói nada. O namespace só é criado no
ambiente `local`; em homologação e produção ele vem do Terraform.

| Ambiente | Namespace | NodePort | Segredos |
| --- | --- | --- | --- |
| `homologacao` | `automotive-workshop-hml` | 30080 | `automotive-workshop/homologacao/app` e `/database` |
| `producao` | `automotive-workshop-prd` | 30081 | `automotive-workshop/producao/app` e `/database` |
| `local` | `automotive-workshop` | 30080 | variáveis de ambiente |

## Acesso à API

Na nuvem, pelo API Gateway do ambiente (saída `api_endpoint` do stack `edge` do
`automotive-workshop-infra-k8s`):

```bash
curl -i "$API_ENDPOINT/ready"
# Swagger UI: $API_ENDPOINT/docs
```

Num cluster de teste, por `port-forward` (fixa um único pod: serve para consumir a API, não
para provar a distribuição de carga):

```bash
kubectl -n automotive-workshop port-forward svc/automotive-workshop-api 8080:8080
curl -i http://localhost:8080/ready
```

## Autoscaling (HPA) e resiliência

```bash
kubectl -n "$NAMESPACE" get hpa -w               # CPU/memória reais, réplicas 2–8
NAMESPACE=automotive-workshop-hml make k8s-hpa-load       # scripts/k8s-evidence.sh hpa-load
NAMESPACE=automotive-workshop-hml make k8s-pod-recovery   # scripts/k8s-evidence.sh pod-recovery
```

- `hpa-load` cria o Job de `load-test/` com nome único no namespace escolhido, com requisições
  a `/health` **pelo Service dentro do cluster**, para que o kube-proxy distribua entre os
  pods. Registra réplicas, CPU/memória do HPA e `kubectl top` a cada 15 s e falha se o HPA não
  escalar. Resultado em `evidence/hpa-load-<data>/`. Ajuste com `LOAD_WORKERS`,
  `LOAD_DURATION` e `COOLDOWN_SECONDS`.
- O scale-up reage em 15–30 s. O scale-down espera 120 s de estabilização e reduz no máximo
  50 % por minuto.
- No EKS, o node group vai de 2 a 4 nós (ADR-002). Não há Cluster Autoscaler: se os pods
  não couberem nos nós, o número de nós é ajustado no Terraform.
- `pod-recovery` apaga um pod pronto e mede o tempo até a reposição ficar pronta, conferindo
  que o Service nunca ficou sem endpoint.

## Diagnóstico

| Sintoma | Verifique |
| --- | --- |
| `hpa` mostra `<unknown>` | `kubectl -n kube-system get pods -l app.kubernetes.io/name=metrics-server`; aguarde ~1 min |
| Pod não fica `Ready` | `/ready` responde 503 quando o banco não responde: `DATABASE_URL`, security group do RDS, `sslmode=require` |
| Pod `CreateContainerConfigError` | Secret ausente ou sem uma chave: `kubectl -n <ns> describe pod <pod>` |
| `ErrImagePull` / `ImagePullBackOff` | referência da imagem ou credencial de pull (pacote privado: `REGISTRY_USERNAME`/`REGISTRY_PASSWORD`) |
| Pod rejeitado com `violates PodSecurity "restricted"` | o manifest perdeu algum campo de `securityContext` |
| API em `CrashLoopBackOff` | `kubectl -n <ns> logs deploy/automotive-workshop-api` (logs JSON); em geral `DATABASE_URL` ou segredos `EXTERNAL_*` iguais |
| Job de migração `Failed` | logs do Job; banco "dirty": README raiz, seção de migrations |

## Limites

- Encerramento: a API trata `SIGTERM` e drena as requisições em até 20 s; o `preStop` de 5 s
  dá tempo para o Service tirar o pod antes disso (5 + 20 < `terminationGracePeriodSeconds`
  30).
- TLS termina no API Gateway; dentro da VPC o tráfego até os nós é HTTP.
- O HPA escala pods; o número de nós é limitado pelo node group (2–4).
