# ADR-002 — Escalabilidade: HPA + node group elástico

- **Status:** Aprovado (2026-12-29)
- **Data:** 2026-12-16
- **Dúvidas:** D15 (`docs/project/fase-3/plano.md` §6.4)

## Contexto
O R10 pede um cluster Kubernetes com escalabilidade. A Fase 2 já tem HPA (2–8 réplicas, CPU 70%,
memória 80%, `k8s/hpa.yaml`) com metrics-server. Na AWS Academy só existe a `LabRole`, sem IRSA.

## Decisão
- Manter o **HPA** como mecanismo de escala da aplicação, com o metrics-server instalado pelo
  Terraform do repositório `automotive-workshop-infra-k8s`.
- Fazer o **managed node group do EKS** com tamanho mínimo e máximo configuráveis no Terraform.
- **Sem Cluster Autoscaler/Karpenter:** os dois exigem um IAM role de service account (IRSA),
  indisponível com a `LabRole`.
- Regras herdadas: o `Deployment` não declara `replicas` (o HPA é o dono do campo).

## Alternativas consideradas
- Cluster Autoscaler: escala os nós, mas é provavelmente bloqueado pelas permissões do Learner Lab.
- Só HPA com node group fixo: atende o mínimo, sem ajuste de capacidade dos nós.

## Consequências
- Se os pods não couberem nos nós, ficam `Pending` até alguém ajustar o tamanho desejado do node
  group. O limite fica documentado e entra na demonstração.
