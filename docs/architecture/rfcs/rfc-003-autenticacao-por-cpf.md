# RFC-003 — Autenticação por CPF/CNPJ

- **Status:** Aprovado (2026-12-29)
- **Data:** 2026-12-16
- **Dúvidas:** D3, D4, D19, D20 (`docs/project/fase-3/plano.md` §6.4). As rotas protegidas e os papéis estão na ADR-001.

## Contexto
R02/R03 pedem uma function serverless que valide o CPF, consulte a existência e o status do
cliente e devolva um JWT aceito pelas APIs protegidas. A API já emite e valida JWT HS256 (só
para administradores) e já valida CPF/CNPJ em `internal/shared/document`.

## Decisão
- **Function em Go** (Lambda, runtime `provided.al2023`, pacote zip), no repositório
  `automotive-workshop-lambda-auth`, exposta pelo API Gateway.
- **Aceita CPF e CNPJ** (inclusive o alfanumérico) (D3). A validação é **copiada** de
  `internal/shared/document` com os mesmos casos de teste (D19).
- **Fluxo:** normaliza e valida o documento → consulta `customers` por `document` (query
  parametrizada) → exige `status = ACTIVE` → emite o JWT.
- **Token (D4):** HS256 com o mesmo `JWT_SECRET` da API, lido de um secret store da AWS. Claims:
  `sub` = id do cliente, `role` = `customer`, `exp` = 1h. A validação acontece na API; o gateway
  só roteia.
- **Respostas (D20):** documento malformado ou dígito inválido → 400. Cliente inexistente **ou**
  `INACTIVE` → o mesmo 401 genérico, para não revelar quem é cliente da oficina.

## Alternativas consideradas
- Só CPF: deixa os clientes PJ sem acesso.
- Respostas distintas (404/403): permitem enumerar clientes pelo documento.
- Validação no gateway (authorizer): é defesa em profundidade, mas aumenta o Terraform e a
  depuração. Pode ser reavaliada.
- Módulo Go compartilhado para a validação: fonte única, mas cria um 5º artefato versionado.

## Consequências
- O segredo é compartilhado entre API e function: rotacionar exige atualizar os dois.
- A cópia da validação pode divergir: os READMEs e a spec registram que as duas mudam juntas.
- A function lê diretamente a tabela `customers` (acoplamento ao schema, ver ADR-003).
