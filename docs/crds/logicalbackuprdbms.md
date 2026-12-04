# LogicalBackupRDBMS

`LogicalBackupRDBMS` is one backup of a `CamundaCluster` that stores its data in a relational database. You create it, or another tool creates it for you.

An orchestration cluster on a relational database holds its data in two places. The Zeebe log and snapshots are the primary storage. The exported relational data is the secondary storage. One `LogicalBackupRDBMS` writes one `pg_dump` of the whole logical database to the backup bucket. Then it takes one Zeebe backup of the primary storage. Together they are one restore point for a [LogicalRestoreRDBMS](logicalrestorerdbms.md).

One resource is one backup. The spec is immutable, and the backup runs once. To take another backup, or to retry a failed one, create a new resource. `kubectl get lbrdbms` lists the backups with their phase, step, and backup ID.

Before you create a backup, make sure that:

- The `CamundaCluster` has `spec.backupStorageRef` and is `Ready` for its current generation. Every Zeebe pod runs the current pod template, and that template uses the bucket that the `ObjectStorageConfig` declares. Zeebe runs the Camunda version in `status.management.version` of the cluster. It is not suspended.
- The `DatabaseConfig` of the cluster has `backupCredentialsSecretRef`.
- The `DatabaseServerConfig` is `Ready` and has `status.serverVersion`.
- The backup lives in the namespace of the cluster.

A `LogicalBackupRDBMS` named `<name>` creates a [DatabaseBackup](databasebackup.md) named `<name>` in its namespace, and `status.databaseBackup` names it. The `DatabaseBackup` dumps the `DatabaseConfig` of the cluster to the bucket of `spec.backupStorageRef` of the cluster. Its pod runs under the ServiceAccount that the cluster publishes in `status.serviceAccountName`. When the dump is in the bucket, `status.objectKey` records its key. Then the operator requests the Zeebe backup, which Camunda writes to the same bucket. `status.zeebeBackupId` records its ID.

The `DatabaseBackup` carries the labels `camunda.io/logical-backup-rdbms: <name>` and `camunda.io/cluster: <cluster>`. Its Job `<name>-dump` and the pod of the Job carry `camunda.io/database-backup: <name>`. The [DatabaseBackup](databasebackup.md) page says when its Job goes and how to read its logs.

The smallest backup names the cluster:

```yaml
apiVersion: core.camunda.io/v1
kind: LogicalBackupRDBMS
metadata:
  name: my-cluster-backup
  namespace: my-cluster-ns
spec:
  clusterRef:
    name: my-cluster
```

```mermaid
graph LR
    LB[LogicalBackupRDBMS] -.->|clusterRef| CC[CamundaCluster]
    CC -.->|storage.database| DBC[DatabaseConfig]
    DBC -.->|serverRef| DBS[DatabaseServerConfig]
    CC -.->|backupStorageRef| OSC[ObjectStorageConfig]
    LB -->|creates| DB["DatabaseBackup <name>"]
    DB -->|uploads the dump| BUCKET["Bucket (external)"]
    LB -->|requests Zeebe backup| CC
    OSC -.-> BUCKET
```

## Pod settings

The dump pod takes its settings from `spec.backup.dump` of the cluster. If this resource sets `spec.dump`, that block replaces the cluster block as a whole. The two never merge. The image that runs `pg_dump` always comes from the cluster: `spec.backup.dump.postgresImage`, or `postgres:<serverVersion>` by default. The `extraEnv` and `extraEnvFrom` of this resource reach the container that runs `pg_dump` only, never the container that uploads.

## One operation at a time

A cluster holds one backup or one restore at a time. A backup that finds another backup or a restore on the cluster waits in `Pending` with reason `BackupInProgress`, and the message names the holder. A restore also suspends the cluster, so the backup can wait with reason `ClusterSuspended` instead. The backup starts on its own when the holder gives the cluster back. After a backup ends, no other backup or restore of the cluster starts until the Job of its `DatabaseBackup` has stopped. Its `Ready` message says so while it waits.

## Time limits

The dump Job fails after `activeDeadlineSeconds`, 24 hours by default. A dependency can stop resolving during the run. Examples are a deleted Secret, an image that does not pull, and a management API that does not answer. The backup then waits 10 minutes for it to recover. After that, the backup fails. A `DatabaseBackup` that waits before its dump starts, for example with reason `DatabaseBusy`, also holds the backup for 10 minutes at most. Then the backup fails and deletes that `DatabaseBackup`.

