#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
k8s=1.34.0

./scripts/sync-chart.sh --check

helm lint chart --strict
helm template virtualclusters chart --namespace virtualclusters | kubeconform -strict -summary -kubernetes-version "$k8s"
