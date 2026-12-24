# Requirements — Autenticação por CPF/CNPJ e papéis no JWT (Fase 3)

Status: **Rascunho para revisão do time** (2026-12-24). Card: FP-59 (F3-03) para a spec,
FP-63 (F3-07, function) e FP-65 (F3-09, API) para a implementação.
Decisões de origem: `docs/project/PLANO_FASE_3.md` §6.4 (D2, D3, D4, D19, D20),
[ADR-001](../../docs/architecture/adrs/adr-001-papeis-no-jwt.md) e
[RFC-003](../../docs/architecture/rfcs/rfc-003-autenticacao-por-cpf.md).

Esta spec **não decide de novo** nada do que a PR #51 decidiu. Ela fecha os pontos que o
ADR-001 deixou explicitamente para cá ("caminhos finais na spec `specs/cpf-authentication/`")
e transforma as decisões em requisitos verificáveis.

## 1. Contexto

R02/R03 do enunciado pedem uma function serverless que valide o CPF, consulte a existência e
o status do cliente e devolva um JWT aceito pelas APIs protegidas. Hoje a API só emite JWT
para administradores (`POST /api/v1/auth/login`) e `token.Verify` aceita qualquer token
HS256 válido: um token de cliente assinado com o mesmo `JWT_SECRET` passaria em todas as
rotas administrativas (risco registrado em D4).

## 2. Histórias

- **H1 — cliente:** como cliente da oficina, quero me autenticar informando só o meu CPF ou
  CNPJ e consultar as minhas ordens de serviço, decidindo o orçamento das minhas OS.
- **H2 — oficina:** como administrador, quero ter a garantia de que um token de cliente
  nunca acessa as rotas administrativas.

## 3. Regras de negócio

### Function de autenticação (repositório `automotive-workshop-lambda-auth`)
- **BR1 (D3):** aceita CPF e CNPJ, inclusive o CNPJ alfanumérico, com a mesma normalização e
  validação de dígitos de `internal/shared/document`. O algoritmo é **copiado** junto com os
  mesmos casos de teste (D19).
- **BR2 (D20):** documento ausente, malformado ou com dígito verificador inválido → **400**.
- **BR3 (D20):** cliente inexistente **ou** `INACTIVE` → o **mesmo 401 genérico** (mesmo
  código e mesma mensagem), para não revelar quem é cliente da oficina.
- **BR4 (D4):** cliente `ACTIVE` → **200** com um JWT HS256 assinado com o mesmo
  `JWT_SECRET` da API, claims `sub` = id (UUID) do cliente, `role` = `customer`, `iat`, `exp`
  = emissão + **1h** (D20).
- **BR5:** a consulta a `customers` é somente leitura e parametrizada (CLAUDE.md §13).
  `JWT_SECRET` e a string de conexão vêm de um secret store da AWS, nunca do código.
- **BR6:** nenhum log contém o documento completo, o token ou o segredo (BR5 de
  `specs/auth/`). O documento aparece, no máximo, mascarado (últimos 2 caracteres).

### API (este repositório)
- **BR7 (D4):** todo JWT carrega `role`. `token.Verify` recusa (401) token sem `role` ou com
  `role` diferente de `admin`/`customer`.
- **BR8 (D2):** o login administrativo continua e passa a emitir `role=admin`.
- **BR9 (D2):** **todas as rotas que hoje exigem JWT passam a exigir `role=admin`.** Token
  válido com outro papel → **403** `FORBIDDEN`. Token ausente/inválido continua **401**.
- **BR10 (D2):** `GET /api/v1/auth/me` com token de cliente → **403**.
- **BR11 (D2):** rotas novas do cliente aceitam **só** `role=customer` (token admin → 403) e
  restringem os dados ao cliente do `sub`. Uma OS de outro cliente é respondida como **404**
  (mesma resposta de uma OS inexistente), para não revelar que ela existe.
- **BR12 (D2):** as rotas de acompanhamento com token por posse (RF12), as rotas externas com
  segredo compartilhado, `/health`, `/ready`, `/docs` e o login **não mudam**.
- **BR13:** a decisão do orçamento pelo cliente autenticado passa pelo **mesmo núcleo**
  (`decideQuote`) dos outros canais: mesmas pré-condições, mesma transação, mesmo histórico.

## 4. Critérios de aceite

| # | Critério |
|---|---|
| AC1 | Function: CPF válido de cliente ativo → 200 com token cujo `role` é `customer`, `sub` é o id do cliente e `exp - iat` = 3600 s. |
| AC2 | Function: CNPJ numérico e alfanumérico válidos de clientes ativos → 200. |
| AC3 | Function: documento vazio, com tamanho errado ou dígito inválido → 400 `INVALID_DOCUMENT`. |
| AC4 | Function: cliente inexistente e cliente inativo → respostas 401 **byte a byte iguais**. |
| AC5 | Function: falha de banco → 500 sem detalhes internos no corpo. |
| AC6 | API: token sem `role`, com `role` desconhecido, expirado ou com outra assinatura → 401. |
| AC7 | API: token `customer` em qualquer rota administrativa (amostra: `/auth/me`, `/customers`, `/service-orders`, `/products`, `/services`, `/vehicles`) → 403 `FORBIDDEN`. |
| AC8 | API: token `admin` nas rotas `/api/v1/customer/me*` → 403. |
| AC9 | API: o token emitido pela function (mesmo segredo) é aceito pelas rotas do cliente. |
| AC10 | API: `GET /customer/me/service-orders` lista só as OS do cliente do token. |
| AC11 | API: detalhe/aprovação/reprovação de OS de outro cliente → 404, sem efeito colateral. |
| AC12 | API: aprovar o orçamento enviado da própria OS → OS `IN_PROGRESS`, orçamento `APPROVED`, entrada `approval` no histórico (mesmo resultado do canal por token de acompanhamento). |
| AC13 | API: o login administrativo continua funcionando e o token emitido passa no `/auth/me`. |

## 5. Fora de escopo

- Validação do JWT no API Gateway (authorizer): descartada por D4; o gateway só roteia.
- Refresh token, logout e revogação de token de cliente (TTL de 1h limita a exposição).
- Resolver `httpx` × `apierror` (CLAUDE.md §17, decisão aberta 1): o 403 usa o mesmo
  envelope do `RequireAuth` (`httpx`), como o ADR-001 já registra.

## 6. Pontos para o time confirmar (propostas desta spec)

1. **Caminho da function no gateway:** proposta `POST /api/v1/auth/customer/login`, corpo
   `{"document": "..."}`, resposta com o mesmo formato do login administrativo
   (`access_token`, `token_type`, `expires_in`). O ADR-001 não fixou esse caminho.
2. **Caminhos das rotas do cliente:** os quatro do ADR-001, com os sufixos de decisão
   `.../quote/approve` e `.../quote/reject` (inglês, convenção do CLAUDE.md §8).
3. **Cliente desativado com token ainda válido:** a API continua atendendo até o token
   expirar (no máximo 1h); a function já recusa emitir um novo. Se o time quiser corte
   imediato, a API passa a consultar o status a cada requisição do cliente.
