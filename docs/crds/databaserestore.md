# DatabaseRestore

`DatabaseRestore` writes one dump back into one logical database. The dump comes from a [DatabaseBackup](databasebackup.md), or from a key in a bucket. It needs a [DatabaseConfig](databaseconfig.md) and an [ObjectStorageConfig](objectstorageconfig.md) in its namespace, and no `CamundaCluster`.

The restore writes into the database that exists. First it lists the dump with `pg_restore --list`, and a file that does not list fails the restore before it changes the database. Then it drops every table, view, and sequence that the application user of the `DatabaseConfig` owns, and runs `pg_restore` of the dump. It does not drop or create the database itself. Afterwards the database holds the objects of the dump and no other relation of that user.

A restore empties the database first, so a dump that passes the list but fails later leaves it partly restored.

One resource is one restore. The spec is immutable, and the restore runs once. To retry, create a new resource. `kubectl get dbrestore` lists the restores with their phase, their backup, and their `DatabaseConfig`.

Before you create a restore, make sure that:

- The `DatabaseConfig` names a `credentialsSecretRef` of the user that owns the database, and that Secret exists. A restore connects as this user, because only the owner of a table can drop it.
- The `DatabaseServerConfig` of the `DatabaseConfig` is `Ready` and has `status.serverVersion`.
- The `ObjectStorageConfig` that holds the dump lives in the namespace of the restore.
- No program uses the database. The restore does not stop the programs that already run on it. Stop them first.

A `DatabaseRestore` named `<name>` runs the Job `<name>-pg-restore` in its namespace. The Job and its pod carry the labels `camunda.io/database-restore: <name>` and `camunda.io/component: pg-restore`. A Job that ends on its own stays until you delete the restore, so that you can read its logs.

The smallest restore names the database and a completed backup:

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseRestore
metadata:
  name: my-keycloak-db-restore
  namespace: my-management-ns
spec:
  databaseConfigRef: my-keycloak-db
  source:
    backupRef:
      name: my-keycloak-db-20261203
```

```mermaid
graph LR
    DR[DatabaseRestore] -.->|databaseConfigRef| DBC[DatabaseConfig]
    DBC -.->|serverRef| DBS[DatabaseServerConfig]
    DR -.->|source.backupRef| DB[DatabaseBackup]
    DB -.->|status.bucketRef| OSC[ObjectStorageConfig]
    DR -->|creates| JOB["Job <name>-pg-restore"]
    BUCKET["Bucket (external)"] -->|downloads| JOB
    OSC -.-> BUCKET
```

## Source

`spec.source` names exactly one dump. `source.backupRef` names a `DatabaseBackup` in `Completed`, in the namespace of the restore. The restore reads the key and the bucket that the backup recorded. A backup that is not `Completed` holds the restore in `Pending` with reason `InvalidReference`.

`source.object` names a key in a bucket directly. It is the way back when only the bucket remains, for example after the loss of a Kubernetes cluster. Copy the key from `status.objectKey` of the old backup, or list the bucket under `<basePath>/<namespace>/_databases/<databaseConfigRef>/`.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseRestore
metadata:
  name: my-keycloak-db-restore
  namespace: my-management-ns
spec:
  databaseConfigRef: my-keycloak-db
  source:
    object:
      storageRef: my-backup-bucket
      key: backups/my-management-ns/_databases/my-keycloak-db/0c6d9a52-5be1-4f39-9d55-5c3e3c9a1b4e/database.dump
```

When the restore starts, it records the backup, the key, and the bucket in its status. Before the Job starts, the backup can go, or a new backup of the same name can replace it. The bucket can also move to another location. Then the restore waits 10 minutes, and fails. After the Job starts, the restore follows only the Job, and a change of the backup or the bucket does not reach it.

## Pod and permissions

The pod runs under the ServiceAccount of `spec.serviceAccountName`, or the default ServiceAccount of the namespace. A bucket with workload identity needs the account that its identity is bound to. The `psql` and `pg_restore` containers run `spec.postgresImage`, or `postgres:<serverVersion>` by default. `spec.pod` shapes the pod, and its `extraEnv` and `extraEnvFrom` reach every container.

The person who creates a `DatabaseRestore` chooses the account and the image of a pod that holds the credentials of the owner of the database. So the right to create a `DatabaseRestore` equals the right to create pods in its namespace. The helper roles whose names end in `databaserestore-editor-role` and `databaserestore-admin-role` give this right. The release manifest names them `camunda-operator-databaserestore-editor-role` and `camunda-operator-databaserestore-admin-role`, and the chart installs them with `rbac.helpers.enabled`, see [Installation](../installation.md). Give them only to a person who can create pods there.

## Other writers

A restore holds the database from before its Job starts until the restore ends. While it holds the database:

- No `CamundaCluster` starts on the database.
- A second `DatabaseRestore` of the database waits in `Pending` with reason `DatabaseBusy`. It starts when the first one ends.
- A `DatabaseBackup` of the database waits with reason `DatabaseBusy`.

A restore also waits with reason `DatabaseBusy` while a `DatabaseBackup` of the database runs. Thus no dump holds half of the old data and half of the new.

A restore that finds another writer, such as a running `LogicalRestoreRDBMS`, waits with reason `DatabaseBusy` too. The message names the writers.

A restore does not stop a `CamundaCluster` or another program that already runs on the database. Suspend that program before you create the restore, and resume it after the restore is `Completed`.

