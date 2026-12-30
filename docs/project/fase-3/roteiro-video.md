# Roteiro do vídeo da Fase 3

- **Card:** FP-73 (F3-17)
- **Requisito:** R23. Vídeo no YouTube ou Vimeo, público ou não listado, com até 15 minutos.
- **Relacionado:** [mapeamento da entrega](mapeamento-entrega.md), [rascunho do PDF](entrega.md)

O enunciado pede seis demonstrações: autenticação com CPF, execução da pipeline de CI/CD,
deploy automatizado, consumo das APIs protegidas, dashboard de monitoramento com análise ao
vivo e logs e traces em execução. O time decidiu seguir sem New Relic (FP-68), então o roteiro
não tem o dashboard nem os traces: mostra os logs JSON direto do cluster e usa o tempo que
sobrou para a escalabilidade (HPA). São 13 minutos, com 2 de folga.

## 1. Antes de gravar

| # | Preparação | Como |
|---|---|---|
| A1 | Sessão do Learner Lab ativa, com mais de 1 hora restante | Página do lab |
| A2 | Credenciais da sessão nos Environments | `automotive-workshop-infra-k8s/scripts/set-aws-credentials.sh` |
| A3 | Ambientes no ar | `scripts/first-deploy.sh` (primeira vez) ou o último deploy verde |
| A4 | Endpoints em variáveis do terminal | `API=https://ls4y3n79ge.execute-api.us-east-1.amazonaws.com` (homologação; produção é `https://1p9ly86l9k.execute-api.us-east-1.amazonaws.com`) |
| A5 | Senha do admin do ambiente | Secrets Manager `automotive-workshop/homologacao/app`, chaves `ADMIN_EMAIL` e `ADMIN_PASSWORD` |
| A6 | Abas abertas: Actions do repositório da API e Swagger em `$API/docs`. Terminal com AWS CLI e `kubectl` instalados, apontando para o cluster (`aws eks update-kubeconfig --name automotive-workshop`, com as credenciais da sessão) | Navegador e terminal |
| A7 | Um PR pequeno e pronto para mostrar a pipeline (ex.: ajuste de texto no README) | Branch a partir da `develop` |
| A8 | Dados de exemplo fictícios: CPF `123.456.789-09`, placa `ABC1D23` | Usar sempre estes, nunca dados reais |

## 2. Roteiro

| Tempo | Parte | O que mostrar | Requisito |
|---|---|---|---|
| 0:00 a 1:00 | Abertura | Diagrama de componentes (`docs/architecture/diagramas.md`): API Gateway, Lambda, EKS, RDS. Os 4 repositórios | Contexto |
| 1:00 a 3:30 | Pipeline de CI/CD | Abrir o PR da A7: checks rodando (build, coverage, migrations, security, image). `main` protegida: o botão de merge exige aprovação e checks. Fazer o merge na `develop` | Pipeline |
| 3:30 a 5:30 | Deploy automatizado | O push na `develop` dispara `publish` (imagem no GHCR) e `deploy` em homologação: migração, bootstrap, rollout, smoke autenticado. Mostrar o resumo de evidências do job. `kubectl get pods,hpa -n automotive-workshop-hml` | Deploy |
| 5:30 a 7:30 | Autenticação com CPF | Parte 4.2 abaixo: login do cliente pela Lambda, CPF inválido (400) e cliente inexistente (401) | Autenticação |
| 7:30 a 10:00 | APIs protegidas | Parte 4.3: o token do cliente lê as próprias OS e aprova o orçamento. O mesmo token numa rota de admin recebe 403. Sem token, 401 | APIs protegidas |
| 10:00 a 11:30 | Logs | Parte 4.4: logs JSON da API no cluster, filtrados pelo `X-Correlation-ID` da abertura da OS (método, rota, status e latência da requisição) | Logs |
| 11:30 a 13:00 | Escalabilidade | `NAMESPACE=automotive-workshop-hml scripts/k8s-evidence.sh hpa-load`: o HPA sobe pods com a carga. `kubectl get hpa -n automotive-workshop-hml -w` em outra janela | Contexto |

