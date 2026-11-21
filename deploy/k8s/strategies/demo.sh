#!/usr/bin/env bash
set -euo pipefail

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$DIR/../../.." && pwd)"

NS="${DEMO_NS:-mempalace-demo}"
PORT="${DEMO_PORT:-8888}"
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
    printf 'Envoy service for Gateway %s/mempalace not found; run: make demo-up\n' "$NS" >&2
    exit 1
  fi
  note "port-forward ${BASE_URL} -> ${ENVOY_NS}/svc/${svc}:80"
  kubectl -n "$ENVOY_NS" port-forward --address 127.0.0.1 "svc/$svc" "${PORT}:80" \
    >"${TMPDIR:-/tmp}/mempalace-demo-pf.log" 2>&1 &
  PF_PID=$!
  trap stop_forward EXIT
  for _ in $(seq 1 30); do
    port_open && return 0
    sleep 1
  done
  printf 'port-forward failed; check %s\n' "${TMPDIR:-/tmp}/mempalace-demo-pf.log" >&2
  exit 1
}

call() {
  local path="$1"
  shift
  curl -sS --max-time 5 "$@" "${BASE_URL}${path}"
}

version_of()  { sed -n 's/.*"version":"\([^"]*\)".*/\1/p'; }
instance_of() { sed -n 's/.*"instance":"\([^"]*\)".*/\1/p'; }

show_pods() {
  kubectl get pods -n "$NS" -l app=mempalace \
    -o custom-columns='NAME:.metadata.name,TRACK:.metadata.labels.track,READY:.status.containerStatuses[0].ready,IMAGE:.spec.containers[0].image' \
    --sort-by=.metadata.labels.track
}

sample() {
  local n="$1"
  shift
  local tmp i body ver inst
  tmp="$(mktemp)"
  for ((i = 1; i <= n; i++)); do
    if body="$(call /api/version "$@")"; then
      ver="$(printf '%s' "$body" | version_of)"
      inst="$(printf '%s' "$body" | instance_of)"
      printf '%s %s\n' "${ver:-?}" "${inst:-?}" >>"$tmp"
    fi
  done
  printf '  requests: %s\n  version split:\n' "$n"
  awk '{c[$1]++} END {for (k in c) printf "    %4d  v%s\n", c[k], k}' "$tmp" | sort -k2
  printf '  replica split:\n'
  awk '{c[$2]++} END {for (k in c) printf "    %4d  %s\n", c[k], k}' "$tmp" | sort -k2
  rm -f "$tmp"
}

count_log_path() {
  local track="$1" path="$2"
  kubectl logs -n "$NS" -l "track=$track" --tail=-1 2>/dev/null | grep -cF "\"path\":\"$path\"" || true
}

log_evidence() {
  local count="${1:-10}"
  shift || true
  local b0 g0 b1 g1 i
  b0="$(count_log_path blue /api/config)"
  g0="$(count_log_path green /api/config)"
  for ((i = 1; i <= count; i++)); do
    call /api/config "$@" >/dev/null || true
  done
  sleep 1
  b1="$(count_log_path blue /api/config)"
  g1="$(count_log_path green /api/config)"
  printf '  pod logs (/api/config x %d): app-blue=+%d, app-green=+%d\n' \
    "$count" "$((b1 - b0))" "$((g1 - g0))"
}

ensure_blue_v1() {
  local cur
  cur="$(kubectl get deployment app-blue -n "$NS" -o jsonpath='{.spec.template.spec.containers[0].image}')"
  if [ "$cur" != "mempalace:${APP_V1}" ]; then
    kubectl set image deployment/app-blue app="mempalace:${APP_V1}" -n "$NS"
    kubectl rollout status deployment/app-blue -n "$NS" --timeout=180s
  fi
}

