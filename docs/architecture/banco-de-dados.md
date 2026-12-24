# Banco de dados — justificativa e modelo relacional (R19, F3-13)

- **Decisões:** D6, D7, D12 (`docs/project/PLANO_FASE_3.md` §6.4), [RFC-002](rfcs/rfc-002-banco-de-dados.md),
  [ADR-004](adrs/adr-004-migrations-no-repo-app.md).
- **Fontes da verdade:** [`migrations/`](../../migrations/) (o que roda),
  [`docs/data-model/schema.sql`](../data-model/schema.sql) (schema completo, legível) e
  [`docs/data-model/entities.md`](../data-model/entities.md) (modelo de domínio). Este documento
  explica as escolhas, não repete os campos.

## 1. Por que PostgreSQL gerenciado (Amazon RDS for PostgreSQL 16)

| Critério | Como o PostgreSQL atende |
|---|---|
| **Consistência transacional** | O fluxo da OS mexe em várias tabelas de uma vez (OS + histórico + orçamento + estoque). Cada passo roda numa transação ACID (RNF07: a OS nunca fica sem o evento de histórico), e as atualizações concorrentes são protegidas por `UPDATE` condicional — `WHERE … AND status = 'PENDING'`, `AND status = 'AWAITING_APPROVAL'`, `AND (current_stock + $2) >= 0` — que afeta zero linhas quando outra requisição chegou antes (409), então duas decisões não aprovam o mesmo orçamento e o estoque nunca fica negativo. |
| **Integridade declarada no banco** | Chaves estrangeiras com `ON DELETE RESTRICT`/`CASCADE` escolhidos por relação (§3), `CHECK` em preços, quantidades e datas e `UNIQUE` em documento, placa, e-mail e código. Uma regra violada é recusada pelo banco mesmo que o código tenha um bug. |
| **Tipos que o domínio usa** | Enums nativos (status da OS, do orçamento, tipo de produto…), `NUMERIC(12,2)` para dinheiro (nunca ponto flutuante — `specs/monetary-value-precision/`), `TIMESTAMPTZ`, `UUID` com `gen_random_uuid()` (`pgcrypto`) e `code` sequencial `GENERATED … AS IDENTITY`. |
| **Continuidade** | É o banco das Fases 1 e 2 (Compose, CI e kind). O mesmo schema e as mesmas migrations rodam sem mudança de código; só a `DATABASE_URL` muda (com `sslmode=require`). |
| **Gerenciado (R09)** | O RDS cuida de backup automático, patches de versão menor, criptografia em repouso e TLS obrigatório (`rds.force_ssl=1`). O cluster não guarda estado. |

**Alternativas descartadas** (RFC-002): manter o Postgres no cluster (não atende o R09); Aurora
PostgreSQL (mais caro, sem ganho no volume do projeto); outro SGBD relacional ou NoSQL (exigiria
reescrever enums, identity, `pgcrypto`, as transações com bloqueio de linha e a integridade
referencial que hoje o banco garante).

**Topologia (D7):** uma instância `db.t3.micro`, privada, com dois databases
(`automotive_workshop_hml` e `automotive_workshop_prd`). Cada ambiente tem um usuário dono (a API
e as migrations) e um usuário somente leitura para a Lambda de autenticação, com `SELECT` apenas
em `customers`. Nenhum usuário conecta no banco do outro ambiente. A infraestrutura está no
repositório `automotive-workshop-infra-db`.

## 2. Diagrama ER

