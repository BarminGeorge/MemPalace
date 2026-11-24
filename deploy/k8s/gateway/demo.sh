#!/usr/bin/env bash
# Homework: Gateway API traffic splitting (90% v1 / 10% v2) on minikube.
# Drives the manifests in this directory and verifies the real distribution.
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$DIR/../../.." && pwd)"

NS="${GW_NS:-mempalace-gw}"
PORT="${GW_PORT:-8890}"
ENVOY_NS="${ENVOY_NS:-envoy-gateway-system}"
ENVOY_VERSION="${ENVOY_VERSION:-v1.10.0}"
APP_V1="${APP_V1:-1.0.0}"
APP_V2="${APP_V2:-2.0.0}"
BASE_URL="http://127.0.0.1:${PORT}"

step() { printf '\n=== %s ===\n' "$*"; }
note() { printf '  %s\n' "$*"; }

envoy_service() {
  kubectl get svc -n "$ENVOY_NS" \
    -l "gateway.envoyproxy.io/owning-gateway-namespace=$NS,gateway.envoyproxy.io/owning-gateway-name=mempalace" \
    -o jsonpath='{.items[0].metadata.name}' 2>/dev/null || true
}

port_open() {
  curl -s -o /dev/null --max-time 1 "${BASE_URL}/livez" 2>/dev/null
}

stop_forward() {
  if [ -n "${PF_PID:-}" ]; then
    kill "$PF_PID" 2>/dev/null || true
    wait "$PF_PID" 2>/dev/null || true
    PF_PID=""
  fi
}

start_forward() {
  if port_open; then
    return 0
  fi
  local svc
  svc="$(envoy_service)"
  if [ -z "$svc" ]; then
    printf 'Envoy service for Gateway %s/mempalace not found; run: make gw-up\n' "$NS" >&2
    exit 1
  fi
  note "port-forward ${BASE_URL} -> ${ENVOY_NS}/svc/${svc}:80"
  kubectl -n "$ENVOY_NS" port-forward --address 127.0.0.1 "svc/$svc" "${PORT}:80" \
    >"${TMPDIR:-/tmp}/mempalace-gw-pf.log" 2>&1 &
  PF_PID=$!
  trap stop_forward EXIT
  for _ in $(seq 1 30); do
    port_open && return 0
    sleep 1
  done
  printf 'port-forward failed; check %s\n' "${TMPDIR:-/tmp}/mempalace-gw-pf.log" >&2
  exit 1
}

call() {
  local path="$1"
  shift
  curl -sS --max-time 5 "$@" "${BASE_URL}${path}"
}

version_of()  { sed -n 's/.*"version":"\([^"]*\)".*/\1/p'; }
instance_of() { sed -n 's/.*"instance":"\([^"]*\)".*/\1/p'; }

ensure_images() {
  local img
  for img in "mempalace:${APP_V1}" "mempalace:${APP_V2}"; do
    if ! minikube image ls 2>/dev/null | grep -q "${img}$"; then
      local ver="${img#mempalace:}"
      note "building ${img}"
      docker build -f "$ROOT/deploy/Dockerfile" --build-arg "VERSION=$ver" -t "$img" "$ROOT"
      minikube image load "$img"
    else
      note "image ${img} already present in minikube"
    fi
  done
}

ensure_envoy_gateway() {
  if kubectl get deployment eg -n "$ENVOY_NS" >/dev/null 2>&1; then
    note "Envoy Gateway already installed in ${ENVOY_NS}"
    return 0
  fi
  note "installing Envoy Gateway ${ENVOY_VERSION}"
  local gw_crds=true
  kubectl get crd gateways.gateway.networking.k8s.io >/dev/null 2>&1 && gw_crds=false
  helm template eg-crds oci://docker.io/envoyproxy/gateway-crds-helm \
    --version "$ENVOY_VERSION" --namespace "$ENVOY_NS" \
    --set "crds.gatewayAPI.enabled=$gw_crds" --set crds.envoyGateway.enabled=true |
    kubectl apply --server-side --force-conflicts -f -
  helm upgrade --install eg oci://docker.io/envoyproxy/gateway-helm \
    --version "$ENVOY_VERSION" --namespace "$ENVOY_NS" --create-namespace \
    --set crds.enabled=false --wait --timeout 10m
}

