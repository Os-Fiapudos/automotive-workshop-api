# F3-02 — Repositórios e governança: roteiro de execução

Roteiro com os comandos para o time executar. **Nenhum deles foi executado**: criar
repositórios, mudar a proteção de branch e convidar pessoas na organização `Os-Fiapudos` são
ações do time. Requer o `gh` autenticado com permissão de administrador na organização.

Repositórios (D13): `automotive-workshop-api` (já existe), `automotive-workshop-lambda-auth`,
`automotive-workshop-infra-k8s` e `automotive-workshop-infra-db`. Os três novos estão prontos
localmente, ao lado deste (`git init` feito, **sem commit**).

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
sessão do Learner Lab (~4 h)**: repetir este bloco antes de cada deploy.

```bash
for repo in automotive-workshop-api automotive-workshop-lambda-auth automotive-workshop-infra-k8s automotive-workshop-infra-db; do
  for env in homologacao producao; do
    for name in AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN; do
      gh secret set "$name" --repo "Os-Fiapudos/$repo" --env "$env"   # pede o valor (não fica no histórico do shell)
    done
  done
done
```

**Variáveis de repositório** (sem valor secreto):

| Variável | Repositórios | Valor |
|---|---|---|
| `CLOUD_DEPLOY_ENABLED` | todos | `false` até a AWS estar pronta; depois `true` |
| `AWS_REGION` | todos | `us-east-1` (confirmar no lab) |
| `TF_STATE_BUCKET` | lambda-auth, infra-k8s, infra-db | saída de `scripts/bootstrap-state.sh` (infra-k8s) |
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