```mermaid
erDiagram
    customers ||--o{ vehicles : "possui"
    customers ||--o{ service_orders : "solicita"
    vehicles ||--o{ service_orders : "é atendido em"

    service_orders ||--o{ service_order_requested_services : "pede (abertura)"
    services ||--o{ service_order_requested_services : "é pedido em"
    service_orders ||--o{ service_order_requested_products : "pede (abertura)"
    products ||--o{ service_order_requested_products : "é pedido em"

    service_orders ||--o| quotes : "tem orçamento"
    quotes ||--o{ quote_services : "precifica"
    services ||--o{ quote_services : "é orçado em"
    quotes ||--o{ quote_products : "precifica"
    products ||--o{ quote_products : "é orçado em"

    service_orders ||--o{ service_order_history : "registra"
    service_orders ||--o| service_order_tracking_tokens : "acompanhada por"
    service_orders ||--o{ audit_services : "executa"
    services ||--o{ audit_services : "é executado em"

    products ||--o{ stock_movements : "movimenta"
    service_orders |o--o{ stock_movements : "consome"
    stock_movements |o--o| stock_movements : "estorna"

    customers {
        uuid id PK
        bigint code UK
        text document UK "CPF/CNPJ normalizado"
        customer_document_type document_type
        text email UK "opcional"
        customer_status status
    }
    vehicles {
        uuid id PK
        bigint code UK
        text license_plate UK
        uuid customer_id FK
        vehicle_status status
    }
    service_orders {
        uuid id PK
        bigint code UK
        uuid customer_id FK
        uuid vehicle_id FK
        service_order_status status
        timestamptz opened_at
    }
    quotes {
        uuid id PK
        bigint code UK
        uuid service_order_id FK,UK
        numeric total_amount
        quote_status status
        int version
    }
    quote_services {
        uuid quote_id PK,FK
        uuid service_id PK,FK
        int quantity
        numeric applied_price
    }
    quote_products {
        uuid quote_id PK,FK
        uuid product_id PK,FK
        int quantity
        numeric applied_unit_price
    }
    services {
        uuid id PK
        bigint code UK
        numeric price
        boolean active
    }
    products {
        uuid id PK
        bigint code UK
        numeric unit_price
        int current_stock
        product_type type
    }
    service_order_requested_services {
        uuid service_order_id PK,FK
        uuid service_id PK,FK
    }
    service_order_requested_products {
        uuid service_order_id PK,FK
        uuid product_id PK,FK
        int quantity
    }
    service_order_history {
        uuid id PK
        uuid service_order_id FK
        history_event event
        service_order_status previous_status
        service_order_status new_status
        timestamptz occurred_at
    }
    service_order_tracking_tokens {
        uuid id PK
        uuid service_order_id FK,UK
        text token_hash UK
        timestamptz revoked_at
    }
    audit_services {
        uuid id PK
        uuid service_order_id FK
        uuid service_id FK
        timestamptz started_at
        timestamptz ended_at
    }
    stock_movements {
        uuid id PK
        uuid product_id FK
        uuid service_order_id FK "opcional"
        stock_movement_type type
        int quantity
        uuid reversed_movement_id FK "opcional"
    }
```

A tabela `users` (usuários administrativos do login por e-mail/senha) não se relaciona com as
demais e fica fora do diagrama. O cliente autenticado por CPF/CNPJ **não** é um `user`: o
`sub` do token de cliente é `customers.id` (ADR-001).

## 3. Relacionamentos

