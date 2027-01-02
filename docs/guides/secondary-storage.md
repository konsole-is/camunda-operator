# Secondary storage

Camunda keeps its data in two places. Primary storage is the Zeebe log and state on the broker volumes. Secondary storage holds the exported data that Operate, Tasklist, and the search API read, and Camunda describes it in [Configure secondary storage](https://docs.camunda.io/docs/self-managed/concepts/secondary-storage/configuring-secondary-storage/). The operator supports two backends: Elasticsearch through the ECK operator, and PostgreSQL through the CloudNativePG operator or on a server you run. A `CamundaCluster` does not name the backend. It names a [contract](../crds/index.md#contracts) in `spec.storage`, and the contract points at the backend: a `SearchConfig` for Elasticsearch, or a `DatabaseConfig` for PostgreSQL. A cluster names exactly one of them.

This guide tells you which backend to pick, which resources to create for each backend, and in which order.

## Choose a backend

| | Elasticsearch | PostgreSQL |
| --- | --- | --- |
| Who runs the backend | The controller of a search server class. The class `eck` runs Elasticsearch with the ECK operator. Or you. | The controller of a database server class, such as CloudNativePG, or you. See [PostgreSQL](#postgresql). |
| What you create | One `SearchServer`, or a `SearchConfig` for your own server. | One `DatabaseServer` and one `Database`, or a `DatabaseServerConfig` for your own server and one `Database`. |
| Versions | Camunda 8.9: Elasticsearch 8.19 or later, or 9.2 or later. Camunda 8.10: Elasticsearch 8.19 or later, or 9.4 or later. See [Secondary storage](../crds/camundacluster.md#secondary-storage). | See [The PostgreSQL version](../crds/databaseserver.md#the-postgresql-version). |
| Backup | Elasticsearch snapshots, through [LogicalBackupSearch](../crds/logicalbackupsearch.md). | A `pg_dump` of the database plus a Zeebe backup of primary storage, through [LogicalBackupRDBMS](../crds/logicalbackuprdbms.md). |
| Optimize | Supported. | Not supported. Camunda Optimize needs Elasticsearch or OpenSearch. |
| Not supported by the operator | OpenSearch. The operator does not model it. | Other database engines. `DatabaseServerConfig` accepts `engine: postgres` only. |

If you need Optimize, pick Elasticsearch. If you already run PostgreSQL and do not need Optimize, you can pick PostgreSQL. Camunda compares the throughput and the sizing of the backends in [Size your environment](https://docs.camunda.io/docs/components/best-practices/architecture/sizing-your-environment/#secondary-storage).

## One cluster per backend

A backend belongs to one `CamundaCluster`. Camunda fixes the index names in Elasticsearch and the tables in a database, so two clusters on one backend write each other's data. Give every cluster its own `SearchServer` or its own `Database`, each with its own contract. Two clusters can share one PostgreSQL server, each with its own database, see [One server per orchestration cluster](#one-server-per-orchestration-cluster).

If a second cluster names a backend that another cluster holds, the operator keeps the second cluster suspended. Its `Ready` condition reads `False` with reason `StorageAlreadyAttached`. The [CamundaCluster reference](../crds/camundacluster.md#secondary-storage) has the rule in full.

## Elasticsearch

Prerequisite: the ECK operator is installed in the Kubernetes cluster, and the camunda-operator started after the ECK CRDs were installed. A `SearchServer` of the class `eck` runs Elasticsearch through ECK. The operator creates that class when it starts.

This chain is ready to apply in [`config/example/camunda-cluster/elasticsearch`](https://github.com/konsole-is/camunda-operator/tree/main/config/example/camunda-cluster/elasticsearch). The link opens the main branch. For a release, open the same path under the tag of the release.

1. Create a `SearchServer` of the class `eck`. The sizes below are for trying out. For production, use more nodes and larger volumes. On one node, the Camunda indices get no replica, so the node keeps green health. [Node count](../crds/searchconfig.md#node-count) has the rule.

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
      instances: 1
      size:
        resources:
          requests:
            cpu: 500m
            memory: 1Gi
      storage:
        size: 16Gi
      searchConfig: my-storage-config
    ```

2. Wait until the `SearchServer` is `Ready` with reason `Healthy`.

    ```bash
    kubectl wait searchserver/my-cluster-es -n my-cluster-ns --for=condition=Ready --timeout=15m
    ```

    The first start takes some minutes while ECK pulls the image and forms the cluster. When it is done, the status reads:

    ```yaml
    status:
      conditions:
        - type: Ready
          status: "True"
          reason: Healthy
    ```

    If `Ready` stays `False`, read the message of the `Ready` condition with `kubectl get searchserver my-cluster-es -n my-cluster-ns -o yaml`.

3. Make sure that the `SearchConfig` `my-storage-config` exists in the same namespace and is `Ready` with reason `Healthy`. The operator created it for you. `VERSION` is the version that the Elasticsearch server reports.

    ```bash
    kubectl get searchconfig my-storage-config -n my-cluster-ns
    ```

    ```
    NAME                READY   REASON    VERSION   AGE
    my-storage-config   True    Healthy   9.4.10    2m
    ```

4. Name the `SearchConfig` in `spec.storage.search` of the `CamundaCluster`. The `CamundaCluster` must be in the same namespace as the `SearchConfig`, because `spec.storage` holds a name without a namespace.

    ```yaml
    apiVersion: core.camunda.io/v1
    kind: CamundaCluster
    metadata:
      name: my-cluster
      namespace: my-cluster-ns
    spec:
      version: "8.9.9"
      platformConfigRef: "my-platform-config"
      storage:
        search: "my-storage-config"
    ```

```mermaid
graph LR
    SS[SearchServer] -.->|class| CLS[SearchServerClass eck]
    SS -->|creates| ECK["Elasticsearch (ECK operator, external)"]
    SS -->|publishes| SC[SearchConfig]
    CC[CamundaCluster] -.->|storage.search| SC
```

The contract carries the endpoint, the user Secret `my-cluster-es-es-user`, and the CA of the self-signed certificate. For backups, also set `spec.backupStorage.objectStorageRef`, see [Backup](./backup.md). [SearchServer](../crds/searchserver.md) has the credentials and the status, and links every field.

## PostgreSQL

The chain has two halves. The first half is the server, and you get it in one of two ways. The second half is the logical database on that server, and it is the same either way.

[`config/example/camunda-cluster/rdbms`](https://github.com/konsole-is/camunda-operator/tree/main/config/example/camunda-cluster/rdbms) on the main branch is ready to apply. It takes the `DatabaseServer` route, and it holds the `Database`, the platform configuration, and the `CamundaCluster`.

| | A `DatabaseServer` | A server you run |
| --- | --- | --- |
| Who runs PostgreSQL | The controller of its class. The class `cloudnative-pg` runs it with the CloudNativePG operator, in your Kubernetes cluster. | You. The server can run in the cluster or outside it, for example as a managed service. |
| What you create | One `DatabaseServer`. | A Secret for admin credentials, a Secret for CA certificates and a `DatabaseServerConfig`. |
| Admin credentials | The controller of the class writes them into a Secret. | You write them. |
| Point-in-time restore | `spec.pitr` gives the server a continuous archive, and a [PointInTimeRestore](../crds/pointintimerestore.md) rolls the server back for you. | Only if you archive the server yourself and roll it back before you create the restore. |
| Prerequisite | For the class `cloudnative-pg`, the CloudNativePG operator. `spec.pitr` also needs the Barman Cloud plugin and cert-manager. | Nothing on the Kubernetes cluster. |

### One server per orchestration cluster

Give every orchestration cluster a PostgreSQL server of its own. Two clusters can share one server with a database each, and the operator allows it. A shared server gives up two things.

A point-in-time restore rolls back the whole server, not one database. Every database on it goes back to the same point. A restore for one cluster therefore erases the recent data of every other cluster on that server. A `PointInTimeRestore` holds in `Pending` while more than one `Database` uses the server. Its `Ready` condition reads `False` with reason `SharedServer`. The hold lifts when one `Database` is left.

Sizing and the version are shared too. One `DatabaseServer` has one size, one instance count, one set of volumes, and one PostgreSQL major. A change to any of them reaches every cluster on the server. When a change restarts the instances, every cluster on the server sees that restart. The major cannot change once the server runs, see [The PostgreSQL version](../crds/databaseserver.md#the-postgresql-version).

A shared server is cheaper, and it fits a fleet of small clusters that never needs a point-in-time restore. Choose it only when you accept both losses above.

### Run the server with a DatabaseServer

Prerequisites: the CloudNativePG operator is installed in the Kubernetes cluster, and the camunda-operator started after its CRDs were installed. Point-in-time recovery also needs the Barman Cloud plugin and cert-manager. See [Installation](../installation.md#install-cloudnativepg-and-the-barman-cloud-plugin).

1. Create a `DatabaseServer` of the class `cloudnative-pg`. The operator creates that class when it starts. The sizes below are for production. Leave out `pitr` and `backupStorage` when you do not need a point-in-time restore.

    ```yaml
    apiVersion: core.camunda.io/v1
    kind: DatabaseServer
    metadata:
      name: my-db
      namespace: my-cluster-ns
    spec:
      class: cloudnative-pg
      version: "17"
      size:
        resources:
          requests: { cpu: "1", memory: "2Gi" }
      instances: 2
      storage:
        size: 64Gi
      pitr:
        retentionDays: 30
      backupStorage:
        objectStorageRef: my-backup-bucket
      databaseServerConfig: my-db-server
    ```

    `objectStorageRef` names an [ObjectStorageConfig](../crds/objectstorageconfig.md). The [backup guide](./backup.md#the-bucket) creates one.

2. Wait until the `DatabaseServer` is `Ready` with reason `Healthy`.

    ```bash
    kubectl wait databaseserver/my-db -n my-cluster-ns --for=condition=Ready --timeout=15m
    ```

    The first start pulls the PostgreSQL image, bootstraps the instances, and takes the first base backup of the archive. When it is done, the status reads:

    ```yaml
    status:
      version: "17"
      conditions:
        - type: Ready
          status: "True"
          reason: Healthy
    ```

    The server publishes the `DatabaseServerConfig` `my-db-server` in the same namespace, with the host `my-db-rw.my-cluster-ns.svc`, port 5432, and the Secret `my-db-superuser` as its admin credentials. The contract also names a [public CA Secret](../crds/databaseserver.md#endpoints-and-credentials). With `pitr` it also carries `pitr.enabled: true` and `pitr.recovery: operator`.

    [DatabaseServer](../crds/databaseserver.md) covers the class, sizing, point-in-time recovery, and the rollback in full. [CloudNativePGSettings](../crds/cloudnativepgsettings.md) covers the image, scheduling, and monitoring of the class `cloudnative-pg`.

3. Continue with [The logical database](#the-logical-database). Use `serverRef: my-db-server`.

### Use a server that you run

Prerequisites: a PostgreSQL server that the operator can reach over the network, and an admin user that can create databases and roles. The steps below use a server at `postgres.my-cluster-ns.svc` on port `5432` and an admin user `postgres`.

1. Create a Secret with the admin credentials in the namespace of the `CamundaCluster`. The `DatabaseServerConfig` names it by name, and reads it from its own namespace.

    ```yaml
    apiVersion: v1
    kind: Secret
    metadata:
      name: my-db-server-admin-credentials
      namespace: my-cluster-ns
    type: Opaque
    stringData:
      username: postgres
      password: change-me
    ```

2. Ask your provider for the public CA certificates for this host. Save them as `ca.crt` in PEM format. Keep private keys out of the bundle.

    ```bash
    kubectl create secret generic my-db-server-ca -n my-cluster-ns --from-file=ca.crt
    ```

3. Create a `DatabaseServerConfig` in the namespace of the cluster. It names both Secrets.

    ```yaml
    apiVersion: core.camunda.io/v1
    kind: DatabaseServerConfig
    metadata:
      name: my-db-server
      namespace: my-cluster-ns
    spec:
      engine: postgres
      host: "postgres.my-cluster-ns.svc"
      port: 5432
      caSecretRef:
        name: my-db-server-ca
        key: ca.crt
      adminCredentialsSecretRef:
        name: my-db-server-admin-credentials
    ```

4. Wait until the `DatabaseServerConfig` is `Ready` with reason `Healthy`. The operator connects to the server with the admin credentials. It reports the major version and the identity of the instance:

    ```yaml
    status:
      serverVersion: "17"
      systemIdentifier: "7412345678901234567"
      conditions:
        - type: Ready
          status: "True"
          reason: Healthy
          message: Reached the server. It runs PostgreSQL 17
    ```

    If the operator cannot reach the server, or the server rejects the credentials, the reason is `ConnectionFailed`. The message names the endpoint and the error:

    ```yaml
    status:
      conditions:
        - type: Ready
          status: "False"
          reason: ConnectionFailed
          message: "Connecting to postgres.my-cluster-ns.svc:5432: failed to connect: password authentication failed for user \"postgres\""
    ```

    If the reason is `MissingSecret`, the Secret or one of its keys does not exist.

### The logical database

Both paths above end with a `DatabaseServerConfig` in the namespace of the cluster. The steps below turn it into secondary storage. They use the contract `my-db-server`.

1. Create a `Database` in the namespace of the `CamundaCluster`. The `Database` resolves `serverRef` in its own namespace. It publishes the `DatabaseConfig` there, where the cluster reads it. The `DatabaseConfig` takes the name of the `Database` unless you set `databaseConfig`.

    ```yaml
    apiVersion: core.camunda.io/v1
    kind: Database
    metadata:
      name: my-camunda-db
      namespace: my-cluster-ns
    spec:
      serverRef: "my-db-server"
      databaseName: "camunda"
    ```

2. Wait until the `Database` is `Ready` with reason `Healthy`.

    ```bash
    kubectl wait database/my-camunda-db -n my-cluster-ns --for=condition=Ready --timeout=5m
    ```

    If the reason is `ServerIdentityUnknown`, the `DatabaseServerConfig` has not reached the server yet. Read its `Ready` condition.

3. Make sure that the `DatabaseConfig` `my-camunda-db` exists in `my-cluster-ns` and is `Ready` with reason `Healthy`. The `Database` created it.

    ```bash
    kubectl get databaseconfig my-camunda-db -n my-cluster-ns
    ```

4. Name the `DatabaseConfig` in `spec.storage.database` of the `CamundaCluster`:

    ```yaml
    apiVersion: core.camunda.io/v1
    kind: CamundaCluster
    metadata:
      name: my-cluster
      namespace: my-cluster-ns
    spec:
      storage:
        database: my-camunda-db
      # ... version, platformConfigRef, and the rest of your cluster
    ```

```mermaid
graph LR
    DBS[DatabaseServer] -->|publishes| DBSC
    DB[Database] -.->|serverRef| DBSC[DatabaseServerConfig]
    DBSC -.->|caSecretRef| CA["Public CA Secret"]
    DBSC -.->|adminCredentialsSecretRef| ADM["Secret with the admin credentials"]
    DB -->|"SQL: CREATE DATABASE, CREATE ROLE"| PG["PostgreSQL server"]
    DB -->|creates| DBC[DatabaseConfig]
    CC[CamundaCluster] -.->|storage.database| DBC
```

The `Database` also creates the database, its roles, and their credential Secrets. [Database](../crds/database.md) names them, and says how to rotate a password and what deletion keeps.

For each kind, see [DatabaseServerConfig](../crds/databaseserverconfig.md), [Database](../crds/database.md), and [DatabaseConfig](../crds/databaseconfig.md).

## Bring your own backend

If you already run Elasticsearch or a PostgreSQL database that the operator does not manage, write the contracts by hand. The `CamundaCluster` does not know who created them.

The rule of [one cluster per backend](#one-cluster-per-backend) holds for a hand-written contract. Write one contract per backend.

For Elasticsearch, write a `SearchConfig`. Create the Secret with the username and password first. The endpoint can serve a certificate that the orchestration cluster does not trust by default. In that case, name the CA Secret as well.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: my-elasticsearch-credentials
  namespace: my-cluster-ns
type: Opaque
stringData:
  username: camunda
  password: change-me
---
apiVersion: core.camunda.io/v1
kind: SearchConfig
metadata:
  name: my-storage-config
  namespace: my-cluster-ns
spec:
  engine: elasticsearch
  endpoint: "https://elasticsearch.example.com:9200"
  credentialsSecretRef:
    name: my-elasticsearch-credentials
    usernameKey: username
    passwordKey: password
  # Only when the certificate of the endpoint is not trusted by default.
  caSecretRef:
    name: my-elasticsearch-ca
    key: ca.crt
  # The number of data nodes. It sets the default index replica count.
  nodeCount: 3
```

Without `nodeCount`, Camunda keeps its own default replica count, see [Node count](../crds/searchconfig.md#node-count). The cluster names the contract in `spec.storage.search`, as in step 4 of [Elasticsearch](#elasticsearch).

The operator connects to the endpoint with these credentials and reads the version of the server. It connects from its own namespace, so use a name that resolves there, such as `elasticsearch.my-es-ns.svc`, and let network policies allow the connection. The user needs the `monitor` cluster privilege. If the operator cannot connect, the `SearchConfig` reports `ConnectionFailed` and the cluster waits with `ServerVersionUnknown`. See [Server version](../crds/searchconfig.md#server-version).

For PostgreSQL, write a `DatabaseServerConfig` for the server and a `DatabaseConfig` for the database. Both live in the namespace of the cluster. Create the database, the application role, and the credentials Secret on your side first. The `DatabaseServerConfig` still needs admin credentials and a [public CA bundle](../crds/databaseserverconfig.md#server-ca).

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseConfig
metadata:
  name: my-camunda-db
  namespace: my-cluster-ns
spec:
  serverRef: my-db-server
  databaseName: camunda
  credentialsSecretRef:
    name: my-camunda-db-credentials
    usernameKey: username
    passwordKey: password
```

The cluster names the `DatabaseConfig` in `spec.storage.database`, as in step 4 of [The logical database](#the-logical-database).

The reference pages describe each contract: [SearchConfig](../crds/searchconfig.md), [DatabaseConfig](../crds/databaseconfig.md), and [DatabaseServerConfig](../crds/databaseserverconfig.md). A backup of a hand-written `SearchConfig` needs `snapshotRepository` set by hand, after you register the repository yourself. A backup of a hand-written `DatabaseConfig` needs `backupCredentialsSecretRef`. The [backup guide](./backup.md) shows both.

## Related

- [Getting started](../getting-started.md): the full path from an empty namespace to a running orchestration cluster.
- [Backup](./backup.md): how backups work on each backend, and which bucket both sides must share.
- [SearchConfig](../crds/searchconfig.md): the contract that a `CamundaCluster` on Elasticsearch names in `spec.storage.search`.
- [SearchServer](../crds/searchserver.md): the kind that asks for a search server of a class and creates the contract.
- [SearchServerClass](../crds/searchserverclass.md): the class that names who provides the server.
- [DatabaseServer](../crds/databaseserver.md): the kind that asks for a PostgreSQL server of a class and creates the contract.
- [DatabaseServerClass](../crds/databaseserverclass.md): the class that names who provides the server.
- [DatabaseServerConfig](../crds/databaseserverconfig.md): the contract that describes a PostgreSQL server and its admin credentials.
- [Database](../crds/database.md): the kind that prepares a logical database and creates its `DatabaseConfig`.
- [DatabaseConfig](../crds/databaseconfig.md): the contract that describes one logical database and its credentials. A `CamundaCluster` on PostgreSQL names it in `spec.storage.database`.
- [CamundaCluster](../crds/camundacluster.md): the orchestration cluster, and the meaning of `spec.storage`.
