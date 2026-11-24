#!/usr/bin/env bash
# Deploy the LGTM stack: Prometheus, Loki, Tempo, Grafana Alloy (OTel
# Collector distribution) and Grafana. Usage: stack.sh [render|install]
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$ROOT/versions.sh"
MODE="${1:-render}"
NAMESPACE="${2:-${NAMESPACE:-monitoring}}"
if [[ "$MODE" != render && "$MODE" != install ]]; then
  echo "Usage: bash $0 [render|install]" >&2
  exit 1
fi
if [[ "$MODE" == install ]]; then
  echo "Installing into context: $(kubectl config current-context), namespace: $NAMESPACE"
fi
deploy() {
  local release="$1" chart="$2" version="$3"
  shift 3
  if [[ "$MODE" == render ]]; then
    helm template "$release" "$chart" --version "$version" \
      --namespace "$NAMESPACE" -f "$ROOT/values/$release.yaml" "$@"
  else
    helm upgrade --install "$release" "$chart" --version "$version" \
      --namespace "$NAMESPACE" --create-namespace \
      -f "$ROOT/values/$release.yaml" "$@" --wait --timeout 10m
  fi
}
deploy prometheus prometheus-community/prometheus "$PROMETHEUS_CHART_VERSION"
deploy loki grafana-community/loki "$LOKI_CHART_VERSION"
deploy tempo grafana-community/tempo "$TEMPO_CHART_VERSION"
deploy alloy grafana/alloy "$ALLOY_CHART_VERSION"
deploy grafana grafana-community/grafana "$GRAFANA_CHART_VERSION" \
  --set-file "dashboards.course.mempalace.json=$ROOT/dashboards/mempalace.json"
