# Tasks — Deploy em nuvem

| # | Tarefa | Card | Situação |
|---|---|---|---|
| T1 | Remover `infra/`, fases `infra`/`destroy`, alvos `infra-*`, parte `infra/**` do `iac.yml`; `k8s-evidence.sh` adaptado em vez de removido (desvio registrado no BR1) | F3-06 | ✅ |
| T2 | `scripts/deploy.sh`: `DEPLOY_ENV`, `kubeconfig`, `SECRETS_SOURCE=aws\|env`, NodePort, `/ready` no smoke | F3-06 | ✅ |
| T3 | `ci.yml`: `publish` em develop/main, `deploy` por Environment com `CLOUD_DEPLOY_ENABLED` | F3-06 | ✅ |
| T4 | `k8s/`: Service NodePort, readiness `/ready`, ConfigMap OTel | F3-06 | ✅ |
| T5 | `/docs` (Swagger UI) e `/docs/openapi.yaml` | F3-06 (D17) | ✅ |
| T6 | Repositório `automotive-workshop-infra-k8s` (cluster + edge + New Relic + pipeline) | F3-04, F3-08, F3-12 | ✅ local (`terraform validate` dos 3 stacks, `shellcheck`, `actionlint`; repositório sem commit nem remote) / ⏳ apply |
| T7 | Repositório `automotive-workshop-infra-db` (RDS + segredos + bootstrap SQL + pipeline) | F3-05 | ✅ local (`terraform validate`; SQL do bootstrap testado em PostgreSQL 16 com master sem superuser, idempotente, permissões da Lambda conferidas) / ⏳ apply |
| T8 | Validar o deploy num cluster local (kind) com `SECRETS_SOURCE=env` | F3-06 | ✅ kind v0.33.0 (Kubernetes 1.37): `deploy.sh up` completo (migração, bootstrap, rollout 2/2, smoke com `/ready` e `/docs`, evidências sem segredos); senha errada do banco → migração `Failed` e rollout bloqueado |
| T9 | Criar os repositórios no GitHub, Environments, secrets, variável `CLOUD_DEPLOY_ENABLED` | F3-02 | ⏳ time |
| T10 | Primeiro `apply` na AWS e deploy em homologação/produção | F3-04–F3-08 | ⏳ AWS |

Legenda (revisado em 2026-12-24, ao fim da implementação): ✅ implementado e validado localmente · ⏳ depende da AWS ou do time.
