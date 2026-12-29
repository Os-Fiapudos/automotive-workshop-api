# RFC-001 — Nuvem e topologia dos ambientes

- **Status:** Aprovado (2026-12-29)
- **Data:** 2026-12-16
- **Dúvidas:** D1, D5, D7 (`docs/project/fase-3/plano.md` §6.4)

## Contexto
A Fase 3 exige API Gateway, function serverless, banco gerenciado e cluster Kubernetes em nuvem,
provisionados com Terraform e com deploy automático por branch (R05–R11). A Fase 2 roda em
`kind` local, com Postgres em StatefulSet.

## Decisão
- **AWS, usando a conta do AWS Academy (Learner Lab):** EKS (cluster), RDS for PostgreSQL
  (banco), Lambda (autenticação) e API Gateway HTTP API (roteamento).
- **Ambientes (D7):** um cluster EKS com um namespace por ambiente (homologação ← `develop`,
  produção ← `main`) e uma instância RDS com dois databases e usuários separados.
- **API Gateway (D5):** Terraform no repositório `automotive-workshop-infra-k8s`, roteando para a
  API no cluster e para a Lambda. Ordem de provisionamento: infra-k8s → infra-db → lambda → rotas
  do gateway.
- **State do Terraform:** backend remoto em S3, com um state por repositório e por ambiente
  onde houver recurso por ambiente.

## Alternativas consideradas
- AWS com conta própria: permite OIDC e IAM mínimo, mas tem custo real.
- GCP e Azure: têm créditos iniciais, mas fogem do vocabulário "Lambda" do enunciado.
- Ambientes totalmente duplicados (cluster + RDS por ambiente): o custo dobra.

## Consequências
- **Sem IAM próprio:** EKS, node group e Lambda usam a `LabRole`. Não há IRSA, o que limita o
  escalonamento de nós (ADR-002).
- **Sem OIDC:** os pipelines leem `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY`/`AWS_SESSION_TOKEN`
  de secrets dos Environments. As credenciais **expiram com a sessão (~4h)** e precisam ser
  renovadas à mão antes de um deploy. É um risco declarado ao R05/R06c: o pipeline é automático,
  mas depende de credencial válida.
- A sessão encerrada desliga os recursos, e o crédito é limitado: os ambientes precisam ser
  recriáveis só pelos pipelines.
- O isolamento entre homologação e produção é lógico (namespace/database), não físico.

## Pendências para a versão final
- Confirmar no Learner Lab: criação de EKS, managed node group, RDS, Secrets Manager e API
  Gateway com a `LabRole`; região permitida; limites de instância.
