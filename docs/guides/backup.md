# Backup

A backup of an orchestration cluster is one consistent set: the secondary storage data and the Zeebe partitions, taken together. The operator writes the set to a bucket that you provide. There is one backup kind per storage backend: `LogicalBackupSearch` for Elasticsearch and `LogicalBackupRDBMS` for PostgreSQL. They are called logical backups because they back up the data through the Camunda and storage APIs, not the volumes. One resource is one backup. You create it, it runs once, and its status records what was written.

A completed search backup is restored with a [LogicalRestoreSearch](../crds/logicalrestoresearch.md). A completed relational backup is restored with a [LogicalRestoreRDBMS](../crds/logicalrestorerdbms.md).

## The base backups of a DatabaseServer are not backups of a cluster

The archive of a [DatabaseServer](../crds/databaseserver.md#point-in-time-recovery) with `spec.pitr` rolls the whole PostgreSQL server back to a timestamp, through a [PointInTimeRestore](../crds/pointintimerestore.md). No kind on this page writes or reads that archive, so run both on a cluster with an archived server.

## Set up once

### The bucket

Create an `ObjectStorageConfig` in the namespace of the cluster. This [contract](../crds/index.md#contracts) describes the bucket and how the cluster authenticates to it. The operator never creates the bucket. You create it, or another tool creates it for you.

An S3 bucket with workload identity:

```yaml
apiVersion: core.camunda.io/v1
kind: ObjectStorageConfig
metadata:
  name: my-backup-bucket
  namespace: my-cluster-ns
spec:
  type: S3
  s3:
    bucketName: my-backup-bucket
    basePath: backups
    region: eu-west-1
    auth:
      type: workloadIdentity
      workloadIdentity:
        roleArn: "arn:aws:iam::123456789012:role/my-cluster-backup-role"
```

The [ObjectStorageConfig reference](../crds/objectstorageconfig.md) has examples for GCS, Azure Blob, and static credentials (MinIO, Ceph).

`basePath` is a key prefix inside the bucket, without leading or trailing slashes. On S3 and GCS, the Zeebe and search backups of a cluster land under `<basePath>/<namespace>/<cluster>/`, so two clusters can share one bucket. The database dump of a PostgreSQL backup lands under `<basePath>/<namespace>/_databases/<databaseConfig>/`. A cluster reads the contract in its own namespace, so a cluster in another namespace needs a contract of its own. On Azure, the Zeebe backup store writes into the whole container. Create one container and one `ObjectStorageConfig` per cluster there.

### Point the cluster at it

Set `spec.backupStorageRef` on the `CamundaCluster` to the name of the `ObjectStorageConfig`:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaCluster
metadata:
  name: my-cluster
  namespace: my-cluster-ns
spec:
  # ... version, platformConfigRef, storage, and the rest of your cluster
  backupStorageRef: my-backup-bucket
```

This reference has three results:

- Zeebe writes its partition backups to the bucket.
- On a PostgreSQL cluster, continuous primary-storage backups are on by default. Zeebe takes a backup every `PT1H`, writes a checkpoint every `PT15M`, and keeps backups for `P7D`. The schedule and the checkpoint interval together set the granularity of a [point-in-time restore](../crds/pointintimerestore.md). You change these values on the cluster:

    ```yaml
    apiVersion: core.camunda.io/v1
    kind: CamundaCluster
    metadata:
      name: my-cluster
      namespace: my-cluster-ns
    spec:
      backupStorageRef: my-backup-bucket
      backup:
        primaryStorage:
          schedule: "PT30M"
          checkpointInterval: "PT5M"
          retention:
            window: "P14D"
      # ... the rest of your cluster
    ```

- If the bucket carries a workload identity, the operator writes the matching annotation on the ServiceAccount of the cluster. The ServiceAccount is named `<cluster>-camunda` by default. For a bucket that carries no annotation (for example EKS Pod Identity), bind the principal `system:serviceaccount:my-cluster-ns:my-cluster-camunda` on the cloud side. The connectors never run under this ServiceAccount. See [Workload identity](../crds/camundacluster.md#workload-identity).

### Elasticsearch: the snapshot repository

Camunda writes the Elasticsearch part of a backup into a snapshot repository. The `SearchServer` registers it. Set `spec.backupStorage.objectStorageRef` to the same `ObjectStorageConfig` that the cluster references:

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

The server registers the repository `my-cluster-ns.my-cluster-es` in Elasticsearch and publishes its name in the `SearchConfig` as `snapshotRepository`. The `CamundaCluster` points Camunda at it.

Make sure that the repository is ready before you take a backup. The `SearchServer` reports it:

```yaml
status:
  conditions:
    - type: SnapshotRepositoryReady
      status: "True"
      reason: Healthy
```

And the `CamundaCluster` publishes the name in its management binding:

```yaml
status:
  management:
    endpoint: http://my-cluster-zeebe.my-cluster-ns.svc:9600
    backupRepository: my-cluster-ns.my-cluster-es
    version: "8.9.9"
    partitions: 3
```

A `CamundaCluster` on Elasticsearch with a `backupStorageRef` and no repository name reports `Ready: InvalidReference` until the repository exists.

For an Elasticsearch that you run yourself, register the repository and set `snapshotRepository` in the `SearchConfig`. The `SearchConfig` then reports whether the repository exists, see [Snapshot repository](../crds/searchconfig.md#snapshot-repository).

### PostgreSQL: backup credentials

The dump Job connects to the database with a separate backup user. A `Database` resource creates that user by default, as the SQL role `<databaseName>_backup`. It writes the credentials to the Secret `<Database name>-backup-credentials` and names it in the `DatabaseConfig` as `backupCredentialsSecretRef`. If you write the `DatabaseConfig` by hand, name the backup credentials yourself. Without them the backup reports `MissingSecret`.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseConfig
metadata:
  name: my-camunda-db
  namespace: my-cluster-ns
spec:
  # ... serverRef, databaseName, credentialsSecretRef
  backupCredentialsSecretRef:
    name: my-camunda-db-backup-credentials
    usernameKey: username
    passwordKey: password
```

The dump runs the PostgreSQL client tools of the major version of your server. The operator reads that version from the `DatabaseServerConfig`. Make sure that the `DatabaseServerConfig` is `Ready` and reports the version:

```yaml
status:
  serverVersion: "17"
  conditions:
    - type: Ready
      status: "True"
      reason: Healthy
```

`spec.backup.dump` on the `CamundaCluster` shapes the Job. Every field is optional:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaCluster
metadata:
  name: my-cluster
  namespace: my-cluster-ns
spec:
  # ... the rest of your cluster
  backupStorageRef: my-backup-bucket
  backup:
    dump:
      # CPU and memory of the dump pod. The dump and the upload run in turn in the same pod.
      resources:
        requests:
          cpu: 500m
          memory: 1Gi
      # Where the dump is written before the upload. Unset is an emptyDir that the node bounds.
      # Set a storage class for a dump that is larger than the ephemeral storage of a node.
      scratchVolume:
        sizeLimit: 50Gi
        storageClassName: standard
      # Image of the dump container. Default: postgres:<major of the server>. Set it in an air-gapped installation.
      postgresImage: "registry.example.com/postgres:17"
      # Seconds before the Job fails. Default: 86400 (24 hours).
      activeDeadlineSeconds: 86400
      # Extra annotations of the dump pod.
      podAnnotations:
        # A service-mesh sidecar that keeps running stops the Job from completing. Turn it off for this pod.
        sidecar.istio.io/inject: "false"
```

One backup can replace these pod settings with its own `spec.dump` block, for example a larger scratch volume. The image always comes from the cluster. The [LogicalBackupRDBMS reference](../crds/logicalbackuprdbms.md) shows the block.

## Take a backup

Create the backup in the namespace of the cluster. A backup cannot reference a cluster in another namespace.

### Elasticsearch

```yaml
apiVersion: core.camunda.io/v1
kind: LogicalBackupSearch
metadata:
  name: my-cluster-backup
  namespace: my-cluster-ns
spec:
  clusterRef:
    name: my-cluster
```

Watch it:

```bash
kubectl get lbsearch my-cluster-backup -n my-cluster-ns -w
```

### PostgreSQL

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

Watch it:

```bash
kubectl get lbrdbms my-cluster-backup -n my-cluster-ns -w
```

### How to tell it worked

Both kinds print the columns `Phase`, `Step`, and `Backup ID`. A search backup that runs:

```text
NAME                PHASE     STEP              BACKUP ID       AGE
my-cluster-backup   Running   SnapshotRecords   1755640800000   2m
```

`phase` moves from `Pending` to `Running` to `Completed` or `Failed`. The last two are final. `step` names the part of the backup that runs now. A PostgreSQL backup shows the steps `Dumping` and then `ZeebeBackup`.

`Completed` means that every part of the set is written. The `Ready` condition is `True` with reason `Completed`. The status of a completed search backup:

```yaml
status:
  phase: Completed
  backupId: 1755640800000
  partitionsCount: 3
  repository: my-cluster-ns.my-cluster-es
  historySnapshots:
    - camunda_webapps_1755640800000_8.9.9_part_1_of_6
    - camunda_webapps_1755640800000_8.9.9_part_2_of_6
    # ...
  history:
    state: Completed
  records:
    state: Completed
  runtime:
    state: Completed
  completionTime: "2026-08-19T22:07:41Z"
  conditions:
    - type: Ready
      status: "True"
      reason: Completed
```

And of a completed PostgreSQL backup:

```yaml
status:
  phase: Completed
  backupId: 1755640800000
  zeebeBackupId: 1755640812345
  databaseBackup: my-cluster-backup
  objectKey: backups/my-cluster-ns/_databases/my-camunda-db/3f9c2a7e-2b1d-4f0e-9c1a-7d2f4b8e6a10/database.dump
  bucketRef: my-backup-bucket
  completionTime: "2026-08-19T22:09:12Z"
  conditions:
    - type: Ready
      status: "True"
      reason: Completed
```

A restore reads what it needs from this status. The reference page of each kind lists the fields.

If the phase is `Failed`, `failureMessage` names the step that failed and why. A failed search backup:

```yaml
status:
  phase: Failed
  step: ResumeExporting
  failureMessage: 'Step BackupRuntime failed: the endpoint stayed unreachable for 10m0s: the cluster is unreachable: GET /actuator/backupRuntime/1755640800000: ... dial tcp: i/o timeout'
  completionTime: "2026-08-19T22:30:02Z"
  conditions:
    - type: Ready
      status: "False"
      reason: Failed
```

See [When a backup fails](#when-a-backup-fails).

## Take backups on a schedule

A [BackupSchedule](../crds/backupschedule.md) creates a backup of the right kind for the cluster on a cron schedule, in UTC. It also deletes its own old backups beyond `spec.retained`:

```yaml
apiVersion: core.camunda.io/v1
kind: BackupSchedule
metadata:
  name: my-cluster-schedule
  namespace: my-cluster-ns
spec:
  clusterRef:
    name: my-cluster
  schedule: "0 2 * * *"
  retained:
    completed: 14
    failed: 1
```

On a PostgreSQL cluster, a dump pairs with the Zeebe backups of its time. Zeebe deletes its backups when they are older than `spec.backup.primaryStorage.retention.window` of the cluster. So keep the retained dumps inside that window, because an older dump can no longer be restored. The schedule warns you with the event `RetentionWindowExceeded`.

## Back up one database

A backup of a cluster pairs the dump of its database with a Zeebe backup. A database that no cluster uses, such as a database of a management plane, has no Zeebe backup to pair with. Back it up on its own with a [DatabaseBackup](../crds/databasebackup.md). It needs only the `DatabaseConfig` of the database and an `ObjectStorageConfig` in its namespace:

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

The `DatabaseConfig` needs `backupCredentialsSecretRef`, as in [PostgreSQL: backup credentials](#postgresql-backup-credentials). The backup is done when `kubectl get dbbackup my-keycloak-db-20261203 -n my-management-ns` shows `Completed`. A [DatabaseRestore](../crds/databaserestore.md) writes the dump back into the database.

A `BackupSchedule` does not create this kind. For backups on a schedule, a tool of your own, such as a CronJob, creates each `DatabaseBackup`.

Do not use a `DatabaseBackup` for the database of a `CamundaCluster`. Its dump has no Zeebe backup, so a restore of the cluster cannot use it.

## What happens during a backup

- On the Elasticsearch path, the operator soft pauses exporting on the cluster. Zeebe keeps processing, and broker disk usage grows while the backup runs. Camunda describes the mode in [Management API](https://docs.camunda.io/docs/self-managed/components/orchestration-cluster/zeebe/operations/management-api/). The operator resumes exporting when the set is written, and also when a step fails.
- On the PostgreSQL path, the backup creates a [DatabaseBackup](../crds/databasebackup.md) of its own name, and `status.databaseBackup` names it. Its Job `<backup>-dump` runs in the namespace of the cluster, under the ServiceAccount of the cluster. The operator deletes the Job when the dump is uploaded. A Job that failed stays, so that you can read its logs.
- A cluster holds one backup or one restore at a time. A second backup waits in `Pending` with reason `BackupInProgress`, and starts when the holder gives the cluster back. If the message names a claim Lease to delete, delete it.
- If the cluster is suspended, a backup that has not started waits with reason `ClusterSuspended`.

## What an upgrade does to the backups you hold

A backup records the Camunda version of the cluster in `status.version`. Do not change the version of the cluster while a backup runs. The backup fails when Zeebe moves to another version before the Zeebe part of the backup is final. A PostgreSQL backup whose Zeebe backup has not started yet first waits 10 minutes for the recorded version to return. A restore of either kind sets the cluster to the exact version in `status.version`, also when the cluster runs a newer minor. It refuses a backup that recorded no version of the form `x.y.z`. It also refuses a backup more than one minor newer than the version that the brokers run, and leaves the cluster as it was. To restore such a backup, upgrade the cluster one minor at a time. Stop when it runs at most one minor below the backup.

You do not change `spec.version` by hand for a restore. [The version after a logical restore](./operations.md#the-version-after-a-logical-restore) says what the restore writes on the cluster and what you do after it.

**Take a backup before every upgrade.** The most common reason to restore is an upgrade that went wrong, and the backup you want is the one from just before it.

## Delete a backup

When you delete a backup resource, the operator removes what the backup wrote. The resource stays until the artifacts are gone. Sometimes the operator cannot reach the artifacts, for example when a storage contract of the backup is gone. The resource then goes, the artifacts stay in the bucket, and a Warning event names what stays. On the PostgreSQL path, that event is on the `DatabaseBackup` of the backup. The Deletion section of [LogicalBackupSearch](../crds/logicalbackupsearch.md#deletion) and [LogicalBackupRDBMS](../crds/logicalbackuprdbms.md#deletion) names the cases.

- On the Elasticsearch path, the operator deletes the snapshots that this backup created and the Zeebe backup under its id. If the backup still runs, the operator resumes exporting first.
- On the PostgreSQL path, the operator deletes the `DatabaseBackup` of the backup, and the `DatabaseBackup` deletes the dump. On a bucket with workload identity, the cleanup needs the ServiceAccount of the cluster, which goes with the cluster. Delete such backups before the cluster, or the dump stays. While the backup waits for its `DatabaseBackup`, one Normal event `WaitingForChild` on the backup names it. The operator never deletes Zeebe backups. Zeebe keeps them under `spec.backup.primaryStorage.retention` of the cluster.

On a bucket with workload identity, the `DatabaseBackup` runs a cleanup Job named `<backup>-cleanup` under the ServiceAccount of the cluster. If the cleanup Job fails, the deletion waits, and the event `ArtifactCleanupFailed` on the `DatabaseBackup` names the Job. Read the logs of the Job and correct the cause. Then delete the Job, and the operator tries again with a new one. The same event reason names the key of a dump that stays, see [DatabaseBackup: Deletion](../crds/databasebackup.md#deletion).

## When a backup fails

The `Ready` condition of the backup carries the reason, and its message names the cause. Before the backup starts, it waits in `Pending`, and the reason names what it waits for. It starts when the cause is gone. During a run, a dependency that goes away holds a PostgreSQL backup for 10 minutes, then fails it. A search backup retries an unreachable endpoint for 10 minutes. A change or loss of the storage contract, the backup bucket, or a credentials Secret fails a search backup at once. A roll of Zeebe to another configuration or to another Camunda version also fails it at once. If the cluster is suspended, a search backup waits in its step.

A `Failed` backup does not run again. Read `status.failureMessage` and the events on the resource. On the PostgreSQL path, also read the logs of the dump Job. Correct the cause, then create a new backup with a new name. A `Failed` backup holds nothing that a restore can use. Delete it to remove what it wrote.

`ResumeFailed` is the one reason that needs you at once. It appears only on the Elasticsearch path: exporting did not resume within 30 minutes, and it stays paused. No other backup of the cluster starts. Make sure that the management API of the cluster is reachable. Then delete the backup: the deletion resumes exporting and releases the cluster.

The Status section of [LogicalBackupSearch](../crds/logicalbackupsearch.md#status) and [LogicalBackupRDBMS](../crds/logicalbackuprdbms.md#status) lists every reason and what to do.

## Related

- [LogicalBackupSearch](../crds/logicalbackupsearch.md): the backup of a `CamundaCluster` on Elasticsearch, with every status field.
- [LogicalBackupRDBMS](../crds/logicalbackuprdbms.md): the backup kind of a PostgreSQL cluster, with `spec.dump` and every status field.
- [BackupSchedule](../crds/backupschedule.md): backups on a cron schedule, with retention.
- [DatabaseBackup](../crds/databasebackup.md) and [DatabaseRestore](../crds/databaserestore.md): the backup and the restore of one database, with no cluster.
- [ObjectStorageConfig](../crds/objectstorageconfig.md): the bucket, with examples for S3, GCS, Azure Blob, and static credentials.
- [SearchServer](../crds/searchserver.md#snapshot-repository): `spec.backupStorage` and the snapshot repository.
- [CamundaCluster](../crds/camundacluster.md): `spec.backupStorageRef`, `spec.backup`, and `status.management`.
- [Secondary storage](./secondary-storage.md): how a cluster gets its Elasticsearch or PostgreSQL backend.
- [DatabaseServer](../crds/databaseserver.md): the continuous archive of a PostgreSQL server, which is separate from the backups on this page.
