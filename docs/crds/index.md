# CRD reference

The operator defines the custom resources below in the API groups `core.camunda.io/v1`, `providers.camunda.io/v1`, `plugins.camunda.io/v1alpha1`, and `fleet.camunda.io/v1alpha1`.
Each page opens with what the kind is and a minimal manifest. Then it covers one topic per section. It ends with the status conditions, the validation rules, and examples.

The [API reference](api-reference.md) lists every type and field of these API groups on one page, with its default and its validation. Each kind page links its entry there. The page is generated from the API types, so it matches the CRDs of the same release.

Some kinds need an operator that this operator does not install. `ElasticsearchCluster` and a `SearchServer` of the class `eck` need the ECK operator. A `DatabaseServer` of the class `cloudnative-pg` needs the CloudNativePG operator, and `spec.pitr` also needs the Barman Cloud plugin and cert-manager. `CamundaManagementCluster` with `spec.identityProvider.keycloak` needs the Keycloak Operator. Install what you use before the manager starts, or restart the manager after. See [Installation](../installation.md#requirements).

## Cluster

| Kind | Scope | What it is |
| --- | --- | --- |
| [CamundaCluster](camundacluster.md) | Namespaced | One orchestration cluster: Zeebe, gateway, web applications, connectors. |
| [CamundaPlatformConfig](camundaplatformconfig.md) | Cluster | Settings shared by all clusters: authentication, license, image repositories. |
| [CamundaClusterPreset](camundaclusterpreset.md) | Cluster | A baseline spec that clusters inherit. It has no status. Other kinds read it. |
| [CamundaRelease](camundarelease.md) | Cluster | One set of versions that a platform runs: Camunda, connectors, Elasticsearch, and PostgreSQL. It can pin images and add the environment that a version needs. It has no status. Other kinds read it. |

## Storage backends

| Kind | Scope | What it is |
| --- | --- | --- |
| [ElasticsearchCluster](elasticsearchcluster.md) | Namespaced | An Elasticsearch cluster run by ECK, published as a `SearchConfig`. |
| [ElasticsearchClusterPreset](elasticsearchclusterpreset.md) | Cluster | A baseline spec that Elasticsearch clusters inherit. It has no status. Other kinds read it. |
| [SearchServer](searchserver.md) | Namespaced | A search server of a class, published as a `SearchConfig`. It can register a snapshot repository for backups. |
| [SearchServerClass](searchserverclass.md) | Cluster | Names the controller that provides a search server, its settings, and the sizes it offers. The operator creates the class `eck`. |
| [ECKSettings](ecksettings.md) | Cluster | The settings of the search servers that run on ECK. It has no status. A class reads it. |
| [DatabaseServer](databaseserver.md) | Namespaced | A PostgreSQL server of a class, published as a `DatabaseServerConfig`. It can keep an archive for point-in-time recovery. |
| [DatabaseServerClass](databaseserverclass.md) | Cluster | Names the controller that provides a database server, its settings, and the sizes it offers. The operator creates the class `cloudnative-pg`. |
| [CloudNativePGSettings](cloudnativepgsettings.md) | Cluster | The settings of the servers that run on CloudNativePG. It has no status. A class reads it. |
| [Database](database.md) | Namespaced | A logical database and its users on an existing PostgreSQL server, published as a `DatabaseConfig`. |

`ElasticsearchCluster`, `ElasticsearchClusterPreset`, `ECKSettings`, and `CloudNativePGSettings` are in the group `providers.camunda.io/v1`. The other kinds of this section are in `core.camunda.io/v1`. The providers group holds the kinds of a backend that runs through an operator that this operator does not install. The backend publishes a [contract](#contracts) of the core group. For example, a `SearchServer` of the class `eck` runs Elasticsearch through ECK with the settings of an `ECKSettings`, and it publishes a `SearchConfig`.

## Contracts

A contract is a resource that carries connection details and credential references from the resource that provides a backend to the resources that use it. The operator validates it and reports `Ready`. It provisions nothing from it. You can write a contract by hand or let a resource above write it.

| Kind | Scope | What it carries |
| --- | --- | --- |
| [SearchConfig](searchconfig.md) | Namespaced | A search engine for the secondary storage of a cluster, and how to authenticate. |
| [ObjectStorageConfig](objectstorageconfig.md) | Namespaced | One bucket on S3, GCS, or Azure Blob, and how to authenticate. |
| [DatabaseServerConfig](databaseserverconfig.md) | Namespaced | A database server, its admin credentials, and its point-in-time-recovery capability. |
| [DatabaseConfig](databaseconfig.md) | Namespaced | One logical database and its credentials. |
| [ManagementAuthConfig](managementauthconfig.md) | Cluster | The OIDC configuration of Management Identity. A `CamundaManagementCluster` writes it, and `CamundaOptimize` reads it. |

## Management

| Kind | Scope | What it is |
| --- | --- | --- |
| [CamundaManagementCluster](camundamanagementcluster.md) | Namespaced | The management plane: Management Identity, its identity provider, and Hub, or Console and Web Modeler on Camunda 8.9. |

## Analytics

| Kind | Scope | What it is |
| --- | --- | --- |
| [CamundaOptimize](camundaoptimize.md) | Namespaced | Camunda Optimize for one cluster: the webapp, the importer, and the exporter settings they need. |

## Backup

| Kind | Scope | What it is |
| --- | --- | --- |
| [LogicalBackupElasticsearch](logicalbackupelasticsearch.md) | Namespaced | One backup of a cluster on Elasticsearch. |
| [LogicalBackupRDBMS](logicalbackuprdbms.md) | Namespaced | One backup of a cluster on a relational database. |
| [BackupSchedule](backupschedule.md) | Namespaced | Create logical backups of a cluster on a cron schedule and prune the ones it created. |
| [DatabaseBackup](databasebackup.md) | Namespaced | One dump of one logical database, with no cluster. |

## Restore

| Kind | Scope | What it is |
| --- | --- | --- |
| [LogicalRestoreElasticsearch](logicalrestoreelasticsearch.md) | Namespaced | Restore one Elasticsearch backup into one suspended cluster. |
| [LogicalRestoreRDBMS](logicalrestorerdbms.md) | Namespaced | Restore one relational logical backup into a suspended cluster. |
| [PointInTimeRestore](pointintimerestore.md) | Namespaced | Align the Zeebe primary storage of a PostgreSQL cluster with a database restored to a timestamp. |
| [DatabaseRestore](databaserestore.md) | Namespaced | Write one dump back into one logical database, with no cluster. |

## Plugins

These kinds are an alpha API in the group `plugins.camunda.io/v1alpha1`. Their fields can change in a later release.

| Kind | Scope | What it is |
| --- | --- | --- |
| [PluginSection](pluginsection.md) | Cluster | One section of the create flow in the fleet manager, for example "Backup storage". The operator writes the core sections. |
| [PluginRegistration](pluginregistration.md) | Cluster | One option that a plugin offers in one or more sections, with the permissions that the option asks for. The operator writes the built-in options. |
| [PluginRequest](pluginrequest.md) | Namespaced | A request to a plugin for the resources of one section. |
| [Grant](grant.md) | Namespaced | One permission that a plugin asks for, on behalf of a `PluginRequest`. |

## Fleet

The kinds below are an alpha API in the group `fleet.camunda.io/v1alpha1`. Their fields can change in a later release.

| Kind | Scope | What it is |
| --- | --- | --- |
| [Environment](environment.md) | Cluster | The policy for the claims in the namespaces whose label `fleet.camunda.io/environment` names it. |
| [CamundaClusterClaim](camundaclusterclaim.md) | Namespaced | A request for one Camunda cluster under the policy of the environment of its namespace. The operator creates the cluster and a `PluginRequest` for each option. |
| [CamundaManagementClusterClaim](camundamanagementclusterclaim.md) | Namespaced | A request for one management plane that serves the clusters of one or more environments. The operator creates the `CamundaManagementCluster` and a `PluginRequest` for each option. |

## How the kinds relate

Each diagram below shows one concern: which kind needs which other kind.
Solid arrows mean "creates". Dotted arrows mean "references", and the label names the field under `spec` that holds the reference.
If one label stands for more than one field, a table under the diagram lists the fields.
A kind that appears in more than one diagram, such as `CamundaCluster` or `DatabaseConfig`, links those diagrams.

### Cluster inputs

A `CamundaCluster` reads its preset, its release, the platform settings, its secondary storage, and its buckets.

```mermaid
graph LR
    CC[CamundaCluster]
    CCP[CamundaClusterPreset]
    CR[CamundaRelease]
    PFC[CamundaPlatformConfig]
    SC[SearchConfig]
    DBC[DatabaseConfig]
    OSC[ObjectStorageConfig]

    CC -.->|presetRef| CCP
    CC -.->|releaseRef| CR
    CC -.->|platformConfigRef| PFC
    CC -.->|storage.search| SC
    CC -.->|storage.database| DBC
    CC -.->|"backupStorageRef, documentStorageRef"| OSC
```

A cluster names one of `SearchConfig` and `DatabaseConfig` in `spec.storage`. You can write either contract by hand. A `SearchServer` or an `ElasticsearchCluster` creates a `SearchConfig`, and a `Database` creates a `DatabaseConfig`, as the next diagrams show.

### Search server

A `SearchServer` creates the `SearchConfig` that a `CamundaCluster` names in `spec.storage.search`. The controller that its class names provides the server.

```mermaid
graph LR
    SS[SearchServer]
    CLS[SearchServerClass]
    SET[ECKSettings]
    CR[CamundaRelease]
    OSC[ObjectStorageConfig]
    SC[SearchConfig]

    SS -.->|class| CLS
    CLS -.->|parametersRef| SET
    SS -.->|releaseRef| CR
    SS -.->|backupStorage.objectStorageRef| OSC
    SS -->|creates| SC
```

### Elasticsearch storage

An `ElasticsearchCluster` creates the `SearchConfig` that a `CamundaCluster` names in `spec.storage.search`.

```mermaid
graph LR
    ESC[ElasticsearchCluster]
    ESCP[ElasticsearchClusterPreset]
    CR[CamundaRelease]
    OSC[ObjectStorageConfig]
    SC[SearchConfig]

    ESC -.->|presetRef| ESCP
    ESC -.->|releaseRef| CR
    ESC -.->|snapshotStorageRef| OSC
    ESC -->|creates| SC
```

### PostgreSQL server

A `DatabaseServer` creates the `DatabaseServerConfig` that each `Database` on the server reads. The controller that its class names provides the server.

```mermaid
graph LR
    DBS[DatabaseServer]
    CLS[DatabaseServerClass]
    SET[CloudNativePGSettings]
    CR[CamundaRelease]
    OSC[ObjectStorageConfig]
    DBSC[DatabaseServerConfig]

    DBS -.->|class| CLS
    CLS -.->|parametersRef| SET
    DBS -.->|releaseRef| CR
    DBS -.->|backupStorage.objectStorageRef| OSC
    DBS -->|creates| DBSC
```

### PostgreSQL databases

A `Database` creates the `DatabaseConfig` of one logical database. A `CamundaCluster` names that `DatabaseConfig` in `spec.storage.database`.

```mermaid
graph LR
    DB[Database]
    DBSC[DatabaseServerConfig]
    DBC[DatabaseConfig]

    DB -.->|serverRef| DBSC
    DB -->|creates| DBC
    DBC -.->|serverRef| DBSC
```

### Backups

Each backup references the `CamundaCluster` that it backs up. A `BackupSchedule` creates the backup kind that matches the secondary storage of the cluster.

```mermaid
graph LR
    BS[BackupSchedule]
    LBE[LogicalBackupElasticsearch]
    LBR[LogicalBackupRDBMS]
    CC[CamundaCluster]

    BS -->|creates| LBE
    BS -->|creates| LBR
    BS -.->|clusterRef| CC
    LBE -.->|clusterRef| CC
    LBR -.->|clusterRef| CC
```

A `DatabaseBackup` backs up one database and references no cluster.

```mermaid
graph LR
    DB[DatabaseBackup]
    DBC[DatabaseConfig]
    OSC[ObjectStorageConfig]

    DB -.->|databaseConfigRef| DBC
    DB -.->|storageRef| OSC
```

### Restores

A logical restore reads one backup and restores it into a target `CamundaCluster`. A `PointInTimeRestore` references only the cluster.

```mermaid
graph LR
    LRE[LogicalRestoreElasticsearch]
    PITR[PointInTimeRestore]
    LRR[LogicalRestoreRDBMS]
    LBE[LogicalBackupElasticsearch]
    CC[CamundaCluster]
    LBR[LogicalBackupRDBMS]

    LRE -.->|backupRef| LBE
    LRE -.->|targetClusterRef| CC
    PITR -.->|clusterRef| CC
    LRR -.->|targetClusterRef| CC
    LRR -.->|backupRef| LBR
```

A `DatabaseRestore` writes one dump into one database and references no cluster.

```mermaid
graph LR
    DR[DatabaseRestore]
    DB[DatabaseBackup]
    DBC[DatabaseConfig]
    OSC[ObjectStorageConfig]

    DR -.->|databaseConfigRef| DBC
    DR -.->|source.backupRef| DB
    DR -.->|source.object.storageRef| OSC
```

### Management plane

A `CamundaManagementCluster` creates a `ManagementAuthConfig` for Optimize. It serves the clusters that match its `clusterSelector`.

```mermaid
graph LR
    MC[CamundaManagementCluster]
    PFC[CamundaPlatformConfig]
    DBC[DatabaseConfig]
    MAC[ManagementAuthConfig]
    CC[CamundaCluster]

    MC -.->|platformConfigRef| PFC
    MC -.->|databaseConfigRef| DBC
    MC -->|creates| MAC
    MC -.->|clusterSelector| CC
```

The management plane reads one `DatabaseConfig` for each database that it runs:

| Field | Database |
| --- | --- |
| `spec.identity.databaseConfigRef` | Management Identity |
| `spec.identityProvider.keycloak.databaseConfigRef` | Keycloak, when the operator runs it |
| `spec.webModeler.databaseConfigRef` | Web Modeler, when `spec.webModeler` is set |
| `spec.hub.databaseConfigRef` | Hub, when `spec.hub` is set |

### Optimize

A `CamundaOptimize` serves one `CamundaCluster`. It reads the `ManagementAuthConfig` that a `CamundaManagementCluster` creates.

```mermaid
graph LR
    OPT[CamundaOptimize]
    MAC[ManagementAuthConfig]
    CC[CamundaCluster]

    OPT -.->|managementAuthRef| MAC
    OPT -.->|clusterRef| CC
```