cmd_up() {
  step "1/5 Minikube"
  minikube status >/dev/null 2>&1 || minikube start

  step "2/5 Envoy Gateway ${ENVOY_VERSION}"
  local gw_crds=true
  kubectl get crd gateways.gateway.networking.k8s.io >/dev/null 2>&1 && gw_crds=false
  helm template eg-crds oci://docker.io/envoyproxy/gateway-crds-helm \
    --version "$ENVOY_VERSION" --namespace "$ENVOY_NS" \
    --set "crds.gatewayAPI.enabled=$gw_crds" --set crds.envoyGateway.enabled=true |
    kubectl apply --server-side --force-conflicts -f -
  helm upgrade --install eg oci://docker.io/envoyproxy/gateway-helm \
    --version "$ENVOY_VERSION" --namespace "$ENVOY_NS" --create-namespace \
    --set crds.enabled=false --wait --timeout 10m

  step "3/5 Build & load mempalace:${APP_V1} and mempalace:${APP_V2}"
  docker build -f "$ROOT/deploy/Dockerfile" --build-arg "VERSION=$APP_V1" -t "mempalace:$APP_V1" "$ROOT"
  docker build -f "$ROOT/deploy/Dockerfile" --build-arg "VERSION=$APP_V2" -t "mempalace:$APP_V2" "$ROOT"
  minikube image load "mempalace:$APP_V1"
  minikube image load "mempalace:$APP_V2"

  step "4/5 Apply stack.yaml and baseline HTTPRoute"
  kubectl delete job migrate -n "$NS" --ignore-not-found >/dev/null 2>&1 || true
  kubectl apply -f "$DIR/stack.yaml"
  kubectl apply -f "$DIR/routes/bluegreen.yaml"
  kubectl wait -n "$NS" --for=condition=Ready pod/postgres-0 --timeout=180s
  kubectl wait -n "$NS" --for=condition=complete job/migrate --timeout=180s
  kubectl rollout status deployment/app-blue -n "$NS" --timeout=180s
  kubectl rollout status deployment/app-green -n "$NS" --timeout=180s

  step "5/5 Wait for Envoy proxy pod"
  for _ in $(seq 1 60); do
    [ -n "$(envoy_service)" ] && break
    sleep 2
  done
  kubectl wait -n "$ENVOY_NS" --for=condition=Ready pod \
    -l "gateway.envoyproxy.io/owning-gateway-namespace=$NS,gateway.envoyproxy.io/owning-gateway-name=mempalace" \
    --timeout=180s

  show_pods
  kubectl get gateway,httproute -n "$NS"
}

cmd_down() {
  kubectl delete namespace "$NS" --ignore-not-found --wait=true
  if [ "${1:-}" = "--all" ]; then
    helm uninstall eg --namespace "$ENVOY_NS" --ignore-not-found
  fi
}

cmd_forward() {
  local svc
  svc="$(envoy_service)"
  printf 'Forwarding %s -> %s/svc/%s:80\n' "$BASE_URL" "$ENVOY_NS" "$svc"
  exec kubectl -n "$ENVOY_NS" port-forward --address 127.0.0.1 "svc/$svc" "${PORT}:80"
}

# Reconnect after pod replacement: `kubectl logs -f` exits when a followed pod
# terminates, which otherwise looks like the app "switched on and off".
cmd_logs() {
  kubectl get namespace "$NS" >/dev/null 2>&1 || {
    printf 'namespace %s not found; run: make demo-up\n' "$NS" >&2
    exit 1
  }
  local tail=20
  while :; do
    kubectl logs -n "$NS" -l app=mempalace --all-containers=true --prefix --tail="$tail" -f || true
    tail=0
    sleep 1
  done
}

cmd_status() {
  start_forward
  step "Pods (replicas >= 2, state in PostgreSQL StatefulSet)"
  show_pods
  kubectl get statefulset,pvc -n "$NS"
  step "Probes (/livez, /readyz) & Version (/api/version)"
  printf '  GET /livez       -> %s\n' "$(call /livez)"
  printf '  GET /readyz      -> %s\n' "$(call /readyz)"
  printf '  GET /api/version -> %s\n' "$(call /api/version)"
  step "Gateway API resources"
  kubectl get gatewayclass mempalace
  kubectl get gateway,httproute -n "$NS"
  step "Traffic distribution across replicas"
  sample 20
}

cmd_rolling() {
  start_forward
  if [ "${1:-}" = "undo" ]; then
    step "Rollback app-blue -> v${APP_V1} (kubectl rollout undo)"
    kubectl rollout undo deployment/app-blue -n "$NS"
    kubectl rollout status deployment/app-blue -n "$NS" --timeout=180s
    show_pods
    sample 20
    return
  fi
  ensure_blue_v1
  kubectl apply -f "$DIR/routes/bluegreen.yaml" >/dev/null
  sleep 1

  step "Rolling Update: deployment/app-blue (${APP_V1} -> ${APP_V2})"
  show_pods
  sample 20

  local timeline
  timeline="$(mktemp)"
  (
    while :; do
      local now body ver
      now="$(date +%s)"
      body="$(call /api/version 2>/dev/null || true)"
      call /api/config >/dev/null 2>&1 || true
      ver="$(printf '%s' "$body" | version_of)"
      [ -n "$ver" ] && printf '%s %s\n' "$now" "$ver" >>"$timeline"
      sleep 0.3
    done
  ) &
  local tpid=$!

  step "Triggering rollout: mempalace:${APP_V1} -> mempalace:${APP_V2}"
  kubectl set image deployment/app-blue app="mempalace:${APP_V2}" -n "$NS"
  kubectl rollout status deployment/app-blue -n "$NS" --timeout=300s
  sleep 2

  kill "$tpid" 2>/dev/null || true
  wait "$tpid" 2>/dev/null || true

  step "Timeline during Rolling Update (5s buckets)"
  awk 'NR==1{t0=$1} {b=int(($1-t0)/5)*5; c[b" "$2]++} END {for (k in c) print k, c[k]}' "$timeline" |
    sort -n | awk '{printf "  t+%2ds  v%-5s %d req\n", $1, $2, $3}'
  rm -f "$timeline"

  step "After rollout (all replicas on v${APP_V2})"
  show_pods
  sample 20
  note "Recent logs from app-blue pods:"
  kubectl logs -n "$NS" -l track=blue --prefix --tail=6

  note "Rolling update finished on v${APP_V2}. Optional rollback: make demo-rolling-undo"
}