## Changes

While a backup runs, do not roll the cluster. Also do not change its backup storage, its `DatabaseConfig`, or its `DatabaseServerConfig`. While the dump runs, the backup compares it with the cluster. If the `DatabaseBackup` dumps another database than Zeebe runs, the backup fails at once and deletes the `DatabaseBackup`. The backup does the same if the dump goes to another bucket location than the backup recorded at the start. Before the Zeebe backup starts, the backup waits 10 minutes for the change to be reverted, then fails. After `status.zeebeBackupId` is set, a roll of Zeebe to another configuration fails the backup at once, also when the Zeebe backup completes. A dump and a Zeebe backup taken under different configurations do not form one restore point. A change of the Camunda version counts as a roll. Its message names the version in `status.version` and the current version. A backup on a cluster that is still rolling out waits with reason `Progressing` before it starts. If you delete and recreate the cluster under the same name during the run, the backup fails at once.

## Deletion

When you delete the backup, the operator deletes its `DatabaseBackup` and waits until it is gone. The `DatabaseBackup` removes the dump from the bucket first. The operator never deletes Zeebe backups.

The dump stays in the bucket in these cases:

- The `ObjectStorageConfig` of the backup, or its credentials Secret, is gone.
- The `ObjectStorageConfig` now points at another location.
- The bucket uses workload identity, and the ServiceAccount of the cluster is gone. The cluster deletes its ServiceAccount when you delete the cluster. So delete the backups of a cluster on workload identity before the cluster.

