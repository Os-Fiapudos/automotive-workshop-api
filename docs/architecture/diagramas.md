# Diagramas de arquitetura — Fase 3 (R15, R16, F3-14)

Decisões de origem: `docs/project/PLANO_FASE_3.md` §6.4, as [RFCs](rfcs/README.md) e os
[ADRs](adrs/README.md). O modelo de dados está em [banco-de-dados.md](banco-de-dados.md).
Os diagramas usam Mermaid (o GitHub renderiza direto no Markdown).

## 1. Componentes (R15): nuvem, APIs, banco e monitoramento

```mermaid
flowchart LR
    subgraph Clientes
        CLI["Cliente da oficina<br/>(CPF/CNPJ)"]
        ADM["Atendente / admin<br/>(e-mail e senha)"]
        N8N["n8n<br/>(atualização de status)"]
        EXT["Sistema externo<br/>(decisão de orçamento)"]
    end

    subgraph GitHub
        GHA["GitHub Actions<br/>CI/CD dos 4 repositórios"]
        GHCR["GHCR<br/>imagem da API"]
    end

    subgraph AWS["AWS Academy Learner Lab — us-east-1"]
        APIGW["API Gateway HTTP API<br/>1 por ambiente"]
        LAMBDA["Lambda de autenticação<br/>Go, provided.al2023"]
        SM["Secrets Manager<br/>JWT_SECRET, DATABASE_URL..."]

        subgraph VPC["VPC — subnets privadas"]
            NLB["NLB interno<br/>NodePort 30080 hml / 30081 prd"]
            subgraph EKS["EKS (node group t3.medium, 2–4 nós)"]
                subgraph NSH["ns automotive-workshop-hml"]
                    APIH["API (Deployment + HPA)"]
                end
                subgraph NSP["ns automotive-workshop-prd"]
                    APIP["API (Deployment + HPA)"]
                end
                MS["metrics-server"]
                NRI["New Relic nri-bundle<br/>(infra + logs)"]
            end
            RDS[("RDS PostgreSQL 16<br/>automotive_workshop_hml<br/>automotive_workshop_prd")]
        end
    end

    NR["New Relic<br/>APM/traces, logs,<br/>dashboards, alertas, synthetic"]
    RESEND["Resend<br/>(e-mail do orçamento)"]

    CLI -- "POST /api/v1/auth/customer/login" --> APIGW
    CLI -- "Bearer role=customer<br/>/api/v1/customer/me*" --> APIGW
    ADM -- "Bearer role=admin" --> APIGW
    N8N -- "X-External-Status-Secret" --> APIGW
    EXT -- "X-External-Notification-Secret" --> APIGW

    APIGW -- "rota de login (AWS_PROXY)" --> LAMBDA
    APIGW -- "demais rotas (VPC link)" --> NLB
    NLB --> APIH
    NLB --> APIP

    LAMBDA -- "SELECT em customers<br/>(usuário somente leitura)" --> RDS
    LAMBDA --> SM
    APIH --> RDS
    APIP --> RDS
    APIH -. "OTLP (traces)" .-> NR
    APIP -. "OTLP (traces)" .-> NR
    NRI -. "métricas e logs JSON" .-> NR
    NR -. "synthetic GET /ready" .-> APIGW
    APIH -- "orçamento enviado" --> RESEND
    APIP -- "orçamento enviado" --> RESEND
    MS -. "CPU/memória" .-> APIH

    GHA -- "push da imagem" --> GHCR
    GHA -- "terraform apply" --> AWS
    GHA -- "migração, bootstrap, rollout, smoke" --> EKS
```

Pontos que o diagrama resume:

- **Um cluster e um RDS, dois ambientes** (D7): a separação está nos namespaces, nos databases,
  nos usuários do banco, nos segredos (`automotive-workshop/<env>/…`) e em um API Gateway por
  ambiente.
- **Comunicação** (ADR-003): tudo é HTTP síncrono. O gateway é a única entrada pública, e o NLB
  e o RDS ficam em subnets privadas. A Lambda e a API compartilham só o `JWT_SECRET` (D4) e o
  banco, sem chamar uma à outra.
- **Escalabilidade** (ADR-002): o HPA escala os pods pela CPU (metrics-server), e o node group
  vai de 2 a 4 nós.
