#!/usr/bin/env bash
# Turns the login of the fleet manager on, on the kind cluster that up.sh
# made: it starts Keycloak and an Ingress controller, and upgrades the release
# as docs/fleet-manager/sign-in.md tells a person to do it. The journeys
# without login must run before it.
#
# Usage: login-up.sh (make fleet-harness-login runs it)
#
# Inputs:
#   FLEET_HARNESS_WORK  the directory that up.sh wrote the certificates into
#                       (default ${RUNNER_TEMP}/fleet-harness)
set -euo pipefail

harness=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
work=${FLEET_HARNESS_WORK:-${RUNNER_TEMP:?set FLEET_HARNESS_WORK or RUNNER_TEMP}/fleet-harness}
# shellcheck source=chart.sh
source "$harness/chart.sh"

cd "$harness/../../.."

apply() {
  kubectl create "$@" --dry-run=client -o yaml | kubectl apply -f -
}

echo "==> Starting Keycloak and the Ingress controller"
apply secret tls keycloak-tls -n fleet-harness \
  --cert="$work/keycloak.crt" --key="$work/keycloak.key"
kubectl apply -f "$harness/keycloak.yaml" -f "$harness/ingress-controller.yaml"
kubectl rollout status deployment/ingress-controller -n fleet-harness --timeout=120s
kubectl rollout status deployment/keycloak -n fleet-harness --timeout=300s

echo "==> Turning the login on"
apply secret tls fleet-manager-tls -n camunda-operator-system \
  --cert="$work/fleet.crt" --key="$work/fleet.key"
apply secret generic fleet-manager-oidc -n camunda-operator-system \
  --from-literal=client-secret=fleet-harness-client-secret
install_chart \
  fleetManager.externalUrl=https://fleet.fleet-harness.test \
  fleetManager.auth.issuerUrl=https://keycloak.fleet-harness.svc:8443/realms/fleet \
  fleetManager.auth.clientId=fleet-manager \
  fleetManager.auth.clientSecretRef=fleet-manager-oidc \
  fleetManager.auth.adminGroup=/platform-admins \
  fleetManager.auth.clusterManagerGroup=/camunda-operators \
  fleetManager.ingress.enabled=true \
  fleetManager.ingress.className=fleet-harness \
  fleetManager.ingress.tlsSecretName=fleet-manager-tls

echo "==> The login is on"
