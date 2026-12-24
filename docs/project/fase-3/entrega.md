# Automotive Workshop API

Tech Challenge — Fase 3 · Pós-Tech FIAP Software Architecture

> **Rascunho do PDF de entrega (R24).** Falta preencher só os campos marcados com `⟨…⟩`
> (link do vídeo e endpoints públicos, que só existem depois do deploy na AWS). Depois,
> exportar para PDF no mesmo formato da entrega da Fase 2 (`../fase-2/entrega.pdf`) e
> apagar esta nota. Os links de documentação apontam para a `main`: só resolvem depois do
> merge `develop` → `main`.

## Links da entrega

| Item | Link |
|---|---|
| Repositório da aplicação (Kubernetes) | https://github.com/Os-Fiapudos/automotive-workshop-api |
| Repositório da function de autenticação (Lambda) | https://github.com/Os-Fiapudos/automotive-workshop-lambda-auth |
| Repositório da infraestrutura Kubernetes (Terraform) | https://github.com/Os-Fiapudos/automotive-workshop-infra-k8s |
| Repositório do banco gerenciado (Terraform) | https://github.com/Os-Fiapudos/automotive-workshop-infra-db |
| Vídeo demonstrativo | ⟨link do YouTube, não listado⟩. Até 15 minutos: autenticação com CPF, pipeline de CI/CD, deploy automatizado, consumo das APIs protegidas, dashboard ao vivo, logs e traces |
| API em homologação | ⟨endpoint do API Gateway de homologação⟩ (Swagger em `/docs`) |
| API em produção | ⟨endpoint do API Gateway de produção⟩ (Swagger em `/docs`) |

O usuário `soat-architecture` foi adicionado, com acesso de leitura, aos quatro repositórios.

## Documentação

| Documento | Link |
|---|---|
| Diagrama de componentes e diagramas de sequência (autenticação e abertura de OS) | [docs/architecture/diagramas.md](https://github.com/Os-Fiapudos/automotive-workshop-api/blob/main/docs/architecture/diagramas.md) |
| Justificativa do banco de dados, diagrama ER e relacionamentos | [docs/architecture/banco-de-dados.md](https://github.com/Os-Fiapudos/automotive-workshop-api/blob/main/docs/architecture/banco-de-dados.md) |
| RFCs (nuvem, banco, autenticação por CPF, observabilidade) | [docs/architecture/rfcs/](https://github.com/Os-Fiapudos/automotive-workshop-api/tree/main/docs/architecture/rfcs) |
| ADRs (papéis no JWT, HPA e node group, padrão de comunicação, migrations) | [docs/architecture/adrs/](https://github.com/Os-Fiapudos/automotive-workshop-api/tree/main/docs/architecture/adrs) |
| Contrato da API (OpenAPI) e collections (Postman, Insomnia, Bruno) | [docs/api/](https://github.com/Os-Fiapudos/automotive-workshop-api/tree/main/docs/api) |
| README de cada repositório, com propósito, tecnologias, execução, deploy e diagrama | links dos repositórios acima |

## Integrantes

| Nome | RM |
|---|---|
| Jean Ferreira dos Santos Cruz Junior | RM376169 |
| João Victor dos Santos Cerqueira | RM376742 |
| Giovane Kenuy Soares Colognesi Rubira Cardona | RM377047 |
| Augusto José Rizzi | RM376119 |
| Lucas Guimarães Fabris | RM376444 |

## Recursos escolhidos

| Recurso | Escolha |
|---|---|
| Nuvem | AWS (AWS Academy Learner Lab), região `us-east-1` |
| API Gateway | Amazon API Gateway HTTP API → VPC link → NLB interno → NodePort do cluster, com throttling e log de acesso sem corpo nem headers |
| Autenticação | AWS Lambda em Go (`provided.al2023`, arm64): valida CPF/CNPJ, confere se o cliente existe e está ativo, e emite um JWT HS256 com `role=customer`, válido por 1 hora |
| Autorização na API | JWT com papel: rotas administrativas exigem `role=admin`; as rotas do cliente (`/api/v1/customer/me*`) exigem `role=customer` e só devolvem os dados do próprio cliente |
| Kubernetes | Amazon EKS 1.35, node group `t3.medium` (2 a 4 nós), HPA por CPU e memória (2 a 8 pods), metrics-server, namespaces separados para homologação e produção |
| Banco de dados | Amazon RDS PostgreSQL 16, privado, criptografado, com SSL obrigatório; um banco e um usuário por ambiente, e um usuário da Lambda que só lê `customers` |
| Infraestrutura como código | Terraform 1.16 com state no S3 (criptografado, versionado, lock nativo), em dois repositórios: cluster e borda; banco |
| CI/CD | GitHub Actions nos quatro repositórios: validação em todo push e PR; `develop` → homologação e `main` → produção; `main` protegida, merge só por PR |
| Observabilidade | New Relic: logs JSON com correlation id, traces OpenTelemetry, dashboard (latência, CPU/memória, volume diário de OS, tempo médio por status, falhas de integração), alertas e monitor de uptime em `/ready` |
| Aplicação | API REST em Go 1.26 (`net/http`), monólito modular em fatias verticais; `service-order` em Clean Architecture com a regra de dependência verificada por teste |
