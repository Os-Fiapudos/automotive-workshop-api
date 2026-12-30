#!/usr/bin/env bash
# Static validation of /k8s (FP-34) as the Phase 3 deploy renders it
# (specs/cloud-deployment/ AC2/AC3) — run by .github/workflows/iac.yml and by
# `make iac-validate`. Nothing here touches a cluster or reads a secret. The Terraform of
# the cluster, the database and the gateway lives in the infrastructure repositories
# (D13/D14) and is validated there.
#
# Usage: scripts/iac-validate.sh [manifests|all]   (default: all; both are the same now)
#
#   manifests  renders /k8s with `scripts/deploy.sh check` itself — the deploy's own
#              kustomization, never a copy — for homologacao and producao, validates every
#              object with kubeconform -strict, and checks the repository rules of
#              specs/kubernetes-deployment/ and specs/cloud-deployment/ (no replicas, no
#              Namespace, no populated Secret, NodePort Service, readiness on /ready)
#
# Environment: KUBERNETES_VERSION (kubeconform schemas, default 1.35.0 — the EKS version
# proposed in automotive-workshop-infra-k8s). Requires kubectl (built-in kustomize),
# kubeconform, curl and jq.
set -euo pipefail

cd "$(dirname "$0")/.."

KUBERNETES_VERSION=${KUBERNETES_VERSION:-1.35.0}
API_IMAGE_NAME=ghcr.io/os-fiapudos/automotive-workshop-api
# A syntactically complete reference, as the pipeline would render it.
SAMPLE_TAG=0123456789abcdef0123456789abcdef01234567
SAMPLE_DIGEST=sha256:$(printf '0%.0s' {1..64})
SAMPLE_IMAGE=$API_IMAGE_NAME:$SAMPLE_TAG@$SAMPLE_DIGEST
JOB_FILES="migration-job.yaml bootstrap-admin-job.yaml"

log() { echo ">>> $*" >&2; }
fail() {
    echo "error: $*" >&2
    FAILED=1
}
FAILED=0

require_tools() {
    local tool
    for tool in "$@"; do
        command -v "$tool" >/dev/null 2>&1 || {
            echo "error: missing tool: $tool" >&2
            exit 1
        }
    done
}

# render_env ENV DIR — scripts/deploy.sh check for ENV, keeping its rendered files in DIR.
render_env() {
    DEPLOY_ENV=$1 DEPLOY_ID=ci-validate IMAGE=$SAMPLE_IMAGE DEPLOY_RENDER_DIR=$2 \
        DEPLOY_EVIDENCE_DIR=$2/evidence scripts/deploy.sh check
}

validate_manifests() {
    require_tools kubectl kubeconform curl jq
    local work env port file
    work=$(mktemp -d)
    trap 'rm -rf "$work"' RETURN

    for env in homologacao:30080 producao:30081; do
        port=${env#*:}
        env=${env%%:*}
        log "rendering /k8s for $env with scripts/deploy.sh check"
        render_env "$env" "$work/$env" || {
            fail "scripts/deploy.sh check failed for $env"
            continue
        }

        log "kubeconform -strict (Kubernetes $KUBERNETES_VERSION) — $env"
        kubeconform -strict -summary -kubernetes-version "$KUBERNETES_VERSION" \
            "$work/$env/app.yaml" "$work/$env/migration.yaml" "$work/$env/bootstrap.yaml" ||
            fail "kubeconform rejected a manifest rendered for $env"

        grep -qF "image: $SAMPLE_IMAGE" "$work/$env/app.yaml" ||
            fail "$env: deployment.yaml does not name the API image $API_IMAGE_NAME (the deploy could not set it)"
        grep -qF "image: $SAMPLE_IMAGE" "$work/$env/bootstrap.yaml" ||
            fail "$env: bootstrap-admin-job.yaml does not name the API image $API_IMAGE_NAME"
        grep -qE "^[[:space:]]+nodePort: $port\$" "$work/$env/app.yaml" ||
            fail "$env: the Service is not on nodePort $port (ADR-003)"
        grep -qE "^[[:space:]]+type: NodePort\$" "$work/$env/app.yaml" ||
            fail "$env: the Service must be type NodePort (the NLB targets the nodes — ADR-003)"
    done

    log "kubeconform -strict — templates and load test"
    kubeconform -strict -summary -kubernetes-version "$KUBERNETES_VERSION" \
        k8s/templates/secrets.example.yaml k8s/load-test/load-generator-job.yaml ||
        fail "kubeconform rejected a template"

    log "repository rules (specs/kubernetes-deployment/, specs/cloud-deployment/)"
    if grep -nE '^[[:space:]]*replicas:' k8s/deployment.yaml; then
        fail "k8s/deployment.yaml must not set replicas — the HPA owns them (ADR-002)"
    fi
    grep -A3 'readinessProbe:' k8s/deployment.yaml | grep -qE 'path: /ready$' ||
        fail "k8s/deployment.yaml: the readinessProbe must use /ready (D21)"
    for file in k8s/*.yaml; do
        if grep -qE '^kind:[[:space:]]*(Namespace|Secret)[[:space:]]*$' "$file"; then
            fail "$file: the Namespace belongs to automotive-workshop-infra-k8s and Secrets are created at deploy time — not in k8s/"
        fi
        if grep -nE '^[[:space:]-]*image:.*[<>]' "$file"; then
            fail "$file: placeholder image reference"
        fi
    done
    if grep -nE '^[[:space:]]+[A-Z_]+:' k8s/templates/secrets.example.yaml |
        grep -vE ': "(REPLACE_ME)?"$|ADMIN_NAME:'; then
        fail "k8s/templates/secrets.example.yaml must hold placeholders only (REPLACE_ME or empty)"
    fi
    for file in $JOB_FILES; do
        grep -q 'backoffLimit:' "k8s/$file" || fail "k8s/$file: backoffLimit must be explicit"
    done
    grep -q 'backoffLimit: 0' k8s/migration-job.yaml ||
        fail "k8s/migration-job.yaml: backoffLimit must be 0 (a failed migration leaves the database dirty)"
}

case ${1:-all} in
manifests | all) validate_manifests ;;
*)
    echo "usage: $0 [manifests|all]" >&2
    exit 2
    ;;
esac

if ((FAILED)); then
    echo "validation failed" >&2
    exit 1
fi
log "ok"