A restore whose controller owner is a resource of the group `core.camunda.io`, such as a `LogicalRestoreRDBMS`, does not hold the database. Its owner holds it. Before its Job starts, such a restore waits with reason `DatabaseBusy` until its owner holds the database that the restore writes. A controller owner of any other group does not change the rules above.

## Owned by a LogicalRestoreRDBMS

A [LogicalRestoreRDBMS](logicalrestorerdbms.md) writes the database of its cluster through a `DatabaseRestore` of its own name. The `LogicalRestoreRDBMS` controls it, and `status.databaseRestore` of the `LogicalRestoreRDBMS` names it. It reads the dump through `source.backupRef`, from the `DatabaseBackup` of the backup. It carries the labels `camunda.io/logical-restore-rdbms: <name>` and `camunda.io/cluster: <cluster>`.

The `LogicalRestoreRDBMS` holds the database and the cluster for it, until the `pg_restore` pod has stopped, also after a failure. It reports the waits and the failure of its `DatabaseRestore` in its own `Ready` condition. Deleting the `LogicalRestoreRDBMS` deletes the `DatabaseRestore` first. Do not delete such a `DatabaseRestore` by hand, because the `LogicalRestoreRDBMS` then fails.

## Time limits

The Job fails after `spec.pod.activeDeadlineSeconds`, 24 hours by default. A dependency can stop resolving after the restore starts, such as a deleted Secret or an image that does not pull. The restore then waits 10 minutes for it to recover. After that, the restore fails. A restore in `Pending` waits with no limit.

A restore that fails while its Job runs deletes the Job. It holds the database until the pods of the Job have stopped. A failed restore can leave a partly restored database. Correct the cause and create a new restore. A new restore starts from the same state, because it drops the relations of the user first.

## Deletion

When you delete the restore, the operator deletes its Job and waits until the pods of the Job are gone. Then it gives the database back. The database keeps what the restore wrote.

## Status

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Progressing` | The restore runs. | Wait. |
| `Ready` | `Completed` | The database holds the data of the dump. `Ready` is `True`. | Start the programs of the database again. |
| `Ready` | `Failed` | The restore failed. The database can hold a partial restore. | Read `status.failureMessage`. Correct the cause and create a new restore. |
| `Ready` | `InvalidReference` | The `DatabaseConfig`, its `DatabaseServerConfig`, the `DatabaseBackup`, or the `ObjectStorageConfig` does not exist. Or the backup is not `Completed`, the server has no current `status.serverVersion`, the bucket points at another location, or the pod cannot pull its image. | Read the message. Create the resource, or wait for it to become ready. |
| `Ready` | `MissingSecret` | The Secret of `credentialsSecretRef` or one of its keys does not exist, or the pod cannot start for a missing Secret. | Create the Secret with both keys. |
| `Ready` | `MissingCredentials` | The static credentials of the bucket do not resolve. | Create the Secret that the `ObjectStorageConfig` names, with all of its keys. |
| `Ready` | `DatabaseBusy` | Another writer, such as a restore, holds the database, or a backup dumps it. The message names it. | Wait for it to end. |

`status.phase` is `Pending`, `Restoring`, `Completed`, or `Failed`. `Completed` and `Failed` are terminal. A completed restore reads like this:

```yaml
status:
  phase: Completed
  jobName: my-keycloak-db-restore-pg-restore
  backupUID: 0c6d9a52-5be1-4f39-9d55-5c3e3c9a1b4e
  objectKey: backups/my-management-ns/_databases/my-keycloak-db/0c6d9a52-5be1-4f39-9d55-5c3e3c9a1b4e/database.dump
  bucketRef: my-backup-bucket
  bucketLocation: s3://my-backup-bucket/backups (region eu-west-1)
  database:
    server: my-db-server
    host: my-db-server-rw.my-management-ns.svc
    port: 5432
    name: keycloak
    serverVersion: "17"
  completionTime: "2026-12-03T09:41:52Z"
  observedGeneration: 1
  conditions:
    - type: Ready
      status: "True"
      reason: Completed
      message: the database holds the data of the dump
```

`status.backupUID` is empty for `source.object`. `status.database` is the database at the start of the restore. `status.failureMessage` says why a `Failed` restore failed. `status.firstFailedAt` is when a dependency of a running restore stopped resolving.

## Fields

The [API reference](api-reference.md#databaserestore) lists every field of `DatabaseRestore`, with its type, whether it is required, its default, and its validation.

## Validation rules

- The whole `spec` is immutable. To retry, create a new resource.
- `spec.databaseConfigRef` is required and must not be empty.
- `spec.source` sets exactly one of `backupRef` and `object`. The API server refuses a restore with both or neither: `set exactly one of backupRef and object`.
- `spec.source.object.storageRef` and `spec.source.object.key` must not be empty.
- `spec.pod.scratchVolume.storageClassName` needs `sizeLimit`.

## Related

- [DatabaseBackup](databasebackup.md): the backup that `source.backupRef` names.
- [DatabaseConfig](databaseconfig.md): names the database and the `credentialsSecretRef` that the restore uses.
- [DatabaseServerConfig](databaseserverconfig.md): names the server. Its `status.serverVersion` picks the `pg_restore` version.
- [ObjectStorageConfig](objectstorageconfig.md): the bucket that holds the dump.
- [LogicalRestoreRDBMS](logicalrestorerdbms.md): the restore of a whole `CamundaCluster` on a relational database.
- [Management plane guide](../guides/management-plane.md#back-up-and-restore-the-plane-databases): restore a database of a management plane.
