# CamundaManagementClusterClaim

A `CamundaManagementClusterClaim` asks for one management plane. It names the environments that the plane serves, a management release, and one option for the databases and for the access from outside. The [fleet manager](../fleet-manager/install.md) writes claims, and you can also apply one with `kubectl`. The operator creates a [PluginRequest](pluginrequest.md) for each option and a [CamundaManagementCluster](camundamanagementcluster.md) with the name of the claim. The [Environment](environment.md) of the namespace of the claim sets what the claim can use.

!!! note
    `fleet.camunda.io/v1alpha1` is an alpha API. Its fields can change in a later release.

The smallest claim:

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: CamundaManagementClusterClaim
metadata:
  name: my-plane
  namespace: my-plane-ns
spec:
  environments:
    - production
  platformConfigRef: my-platform-config
  management:
    identityProvider:
      oidc: {}
    identity:
      externalUrl: https://plane.example.com/identity
      admin:
        claimName: groups
        claimValue: camunda-admins
  releaseRef: plane-8-9
  plugins:
    - section: management-database
      registration: existing-database-configs
      parameters:
        identity: my-identity-db
```

The claim can set the parameter `identity` only when the policy of its `Environment` lets a claim change it. See [Environment](environment.md). The [Claims guide](../guides/claims.md#create-a-management-plane-from-a-claim) creates a plane from a claim, step by step.

```mermaid
graph LR
    NS[Namespace] -.->|"label fleet.camunda.io/environment"| ENV[Environment]
    CL[CamundaManagementClusterClaim] -->|creates| DB["PluginRequest my-plane-management-database"]
    CL -->|creates| AC["PluginRequest my-plane-access"]
    CL -->|creates| MC["CamundaManagementCluster my-plane"]
    CL -.->|environments| SENV[Environment]
    CL -.->|platformConfigRef| PFC[CamundaPlatformConfig]
    DB -.->|outputs| MC
    AC -.->|outputs| MC
```

## Environment and policy

A plane claim follows the `Environment` of its own namespace, as a [CamundaClusterClaim](camundaclusterclaim.md#environment-and-policy) does. The label `fleet.camunda.io/environment` of the namespace names it. The claim records the policy of that `Environment` in `status.resolvedPolicy` on its first check. This snapshot covers plugin choices. The current environment still controls new release and server class choices.

The class of the built-in PostgreSQL, the parameter `class` of `management-database-server`, must be in `spec.databaseServerClasses` of the current `Environment`. The class comes from the claim or from the policy. Otherwise the claim is refused with `NotAllowed`. When the policy sets the class, the message names `spec.parameters.management-database-server.class` of the `Environment`. You cannot change that class in the claim, so ask the admin of the `Environment` to correct the value or the list. A class that the database server already uses stays allowed when the `Environment` drops it.

A section of the policy that does not apply to a plane claim, such as `secondary-storage`, is never required for a plane. A claim that selects an option in such a section is refused with `NotAllowed`. The [PluginSection](pluginsection.md#claim-kinds) page says what `appliesTo` does, and its [core sections](pluginsection.md#core-sections) list the claim kinds of each core section.

`spec.platformConfigRef` is optional. Without it, the plane gets `spec.platformConfigRef` of the `Environment`. When neither names a platform config, the claim is refused with `MissingInput`.

## Served environments

`spec.environments` names the environments whose clusters the plane serves. Each name must be an `Environment`, otherwise the claim is refused with `InvalidReference`. The plane gets one selector on the label `fleet.camunda.io/environment` of the namespaces:

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: CamundaManagementClusterClaim
metadata:
  name: my-plane
  namespace: my-plane-ns
spec:
  environments:
    - production
    - staging
  # ... the rest of your claim
```

The `CamundaManagementCluster` `my-plane` then holds:

```yaml
spec:
  namespaceSelector:
    matchExpressions:
      - key: fleet.camunda.io/environment
        operator: In
        values:
          - production
          - staging
```

