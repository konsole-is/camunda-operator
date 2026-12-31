# shellcheck shell=bash
# Sourced by up.sh and login-up.sh. It holds the images of the harness and the
# install of the chart, so that both scripts install the same thing.

operator_image=controller:harness
fleet_image=fleet-manager:harness

# install_chart installs or upgrades the release from the generated chart, and
# waits until the fleet manager is ready. Each argument is one --set value.
# Run it from the root of the repository.
install_chart() {
  local value extra="--set fleetManager.enabled=true --set fleetManager.extraCACerts.configMapName=fleet-harness-ca"
  for value in "$@"; do
    extra+=" --set $value"
  done
  make helm-deploy IMG="$operator_image" FLEET_IMG="$fleet_image" HELM_EXTRA_ARGS="$extra"
  kubectl rollout status deployment/camunda-operator-fleet-manager -n camunda-operator-system --timeout=180s
}
