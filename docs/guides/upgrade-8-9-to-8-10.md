# Upgrade Camunda 8.9 to 8.10

This guide moves the resources of the operator from Camunda 8.9 to 8.10: the orchestration clusters, Optimize, and the management plane. Camunda describes the upgrade itself in [Prepare for upgrade](https://docs.camunda.io/docs/self-managed/upgrade/prepare-for-upgrade/). This page says what to do with the operator, and which Camunda defaults change.

Move the management plane first, then the clusters, then the Optimize of each cluster. Hub on 8.10 serves clusters on 8.9 and on 8.10, as the [component version matrix](https://docs.camunda.io/docs/reference/supported-environments/#component-version-matrix) of Camunda allows. A plane on 8.9 stops serving a cluster that moves to 8.10.

## Before you start

1. Make sure that the storage of each cluster meets the floor of Camunda 8.10. Camunda lists the versions in [Supported environments](https://docs.camunda.io/docs/reference/supported-environments/#component-requirements).

    | Storage | Camunda 8.9 | Camunda 8.10 |
    | --- | --- | --- |
    | Elasticsearch | 8.19 or later, or 9.2 or later | 8.19 or later, or 9.4 or later |
    | PostgreSQL | 14 or later | 15 or later |

    The storage contract of a cluster shows the version of its server:

    ```bash
    kubectl get searchconfig my-storage-config -n my-cluster-ns -o jsonpath='{.status.serverVersion}'
    kubectl get databaseserverconfig my-db-server -n my-cluster-ns -o jsonpath='{.status.serverVersion}'
    ```

    A cluster on 8.10 refuses a server below the floor. Upgrade the storage first. See [Secondary storage](../crds/camundacluster.md#secondary-storage).

2. Make sure that the PostgreSQL server of the management plane runs PostgreSQL 14 to 17. Management Identity 8.10 supports these versions only. The operator does not check this version, so read it in the `DatabaseServerConfig` in the namespace of the plane. A server that a cluster on 8.10 also uses needs PostgreSQL 15 to 17.
3. Move each cluster to the latest patch of 8.9. Camunda recommends the latest patch before a move to the next minor. See [Upgrade](../crds/camundacluster.md#upgrade).
4. Back up each cluster. Camunda does not support a move back from 8.10 to 8.9, so a backup is the only way back. See [Backup](backup.md). These backups do not hold the data of Optimize.
5. Read [Changed defaults](#changed-defaults), and decide which behavior of 8.9 you keep.

## Move the management plane to Hub

On Management Identity 8.10, Hub replaces Console and Web Modeler. Hub needs a database. If the plane ran Web Modeler, give Hub the database of Web Modeler. Hub then takes over its projects as workspaces. Otherwise, give Hub a new database. `status.hub.ranWebModeler` reads `true` on a plane that ran Web Modeler. [Move from Web Modeler to Hub](../crds/camundamanagementcluster.md#move-from-web-modeler-to-hub) gives each step and each status. In short:

1. Back up the database of Management Identity. For a database that a `DatabaseConfig` names, use a [DatabaseBackup](../crds/databasebackup.md), as in [Back up and restore the plane databases](management-plane.md#back-up-and-restore-the-plane-databases). Otherwise, use the tools of your database server.
2. In one change, set `identity.version` to 8.10, remove `console` and `webModeler`, and add `hub` with its database.
3. If the plane ran Web Modeler, confirm a backup of its database before Hub migrates it:
    1. Wait until `HubReady` reads `AwaitingBackup`. Then back up the database that the message names, in the same way.
    2. Set the annotation `camunda.io/hub-migration-backup-taken: "true"` on the `CamundaManagementCluster`.
4. Wait until `HubReady` reads `Healthy`. Before that, Hub runs one pod that migrates the database, and `HubReady` reads `Migrating`.

The plane of a [CamundaManagementClusterClaim](../crds/camundamanagementclusterclaim.md#hub) moves the same way. Select an allowed [management release](../crds/camundamanagementrelease.md) with Identity and Hub on 8.10. In the claim, set `spec.releaseRef` and `spec.management.hub`, and remove `console` and `webModeler` in the same edit. Hub gets the management database of the claim, so you add no database. If the plane ran Web Modeler, set the annotation on the plane, not on the claim.

In the two Keycloak modes, the realm keeps the `console` client of Management Identity 8.9. Hub does not use it. Remove it in Keycloak when you no longer need it. The first administrator keeps the roles `Console`, `Web Modeler`, and `Web Modeler Admin`. In Hub, these roles give the same access as `DevOps`, `Hub`, and `Hub Admin`. See [Manage roles](https://docs.camunda.io/docs/self-managed/components/management-identity/application-user-group-role-management/manage-roles/).

## Upgrade a cluster

Create a release for 8.10, with the connectors on the same minor:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaRelease
metadata:
  name: camunda-8-10
spec:
  version: "8.10.13"
  connectors:
    version: "8.10.11"
  # ... the storage versions, which meet the floors above
```

Then point a cluster at it:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaCluster
metadata:
  name: my-cluster
  namespace: my-cluster-ns
spec:
  releaseRef: camunda-8-10
  # ... the rest of your cluster
```

A cluster that sets `spec.version` or `spec.connectors.version` itself takes the new version in these fields instead. The operator rolls the cluster, and `Ready` reads `Updating` until every process is healthy again:

```bash
kubectl get camundacluster my-cluster -n my-cluster-ns
```

```
NAME         READY   REASON    VERSION   AGE
my-cluster   True    Healthy   8.10.13   40d
```

A cluster that cannot move reports why on `Ready`, and keeps its workloads on 8.9. `UnsupportedVersion` names a storage server below the floor. `VersionSkipRefused` names brokers that run a minor below 8.9. [Version](../crds/camundacluster.md#version) gives the step for each reason.

From 8.10, a cluster can also resolve process secrets. See [Secrets](../crds/camundacluster.md#secrets).

## Upgrade Optimize

After its cluster runs 8.10, set `spec.version` of the `CamundaOptimize` to the version of the cluster:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaOptimize
metadata:
  name: my-cluster-optimize
  namespace: my-cluster-ns
spec:
  version: "8.10.13"
  # ... the rest of your Optimize
```

Until then, Optimize reports `VersionMismatch` and keeps running on 8.9. See [Versions](../crds/camundaoptimize.md#versions).

Optimize 8.10 reads two claims of a token to decide if the token belongs to a person or to an API client. The public API of Optimize answers `401` to a token that Optimize cannot classify as the token of a client. A management plane sets these claims in its `ManagementAuthConfig`. If you wrote the `ManagementAuthConfig` by hand, set `clientIdClaim`. See [Token claims](../crds/camundaoptimize.md#token-claims).

Optimize 8.9 keeps the reports, dashboards, and collections of a person under the `sub` claim of the token. Optimize 8.10 keeps them under the claim that `usernameClaim` of the `ManagementAuthConfig` names. In the `oidc` mode, the management plane copies that value from `spec.auth.oidc.usernameClaim` of the platform config. If the claim is not `sub`, each person loses access to the data that they own in Optimize 8.9. To keep that data, set the claim of Optimize back to `sub` in `extraEnv` of both workloads:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaOptimize
metadata:
  name: my-cluster-optimize
  namespace: my-cluster-ns
spec:
  version: "8.10.13"
  webapp:
    extraEnv:
      - name: CAMUNDA_SECURITY_AUTHENTICATION_OIDC_USERNAMECLAIM
        value: sub
  importer:
    extraEnv:
      - name: CAMUNDA_SECURITY_AUTHENTICATION_OIDC_USERNAMECLAIM
        value: sub
  # ... the rest of your Optimize
```

## Changed defaults

Camunda 8.10 changes these defaults. The operator does not set them back. Each row gives the variable that keeps the behavior of 8.9:

| Process | The change in 8.10 | To keep the behavior of 8.9 |
| --- | --- | --- |
| Brokers | RocksDB takes a fraction of the memory, by default 10%, not an amount for each partition. See [Data](https://docs.camunda.io/docs/reference/announcements-release-notes/8100/8100-announcements/#data). | `CAMUNDA_DATA_PRIMARYSTORAGE_ROCKSDB_MEMORYALLOCATIONSTRATEGY=PARTITION` |
| Brokers | The event of a completed job carries no variables. See [APIs and tools](https://docs.camunda.io/docs/reference/announcements-release-notes/8100/8100-announcements/#apis--tools). | `CAMUNDA_PROCESSING_ENGINE_JOB_INCLUDEVARIABLESINJOBCOMPLETEDEVENT=true` |
| Optimize | Optimize does not import the values of object variables. See [Object variables](https://docs.camunda.io/docs/self-managed/components/optimize/configuration/object-variables/). | `CAMUNDA_OPTIMIZE_ZEEBE_INCLUDE_OBJECT_VARIABLE=true` |

Set a variable of the brokers in `spec.zeebe.extraEnv` of the cluster:

```yaml
apiVersion: core.camunda.io/v1
kind: CamundaCluster
metadata:
  name: my-cluster
  namespace: my-cluster-ns
spec:
  zeebe:
    extraEnv:
      - name: CAMUNDA_DATA_PRIMARYSTORAGE_ROCKSDB_MEMORYALLOCATIONSTRATEGY
        value: PARTITION
  # ... the rest of your cluster
```

Set a variable of Optimize in `extraEnv` of the webapp and the importer, as in [Upgrade Optimize](#upgrade-optimize).

## Go back to 8.9

Camunda does not support a downgrade of a running cluster. See [Version compatibility checks](https://docs.camunda.io/docs/self-managed/components/orchestration-cluster/core-settings/concepts/version-compatibility/). To go back, restore the backups that you took on 8.9. Each cluster then holds the data of its backup, and the data that it wrote on 8.10 is gone:

1. On each cluster, remove `spec.secrets`, because the operator refuses it below Camunda 8.10.
2. Restore each cluster from its backup with a [LogicalRestoreSearch](../crds/logicalrestoresearch.md) or a [LogicalRestoreRDBMS](../crds/logicalrestorerdbms.md). The restore sets `spec.version` to the version of the backup, and it changes no other field. To give the versions back to a release of 8.9, see [The version after a logical restore](operations.md#the-version-after-a-logical-restore).
3. If the cluster runs connectors, set `spec.connectors.version` to the connectors version that the cluster ran on 8.9:

    ```yaml
    apiVersion: core.camunda.io/v1
    kind: CamundaCluster
    metadata:
      name: my-cluster
      namespace: my-cluster-ns
    spec:
      connectors:
        version: "8.9.22"
      # ... the rest of your cluster
    ```

4. Set `spec.version` of each `CamundaOptimize` to the version of its cluster. The backups that the operator takes do not hold the data of Optimize. So Optimize keeps the data that it has on 8.10.
5. Move the management plane back to 8.9, with the restore of its databases. The last part of [Move from Web Modeler to Hub](../crds/camundamanagementcluster.md#move-from-web-modeler-to-hub) gives the steps. After the restore, [confirm the downgrade](../crds/camundamanagementrelease.md#confirm-a-downgrade) before resuming the plane. Verify `status.versions` and `Ready` before you use it.

## Related

- [CamundaCluster: Version](../crds/camundacluster.md#version): the upgrade rules of a cluster.
- [CamundaOptimize](../crds/camundaoptimize.md): the versions and the token claims of Optimize.
- [CamundaManagementCluster: Hub](../crds/camundamanagementcluster.md#hub): Hub and the move from Web Modeler.
- [Backup](backup.md): take the backups that a move back needs.