Then the Warning event `ArtifactCleanupFailed` on the `DatabaseBackup` and on the backup names the key of the dump that stays, and both resources go. Delete the object from the bucket by hand, see [DatabaseBackup: Deletion](databasebackup.md#deletion). While the deletion waits for the `DatabaseBackup`, the backup records one Normal event `WaitingForChild` that names it. The events of the `DatabaseBackup` say what holds it. The [Deletion section of DatabaseBackup](databasebackup.md#deletion) has the details.

A `DatabaseBackup` of the same name that the backup did not create stays. A backup that finds one fails at once, before it takes the cluster, and its message names that `DatabaseBackup`.

## Status

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Progressing` | The backup runs, or it waits for the cluster to finish a rollout or to publish its management API in `status.management`. | Wait. The message names the step or the wait. |
| `Ready` | `Completed` | The backup finished. `Ready` is `True`. | Nothing. Record `status.backupId` and `status.zeebeBackupId` for a restore. |
| `Ready` | `Failed` | The backup failed. | Read `status.failureMessage`. Correct the cause and create a new backup. |
| `Ready` | `ClusterSuspended` | The cluster is suspended: by `spec.suspend`, by a restore, or by the operator to keep two clusters off one backend. The backup waits. | Read the `Ready` condition of the cluster for the cause. |
| `Ready` | `BackupInProgress` | Another backup or a restore holds the cluster. This one waits. The message names the holder, or a Lease in its place that no backup or restore of the operator holds. | Wait for the named holder to give the cluster back. If the message names a claim Lease to delete, delete it. |
| `Ready` | `StorageTypeMismatch` | The cluster does not store its data in a relational database. | Use `LogicalBackupElasticsearch` for an Elasticsearch cluster. |
| `Ready` | `InvalidReference` | The cluster, its `DatabaseConfig`, `DatabaseServerConfig`, or `ObjectStorageConfig` does not exist. Or the server has no current `status.serverVersion`, or a `spec.dump.extraEnvFrom` source has a prefix that can set a `PG` or `UPLOAD_` variable, see [Validation rules](#validation-rules). A message that starts with `DatabaseBackup <name>:` comes from the `DatabaseBackup`, for example when the dump pod cannot pull its image. | Read the message. Create the resource, or wait for the `DatabaseServerConfig` to become `Ready`. For such a prefix, create a new backup with a prefix such as `MY_`. |
| `Ready` | `MissingSecret` | The `DatabaseConfig` has no `backupCredentialsSecretRef`, or that Secret or one of its keys does not exist. The backup waits in `Pending`. A message that starts with `DatabaseBackup <name>:` comes from the `DatabaseBackup`, for example when the dump pod cannot start for a missing Secret. | Set `backupCredentialsSecretRef` on the `DatabaseConfig` and create the Secret. |
| `Ready` | `MissingCredentials` | The static credentials of the bucket do not resolve. Before the backup starts, it waits in `Pending`. | Create the Secret that the `ObjectStorageConfig` names, with all of its keys. |
| `Ready` | `DatabaseBusy` | The `DatabaseBackup` waits because a restore writes the database. The message names the restore. | Wait for the restore to end. After 10 minutes the backup fails. |
| `Ready` | `ConnectionFailed` | The management API is unreachable or rejects the call. | Make sure that the cluster answers on its management port. After 10 minutes the backup fails. |

`status.phase` is `Pending`, `Running`, `Completed`, or `Failed`. `Completed` and `Failed` are terminal. `status.step` is `Dumping` or `ZeebeBackup`.

A restore needs these fields:

- `status.backupId` identifies the dump.
- `status.objectKey` is the full key of the dump in the bucket.
- `status.zeebeBackupId` is the Zeebe backup that pairs with the dump.
- `status.version` is the Camunda version of the cluster when the backup started. A restore of this backup sets this version on the cluster.
- `status.storageSizes.zeebe` is the recorded size of one Zeebe data volume, when the operator can compute it.

`status.databaseBackup` names the `DatabaseBackup` of the backup. `status.bucketRef` and `status.bucketLocation` record the bucket that holds the dump. `status.failureMessage` says why a `Failed` backup failed. `status.completionTime` is when the backup ended. `status.observedGeneration` is the last generation that the operator reconciled.

## Fields

The [API reference](api-reference.md#logicalbackuprdbms) lists every field of `LogicalBackupRDBMS`, with its type, whether it is required, its default, and its validation.

## Validation rules

- The whole `spec` is immutable. To retry, create a new resource.
- `spec.clusterRef.name` is required and must not be empty. The cluster must live in the namespace of the backup.
- A name in `spec.dump.extraEnv` must not start with `PG` or `UPLOAD_`.
- `spec.dump.scratchVolume.storageClassName` needs `sizeLimit`.
- `spec.dump.activeDeadlineSeconds` must be 1 or more.
- The API server accepts a `spec.dump.extraEnvFrom` source without a safe `prefix`. A safe prefix is not empty and does not start with `PG` or `UPLOAD_`. It is also not the start of one of these names, such as `P` or `UPLOAD`. For example, the prefix `P` and the key `GHOST` spell `PGHOST`. With an unsafe prefix, the backup stays in `Pending` with reason `InvalidReference`. Create a new backup with a safe prefix, such as `MY_`.

## A production-shaped example

A backup with a larger scratch volume and a shorter deadline for this run:

```yaml
apiVersion: core.camunda.io/v1
kind: LogicalBackupRDBMS
metadata:
  name: my-cluster-backup-20260819
  namespace: my-cluster-ns
spec:
  clusterRef:
    name: my-cluster
  dump:
    resources:
      requests:
        cpu: "1"
        memory: "2Gi"
    scratchVolume:
      sizeLimit: "50Gi"
      storageClassName: "standard"
    podAnnotations:
      sidecar.istio.io/inject: "false"
    activeDeadlineSeconds: 14400
```

After the backup completes, `kubectl get lbrdbms -n my-cluster-ns` shows the phase `Completed` and the backup ID.

## Related

- [DatabaseBackup](databasebackup.md): the dump that the backup creates, and the kind to back up a database without a cluster.
- [CamundaCluster](camundacluster.md): the cluster that the backup references. Its `backupStorageRef` names the bucket, and its `spec.backup.dump` shapes the dump pod.
- [DatabaseConfig](databaseconfig.md): names the database and the `backupCredentialsSecretRef` that the dump uses.
- [DatabaseServerConfig](databaseserverconfig.md): names the server. Its `status.serverVersion` picks the `pg_dump` version.
- [ObjectStorageConfig](objectstorageconfig.md): the bucket that holds the dump and the Zeebe backups.
- [LogicalBackupElasticsearch](logicalbackupelasticsearch.md): the backup kind for an Elasticsearch cluster.
- [BackupSchedule](backupschedule.md): creates backups of this kind on a cron schedule.
- [LogicalRestoreRDBMS](logicalrestorerdbms.md): restores a cluster from a completed backup of this kind.
- [Backup guide](../guides/backup.md): how to set up backup storage and take a backup.
- [Secondary storage guide](../guides/secondary-storage.md): how to choose and connect the secondary storage.
