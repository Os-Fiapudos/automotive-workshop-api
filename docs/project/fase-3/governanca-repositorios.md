# F3-02 — Repositórios e governança: roteiro de execução

Roteiro com os comandos de governança dos quatro repositórios. Requer o `gh` autenticado
com permissão de administrador na organização `Os-Fiapudos`.

## Situação (2026-12-24)

| Seção | Situação |
|---|---|
| 1. Repositórios | Feito. Os três novos foram criados como públicos, com `main` e `develop` |
| 2. Proteção da `main` | Feito nos quatro, com os checks da tabela. Na API, as configurações que já existiam foram mantidas: commits assinados obrigatórios e **branch travada (`lock_branch`)**, ver a observação na seção 2 |
| 3. Environments | Feito nos quatro. `producao` só aceita deploy de branch protegida |
| 4. Variáveis | Feito: `CLOUD_DEPLOY_ENABLED=false`, `AWS_REGION`, `EKS_CLUSTER_NAME`, `NEW_RELIC_ENABLED=false`, `LAMBDA_AUTH_ENABLED`. **Falta:** as credenciais AWS da sessão (um comando, seção 4) e as chaves do New Relic, se forem usar |
| 5. `soat-architecture` | Convite enviado nos quatro, com acesso de leitura. Fica pendente até ele aceitar |

Repositórios (D13): `automotive-workshop-api`, `automotive-workshop-lambda-auth`,
`automotive-workshop-infra-k8s` e `automotive-workshop-infra-db`.

## 1. Publicar os três repositórios novos

Para cada um (`lambda-auth`, `infra-k8s`, `infra-db`), na pasta local do repositório:

```bash
REPO=automotive-workshop-lambda-auth   # repetir com automotive-workshop-infra-k8s e -infra-db
git status                              # conferir: nada de .env, *.tfstate, *.tfvars, kubeconfig
git add -A && git commit -m "feat: initial commit (Fase 3)"
gh repo create "Os-Fiapudos/$REPO" --private --source=. --remote=origin --push
git switch -c develop && git push -u origin develop && git switch main
```

> Os repositórios podem ser públicos (o enunciado pede os links no PDF). Se forem privados,
> o convite do `soat-architecture` (§5) é obrigatório.

## 2. Proteger a `main` e exigir PR (R06a/R06b)

Os nomes dos checks exigidos são os nomes dos jobs de cada workflow:

| Repositório | Checks |
|---|---|
| `automotive-workshop-api` | `build`, `coverage`, `migrations`, `security`, `image` |
| `automotive-workshop-lambda-auth` | `test`, `package`, `terraform` |
| `automotive-workshop-infra-k8s` | `validate (cluster)`, `validate (edge)`, `validate (observability)`, `scripts` |
| `automotive-workshop-infra-db` | `validate` |

```bash
protect() {  # protect <repo> <check> [<check>...]
  local repo=$1; shift
  local checks; checks=$(printf '"%s",' "$@"); checks="[${checks%,}]"
  gh api -X PUT "repos/Os-Fiapudos/$repo/branches/main/protection" --input - <<JSON
{
  "required_status_checks": { "strict": true, "contexts": $checks },
  "enforce_admins": false,
  "required_pull_request_reviews": { "required_approving_review_count": 1, "dismiss_stale_reviews": true },
  "restrictions": null,
  "allow_force_pushes": false,
  "allow_deletions": false
}
JSON
}
protect automotive-workshop-api build coverage migrations security image
protect automotive-workshop-lambda-auth test package terraform
protect automotive-workshop-infra-k8s "validate (cluster)" "validate (edge)" "validate (observability)" scripts
protect automotive-workshop-infra-db validate
```

Os checks só aparecem como opção depois de rodarem uma vez: faça o primeiro push antes.
Repita para `develop` (trocando `main` na URL) se o time quiser PR também nela.

> **API:** o `PUT` acima substitui a proteção inteira. Na API, que já tinha commits assinados
> obrigatórios e `lock_branch`, a proteção foi regravada repetindo essas configurações, e a
> assinatura foi reativada com `POST .../protection/required_signatures`. Com `lock_branch`
> ligado, a `main` da API é somente leitura: nenhum PR consegue entrar nela, inclusive o merge
> `develop` → `main` que leva a Fase 3 para produção. Desligar quando o time decidir subir para
> produção:
>
> ```bash
> # mesma chamada PUT da proteção atual, com "lock_branch": false
> ```

