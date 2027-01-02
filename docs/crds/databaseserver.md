# DatabaseServer

`DatabaseServer` is a namespaced kind that asks for one PostgreSQL server. You create it. It names a [DatabaseServerClass](databaseserverclass.md) in `spec.class`, and the controller of that class provides the server. The server publishes its connection details as a [DatabaseServerConfig](databaseserverconfig.md). That is a [contract](index.md#contracts): a resource that carries the address and credentials of the server for other resources to reference.

The server is the relational secondary storage of the clusters that use it. A [Database](database.md) creates a logical database and its users on the published contract, and a `CamundaCluster` connects through that `Database`. With `spec.pitr`, a [PointInTimeRestore](pointintimerestore.md) can roll the server back to a point in time.

The operator creates the class `cloudnative-pg` when it starts. A server of this class runs as a [CloudNativePG](https://cloudnative-pg.io/) cluster, with the settings of the [CloudNativePGSettings](cloudnativepgsettings.md) `default`. The class needs the CloudNativePG operator on the Kubernetes cluster. Point-in-time recovery also needs the [Barman Cloud plugin](https://cloudnative-pg.io/plugin-barman-cloud/), version 0.16 or later, and cert-manager. See [Installation](../installation.md). Where the class decides an outcome, this page describes the class `cloudnative-pg`.

The smallest server of the class `cloudnative-pg` names a PostgreSQL major, a size, a volume size, and the contract to publish:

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
      requests:
        cpu: 250m
        memory: 512Mi
  storage:
    size: 8Gi
  databaseServerConfig: my-db-server
```

The name of the server must start with a lowercase letter, hold only lowercase letters, digits, and `-`, and be 46 characters or shorter. The class `cloudnative-pg` gives its CloudNativePG cluster the name of the server.

```mermaid
graph LR
    DBS[DatabaseServer] -.->|class| CLS[DatabaseServerClass]
    CLS -.->|parametersRef| SET[CloudNativePGSettings]
    DBS -.->|releaseRef| CR[CamundaRelease]
    DBS -.->|managementReleaseRef| CMR[CamundaManagementRelease]
    DBS -.->|backupStorage.objectStorageRef| OSC[ObjectStorageConfig]
    DBS -->|creates| PG["PostgreSQL instances"]
    DBS -->|publishes| DBSC[DatabaseServerConfig]
    DB[Database] -.->|serverRef| DBSC
```

## The class

`spec.class` names the class of the server. It cannot change after you create the server. To use another class, create a new server and move the data to it. `kubectl get databaseserver` shows the class:

```
NAME    READY   REASON    CLASS            AGE
my-db   True    Healthy   cloudnative-pg   12m
```

Only the controller that the class names writes the status of the server. A server of a class that does not exist has no status, and its `READY` column stays empty. The same is true for a class whose controller never ran. When the controller stops later, the server keeps its last status, and nothing updates it. Create the class, or install the plugin that serves it.

If the settings of the class do not resolve, the server reports `Ready` `False` with reason `ClassNotAccepted`. For example, the settings object is missing, or it holds a value that the controller cannot use. The message names the class and the cause. The instances that run do not change. A class with an invalid size offer is not accepted either, but its servers keep running.

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: ClassNotAccepted
      message: 'DatabaseServerClass "cloudnative-pg" is not accepted: CloudNativePGSettings "default" not found'
```

Correct the class or its settings, as [DatabaseServerClass](databaseserverclass.md#status) describes.

### The fields that a class reads

A class reads only the fields that suit it. `status.ignoredFields` lists each field that you set and that the class of the server does not use:

```yaml
status:
  ignoredFields:
    - size.instanceClass
    - storage.encryption
```

The class `cloudnative-pg` reads the fields of the server as follows:

| Field | The class `cloudnative-pg` |
| --- | --- |
| `size.resources` | Required. The CPU and memory of each instance. |
| `size.instanceClass` | Not used. |
| `instances` | The number of PostgreSQL instances. |
| `storage.size` | Required. The size of the data volume of each instance. |
| `storage.className` | The StorageClass of the data volumes. Without it, the settings of the class decide. |
| `storage.encryption` | Not used. |
| `pitr` | Point-in-time recovery. It needs `backupStorage`. |
| `backupStorage` | The bucket of the archive. It is not used without `pitr`. |
| `identity` | The ServiceAccount of the instance pods. |
| `parameters` | PostgreSQL parameters over the defaults of the settings of the class. See [PostgreSQL parameters](#postgresql-parameters). |

The settings of the class hold the rest, such as the image repository, the scheduling, the write-ahead log volume, and monitoring. See [CloudNativePGSettings](cloudnativepgsettings.md).

## Size and storage

`spec.size` is the size of each instance. It has two forms. `size.resources` holds the CPU and memory, for a class that runs the database in pods. `size.instanceClass` names an instance type, for a class that orders a managed database. A size can set both forms, so that one value suits each kind of class.

`spec.instances` is the number of instances, 1 by default. One instance has no failover. Two or more give CloudNativePG a standby to promote.

`spec.storage.size` is the size of the data volume of each instance. `spec.storage.className` names its StorageClass.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServer
metadata:
  name: my-db
  namespace: my-cluster-ns
spec:
  size:
    resources:
      requests:
        cpu: "1"
        memory: 2Gi
      limits:
        memory: 2Gi
  instances: 3
  storage:
    size: 256Gi
    className: ssd
  # ... the rest of your server
```

A volume cannot shrink. Once `storage.size` is set, the API server refuses a smaller value and refuses to remove it. If you raise the size, CloudNativePG grows the volumes in place when the StorageClass allows volume expansion. `storage.className` cannot change once set. Without it, the volumes use the StorageClass of the settings of the class, else the default StorageClass of the Kubernetes cluster.

A volume that is already larger than the size that the server asks for keeps its size. The server then records a Warning event with reason `StorageShrinkIgnored`. This happens, for example, when the settings of the class lower `walStorageSize`.

The write-ahead log volume comes from `walStorageSize` of the settings. If the settings drop that field, a server that has the volume keeps it, and records a Warning event with reason `WALStorageKept`. To get a smaller volume, or no write-ahead log volume, create a new server.

## PostgreSQL parameters

`spec.parameters` sets PostgreSQL parameters by name, such as `max_connections` or `work_mem`. Each value is a string, as `postgresql.conf` holds it:

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServer
metadata:
  name: my-db
  namespace: my-cluster-ns
spec:
  parameters:
    max_connections: "300"
    work_mem: 16MB
  # ... the rest of your server
```

The settings of the class can give defaults in `parameters`. See [PostgreSQL parameters](cloudnativepgsettings.md#postgresql-parameters). The server takes the defaults, and a value of the server wins over the default of the same name. When you remove a parameter from the server, the default of the class applies again. A parameter that neither sets goes back to the default of CloudNativePG and PostgreSQL. To run the PostgreSQL default of a parameter that the class sets, set that default value on the server.

The limit of 64 names is for each of the two. The server can run up to 128 parameters, and `status.parameters` lists the parameters that the server gives to PostgreSQL:

```yaml
status:
  parameters:
    log_min_duration_statement: 1s
    max_connections: "300"
    work_mem: 16MB
```

PostgreSQL reads some parameters only when it starts, such as `max_connections` and `shared_buffers`. A change of such a parameter restarts the instances. CloudNativePG does the restarts one instance at a time, and no person must approve them. A server with one instance is down during its restart. To see which parameters need a restart, run `SELECT name FROM pg_settings WHERE context = 'postmaster'` on the server.

Until PostgreSQL runs the new value, `ParametersReady` is `Unknown` with reason `ParameterPendingRestart`. The message names each parameter and its value. When the restart is done, the condition returns to `Healthy`:

```yaml
status:
  conditions:
    - type: ParametersReady
      status: Unknown
      reason: ParameterPendingRestart
      message: "These values wait for a restart of PostgreSQL, which CloudNativePG does on its own: max_connections: \"300\"."
```

### Refused parameters

The API server refuses a name that the operator or CloudNativePG sets itself. These names are `port`, `listen_addresses`, the `ssl` names, `wal_level`, the archive and restore names, the replication names, and the `recovery_target` names. Each name that starts with `cnpg.` is refused too. [Validation rules](#validation-rules) lists each one. The message names the parameter:

```
spec.parameters: Invalid value: "object": parameter port belongs to the operator or the provider and cannot be set
```

Other refusals do not stop the server. The server gives PostgreSQL the other parameters, and `ParametersReady` names each refused parameter with the cause. `Ready` does not change. A parameter is refused in these cases:

- The name is not a PostgreSQL parameter name. A name holds only lower-case letters, digits, and `_`, with at most one dot, as in `pg_stat_statements.max`. It starts with a letter or `_`, also after the dot, so `1work_mem` is refused. A space, a tab, or an upper-case letter refuses it.
- The value holds a control character, such as a line break or a tab, or a backslash. CloudNativePG 1.29.0 writes a backslash in a form that PostgreSQL cannot read.
- CloudNativePG refuses the name or the value. For example, CloudNativePG sets `shared_preload_libraries` and `log_destination` itself, and it refuses a `hot_standby_feedback` value that is not a boolean.

```yaml
status:
  conditions:
    - type: ParametersReady
      status: "False"
      reason: ParameterRefused
      message: "The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Invalid value: \"stderr\": Can't set fixed configuration parameter."
```

A value can pass CloudNativePG, and PostgreSQL can still refuse it, for example `work_mem: lots`. The server then takes the parameter off PostgreSQL and runs without it until you change or remove the value, or the PostgreSQL major version changes. `ParametersReady` reports `ParameterNotApplied` with the parameter and its value. The log of the instance gives the cause. Without this step, PostgreSQL does not start on the value at its next restart, for example after a failover. A configuration file can hold a line that PostgreSQL cannot read, or a parameter name that it does not know. PostgreSQL then applies nothing of that file. `ParametersReady` reports the same reason with that line, and the server keeps its other parameters.

The server cannot find a wrong value of a parameter that PostgreSQL reads only when it starts. PostgreSQL takes such a value at the next restart, and refuses to start when it cannot use it. The instances then do not start again, and `ClusterReady` reports it. Correct the value.

CloudNativePG refuses a `shared_buffers` larger than the memory request of the server. It then refuses the whole cluster, so the cluster takes no other change until you correct the value or the memory request. `ClusterReady` and `Ready` report `False` with reason `Error`, and the message gives the answer of CloudNativePG.

The server asks PostgreSQL only while `ClusterReady` is `True`. Until then, `ParametersReady` is `Unknown` with reason `ParametersNotChecked`, and the message says why. A new server whose first start has a value that PostgreSQL refuses never starts, so the server cannot ask. `Ready` then stays `False`, and the log of the instance names the parameter. Correct the value.

Remove the parameter, or correct its value. `ParametersReady` then returns to `Healthy`.

## Endpoints and credentials

The `cloudnative-pg` class requires TLS for all TCP connections, including physical replication. The server rejects plaintext even with a valid password. Configure your client to use TLS. You do not need to set anything on the server. A new cluster that replaces the server during [recovery](#recovery) enforces the same rule.

The published contract carries the connection details. Its `host` is the read-write Service of the server, `my-db-rw.my-cluster-ns.svc`, on port 5432. Its `adminCredentialsSecretRef` names the Secret `my-db-superuser`, which CloudNativePG writes with the keys `username` and `password`.

The contract waits for that Secret and the server certificate. The operator reads the CA and server certificate Secrets that the active CloudNativePG cluster names in `status.certificates`. It verifies the certificate against the CA and the read-write Service name.

The operator copies only the public CA certificates to `ca.crt` in an immutable Secret. The contract points to that copy in `spec.caSecretRef`. The source Secret can hold a signing key. Never mount it in a client.

When the CA changes, the operator publishes a new copy before it changes the reference. Earlier copies stay available to existing clients until you delete the server. The operator sets the reference to `null` if it cannot read the cluster or its certificates. It does the same if verification or publication fails. It keeps the endpoint, credentials and recovery records.

If the operator cannot read or update the contract, the old reference can stay visible. Check `ContractReady` on the server before you use it. A failed read sets `ContractReady=False` with reason `InvalidReference`. Check that the operator can `get` and `patch` the `DatabaseServerConfig` and publish Secrets in the namespace. The operator retries when a read or update fails.

The operator checks the certificates again when either Secret changes. For a healthy server, it also schedules a check when the first certificate in the verified chain expires.

If you stop archiving while the CA is missing, the contract disables point-in-time recovery. If the superuser Secret is also missing, the operator still clears the CA reference. It updates the recovery settings when the superuser Secret returns.

Give the contract to a `Database` in the same namespace:

```yaml
apiVersion: core.camunda.io/v1
kind: Database
metadata:
  name: my-db-camunda
  namespace: my-cluster-ns
spec:
  serverRef: my-db-server
  databaseName: camunda
  # ... the rest of your database
```

If you change `spec.databaseServerConfig`, the server publishes the contract under the new name and removes the old one. A `Database` that still names the old contract reports `Ready` `False` with reason `InvalidReference`. Point it at the new name. The contract that asked for the last rollback stays, because it holds the answer. See [Recovery](#recovery).

## Point-in-time recovery

Without `spec.pitr`, no point-in-time restore can reach the server, and its contract publishes `pitr.enabled: false`. With `spec.pitr`, the server keeps a continuous archive in the bucket of `spec.backupStorage`. It writes its write-ahead log there and takes base backups on a schedule. A restore starts from a base backup and replays the log up to the requested point.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServer
metadata:
  name: my-db
  namespace: my-cluster-ns
spec:
  pitr:
    retentionDays: 30
  backupStorage:
    objectStorageRef: my-backup-bucket
  # ... the rest of your server
```

`backupStorage.objectStorageRef` names an [ObjectStorageConfig](objectstorageconfig.md) in the namespace of the server. Each server writes under a path of its own, so one bucket can hold the archives of many servers. A server with `pitr` and no `backupStorage` reports `Ready` `False` with reason `BackupStorageMissing`.

The contract of a server with `pitr` declares `pitr.enabled: true`, `pitr.recovery: operator`, and `pitr.retentionPeriodDays`. A [PointInTimeRestore](pointintimerestore.md) reads these values.

### Retention

`pitr.retentionDays` is how far into the past a restore can reach. The bucket keeps the archive for that number of days, and the contract publishes the same number.

A raised retention does not bring back what the shorter one already removed. The window grows only as the archive writes new data.

`status.reachableFrom` and `status.reachableUntil` show the latest span in which a restore can reach every point:

- `status.reachableFrom` is the start of the span. A restore cannot reach a point older than `pitr.retentionDays`, also when this field is older.
- `status.reachableUntil` is the end of the span. A restore can reach only the points before it. It is unset when the span runs up to now.

Both fields are unset while no base backup can serve a restore.

```yaml
status:
  reachableFrom: "2026-07-25T09:58:00Z"
  objectStorageRefs:
    - my-backup-bucket
```

`status.reachableUntil` is set when the span ends before now. While the uploads of the write-ahead log fail, it is the point where they stopped. See [Readiness of the archive](#readiness-of-the-archive). After `backupStorage` moves back to an earlier location, it is the point where the server left that location. It stays set until the first base backup at that location completes.

The span starts after the last gap in the archives. A [new archive](#a-new-archive) starts after a gap. A rollback leaves a gap only when the first base backup of the new archive completes after the old archive closed. An older archive at the same location can still hold a point before the gap.

`status.objectStorageRefs` lists the `ObjectStorageConfig` objects whose buckets hold backups of the server. A bucket stays in the list after `backupStorage` moves away from it, because it still holds the archive that the server wrote there.

### Schedule

The server takes a base backup on the schedule `archive.baseBackupSchedule` of the settings of its class. The default runs daily at 02:00 UTC. [Base backups](cloudnativepgsettings.md#base-backups) gives the format.

### Readiness of the archive

When you enable archiving on a running server, CloudNativePG rolls out the Barman plugin to the instance pods. The first base backup runs on the primary as soon as CloudNativePG reports it healthy and its Barman sidecar is ready. It does not wait for a standby or the next scheduled time. The same rule applies to a new server. For later backups, CloudNativePG follows the target policy of the cluster.

`ArchiveReady` stays `False` with reason `Blocked` until the first base backup completes. To verify the new archive, check for `Ready=True` and `ArchiveReady=True` with reason `Healthy`. The start of the recovery window appears in `status.reachableFrom`.

If uploads of the write-ahead log fail for more than five minutes, `ArchiveReady` and `Ready` turn `False` with reason `ArchiveFailing`. The message says what CloudNativePG reports. The archive holds every point up to the last segment that arrived. A restore cannot reach a point after it, and `status.reachableUntil` shows that point:

```yaml
status:
  reachableFrom: "2026-07-25T09:58:00Z"
  reachableUntil: "2026-08-20T11:42:00Z"
  conditions:
    - type: ArchiveReady
      status: "False"
      reason: ArchiveFailing
```

Repair the bucket or its credentials. The plugin then uploads the held-back segments, and both conditions return to `True`. `status.reachableUntil` is then unset again.

### A new archive

The server starts a new archive in these cases:

- A rollback replaces the cluster.
- You remove `spec.pitr`, then add it again.
- The archive moves to another location. A change of `backupStorage.objectStorageRef` to another bucket does this. So does an edit of the `ObjectStorageConfig` to another bucket, path, endpoint, or region.

A new archive starts at its first base backup. No restore can reach a point between the end of one archive and the start of the next. A rollback reads only the location that the server archives to now. A point in an archive of an earlier location is refused, and the message names both locations.

### Base backups are not the backup model

The base backups belong to the archive. [BackupSchedule](backupschedule.md) and [LogicalBackupRDBMS](logicalbackuprdbms.md) take logical dumps instead, and they never use these base backups. Run both on one cluster. The logical backups restore the Camunda data. The archive restores the server to a point in time.

## Recovery

A server with `pitr` rolls itself back to any point in its archives. For a Camunda cluster, use a [PointInTimeRestore](pointintimerestore.md). It suspends the cluster, asks the server for the rollback, and restores the primary storage in step with it.

You can also ask for a rollback by hand, for a consumer outside the operator. Stop every writer first. Then write `spec.recovery` on the published contract:

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServerConfig
metadata:
  name: my-db-server
  namespace: my-cluster-ns
spec:
  recovery:
    requestID: 3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e
    requestedBy: my-cluster-ns/my-restore
    targetTime: "2026-08-20T14:30:00Z"
  # ... the rest of your contract
```

The answer arrives in `spec.pitr.lastRecovery` on the same contract. [DatabaseServerConfig](databaseserverconfig.md#recovery-request) documents the request and the results.

**CAUTION: A rollback erases everything that the server wrote after `targetTime`.** It rolls back every logical database on the server. For this reason, a [PointInTimeRestore](pointintimerestore.md) refuses a server that more than one `Database` uses, with reason `SharedServer`.

### What a rollback does

Before the rollback, the server waits up to 5 minutes until the bucket holds the requested point. Then the operator builds a new CloudNativePG cluster from the archive. The new cluster has the name of the server and a suffix, for example `my-db-r1` for the first rollback of `my-db`.

Before the contract switches, the operator waits for a healthy cluster and its credentials and verifies the server certificate. If the operator cannot verify or publish the replacement CA, the server reports `Ready=False`. Read the condition message and check the replacement cluster’s certificate Secrets. The original contract stays in use.

The contract switches the host, superuser Secret and CA reference together. The new host looks like `my-db-r1-rw.my-cluster-ns.svc`. A `CamundaCluster` restarts its pods to use them.

The operator keeps the old cluster and its volumes until CloudNativePG confirms the PostgreSQL major of the recovered data directory. The latest contract probe must succeed and confirm the new cluster's PostgreSQL major and system identifier. A change to the endpoint or admin credentials requires another successful probe. If the contract disappears, the operator republishes the verified endpoint and waits for another probe.

Even after the contract reports `Completed`, the operator checks both clusters, the probe and the published CA before deleting the old cluster. It keeps the old data if any check fails.

If the replacement loses a certificate Secret, `ContractReady` reports `MissingSecret`. The contract keeps the new host and the recovery result. The operator clears the CA reference. Check that CloudNativePG restores the Secret in the message. The operator verifies the certificates and publishes the reference again. If only the public copy disappears, the operator recreates it from the verified certificates.

Deletion waits until the contract reports `Ready=True` for its current generation. If only the CA changes, the contract controller can reuse a recent successful SQL probe. Check [`status.probedAt`](databaseserverconfig.md#server-probe) on the contract to see when the controller last connected.

If a cluster has a different UID, system identifier or PostgreSQL major than expected, `Ready` reports `PostgresVersionUncertain`. Check the published host and each cluster's owner and UID. Compare each PostgreSQL system identifier, image tag and data directory major with the server status.

If the bucket does not hold the point, the rollback ends with `result: Failed`. The server keeps running from the old cluster. Repair the bucket or its credentials, then ask again. While the uploads fail, a request for a point after `status.reachableUntil` gets this result.

The new cluster writes an archive of its own in the same bucket. The old archive stays, so a later restore can reach a point before the rollback. The new cluster runs under the same ServiceAccount, `my-db-postgres`, so the bucket keeps its trust in the pods. See [Authentication to the bucket](#authentication-to-the-bucket).

While a rollback runs, an edit of `spec.databaseServerConfig`, `spec.pitr`, `spec.backupStorage`, or the bucket waits until the rollback is answered. Until then, `Ready` reports `InvalidReference`, and the message says what to put back.

### Refused requests

| `result` | Cause |
| --- | --- |
| `Failed` | The server is suspended. Unsuspend it, then ask again. |
| `Failed` | Another owner controls the ServiceAccount `my-db-postgres`. Remove that ServiceAccount, then ask again. |
| `Unavailable` | The server has no `pitr`, or another owner controls its `ObjectStore`. |
| `Unavailable` | `targetTime` is in the future, or older than `pitr.retentionDays`. |
| `Unavailable` | `targetTime` is older than the point to which a shorter retention pruned the archive. The message names that point. |
| `Unavailable` | No archive of the server holds `targetTime`, or the archive is in an earlier location. The message names the windows that the server holds. |

`status.recovery` is the rollback that the server works on now, or the last one it answered:

```yaml
status:
  recovery:
    requestID: 3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e
    contract: my-db-server
    requestedBy: my-cluster-ns/my-restore
    targetTime: "2026-08-20T14:30:00Z"
    startedAt: "2026-08-20T14:55:03Z"
    result: Completed
    completedAt: "2026-08-20T15:02:11Z"
```

`result`, `message`, and `completedAt` are empty while the rollback runs. `startedAt` is when the server took the request.

## Authentication to the bucket

If the `ObjectStorageConfig` holds static credentials, the operator copies them into the Secret `my-db-archive` next to the server. Anyone who can read Secrets in that namespace can then read the bucket credentials. Use workload identity to keep them out of the namespace.

The instance pods run under the ServiceAccount of `spec.identity.serviceAccountName`. Without it, the class `cloudnative-pg` uses the server name and `-postgres`, here `my-db-postgres`. The operator creates the ServiceAccount. The name cannot change after you create the server, and a rollback does not change it. So a cloud binding that names it stays valid. The principal to bind is `system:serviceaccount:my-cluster-ns:my-db-postgres`. While the server archives, the Barman Cloud plugin gives this ServiceAccount access to the archive settings. You do not add RBAC for it.

If the `ObjectStorageConfig` uses workload identity, the operator puts its annotation on that ServiceAccount. Add your own annotations with `spec.identity.serviceAccountAnnotations`. A value that you set wins over the derived value of the same key.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServer
metadata:
  name: my-db
  namespace: my-cluster-ns
spec:
  identity:
    serviceAccountAnnotations:
      eks.amazonaws.com/role-arn: "arn:aws:iam::123456789012:role/my-db-archive"
  # ... the rest of your server
```

## Monitoring

When the settings of the class turn on monitoring, each server gets a `PodMonitor` over its instance pods. The `PodMonitor` of `my-db` is `my-db-metrics`. `MonitoringReady` reports it, and it never affects `Ready`. See [Monitoring](cloudnativepgsettings.md#monitoring).

## Suspend

`spec.suspend: true` stops the instances and keeps their volumes. `ClusterReady` reports `Suspending`, then `Suspended`. A missing archive alone leaves `Ready` at `True` with reason `Suspended`. If the server loses trust in the published CA, `Ready` and `ContractReady` turn `False`.

Once you repair the certificates, the operator restores the CA reference even if the archive is still missing. `ContractReady` returns to `Healthy` and `Ready` to `Suspended`. The instances stay stopped.

If a rollback has switched the contract, suspension waits for the replacement to pass the [recovery checks](#what-a-rollback-does). The operator stops the old backup schedule after the contract reports `Completed`. It keeps the replacement running so the probe can reach it. While `Ready` reports `PendingSuspension`, check the contract and its probe. After the checks pass, the operator removes the original cluster and suspends the replacement automatically.

The base backup schedule stops with the server. The write-ahead log of the last moments before the stop still reaches the bucket.

The published contract stays, but the server does not answer. Suspend a server only after every cluster that uses it is suspended.

Set the field back to `false`, and the instances start again on the same volumes.

## The PostgreSQL version

Set `spec.version` to a PostgreSQL major such as `"17"` to choose it yourself. This value wins even when the release is missing. To use a release default, omit `spec.version` and set one of these references. The API rejects a server that sets both.

- For a cluster, set `spec.releaseRef` to a [CamundaRelease](camundarelease.md).
- For a management plane, set `spec.managementReleaseRef` to a [CamundaManagementRelease](camundamanagementrelease.md).

Both releases give the default in `spec.databaseServer.version`. This server takes its initial major from `camunda-8-10`.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServer
metadata:
  name: my-db
  namespace: my-cluster-ns
spec:
  releaseRef: camunda-8-10
  # ... the rest of your server
```

Camunda 8.9 supports PostgreSQL 14 and later, and Camunda 8.10 supports PostgreSQL 15 and later. See the [RDBMS version support policy](https://docs.camunda.io/docs/self-managed/concepts/databases/relational-db/rdbms-support-policy/). If the server needs a default and the release or its version is missing, `Ready` reports `InvalidReference`. Supply the missing value. The server waits before it creates storage. An initial version below 14 gives `UnsupportedVersion`.

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: UnsupportedVersion
      message: "Camunda needs PostgreSQL 14 or later: the server version is 13"
```

A `CamundaCluster` on 8.10 refuses a server below 15 with reason `UnsupportedVersion`. See [Secondary storage](camundacluster.md#secondary-storage).

The server saves the choice in `status.initialVersion` before it creates storage. From then on, editing, replacing or deleting the release leaves the server on its chosen major. This holds even before the first pod starts, after a restart and during suspension. Clusters and management planes still need their own releases.

Read `status.version` to find the last major that CloudNativePG confirmed for the data directory. It stays empty until the first confirmation. The server keeps this value during suspension.

Changing `spec.version` cannot upgrade or downgrade a server. A new request for another major gives `Ready: False` and a Warning event with reason `VersionChangeRefused`. The server keeps its current major and continues backups and recovery. Remove `spec.version` or set it to the current major to clear the refusal. After a separate upgrade, you can reapply the original explicit `spec.version` without a refusal. The server keeps the upgraded major.

To run a later major, create a new `DatabaseServer` on that major and move the data to it. A point-in-time restore cannot do this, because only the major that wrote an archive can read it.

## Images

The image is `ghcr.io/cloudnative-pg/postgresql:<version>` by default. For an air-gapped cluster, set `imageRepository` in the settings of the class. See [Image](cloudnativepgsettings.md#image).

The operator compares numeric majors. If the running image has the tag `:017`, setting `spec.version` to `"17"` keeps that tag.

If the mirror needs a pull Secret, create the ServiceAccount `my-db-postgres` with the Secret before you create the server. The operator takes over the ServiceAccount and does not change its `imagePullSecrets`. When you delete the server, the ServiceAccount goes with it, also one that you created. The pull Secret stays.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: my-db-postgres
  namespace: my-cluster-ns
imagePullSecrets:
  - name: my-mirror-pull
```

Kubernetes gives a pod the pull Secrets of its ServiceAccount only when it creates the pod. If you add the Secret to a server that runs, delete the instance pods that cannot pull the image. CloudNativePG then creates them again with the Secret.

## Name collisions

The server never writes on an object that another owner holds under a name that the server derives. Each case shows on a condition, and the message names the owner:

- A CloudNativePG cluster of the server name that this server does not own: `ClusterReady` reports `ClusterTaken`. The server runs nothing, and it removes its contract, its base backup schedule, and its `PodMonitor`.
- A `DatabaseServerConfig` of the name in `spec.databaseServerConfig` that this server did not publish: `ContractReady` reports `ContractTaken`. The server publishes nothing, and the contract keeps its endpoint and credentials.
- A Barman Cloud `ObjectStore` of the server name that another owner controls: `ArchiveReady` reports `ArchiveTaken`. The server writes no archive, its contract declares `pitr.enabled: false`, and it refuses rollbacks.
- A ServiceAccount of the name `my-db-postgres` that another owner controls: `ClusterReady` reports `Blocked`. The server does not write its CloudNativePG cluster, and it refuses rollbacks.
- The archive Secret, the base backup schedule, or the `PodMonitor` under another owner: `ArchiveReady` or `MonitoringReady` reports `False`.

Remove the other object, or give this server a name of its own. The server then continues with the archives that it had. While the `ObjectStore` name was held, the server wrote no archive, so no restore can reach a point in that time.

## Deletion

Deleting a `DatabaseServer` of the class `cloudnative-pg` removes the CloudNativePG cluster, its data volumes, the ServiceAccount of the instance pods, and the published contract. The objects in the bucket stay. If you no longer need them, remove them yourself.

## Status

`kubectl get databaseserver` shows `Ready`, its reason, the class, and the age. `-o wide` adds the PostgreSQL version.

```yaml
status:
  observedGeneration: 3
  initialVersion: "17"
  initialVersionExplicit: true
  version: "17"
  reachableFrom: "2026-07-25T09:58:00Z"
  objectStorageRefs:
    - my-backup-bucket
  recovery:
    # ... see Refused requests
  provider:
    # ... the state of the controller of the class
  conditions:
    - type: Ready
      status: "True"
      reason: Healthy
    - type: ClusterReady
      status: "True"
      reason: Healthy
      message: 3 of 3 instances are ready
    - type: ArchiveReady
      status: "True"
      reason: Healthy
    - type: ContractReady
      status: "True"
      reason: Healthy
    - type: MonitoringReady
      status: "True"
      reason: Disabled
    - type: ParametersReady
      status: "True"
      reason: Healthy
```

The reasons `ClassNotAccepted`, `SizeFormMissing`, `StorageSizeMissing`, and `BackupStorageMissing` mean the same for every class. A class reports `StorageSizeMissing` and `BackupStorageMissing` only when it needs that field, and the class `cloudnative-pg` needs both. The other condition types and reasons below are those of the class `cloudnative-pg`.

| Type | Reason | Meaning | What to do |
| --- | --- | --- | --- |
| `Ready` | `Healthy` | Every part of the server is in its desired state. | Nothing. |
| `Ready` | `ClassNotAccepted` | The settings of the class do not resolve, for example because they are missing. The message names the cause. | See [The class](#the-class). |
| `Ready` | `SizeFormMissing` | The server does not set the form of `size` that its class reads. The message names the field. | Set `size.resources` for the class `cloudnative-pg`. |
| `Ready` | `StorageSizeMissing` | The class needs `storage.size`, and the server sets none. | Set `storage.size`. |
| `Ready` | `BackupStorageMissing` | The server sets `pitr` and no `backupStorage`. | Set `backupStorage.objectStorageRef`, or remove `pitr`. |
| `Ready` | `Blocked` | The archive holds no base backup yet, or `ClusterReady` is `Blocked`. | Wait for the base backup. Otherwise read `ClusterReady`. |
| `Ready` | `Creating`, `Updating`, `Failing`, `Degraded`, `Down` | `ClusterReady` holds `Ready` back. | Read the row of `ClusterReady` with the same reason. |
| `Ready` | `ArchiveFailing` | The write-ahead log does not reach the bucket. | Read `ArchiveReady`. |
| `Ready` | `PendingSuspension` | The replacement must stay reachable until the rollback passes its final checks. | Check the contract, credentials and certificates. See [Suspend](#suspend). |
| `Ready` | `Suspended` | `spec.suspend` is true and the instances are stopped. | Nothing. |
| `Ready` | `ClusterTaken`, `ContractTaken`, `ArchiveTaken` | Another owner holds a name that the server derives. | See [Name collisions](#name-collisions). |
| `Ready` | `CNPGNotInstalled` | The Kubernetes cluster did not serve the CloudNativePG kinds when the operator started. | Install CloudNativePG, then restart the operator. |
| `Ready` | `BarmanPluginNotInstalled` | The server sets `pitr`, and the Kubernetes cluster did not serve the Barman Cloud plugin when the operator started. | Install the plugin, then restart the operator. |
| `Ready` | `InvalidReference` | A reference or version is missing, an edit waits for a rollback, or the server cannot verify or publish its CA. | Read the message. Check the spec and the certificates of the active or recovery cluster. |
| `Ready` | `UnsupportedVersion` | The version is below 14. The message names the floor and the version. | Set version 14 or later. See [The PostgreSQL version](#the-postgresql-version). |
| `Ready` | `MissingSecret` | The bucket credentials or server certificates are missing. The message names the missing Secret or key. | Check the bucket credentials and the certificate Secrets of the active or recovery cluster. |
| `Ready` | `VersionChangeRefused` | A later `spec.version` requests a different major. | Remove `spec.version` or set it to the current major. See [The PostgreSQL version](#the-postgresql-version). |
| `Ready` | `PostgresVersionUncertain` | The server cannot verify the major for existing data. It stops changes to the database. If the endpoint points to another owner's cluster, the server removes its own `DatabaseServerConfig`, `ScheduledBackup` and `PodMonitor` for that cluster. | Check the endpoint, cluster identity, image and data directory against the saved major. Resolve the conflict before you resume. |
| `ClusterReady` | `Creating`, `Updating` | CloudNativePG is starting or changing the instances. | Wait. |
| `ClusterReady` | `Healthy` | Every instance is ready. | Nothing. |
| `ClusterReady` | `Failing` | CloudNativePG reports a phase that it does not leave on its own. The message names the phase. | Read the CloudNativePG cluster for the cause. |
| `ClusterReady` | `Degraded` | At the end of the [grace period](../architecture.md#status-conventions), 30 minutes by default, the cluster is not in its desired state. At least one instance is ready. Not every instance is ready, or CloudNativePG reports a phase other than healthy. The message names the ready count and the phase. | Read the phase and the instances in the status of the CloudNativePG cluster. |
| `ClusterReady` | `Down` | At the end of the grace period, no instance is ready, or a wait that `Blocked` reported still holds. The message says which. A blocked wait can stand while the existing instances still serve. | Read the message. For no ready instance, read the CloudNativePG cluster and the pods of its instances. For a wait, read the `Blocked` row. |
| `ClusterReady` | `Suspending`, `Suspended` | `spec.suspend` is true. | Nothing. |
| `ClusterReady` | `Blocked` | The ServiceAccount `my-db-postgres` belongs to another owner, or the cluster that a rollback moved to is gone. The message says which. At the end of the grace period, the reason changes to `Down`, and the message still names the owner. | See [Name collisions](#name-collisions), or [Recovery](#recovery). |
| `ClusterReady` | `Error` | The API server or CloudNativePG refused the cluster, for example a `shared_buffers` larger than the memory request. The cluster takes no change until the cause is gone. The message gives the answer. | Correct the field that the message names. |
| `ClusterReady` | `ClusterTaken` | A CloudNativePG cluster of the server name belongs to another owner. | See [Name collisions](#name-collisions). |
| `ArchiveReady` | `Disabled` | The server has no `pitr`. | Nothing. |
| `ArchiveReady` | `Blocked` | The archive holds no base backup yet. | If no `Backup` exists, check the `ScheduledBackup`. It stays suspended until the primary is healthy and its Barman sidecar is ready. Check the primary pod for startup failures. If a `Backup` exists, read its status for the cause. |
| `ArchiveReady` | `ArchiveFailing` | Uploads of the write-ahead log have failed for more than five minutes. | Repair the bucket or its credentials. |
| `ArchiveReady` | `ArchiveTaken` | A Barman Cloud `ObjectStore` of the server name belongs to another owner. | See [Name collisions](#name-collisions). |
| `ArchiveReady` | `Healthy` | The archive holds a base backup and receives the write-ahead log. | Nothing. |
| `ContractReady` | `CNPGNotInstalled` | The operator withdrew the CA because CloudNativePG was missing at startup. | Install CloudNativePG, then restart the operator. |
| `ContractReady` | `MissingSecret` | CloudNativePG has yet to report the certificates or a Secret lacks a required key. | Check the Secrets in the active cluster's `status.certificates` for `ca.crt` and `tls.crt`. |
| `ContractReady` | `InvalidReference` | The operator cannot read the contract or cluster, verify the certificates or publish the CA. | Check access to the `DatabaseServerConfig`, the CloudNativePG `Cluster` and the certificate Secrets. Check the CA, certificate and Service name. Resolve any name conflict before the operator publishes the copy. |
| `ContractReady` | `Blocked` | The superuser Secret or a credential is missing. | Check the username and password in the superuser Secret. |
| `ContractReady` | `ContractTaken` | The contract name belongs to another owner. | See [Name collisions](#name-collisions). |
| `ContractReady` | `Disabled` | The cluster name is taken, so the server removed the contract. | Read `ClusterReady`. |
| `ContractReady` | `Healthy` | The contract is published. | Nothing. |
| `MonitoringReady` | `Disabled` | Scraping is off. | Nothing. |
| `MonitoringReady` | `Healthy` | The `PodMonitor` exists. | Nothing. |
| `ParametersReady` | `Healthy` | PostgreSQL runs each parameter, or the server has none. | Nothing. |
| `ParametersReady` | `ParameterRefused` | The server did not give PostgreSQL one or more parameters. The message names each one with the cause. | Remove the parameter, or correct its name or value. See [Refused parameters](#refused-parameters). |
| `ParametersReady` | `ParameterNotApplied` | PostgreSQL refused the value of a parameter, and the server runs without that parameter. The message names the parameter and the value. | Correct the value. The log of the instance gives the cause. |
| `ParametersReady` | `ParametersNotChecked` | The status is `Unknown`. The server did not ask PostgreSQL yet, for example because the instances do not run. The message says why. | Read `ClusterReady`. |
| `ParametersReady` | `ParameterPendingRestart` | The status is `Unknown`. PostgreSQL takes the new value of a parameter only when it starts, and it did not restart yet. The message names the parameter and the value. | Wait for the restart. Read `ClusterReady` if it takes long. |

`MonitoringReady` and `ParametersReady` never affect `Ready`. `ArchiveReady` affects `Ready` only on a server with `pitr`.

`status.initialVersion` records the first choice. `status.initialVersionExplicit` is true when `spec.version` supplied it. The field is absent for a release default. `status.version` records the last confirmed major. `status.parameters` lists the PostgreSQL parameters that the server gives to PostgreSQL. See [PostgreSQL parameters](#postgresql-parameters). `status.ignoredFields` lists the fields that the class does not use. See [The fields that a class reads](#the-fields-that-a-class-reads). `status.reachableFrom`, `status.reachableUntil`, and `status.objectStorageRefs` describe the archives. See [Retention](#retention). `status.recovery` is the last rollback. See [Refused requests](#refused-requests).

`status.provider` is the state that the controller of the class keeps for the server. Its keys are not part of the API, and they can change in any release. Do not read them in a script or a tool.

`status.observedGeneration` is the last generation that the controller of the class processed.

## Fields

The [API reference](api-reference.md#databaseserver) lists every field of `DatabaseServer`, with its type, whether it is required, its default, and its validation.

## Validation rules

- `metadata.name` must be a DNS-1035 label of 46 characters or fewer: lowercase letters, digits, and `-`, starting with a letter.
- `class` and `databaseServerConfig` are required.
- `class` cannot change: `class is immutable`.
- `identity.serviceAccountName` cannot be added, changed, or removed after you create the server: `identity.serviceAccountName is immutable`.
- `storage` cannot be removed once set. `storage.size` cannot decrease or be removed once set. `storage.className` and `storage.encryption` cannot change once set.
- `size` needs `resources`, `instanceClass`, or both. An amount must not be negative, and a limit must not be less than its request.
- `version` is a bare major, such as `17`. An initial major below 14 gives `Ready` reason `UnsupportedVersion`.
- `version` cannot change the major once the server saves its choice. See [The PostgreSQL version](#the-postgresql-version).
- `pitr.retentionDays` must be from 1 to 36500.
- `instances` must be 1 or more.
- `parameters` holds at most 64 names. The message of a refused name is `parameter <name> belongs to the operator or the provider and cannot be set`. The operator or the provider sets these names itself:
    - `port` and `listen_addresses`
    - `ssl`, `ssl_ca_file`, `ssl_cert_file`, and `ssl_key_file`
    - `archive_command`, `archive_library`, `archive_mode`, and `restore_command`
    - `wal_level`
    - `hot_standby`, `primary_conninfo`, `primary_slot_name`, and `synchronous_standby_names`
    - `recovery_target`, `recovery_target_action`, `recovery_target_inclusive`, `recovery_target_lsn`, `recovery_target_name`, `recovery_target_time`, `recovery_target_timeline`, and `recovery_target_xid`
    - each name that starts with `cnpg.`, which CloudNativePG keeps for itself

## A production-shaped example

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServer
metadata:
  name: my-db
  namespace: my-cluster-ns
spec:
  class: cloudnative-pg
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
    size: 256Gi
  pitr:
    retentionDays: 30
  backupStorage:
    objectStorageRef: my-backup-bucket
  identity:
    serviceAccountAnnotations:
      eks.amazonaws.com/role-arn: "arn:aws:iam::123456789012:role/my-db-archive"
  parameters:
    max_connections: "300"
  databaseServerConfig: my-db-server
```

## Related

- [DatabaseServerClass](databaseserverclass.md): the class that `spec.class` names.
- [CloudNativePGSettings](cloudnativepgsettings.md): the settings of the class `cloudnative-pg`.
- [CamundaRelease](camundarelease.md) supplies the initial major through `spec.releaseRef`.
- [CamundaManagementRelease](camundamanagementrelease.md) supplies the initial major through `spec.managementReleaseRef`.
- [DatabaseServerConfig](databaseserverconfig.md): the contract this kind publishes.
- [Database](database.md): creates the logical database and its users on the published contract.
- [ObjectStorageConfig](objectstorageconfig.md): the bucket that `spec.backupStorage.objectStorageRef` names.
- [PointInTimeRestore](pointintimerestore.md): reads `pitr.enabled` and the retention period from the published contract.
- [Write a class controller](../guides/writing-a-class-controller.md): provide a `DatabaseServer` through another provider.
- [Secondary storage guide](../guides/secondary-storage.md): how to choose and connect secondary storage.
- [Installation](../installation.md): CloudNativePG, cert-manager, and the Barman Cloud plugin.
