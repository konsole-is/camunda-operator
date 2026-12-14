# PluginRequest

A `PluginRequest` asks a plugin for the resources of one section of a claim. A claim writes one request for each option that it selects, for example the request `orders-backup-storage` of the claim `orders`. The plugin that serves the [PluginRegistration](pluginregistration.md) of the option writes the status: its outputs, its health, and the resources that it made.

`PluginRequest` is namespaced. It lives in the namespace of its claim. It is an alpha API in the group `plugins.camunda.io/v1alpha1`, and its fields can change in a later release.

The smallest request:

```yaml
apiVersion: plugins.camunda.io/v1alpha1
kind: PluginRequest
metadata:
  name: orders-backup-storage
  namespace: my-cluster-ns
spec:
  section: backup-storage
  registration: s3-backup-bucket
  claimRef:
    kind: CamundaClusterClaim
    name: orders
  target:
    kind: CamundaCluster
    name: orders
  deletionPolicy: Delete
```

```mermaid
graph LR
    PQ[PluginRequest] -.->|section| PS[PluginSection]
    PQ -.->|registration| PR[PluginRegistration]
    PQ -.->|target| CC[CamundaCluster]
    PQ -->|"creates (by the plugin)"| G[Grant]
```

## Labels

Each request carries three labels that you can select on:

| Label | Value |
| --- | --- |
| `plugins.camunda.io/section` | The name of the section. |
| `plugins.camunda.io/registration` | The name of the registration. |
| `fleet.camunda.io/claim` | The name of the claim. |

To list the requests of one claim:

```bash
kubectl get pluginrequests -n my-cluster-ns -l fleet.camunda.io/claim=orders
```

Each resource that a plugin writes for a request carries the labels `plugins.camunda.io/registration` and `plugins.camunda.io/request`. A namespaced resource also has an owner reference to the request. A cluster-scoped resource has no owner reference, so its labels are the only link to the request. The request itself has an owner reference to its claim, with `controller: true`.

A cluster-scoped resource, for example a StorageClass, also carries the label `plugins.camunda.io/request-namespace` with the namespace of the request. Two claims with the same name in two namespaces each get their own cluster-scoped resources, and this label tells them apart.

To list the StorageClasses of one request:

```bash
kubectl get storageclasses -l plugins.camunda.io/request=orders-backup-storage,plugins.camunda.io/request-namespace=my-cluster-ns
```

## Name

The claim names each request `<claim>-<section>`, for example `orders-backup-storage`. In a section with `selection: Many`, the claim writes one request for each option, and the name is `<claim>-<section>-<registration>`. Use these names to find a request:

```bash
kubectl get pluginrequest orders-backup-storage -n my-cluster-ns
```

A name longer than 63 characters is cut to at most 54 characters. It then ends in `-` and 8 hexadecimal characters of a hash of the full name.

When two selections of a claim give the same request name, the claim is refused. Its `Ready` condition is `False` with reason `NotAllowed`, and the message is one of these:

- Two options in a section that takes one: `section "<section>" takes one option, and the claim selects "<a>" and "<b>"`.
- Two selections in different sections: `the selections <section>/<registration> and <section>/<registration> get the same request name "<name>"`.

The selections of a claim do not change after creation. Delete the claim, and create it again with other options.

## Target

`spec.target` names the resource that the request serves, and the ServiceAccount that gets the access of the plugin. A plugin grants its cloud access to `target.serviceAccountName`, and to each name in `target.additionalServiceAccounts`. The claim writes the target:

| Claim | `target.kind` | `target.serviceAccountName` |
| --- | --- | --- |
| [CamundaClusterClaim](camundaclusterclaim.md) `orders` | `CamundaCluster` | `orders-camunda`, the account of every pod of the cluster except the connectors. A section with the slot `connectorsIdentity` targets `orders-connectors`. |
| [CamundaManagementClusterClaim](camundamanagementclusterclaim.md) `my-plane` | `CamundaManagementCluster` | `my-plane-management`, the account of every workload of the plane. |

Only the request of the section with the slot `workloadIdentity`, the core section `cloud-identity`, gets `target.additionalServiceAccounts`. The list holds the ServiceAccounts of the built-in storage that the claim selects: `<claim>-es-es` for `elasticsearch`, `<claim>-search-es` for `search-server`, and `<claim>-pg-postgres` for `database-server`. The plugin of `cloud-identity` trusts these accounts too, so that Elasticsearch or PostgreSQL can write to the backup bucket.

