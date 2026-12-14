# SearchServer

`SearchServer` is a namespaced kind that asks for one search server. You create it. It names a [SearchServerClass](searchserverclass.md) in `spec.class` and a search engine in `spec.engine`, and the controller of that class provides the server. The server publishes its connection details as a [SearchConfig](searchconfig.md). That is a [contract](index.md#contracts): a resource that carries the address and credentials of the server for other resources to reference.

The server is the secondary storage of the clusters that use it. A `CamundaCluster` names the published contract in `spec.storage.search`. The only engine is `elasticsearch`.

The operator creates the class `eck` when it starts. A server of this class runs Elasticsearch through the ECK operator (Elastic Cloud on Kubernetes), with the settings of the [ECKSettings](ecksettings.md) `default`. The class needs ECK on the Kubernetes cluster. See [Installation](../installation.md#requirements). Where the class decides an outcome, this page describes the class `eck`.

The smallest server of the class `eck` names the engine, its version, a size, a volume size, and the contract to publish:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServer
metadata:
  name: my-cluster-es
  namespace: my-cluster-ns
spec:
  class: eck
  engine: elasticsearch
  version: "9.4.10"
  size:
    resources:
      requests:
        cpu: 500m
        memory: 1Gi
  storage:
    size: 16Gi
  searchConfig: my-storage-config
```

A `CamundaCluster` then names the contract:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaCluster
metadata:
  name: my-cluster
  namespace: my-cluster-ns
spec:
  storage:
    search: my-storage-config
  # ... the rest of your cluster
```

The name of the server must start with a lowercase letter, hold only lowercase letters, digits, and `-`, and be 36 characters or shorter. The class `eck` gives its ECK `Elasticsearch` resource the name of the server.

```mermaid
graph LR
    SS[SearchServer] -.->|class| CLS[SearchServerClass]
    CLS -.->|parametersRef| SET[ECKSettings]
    SS -.->|releaseRef| CR[CamundaRelease]
    SS -.->|backupStorage.objectStorageRef| OSC[ObjectStorageConfig]
    SS -->|creates| ES["Elasticsearch (ECK operator, external)"]
    SS -->|publishes| SC[SearchConfig]
    CC[CamundaCluster] -.->|storage.search| SC
```

## The class

`spec.class` names the class of the server, and `spec.engine` names its search engine. Neither can change after you create the server. To use another class or engine, create a new server. `kubectl get searchserver` shows the class, and `-o wide` adds the engine and the version:

```
NAME            READY   REASON    CLASS   AGE
my-cluster-es   True    Healthy   eck     12m
```

Only the controller that the class names writes the status of the server. A server of a class that does not exist has no status, and its `READY` column stays empty. The same is true for a class that names another controller, and for a class whose controller never ran. When the controller stops later, the server keeps its last status, and nothing updates it. Create the class, or install the plugin that serves it.

If the settings of the class do not resolve, the server reports `Ready` `False` with reason `ClassNotAccepted`. For example, the settings object is missing. The message names the class and the cause. The Elasticsearch that runs does not change. A class with an invalid size offer is not accepted either, but its servers keep running.

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: ClassNotAccepted
      message: 'SearchServerClass "eck" is not accepted: ECKSettings "default" not found'
```

Correct the class or its settings, as [SearchServerClass](searchserverclass.md#status) describes.

A class that does not run the engine of the server reports `Ready` `False` with reason `EngineNotServed`. The class `eck` runs only `elasticsearch`.

### The fields that a class reads

A class reads only the fields that suit it. `status.ignoredFields` lists each field that you set and that the class of the server does not use:

```yaml
status:
  ignoredFields:
    - size.instanceClass
    - storage.encryption
```

The class `eck` reads the fields of the server as follows:

| Field | The class `eck` |
| --- | --- |
| `size.resources` | Required. The CPU and memory of each Elasticsearch node. |
| `size.instanceClass` | Not used. |
| `instances` | The number of Elasticsearch nodes, 1 by default. |
| `storage.size` | Required. The size of the data volume of each node. |
| `storage.className` | The StorageClass of the data volumes. Without it, the settings of the class decide. |
| `storage.encryption` | Not used. |
| `backupStorage` | The bucket of the snapshot repository. |
| `identity` | The ServiceAccount of the Elasticsearch pods. |
| `version`, `releaseRef` | The Elasticsearch version. |

The settings of the class hold the rest, such as the scheduling, extra environment variables, keystore entries, and monitoring. They also decide what happens to the volumes on deletion. See [ECKSettings](ecksettings.md).

## Size and storage

`spec.size.resources` is the CPU and memory of each node. `spec.instances` is the number of nodes, 1 by default. One node has no failover. If its node goes away, the server is down until the volume is attached again.

`spec.storage.size` is the size of the data volume of each node. `spec.storage.className` names its StorageClass.

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServer
metadata:
  name: my-cluster-es
  namespace: my-cluster-ns
spec:
  size:
    resources:
      requests:
        cpu: "2"
        memory: 4Gi
      limits:
        memory: 4Gi
  instances: 3
  storage:
    size: 128Gi
    className: ssd
  # ... the rest of your server
```

Without `size.resources`, the server reports `Ready` `False` with reason `SizeFormMissing`. Without `storage.size`, the reason is `StorageSizeMissing`.

A volume cannot shrink. Once `storage.size` is set, the API server refuses a smaller value and refuses to remove it. If you raise the size, the volumes grow in place when the StorageClass allows volume expansion.

A volume that is already larger than `storage.size` keeps its size. The server then records a Warning event with reason `StorageShrinkIgnored`. This happens, for example, when a new server attaches the kept volumes of a deleted server of the same name. To get a smaller volume, delete the server and its volumes, and create it again.

`storage.className` cannot change once set. Without it, the volumes use the `storageClassName` of the settings of the class, else the default StorageClass of the Kubernetes cluster. The StorageClass of the volumes cannot change after Elasticsearch runs. If the settings name another StorageClass later, the server keeps its StorageClass and records a Warning event with reason `StorageClassChangeIgnored`. A suspended server takes the new StorageClass when it resumes. The volumes that the suspension kept keep their old StorageClass.

## Endpoints and credentials

The server publishes the `SearchConfig` that `spec.searchConfig` names, in the namespace of the server. The contract carries:

- The endpoint `https://my-cluster-es-es-http.my-cluster-ns.svc:9200`.
- The user `camunda`, in the Secret `my-cluster-es-es-user`, with the keys `username` and `password`.
- The CA of the self-signed certificate, in the Secret `my-cluster-es-es-http-certs-public`, with the key `ca.crt`.
- The number of nodes, as `nodeCount`. [Node count](searchconfig.md#node-count) says how a consumer uses it.
- The snapshot repository, once it is registered. See [Snapshot repository](#snapshot-repository).

The contract appears only after the user Secret exists. Until then, `StorageContractReady` is `False` with reason `Blocked`.

The operator generates the password of the user `camunda` once and keeps it. To rotate it, delete the Secret `my-cluster-es-es-user`. The server then publishes a new password, and each `CamundaCluster` that uses the contract restarts its pods with it.

The Elasticsearch pods and their data volumes carry the labels `camunda.io/search-server: my-cluster-es` and `camunda.io/component: elasticsearch`. See [Discovery labels](../architecture.md#discovery-labels).

## Snapshot repository

Set `spec.backupStorage.objectStorageRef` to take part in backups. It names an [ObjectStorageConfig](objectstorageconfig.md) in the namespace of the server. Use the bucket that the `CamundaCluster` names in `backupStorageRef`.

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServer
metadata:
  name: my-cluster-es
  namespace: my-cluster-ns
spec:
  backupStorage:
    objectStorageRef: my-backup-bucket
  # ... the rest of your server
```

The class `eck` registers the snapshot repository `my-cluster-ns.my-cluster-es` in Elasticsearch. The snapshots go under a path of the bucket that only this server uses, so one bucket can hold the snapshots of many servers. If the bucket holds static credentials, the operator copies them into the keystore of each node. If the bucket uses workload identity, the nodes authenticate as their ServiceAccount. See [ServiceAccount](#serviceaccount).

`SnapshotRepositoryReady` reports the registration. After it succeeds, `status.snapshotRepository` and the `snapshotRepository` field of the `SearchConfig` carry the name. Until then, both are empty, and the `CamundaCluster` cannot take backups. While the registration fails, `Ready` is `False` with the reason of `SnapshotRepositoryReady`.

```yaml
status:
  snapshotRepository: my-cluster-ns.my-cluster-es
  conditions:
    - type: SnapshotRepositoryReady
      status: "True"
      reason: Healthy
      message: snapshot repository "my-cluster-ns.my-cluster-es" is registered
```

A bucket that does not exist, or whose settings Elasticsearch cannot use, gives `Ready` `False` with reason `InvalidReference`. A credentials Secret of the bucket that is missing, or that lacks a key, gives `MissingSecret`.

## ServiceAccount

The Elasticsearch pods run under the ServiceAccount of `spec.identity.serviceAccountName`. Without it, the class `eck` uses the server name and `-es`, here `my-cluster-es-es`. The name cannot change after you create the server. The principal to bind in the cloud is `system:serviceaccount:my-cluster-ns:my-cluster-es-es`.

The server creates the ServiceAccount and owns it. The account goes with the server when you delete it. This is also true for an account of that name that existed before and that no other owner controlled. So do not name a ServiceAccount that other workloads share. If another owner controls an account of that name, `ElasticsearchReady` reports `Blocked`, and the server does not write its Elasticsearch.

If the bucket uses workload identity, the server puts its annotation on the ServiceAccount. Add your own annotations with `spec.identity.serviceAccountAnnotations`. A value that you set wins over the annotation of the same key that the class adds.

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServer
metadata:
  name: my-cluster-es
  namespace: my-cluster-ns
spec:
  identity:
    serviceAccountAnnotations:
      eks.amazonaws.com/role-arn: "arn:aws:iam::123456789012:role/my-es-snapshot-role"
  # ... the rest of your server
```

The cloud reads the annotations of the ServiceAccount when a pod starts. So when the annotations of the account change, the Elasticsearch pods restart.

## Monitoring

When the settings of the class turn on monitoring, each server runs the Prometheus `elasticsearch_exporter` in the Deployment `my-cluster-es-es-exporter`. It also gets the ServiceMonitor `my-cluster-es-es-metrics` when the Kubernetes cluster serves that kind. `MetricsReady` reports the exporter, and it never affects `Ready`. See [Monitoring](ecksettings.md#monitoring).

## Suspend

`spec.suspend: true` stops the Elasticsearch nodes and keeps their data volumes. The exporter stops too. `Ready` stays `True` with reason `Suspended`, and `MetricsReady` reports `Suspended`.

The published contract stays, but the server does not answer. Suspend a server only after every cluster that uses it is suspended.

Set the field back to `false`, and the nodes start again on the same volumes.

## The search engine version

`spec.version` is the Elasticsearch version, as three segments, such as `9.4.10`. Without it, the server takes the entry of its engine in `spec.searchServer.versions` of the [CamundaRelease](camundarelease.md) that `spec.releaseRef` names. A version on the server wins over the release.

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServer
metadata:
  name: my-cluster-es
  namespace: my-cluster-ns
spec:
  releaseRef: camunda-8-10
  # ... the rest of your server
```

A server with neither reports `Ready` `False` with reason `InvalidReference`. The message names the release and the engine:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: InvalidReference
      message: CamundaRelease "camunda-8-10" has no version for the engine elasticsearch, and the server sets none
```

Camunda 8.9 supports Elasticsearch 8.19 or later, or 9.2 or later. Camunda 8.10 supports Elasticsearch 8.19 or later, or 9.4 or later. See [Supported environments](https://docs.camunda.io/docs/reference/supported-environments/#component-requirements). A server serves the clusters of each of these minors. It refuses a version below 8.19, and 9.0 and 9.1, with reason `UnsupportedVersion`:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: UnsupportedVersion
      message: "Camunda needs Elasticsearch 8.19 or later, or 9.2 or later: the server version is 9.1.4"
```

A `CamundaCluster` on 8.10 refuses a server on 9.2 or 9.3 with reason `UnsupportedVersion`. See [Secondary storage](camundacluster.md#secondary-storage).

`status.version` is the version that the server runs.

## Settings references

The settings of the class can name Secrets and ConfigMaps, in `extraEnv`, `extraEnvFrom`, and `secureSettings`. Each one must exist in the namespace of the server. A missing Secret, or a Secret that lacks a key, gives `Ready` `False` with reason `MissingSecret`. A missing ConfigMap, or one that lacks a key, gives `InvalidReference`. The message names the settings and the object:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: MissingSecret
      message: 'ECKSettings "default": Secret my-cluster-ns/es-extra-env not found'
```

A reference with `optional: true` is not checked. Create the object in the namespace of the server, or remove it from the settings. See [Extra environment and keystore entries](ecksettings.md#extra-environment-and-keystore-entries).

## Name collisions

The server never writes on an object that another owner holds under a name that the server uses. Each case shows on a condition and on `Ready`, and the message names the owner, or says that no owner controls it:

- A `SearchConfig` of the name in `spec.searchConfig` that this server does not control: `StorageContractReady` and `Ready` report `ContractTaken`. This includes a `SearchConfig` that a person wrote. The server publishes nothing, and the contract keeps its endpoint and credentials.
- An ECK `Elasticsearch` of the server name that this server does not control: `Ready` reports `ClusterTaken`. So do `ElasticsearchReady`, `CredentialsReady`, and `StorageContractReady`. `KeystoreReady` reports it while the bucket needs keystore entries, and `MetricsReady` while monitoring is on. `StorageContractReady` reports `ContractTaken` instead while the `SearchConfig` is taken too.

While the `Elasticsearch` name is taken, the server writes nothing that the other Elasticsearch reads. It removes its contract and its exporter, registers no snapshot repository, and clears `status.snapshotRepository`. `ClusterTaken` shows also on a suspended server, in place of `Suspended`. The server deletes the ServiceAccount `my-cluster-es-es` when it owns it, because the pods of the other Elasticsearch can run under that name. An account that `identity.serviceAccountName` names stays as it is.

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: ClusterTaken
      message: 'Elasticsearch "my-cluster-es" already exists and no owner controls it. It holds data this server did not build, so the server writes nothing that it reads, publishes no SearchConfig, and registers no snapshot repository in it. Remove that Elasticsearch, or give this server a name of its own.'
```

Remove the other object, or give this server a name of its own.

## Deletion

Deleting a `SearchServer` of the class `eck` removes the ECK `Elasticsearch`, the Secrets of the user, and the exporter. It also removes the ServiceAccount of the pods and the published contract. The data volumes follow `persistentVolumeClaimRetentionPolicy.whenDeleted` of the settings of the class. With `Delete`, the default, they go with the server. With `Retain`, they stay, and a later server of the same name attaches them again. The snapshots in the bucket stay. If you no longer need them, remove them yourself.

## Status

`kubectl get searchserver` shows `Ready`, its reason, the class, and the age. `-o wide` adds the engine and the version.

```yaml
status:
  observedGeneration: 2
  version: "9.4.10"
  snapshotRepository: my-cluster-ns.my-cluster-es
  volumes:
    - name: elasticsearch-data-my-cluster-es-es-default-0
      capacity: 128Gi
  conditions:
    - type: Ready
      status: "True"
      reason: Healthy
    - type: CredentialsReady
      status: "True"
      reason: Healthy
    - type: KeystoreReady
      status: "True"
      reason: Disabled
    - type: ElasticsearchReady
      status: "True"
      reason: Healthy
    - type: StorageContractReady
      status: "True"
      reason: Healthy
    - type: SnapshotRepositoryReady
      status: "True"
      reason: Healthy
    - type: MetricsReady
      status: "True"
      reason: Disabled
```

The reasons `ClassNotAccepted`, `EngineNotServed`, `SizeFormMissing`, `StorageSizeMissing`, `ContractTaken`, and `ClusterTaken` mean the same for every class. A class reports `StorageSizeMissing` only when it needs `storage.size`, and the class `eck` needs it. The other condition types and reasons below are those of the class `eck`.

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Healthy` | Every part of the server is in its desired state, and the snapshot repository is registered when the server has a bucket. | Nothing. |
| `Ready` | `ClassNotAccepted` | The settings of the class do not resolve, for example because they are missing. The message names the cause. | See [The class](#the-class). |
| `Ready` | `EngineNotServed` | The class does not run the engine of the server. | Create a server of a class that runs the engine. |
| `Ready` | `SizeFormMissing` | The server does not set `size.resources`. | Set `size.resources`. |
| `Ready` | `StorageSizeMissing` | The server does not set `storage.size`. | Set `storage.size`. |
| `Ready` | `InvalidReference` | The release, the bucket, or a ConfigMap of the settings does not exist. Or the version is missing, or Elasticsearch cannot use the settings of the bucket. The message names it. | Create the resource, or fix the spec. |
| `Ready` | `UnsupportedVersion` | The version is below 8.19, or it is 9.0 or 9.1. The message names the floor and the version. | Set a version that Camunda supports. See [The search engine version](#the-search-engine-version). |
| `Ready` | `MissingSecret` | A Secret or a key does not exist. The message names it. It is a Secret of the settings, a credentials Secret of the bucket, or a Secret that ECK creates with the server. | For a Secret of the settings or the bucket, create it with the keys it needs. For a Secret of ECK, wait. ECK creates it when Elasticsearch starts. |
| `Ready` | `ConnectionFailed` | The snapshot repository is not registered. | Read `SnapshotRepositoryReady`. |
| `Ready` | `ECKNotInstalled` | The Kubernetes cluster did not serve the ECK kinds when the operator started. | Install ECK, then restart the operator. |
| `Ready` | `Suspended` | `Ready` is `True`. `spec.suspend` is true and the nodes are stopped. | Nothing. To wait for a serving server, require `Ready=True` and a reason other than `Suspended`. |
| `Ready` | `ContractTaken`, `ClusterTaken` | Another owner holds a name that the server uses. | See [Name collisions](#name-collisions). |
| `Ready` | `Creating`, `Updating`, `Blocked`, `Failing`, `Degraded`, `Down`, `Error` | A condition below holds `Ready` back. The message names it. | Read the condition that is not `True`. |
| `ElasticsearchReady` | `Creating`, `Updating` | ECK is starting or changing the nodes, the health is yellow, or no pod is Ready yet. | Wait. |
| `ElasticsearchReady` | `Healthy` | The health is green and at least one pod is Ready. | Nothing. |
| `ElasticsearchReady` | `Failing` | The health is red, or ECK lost contact with Elasticsearch. | Read the ECK `Elasticsearch` `my-cluster-es` for the cause. |
| `ElasticsearchReady` | `Degraded`, `Down` | At the end of the [grace period](../architecture.md#status-conventions), 30 minutes by default, Elasticsearch is not ready. `Degraded` is yellow health, or green health on a spec that ECK did not process yet. `Down` is red health, no health, or no Ready pod. | Read the ECK `Elasticsearch` and its pods. |
| `ElasticsearchReady` | `Blocked` | Another owner controls the ServiceAccount of the pods. | Remove that ServiceAccount, or recreate the server with another `identity.serviceAccountName`. |
| `ElasticsearchReady` | `Suspending`, `Suspended` | `spec.suspend` is true. | Nothing. |
| `ElasticsearchReady`, `CredentialsReady`, `KeystoreReady`, `StorageContractReady`, `MetricsReady` | `ClusterTaken` | An ECK `Elasticsearch` of the server name belongs to another owner. | See [Name collisions](#name-collisions). |
| `CredentialsReady` | `Healthy` | The Secrets of the user `camunda` exist. | Nothing. |
| `KeystoreReady` | `Disabled` | The bucket needs no keystore entries, or the server has no bucket. | Nothing. |
| `KeystoreReady` | `Healthy` | The keystore entries of the bucket exist. | Nothing. |
| `StorageContractReady` | `Blocked` | The user Secret does not exist yet. | Wait. |
| `StorageContractReady` | `ContractTaken` | The `SearchConfig` name belongs to another owner, or to no owner. | See [Name collisions](#name-collisions). |
| `StorageContractReady` | `Healthy` | The contract is published. | Nothing. |
| `SnapshotRepositoryReady` | `Healthy` | The snapshot repository is registered. The condition is absent when the server has no bucket. | Nothing. |
| `SnapshotRepositoryReady` | `ConnectionFailed` | Elasticsearch did not answer, or it refused the registration. | Make sure that the bucket, its credentials, and the identity of the pods are correct. The server tries again on its own. |
| `SnapshotRepositoryReady` | `MissingSecret` | A Secret that ECK creates with the server does not exist yet. | Wait. |
| `MetricsReady` | `Disabled` | Monitoring is off. | Nothing. |
| `MetricsReady` | `Suspended` | `spec.suspend` is true. | Nothing. |
| `MetricsReady` | `Healthy` | The exporter is ready. | Nothing. |
| `MetricsReady` | `Creating`, `Updating`, `Failing`, `Degraded`, `Down` | The exporter is not ready. After the grace period, 30 minutes by default, the reason is `Degraded` or `Down`. | Read the Deployment `my-cluster-es-es-exporter`. |

`MetricsReady` never affects `Ready`. `SnapshotRepositoryReady` affects `Ready` only on a server with a bucket.

`status.version` is the version that the server runs. It is empty until the server resolves its references for the first time. `status.snapshotRepository` is the registered snapshot repository. `status.volumes` lists the bound data volumes, sorted by name, each with `name` and `capacity`. `status.ignoredFields` lists the fields that the class does not use. See [The fields that a class reads](#the-fields-that-a-class-reads).

`status.provider` is the state that the controller of the class keeps for the server. Its keys are not part of the API, and they can change in any release. Do not read them in a script or a tool.

`status.observedGeneration` is the last generation that the controller of the class processed.

## Fields

The [API reference](api-reference.md#searchserver) lists every field of `SearchServer`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `metadata.name` must be a DNS-1035 label of 36 characters or fewer: lowercase letters, digits, and `-`, starting with a letter.
- `class`, `engine`, and `searchConfig` are required.
- `class` cannot change: `class is immutable`. `engine` cannot change: `engine is immutable`.
- `engine` is `elasticsearch`.
- `identity.serviceAccountName` cannot be added, changed, or removed after you create the server: `identity.serviceAccountName is immutable`.
- `storage` cannot be removed once set. `storage.size` cannot decrease or be removed once set. `storage.className` and `storage.encryption` cannot change once set.
- `size` needs `resources`, `instanceClass`, or both. An amount must not be negative, and a limit must not be less than its request.
- `version` has three segments, such as `9.4.10`. A version below 8.19, or 9.0 or 9.1, is reported on `Ready` with reason `UnsupportedVersion`.
- `instances` must be 1 or more.

## A production-shaped example

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServer
metadata:
  name: my-cluster-es
  namespace: my-cluster-ns
spec:
  class: eck
  engine: elasticsearch
  releaseRef: camunda-8-10
  size:
    resources:
      requests:
        cpu: "2"
        memory: 4Gi
      limits:
        memory: 4Gi
  instances: 3
  storage:
    size: 128Gi
  backupStorage:
    objectStorageRef: my-backup-bucket
  identity:
    serviceAccountAnnotations:
      eks.amazonaws.com/role-arn: "arn:aws:iam::123456789012:role/my-es-snapshot-role"
  searchConfig: my-storage-config
```

## Related

- [SearchServerClass](searchserverclass.md): the class that `spec.class` names.
- [ECKSettings](ecksettings.md): the settings of the class `eck`.
- [CamundaRelease](camundarelease.md): the version that `spec.releaseRef` names.
- [SearchConfig](searchconfig.md): the contract this kind publishes.
- [CamundaCluster](camundacluster.md): names the `SearchConfig` in `spec.storage.search`. It must reference the same `ObjectStorageConfig` in `backupStorageRef`.
- [ObjectStorageConfig](objectstorageconfig.md): the bucket that `spec.backupStorage.objectStorageRef` names.
- [Secondary storage guide](../guides/secondary-storage.md): how to choose and connect secondary storage.
- [Backup guide](../guides/backup.md): how the snapshot repository takes part in backups.
- [Installation](../installation.md#requirements): ECK.
