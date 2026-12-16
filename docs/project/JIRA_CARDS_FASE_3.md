# Cards da Fase 3 para o Jira — instruções para o Claude

## O que fazer

Crie no Jira os cards deste arquivo, no projeto **FP** do site **fiapudos.atlassian.net**
(board: https://fiapudos.atlassian.net/jira/software/projects/FP/boards/1/backlog).

Regras:

1. **Crie somente o que está aqui:** 1 Epic e 17 Tasks. Não acrescente cards, subtarefas,
   critérios ou detalhes. O conteúdo vem de `docs/project/PLANO_FASE_3.md` e do PDF do Tech
   Challenge (Fase 3).
2. **Antes de criar**, busque as issues que já existem no FP (`project = FP`). Se houver card
   equivalente, não duplique: me mostre os possíveis duplicados e pergunte.
3. **Tipos:** o `## Epic` vira **Epic**. Cada `### Task` vira **Task** filha do Epic (campo
   *parent*). Se o projeto não tiver o tipo Task, use Story; se não tiver nenhum dos dois, pergunte.
4. **Título:** use exatamente o texto do cabeçalho, com o prefixo `F3-xx`.
5. **Descrição:** copie o bloco abaixo do cabeçalho. Os itens com `[ ]` viram uma checklist (task
   list) dentro da descrição, não subtarefas. Os códigos R01–R24 e D1–D21 se referem às seções 1 e
   6 do `PLANO_FASE_3.md`.
6. **Label:** `fase-3` em todos os cards.
7. **Não atribua** responsável, sprint, prioridade nem estimativa.
8. **No final**, me devolva uma tabela `F3-xx → chave no Jira (FP-nnn)` e a lista dos cards que não
   puderam ser criados, com o motivo.

---

## Epic — Fase 3: Tech Challenge 13SOAT

Elevar a aplicação a operação corporativa: API Gateway e autenticação por CPF via function
serverless, 4 repositórios com CI/CD e deploy automático na nuvem, banco gerenciado, cluster
Kubernetes com escalabilidade via Terraform, observabilidade com Datadog ou New Relic,
documentação de arquitetura, vídeo e PDF de entrega.

Fonte: `docs/project/PLANO_FASE_3.md` e o PDF "13SOAT - Fase 3 - Tech Challenge".

### F3-01 — Tomar as decisões técnicas da Fase 3
- Requisitos: R17, R18 (rascunhos).
- Bloqueia: todas as outras tasks, cada uma nas dúvidas que cita.
- Checklist, uma linha por dúvida aberta da seção 6.2 do plano:
  - [ ] D1 — nuvem e conta/crédito
  - [ ] D2 — rotas sensíveis protegidas por CPF e como isolar as rotas administrativas
  - [ ] D3 — só CPF, ou também CNPJ
  - [ ] D4 — onde o JWT é validado (gateway, API ou os dois) e o algoritmo/segredo compartilhado
  - [ ] D5 — repositório do Terraform do API Gateway
  - [ ] D7 — isolamento entre homologação e produção
  - [ ] D8 — Datadog ou New Relic, e a biblioteca de APM/traces
  - [ ] D10 — o que conta como falha no processamento de OS
  - [ ] D12 — se há ajuste no modelo relacional
  - [ ] D13 — nomes dos repositórios e local da documentação transversal
  - [ ] D14 — destino do kind, do `infra/` e do deploy efêmero
  - [ ] D15 — se o escalonamento exige autoscaling de nós além do HPA
  - [ ] D16 — se a notificação por e-mail vira serverless
  - [ ] D17 — formato do link de Swagger/Postman nos READMEs
  - [ ] D18 — dashboards como código ou configurados na UI
  - [ ] D19 — linguagem da function e sincronização da validação de CPF
  - [ ] D20 — respostas da function e TTL do token de cliente
  - [ ] D21 — escopo do monitoramento de uptime
- Pronto quando: cada decisão está registrada como rascunho de RFC/ADR.

### F3-02 — Criar os repositórios e configurar a governança
- Requisitos: R04, R06a, R06b, R06c, R24.
- Dúvidas que bloqueiam: D1, D7, D13.
- Checklist:
  - [ ] Criar os 3 repositórios novos: Lambda, Infra K8s e Infra DB.
  - [ ] Definir o que fica no repositório atual (Repo App) e o que vai para cada repositório novo.
  - [ ] Proteger a `main` e exigir PR para merge nos 4 repositórios.
  - [ ] Criar a branch `develop` e os Environments de homologação e produção, com seus secrets.
  - [ ] Configurar as credenciais de nuvem dos pipelines (OIDC ou secrets).
  - [ ] Adicionar o usuário `soat-architecture` aos 4 repositórios.
- Pronto quando: os 4 repositórios existem com essas regras aplicadas.

### F3-03 — Escrever as specs SDD dos itens de código
- Requisitos: CLAUDE.md §17.
- Checklist (os nomes das pastas ainda precisam ser confirmados):
  - [ ] `specs/cpf-authentication/`
  - [ ] `specs/observability/`
  - [ ] `specs/cloud-deployment/`
- Pronto quando: cada spec tem `requirements.md`, `design.md` e `tasks.md` revisados.

### F3-04 — Repo Infra K8s: provisionar o cluster gerenciado com Terraform e pipeline
- Requisitos: R05, R06c, R10, R11.
- Dúvidas que bloqueiam: D1, D7, D15.
- Depende de: F3-02.
- Checklist:
  - [ ] Trazer de `infra/` os arquivos `providers`, `versions`, `variables`, `outputs`, `namespace`
    e `metrics-server`, trocando o kind pelo cluster gerenciado, com node group e rede.
  - [ ] Não levar `cluster.tf` nem `postgres.tf`.
  - [ ] Configurar o backend remoto do state e separar homologação e produção.
  - [ ] Criar o pipeline: `fmt`, `validate` e `plan` no PR; `apply` por branch (`develop` e
    `main`).
  - [ ] Expor os outputs (cluster, namespace, endpoint e rede) para o Repo App e o Repo DB.
- Pronto quando: um merge em `develop` ou `main` aplica o cluster no ambiente correspondente.

### F3-05 — Repo Infra DB: provisionar o PostgreSQL gerenciado com Terraform e pipeline
- Requisitos: R05, R06c, R09, R11.
- Depende de: F3-04 (rede).
- Checklist:
  - [ ] PostgreSQL 16 com subnet group, security group (acesso só do cluster e da function),
    backup, `sslmode` obrigatório e segredo da senha.
  - [ ] Outputs de endpoint e secret para o Repo App e o Repo Lambda.
  - [ ] Pipeline: `plan` no PR; `apply` por branch.
- Pronto quando: um merge em `develop` ou `main` aplica o banco no ambiente correspondente.

### F3-06 — Repo App: fazer o deploy no cluster e no banco da nuvem
- Requisitos: R05, R06c, R21.
- Dúvidas que bloqueiam: D7, D14.
- Depende de: F3-04, F3-05.
- Checklist:
  - [ ] Remover o `infra/` e as partes do deploy efêmero com kind, conforme D14.
  - [ ] No `ci.yml`: `publish` para o registry escolhido e `deploy` por branch (`develop` para
    homologação, `main` para produção), na ordem migration Job → bootstrap Job → rollout → smoke.
  - [ ] Apontar `k8s/`, `.env.example` e `internal/shared/config` para o banco gerenciado.
- Pronto quando: um merge em `develop` ou `main` publica a aplicação e o smoke passa.

### F3-07 — Repo Lambda: function de autenticação por CPF
- Requisitos: R03a, R03b, R03c, R05, R08, R13e.
- Dúvidas que bloqueiam: D2, D3, D5, D8, D19, D20.
- Depende de: F3-03, F3-05.
- Checklist:
  - [ ] Handler: valida o CPF, consulta a existência e o status do cliente e emite o JWT. As
    respostas de erro seguem D20.
  - [ ] Validação de CPF portada de `internal/shared/document`, com os mesmos testes.
  - [ ] Query parametrizada; credenciais e segredo do JWT lidos do secret store.
  - [ ] Testes: CPF inválido, cliente inexistente, cliente inativo e token válido.
  - [ ] Terraform da function: runtime, IAM, rede e segredos.
  - [ ] Pipeline: teste → build → deploy por branch. Incluir `Dockerfile` só se o empacotamento for
    por imagem.
  - [ ] Logs em JSON com correlação, enviados à ferramenta de monitoramento.
- Pronto quando: a function, publicada na nuvem, devolve um JWT para um cliente ativo.

### F3-08 — Provisionar o API Gateway
- Requisitos: R01, R07.
- Dúvidas que bloqueiam: D4, D5.
- Depende de: F3-06, F3-07.
- Checklist:
  - [ ] Terraform do gateway, no repositório definido em D5, roteando para a API e para a function.
  - [ ] Validar o JWT no gateway, somente se D4 decidir assim.
- Pronto quando: o tráfego para a API e para a function passa pelo gateway.

### F3-09 — Repo App: proteger as rotas sensíveis com o token de CPF
- Requisitos: R02.
- Dúvidas que bloqueiam: D2, D4.
- Depende de: F3-07, F3-08.
- Checklist:
  - [ ] `middleware` e `token` aceitam o JWT da function, com o token de cliente distinguível do
    token administrativo.
  - [ ] Aplicar a proteção nas rotas definidas em D2 e definir o comportamento de
    `GET /api/v1/auth/me` com token de cliente.
  - [ ] Atualizar o esquema de segurança no `docs/api/openapi.yaml`.
- Pronto quando: os testes provam que o token de cliente acessa as rotas de D2 e é recusado nas
  rotas administrativas.

### F3-10 — Repo App: logs JSON, correlação, latência e traces
- Requisitos: R12, R13a, R13e.
- Dúvida que bloqueia: D8.
- Depende de: F3-03.
- Checklist:
  - [ ] Trocar todos os `log.Printf` por `log/slog` com saída em JSON.
  - [ ] Middleware em `internal/shared/` que gera ou propaga o correlation ID e registra método,
    rota, status e latência.
  - [ ] APM e traces com a biblioteca definida em D8 (dependência nova, CLAUDE.md §12).
- Pronto quando: cada requisição gera um log JSON com correlation ID e latência, e o trace aparece
  na ferramenta.

### F3-11 — Repo App: emitir os sinais de OS e de integrações para dashboards e alertas
- Requisitos: R13d, R14a, R14b, R14c.
- Dúvida que bloqueia: D10.
- Depende de: F3-10.
- Checklist:
  - [ ] Evento de criação de OS (R14a).
  - [ ] Evento de transição de status com a duração no status anterior (R14b). Diagnóstico =
    `IN_DIAGNOSIS`, Execução = `IN_PROGRESS`, Finalização = `COMPLETED`.
  - [ ] Sinal de falha nas integrações: Resend, webhook de decisão do orçamento e atualização de
    status pelo n8n (R14c).
  - [ ] Sinal de falha no processamento de OS, conforme D10 (R13d).
- Pronto quando: os sinais são emitidos e cobertos por testes.

### F3-12 — Configurar a ferramenta de monitoramento: agente, uptime, alerta e dashboard
- Requisitos: R12, R13a–e, R14a–c.
- Dúvidas que bloqueiam: D8, D10, D18, D21.
- Depende de: F3-04, F3-06, F3-11.
- Checklist:
  - [ ] Conta ou trial, com as chaves guardadas como secrets.
  - [ ] Agente instalado no cluster via Terraform/Helm, com anotações no `k8s/deployment.yaml`.
  - [ ] Monitor de uptime sobre `/health`, passando pelo gateway.
  - [ ] Alerta de falha no processamento de OS.
  - [ ] Dashboard com latência, CPU/memória, volume diário de OS, tempo médio por status e falhas
    nas integrações.
- Pronto quando: o dashboard e o alerta funcionam com dados reais.

### F3-13 — Justificar o banco de dados e documentar o modelo com diagramas ER
- Requisitos: R19.
- Dúvidas que bloqueiam: D12, D13.
- Checklist:
  - [ ] Migration de ajuste no modelo, somente se D12 decidir que haverá ajuste. Atualizar junto
    `schema.sql`, `entities.md` e `seed.sql`.
  - [ ] Justificativa formal da escolha do banco e dos ajustes.
  - [ ] Diagramas ER com a explicação dos relacionamentos.
- Pronto quando: o documento está publicado no local definido em D13.

### F3-14 — Documentar a arquitetura: diagramas, RFCs e ADRs
- Requisitos: R15, R16, R17, R18.
- Dúvida que bloqueia: D13.
- Checklist:
  - [ ] Diagrama de componentes: nuvem, APIs, banco e monitoramento.
  - [ ] Diagrama de sequência: autenticação e abertura de OS.
  - [ ] RFCs: escolha da nuvem, do banco e da estratégia de autenticação.
  - [ ] ADRs: padrão de comunicação, uso de HPA e as decisões permanentes de D2, D4 e D6.
- Pronto quando: todos os itens estão publicados no local definido em D13.

### F3-15 — Escrever os READMEs dos 4 repositórios
- Requisitos: R20, R21, R22.
- Dúvida que bloqueia: D17.
- Checklist. Cada README traz propósito, tecnologias, execução e deploy, diagrama do repositório,
  link do Swagger/Postman e link do deploy ativo, quando se aplicar:
  - [ ] Repo App
  - [ ] Repo Lambda
  - [ ] Repo Infra K8s
  - [ ] Repo Infra DB
  - [ ] Atualizar `CLAUDE.md`, `specs/architecture.md` e `docs/security/security-report.md`.
- Pronto quando: os 4 READMEs cobrem o R22.

### F3-16 — Verificar a entrega em homologação e produção
- Depende de: F3-01 a F3-15.
- Pronto quando: o checklist da seção 5 do `PLANO_FASE_3.md` está completo nos dois ambientes.

### F3-17 — Gravar o vídeo e entregar o PDF
- Requisitos: R23, R24.
- Depende de: F3-16.
- Checklist:
  - [ ] Vídeo com até 15 minutos, no YouTube ou Vimeo (público ou não listado), mostrando:
    autenticação com CPF, pipeline de CI/CD, deploy automatizado, consumo das APIs protegidas,
    dashboard ao vivo e logs e traces.
  - [ ] PDF único no Portal do Aluno com os links dos 4 repositórios, o link do vídeo, os links da
    documentação e a confirmação do `soat-architecture`.
- Pronto quando: o PDF foi entregue no Portal do Aluno.
