# CamundaManagementRelease

A `CamundaManagementRelease` gives several management planes the same tested versions. An admin creates it once for the Kubernetes cluster. A change to it reaches every plane that names it. A [CamundaRelease](camundarelease.md) with the same name affects only its own consumers.

## Create a release

Save this example as `plane-8-10.yaml` and run `kubectl apply -f plane-8-10.yaml`.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementRelease
metadata:
  name: plane-8-10
spec:
  identity:
    version: "8.10.7"
  keycloak:
    version: "26.6.4"
  hub:
    version: "8.10.9"
    restapi:
      extraEnv:
        - name: JAVA_TOOL_OPTIONS
          value: "-Duser.timezone=UTC"
  databaseServer:
    version: "17"
  images:
    hubRestapi: mirror.example.com/camunda/hub:8.10.9
    hubWebsockets: mirror.example.com/camunda/hub-websockets:8.10.9
```

Replace the example image names or omit `images`. Only `identity.version` is required. Each plane needs a version for each app it enables. A release never turns an app on. Identity determines the Camunda minor. For 8.9, use a separate release such as this one.

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaManagementRelease
metadata:
  name: plane-8-9
spec:
  identity:
    version: "8.9.16"
  console:
    version: "8.9.133"
  webModeler:
    version: "8.9.16"
  keycloak:
    version: "26.6.4"
  databaseServer:
    version: "17"
```

