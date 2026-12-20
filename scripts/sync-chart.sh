#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
check=0
[ "${1:-}" = "--check" ] && check=1

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
placeholder=capstan-release-namespace

go run . build --out="$work/deploy" --image=ghcr.io/capstan-operator/virtualclusters:latest --namespace="$placeholder" >/dev/null 2>&1

out="$work/chart"
mkdir -p "$out/crds" "$out/templates"
cp "$work"/deploy/crds/*.yaml "$out/crds/"

render() {
  sed "s/$placeholder/{{ .Release.Namespace }}/g" "$@"
}

render "$work/deploy/rbac/role.yaml" >"$out/templates/rbac.yaml"
render "$work/deploy/operator/serviceaccount.yaml" >"$out/templates/serviceaccount.yaml"
render "$work/deploy/operator/bindings.yaml" >"$out/templates/bindings.yaml"
render "$work/deploy/operator/service.yaml" >"$out/templates/service.yaml"
{
  render "$work/deploy/webhooks/mutating.yaml"
  echo "---"
  render "$work/deploy/webhooks/validating.yaml"
} >"$out/templates/webhooks.yaml"

if [ "$check" = 1 ]; then
  diff -r "$out/crds" chart/crds
  for f in rbac serviceaccount bindings service webhooks; do
    diff "$out/templates/$f.yaml" "chart/templates/$f.yaml"
  done
  mkdir "$work/ref"
  sed "s/$placeholder/release-ns/g" "$work/deploy/operator/deployment.yaml" >"$work/ref/deployment.yaml"
  helm template virtualclusters chart --namespace release-ns --show-only templates/deployment.yaml | sed "1d" \
    | yq 'del(.metadata.labels, .spec.template.metadata.labels, .spec.template.spec.containers[].imagePullPolicy) | del(.. | select(tag == "!!map" and length == 0))' >"$work/ref/got.yaml"
  yq 'del(.metadata.labels, .spec.template.metadata.labels, .spec.strategy) | del(.. | select(tag == "!!map" and length == 0))' "$work/ref/deployment.yaml" >"$work/ref/want.yaml"
  diff <(yq -P 'sort_keys(..) | ... comments=""' "$work/ref/want.yaml") <(yq -P 'sort_keys(..) | ... comments=""' "$work/ref/got.yaml")
else
  rm -rf chart/crds
  mkdir -p chart/crds
  cp "$out"/crds/*.yaml chart/crds/
  for f in rbac serviceaccount bindings service webhooks; do
    cp "$out/templates/$f.yaml" "chart/templates/$f.yaml"
  done
fi