## 3. Environments `homologacao` e `producao` (R06c)

```bash
for repo in automotive-workshop-api automotive-workshop-lambda-auth automotive-workshop-infra-k8s automotive-workshop-infra-db; do
  gh api -X PUT "repos/Os-Fiapudos/$repo/environments/homologacao" >/dev/null
  # produção só aceita deploy de branch protegida (a main)
  gh api -X PUT "repos/Os-Fiapudos/$repo/environments/producao" --input - >/dev/null <<'JSON'
{ "deployment_branch_policy": { "protected_branches": true, "custom_branch_policies": false } }
JSON
done
```

## 4. Credenciais e variáveis

**Credenciais do AWS Academy (D1)**, por Environment e por repositório. Elas **expiram com a
sessão do Learner Lab (~4 h)**: repetir antes de cada deploy. Um comando grava as três nos 4
repositórios × 2 ambientes, lendo `~/.aws/credentials` ou o bloco "AWS CLI" da página do lab:

```bash
cd automotive-workshop-infra-k8s
scripts/set-aws-credentials.sh            # ou: scripts/set-aws-credentials.sh < bloco.txt
```

Depois, o primeiro deploy completo é `scripts/first-deploy.sh`, no mesmo repositório.

**Variáveis de repositório** (sem valor secreto):

| Variável | Repositórios | Valor |
|---|---|---|
| `CLOUD_DEPLOY_ENABLED` | todos | `false` até a AWS estar pronta; depois `true` |
| `AWS_REGION` | todos | `us-east-1` (confirmar no lab) |
| `TF_STATE_BUCKET` | lambda-auth, infra-k8s, infra-db | opcional: sem ela, `automotive-workshop-tfstate-<id da conta>`, criado pelo job `cluster` |
| `EKS_CLUSTER_NAME` | api, infra-db | `automotive-workshop` |
| `GHCR_PULL_USERNAME` | api | usuário dono do token de pull (só se o pacote da imagem for privado) |
| `NEW_RELIC_ENABLED`, `NEW_RELIC_ACCOUNT_ID`, `NEW_RELIC_REGION`, `ALERT_EMAIL` | infra-k8s | quando houver a conta New Relic |
| `LAMBDA_AUTH_ENABLED` | infra-k8s | `false` se o `edge` for aplicado antes da Lambda |

```bash
gh variable set CLOUD_DEPLOY_ENABLED --repo Os-Fiapudos/automotive-workshop-api --body false
gh variable set AWS_REGION --repo Os-Fiapudos/automotive-workshop-api --body us-east-1
# ... idem para as demais da tabela
```

**Secrets de Environment** além das credenciais AWS:

| Secret | Repositórios |
|---|---|
| `NEW_RELIC_LICENSE_KEY` | api, infra-k8s |
| `NEW_RELIC_API_KEY` | infra-k8s |
| `RESEND_API_KEY` (+ variável `RESEND_FROM_EMAIL`) | api (opcional) |
| `GHCR_PULL_TOKEN` | api (só com pacote privado; token `read:packages`) |

## 5. Acesso do `soat-architecture` (R24)

```bash
for repo in automotive-workshop-api automotive-workshop-lambda-auth automotive-workshop-infra-k8s automotive-workshop-infra-db; do
  gh api -X PUT "repos/Os-Fiapudos/$repo/collaborators/soat-architecture" -f permission=pull
done
gh api "repos/Os-Fiapudos/automotive-workshop-api/invitations" --jq '.[].invitee.login'   # convites pendentes
```

## 6. Conferência

- [ ] Quatro repositórios existem, com `main` e `develop`.
- [ ] `main` protegida: PR obrigatório, 1 aprovação, checks exigidos.
- [ ] Environments `homologacao` e `producao` com as credenciais AWS da sessão atual.
- [ ] `CLOUD_DEPLOY_ENABLED=false` até o primeiro `apply` (os pushes terminam verdes com
      `deploy-skipped`).
- [ ] Convite do `soat-architecture` enviado (aceito ou pendente) nos quatro.
