# SearchConfig

`SearchConfig` is a namespaced [contract](index.md#contracts) kind that tells an orchestration cluster where its search engine is and how to authenticate. An `ElasticsearchCluster` creates it, or you create it by hand. The only engine is `elasticsearch`.

The orchestration cluster needs the connection details and the credentials of its search engine. This kind carries them, so the producer of the search engine and the cluster that uses it do not need to know each other. The operator provisions nothing from it. It checks the references and reports the result on `Ready`.

The contract lives in the namespace of the consuming cluster. A `CamundaCluster` finds it by name in its own namespace.

| Role | Who |
| --- | --- |
| Producers | [ElasticsearchCluster](elasticsearchcluster.md) (named by its `searchConfig` field), or you, by hand |
| Consumers | [CamundaCluster](camundacluster.md) through `spec.storage.search`. [CamundaOptimize](camundaoptimize.md), and the backup and restore kinds, read the contract of their cluster. |

A cluster on a relational database names a [DatabaseConfig](databaseconfig.md) in `spec.storage.database` instead. [Secondary storage](../guides/secondary-storage.md) shows both forms.

!!! note "SecondaryStorageConfig is removed"
    Earlier releases had a `SecondaryStorageConfig` kind. It is gone, with no migration. For Elasticsearch, copy the fields of its `spec.elasticsearch` block into a `SearchConfig` with `engine: elasticsearch`. For a relational database, name its `DatabaseConfig` directly. Then set `spec.storage` on the cluster.

The smallest contract names the endpoint and the credentials:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchConfig
metadata:
  name: my-storage-config
  namespace: my-cluster-ns
spec:
  engine: elasticsearch
  endpoint: "https://my-cluster-es:9200"
  credentialsSecretRef:
    name: my-cluster-es-credentials
    usernameKey: username
    passwordKey: password
```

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
    ESC[ElasticsearchCluster] -->|searchConfig| SC[SearchConfig]
    SC -.->|credentialsSecretRef, caSecretRef| SEC[Secret]
    CC[CamundaCluster] -.->|storage.search| SC
    LBE[LogicalBackupElasticsearch] -.->|through the storage of the cluster| SC
```

## One cluster per search engine

One `CamundaCluster` writes one search engine. The operator claims the address of the endpoint, not the contract. Two contracts that name one address are one backend, in any namespace. A deleted contract does not free the backend for another cluster. [Secondary storage](camundacluster.md#secondary-storage) of the cluster reference has the rule in full, and the reasons a cluster reports on `Ready` for its backend.

## Node count

`nodeCount` is the number of data nodes of the Elasticsearch cluster. A consumer that sets no index replica count of its own takes its count from it. One node gives 0 replicas. Two or more nodes give 1 replica. A one-node Elasticsearch then keeps green health while Camunda writes to it.

An [ElasticsearchCluster](elasticsearchcluster.md) fills `nodeCount` from its `replicas`. For an Elasticsearch that you run yourself, set it by hand:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchConfig
metadata:
  name: my-storage-config
  namespace: my-cluster-ns
spec:
  engine: elasticsearch
  endpoint: "https://my-cluster-es:9200"
  credentialsSecretRef:
    name: my-cluster-es-credentials
  nodeCount: 1
```

Without `nodeCount`, each consumer keeps the default of its Camunda application. The consumers are [CamundaCluster](camundacluster.md#index-replicas) and [CamundaOptimize](camundaoptimize.md#index-replicas), and each one can set its own count.

## Validation checks

The operator makes sure that the Secret in `credentialsSecretRef` exists and holds `usernameKey` and `passwordKey`. If `caSecretRef` is set, it makes sure that this Secret exists and holds `key`. Both Secrets must be in the namespace of the contract. The operator checks again when you edit the contract or a referenced Secret.

The operator does not connect to the endpoint. A wrong or unreachable endpoint still gives `Ready` `True`. The Camunda pods then do not become ready, and the [CamundaCluster](camundacluster.md#status) reports it on its own `Ready` condition.

A change of the spec, `nodeCount` included, restarts the pods of every `CamundaCluster` that uses the contract.

## Deletion

Deleting the contract removes nothing from the search engine. A `CamundaCluster` that names it reports `Ready` `False` with reason `InvalidReference`, and its running workloads stay.

## Status

`kubectl get searchconfig` shows `Ready`, its reason, the engine, and the age.

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Healthy` | All referenced Secrets exist and hold the required keys. | Nothing. |
| `Ready` | `MissingSecret` | A Secret named by `credentialsSecretRef` or `caSecretRef` is missing, or it lacks a configured key. | Create the Secret, or add the key. The message names the Secret and the key. |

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

## Fields

The [API reference](api-reference.md#searchconfig) lists every field of `SearchConfig`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `spec.engine` must be `elasticsearch`.
- `spec.endpoint` must be a valid `http` or `https` URL.
- `spec.caSecretRef` is only valid when the endpoint is `https`.
- `spec.nodeCount` must be at least 1.
- `spec.snapshotRepository` must match `^[a-zA-Z0-9][a-zA-Z0-9._-]*$` and must be at most 253 characters.
- No field is immutable.

## An ECK cluster with a self-signed certificate

A manifest for an ECK cluster with a self-signed certificate and a registered snapshot repository. The names are the ones that an `ElasticsearchCluster` named `my-cluster-es` publishes:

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

- [ElasticsearchCluster](elasticsearchcluster.md): creates and refreshes this contract, named by its `searchConfig` field.
- [CamundaCluster](camundacluster.md): uses this contract through `spec.storage.search`.
- [DatabaseConfig](databaseconfig.md): the contract that a cluster on a relational database names in `spec.storage.database`.
- [LogicalBackupElasticsearch](logicalbackupelasticsearch.md): finds this contract through the storage of the cluster that it backs up.
- [Secondary storage guide](../guides/secondary-storage.md): how to set up Elasticsearch or a relational database for a cluster.
- [Backup guide](../guides/backup.md): how `snapshotRepository` takes part in a backup.
- [Getting started](../getting-started.md): the order in which you create the resources.