A change of `spec.environments` changes the selector. `spec.clusterSelector` of the claim selects the clusters in these namespaces, as on the [CamundaManagementCluster](camundamanagementcluster.md).

## Databases

The claim must select an option from a section with the `managementDatabases` slot. The built-in section is `management-database`. Without a selection, the controller refuses the claim with `MissingInput`. The request gets the parameter `databases`, which lists the components that need a database.

| Claim | `databases` |
| --- | --- |
| `management.identityProvider.keycloak` set | `keycloak`, `identity` |
| `management.identityProvider.externalKeycloak` or `oidc` set | `identity` |
| `management.webModeler` or `management.hub` set | adds `webModeler` |

The option writes one `DatabaseConfig` for each item, and the plane names them in `databaseConfigRef` of Keycloak, Management Identity, and Web Modeler or Hub. Hub uses the management database of Web Modeler, so a plane that moves to Hub keeps its projects. When you turn on Web Modeler or Hub after creation, the plane stays without it until the option reports the new `DatabaseConfig`. Until then, `ManagementClusterReady` is `False` with reason `Blocked`, and the message is `waiting for the outputs of management-database`.

### Continuous backups

The `management-database-server` option can archive all databases on `<claim>-db` together. For each backup setting the claim omits, the controller uses the value from the recorded policy. If the policy sets both, backups run even when the claim omits both. To leave backups off, omit both settings from the policy and the claim.

