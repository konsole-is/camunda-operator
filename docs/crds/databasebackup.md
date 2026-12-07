# DatabaseBackup

`DatabaseBackup` is one `pg_dump` of one logical database, written to a bucket. It needs a [DatabaseConfig](databaseconfig.md) and an [ObjectStorageConfig](objectstorageconfig.md) in its namespace, and no `CamundaCluster`. Use it for a database that no cluster backs up, such as a database of a management plane. A [DatabaseRestore](databaserestore.md) writes the dump back.

One resource is one backup. The spec is immutable, and the backup runs once. To take another backup, or to retry a failed one, create a new resource. `kubectl get dbbackup` lists the backups with their phase, their `DatabaseConfig`, and their bucket.

Before you create a backup, make sure that:

- The `DatabaseConfig` has `backupCredentialsSecretRef`, and that Secret exists in the namespace of the backup.
- The `DatabaseServerConfig` of the `DatabaseConfig` is `Ready` and has `status.serverVersion`.
- The `ObjectStorageConfig` lives in the namespace of the backup. For static credentials, its Secret has every key that it names.

A `DatabaseBackup` named `<name>` runs the Job `<name>-dump` in its namespace. The Job connects as the backup user of the `DatabaseConfig` and uploads the dump to this key:

```text
<basePath>/<namespace>/_databases/<databaseConfigRef>/<uid>/database.dump
```

`<basePath>` is the base path of the `ObjectStorageConfig`, and an empty one drops out of the key. `<uid>` is the UID of the `DatabaseBackup`, so two backups never write the same key. `status.objectKey` records the key.

The Job and its pod carry the labels `camunda.io/database-backup: <name>` and `camunda.io/component: dump`. The operator deletes the Job when the dump is uploaded. A Job that failed stays, so that you can read its logs, until you delete the backup.

The smallest backup names the database and the bucket:

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseBackup
metadata:
  name: my-keycloak-db-20261203
  namespace: my-management-ns
spec:
  databaseConfigRef: my-keycloak-db
  storageRef: my-backup-bucket
```

```mermaid
graph LR
    DB[DatabaseBackup] -.->|databaseConfigRef| DBC[DatabaseConfig]
    DBC -.->|serverRef| DBS[DatabaseServerConfig]
    DB -.->|storageRef| OSC[ObjectStorageConfig]
    DB -->|creates| JOB["Job <name>-dump"]
    JOB -->|uploads| BUCKET["Bucket (external)"]
    OSC -.-> BUCKET
```

## Pod and permissions

The pod runs under the ServiceAccount of `spec.serviceAccountName`, or the default ServiceAccount of the namespace. A bucket with workload identity needs the account that its identity is bound to. The `pg_dump` container runs `spec.postgresImage`, or `postgres:<serverVersion>` by default. Set the image in an air-gapped installation.

The person who creates a `DatabaseBackup` chooses the account and the image of a pod that holds the database credentials. So the right to create a `DatabaseBackup` equals the right to create pods in its namespace. The helper roles whose names end in `databasebackup-editor-role` and `databasebackup-admin-role` give this right. The release manifest names them `camunda-operator-databasebackup-editor-role` and `camunda-operator-databasebackup-admin-role`, and the chart installs them with `rbac.helpers.enabled`, see [Installation](../installation.md). Give them only to a person who can create pods there. The editor role is for a person who runs backups. The admin role is for a person who also gives this right to others.

`spec.pod` shapes the pod: resources, the scratch volume, scheduling, labels, annotations, and the deadline. Its `extraEnv` and `extraEnvFrom` reach every container, the upload container included. `spec.dumpEnv` reaches the `pg_dump` container only.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseBackup
metadata:
  name: my-keycloak-db-20261203
  namespace: my-management-ns
spec:
  databaseConfigRef: my-keycloak-db
  storageRef: my-backup-bucket
  serviceAccountName: my-backup-sa
  postgresImage: registry.example.com/postgres:17
  pod:
    scratchVolume:
      sizeLimit: 20Gi
  dumpEnv:
    extraEnv:
      - name: TZ
        value: UTC
```

## Other writers