For managed Keycloak install the matching [Keycloak Operator](camundamanagementcluster.md#the-operator-runs-keycloak). With an external identity provider and existing databases you can omit `keycloak` and `databaseServer`.

## Use the release

On a [CamundaManagementCluster](camundamanagementcluster.md), set `spec.releaseRef: plane-8-10`. Keep the app blocks, URLs and database references. Omit a version to inherit it. An inline version overrides only that app. The operator leaves inherited values out of the stored spec.

For a [claim](camundamanagementclusterclaim.md#versions), list the name in `spec.managementReleases.allowed` of the [Environment](environment.md) of its namespace. Set `spec.releaseRef` on the claim or let it follow the default. The claim passes the selected name to the plane and to its built-in database option.

A [DatabaseServer](databaseserver.md#the-postgresql-version) can name the release directly in `spec.managementReleaseRef`. It takes `spec.databaseServer.version` once unless the server sets `spec.version`. It saves the choice in `status.initialVersion` before it creates storage. Editing or deleting the release then leaves PostgreSQL on its chosen major, even before the first pod starts. A release edit can update the apps without causing `VersionChangeRefused` on the server. A plane that uses external databases leaves their versions alone.

## Pin images and set the environment

Each entry under `spec.images` takes a full image reference. For a digest, use the repository followed by `@sha256:` and the 64 hex digits of the digest. Set the version of the app even with a digest. The operator uses that version for compatibility checks. An image needs an explicit tag or digest. If an inline version differs, the operator uses the platform repository and the inline version for that app.

| App | Image keys | Environment blocks under `spec` |
| --- | --- | --- |
| Management Identity | `identity` | `identity` |
| Managed Keycloak | `keycloak` | `keycloak` |
| Console | `console` | `console` |
| Web Modeler | `webModelerRestapi`, `webModelerWebsockets` | `webModeler.restapi`, `webModeler.websockets` |
| Hub | `hubRestapi`, `hubWebsockets` | `hub.restapi`, `hub.websockets` |

Set `extraEnv` and `extraEnvFrom` in the block for each process. The plane wins for a variable of the same name. Its `extraEnvFrom` sources follow those of the release. Refer to Secrets and ConfigMaps in each plane's namespace. Identity reserves `KEYCLOAK_URL` and `KEYCLOAK_REALM`.

The operator puts release variables first unless a value needs a variable from the plane. For example, a release can set `APP_HOST=default` and `APP_URL=https://$(APP_HOST)`. If the plane sets `APP_HOST=custom`, Kubernetes expands the inherited URL to `https://custom`. Use `$$(APP_HOST)` for the literal text `$(APP_HOST)`. If the merged variables form a cycle, the plane reports `InvalidReference` and keeps its running workloads.

Hub needs a stable database address for its migration and backup checks. On a plane that follows a release, omit `SPRING_DATASOURCE_URL` in `hub.restapi.extraEnv` to use the database contract. If you override it, write the address without variables such as `$(DB_HOST)`. For a URL from a Secret or ConfigMap, use a new name or key for each database. The operator tracks the reference and cannot see a change behind the same key.

Managed Keycloak accepts only `extraEnv` with literal values or `valueFrom.secretKeyRef`. External Keycloak and OIDC ignore this block.

## Roll out a change

1. Copy the release to a new name, such as `plane-canary`. Change the versions and any pins together. Add the new name to the allowed list of each namespace that needs it.
2. Change `spec.releaseRef` on one claim. For a plane without a claim, change the plane itself. To move from Console or Web Modeler to Hub, follow the [upgrade guide](../guides/upgrade-8-9-to-8-10.md) first.
3. Check the selected release, the applied versions and the `Ready` condition on the plane. A version in status means the operator applied it. Wait until the workloads are ready too.

    ```bash
    kubectl get camundamanagementcluster my-plane -n my-plane-ns \
      -o jsonpath='{.spec.releaseRef}{"\n"}{.status.versions}{"\n"}{.status.conditions[?(@.type=="Ready")]}{"\n"}'
    ```

    For pinned images, compare the image references and running image IDs of each plane pod with your release. For a multi-platform image, check the digest for the node's platform in the image index.

    ```bash
    kubectl get pods -n my-plane-ns \
      -o jsonpath='{range .items[*]}{.metadata.name}{"\n"}{range .status.containerStatuses[*]}{.image}{" "}{.imageID}{"\n"}{end}{end}'
    ```

4. Verify access to the apps. Move the other claims in batches or change the namespace default for claims that follow it. [Fleet Manager](../fleet-manager/presets-and-releases.md) can move several claims together.

The release itself has no status. When a release disappears, consumers that still need it report `InvalidReference` and keep their workloads. Restore the release under the same name to resume. A missing version also gives `InvalidReference`. An incompatible version gives `UnsupportedVersion`.

## Confirm a downgrade

A lower version of any enabled app stops the whole plane update with `VersionDowngradeRefused`. The plane keeps the last applied version of a disabled app in `status.downgrade.inactive`. The same check applies when you enable that app again. Check the message for each affected app. A lower image cannot undo a database migration. Restore the databases first if the old version needs them. For a return to 8.9, follow [Go back to 8.9](../guides/upgrade-8-9-to-8-10.md#go-back-to-89).

Read the plane UID and the last sequence.

```bash
kubectl get camundamanagementcluster my-plane -n my-plane-ns \
  -o jsonpath='{.metadata.uid}{"\n"}{.status.downgrade.sequence}{"\n"}'
```

On a claim, set the following fields under `spec`. Replace the UID, use the next sequence (start at 1) and list the exact target versions of **all** enabled apps. Include managed Keycloak. Leave out disabled apps.

```yaml
spec:
  releaseRef: plane-8-10
  allowVersionDowngrade:
    planeUID: 77d29aa8-ea14-48fe-a068-6bd8480a6185
    sequence: 1
    versions:
      identity: "8.10.7"
      keycloak: "26.6.4"
      hub: "8.10.9"
```

For a plane without a claim, put the same confirmation in an annotation as JSON.

```bash
kubectl annotate camundamanagementcluster my-plane -n my-plane-ns --overwrite \
  camunda.io/allow-version-downgrade='{"planeUID":"77d29aa8-ea14-48fe-a068-6bd8480a6185","sequence":1,"versions":{"identity":"8.10.7","keycloak":"26.6.4","hub":"8.10.9"}}'
```

The operator records the sequence before it applies the images. A partial rollout can retry only that target. Changing the target cancels the confirmation. The same number cannot authorize another move. Check the applied versions and readiness again. Remove the spent confirmation from the claim. The operator removes the spent annotation from the plane. This confirmation never allows a PostgreSQL major change or confirms a Hub backup.

The operator records each declared version in `camunda.io/management-version` on the Deployment or Keycloak resource. It checks both processes of a split app. For an older workload it can read a standard version tag. If the operator cannot verify the version, check the deployed image. Set that annotation on the named workload to the version you verified. Never guess a version from a digest.