Before creating a claim, let its [Environment](environment.md#policy) offer a bucket. This example lets the claim select `daily`. The plugin receives the name of the [ObjectStorageConfig](objectstorageconfig.md) in the namespace of the claim.

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: Environment
metadata:
  name: production
spec:
  parameters:
    management-database-server:
      objectStorageRef:
        claimEditable: true
        allowed:
          - name: daily
            label: Daily backups
            value: my-backup-bucket
      retentionDays:
        claimEditable: true
  # ... the rest of your environment
```

To require backups instead, remove `allowed` and both `claimEditable` entries. Set `value` on each parameter. Use the actual config name and the number of days as the two values.

For an existing claim, check `status.resolvedPolicy.parameters.management-database-server` first. The claim keeps the policy it recorded at creation. Changing the `Environment` later cannot grant that claim access or turn off required backups. A choice outside the recorded policy gives `NotAllowed`.

If the policy offers `daily`, add these parameters to the existing selection. Keep the other parameters and plugins. The operator updates the same server and keeps its volumes and data.

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: CamundaManagementClusterClaim
metadata:
  name: my-plane
  namespace: my-plane-ns
spec:
  plugins:
    - section: management-database
      registration: management-database-server
      parameters:
        objectStorageRef: daily
        retentionDays: 7
        # ... the other parameters of your server
    # ... the other plugins of your claim
  # ... the rest of your claim
```

The [PluginRequest](pluginrequest.md#management-plane-databases) needs both settings or neither after the controller combines the policy and claim. If the policy sets the bucket and lets you choose retention, set only `retentionDays` in the claim. Use a whole number from 1 to 36500. If the request has only one setting, it reports `InvalidParameters` and leaves the server unchanged.

Check the server for the first full backup and the start of the recovery window.

```bash
kubectl get databaseserver my-plane-db -n my-plane-ns -o yaml
```

If `my-backup-bucket` is missing or disappears, the server reports `InvalidReference`. Restore the `ObjectStorageConfig` in `my-plane-ns` or select another allowed bucket.

Wait for both `Ready=True` and `ArchiveReady=True` with reason `Healthy` on the current server generation. Check that `status.reachableFrom` shows a time for the new archive. The first base backup must finish before the archive can serve a restore.

After changing buckets, verify that a full backup started after the switch and reached the new bucket. A backup already running at the switch can finish in the old bucket.

If storage disappears, `ArchiveReady` and the recovery window can still show the last successful backup. Always check `Ready` too. A completed `DatabaseBackup` only covers one database. Neither that dump nor an archive with reason `Disabled` or `ArchiveFailing` proves continuous backups are working. See [Readiness of the archive](databaseserver.md#readiness-of-the-archive).

## Access

With an option of the section `access`, the plugin reports one host, and the plane gets its URLs on that host. For the host `plane.example.com`:

| Field of the `CamundaManagementCluster` | URL |
| --- | --- |
| `spec.identityProvider.keycloak.externalUrl` | `https://plane.example.com/auth` |
| `spec.identity.externalUrl` | `https://plane.example.com/identity` |
| `spec.console.externalUrl` | `https://plane.example.com/console` |
| `spec.webModeler.externalUrl` | `https://plane.example.com/modeler` |
| `spec.webModeler.websocketsExternalUrl` | `https://plane.example.com/modeler-ws` |
| `spec.hub.externalUrl` | `https://plane.example.com/hub` |
| `spec.hub.websocketsExternalUrl` | `https://plane.example.com/hub-ws` |

A URL is set only for a component that the plane runs. With an option of `access`, the claim must not set a URL in `spec.management`. Such a claim is refused with `SlotConflict`, and the message names the field.

Without an option of `access`, the claim sets each URL that the plane needs in `spec.management`. The plane needs the Identity URL, and the Keycloak URL in the `keycloak` mode. It also needs the URL of Console, and both URLs of Web Modeler or of Hub, while the plane runs that component. A claim that leaves one of them empty is refused with `MissingInput`, and the message names each missing field:

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: CamundaManagementClusterClaim
metadata:
  name: my-plane
  namespace: my-plane-ns
spec:
  management:
    identity:
      externalUrl: https://plane.example.com/identity
      # ... the rest of identity
    console:
      externalUrl: https://plane.example.com/console
  # ... the rest of your claim
```

## Versions

Set `spec.releaseRef` to a [CamundaManagementRelease](camundamanagementrelease.md). Find the allowed names and the default for the namespace of the claim.

```bash
env=$(kubectl get namespace my-plane-ns -o jsonpath='{.metadata.labels.fleet\.camunda\.io/environment}')
kubectl get environment "$env" -o jsonpath='{.spec.managementReleases}{"\n"}'
kubectl get camundamanagementrelease plane-8-9 -o yaml
```

Omit `releaseRef` to follow the current default. A change to that default moves the claim. Without either value the claim reports `MissingInput`. The environments the plane serves have no say in this choice.

The claim passes the release name to the plane. It also supplies `releaseRef` to registrations that declare this string parameter. The built-in `management-database-server` takes the initial PostgreSQL major from `spec.databaseServer.version` of the release. Later release edits leave the saved major unchanged. The existing database option leaves that decision to the database owner.

The alpha claim no longer accepts inline `spec.versions`. Recreate old claims with the new field. Check the [deletion policy](#deletion) first to protect the databases. Only a direct plane can override app versions. See [Confirm a downgrade](camundamanagementrelease.md#confirm-a-downgrade) before selecting lower versions.

## Hub

On Camunda 8.10, Hub replaces Console and Web Modeler. Set `management.hub` and select a release with Hub, and remove `console` and `webModeler`. Management Identity must also be on 8.10:

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: CamundaManagementClusterClaim
metadata:
  name: my-plane
  namespace: my-plane-ns
spec:
  management:
    hub:
      mail:
        smtpHost: smtp.example.com
        fromAddress: hub@example.com
    # ... the rest of management
  releaseRef: plane-8-10
  # ... the rest of your claim
```

The plane gets `spec.hub`. The API server refuses a claim that sets `hub` next to `console` or `webModeler`. If the claim keeps `console` or `webModeler` on 8.10, check the plane's `Ready` condition. A release that omits the app version gives `InvalidReference`. If it includes the version, the incompatible app gives `UnsupportedVersion`. In either case, replace the old apps with `spec.management.hub` on the claim.

Hub uses the management database of Web Modeler. When a claim moves from `webModeler` to `hub`, the request keeps the same database list, and Hub gets the `DatabaseConfig` that Web Modeler used. On a plane that runs Hub, that database still carries the name of Web Modeler, for example the `Database` `my-plane-web-modeler`.

The plane migrates the database of Hub as [Move from Web Modeler to Hub](camundamanagementcluster.md#move-from-web-modeler-to-hub) describes. Hub always starts as one migration pod on a database with no completed migration, also on a new plane. A plane that ran Web Modeler waits for a backup of that database first, with `HubReady` reason `AwaitingBackup`.

Set the annotation of that step on the `CamundaManagementCluster` `my-plane`, not on the claim. The claim keeps an annotation that you set on the plane:

```bash
kubectl annotate camundamanagementcluster my-plane -n my-plane-ns camunda.io/hub-migration-backup-taken=true
```

## Identity mode

`spec.management.identityProvider` holds one of `keycloak`, `externalKeycloak`, or `oidc`. A change of the mode goes to the plane, and the `databases` parameter follows it. See [Change the identity provider](camundamanagementcluster.md#change-the-identity-provider) for what the plane does then.

## The plane

The claim creates a `CamundaManagementCluster` named `<claim>` once its requests supply the required outputs. Before creation or a release move, the database request must also report `Ready=True` for its current settings. The `Ready` condition must report the current request generation in `observedGeneration`.

To stop the current plane, set `spec.suspend: true` on the claim. This works even when release or namespace checks fail or the database refuses a move. The plane keeps its release and app settings until the checks pass.

The plane gets these fields from the claim:

| Field of the `CamundaManagementCluster` | Value |
| --- | --- |
| `spec.platformConfigRef` | `spec.platformConfigRef` of the claim, or that of the `Environment` |
| `spec.namespaceSelector` | `spec.environments`, see [Served environments](#served-environments) |
| `spec.clusterSelector`, `spec.suspend`, `spec.managementAuthConfigName` | the same fields of the claim |
| `spec.identityProvider`, `spec.identity`, `spec.console`, `spec.webModeler`, `spec.hub` | `spec.management` of the claim |
| `spec.releaseRef` | The claim selection or the management release default of its namespace |
| every `databaseConfigRef` | the outputs of `management-database` |
| every `externalUrl` | the outputs of `access`, or `spec.management` |

When a request loses an output after the plane exists, the plane keeps the last value of that field. The plane carries the label `fleet.camunda.io/claim` and an owner reference to the claim. A field that the claim does not set stays free for another writer. A `CamundaManagementCluster` of the same name that another owner controls stays as it is.

## Deletion

`spec.deletionPolicy` says what the plugins do with the resources that they created for the claim. `Delete` deletes them. `Orphan` keeps them. The policy goes to every request of the claim. The deletion of a `Database` keeps the data on its server, and the deletion of a `DatabaseServer` erases it. See [Database](database.md#deletion) and [DatabaseServer](databaseserver.md).

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: CamundaManagementClusterClaim
metadata:
  name: my-plane
  namespace: my-plane-ns
spec:
  deletionPolicy: Orphan
  # ... the rest of your claim
```

Without `spec.deletionPolicy`, the claim uses the default that it recorded from its `Environment` at creation, or `Delete`. When the policy is `Orphan` and a selected registration does not list `Orphan` in `spec.deletionPolicies`, the claim is refused with `NotAllowed`, and it creates nothing. When you delete such a claim, it deletes nothing and stays, and `Ready` is `False` with reason `NotAllowed`. To continue the deletion, set `spec.deletionPolicy: Delete`.

The claim gives a change of its policy to its requests also while `Ready` reports a failed check, such as `InvalidReference`. It does not give them an `Orphan` policy that a selected registration does not support, or while a selected registration does not exist. `Ready` then has reason `NotAllowed`, and the requests keep the policy that they had. A delete with foreground propagation, as some GitOps tools send, can delete the requests before the claim starts its deletion. Each request then uses the policy that it has at that time. So a request that still has `Delete` deletes the resources of its plugin.

The claim always deletes the `CamundaManagementCluster` `<claim>` first. Then it deletes the requests. The claim stays until each plugin deleted or kept the resources of its request. While the claim waits, `Ready` is `False` with reason `Deleting`, and the message names each object that is still there. Read it with `kubectl get camundamanagementclusterclaim my-plane -n my-plane-ns -o yaml`.

## Status

`Ready` is `False` with a reason of the check of the claim when that check fails. The claim then creates nothing. It only gives its deletion policy to its requests, as [Deletion](#deletion) describes. It also adds the finalizer `fleet.camunda.io/cleanup` back if someone removed it:

| Reason | Meaning | What to do |
| --- | --- | --- |
| `NoEnvironment` | The namespace has no label `fleet.camunda.io/environment`, and an `Environment` exists. | Label the namespace. |
| `UnknownEnvironment` | The label names no `Environment`. | Create the `Environment`, or fix the label. |
| `InvalidReference` | An entry of `spec.environments`, the platform config, a section, or a registration does not exist. The message names each one. | Create the object, or fix the name. |
| `NotAllowed` | The `Environment` does not allow the new release, the class of the built-in PostgreSQL or a registration, or a required section has no option. A parameter is not claim-editable, or it is not a JSON object. A selected section does not apply to a plane claim. A selected registration does not serve its section. The deletion policy is `Orphan`, and a selected registration does not list `Orphan`. After the claim recorded its policy, the same holds for a selected registration that does not exist. The message names the value. | Pick an allowed value, or change the `Environment`. For `Orphan`, set `spec.deletionPolicy: Delete`, or pick a registration that supports `Orphan`. |
| `SlotConflict` | `spec.management` sets a URL, and the claim selects an option of `access`. | Remove the URL from the claim. |
| `MissingInput` | The claim lacks a `management-database` option, a release or a platform config. A claim without an `access` option also needs every URL. An option can also need an output of a section without an option. The message says which. | Select the option, set `spec.platformConfigRef`, or set the URLs that the message names. |
| `WiringCycle` | The options read the outputs of each other in a cycle. The message names the sections. | Pick other options. |

A refused claim keeps the requests and the plane that it created before. The claim checks itself again when the namespace, an `Environment`, a management release, the platform config, a section, or a registration changes.

When the check passes, the claim reports two conditions.

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `RequestsReady` | `OperationPending` | A plugin has not reported the outputs of its request. The message names the section. | Read the status of the request with `kubectl get pluginrequest <name> -o yaml`, with the name from `status.requests`. |
| `RequestsReady` | `Blocked` | A request waits for the outputs of another section, or another owner controls it. The message says which. | Wait, or rename one of the two claims. |
| `RequestsReady` | `Healthy` | The request of each option reports its outputs. | Nothing. |
| `ManagementClusterReady` | `PrerequisiteNotMet` | The plane waits for `RequestsReady`. | See `RequestsReady`. |
| `ManagementClusterReady` | `Creating`, `Updating`, `Failing`, `Degraded`, `Down` | The `CamundaManagementCluster` is not ready. The message holds its `Ready` reason and message, as `<Reason>: <Message>`. | See [CamundaManagementCluster](camundamanagementcluster.md#status). |
| `ManagementClusterReady` | `Blocked` | A component that you turned on waits for its database, or another owner controls a plane of this name. The message says which. | For a database, wait. For another owner, delete that plane, or rename the claim. |
| `ManagementClusterReady` | `Error` | The API server refused the `CamundaManagementCluster`. The message holds its answer. | Correct the claim. |
| `ManagementClusterReady` | `Healthy` | The plane is ready. | Nothing. |

If either condition blocks the claim, `Ready` takes its reason. The message starts with `requests:` or `managementcluster:`.

Even when both conditions are `True`, the database request can report `Ready=False`. The claim then reports the reason and message from the request. For `VersionChangeRefused`, check `spec.version` on the [DatabaseServer](databaseserver.md#the-postgresql-version). A release edit cannot change the saved major.

An access plugin can publish its outputs before the plane has endpoints. The claim uses those outputs to update the plane while the plugin waits for the endpoints.

```yaml
status:
  observedGeneration: 1
  environment: production
  conditions:
    - type: RequestsReady
      status: "True"
      reason: Healthy
      observedGeneration: 1
    - type: ManagementClusterReady
      status: "False"
      reason: Creating
      message: 'Creating: Management Identity is starting'
      observedGeneration: 1
    - type: Ready
      status: "False"
      reason: Creating
      message: 'managementcluster: Creating: Management Identity is starting'
      observedGeneration: 1
  managementCluster:
    name: my-plane
  requests:
    - name: my-plane-management-database
      section: management-database
      registration: management-database-server
      outputsReady: "True"
      ready: "True"
```

While the claim is deleted, `Ready` is `False` with reason `Deleting`, or with reason `NotAllowed` for an `Orphan` policy that a registration does not support. See [Deletion](#deletion).

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: Deleting
      message: 'The claim is deleted after these objects are gone: PluginRequest my-plane-access'
      observedGeneration: 2
```

`status.requests` lists one item for each option, in the order of `spec.plugins`. `status.managementCluster.name` names the `CamundaManagementCluster` once the claim controls it.

`kubectl get camundamanagementclusterclaims` shows `Ready`, the reason, the plane, and the age. `-o wide` adds the environments.

## Fields

The [API reference](api-reference.md#camundamanagementclusterclaim) lists every field of `CamundaManagementClusterClaim`, with its type, whether it is required, its default, and its validation.

## Validation rules

The API server refuses a claim when:

- The name is not a DNS-1035 label of at most 40 characters: `metadata.name must be a DNS-1035 label of at most 40 characters, because the claim adds a suffix to it in the names of the resources that it writes`.
- An update adds, removes, or changes a section or a registration of `spec.plugins`: `sections and their registrations are fixed after creation`.
- `management.hub` is set next to `management.console` or `management.webModeler`: `hub replaces console and webModeler; remove them`.
- `spec.management` breaks a rule of the `CamundaManagementCluster`, for example `exactly one identity provider: keycloak, externalKeycloak, or oidc`.

## A production-shaped example

Create the [8.9 management release](camundamanagementrelease.md#create-a-release) first. Allow `plane-8-9` in the environment of `my-plane-ns`. This claim uses the Keycloak and PostgreSQL versions from that release.

```yaml
apiVersion: fleet.camunda.io/v1alpha1
kind: CamundaManagementClusterClaim
metadata:
  name: my-plane
  namespace: my-plane-ns
spec:
  environments:
    - production
    - staging
  clusterSelector: {}
  deletionPolicy: Orphan
  management:
    identityProvider:
      keycloak:
        replicas: 2
    identity:
      admin:
        username: admin
        email: admin@example.com
    console: {}
    webModeler:
      mail:
        smtpHost: smtp.example.com
        fromAddress: modeler@example.com
  releaseRef: plane-8-9
  plugins:
    - section: management-database
      registration: management-database-server
      parameters:
        class: cloudnative-pg
        overrides:
          size:
            resources:
              requests:
                cpu: 500m
                memory: 1Gi
          storageSize: 20Gi
    - section: access
      registration: my-access-plugin
```

## Related

- [Environment](environment.md): the policy of the claims of a namespace.
- [PluginRequest](pluginrequest.md): the request that the claim creates for each option.
- [CamundaManagementCluster](camundamanagementcluster.md): the plane that the claim creates.
- [CamundaClusterClaim](camundaclusterclaim.md): the claim of a cluster.
- [Claims guide](../guides/claims.md): create a plane from a claim, step by step.