A backup does not dump a database that a restore writes. While a `DatabaseRestore` or a `LogicalRestoreRDBMS` writes the database, a new backup waits in `Pending` with reason `DatabaseBusy`. The message names the writers. The backup starts on its own when they are done.

A running backup keeps restores off the database until no pod of its dump runs. A `LogicalRestoreRDBMS`, and a `DatabaseRestore` that no `core.camunda.io` resource owns, wait for it with reason `DatabaseBusy`. A `CamundaCluster` and another backup start beside it.

A backup that is gone, because somebody removed its finalizer by hand, can still block restores. See [DatabaseRestore: A backup or restore that is gone still blocks the database](databaserestore.md#a-backup-or-restore-that-is-gone-still-blocks-the-database).

## Time limits

The dump Job fails after `spec.pod.activeDeadlineSeconds`, 24 hours by default. A dependency can stop resolving after the backup starts, such as a deleted Secret or an image that does not pull. The backup then waits 10 minutes for it to recover. After that, the backup fails. A backup in `Pending` waits with no limit. A `DatabaseBackup` that a `LogicalBackupRDBMS` owns is the exception: the owner deletes it after 10 minutes, see [LogicalBackupRDBMS: Time limits](logicalbackuprdbms.md#time-limits).

## Schedules

No schedule creates a `DatabaseBackup` of its own. A [BackupSchedule](backupschedule.md) backs up a `CamundaCluster`. For backups on a schedule, a tool of your own, such as a CronJob, creates each `DatabaseBackup`. It also deletes the old ones.

When the tool deletes old backups, it must skip a `DatabaseBackup` that has an owner reference. A [LogicalBackupRDBMS](logicalbackuprdbms.md) owns such a `DatabaseBackup`, and its restore needs the dump. The owned ones carry the label `camunda.io/logical-backup-rdbms`, so this selector lists only the others:

```bash
kubectl get dbbackup -n my-management-ns -l '!camunda.io/logical-backup-rdbms'
```

## Owned by a LogicalBackupRDBMS

A [LogicalBackupRDBMS](logicalbackuprdbms.md) dumps the database of its cluster through a `DatabaseBackup` of its own name. The `LogicalBackupRDBMS` controls it, and `status.databaseBackup` of the `LogicalBackupRDBMS` names it. It carries the labels `camunda.io/logical-backup-rdbms: <name>` and `camunda.io/cluster: <cluster>`, so you can list the dumps of one cluster:

```bash
kubectl get dbbackup -n my-cluster-ns -l camunda.io/cluster=my-cluster
```

The `LogicalBackupRDBMS` reports the waits and the failure of its `DatabaseBackup` in its own `Ready` condition. Deleting the `LogicalBackupRDBMS` deletes the `DatabaseBackup` and its dump. Do not delete such a `DatabaseBackup` by hand. Its dump goes. A new restore of the `LogicalBackupRDBMS` then waits in `Pending` with reason `InvalidReference`, and it cannot complete.

## Deletion

When you delete the backup, the operator deletes a Job that still runs, waits until its pods are gone, and then deletes the dump. If the bucket uses workload identity, the delete runs as the Job `<name>-cleanup` under `spec.serviceAccountName`.

The Warning event `ArtifactCleanupFailed` on the `DatabaseBackup` has two uses:

- While the deletion waits, the event says what holds it. One example is a failed cleanup Job. Read the logs of that Job, correct the cause, and delete the Job to try again.
- When the dump stays in the bucket, the event names its key, and the `DatabaseBackup` is then deleted.

The dump stays in the bucket in these cases:

- The `ObjectStorageConfig` or its credentials Secret is gone.
- The `ObjectStorageConfig` now points at another location.
- The bucket uses workload identity, and the ServiceAccount of `spec.serviceAccountName` is gone. The cleanup pod cannot start without it.

The events stay for a time after the `DatabaseBackup` is gone, one hour by default. A `LogicalBackupRDBMS` that owned the backup gets the same event. To find the key, list the events, then delete the object from the bucket by hand:

```bash
kubectl get events -n my-management-ns --field-selector reason=ArtifactCleanupFailed
```

## Status

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Progressing` | The dump runs. | Wait. |
| `Ready` | `Completed` | The dump is in the bucket. `Ready` is `True`. | Nothing. A `DatabaseRestore` can read it. |
| `Ready` | `Failed` | The backup failed. | Read `status.failureMessage`. Correct the cause and create a new backup. |
| `Ready` | `InvalidReference` | The `DatabaseConfig`, its `DatabaseServerConfig`, or the `ObjectStorageConfig` does not exist. Or the server has no current `status.serverVersion`, or the pod cannot pull its image. Or a `spec.dumpEnv.extraEnvFrom` source has a prefix that can set a `PG` or `UPLOAD_` variable, see [Validation rules](#validation-rules). | Read the message. Create the resource, or wait for the `DatabaseServerConfig` to become `Ready`. For such a prefix, create a new backup with a prefix such as `MY_`. |
| `Ready` | `MissingSecret` | The `DatabaseConfig` has no `backupCredentialsSecretRef`, that Secret or one of its keys does not exist, or the pod cannot start for a missing Secret. | Set `backupCredentialsSecretRef` on the `DatabaseConfig` and create the Secret. |
| `Ready` | `MissingCredentials` | The static credentials of the bucket do not resolve. | Create the Secret that the `ObjectStorageConfig` names, with all of its keys. |
| `Ready` | `DatabaseBusy` | A restore writes the database. The message names it. In `Running`, the backup fails after 10 minutes. | Wait for the restore to end. |

`status.phase` is `Pending`, `Running`, `Completed`, or `Failed`. `Completed` and `Failed` are terminal. A completed backup reads like this:

```yaml
status:
  phase: Completed
  objectKey: backups/my-management-ns/_databases/my-keycloak-db/0c6d9a52-5be1-4f39-9d55-5c3e3c9a1b4e/database.dump
  bucketRef: my-backup-bucket
  bucketLocation: s3://my-backup-bucket/backups (region eu-west-1)
  database:
    server: my-db-server
    host: my-db-server-rw.my-management-ns.svc
    port: 5432
    name: keycloak
    serverVersion: "17"
  completionTime: "2026-12-03T02:14:09Z"
  observedGeneration: 1
  conditions:
    - type: Ready
      status: "True"
      reason: Completed
      message: the dump is in the bucket
```

`status.database` is the database at the start of the backup. `status.bucketRef` and `status.bucketLocation` record the bucket that holds the dump. `status.jobName` names the dump Job while it exists. `status.failureMessage` says why a `Failed` backup failed. `status.firstFailedAt` is when a dependency of a running backup stopped resolving.

## Fields

The [API reference](api-reference.md#databasebackup) lists every field of `DatabaseBackup`, with its type, whether it is required, its default, and its validation.

## Validation rules

- The whole `spec` is immutable. To retry, create a new resource.
- `spec.databaseConfigRef` and `spec.storageRef` are required and must not be empty.
- A name in `spec.dumpEnv.extraEnv` must not start with `PG` or `UPLOAD_`.
- `spec.pod.scratchVolume.storageClassName` needs `sizeLimit`.
- The API server accepts a `spec.dumpEnv.extraEnvFrom` source without a safe `prefix`. A safe prefix is not empty, does not start with `PG` or `UPLOAD_`, and is not the start of one of them, such as `P`. With an unsafe prefix, the backup stays in `Pending` with reason `InvalidReference`.

## Related

- [DatabaseRestore](databaserestore.md): writes a dump of this kind back into a database.
- [DatabaseConfig](databaseconfig.md): names the database and the `backupCredentialsSecretRef` that the dump uses.
- [DatabaseServerConfig](databaseserverconfig.md): names the server. Its `status.serverVersion` picks the `pg_dump` version.
- [ObjectStorageConfig](objectstorageconfig.md): the bucket that holds the dump.
- [LogicalBackupRDBMS](logicalbackuprdbms.md): the backup of a whole `CamundaCluster` on a relational database.
- [Backup guide](../guides/backup.md#back-up-one-database): when to back up one database on its own.
- [Management plane guide](../guides/management-plane.md#back-up-and-restore-the-plane-databases): the databases of a management plane.
