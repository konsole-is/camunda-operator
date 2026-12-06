# DatabaseConfig

`DatabaseConfig` is a namespaced [contract](index.md#contracts) kind that describes one logical database: its server, its name, and the application credentials. A `Database` creates it, or you create it by hand.

An orchestration cluster with a relational database as secondary storage connects to one logical database. This kind carries the name and the credentials of that database. The operator checks the references of the contract and reports the result on `Ready`. It creates nothing from it.

The contract is in the namespace of the consumer. A `CamundaCluster` finds it by name in its own namespace, through `spec.storage.database`. The host and the port are not in this contract. Consumers read them from the `DatabaseServerConfig` that `serverRef` names in the same namespace.

| Role | Who |
| --- | --- |
| Producers | [Database](database.md) (after it creates the logical database, named by its `databaseConfig` field), or you, by hand, for a database created outside the operator |
| Consumers | [CamundaCluster](camundacluster.md) (through `spec.storage.database`), [LogicalBackupRDBMS](logicalbackuprdbms.md) (through the storage of its cluster, with `backupCredentialsSecretRef`), [DatabaseBackup](databasebackup.md) (through `databaseConfigRef`, with `backupCredentialsSecretRef`), [DatabaseRestore](databaserestore.md) (through `databaseConfigRef`, with `credentialsSecretRef`) |

The smallest contract names the server, the database, and the application credentials:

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

A cluster uses it through `spec.storage.database`:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaCluster
metadata:
  name: my-cluster
  namespace: my-cluster-ns
spec:
  storage:
    database: my-camunda-db
  # ... the rest of your cluster
```

```mermaid
graph LR
    DB[Database] --> DBC[DatabaseConfig]
    DBC -.->|serverRef| DBSC[DatabaseServerConfig]
    DBC -.->|credentialsSecretRef, backupCredentialsSecretRef| SEC[Secret]
    CC[CamundaCluster] -.->|storage.database| DBC
    LBR[LogicalBackupRDBMS] -.->|through the storage of the cluster| DBC
    DBB[DatabaseBackup] -.->|databaseConfigRef| DBC
    DBR[DatabaseRestore] -.->|databaseConfigRef| DBC
```

## Validation checks

The operator checks these references, in the namespace of the contract:

- The [DatabaseServerConfig](databaseserverconfig.md) named in `serverRef` exists.
- The Secret in `credentialsSecretRef` exists and holds `usernameKey` and `passwordKey`.
- If `backupCredentialsSecretRef` is set, that Secret exists and holds its `usernameKey` and `passwordKey`.

If the `DatabaseServerConfig` is missing, `Ready` is `False` with reason `InvalidReference`. If a Secret or a key is missing, `Ready` is `False` with reason `MissingSecret`. The message names the missing object. The operator checks again when the contract, a referenced Secret, or the referenced `DatabaseServerConfig` changes.

## Backups

A `LogicalBackupRDBMS` dumps the database with the user in `backupCredentialsSecretRef`. If the field is not set, the backup reports `MissingSecret` and does not run. Set it on every database that you want to back up.

## Status

`kubectl get databaseconfig` shows `Ready`, its reason, the name of the logical database, and the age.

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Healthy` | The `DatabaseServerConfig` and all referenced Secrets exist and hold the required keys. | Nothing. |
| `Ready` | `InvalidReference` | The `DatabaseServerConfig` named by `serverRef` does not exist in the namespace of this contract. | Create the `DatabaseServerConfig` in this namespace, or fix the name. |
| `Ready` | `MissingSecret` | A Secret named by `credentialsSecretRef` or `backupCredentialsSecretRef` is missing, or it lacks a configured key. | Create the Secret, or add the key. The message names the Secret and the key. |

`status.observedGeneration` is the last generation of the contract that the operator validated.

## Fields

The [API reference](api-reference.md#databaseconfig) lists every field of `DatabaseConfig`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `spec.serverRef` and `spec.databaseName` must not be empty.
- Every field of a Secret reference must not be empty.
- No field is immutable.

## A production-shaped example

A contract with a separate backup user for database dumps:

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
  backupCredentialsSecretRef:
    name: my-camunda-db-backup-credentials
    usernameKey: username
    passwordKey: password
```

## Related

- [DatabaseServerConfig](databaseserverconfig.md): the server of this database, named by `serverRef`. It carries the engine, the host, and the port.
- [Database](database.md): creates the logical database and its users, then creates this contract.
- [CamundaCluster](camundacluster.md): connects to this database when its `spec.storage.database` names this contract.
- [LogicalBackupRDBMS](logicalbackuprdbms.md): dumps this database with `backupCredentialsSecretRef`.
- [DatabaseBackup](databasebackup.md): dumps this database with `backupCredentialsSecretRef`, with no cluster.
- [DatabaseRestore](databaserestore.md): writes a dump back into this database with `credentialsSecretRef`.
- [Secondary storage guide](../guides/secondary-storage.md): how to set up a relational database for a cluster.
- [Backup guide](../guides/backup.md): how to back up a relational cluster.
- [Getting started](../getting-started.md): the order in which you create the resources.