A component of a management plane with a `serviceAccount` block of its own does not get this access. See [ServiceAccounts](camundamanagementcluster.md#serviceaccounts).

## Outputs

`status.outputs` holds the values that the plugin publishes for the request, by output key. Read them only when the condition `OutputsReady` is `True` and its `observedGeneration` equals `metadata.generation`. Before that, the outputs can belong to an older spec.

The outputs hold a value for each output of the section, and no output has an empty value. The built-in registrations of the section `management-database` are the exception: `existing-database-configs` and `management-database-server` publish only the outputs of the components that the parameters name.

## Deletion

`spec.deletionPolicy` says what the plugin does with the resources of the request when the request is deleted:

- `Delete`: the plugin deletes the resources that it wrote for the request.
- `Orphan`: the plugin keeps the resources. A namespaced resource loses its owner reference to the request and keeps its labels. `status.resources[].onOrphan` says, for each resource, whether it is `Kept` or `Deleted` with this policy.

With both policies, the plugin deletes a route to a Service that no longer exists.

The plugin adds the finalizer `plugins.camunda.io/cleanup` to the request before it writes the first resource for it. It removes the finalizer after it applied the policy, and the request then goes away. If the plugin is not running, the request stays in `Terminating` with this finalizer. Start the plugin again, and the deletion completes.

A claim gives each of its requests the deletion policy of the claim. This is `spec.deletionPolicy` of the claim, else the deletion default that the claim recorded from its `Environment`, else `Delete`. The claim deletes its requests last, after the other resources that it generated are gone. See [Deletion](camundaclusterclaim.md#deletion) of the claim.

When the policy is `Orphan` and a selected registration does not list `Orphan` in `spec.deletionPolicies`, the claim deletes nothing. Its `Ready` condition is `False` with reason `NotAllowed`:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: NotAllowed
      message: 'the deletion policy is Orphan, and these registrations do not support it: PluginRegistration "s3-backup-bucket" of section "backup-storage"'
```

Set `spec.deletionPolicy: Delete` on the claim, or install a version of the plugin that supports `Orphan`.

## Built-in requests

The operator serves the requests of eight [built-in registrations](pluginregistration.md#built-in-registrations):

| Registration | Parameters | Inputs | Outputs |
| --- | --- | --- | --- |
| `search-server` | `class` (required), `releaseRef` (required), `engine`, `size`, `instances`, `storageSize`, `overrides`: `size`, `instances`, `storageSize` | `storageClassName`, `objectStorageConfig`, `serviceAccountAnnotations` | `storage`, with `search` |
| `elasticsearch` | `preset` (required), `releaseRef` (required), `overrides`: `replicas`, `resources`, `storageSize`, `scheduling`, `podLabels` | `storageClassName`, `objectStorageConfig`, `serviceAccountAnnotations` | `storage`, with `search` |
| `database-server` | `class` (required), `releaseRef` (required), `size`, `instances`, `storageSize`, `retentionDays`, `parameters`, `overrides`: `size`, `instances`, `storageSize`, `retentionDays`, `parameters` | `storageClassName`, `objectStorageConfig`, `serviceAccountAnnotations` | `storage`, with `database` |
| `existing-object-storage` | `name` (required): an `ObjectStorageConfig` | none | `objectStorageConfig` |
| `existing-search` | `name` (required): a `SearchConfig` | none | `storage`, with `search` |
| `existing-database` | `name` (required): a `DatabaseConfig` | none | `storage`, with `database` |
| `existing-database-configs` | `keycloak`, `identity`, `webModeler`: `DatabaseConfig` names, `databases` | none | `keycloakDatabaseConfig`, `identityDatabaseConfig`, `webModelerDatabaseConfig`, one for each name that you set for a listed component |
| `management-database-server` | `class` (required), `version`, `databases`, `size`, `instances`, `storageSize`, `parameters`, `overrides`: `size`, `instances`, `storageSize`, `parameters` | `storageClassName` | `keycloakDatabaseConfig`, `identityDatabaseConfig`, `webModelerDatabaseConfig`, one for each listed component |

The operator serves a request only when its label `plugins.camunda.io/registration` and `spec.registration` name the same built-in registration. A request that already holds the finalizer `plugins.camunda.io/cleanup` stays served after a change of the label, so that its deletion completes.

A built-in request waits until its registration is `Ready` at the current generation of the registration. Until then, the operator does not change the status of the request. A deletion does not wait.

If the parameters do not pass the schema of the registration, for example without a required field, `OutputsReady` and `Ready` are `False` with reason `InvalidParameters`. The message names each field that fails.

Each object that the operator creates for a built-in request has these labels:

| Label | Value |
| --- | --- |
| `plugins.camunda.io/registration` | The name of the registration, for example `elasticsearch`. |
| `plugins.camunda.io/request` | The name of the request. |
| `app.kubernetes.io/managed-by` | `camunda-operator` |

### Existing resources

The three `existing-*` registrations point a section at a contract that is already in the namespace of the claim. The claim writes the request. A request for the bucket `my-backup-bucket`:

```yaml
apiVersion: plugins.camunda.io/v1alpha1
kind: PluginRequest
metadata:
  name: orders-backup-storage
  namespace: my-cluster-ns
  labels:
    plugins.camunda.io/section: backup-storage
    plugins.camunda.io/registration: existing-object-storage
    fleet.camunda.io/claim: orders
spec:
  section: backup-storage
  registration: existing-object-storage
  parameters:
    name: my-backup-bucket
  # ... the rest of your request
```

The outputs hold the names of the contracts. `OutputsReady` turns `True` when every named contract exists, and `Ready` follows `OutputsReady`. The first item of `summary` names the contract and says if its `Ready` condition is `True`:

```yaml
status:
  observedGeneration: 1
  conditions:
    - type: OutputsReady
      status: "True"
      reason: Healthy
      message: Component is healthy.
      observedGeneration: 1
    - type: Ready
      status: "True"
      reason: Healthy
      message: "outputs: Component is healthy."
      observedGeneration: 1
  outputs:
    objectStorageConfig: my-backup-bucket
  summary:
    - label: ObjectStorageConfig
      value: my-backup-bucket, Ready
      severity: Info
  summaryTime: "2026-10-19T09:00:00Z"
```

If the contract exists and its `Ready` condition is not `True`, the value is `my-backup-bucket, not Ready` with the `Warning` severity. If the contract has a `Ready` reason, the value adds it, for example `my-backup-bucket, not Ready (MissingSecret)`.

While a named contract does not exist, `OutputsReady` and `Ready` are `False` with reason `Blocked`, and the message names the contract. The summary value ends in `waiting`. Create the contract, or correct the name in the claim. If a contract is deleted later, the request removes its outputs and reports `Blocked` again until the contract is back.

```yaml
status:
  conditions:
    - type: OutputsReady
      status: "False"
      reason: Blocked
      message: waiting for core.camunda.io/v1/ObjectStorageConfig/my-cluster-ns/my-backup-bucket
      observedGeneration: 1
    - type: Ready
      status: "False"
      reason: Blocked
      message: "outputs: waiting for core.camunda.io/v1/ObjectStorageConfig/my-cluster-ns/my-backup-bucket"
      observedGeneration: 1
  summary:
    - label: ObjectStorageConfig
      value: my-backup-bucket, waiting
      severity: Warning
```

`existing-database-configs` reads only the names of the components that `databases` lists. A management plane claim sets `databases` to the components of its plane that need a database. See [Databases](camundamanagementclusterclaim.md#databases). For example, a plane with the `oidc` or `externalKeycloak` identity provider does not list `keycloak`. The request then ignores a Keycloak name that the policy of the `Environment` gives. Without `databases`, the request reads each name that it holds.

Two names that the request reads must be different. Otherwise the operator refuses the request with reason `InvalidParameters`, and the message names both fields.

When the claim or you delete the request, the contracts stay, with both deletion policies. The request goes away at once.

### Search server

A request of `search-server` runs a search server as the secondary storage of the claim `<claim>`. The claim writes the request, and fills `releaseRef` with the `CamundaRelease` of the claim. A request of the claim `orders`:

```yaml
apiVersion: plugins.camunda.io/v1alpha1
kind: PluginRequest
metadata:
  name: orders-secondary-storage
  namespace: my-cluster-ns
  labels:
    plugins.camunda.io/section: secondary-storage
    plugins.camunda.io/registration: search-server
    fleet.camunda.io/claim: orders
spec:
  section: secondary-storage
  registration: search-server
  claimRef:
    kind: CamundaClusterClaim
    name: orders
  parameters:
    class: eck
    releaseRef: camunda-8-10
    engine: elasticsearch
    size:
      resources:
        requests:
          cpu: "1"
          memory: 2Gi
    storageSize: 50Gi
    overrides:
      instances: 3
  inputs:
    storageClassName: encrypted
    objectStorageConfig: orders-backup
  # ... the rest of your request
```

The operator applies the [SearchServer](searchserver.md) `<claim>-search`, here `orders-search`, in the namespace of the request. The server is of the [SearchServerClass](searchserverclass.md) that `class` names, and takes the version of its engine from the release. Without `engine`, the engine is `elasticsearch`. `size`, `instances`, and `storageSize` set `spec.size`, `spec.instances`, and `spec.storage.size` of the server. Each field in `overrides` replaces the parameter of the same name. The server publishes the `SearchConfig` `<claim>-search`, and the output `storage` names it as `{"search":"<claim>-search"}`. The server has the [labels of a built-in request](#built-in-requests).

The inputs come from other sections of the claim:

- `storageClassName` sets `spec.storage.className` of the server.
- `objectStorageConfig` names the bucket of the [snapshot repository](searchserver.md#snapshot-repository), in `spec.backupStorage.objectStorageRef`.
- `serviceAccountAnnotations` is a JSON object of strings. The ServiceAccount `<claim>-search-es` of the server gets these annotations, for workload identity to the bucket.

If a parameter does not fit its field, `Ready` is `False` with reason `InvalidParameters`, and the message is `spec.parameters.<key> does not decode: ...`. A size that the server refuses gives the same reason.

A claim name of more than 29 characters gives `InvalidParameters` too. See [Plugin requests](camundaclusterclaim.md#plugin-requests) of the claim.

`status.resources` lists the server, and `status.podSelector` selects its pods:

```yaml
status:
  outputs:
    storage: '{"search":"orders-search"}'
  summary:
    - label: SearchServer
      value: orders-search, Elasticsearch 9.4.10, Ready
      severity: Info
    - label: Disk
      value: 50Gi per node
      severity: Info
  resources:
    - kind: SearchServer
      name: orders-search
      onOrphan: Kept
  podSelector:
    matchLabels:
      camunda.io/search-server: orders-search
```

The first item takes one of these values:

| Value | When |
| --- | --- |
| `orders-search, Elasticsearch 9.4.10, Ready` | The server is `Ready` and reports its version. |
| `orders-search, Ready` | The server is `Ready` and reports no version. |
| `orders-search, updating` | The server has not reported on its current spec. |
| `orders-search, not Ready (<reason>)` | The server is not `Ready`. Without a reason, the value is `orders-search, not Ready`. |
| `orders-search, waiting` | The server does not exist. |

The `Disk` item appears once the server has a data volume. It shows the size of the largest volume.

The class and the StorageClass of a server cannot change, and its storage size only grows. When the request asks for another value, or for none, the server keeps its value. The summary then has a `Warning` item. The item of a class reads `class large is not used: the server keeps the class eck, which cannot change`.

When the claim or you delete the request, the deletion policy applies to the server:

- `Delete` deletes the `SearchServer` when the request owns it.
- `Orphan` keeps the `SearchServer` and its data, without the owner reference to the request.

### Elasticsearch

A request of `elasticsearch` runs an Elasticsearch cluster for the claim `<claim>`. The claim writes the request, and fills `releaseRef` with the `CamundaRelease` of the claim. A request of the claim `orders`:

```yaml
apiVersion: plugins.camunda.io/v1alpha1
kind: PluginRequest
metadata:
  name: orders-secondary-storage
  namespace: my-cluster-ns
  labels:
    plugins.camunda.io/section: secondary-storage
    plugins.camunda.io/registration: elasticsearch
    fleet.camunda.io/claim: orders
spec:
  section: secondary-storage
  registration: elasticsearch
  claimRef:
    kind: CamundaClusterClaim
    name: orders
  parameters:
    preset: small
    releaseRef: camunda-8-10
    overrides:
      replicas: 5
      storageSize: 80Gi
  inputs:
    storageClassName: encrypted
    objectStorageConfig: orders-backup
  # ... the rest of your request
```

The operator creates the [ElasticsearchCluster](elasticsearchcluster.md) `<claim>-es`, here `orders-es`, in the namespace of the request. It starts from the `ElasticsearchClusterPreset` that `preset` names and takes its Elasticsearch version from the release. Each field in `overrides` replaces the value of the preset for that field. The cluster publishes the `SearchConfig` `<claim>-es`, and the output `storage` names it as `{"search":"<claim>-es"}`. The cluster has the [labels of a built-in request](#built-in-requests).

The inputs come from other sections of the claim. Each input is optional:

- `storageClassName` sets the StorageClass of the data volumes. Without it, the preset decides.
- `objectStorageConfig` names the bucket of the snapshot repository. Without it, the preset decides.
- `serviceAccountAnnotations` is a JSON object of strings. The ServiceAccount `<claim>-es-es` of the Elasticsearch pods gets these annotations, for workload identity to the bucket.

With `objectStorageConfig` or `serviceAccountAnnotations`, the ServiceAccount of the pods is always `<claim>-es-es`, and the operator creates it. This replaces the ServiceAccount settings of the preset. Without both inputs, the preset decides the ServiceAccount. If `serviceAccountAnnotations` is not a JSON object of strings, `Ready` is `False` with reason `InvalidParameters`. An override that does not fit the field of the `ElasticsearchCluster`, or a field that the override does not know, gives the same reason.

`OutputsReady` turns `True` when the `SearchConfig` exists. `Ready` follows the `Ready` condition of the `ElasticsearchCluster`. `status.resources` lists the cluster, and `status.podSelector` selects its pods:

```yaml
status:
  conditions:
    - type: OutputsReady
      status: "True"
      reason: Healthy
      message: Component is healthy.
      observedGeneration: 1
    - type: Ready
      status: "True"
      reason: Healthy
      message: "backing: Component is healthy."
      observedGeneration: 1
  outputs:
    storage: '{"search":"orders-es"}'
  summary:
    - label: Elasticsearch
      value: Ready, 5 nodes
      severity: Info
    - label: Disk
      value: 80Gi per node
      severity: Info
  resources:
    - kind: ElasticsearchCluster
      name: orders-es
      onOrphan: Kept
  podSelector:
    matchLabels:
      camunda.io/elasticsearch-cluster: orders-es
```

The first summary item counts the nodes by their data volumes. While the cluster is not `Ready`, its value is `not Ready (<reason>), <n> nodes` with the `Warning` severity, or `not Ready, <n> nodes` when the cluster reports no reason. While the cluster has not yet reported on its current spec, the value is `updating, <n> nodes`, also with `Warning`. Right after the request is created, the value is `waiting`, also with `Warning`.

The storage size only grows. If `overrides.storageSize` is smaller than the size of the cluster, the cluster keeps its size, and the summary has a `Warning` item:

```yaml
status:
  summary:
    - label: Storage size
      value: Storage size 20Gi is smaller than 50Gi, kept 50Gi
      severity: Warning
```

Without `overrides.storageSize`, the size of the preset applies. If that size is smaller than the size of the cluster, the volumes keep their size, and the `ElasticsearchCluster` records a `StorageShrinkIgnored` event.

When the claim or you delete the request, the deletion policy applies to the cluster:

- `Delete` deletes the `ElasticsearchCluster`, and the request goes away after the cluster. A cluster of that name that the request does not own stays.
- `Orphan` keeps the `ElasticsearchCluster` with its data and its labels, without the owner reference to the request. The request goes away when the owner reference is gone.

### PostgreSQL

A request of `database-server` runs a PostgreSQL server and one database as the secondary storage of the claim `<claim>`. The claim writes the request, and fills `releaseRef` with the `CamundaRelease` of the claim. A request of the claim `orders`:

```yaml
apiVersion: plugins.camunda.io/v1alpha1
kind: PluginRequest
metadata:
  name: orders-secondary-storage
  namespace: my-cluster-ns
  labels:
    plugins.camunda.io/section: secondary-storage
    plugins.camunda.io/registration: database-server
    fleet.camunda.io/claim: orders
spec:
  section: secondary-storage
  registration: database-server
  claimRef:
    kind: CamundaClusterClaim
    name: orders
  parameters:
    class: cloudnative-pg
    releaseRef: camunda-8-10
    size:
      resources:
        requests:
          cpu: "1"
          memory: 2Gi
    storageSize: 20Gi
    retentionDays: 7
    overrides:
      instances: 2
      storageSize: 30Gi
  inputs:
    storageClassName: encrypted
    objectStorageConfig: orders-backup
  # ... the rest of your request
```

The operator applies two objects in the namespace of the request:

| Object | Name | What it publishes |
| --- | --- | --- |
| [`DatabaseServer`](databaseserver.md) | `<claim>-pg`, here `orders-pg` | The `DatabaseServerConfig` `<claim>-pg` |
| [`Database`](database.md) | `<claim>`, here `orders`, with the logical database `camunda` | The `DatabaseConfig` `<claim>` |

The server is of the [DatabaseServerClass](databaseserverclass.md) that `class` names, and takes its PostgreSQL major version from the release. The class `cloudnative-pg` needs `size`, with `resources`, and `storageSize`. `size`, `instances`, and `storageSize` set `spec.size`, `spec.instances`, and `spec.storage.size` of the server. Each field in `overrides` replaces the parameter of the same name. `parameters` and `overrides.parameters` set the [PostgreSQL parameters](databaseserver.md#postgresql-parameters) of the server, as described in [PostgreSQL parameters of a built-in server](#postgresql-parameters-of-a-built-in-server). The output `storage` names the `DatabaseConfig` `<claim>` as `{"database":"<claim>"}`. Both objects have the [labels of a built-in request](#built-in-requests).

The inputs come from other sections of the claim. Each input is optional:

- `storageClassName` sets `spec.storage.className` of the server. Without it, the class of the server decides.
- `objectStorageConfig` names the bucket of the point-in-time recovery of the server. With `retentionDays`, the server gets `spec.pitr` and `spec.backupStorage`. Without `retentionDays`, the operator does not use the bucket. The summary then has a `Warning` item with the label `Backup storage`, for example `orders-backup is not used: the registration sets no retentionDays`.
- `serviceAccountAnnotations` is a JSON object of strings. The ServiceAccount `<claim>-pg-postgres` of the server gets these annotations, for workload identity to the bucket.

If `serviceAccountAnnotations` is not a JSON object of strings, `Ready` is `False` with reason `InvalidParameters`. A parameter that does not fit the field of the `DatabaseServer`, or a field that the schema does not know, gives the same reason.

`OutputsReady` turns `True` when the `DatabaseConfig` exists. `Ready` follows the `Ready` conditions of the `DatabaseServer` and the `Database`. `status.resources` lists both objects, and `status.podSelector` selects the pods of the server:

```yaml
status:
  conditions:
    - type: OutputsReady
      status: "True"
      reason: Healthy
      message: Component is healthy.
      observedGeneration: 1
    - type: Ready
      status: "True"
      reason: Healthy
      message: "backing: Component is healthy."
      observedGeneration: 1
  outputs:
    storage: '{"database":"orders"}'
  summary:
    - label: DatabaseServer
      value: orders-pg, PostgreSQL 17, Ready
      severity: Info
    - label: Database
      value: orders, Ready
      severity: Info
  resources:
    - kind: DatabaseServer
      name: orders-pg
      onOrphan: Kept
    - kind: Database
      name: orders
      onOrphan: Kept
  podSelector:
    matchLabels:
      camunda.io/database-server: orders-pg
```

While the server has not reported on its current spec, the first item is `orders-pg, updating` with the `Warning` severity.

The class and the StorageClass of a server cannot change, and its storage size only grows. When the request asks for another value, the server keeps its value, and the summary has a `Warning` item:

```yaml
status:
  summary:
    - label: Storage size
      value: Storage size 10Gi is smaller than 20Gi, kept 20Gi
      severity: Warning
```

The item of a class reads `class aws-rds is not used: the server keeps the class cloudnative-pg, which cannot change`. A request without `storageSize` keeps the size that the server has, with an item that says so.

When the claim or you delete the request, the deletion policy applies to both objects:

- `Delete` deletes the `DatabaseServer` and the `Database`. The deletion of the server removes its data volumes and all the data on them. The request goes away when both objects are gone. A `Database` or a `DatabaseServer` of that name that another resource controls stays.
- `Orphan` keeps the `DatabaseServer`, the `Database`, and all the data, without the owner reference to the request. They keep their labels, so you can find them again.

#### PostgreSQL parameters of a built-in server

`parameters` is a map of PostgreSQL parameters, such as `work_mem`. An [Environment](../fleet-manager/environments.md) can set it for each claim of the environment. `overrides.parameters` is the map of one claim. Unlike `overrides.size`, which replaces `size` as a whole, `overrides.parameters` merges with `parameters` one name at a time. A name in `overrides.parameters` wins, and the other names of `parameters` stay:

```yaml
apiVersion: plugins.camunda.io/v1alpha1
kind: PluginRequest
metadata:
  name: orders-secondary-storage
  namespace: my-cluster-ns
spec:
  registration: database-server
  parameters:
    parameters:
      work_mem: 8MB
      max_connections: "200"
    overrides:
      parameters:
        work_mem: 32MB
  # ... the rest of your request
```

The server `orders-pg` gets `work_mem: 32MB` and `max_connections: "200"` in `spec.parameters`. The settings of its class give the defaults under these values. See [PostgreSQL parameters](databaseserver.md#postgresql-parameters).

Both maps refuse the names that a `DatabaseServer` refuses, with the same message. They also refuse a name that is not a PostgreSQL parameter name and a value with a control character, as [Refused parameters](databaseserver.md#refused-parameters) describes. The two maps together can hold at most 64 names, because a `DatabaseServer` takes no more. A request that breaks a rule reports `Ready` `False` with reason `InvalidParameters`, and the operator does not write the server.

To try a parameter on one cluster first, set it in `overrides.parameters` of the claim of that cluster. When the value works, move it to `parameters` of the [CloudNativePGSettings](cloudnativepgsettings.md#postgresql-parameters) of the class, and remove it from the claim. Each server of the class then gets the value.

### Management plane databases

A request of `management-database-server` gives a management plane a PostgreSQL server and one database for each component that needs one. The management plane claim writes the request:

```yaml
apiVersion: plugins.camunda.io/v1alpha1
kind: PluginRequest
metadata:
  name: my-plane-management-database
  namespace: my-plane-ns
  labels:
    plugins.camunda.io/section: management-database
    plugins.camunda.io/registration: management-database-server
    fleet.camunda.io/claim: my-plane
spec:
  section: management-database
  registration: management-database-server
  inputs:
    storageClassName: encrypted-ssd
  parameters:
    class: cloudnative-pg
    size:
      resources:
        requests:
          cpu: 250m
          memory: 512Mi
    storageSize: 8Gi
    databases: [keycloak, identity]
  # ... the rest of your request
```

`class` names the [DatabaseServerClass](databaseserverclass.md) of the server. The class `cloudnative-pg` needs `size`, with `resources`, and `storageSize`. `version` is the PostgreSQL major version of the server. Without `version`, the server runs PostgreSQL 17. `size`, `instances`, and `storageSize` set the size of the server, and `overrides` replaces each of them. `parameters` and `overrides.parameters` set the PostgreSQL parameters of the server. See [PostgreSQL parameters of a built-in server](#postgresql-parameters-of-a-built-in-server). `databases` lists the components that get a database: `keycloak`, `identity`, and `webModeler`. The input `storageClassName` sets `spec.storage.className` of the server. The claim fills it from the `volume-encryption` section. Without it, the class of the server decides.

A parameter that the registration does not know, or a value of the wrong type, gives `OutputsReady` and `Ready` `False` with reason `InvalidParameters`. The message names the parameter.

The operator applies a [`DatabaseServer`](databaseserver.md) and a [`Database`](database.md) for each listed component, in the namespace of the request. `<plane>` is the name of the management plane claim:

| Object | Name | Logical database | Output |
| --- | --- | --- | --- |
| `DatabaseServer` | `<plane>-db` | none | none |
| `Database` of `keycloak` | `<plane>-keycloak` | `keycloak` | `keycloakDatabaseConfig: <plane>-keycloak` |
| `Database` of `identity` | `<plane>-identity` | `identity` | `identityDatabaseConfig: <plane>-identity` |
| `Database` of `webModeler` | `<plane>-web-modeler` | `web_modeler` | `webModelerDatabaseConfig: <plane>-web-modeler` |

Hub uses the management database of Web Modeler, so a plane that moves to Hub keeps its projects. A plane claim that runs Hub lists `webModeler`, and Hub runs on `<plane>-web-modeler`.

Each `Database` publishes a `DatabaseConfig` of its own name. `OutputsReady` turns `True` when the `DatabaseConfig` of every listed component exists. Without listed components, the operator applies the `DatabaseServer` only. The request then has no outputs, and `OutputsReady` is `True`. `Ready` follows the `DatabaseServer` and the `Database` objects. The first item of `summary` names the server and its PostgreSQL version:

```yaml
status:
  conditions:
    - type: OutputsReady
      status: "True"
      reason: Healthy
      message: Component is healthy.
      observedGeneration: 1
    - type: Ready
      status: "True"
      reason: Healthy
      message: "backing: Component is healthy."
      observedGeneration: 1
  outputs:
    keycloakDatabaseConfig: my-plane-keycloak
    identityDatabaseConfig: my-plane-identity
  summary:
    - label: DatabaseServer
      value: my-plane-db, PostgreSQL 17, Ready
      severity: Info
    - label: Database
      value: my-plane-keycloak, Ready
      severity: Info
    - label: Database
      value: my-plane-identity, Ready
      severity: Info
  podSelector:
    matchLabels:
      camunda.io/database-server: my-plane-db
  resources:
    - kind: DatabaseServer
      name: my-plane-db
      onOrphan: Kept
    - kind: Database
      name: my-plane-keycloak
      onOrphan: Kept
    - kind: Database
      name: my-plane-identity
      onOrphan: Kept
```

While the server has not reported on its current spec, the first item is `my-plane-db, updating` with the `Warning` severity.

When a component leaves `databases`, the operator deletes its `Database`, and the request removes its output. If you created a `Database` of that name yourself, it stays. The logical database and its data stay on the server, as [Database deletion](database.md#deletion) says. Until the `Database` is gone, the summary shows a `Warning` item:

```yaml
status:
  summary:
    - label: Database
      value: my-plane-web-modeler removed, the logical database web_modeler stays on my-plane-db
      severity: Warning
```

If you do not need the data, drop the logical database on the server yourself.

With the deletion policy `Delete`, the operator deletes the `DatabaseServer` and the `Database` objects. The deletion of the server removes its data volumes and all the data on them. The request goes away when all of them are gone. With `Orphan`, the server, every `Database`, and all the data stay, without the owner reference to the request. They keep the labels `plugins.camunda.io/registration` and `plugins.camunda.io/request`, so you can find them again.

## Status

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `OutputsReady` | set by the plugin | `True` when the plugin wrote the outputs for the current generation. | If it stays `False`, read the message and the events of the request. |
| `OutputsReady` | `InvalidParameters` | The parameters do not pass the schema or the rules of the registration. | Correct the parameters in the claim. |
| `OutputsReady` | `MissingInput` | A required input of the registration has no value in `spec.inputs`. The message names the input. | Select an option of the section of the input in the claim. See [Inputs and outputs](pluginregistration.md#inputs-and-outputs). |
| `OutputsReady` | `Blocked` | A contract that the request names does not exist. The message names the contract. | Create the contract, or correct the name in the claim. |
| `Ready` | `Healthy` | The resources of the request are ready. | Nothing. |
| `Ready` | `GrantRejected` | A `Grant` of the request has `Ready=False`. The outputs stay usable. | Read the status of the grant. See [Grant](grant.md#status). |
| `Ready` | `WaitingForGrants` | No `Grant` of the request has `Ready=False`, and a `Grant` does not have `Ready=True` yet. The cloud permissions of the cluster are not in place. The outputs stay usable. | Wait for the identity extension to apply the grant. If it stays, read the status of the grant and the logs of the identity extension. See [Grant](grant.md#status). |
| `Ready` | `WaitingForEndpoints` | An access request waits for the endpoints in the status of its target. | Wait for the target to report its endpoints. |
| `Ready` | `InvalidParameters` | The parameters do not pass the schema or the rules of the registration. | Correct the parameters in the claim. |
| `Ready` | `MissingInput` | A required input of the registration has no value in `spec.inputs`. The message names the input. | Select an option of the section of the input in the claim. See [Inputs and outputs](pluginregistration.md#inputs-and-outputs). |
| `Ready` | `Blocked` | A contract that the request names does not exist. The message names the contract. | Create the contract, or correct the name in the claim. |
| `Ready` | set by the plugin | Another state of the plugin. | Read the message, and the logs of the plugin controller. |

The plugin records an event on the request for each external action, for example a bucket that it created.

The rest of the status is for display:

```yaml
status:
  observedGeneration: 1
  conditions:
    - type: OutputsReady
      status: "True"
      reason: Healthy
      observedGeneration: 1
    - type: Ready
      status: "True"
      reason: Healthy
      observedGeneration: 1
  outputs:
    objectStorageConfig: orders-backup-storage
  summary:
    - label: Bucket
      value: orders-backup-storage
      severity: Info
  summaryTime: "2026-10-15T09:00:00Z"
  links:
    - name: Bucket console
      url: https://s3.console.aws.amazon.com/s3/buckets/orders-backup-storage
  podSelector:
    matchLabels:
      plugins.camunda.io/request: orders-backup-storage
  resources:
    - kind: S3Bucket
      name: orders-backup-storage
      id: arn:aws:s3:::orders-backup-storage
      location: eu-west-1
      role: Backup bucket
      onOrphan: Kept
```

`summary` lists facts about the request, and the first item is the headline. `severity` is `Info`, `Warning`, or `Error`. `links` are named URLs about the request. `podSelector` selects the pods that the plugin runs for the request. `resources` lists what the plugin made, in the cluster or in a cloud.

## Fields

The [API reference](api-reference.md#pluginrequest) lists every field of `PluginRequest`, with its type, whether it is required, its default, and its validation.

## Validation rules

The API server refuses a change of these fields after the request is created:

- `section`: `section is immutable: delete the request and create a new one`.
- `registration`: `registration is immutable: delete the request and create a new one`.
- `claimRef`: `claimRef is immutable: delete the request and create a new one`.
- `target.kind`: `target.kind is immutable: delete the request and create a new one`.
- `target.name`: `target.name is immutable: delete the request and create a new one`.

It also refuses a name longer than 63 characters: `metadata.name must be at most 63 characters, because it is used as a label value`.

## A request with inputs and parameters

The claim `orders` writes this request for the option `s3-backup-bucket`. It carries the key of the section `encryption-key` as the input `kmsKey`, and the retention that the claim selected:

```yaml
apiVersion: plugins.camunda.io/v1alpha1
kind: PluginRequest
metadata:
  name: orders-backup-storage
  namespace: my-cluster-ns
spec:
  section: backup-storage
  registration: s3-backup-bucket
  claimRef:
    kind: CamundaClusterClaim
    name: orders
  target:
    kind: CamundaCluster
    name: orders
    serviceAccountName: orders-camunda
  inputs:
    kmsKey: arn:aws:kms:eu-west-1:111122223333:key/example
  parameters:
    retentionDays: 30
  deletionPolicy: Delete
```

## Related

- [PluginRegistration](pluginregistration.md): the option that serves the request.
- [PluginSection](pluginsection.md): the section that the request fills.
- [Grant](grant.md): the permissions that the plugin asks for on behalf of the request.
- [API reference](api-reference.md#pluginrequest): every field of the kind.