## 3. Falas-chave

- **Autenticação:** a Lambda só lê a tabela `customers`, com um usuário de banco que não tem
  outra permissão. A resposta é igual para cliente inexistente e inativo, para não revelar se
  um CPF está cadastrado.
- **Autorização:** o papel está no JWT. As rotas do cliente pegam o cliente do token, nunca da
  URL, então um cliente não consegue ler a OS de outro.
- **Ambientes:** homologação e produção ficam no mesmo cluster e no mesmo RDS, mas com namespace,
  banco, usuário e segredos separados. `develop` → homologação, `main` → produção.
- **Escalabilidade:** o HPA escala de 2 a 8 pods por CPU e memória, e o node group de 2 a 4 nós.
  Para mostrar, `scripts/k8s-evidence.sh hpa-load` com `NAMESPACE=automotive-workshop-hml`.

## 4. Comandos

Valores fictícios. O token e a senha ficam em variáveis do terminal e não aparecem na tela.

### 4.1 Preparar dados como admin

```bash
TOKEN=$(curl -s -X POST "$API/api/v1/auth/login" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\"}" | jq -r .access_token)

CUSTOMER=$(curl -s -X POST "$API/api/v1/customers" -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Maria Silva","document":"123.456.789-09","phone":"+55 11 91234-5678","email":"maria@example.com"}' | jq -r .id)

curl -s -X POST "$API/api/v1/vehicles" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d "{\"licensePlate\":\"ABC1D23\",\"brand\":\"Fiat\",\"model\":\"Uno\",\"year\":2018,\"color\":\"White\",\"customerId\":\"$CUSTOMER\"}" | jq .

curl -si -X POST "$API/api/v1/service-orders" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"customerDocument":"123.456.789-09","licensePlate":"ABC1D23","notes":"Barulho no freio"}'
# guardar o id da OS e o X-Correlation-ID da resposta (usado na parte 4.4)
```

Para o cliente ter um orçamento a aprovar, avançar a OS com as requisições da pasta
"Service orders" da collection (`docs/api/postman-collection.json`): Start diagnosis,
Compose quote, Send quote to customer. A aprovação fica para o cliente, na parte 4.3.

### 4.2 Login do cliente pela Lambda

```bash
curl -s -X POST "$API/api/v1/auth/customer/login" -H 'Content-Type: application/json' \
  -d '{"document":"111.111.111-11"}' | jq .         # 400 INVALID_DOCUMENT
curl -s -X POST "$API/api/v1/auth/customer/login" -H 'Content-Type: application/json' \
  -d '{"document":"529.982.247-25"}' | jq .         # 401 UNAUTHORIZED: CPF válido, sem cadastro
CUSTOMER_TOKEN=$(curl -s -X POST "$API/api/v1/auth/customer/login" -H 'Content-Type: application/json' \
  -d '{"document":"123.456.789-09"}' | jq -r .access_token)
```

### 4.3 APIs protegidas

```bash
curl -s "$API/api/v1/customer/me" -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq .
curl -s "$API/api/v1/customer/me/service-orders" -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq .
curl -s -X POST "$API/api/v1/customer/me/service-orders/<id da OS>/quote/approve" \
  -H "Authorization: Bearer $CUSTOMER_TOKEN" | jq .
curl -si "$API/api/v1/customers" -H "Authorization: Bearer $CUSTOMER_TOKEN" | head -1   # 403: rota de admin
curl -si "$API/api/v1/customer/me" | head -1                                           # 401: sem token
```

Depois da aprovação, se sobrar tempo, terminar a OS com Start service execution, Finish
service execution, Finalize e Deliver (collection).

### 4.4 Logs

```bash
CORRELATION_ID=<X-Correlation-ID da abertura da OS, parte 4.1>
kubectl logs -n automotive-workshop-hml deploy/automotive-workshop-api --since=30m \
  | grep "$CORRELATION_ID" | jq .
```

## 5. Depois de gravar

- Subir no YouTube como não listado e colocar o link no [rascunho do PDF](entrega.md).
- Conferir a duração (até 15 min) e se o token ou a senha não apareceram na tela.
