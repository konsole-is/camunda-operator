# LogicalRestoreRDBMS

`LogicalRestoreRDBMS` restores one completed [LogicalBackupRDBMS](logicalbackuprdbms.md) into the [CamundaCluster](camundacluster.md) that the backup was taken from. It writes the dump back into the logical database of the cluster with `pg_restore`. It also gives the brokers new data volumes, which the Camunda restore application fills. Use it to undo a destructive operation, or to rebuild a cluster on new infrastructure under its own name.

One resource is one restore. The spec is immutable, and the restore runs once. To retry, create a new resource. `kubectl get lrrdbms` lists the restores with their phase, backup, and target.

Before you create the resource, make sure that the backup reports `status.phase: Completed`. The [DatabaseBackup](databasebackup.md) that its `status.databaseBackup` names must still exist, because it holds the dump. You do not suspend the target, and you do not change its Camunda version. The restore does both, as [Operations: Restore a cluster](../guides/operations.md#restore-a-cluster) describes. That section also holds what every restore kind shares: when the cluster starts again, one operation at a time, failed restores, and GitOps.

The smallest restore names the backup and the target:

```yaml
apiVersion: core.camunda.io/v1
kind: LogicalRestoreRDBMS
metadata:
  name: my-cluster-restore
  namespace: my-cluster-ns
spec:
  backupRef:
    name: my-cluster-1748937221000
  targetClusterRef:
    name: my-cluster
```

```mermaid
graph LR
    LRR[LogicalRestoreRDBMS] -.->|backupRef| LBR[LogicalBackupRDBMS]
    LRR -.->|targetClusterRef| CC[CamundaCluster]
    CC -.->|storage.database| DBC[DatabaseConfig]
    DBC -.->|serverRef| DBS[DatabaseServerConfig]
    LBR -.->|"pinned bucket"| OSC[ObjectStorageConfig]
    LRR -->|creates| DR["DatabaseRestore <name>"]
    DR -->|pg_restore| PG["PostgreSQL (external)"]
    LRR -->|restore Job per broker| PVC[Broker data volumes]
```

## Phases

`status.phase` records how far the restore got. A restore continues at that phase after the operator restarts.

| Phase | What happens |
| --- | --- |
| `Pending` | The restore waits. The backup or the target does not exist, the backup is not completed, another operation holds the target, or the target is not prepared. The restore suspends the target and sets its version here. It erases nothing. |
| `ValidatingCompatibility` | The operator compares the backup against the target. |
| `RestoringSecondaryStorage` | A `DatabaseRestore` downloads the dump from the backup bucket, drops the tables of the logical database of the target, and runs `pg_restore` against it. |
| `RestoringPrimaryStorage` | The operator deletes and creates the broker data volumes, and runs the Camunda restore application once per broker. |
| `Completed` | The restore finished. The target starts again, unless you suspended it yourself or another hold remains. |
| `Failed` | The restore ended. `status.failureMessage` says why. |

## Compatibility

Before it erases anything, the operator compares the backup against the target. A breach fails the restore with the reason `IncompatibleTarget`. Create a new restore against a target that fits. The rules:

- The target is the cluster that the backup was taken from. The restore application reads the primary-storage backup under the prefix of the cluster it runs as.
- The target stores its data in a relational database. For an Elasticsearch cluster, use a [LogicalRestoreElasticsearch](logicalrestoreelasticsearch.md).
- The `spec.backupStorageRef` of the target names the `ObjectStorageConfig` that the backup wrote to.
- The target runs the exact Camunda version that the backup recorded in `status.version`. The restore sets this version on the target in `Pending`. So this rule fails only when the backup recorded no version, or a value that is not of the form `x.y.z`.
- The backup is at most one minor newer than the version that the brokers of the target run. The cluster refuses a larger step, see [CamundaCluster: A skipped minor is refused](camundacluster.md#a-skipped-minor-is-refused).

After the restore, the target runs the version of the backup. To run a newer version, upgrade the target again, one minor at a time, as [CamundaCluster: Upgrade](camundacluster.md#upgrade) says. The rules compare no partition count, because a relational backup records none.

### A backup more than one minor newer than the brokers

An older backup, a backup of the same minor, and a backup one minor newer pass this rule. The restore compares the two versions in `Pending`, before it suspends the target or sets its version. A breach fails the restore at once and leaves the target as it was. A breach of any other rule fails the restore after it suspended the target.

The failed restore reports the breach:

```yaml
status:
  phase: Failed
  terminalReason: IncompatibleTarget
  failureMessage: the backup was taken with Camunda 8.11.0, and the brokers of CamundaCluster
    my-cluster-ns/my-cluster run 8.9.9. Camunda upgrades one minor at a time, so the cluster
    cannot move to the version of the backup. Upgrade the cluster one minor at a time, first
    to the latest patch of 8.10, until it runs at most one minor below 8.11.0. Then create
    a new restore
```

To restore this backup:

1. Upgrade the target one minor at a time, as [CamundaCluster: Upgrade](camundacluster.md#upgrade) says. Stop when the brokers run at most one minor below the version of the backup.
2. Delete the failed restore.
3. Create a new restore of the same backup.

### Why the downgrade is safe here

The restore can set a version below the one the brokers run. Camunda does not support a downgrade of a running cluster, but a restore is not one. No broker runs while the version changes, and the restore erases the broker volumes before a broker of the older version starts. Outside a restore, the cluster refuses a downgrade with `VersionDowngradeRefused`, see [CamundaCluster: Downgrade on purpose](camundacluster.md#downgrade-on-purpose). What stays on the cluster after the restore is in [The version after a logical restore](../guides/operations.md#the-version-after-a-logical-restore).

## The backend

The backend is the logical database that the `DatabaseConfig` of the target names. When the restore leaves `Pending`, it records the backend in `status.backend`, in the form `rdbms|<host>:<port>/<database>`.

From then until `Completed` or `Failed`, and until the `pg_restore` pod of its `DatabaseRestore` has stopped, no other `CamundaCluster` starts on that backend. The next cluster reports `WaitingForHandover`, and the message names this restore. [CamundaCluster: Secondary storage](camundacluster.md#secondary-storage) describes that wait. The hold is on the `DatabaseServerConfig` and the database name, so it stays when that `DatabaseServerConfig` moves to another host or port. A restore that you delete keeps the backend until its `DatabaseRestore`, its Jobs, and their pods are gone. A restore that fails while its `DatabaseRestore` still runs deletes that `DatabaseRestore`. It keeps the backend and the cluster until the `pg_restore` pod has stopped. Its `Ready` message says so while it waits.

The restore writes the backend only while the target holds it. Until then it waits:

| Reason | Meaning |
| --- | --- |
| `StorageAlreadyAttached` | Another cluster holds the backend. The message names it. |
| `WaitingForHandover` | The target does not hold the backend yet, or pods still write it. The message names the target and the backend, or the pods. A pod of the Optimize importer of the target is one such pod. |
| `InvalidReference` | A Lease claims the backend and names no `CamundaCluster`. Delete the Lease if nothing uses it. |

In `Pending` this wait has no limit. After `Pending`, these reasons hold the restore for 10 minutes, and then it fails. A target that now resolves to another backend than `status.backend` holds it with `InvalidReference` for the same time.

## Secondary storage

The restore creates a [DatabaseRestore](databaserestore.md) of its own name, and `status.databaseRestore` names it. The `DatabaseRestore` reads the dump from the `DatabaseBackup` of the backup, and its Job runs `pg_restore --clean --if-exists --no-owner` on it. The Job runs under the ServiceAccount of the target, with the image and the pod settings of `spec.backup.dump` of the target. It carries the label `camunda.io/database-restore: <restore name>`:

```bash
kubectl get job -n my-cluster-ns -l camunda.io/database-restore=my-cluster-restore
```

The restore reports the waits of its `DatabaseRestore` on its own `Ready` condition, with a message that starts with `DatabaseRestore <name>:`. A `DatabaseRestore` that has not started holds the restore for 10 minutes at most. Then the restore deletes it and fails. A failed `DatabaseRestore` fails the restore with its message. The restore also fails and deletes its `DatabaseRestore` in two cases. The `DatabaseRestore` writes another database than `status.backend`, or it reads the dump from another bucket location than the backup recorded.

While a `DatabaseBackup` dumps the database, the restore waits with reason `DatabaseBusy` before it creates its `DatabaseRestore`, for 10 minutes at most. A dump that runs while the database is rewritten holds half of each.

A `DatabaseRestore` of the same name that the restore did not create stays. A restore that finds one fails at once, before it takes or suspends the target, and its message names that `DatabaseRestore`.

**After the restore, the application role owns the tables of the backup and no others.** Before `pg_restore`, the `DatabaseRestore` drops every table, view, and sequence that the application role owns, in every schema. A table that a newer Camunda minor created after the backup does not stay. An object of another role stays, unless it depends on a dropped table. For example, a view of another role over a Camunda table goes with that table.

**The `DatabaseRestore` connects as the application role of the target**, the role in `DatabaseConfig.spec.credentialsSecretRef`. Only the owner of an object can drop it. The application role owns the database and its objects, and the backup role owns nothing.

The `DatabaseRestore` needs these. It waits without them, and it holds the restore for 10 minutes at most:

- The Secret of the database credentials in the namespace of the target. If it is missing or lacks a key, the reason is `MissingSecret`.
- The Secret of the bucket credentials in the namespace of the target. If it is missing or lacks a key, the reason is `MissingCredentials`.
- `status.serverVersion` on the `DatabaseServerConfig`, for its current spec. The Job runs the client tools of that PostgreSQL major. If it is not there, the reason is `InvalidReference`.

A `DatabaseRestore` that fails, or that disappears before it completes, fails the restore. The logical database then holds a partial restore, which only a new restore repairs. A new restore of the same backup gives the same database as a restore that did not fail.

## Primary storage

The operator deletes the data volume of every broker, creates it again, and runs the restore application once per broker, with no arguments. The restore application reads the exporter position from the restored database and selects the backups itself.

The new volume takes the size that the backup recorded in `status.storageSizes.zeebe`. If the backup recorded none, it takes the size of the claim template of the broker StatefulSet. The storage class, the access modes, and the labels come from the claim template. The volumes belong to the broker StatefulSet, not to the restore. Deleting the restore leaves them in place.

Every Job carries the labels `camunda.io/component: restore`, `camunda.io/logical-restore-rdbms: <restore name>`, and `camunda.io/cluster: <target name>`. Its name is `<restore name>-lrrdbms-<broker>`, for example `my-cluster-restore-lrrdbms-0`. A Job of that name from an earlier restore of the same name fails this restore, and the message names the Job. A failed restore keeps its Jobs, see [A failed restore holds the broker volumes](../guides/operations.md#a-failed-restore-holds-the-broker-volumes).

## Deletion

Deleting the restore deletes its `DatabaseRestore` first and waits until it is gone. While it waits, it records one Normal event `WaitingForChild` that names the `DatabaseRestore`. Then the restore removes its Jobs and their pods. The broker volumes stay, and so does the restored database. The restore wrote nothing to the backup bucket. The restore removes its suspension hold from the target when the last pod is gone, and `spec.suspend` stays.

## Status

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Progressing` | A phase of the restore runs, or the restore prepares the target. | Wait. The message names the work. |
| `Ready` | `Completed` | The restore finished. `Ready` is `True`. The target starts again, unless you suspended it yourself or another hold remains. | Nothing. |
| `Ready` | `Failed` | The restore ended. | Read `status.failureMessage`. Correct the cause. Delete the failed restore, then create a new one. |
| `Ready` | `ClusterNotSuspended` | Somebody removed the suspension hold of the restore and cleared `spec.suspend`, after `Pending`. | Suspend the target again. The restore fails 10 minutes after the first outage. |
| `Ready` | `ClusterClaimed` | Another backup or restore holds the cluster, or a claim Lease that no backup or restore holds. The message names it. | Wait. The restore starts when the holder gives the cluster back. If the message names a claim Lease to delete, delete it. |
| `Ready` | `StorageAlreadyAttached` | Another cluster holds the logical database of the target. | Read [The backend](#the-backend). |
| `Ready` | `WaitingForHandover` | The target does not hold its logical database yet, or pods still write it. | Wait. The message names what the restore waits for. |
| `Ready` | `IncompatibleTarget` | The target cannot hold the backup, or its version moved after `Pending`. A backup more than one minor newer than the brokers also fails with this reason. | Read [Compatibility](#compatibility). Create a new restore against a target that fits. |
| `Ready` | `InvalidReference` | A referenced resource does not exist, or the backup is not `Completed`. Or the `DatabaseBackup` of the backup is gone, in deletion, or not `Completed`. Or the database server has no `status.serverVersion`. | Correct what the message names. A backup whose `DatabaseBackup` is gone holds no dump, so restore another backup. |
| `Ready` | `MissingSecret` | The Secret of the database credentials is missing or lacks a key. Or a pod of a restore Job cannot start, because a Secret it needs does not exist. | Create the Secret that the message names. |
| `Ready` | `MissingCredentials` | The Secret of the bucket credentials is missing or lacks a key. | Create the Secret that the message names. |
| `Ready` | `DatabaseBusy` | A `DatabaseBackup` dumps the logical database of the target. The message names it. | Wait for the backup to end. After 10 minutes the restore fails. |

After `Pending`, a restore that loses a dependency waits 10 minutes, then fails with the reason `Failed`. Once the restore has deleted a broker volume, the 10 minutes count from the first outage. A dependency that comes back in between does not reset them.

Other status fields:

- `status.backupId` is the backup that the restore reads. The restore pins it when it starts. A backup that somebody deletes and creates again under the same name ends the restore.
- `status.targetClusterUID` pins the target. A cluster that somebody deletes and creates again under the same name ends the restore.
- `status.backend` is the logical database that the restore writes.
- `status.contract` is the `DatabaseServerConfig` and the database name that the hold stays on when the address moves.
- `status.databaseRestore` names the `DatabaseRestore` that writes the logical database.
- `status.clusterSuspended` is `true` when this restore suspended the target.
- `status.brokers` is the broker count that the restore recorded before it deleted a volume.
- `status.recreatedClaims` names the broker data volumes that the restore deleted and created again.
- `status.primaryJobNames` names the restore Job of every broker, in broker order.
- `status.terminalReason` is the `Ready` reason of the terminal phase.
- `status.failureMessage` says why a failed restore ended.
- `status.completionTime` is when the restore reached a terminal phase.
- `status.observedGeneration` is the last generation that the operator processed.

## Fields

The [API reference](api-reference.md#logicalrestorerdbms) lists every field of `LogicalRestoreRDBMS`, with its type, whether it is required, its default, and its validation.

## Validation rules

- The whole `spec` is immutable.
- `spec.backupRef.name` and `spec.targetClusterRef.name` must not be empty.
- Neither reference crosses a namespace.
- The API server accepts a restore that breaks a rule of live state: the phase of the backup and the compatibility rules. The restore reports the breach on `Ready`.

## Related

- [Operations: Restore a cluster](../guides/operations.md#restore-a-cluster): what every restore kind does to the cluster, and how to act on a failed restore.
- [DatabaseRestore](databaserestore.md): writes the dump into the database for the restore, and restores a database without a cluster.
- [LogicalBackupRDBMS](logicalbackuprdbms.md): the backup that this restore reads.
- [CamundaCluster](camundacluster.md): referenced through `targetClusterRef`. The restore suspends it and sets its version. Its `spec.backup.dump` shapes the `pg_restore` Job of the `DatabaseRestore`.
- [DatabaseConfig](databaseconfig.md): named by `spec.storage.database` of the target. The target must name a `DatabaseConfig`.
- [DatabaseConfig](databaseconfig.md): its `credentialsSecretRef` holds the application role that `pg_restore` connects as.
- [DatabaseServerConfig](databaseserverconfig.md): the endpoint and the PostgreSQL major of the server.
- [ObjectStorageConfig](objectstorageconfig.md): the bucket that the backup wrote its dump to.
- [PointInTimeRestore](pointintimerestore.md): rolls a relational cluster back to a point in time, without a backup resource.
