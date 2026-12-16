# SearchConfig

`SearchConfig` is a namespaced [contract](index.md#contracts) kind that tells an orchestration cluster where its search engine is and how to authenticate. A [SearchServer](searchserver.md) creates it, or you create it by hand. The only engine is `elasticsearch`.

The orchestration cluster needs the connection details and the credentials of its search engine. This kind carries them, so the producer of the search engine and the cluster that uses it do not need to know each other. The operator provisions nothing from it. It checks the references, reads the version of the server, and reports the result on `Ready`.

The contract lives in the namespace of the consuming cluster. A `CamundaCluster` finds it by name in its own namespace.

| Role | Who |
| --- | --- |
| Producers | [SearchServer](searchserver.md) (named by its `searchConfig` field), or you, by hand |
| Consumers | [CamundaCluster](camundacluster.md) through `spec.storage.search`. It reads `status.serverVersion` to check the Elasticsearch version of its minor. [CamundaOptimize](camundaoptimize.md), and the backup and restore kinds, read the contract of their cluster. |

A cluster on a relational database names a [DatabaseConfig](databaseconfig.md) in `spec.storage.database` instead. [Secondary storage](../guides/secondary-storage.md) shows both forms.

The smallest contract names the endpoint and the credentials:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchConfig
metadata:
  name: my-storage-config
  namespace: my-cluster-ns
spec:
  engine: elasticsearch
  endpoint: "https://my-cluster-es-es-http.my-cluster-ns.svc:9200"
  credentialsSecretRef:
    name: my-cluster-es-credentials
    usernameKey: username
    passwordKey: password
```

The operator connects to the endpoint from its own namespace. Use a name that resolves there, such as `<service>.<namespace>.svc`, and let network policies allow the connection. A short Service name resolves only in the namespace of the Service. If the operator cannot connect, the contract reports `ConnectionFailed` and the cluster waits with `ServerVersionUnknown`. See [Server version](#server-version).

A cluster uses it through `spec.storage.search`:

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

```mermaid
graph LR
    SS[SearchServer] -->|searchConfig| SC[SearchConfig]
    SC -.->|credentialsSecretRef, caSecretRef| SEC[Secret]
    SC -.->|reads the version and the snapshot repository| ES["Elasticsearch server"]
    CC[CamundaCluster] -.->|storage.search| SC
    LBE[LogicalBackupSearch] -.->|through the storage of the cluster| SC
```

## One cluster per search engine

One `CamundaCluster` writes one search engine. The operator claims the address of the endpoint, not the contract. Two contracts that name one address are one backend, in any namespace. A deleted contract does not free the backend for another cluster. [Secondary storage](camundacluster.md#secondary-storage) of the cluster reference has the rule in full, and the reasons a cluster reports on `Ready` for its backend.

## Node count

`nodeCount` is the number of data nodes of the Elasticsearch cluster. A consumer that sets no index replica count of its own takes its count from it. One node gives 0 replicas. Two or more nodes give 1 replica. A one-node Elasticsearch then keeps green health while Camunda writes to it.

A [SearchServer](searchserver.md) fills `nodeCount` from its `instances`. For an Elasticsearch that you run yourself, set it by hand:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchConfig
metadata:
  name: my-storage-config
  namespace: my-cluster-ns
spec:
  engine: elasticsearch
  endpoint: "https://my-cluster-es-es-http.my-cluster-ns.svc:9200"
  credentialsSecretRef:
    name: my-cluster-es-credentials
  nodeCount: 1
```

Without `nodeCount`, each consumer keeps the default of its Camunda application. The consumers are [CamundaCluster](camundacluster.md#index-replicas) and [CamundaOptimize](camundaoptimize.md#index-replicas), and each one can set its own count.

## Validation checks

The operator makes sure that the Secret in `credentialsSecretRef` exists and holds `usernameKey` and `passwordKey`. If `caSecretRef` is set, it makes sure that this Secret exists and holds `key`, and that the value is a PEM certificate. Both Secrets must be in the namespace of the contract. The operator checks again when you edit the contract or a referenced Secret.

A change of the spec, `nodeCount` included, restarts the pods of every `CamundaCluster` that uses the contract.

## Server version

The operator connects to the endpoint with the credentials and the CA of the contract. It reads the version of the Elasticsearch server and publishes it in `status`:

```yaml
status:
  serverVersion: "9.4.10"
  probedAt: "2026-12-03T14:30:00Z"
  probedEndpoint: "https://my-cluster-es-es-http.my-cluster-ns.svc:9200"
  conditions:
    - type: Ready
      status: "True"
      reason: Healthy
      message: Reached the server. It runs Elasticsearch 9.4.10
```

The user needs the `monitor` cluster privilege to read the version. Without it, the contract reports `ConnectionFailed`. The user that a `SearchServer` creates has it. Camunda documents a setup [without cluster privileges](https://docs.camunda.io/docs/self-managed/concepts/databases/elasticsearch/elasticsearch-without-cluster-privileges/). The user of the contract still needs `monitor` there.

`Ready` is `True` only when the server answered. If the server does not answer, `Ready` is `False` with reason `ConnectionFailed`, and the message names the endpoint and the error.

The operator reads the version again every 10 minutes, so an upgrade behind the same endpoint shows in `status` without a spec change. It tries an unreachable server again every 30 seconds. A new probe also starts at once when you edit the contract or a referenced Secret.

A change to `spec.endpoint` names another server. It therefore clears `status.serverVersion`, `status.probedAt`, and `status.probedEndpoint`, until the server at the new endpoint answers. Other spec changes keep them. While the server is unreachable, `status.serverVersion` keeps its last value, so a cluster on the contract keeps running.

A `CamundaCluster` on the contract compares `status.serverVersion` with the Elasticsearch floor of its Camunda minor, see [Secondary storage](camundacluster.md#secondary-storage). While the contract reports no version for its endpoint, the cluster waits with `Ready` `False` and reason `ServerVersionUnknown`.

## Snapshot repository

`snapshotRepository` names the snapshot repository that backups write to. A `SearchServer` with a `backupStorage` sets it. For an Elasticsearch that you run yourself, register the repository in Elasticsearch, then set the name:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchConfig
metadata:
  name: my-storage-config
  namespace: my-cluster-ns
spec:
  engine: elasticsearch
  endpoint: "https://my-cluster-es-es-http.my-cluster-ns.svc:9200"
  credentialsSecretRef:
    name: my-cluster-es-credentials
  snapshotRepository: my-cluster-ns.my-cluster-es
```

The operator asks the server whether the repository is registered, and reports the answer in the condition `SnapshotRepositoryReady`:

```yaml
status:
  conditions:
    - type: SnapshotRepositoryReady
      status: "True"
      reason: Registered
      message: Snapshot repository my-cluster-ns.my-cluster-es is registered in Elasticsearch
```

The operator asks each time that it reads the version. While the answer is not `Registered`, it asks again every 30 seconds. So a repository that you register after you create the contract shows as `Registered` within 30 seconds.

`SnapshotRepositoryReady` does not change `Ready`. A cluster that takes no backups keeps running while the repository is missing. A contract without `snapshotRepository` has no `SnapshotRepositoryReady` condition. When you remove the field, the condition goes away.

The Elasticsearch user of `credentialsSecretRef` needs the `monitor_snapshot` cluster privilege to read the repository. Without it, the condition reports `NotProbed`. The user that a `SearchServer` creates has it.

## Deletion

Deleting the contract removes nothing from the search engine. A `CamundaCluster` that names it reports `Ready` `False` with reason `InvalidReference`, and its running workloads stay.

## Status

`kubectl get searchconfig` shows `Ready`, its reason, the server version, and the age. `kubectl get searchconfig -o wide` also shows the engine.

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Healthy` | All referenced Secrets exist and hold the required keys, and the server answered with its version. | Nothing. |
| `Ready` | `MissingSecret` | A Secret named by `credentialsSecretRef` or `caSecretRef` is missing, or it lacks a configured key. | Create the Secret, or add the key. The message names the Secret and the key. |
| `Ready` | `InvalidReference` | The key of `caSecretRef` holds no PEM certificate. The message names the Secret and the key. | Put the PEM bundle of the CA in the key. |
| `Ready` | `ConnectionFailed` | The server did not answer, or it refused the credentials. The message names the endpoint and the error. | Make sure that the endpoint is correct and that the server is up. Make sure that the network allows the connection and that the credentials are valid. Make sure that the CA signed the certificate of the server. |
| `SnapshotRepositoryReady` | `Registered` | The server has the repository of `snapshotRepository`. | Nothing. |
| `SnapshotRepositoryReady` | `Missing` | The server answered that it has no repository of that name. | Register the repository in Elasticsearch, or correct `snapshotRepository`. |
| `SnapshotRepositoryReady` | `NotProbed` | The operator did not get an answer. It did not reach the server, or the server refused or failed the question. The message says which. | If `Ready` is not `True`, correct that first. Otherwise, give the Elasticsearch user of `credentialsSecretRef` the `monitor_snapshot` cluster privilege. |

A missing Secret reads:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: MissingSecret
      message: Secret my-cluster-ns/my-cluster-es-credentials not found
```

`status.observedGeneration` is the last generation of the contract that the operator validated.

| Field | Meaning |
| --- | --- |
| `status.serverVersion` | The version that the server reported on the last successful probe, for example `"9.4.10"`. |
| `status.probedAt` | When the last successful probe ran. |
| `status.probedEndpoint` | The endpoint that the last successful probe reached. |

## Fields

The [API reference](api-reference.md#searchconfig) lists every field of `SearchConfig`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `spec.engine` must be `elasticsearch`.
- `spec.engine` cannot change after you create the contract. To use another engine, create a new contract and name it in `spec.storage.search` of the cluster. The data on the old server does not move with the cluster.
- `spec.endpoint` must be a valid `http` or `https` URL.
- `spec.caSecretRef` is only valid when the endpoint is `https`.
- `spec.nodeCount` must be at least 1.
- `spec.snapshotRepository` must match `^[a-zA-Z0-9][a-zA-Z0-9._-]*$` and must be at most 253 characters.
- The other fields can change.

## A search server on ECK with a self-signed certificate

A manifest for a search server on ECK with a self-signed certificate and a registered snapshot repository. The names are the ones that a `SearchServer` named `my-cluster-es` publishes:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchConfig
metadata:
  name: my-storage-config
  namespace: my-cluster-ns
spec:
  engine: elasticsearch
  endpoint: "https://my-cluster-es-es-http.my-cluster-ns.svc:9200"
  credentialsSecretRef:
    name: my-cluster-es-es-user
    usernameKey: username
    passwordKey: password
  caSecretRef:
    name: my-cluster-es-es-http-certs-public
    key: ca.crt
  snapshotRepository: my-cluster-ns.my-cluster-es
```

## Related

- [SearchServer](searchserver.md): creates and refreshes this contract, named by its `searchConfig` field.
- [CamundaCluster](camundacluster.md): uses this contract through `spec.storage.search`, and reads `status.serverVersion` to check the Elasticsearch version of its minor.
- [DatabaseConfig](databaseconfig.md): the contract that a cluster on a relational database names in `spec.storage.database`.
- [LogicalBackupSearch](logicalbackupsearch.md): finds this contract through the storage of the cluster that it backs up.
- [Secondary storage guide](../guides/secondary-storage.md): how to set up Elasticsearch or a relational database for a cluster.
- [Backup guide](../guides/backup.md): how `snapshotRepository` takes part in a backup.
- [Getting started](../getting-started.md): the order in which you create the resources.