cmd_bg() {
  start_forward
  ensure_blue_v1
  local mode="${1:-all}"

  switch_bg() {
    local target="$1" ver="$2"
    step "Blue/Green -> ${target} (expect 100% v${ver})"
    sed "s/app-blue/${target}/" "$DIR/routes/bluegreen.yaml" | kubectl apply -f -
    sleep 2
    printf '  sample response: %s\n' "$(call /api/version)"
    sample 40
    log_evidence 10
    kubectl logs -n "$NS" -l "track=${target#app-}" --prefix --tail=4
  }

  case "$mode" in
    blue|rollback) switch_bg app-blue "$APP_V1" ;;
    green)         switch_bg app-green "$APP_V2" ;;
    all)
      switch_bg app-blue "$APP_V1"
      sleep 2
      switch_bg app-green "$APP_V2"
      sleep 2
      step "Instant Rollback: green -> blue"
      switch_bg app-blue "$APP_V1"
      ;;
  esac
}

cmd_canary() {
  start_forward
  ensure_blue_v1
  local mode="${1:-all}"

  apply_weights() {
    local w_blue="$1" w_green="$2"
    step "Canary ${w_blue}/${w_green} (app-blue=${w_blue}%, app-green=${w_green}%)"
    sed -e "s/weight: 90/weight: ${w_blue}/" -e "s/weight: 10/weight: ${w_green}/" \
      "$DIR/routes/canary.yaml" | kubectl apply -f -
    sleep 2
    kubectl get httproute mempalace -n "$NS" \
      -o jsonpath='{range .spec.rules[0].backendRefs[*]}  {.name}: weight={.weight}{"\n"}{end}'
    sample 100
    log_evidence 30
  }

  case "$mode" in
    90)    apply_weights 90 10 ;;
    50)    apply_weights 50 50 ;;
    0)     apply_weights 0 100 ;;
    reset) apply_weights 100 0 ;;
    all)
      apply_weights 90 10
      sleep 2
      apply_weights 50 50
      sleep 2
      apply_weights 0 100
      ;;
  esac
}

cmd_ab() {
  start_forward
  ensure_blue_v1
  step "A/B routing by header (X-Audience: beta -> app-green v${APP_V2}, default -> app-blue v${APP_V1})"
  kubectl apply -f "$DIR/routes/ab.yaml"
  sleep 2
  printf '  no header:        %s\n' "$(call /api/version)"
  printf '  X-Audience: beta: %s\n' "$(call /api/version -H 'X-Audience: beta')"

  step "Audience A (no header -> 100% v${APP_V1})"
  sample 40
  log_evidence 10

  step "Audience B (X-Audience: beta -> 100% v${APP_V2})"
  sample 40 -H 'X-Audience: beta'
  log_evidence 10 -H 'X-Audience: beta'
  kubectl logs -n "$NS" -l track=green --prefix --tail=4
}

cmd_shadow() {
  start_forward
  ensure_blue_v1
  step "Shadow (RequestMirror): client answered by app-blue (v${APP_V1}), copy mirrored to app-green (v${APP_V2})"
  kubectl apply -f "$DIR/routes/shadow.yaml"
  sleep 2

  printf '  client response: %s\n' "$(call /api/version)"
  sample 30
  log_evidence 20

  step "Primary logs (app-blue v${APP_V1})"
  kubectl logs -n "$NS" -l track=blue --prefix --tail=4
  step "Mirrored shadow logs (app-green v${APP_V2})"
  kubectl logs -n "$NS" -l track=green --prefix --tail=4
}

case "${1:-help}" in
  up)      cmd_up ;;
  down)    shift; cmd_down "$@" ;;
  forward) cmd_forward ;;
  logs)    cmd_logs ;;
  status)  cmd_status ;;
  rolling) cmd_rolling ;;
  rolling-undo) cmd_rolling undo ;;
  bg)      shift; cmd_bg "$@" ;;
  canary)  shift; cmd_canary "$@" ;;
  ab)      cmd_ab ;;
  shadow)  cmd_shadow ;;
  *)
    printf 'Usage: %s {up|down|forward|logs|status|rolling|rolling-undo|bg|canary|ab|shadow}\n' "$0" >&2
    exit 1
    ;;
esac
