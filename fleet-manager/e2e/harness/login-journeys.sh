#!/usr/bin/env bash
# Runs a command against the fleet manager behind its Ingress, on the harness
# cluster with login. make fleet-login-journeys passes the Playwright call. The
# command runs in fleet-manager/. It gets the external address of the app in
# FLEET_JOURNEYS_BASE_URL, and in FLEET_JOURNEYS_HOST_RULES the rules that
# lead a Chromium to the port-forwards of the app and of Keycloak.
#
# Usage: login-journeys.sh <command...>
#
# Inputs:
#   FLEET_HARNESS_WORK            the directory that login-up.sh used
#                                 (default ${RUNNER_TEMP}/fleet-harness)
#   FLEET_JOURNEYS_INGRESS_PORT   the local port of the Ingress controller
#                                 (default 18081)
#   FLEET_JOURNEYS_KEYCLOAK_PORT  the local port of Keycloak (default 18082)
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../.."
work=${FLEET_HARNESS_WORK:-${RUNNER_TEMP:?set FLEET_HARNESS_WORK or RUNNER_TEMP}/fleet-harness}
ingress_port=${FLEET_JOURNEYS_INGRESS_PORT:-18081}
keycloak_port=${FLEET_JOURNEYS_KEYCLOAK_PORT:-18082}
export KUBECONFIG=$work/login-kubeconfig
host=fleet.fleet-harness.test
keycloak=keycloak.fleet-harness.svc:8443

forward_log=$(mktemp)
forwards=()
trap 'kill "${forwards[@]}" 2>/dev/null || true; rm -f "${forward_log:?}"' EXIT
kubectl port-forward --address 127.0.0.1 -n fleet-harness \
  svc/ingress-controller "$ingress_port:443" >>"$forward_log" 2>&1 &
forwards+=($!)
kubectl port-forward --address 127.0.0.1 -n fleet-harness \
  svc/keycloak "$keycloak_port:8443" >>"$forward_log" 2>&1 &
forwards+=($!)

# curl checks the certificates against the CA of the harness. The browser of
# the journeys does not know that CA and accepts every certificate.
wait_for() {
  local url=$1 port=$2
  for _ in $(seq 60); do
    curl -fsS --max-time 5 -o /dev/null --cacert "$work/ca.crt" \
      --connect-to "::127.0.0.1:$port" "$url" 2>>"$forward_log" && return
    sleep 1
  done
  echo "FAIL: $url did not answer in 60 attempts" >&2
  cat "$forward_log" >&2
  exit 1
}
wait_for "https://$host/api/healthz" "$ingress_port"
wait_for "https://$keycloak/realms/fleet/.well-known/openid-configuration" "$keycloak_port"

FLEET_JOURNEYS_BASE_URL="https://$host" \
  FLEET_JOURNEYS_HOST_RULES="MAP $host:443 127.0.0.1:$ingress_port, MAP $keycloak 127.0.0.1:$keycloak_port" \
  FLEET_JOURNEYS_CLUSTER=fleet-smoke/camundacluster-sample \
  "$@"
