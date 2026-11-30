# Installation

The operator ships as a Helm chart and as a plain Kubernetes manifest. Every release publishes both, together with three container images: the controller manager (`ghcr.io/konsole-is/camunda-operator`), a companion CLI (`ghcr.io/konsole-is/camunda-operator-cli`), and the fleet manager (`ghcr.io/konsole-is/camunda-operator-fleet-manager`). The chart and the three images are signed with [cosign](https://docs.sigstore.dev/).

The manager never runs the CLI itself. The Jobs that the operator creates run it, for example the upload of a `LogicalBackupRDBMS` dump. Both install paths point the manager at the CLI image of the same release. If you mirror the manager image, mirror the CLI image too.

## Requirements

- Kubernetes 1.34 or later. The Helm chart refuses to install on an earlier version.
- Helm 3.8 or later, for the OCI registry.
- The [ECK operator](https://www.elastic.co/guide/en/cloud-on-k8s/current/k8s-deploy-eck.html), version 3.5 or later, if you use `ElasticsearchCluster`. The manager looks for the ECK CRDs when it starts. If it does not find them, every `ElasticsearchCluster` reports `Ready=False` with reason `ECKNotInstalled`. If you install ECK after the manager, restart the manager.
- The [CloudNativePG operator](https://cloudnative-pg.io/documentation/current/installation_upgrade/), version 1.29 or later, if you use `DatabaseServer`. With an earlier version, the API server rejects the CloudNativePG cluster of a `DatabaseServer`, and `ClusterReady` reports `False`. The manager looks for the CloudNativePG CRDs when it starts. If it does not find them, every `DatabaseServer` reports `Ready=False` with reason `CNPGNotInstalled`. If you install CloudNativePG after the manager, restart the manager.
- The [Barman Cloud plugin](https://cloudnative-pg.io/plugin-barman-cloud/docs/installation/), version 0.16 or later, and [cert-manager](https://cert-manager.io/docs/installation/), if you use `DatabaseServer` with `spec.archive`. Both install into the namespace of the CloudNativePG operator. With an earlier version of the plugin, the instance pods cannot read the archive settings, and the uploads of the write-ahead log fail. Without the plugin, a `DatabaseServer` with an archive reports `Ready=False` with reason `BarmanPluginNotInstalled`. If you install the plugin after the manager, restart the manager.
- A PostgreSQL server that a `DatabaseServerConfig` describes, if you use `Database` without a `DatabaseServer`. The operator runs PostgreSQL only through `DatabaseServer`.
- The [Keycloak Operator](https://www.keycloak.org/operator/installation), if you use `CamundaManagementCluster` with `spec.identityProvider.keycloak`. The other two identity provider modes do not need it. The manager looks for the Keycloak CRDs when it starts. If it does not find them, every `CamundaManagementCluster` in that mode reports `Ready=False` with reason `KeycloakOperatorNotInstalled`. If you install the Keycloak Operator after the manager, restart the manager. Install the Keycloak Operator release that matches `spec.identityProvider.keycloak.version`. With Camunda 8.9, keep that version below 26.7.0. [The operator runs Keycloak](crds/camundamanagementcluster.md#the-operator-runs-keycloak) gives the reason. Camunda documents the same prerequisite in [Keycloak deployment](https://docs.camunda.io/docs/self-managed/deployment/helm/configure/operator-based-infrastructure/#keycloak-deployment).

The end-to-end suite of each release runs against ECK 3.5.0, CloudNativePG 1.30.1, the Barman Cloud plugin 0.16.0, and the Keycloak Operator 26.6.4.

### Install CloudNativePG and the Barman Cloud plugin

Install [cert-manager](https://cert-manager.io/docs/installation/) first. The plugin gets its certificates from cert-manager.

```bash
kubectl apply --server-side -f https://raw.githubusercontent.com/cloudnative-pg/cloudnative-pg/release-1.30/releases/cnpg-1.30.1.yaml
kubectl apply --server-side -f https://github.com/cloudnative-pg/plugin-barman-cloud/releases/download/v0.16.0/manifest.yaml
kubectl rollout status deployment/cnpg-controller-manager -n cnpg-system
kubectl rollout status deployment/barman-cloud -n cnpg-system
```

Both manifests install into the namespace `cnpg-system`. Use `--server-side`: each manifest carries a CRD larger than the annotation that client-side apply writes.

Skip the plugin when no `DatabaseServer` uses `spec.archive`. A server without an archive runs on CloudNativePG alone, and no point-in-time restore can reach it.

## Install with Helm

```bash
helm install camunda-operator \
  oci://ghcr.io/konsole-is/charts/camunda-operator \
  --version <version> \
  --namespace camunda-operator-system \
  --create-namespace
```

This installs the manager and every custom resource definition. Replace `<version>` with a released version without the `v`, for example `0.1.0` for the release `v0.1.0`. The chart version, the chart `appVersion`, and the image tag are always this version.

The CRDs of the chart have no field descriptions. The validation and the defaults do not change. On a chart install, `kubectl explain` shows each field and its type, but no text. Helm stores each release in one Secret, and the API server limits a Secret to 1 MiB of data. The CRDs with their descriptions do not fit in that Secret. The [API reference](crds/api-reference.md) has the field descriptions. The CRDs of `install.yaml` and `crds.yaml` also keep them, so `kubectl explain` shows them when you [install without Helm](#install-without-helm) or [install the CRDs separately](#install-the-crds-separately).

### Values

The [chart README](https://github.com/konsole-is/camunda-operator/blob/main/dist/chart/README.md) documents every value. Helm stops with an error when you set a value that the chart does not know, or a value of the wrong type. The values you are most likely to set:

| Value | Default | Effect |
| --- | --- | --- |
| `manager.replicas` | `1` | Number of manager replicas. Leader election is on. |
| `manager.cliImage.repository`, `manager.cliImage.tag` | the CLI image of the release | The image that the Jobs of the operator run. Point it at your mirror when you mirror the manager image. |
| `prometheus.enabled` | `false` | Install a `ServiceMonitor` for the manager. Needs the prometheus-operator CRDs. The alert rules and dashboards are applied separately, see [Observability](observability.md). |
| `rbac.helpers.enabled` | `false` | Install admin, editor, and viewer `ClusterRole`s for every custom resource. |
| `crd.enabled` | `true` | Install the CRDs with the chart. Set `false` to manage them yourself (below). |
| `certManager.enabled` | `false` | Make the `ServiceMonitor` verify the metrics endpoint with the certificate in the Secret `metrics-server-cert`. The chart does not create that Secret. |
| `fleetManager.enabled` | `false` | Install the fleet manager, a web app for the Camunda clusters of the Kubernetes cluster. See [Install the fleet manager](fleet-manager/install.md). |

To pull from a mirror, set `manager.image.repository` and `manager.cliImage.repository`, and put the pull Secret in `manager.imagePullSecrets`. If you install the fleet manager, also set `fleetManager.image.repository`. That Secret applies to the manager Pod and the fleet manager Pod only, not to the Jobs that run the CLI image. Those Jobs and the Camunda pods run under the ServiceAccount of their `CamundaCluster`. The connectors run under their own ServiceAccount, or under the ServiceAccount `default` of the namespace. Add the pull Secret to the `imagePullSecrets` of each of these ServiceAccounts, see [Workload identity](crds/camundacluster.md#workload-identity). The [chart README](https://github.com/konsole-is/camunda-operator/blob/main/dist/chart/README.md) lists these values.

Example:

```bash
helm install camunda-operator \
  oci://ghcr.io/konsole-is/charts/camunda-operator \
  --version <version> \
  --namespace camunda-operator-system --create-namespace \
  --set manager.replicas=2 \
  --set prometheus.enabled=true
```

## Install without Helm

Every release attaches a rendered manifest:

```bash
kubectl apply --server-side -f https://github.com/konsole-is/camunda-operator/releases/download/v<version>/install.yaml
```

Use `--server-side`: the `CamundaCluster` CRD is larger than the annotation that client-side apply writes.

The manifest differs from the chart defaults in two ways. It creates the namespace `camunda-operator-system`. And it includes the admin, editor, and viewer `ClusterRole`s for every custom resource, the same set the chart renders with `rbac.helpers.enabled=true`.

The manifest does not contain the fleet manager. Only the chart installs it.

The manifest pins the CLI image in the manager's `CAMUNDA_OPERATOR_CLI_IMAGE` environment variable. To use a mirror, edit that value and the image of the manager Deployment before you apply.

## Install the CRDs separately

Install the CRDs yourself when you manage them outside Helm, for example with a GitOps tool. The CRDs of `crds.yaml` keep their field descriptions, so `kubectl explain` shows them:

```bash
kubectl apply --server-side -f https://github.com/konsole-is/camunda-operator/releases/download/v<version>/crds.yaml

helm install camunda-operator \
  oci://ghcr.io/konsole-is/charts/camunda-operator \
  --version <version> \
  --namespace camunda-operator-system --create-namespace \
  --set crd.enabled=false
```

With `crd.enabled=false` you own the CRD lifecycle. Apply the new `crds.yaml` before you upgrade the chart.

## Grace periods

A workload that is not ready reports `Creating`, `Updating`, `Scaling`, `Failing`, or `Blocked` until its grace period ends. After that, its condition reports `Degraded` or `Down`. The grace period starts when the condition first reports a not-ready reason, such as `Creating` or `Blocked`, or when it changes from `True` to `False`. [Status conventions](architecture.md#status-conventions) describes the reasons and the start of the grace period.

| Flag | Environment variable | Default | Applies to |
| --- | --- | --- | --- |
| `--workload-grace-period` | `CAMUNDA_OPERATOR_WORKLOAD_GRACE_PERIOD` | `30m` | The processes of a `CamundaCluster`. The webapp and importer of a `CamundaOptimize`. The Keycloak and the workloads of a `CamundaManagementCluster`. The exporter of an `ElasticsearchCluster`. |
| `--datastore-grace-period` | `CAMUNDA_OPERATOR_DATASTORE_GRACE_PERIOD` | `30m` | The Elasticsearch cluster of an `ElasticsearchCluster` and the PostgreSQL cluster of a `DatabaseServer`. |

A value is a Go duration, for example `20m` or `1h`. The flag wins over the environment variable. With `0`, the condition keeps its progress reason and never reports `Degraded` or `Down`. The manager does not start with a negative value. It also does not start with a value that is not a duration, unless a flag overrides that environment variable.

Set a value that is longer than your slowest rollout. Keep the workload grace period at or above the datastore grace period. A cluster on Elasticsearch and its Optimize are not ready until that Elasticsearch is. A shorter workload period reports them `Down` while Elasticsearch still starts. A value that is too short reports `Degraded` or `Down` for a workload that starts slowly but correctly. A rolling update of many brokers, or the first start of a large Elasticsearch cluster, can take longer than the default.

With Helm, set the environment variables in `manager.envOverrides`:

```bash
helm install camunda-operator \
  oci://ghcr.io/konsole-is/charts/camunda-operator \
  --version <version> \
  --namespace camunda-operator-system --create-namespace \
  --set manager.envOverrides.CAMUNDA_OPERATOR_WORKLOAD_GRACE_PERIOD=60m \
  --set manager.envOverrides.CAMUNDA_OPERATOR_DATASTORE_GRACE_PERIOD=45m
```

The section [Manager settings](https://github.com/konsole-is/camunda-operator/blob/main/dist/chart/README.md#manager-settings) of the chart README lists every flag and environment variable of the manager.

Without Helm, add the environment variables to the `manager` container of the Deployment `camunda-operator-controller-manager` in `install.yaml`, next to `CAMUNDA_OPERATOR_CLI_IMAGE`:

```yaml
env:
  - name: CAMUNDA_OPERATOR_WORKLOAD_GRACE_PERIOD
    value: 60m
  - name: CAMUNDA_OPERATOR_DATASTORE_GRACE_PERIOD
    value: 45m
```

## Verify the signatures

The chart and the three images are signed with cosign keyless signatures. There is no public key. Verification checks the identity of the release workflow:

```bash
for artifact in \
  ghcr.io/konsole-is/charts/camunda-operator:<version> \
  ghcr.io/konsole-is/camunda-operator:<version> \
  ghcr.io/konsole-is/camunda-operator-cli:<version> \
  ghcr.io/konsole-is/camunda-operator-fleet-manager:<version>; do
  cosign verify "$artifact" \
    --certificate-identity-regexp '^https://github\.com/konsole-is/camunda-operator/\.github/workflows/release\.yml@refs/tags/.+$' \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com
done
```

A successful verification prints the certificate subject and the matched claims.

## Upgrade

If you use `ElasticsearchCluster` or `ElasticsearchClusterPreset`, read [The Elasticsearch kinds move to providers.camunda.io](#the-elasticsearch-kinds-move-to-providerscamundaio) before you upgrade. If you use `DatabaseServer` with `spec.archive`, [upgrade the Barman Cloud plugin first](#upgrade-the-barman-cloud-plugin-first).

```bash
helm upgrade camunda-operator \
  oci://ghcr.io/konsole-is/charts/camunda-operator \
  --version <new-version> \
  --namespace camunda-operator-system
```

Without `--set` or `-f`, Helm keeps the values of the last release. If you pass a value, Helm uses the chart defaults for all the values you do not pass. In that case, pass every value of the install again. Do not use `--reuse-values`, because it keeps the image tags of the old chart.

With the default `crd.keep: true`, the CRDs carry the annotation `helm.sh/resource-policy: keep`. Helm updates them in place and never deletes them. With `crd.keep: false`, Helm deletes a CRD that the new chart no longer has, and Kubernetes deletes every resource of that CRD.

To upgrade a manifest install, apply the `install.yaml` of the new release with `--server-side`, as in [Install without Helm](#install-without-helm). Make the same mirror edits again before you apply.

### The Elasticsearch kinds move to providers.camunda.io

From this release, `ElasticsearchCluster` and `ElasticsearchClusterPreset` are in the group `providers.camunda.io/v1`. Their fields and their behavior do not change. The operator no longer reads these kinds in `core.camunda.io/v1`, and it does not move your objects. The steps below move them without a restart of Elasticsearch and without a loss of data.

> **Warning:** Before you upgrade with Helm, make sure that the chart value `crd.keep` is `true`, the default. With `crd.keep: false`, `helm upgrade` deletes the two old CRDs. Kubernetes then deletes each old `ElasticsearchCluster` with its Elasticsearch cluster, its Secrets, and its `SearchConfig`. With the default `persistentVolumeClaimRetentionPolicy.whenDeleted: Delete`, the data volumes go too.

To read the value, run `helm get values camunda-operator --namespace camunda-operator-system --all`. If `crd.keep` is `false`, keep the two old CRDs before the upgrade:

```bash
kubectl annotate crd elasticsearchclusters.core.camunda.io elasticsearchclusterpresets.core.camunda.io \
  helm.sh/resource-policy=keep
```

A manifest install and an install with `crd.enabled=false` do not delete the old CRDs.

After the upgrade, the old objects stay, and Elasticsearch continues to serve your clusters. While both groups exist, use the full resource names, such as `elasticsearchclusters.core.camunda.io`, so that each command reaches the group that you mean.

Upgrade the operator first. Then move each Elasticsearch cluster:

1. Create each preset again in the new group, with the same name and the same spec. `kubectl get elasticsearchclusterpresets.core.camunda.io standard -o yaml` shows the spec of the old preset:

    ```yaml
    apiVersion: providers.camunda.io/v1
    kind: ElasticsearchClusterPreset
    metadata:
      name: standard
    # ... the rest of your preset
    ```

    Until the preset exists in the new group, an `Environment` that lists it reports `Ready` `False` with reason `InvalidReference`.

2. Save the spec of the old cluster. Then delete the old cluster with `--cascade=orphan`. The Elasticsearch cluster, its data, its Secrets, and its `SearchConfig` stay:

    ```bash
    kubectl get elasticsearchclusters.core.camunda.io my-cluster-es -n my-cluster-ns -o yaml > my-cluster-es.yaml
    kubectl delete elasticsearchclusters.core.camunda.io my-cluster-es -n my-cluster-ns --cascade=orphan
    ```

    Do not forget `--cascade=orphan`. Without it, Kubernetes deletes the Elasticsearch cluster, its Secrets, and its `SearchConfig` with the old object.

3. Create the cluster again in the new group, with the same name and namespace and the spec that you saved:

    ```yaml
    apiVersion: providers.camunda.io/v1
    kind: ElasticsearchCluster
    metadata:
      name: my-cluster-es
      namespace: my-cluster-ns
    # ... the rest of your cluster
    ```

    The new cluster takes over the Elasticsearch cluster, the Secret `my-cluster-es-es-user` with its password, and the `SearchConfig`. The Elasticsearch pods do not restart. Wait for `Ready`:

    ```bash
    kubectl wait elasticsearchclusters.providers.camunda.io/my-cluster-es -n my-cluster-ns \
      --for=condition=Ready --timeout=15m
    ```

4. When no old object is left, delete the two old CRDs:

    ```bash
    kubectl get elasticsearchclusters.core.camunda.io --all-namespaces
    kubectl delete crd elasticsearchclusters.core.camunda.io elasticsearchclusterpresets.core.camunda.io
    ```

    Make sure that the first command finds no resources. When you delete a CRD, Kubernetes deletes each old cluster that is left, and its Elasticsearch cluster with it.

A `CamundaClusterClaim` with the option `elasticsearch` gets its new `ElasticsearchCluster` `<claim>-es` from the operator. Do step 1 for the `ElasticsearchClusterPreset` of the claim, and step 2 for the old `<claim>-es`. Do not do step 3. Until step 1, the new cluster reports `Ready` `False` with reason `InvalidReference`. Until step 2, it reports reason `Error` with a message that ends in `Only one reference can have Controller set to true`. The old cluster serves the claim during this time, and the claim and its `CamundaCluster` stay `Ready`.

The admin, editor, and viewer ClusterRoles of the two kinds have new names, with `providers-` in front of the kind. For example, `camunda-operator-elasticsearchcluster-editor-role` is now `camunda-operator-providers-elasticsearchcluster-editor-role`. Change each binding that names an old role. A manifest install keeps the old roles, so delete them after the move.

A Go program that reads the two kinds imports a new package, see [Use the API types from Go](go-api.md#import-the-types).

### Upgrade the Barman Cloud plugin first

From this release, a `DatabaseServer` with an archive needs the Barman Cloud plugin 0.16 or later. Upgrade the plugin before you upgrade the operator:

```bash
kubectl apply --server-side -f https://github.com/cloudnative-pg/plugin-barman-cloud/releases/download/v0.16.0/manifest.yaml
kubectl rollout status deployment/barman-cloud -n cnpg-system
```

With an earlier plugin, a new server and the cluster that a [rollback](crds/databaseserver.md#recovery) creates cannot read the archive settings, and they write no archive. A server that archived before the upgrade continues to archive. If you upgraded the operator first, upgrade the plugin now. The servers then start to archive.

### Connectors no longer use the cluster ServiceAccount

From this release, the connectors of a `CamundaCluster` run under the default ServiceAccount of the namespace. Before, they ran under the ServiceAccount of the cluster and got its cloud role. If a connector of yours uses that role, set `spec.connectors.serviceAccount` right after you upgrade the operator. An AWS connector with the default credentials chain is an example. Give the connectors a role of their own, not the role of the cluster:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaCluster
metadata:
  name: my-cluster
  namespace: my-cluster-ns
spec:
  connectors:
    serviceAccount:
      annotations:
        eks.amazonaws.com/role-arn: "arn:aws:iam::123456789012:role/my-cluster-connectors"
  # ... the rest of your cluster
```

The connectors pods restart once after the upgrade, and again when you set the block. If `spec.serviceAccount.name` is `default` and connectors are enabled, the cluster reports `InvalidReference`, and the connectors keep the cluster account until you set `spec.connectors.serviceAccount`. For an identity without an annotation, such as EKS Pod Identity, bind the new principal `system:serviceaccount:my-cluster-ns:my-cluster-connectors` on the cloud side.

If you pull images from a mirror, the connectors need the pull Secret on their new ServiceAccount: `default`, or the account of `spec.connectors.serviceAccount`. The operator sets no pull Secret on any ServiceAccount. Add it to the `imagePullSecrets` of that account. The operator keeps a pull Secret that you add to an account that it creates. See [Workload identity](crds/camundacluster.md#workload-identity).

### Pods under an annotated ServiceAccount restart once

From this release, a change to the annotations that the operator puts on a ServiceAccount restarts the `CamundaCluster` pods that run under it. When the operator puts annotations on the ServiceAccount of `CamundaCluster` pods, these pods restart once after you upgrade to this release.

### Elasticsearch pods under an annotated ServiceAccount restart once

From this release, a change to the annotations that the operator puts on the ServiceAccount of an `ElasticsearchCluster` restarts its Elasticsearch pods. An `ElasticsearchCluster` whose operator-created account has annotations restarts its pods once after you upgrade to this release. The annotations come from `spec.serviceAccount.annotations` or from the workload identity of the snapshot bucket. See [ServiceAccount](crds/elasticsearchcluster.md#serviceaccount).

## Uninstall

```bash
helm uninstall camunda-operator --namespace camunda-operator-system
```

Because of the `keep` policy, the CRDs and every custom resource stored in them survive the uninstall. The Camunda workloads keep running, but nothing manages them.

To remove everything, do these steps in this order:

1. Delete your custom resources while the manager runs. Some of them, for example a `CamundaCluster` or a backup, wait for the manager before they go away. Without the manager, they stay in deletion, and the delete of their CRD does not finish.
2. Uninstall the chart.
3. Delete the CRDs.

> **Caution:** When you delete a backup resource, the operator deletes the snapshots or the dump of that backup from the bucket. If you delete the cluster or its `ObjectStorageConfig` first, the backup goes and leaves its artifacts in the bucket. When you delete a `CamundaCluster`, the broker volumes follow `spec.zeebe.persistentVolumeClaimRetentionPolicy`. The default deletes them.

Delete the CRDs by name. The CRD manifests carry no labels, so a label selector does not match them:

```bash
kubectl delete -f https://github.com/konsole-is/camunda-operator/releases/download/v<version>/crds.yaml
```

Without the release file, delete every CRD of the operator. They are in the groups `core.camunda.io`, `providers.camunda.io`, `plugins.camunda.io`, and `fleet.camunda.io`:

```bash
crds=$(kubectl get crd -o name | grep -E '\.(core|providers|plugins|fleet)\.camunda\.io$')
if [ -n "$crds" ]; then kubectl delete $crds; fi
```

## Install from source

```bash
git clone https://github.com/konsole-is/camunda-operator
cd camunda-operator
make docker-build docker-push         IMG=<registry>/camunda-operator:<tag>
make docker-build-cli docker-push-cli CLI_IMG=<registry>/camunda-operator-cli:<tag>
make docker-build-fleet docker-push-fleet FLEET_IMG=<registry>/camunda-operator-fleet-manager:<tag>
make helm-generate IMG=<registry>/camunda-operator:<tag> CLI_IMG=<registry>/camunda-operator-cli:<tag> \
  FLEET_IMG=<registry>/camunda-operator-fleet-manager:<tag>
make helm-deploy   IMG=<registry>/camunda-operator:<tag> CLI_IMG=<registry>/camunda-operator-cli:<tag> \
  FLEET_IMG=<registry>/camunda-operator-fleet-manager:<tag>
```

This needs Docker, Go, and the `kubebuilder` CLI. `make helm-generate` renders `dist/chart/values.yaml`, `dist/chart/values.schema.json`, and `dist/chart/templates/` from `config/`. The repository holds only `Chart.yaml` and `README.md` of the chart. `IMG` and `CLI_IMG` set the two images of the operator for `make deploy`, `make build-installer`, and `make helm-deploy` in the same way. `FLEET_IMG` sets the fleet manager image for `make helm-generate` and `make helm-deploy`. The fleet manager image is needed only when you install the fleet manager.