cmd_up() {
  step "1/6 Minikube"
  minikube status >/dev/null 2>&1 || minikube start

  step "2/6 Envoy Gateway"
  ensure_envoy_gateway

  step "3/6 Build & load mempalace:${APP_V1} and mempalace:${APP_V2}"
  ensure_images

  step "4/6 Apply manifests (Deployments, Services, Gateway, HTTPRoute)"
  kubectl delete job migrate -n "$NS" --ignore-not-found >/dev/null 2>&1 || true
  kubectl apply -k "$DIR"

  step "5/6 Wait for database, migrations and both app versions"
  kubectl wait -n "$NS" --for=condition=Ready pod/postgres-0 --timeout=180s
  kubectl wait -n "$NS" --for=condition=complete job/migrate --timeout=180s
  kubectl rollout status deployment/app-v1 -n "$NS" --timeout=180s
  kubectl rollout status deployment/app-v2 -n "$NS" --timeout=180s

  step "6/6 Wait for Envoy proxy pod"
  for _ in $(seq 1 60); do
    [ -n "$(envoy_service)" ] && break
    sleep 2
  done
  kubectl wait -n "$ENVOY_NS" --for=condition=Ready pod \
    -l "gateway.envoyproxy.io/owning-gateway-namespace=$NS,gateway.envoyproxy.io/owning-gateway-name=mempalace" \
    --timeout=180s

  kubectl get pods -n "$NS" -o wide
  kubectl get gateway,httproute -n "$NS"
}

cmd_forward() {
  local svc
  svc="$(envoy_service)"
  printf 'Forwarding %s -> %s/svc/%s:80\n' "$BASE_URL" "$ENVOY_NS" "$svc"
  exec kubectl -n "$ENVOY_NS" port-forward --address 127.0.0.1 "svc/$svc" "${PORT}:80"
}

cmd_verify() {
  local n="${1:-200}"
  start_forward

  step "Weights declared in HTTPRoute app-v1/app-v2"
  kubectl get httproute mempalace -n "$NS" \
    -o jsonpath='{range .spec.rules[0].backendRefs[*]}  {.name}: weight={.weight}{"\n"}{end}'

  step "Sending ${n} requests to ${BASE_URL}/api/version"
  local tmp i body ver inst ok=0
  tmp="$(mktemp)"
  for ((i = 1; i <= n; i++)); do
    if body="$(call /api/version)"; then
      ver="$(printf '%s' "$body" | version_of)"
      inst="$(printf '%s' "$body" | instance_of)"
      printf '%s %s\n' "${ver:-?}" "${inst:-?}" >>"$tmp"
      ok=$((ok + 1))
    fi
  done

  printf '  answered requests: %d/%d\n' "$ok" "$n"
  printf '\n  Distribution by version:\n'
  awk -v total="$ok" '{c[$1]++} END {for (k in c) printf "    %-8s %4d  %5.1f%%\n", k, c[k], (total ? 100*c[k]/total : 0)}' "$tmp" | sort
  printf '\n  Distribution by replica (instance):\n'
  awk -v total="$ok" '{c[$2]++} END {for (k in c) printf "    %-32s %4d  %5.1f%%\n", k, c[k], (total ? 100*c[k]/total : 0)}' "$tmp" | sort
  rm -f "$tmp"

  step "Sample responses"
  note "GET /api/version -> $(call /api/version)"
  note "GET /api/config  -> $(call /api/config | cut -c1-80)..."
}

cmd_status() {
  start_forward
  step "Pods"
  kubectl get pods -n "$NS" -l app=mempalace \
    -o custom-columns='NAME:.metadata.name,VERSION:.metadata.labels.version,READY:.status.containerStatuses[0].ready,IMAGE:.spec.containers[0].image'
  step "Services (ClusterIP per version)"
  kubectl get svc -n "$NS" app-v1 app-v2 -o wide
  step "Gateway API"
  kubectl get gatewayclass mempalace
  kubectl get gateway,httproute -n "$NS"
  step "Live check through the Gateway"
  printf '  GET /api/version -> %s\n' "$(call /api/version)"
}

cmd_down() {
  kubectl delete namespace "$NS" --ignore-not-found --wait=true
}

case "${1:-help}" in
  up)      cmd_up ;;
  verify)  shift; cmd_verify "${1:-200}" ;;
  status)  cmd_status ;;
  forward) cmd_forward ;;
  down)    cmd_down ;;
  *)
    printf 'Usage: %s {up|verify [N]|status|forward|down}\n' "$0" >&2
    exit 1
    ;;
esac
