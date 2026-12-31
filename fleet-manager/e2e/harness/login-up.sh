#!/usr/bin/env bash
# Turns the login of the fleet manager on, on the kind cluster that up.sh
# made. The journeys without login must run before it.
#
# Usage: login-up.sh (make fleet-harness-login runs it)
#
# Inputs:
#   KIND_CLUSTER        the name of the kind cluster (default fleet-harness)
#   FLEET_HARNESS_WORK  the directory that up.sh wrote the certificates into
#                       (default ${RUNNER_TEMP}/fleet-harness)
set -euo pipefail

harness=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
work=${FLEET_HARNESS_WORK:-${RUNNER_TEMP:?set FLEET_HARNESS_WORK or RUNNER_TEMP}/fleet-harness}
# shellcheck source=chart.sh
source "$harness/chart.sh"

cd "$harness/../../.."

# kubectl and helm read this file, so the current context of the person who
# runs the script does not decide which cluster it changes.
export KUBECONFIG=$work/login-kubeconfig
kind export kubeconfig --name "${KIND_CLUSTER:-fleet-harness}" --kubeconfig "$KUBECONFIG"

apply() {
  kubectl create "$@" --dry-run=client -o yaml | kubectl apply -f -
}

# ready prints the readiness of each pod behind the Service called $1. An
# Ingress controller sends traffic only to a pod that is ready there.
ready() {
  kubectl get endpointslices -n camunda-operator-system -l "kubernetes.io/service-name=$1" \
    -o jsonpath='{.items[*].endpoints[*].conditions.ready}'
}

login=(
  fleetManager.externalUrl=https://fleet.fleet-harness.test
  fleetManager.auth.issuerUrl=https://keycloak.fleet-harness.svc:8443/realms/fleet
  fleetManager.auth.clientId=fleet-manager
  fleetManager.auth.clientSecretRef=fleet-manager-oidc
  fleetManager.auth.adminGroup=/platform-admins
  fleetManager.auth.clusterManagerGroup=/camunda-operators
  fleetManager.ingress.enabled=true
  fleetManager.ingress.className=fleet-harness
  fleetManager.ingress.tlsSecretName=fleet-manager-tls
)

echo "==> Starting Keycloak and the Ingress controller"
apply secret tls keycloak-tls -n fleet-harness \
  --cert="$work/keycloak.crt" --key="$work/keycloak.key"
kubectl apply -f "$harness/keycloak.yaml" -f "$harness/ingress-controller.yaml"
kubectl rollout status deployment/ingress-controller -n fleet-harness --timeout=120s
kubectl rollout status deployment/keycloak -n fleet-harness --timeout=300s

echo "==> Turning the login on without its client secret"
apply secret tls fleet-manager-tls -n camunda-operator-system \
  --cert="$work/fleet.crt" --key="$work/fleet.key"
upgrade_chart hookOnly "${login[@]}"
# The new pod waits for the Secret, and the old pod without login still runs.
# "false" is the new pod: an empty value can also be a slice that is not
# written yet.
for _ in $(seq 60); do
  public=$(ready camunda-operator-fleet-manager-public)
  every=$(ready camunda-operator-fleet-manager)
  [[ $public == false && $every == *true* ]] && break
  sleep 2
done
if [[ $public != false || $every != *true* ]]; then
  echo "FAIL: the pods behind the public Service are ready=[$public], want only the new pod with ready=false;" \
    "the pods behind the other Service are ready=[$every], want the old pod with ready=true" >&2
  kubectl get pods,endpointslices -n camunda-operator-system --show-labels >&2
  exit 1
fi
echo "ok: the public address does not lead to the old pod without login"

echo "==> Turning the login on"
apply secret generic fleet-manager-oidc -n camunda-operator-system \
  --from-literal=client-secret=fleet-harness-client-secret
install_chart "${login[@]}"

echo "==> The login is on"