| Relação | Cardinalidade | `ON DELETE` | Por quê |
|---|---|---|---|
| `customers` → `vehicles` | 1:N | `RESTRICT` | Um veículo sempre tem dono. Cliente e veículo são desativados logicamente (`status = INACTIVE`), nunca apagados, então o histórico de OS continua íntegro. |
| `customers`/`vehicles` → `service_orders` | 1:N cada | `RESTRICT` | A OS guarda o cliente **e** o veículo do momento da abertura, então uma troca de dono do veículo não reescreve OS antigas. A rota do cliente (`/customer/me/service-orders`) filtra por `customer_id`, o que garante que ele só vê as próprias OS. |
| `service_orders` → `service_order_requested_*` | 1:N (N:M com o catálogo) | `CASCADE` / catálogo `RESTRICT` | A demanda declarada na abertura, sem preço e sem reservar estoque. Separada do orçamento porque o diagnóstico pode mudar o que será feito. |
| `service_orders` → `quotes` | 1:0..1 | `CASCADE` | `UNIQUE (service_order_id)`: um orçamento por OS, revisado por `version`; `sent_at`/`sent_version` registram quando e qual versão foi enviada ao cliente, e `responded_at` a decisão. |
| `quotes` → `quote_services`/`quote_products` | 1:N (N:M com o catálogo) | `CASCADE` / catálogo `RESTRICT` | Os itens guardam `applied_*` (descrição e preço **no momento do orçamento**): mudar o preço do catálogo não altera um orçamento já enviado. Um serviço ou produto que aparece em orçamento não pode ser apagado do catálogo. |
| `service_orders` → `service_order_history` | 1:N | `CASCADE` | Trilha de auditoria de cada transição (`previous_status` → `new_status`, `occurred_at`). É a fonte do "tempo médio por status" (R14b, `StatusEnteredAt`). |
| `service_orders` → `service_order_tracking_tokens` | 1:0..1 | `CASCADE` | Acesso de acompanhamento por posse (RF12). Só o hash do token é guardado. |
| `service_orders`/`services` → `audit_services` | 1:N cada | `CASCADE` / `RESTRICT` | Início e fim de cada execução de serviço, para medir tempo de execução. |
| `products` → `stock_movements` | 1:N | `RESTRICT` | Livro-razão de todo movimento de saldo (`previous_stock`, `new_stock`). `service_order_id` é opcional (ajuste manual não tem OS), e `reversed_movement_id` liga um estorno ao movimento original. |

## 4. Índices e as consultas que eles atendem

| Índice | Consulta |
|---|---|
| `ux_customers_document` | Login do cliente na Lambda (`WHERE document = $1`) e busca por documento no painel. |
| `ix_service_orders_customer_opened (customer_id, opened_at DESC)` | Lista de OS do cliente, mais recentes primeiro (rota `/customer/me/service-orders`). |
| `ix_service_orders_status_active` (parcial) | OS em andamento no painel de operação, ignorando as concluídas e entregues (a maior parte do histórico). |
| `ix_service_order_history_service_order_id` | Linha do tempo da OS e o cálculo do tempo em cada status. |
| `ix_quotes_status_pending` (parcial) | Orçamentos aguardando resposta do cliente. |
| `ix_products_low_stock` (parcial) | Alerta de reposição (`current_stock < 10`). |
| `ux_*_code`, `ux_vehicles_license_plate`, `ux_customers_email` | Busca pelo código legível, pela placa e unicidade de e-mail. |
| Índices `ix_*_<fk>` e PKs compostas | As FKs de navegação têm índice próprio ou são o prefixo da PK composta (`quote_*`, `service_order_requested_*`): JOINs e as verificações de `RESTRICT`/`CASCADE` não varrem a tabela. A exceção é `stock_movements.reversed_movement_id`, sem índice — candidata a um se o livro-razão crescer. |

## 5. Ajustes no modelo (D12)

- **Na Fase 3 não há migration nova.** Os dados que os dashboards (R14) usam já existem:
  `service_orders.opened_at` (volume diário), `service_order_history` (tempo por status) e os
  eventos de log emitidos pela API (falhas de integração). Mudar o schema só para os dashboards
  duplicaria informação.
- **Ajuste já feito depois da baseline:**
  [`0002_service_order_requested_products`](../../migrations/0002_service_order_requested_products.up.sql).
  O enunciado da Fase 2 pede que a abertura da OS receba "serviços e peças"; a baseline só tinha
  `service_order_requested_services`. A tabela nova guarda produto e quantidade pedidos com
  integridade referencial (produto existente e ativo, quantidade positiva, um produto por OS),
  gravados na mesma transação da OS, e **sem** reservar nem baixar estoque: a baixa continua no
  endpoint de uso de estoque da OS (`specs/service-order-opening/requirements.md` §7a).
- **Como um ajuste futuro entra:** nova migration em `migrations/` (com o `down` inverso),
  `schema.sql`, `entities.md` e `seed.sql` atualizados juntos, e o Job de migração do deploy
  aplicando antes do rollout (D6, ADR-004, CLAUDE.md §14).
