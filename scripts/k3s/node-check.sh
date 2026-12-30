#!/usr/bin/env bash
# Checks the Mesail K3s node in the dev host (ADR 0014, slice MSL-K41).
# Usage: scripts/k3s/node-check.sh [--probe-image <docker image>]
set -Eeuo pipefail
trap 'echo "=== step failed rc=$? at line $LINENO $(date +%H:%M:%S)"' ERR

node_check_root() {
  cd "$(dirname "$0")/../.." && pwd
}

node_check_log_dir() {
  local base
  base="${LOG_ROOT:-$HOME/Library/Logs/local}/MESAIL/k3s-node-check/$(date +%Y%m%d-%H%M%S)"
  mkdir -p "$base"
  echo "$base"
}

pin() {
  python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1]))
for k in sys.argv[2].split("."): d=d[k]
print(d)' "$(node_check_root)/deploy/k3s/node/pins.json" "$1"
}

step_start() {
  echo "=== $1 $(date +%H:%M:%S)"
}

step_end() {
  echo "=== $1 rc=$2 $(date +%H:%M:%S)"
}

guest() {
  mesail-devhost exec "$@"
}

kubectl_guest() {
  guest sudo k3s kubectl "$@"
}

node_schedulable() {
  local cordoned
  cordoned=$(kubectl_guest get node "$(pin node_name)" -o 'jsonpath={.spec.unschedulable}')
  echo "node cordoned: ${cordoned:-false}"
  [ "$cordoned" != true ]
}

check_node_ready() {
  local status
  status=$(kubectl_guest get node "$(pin node_name)" -o 'jsonpath={.status.conditions[?(@.type=="Ready")].status}')
  echo "node $(pin node_name) Ready=$status, K3s $(guest k3s --version | head -1)"
  [ "$status" = True ] && node_schedulable
}

check_registry_answers() {
  local code
  code=$(curl --silent --output /dev/null --write-out '%{http_code}' "http://127.0.0.1:$(pin registry.host_port)/v2/")
  echo "Zot at 127.0.0.1:$(pin registry.host_port)/v2/ answered HTTP $code"
  [ "$code" = 200 ]
}

zot_auth_file() {
  echo "${MESAIL_ZOT_AUTH:-$HOME/.config/mesail/k3s/zot-auth.json}"
}

push_probe() (
  local image="$1" tag
  tag="check-$(date +%Y%m%d%H%M%S)"
  digest_file=$(mktemp)
  trap 'rm -f "$digest_file"' EXIT
  skopeo copy --authfile "$(zot_auth_file)" --dest-tls-verify=false --digestfile "$digest_file" \
    --src-daemon-host "$DOCKER_HOST" \
    "docker-daemon:$image" "docker://127.0.0.1:$(pin registry.host_port)/mesail/node-check-probe:$tag" >&2
  cat "$digest_file"
)

pull_by_digest() {
  local reference
  reference="$(pin registry.mirror)/mesail/node-check-probe@$1"
  guest sudo k3s crictl pull "$reference"
}

probe_manifest() {
  local digest="${1#sha256:}" mode="$2" marker="$3"
  sed -e "s/__PROBE_DIGEST__/$digest/" -e "s/__PROBE_MODE__/$mode/g" -e "s/__PROBE_MARKER__/$marker/" \
    "$(node_check_root)/deploy/k3s/node-check/byckr-probe.yaml"
}

run_probe_job() {
  local digest="$1" mode="$2" marker="$3"
  probe_manifest "$digest" "$mode" "$marker" | kubectl_guest apply -f -
  kubectl_guest -n node-check wait --for=condition=complete "job/byckr-probe-$mode" --timeout=180s
  kubectl_guest -n node-check logs "job/byckr-probe-$mode"
}

clear_probe_jobs() {
  kubectl_guest -n node-check delete job byckr-probe-write byckr-probe-read --ignore-not-found
}

check_byckr_root() {
  local digest="$1" marker
  marker="k41-$(date +%s)"
  clear_probe_jobs
  run_probe_job "$digest" write "$marker"
  run_probe_job "$digest" read "$marker"
}

public_services() {
  kubectl_guest get services --all-namespaces -o 'jsonpath={range .items[?(@.spec.type=="LoadBalancer")]}{.metadata.namespace}/{.metadata.name} LoadBalancer{"\n"}{end}{range .items[?(@.spec.externalIPs)]}{.metadata.namespace}/{.metadata.name} externalIPs{"\n"}{end}'
}

loopback_only() {
  local listeners
  listeners=$(lsof -nP -iTCP:"$1" -sTCP:LISTEN | awk 'NR>1 {print $9}' | sort -u)
  echo "Mac listeners on port $1: ${listeners:-none}"
  [ "$listeners" = "127.0.0.1:$1" ]
}

check_localhost_only() {
  local services
  services=$(public_services)
  echo "LoadBalancer or external-IP Services: ${services:-none}"
  guest sudo nft list chain inet mesail_service_cidr_guard input > /dev/null \
    && loopback_only "$(pin registry.host_port)" \
    && [ -z "$services" ]
}

check_flux() {
  kubectl_guest -n flux-system wait --for=condition=Available deployment/source-controller deployment/kustomize-controller --timeout=60s
  kubectl_guest get gitrepositories,kustomizations --all-namespaces 2>&1 || true
}

k3s_disk_percent() {
  guest df --output=pcent "$(pin disks.images)" | tail -1 | tr -dc '0-9'
}

warn_when_k3s_disk_full() {
  local percent
  percent=$(k3s_disk_percent)
  echo "K3s disk $(pin disks.images): ${percent}% used"
  [ "$percent" -le 85 ] || echo "node-check: WARNING the K3s disk is over 85%; tell Platform"
}

report_numbers() {
  warn_when_k3s_disk_full
  guest free -m
  guest df -h / "$(pin disks.images)" "$(pin disks.data)"
  kubectl_guest top node 2>&1 || echo "metrics not ready yet"
  df -h /Volumes/HANGAR
}

run_step() {
  local name="$1"
  shift
  step_start "$name"
  "$@"
  step_end "$name" 0
}

parse_probe_image() {
  if [ "${1:-}" = --probe-image ]; then
    echo "$2"
    return
  fi
  echo "${MESAIL_K3S_PROBE_IMAGE:-mesail/node-check-probe:local}"
}

run_checks() {
  local image="$1" digest
  eval "$(mesail-devhost env)"
  run_step node-ready check_node_ready
  run_step registry check_registry_answers
  run_step localhost-only check_localhost_only
  step_start push
  digest=$(push_probe "$image")
  echo "pushed $image as $digest"
  step_end push 0
  run_step pull-by-digest pull_by_digest "$digest"
  run_step byckr-root check_byckr_root "$digest"
  run_step flux check_flux
  run_step numbers report_numbers
  echo "node-check: all steps passed"
}

main() {
  local log image
  log="$(node_check_log_dir)/node-check.log"
  image=$(parse_probe_image "$@")
  echo "node-check: log $log"
  run_checks "$image" 2>&1 | tee "$log"
}

main "$@"