- **Observabilidade** (RFC-004): logs JSON com `correlation_id`/`trace_id` saem pelo stdout e o
  `nri-bundle` envia para o New Relic, e os traces saem por OTLP direto da API. `X-Correlation-ID`
  é o `requestId` do gateway.
- **Repositórios** (D13): `automotive-workshop-api` (aplicação, `k8s/`, deploy),
  `automotive-workshop-lambda-auth`, `automotive-workshop-infra-k8s` (VPC, EKS, gateway, New
  Relic) e `automotive-workshop-infra-db` (RDS).

## 2. Sequência (R16): autenticação do cliente por CPF/CNPJ

```mermaid
sequenceDiagram
    autonumber
    actor C as Cliente
    participant GW as API Gateway
    participant L as Lambda de autenticação
    participant SM as Secrets Manager
    participant DB as RDS (customers)
    participant API as API (EKS)

    C->>GW: POST /api/v1/auth/customer/login {"document": "529.982.247-25"}
    GW->>L: evento HTTP API v2 (requestId → X-Correlation-ID)
    opt início a frio
        L->>SM: JWT_SECRET (…/app) e DATABASE_URL (…/database-lambda)
    end
    L->>L: normaliza e valida CPF/CNPJ (dígitos verificadores)
    alt documento inválido
        L-->>C: 400 INVALID_DOCUMENT
    else documento válido
        L->>DB: SELECT id, status = 'ACTIVE' FROM customers WHERE document = $1
        alt não encontrado ou INATIVO
            L-->>C: 401 (mesma resposta nos dois casos, D20)
        else cliente ativo
            L->>L: assina JWT HS256 {sub: customer.id, role: customer, exp: +1h}
            L-->>C: 200 {access_token, token_type: Bearer, expires_in: 3600}
        end
    end

    C->>GW: GET /api/v1/customer/me/service-orders (Bearer)
    GW->>API: VPC link → NLB → NodePort
    API->>API: RequireAuthWithRole(customer): assinatura, exp, role
    alt token de admin numa rota de cliente (ou vice-versa)
        API-->>C: 403 FORBIDDEN
    else role=customer
        API->>DB: OS WHERE customer_id = sub
        API-->>C: 200 {items: [...] só do próprio cliente}
    end
```

O documento nunca aparece em log, nem na Lambda nem no access log do gateway. O cliente
**inativo** recebe o mesmo 401 do inexistente, para que o login não confirme se um documento
está cadastrado (D20).

## 3. Sequência (R16): abertura de OS

```mermaid
sequenceDiagram
    autonumber
    actor A as Atendente (admin)
    participant GW as API Gateway
    participant API as API — httpapi
    participant UC as usecase.Opening
    participant DB as RDS
    participant NR as New Relic

    A->>GW: POST /api/v1/service-orders (Bearer role=admin)<br/>{customerDocument | customerId, licensePlate | vehicleId,<br/>requestedServiceIds, requestedProducts, notes}
    GW->>API: X-Correlation-ID = requestId
    API->>API: RequireAuthWithRole(admin) → 401/403 se inválido
    API->>UC: Create(input)
    UC->>DB: cliente por id ou documento, veículo por id ou placa
    alt cliente ou veículo inexistente/inativo, ou veículo de outro cliente
        UC-->>API: erro de domínio
        API-->>A: 400 / 404 / 409 (envelope apierror)
    else válido
        UC->>DB: serviços e produtos pedidos existem e estão ativos?
        UC->>DB: BEGIN — service_orders (RECEIVED) + requested_services<br/>+ requested_products + service_order_history (creation)<br/>+ token de acompanhamento (hash) — COMMIT
        UC->>NR: log service_order.created {order_code, status}
        UC-->>API: OS + token de acompanhamento
        API-->>A: 201 {id, code, status, ..., trackingToken}
    end
    Note over API,NR: todo request gera o log http.request (rota, status, duração)<br/>e um span "POST /api/v1/service-orders" com o mesmo trace_id
```

A OS e o primeiro evento de histórico são gravados na mesma transação (RNF07). Os eventos de
log (`service_order.created`, `service_order.status_changed`, `integration.failure`,
`service_order.processing_failure`) alimentam os dashboards e os alertas
(`specs/observability/design.md` §5).
