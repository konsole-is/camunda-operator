# Architecture

This page gives the rules that shape the API of the operator.
Read it to learn why a feature is its own resource. Read it also before you write a controller that extends the operator.

## One small core, many attachments

`CamundaCluster` describes the orchestration cluster and nothing else.
Every other capability is its own kind. A backup, for example, is a `LogicalBackupSearch` that names the cluster in `clusterRef`. The cluster does not know that the backup exists.

This is the core rule of the operator: **features attach to workloads. Workloads do not know about features.**

The rule has three consequences that you can rely on:

- You do not edit the cluster spec to attach a feature. There is no plugin to enable and no field to set.
- A failure in an attached feature does not stop the operator from managing the cluster.
- You can create, change, or delete an attached feature without an edit to the cluster spec.

## How a feature finds its workloads

The operator labels the objects in [Discovery labels](#discovery-labels) with their owner and their role.

A feature finds the workloads of a cluster through these labels, or it reads the cluster through `clusterRef`.
To call the cluster, a feature reads the status of the `CamundaCluster`. `status.management` holds the address of the management API. `status.gateway` holds the gRPC and REST addresses of the client APIs. Both are empty while the cluster is suspended.

### Discovery labels

The labels in this section are a stable promise. Extensions, the fleet manager, and your own selectors can rely on them. A change to one of these keys or values is a breaking change, and the release notes name it.

The tables list the objects and the values that the promise covers. Other objects carry some of these keys too, with other component values. The Jobs of a backup or a restore are an example. A component value that this page does not list is not part of the promise.

| Label | Value | Objects that carry it |
| --- | --- | --- |
| `camunda.io/cluster` | The name of the `CamundaCluster`. | The pods, workloads, Services, Secrets, ServiceMonitors, and broker volume claims of the cluster. The pods, Deployments, Services, and Secrets of a `CamundaOptimize`, with the name in its `clusterRef`. |
| `camunda.io/database-server` | The name of the `DatabaseServer`. | For a server of the class `cloudnative-pg`: the CloudNativePG `Cluster` resource, the PostgreSQL instance pods, their volume claims, and their Services. |
| `camunda.io/search-server` | The name of the `SearchServer`. | For a server of the class `eck`: the ECK `Elasticsearch` resource, the Elasticsearch pods, and their data volume claims. The Deployment, pods, and Service of the metrics exporter. |
| `camunda.io/database` | The name of the `Database`. | The Secrets and the `DatabaseConfig` that the `Database` publishes. A `Database` runs no pods. |
| `camunda.io/component` | The role of the object inside its owner. The next table lists the values. | Every object in the rows above. |

| Owner | Values of `camunda.io/component` |
| --- | --- |
| `CamundaCluster` | `zeebe`, `gateway`, `operate`, `tasklist`, `admin`, `connectors`. On its Secrets: `admin-secret`, `mirrored-secrets` |
| `CamundaOptimize` | `optimize-webapp`, `optimize-importer`. On its Secrets: `optimize-secrets` |
| `DatabaseServer` | `postgres` |
| `SearchServer` | For a server of the class `eck`: `elasticsearch`, `elasticsearch-exporter` |
| `Database` | `database` |

Select on the owner key, and add `camunda.io/component` to narrow the result to one role:

```bash
# The PostgreSQL instance pods of the DatabaseServer my-pg.
kubectl get pod -n my-cluster-ns -l camunda.io/database-server=my-pg

# The broker pods of a cluster, without its Optimize pods.
kubectl get pod -n my-cluster-ns -l camunda.io/cluster=my-cluster,camunda.io/component=zeebe
```

The Optimize pods carry the `camunda.io/cluster` label of their cluster. A selector on `camunda.io/cluster` alone returns them together with the pods of the cluster. Their `camunda.io/component` value tells them apart.

A web application in `embedded` mode has no pods of its own, so a selector on its component value finds no pods. It runs in the `gateway` pods, or in the `zeebe` pods when the gateway is embedded too.

A label value holds at most 63 characters. For a longer name, the value is the start of the name followed by a hash. Kubernetes rejects a selector with the full name of such a resource.

A label that you set in a `podLabels` field never replaces a discovery label. Not every pod and volume claim carries `app.kubernetes.io/managed-by`. Select them by the discovery labels.

The operator does not create the Elasticsearch and PostgreSQL pods itself. ECK creates each Elasticsearch pod from the pod template of the node set, and copies its labels onto the pod. The data volume claims get the labels of the volume claim template. CloudNativePG copies the `inheritedMetadata` of its `Cluster` onto the instance pods, the volume claims, and the Services. The operator puts the discovery labels into both templates, so these objects carry them.

The keys name the `SearchServer` or the `DatabaseServer`, not the `CamundaCluster` that uses it. To go from a cluster to its storage pods, find the storage resource that the cluster uses. Then select its pods by the key of that resource.

### Other labels on the reference pages

Other pages of these docs tell you to select on more `camunda.io/` labels. These labels are stable too, as each page describes them. A change to one of them is also a breaking change.

| Labels | Objects | Where you use them |
| --- | --- | --- |
| `camunda.io/management-cluster` | The Deployments and Services of a `CamundaManagementCluster` | [CamundaManagementCluster: What you get](crds/camundamanagementcluster.md#what-you-get) |
| `camunda.io/management-cluster`, `camunda.io/management-cluster-namespace` | A `ManagementAuthConfig` that a `CamundaManagementCluster` wrote | [ManagementAuthConfig](crds/managementauthconfig.md#who-wrote-this-contract) |
| `camunda.io/cluster`, `camunda.io/cluster-namespace`, and `camunda.io/component: web-modeler-cluster-user` | The user Secrets of Web Modeler and Hub | [CamundaManagementCluster: Deploy to a cluster](crds/camundamanagementcluster.md#deploy-to-a-cluster) |
| `camunda.io/storage-claim` | The pods that write to a backend | [CamundaCluster: Waiting for a handover](crds/camundacluster.md#waiting-for-a-handover) |
| `camunda.io/writer-uid`, `camunda.io/component: storage-writer`, and `app.kubernetes.io/managed-by` | The storage writer Leases | [CamundaCluster: A restore that is gone still holds the backend](crds/camundacluster.md#a-restore-that-is-gone-still-holds-the-backend) |
| `camunda.io/writer-uid`, `camunda.io/component: storage-reader`, and `app.kubernetes.io/managed-by` | The storage reader Leases | [DatabaseRestore: A backup or restore that is gone still blocks the database](crds/databaserestore.md#a-backup-or-restore-that-is-gone-still-blocks-the-database) |
| `camunda.io/backup-schedule`, `camunda.io/cluster` | The backups that a schedule creates. You can also put the schedule label on a backup that you create. | [BackupSchedule: The backups that a schedule creates](crds/backupschedule.md#the-backups-that-a-schedule-creates) |
| `camunda.io/logical-restore-search`, `camunda.io/logical-restore-rdbms`, or `camunda.io/point-in-time-restore`, with `camunda.io/cluster` and `camunda.io/component: restore` | The restore Jobs of the brokers | [Operations: Delete a restore](guides/operations.md#delete-a-restore) |
| `camunda.io/logical-backup-rdbms` and `camunda.io/cluster` | The `DatabaseBackup` of a `LogicalBackupRDBMS` | [DatabaseBackup: Owned by a LogicalBackupRDBMS](crds/databasebackup.md#owned-by-a-logicalbackuprdbms) |
| `camunda.io/logical-restore-rdbms` and `camunda.io/cluster` | The `DatabaseRestore` of a `LogicalRestoreRDBMS`. Its `pg_restore` Job carries `camunda.io/database-restore`. | [LogicalRestoreRDBMS: Secondary storage](crds/logicalrestorerdbms.md#secondary-storage) |
| `camunda.io/database-backup` with `camunda.io/component: dump` or `cleanup`, or `camunda.io/database-restore` with `camunda.io/component: pg-restore` | The Jobs of a `DatabaseBackup` and a `DatabaseRestore` | [DatabaseBackup](crds/databasebackup.md), [DatabaseRestore](crds/databaserestore.md) |

The operator also sets `camunda.io/` labels for its own use, for example `camunda.io/cluster-uid` and `camunda.io/optimize-uid`. A `camunda.io/` label that this page does not list is not part of the promise. It can change in a minor release.

## How a feature acts on a cluster

A feature that must stop a cluster, such as a restore, adds an annotation with the prefix `suspension-hold.camunda.io/` to the `CamundaCluster`. The value says why. The cluster stays suspended while it has at least one of these annotations, and its `Ready` condition reports `SuspensionHeld`. When the feature removes its annotation, the cluster starts again, unless `spec.suspend` is true. See [Suspension holds](crds/camundacluster.md#suspension-holds).

The annotation `camunda.io/keep-claim` on a backup or a restore means that its `DatabaseBackup` or `DatabaseRestore` can still run. While it is there, no other backup or restore of the cluster starts, also after the backup or restore ended. The operator sets and removes it, so do not change it by hand. If it stays after that Job is gone, delete the backup or restore that carries it.

## Contracts carry connection details

The kinds pass connection details to each other through contract kinds, never through direct references. The [CRD reference](crds/index.md#contracts) lists the contract kinds.

The resource that provides a backend writes the contract. The resource that uses the backend reads the contract by name.
A `SearchServer` writes a `SearchConfig`. A `Database` writes a `DatabaseConfig`. A `CamundaManagementCluster` writes a `ManagementAuthConfig`. A `CamundaCluster` reads the `SearchConfig` or the `DatabaseConfig` that `spec.storage` names, and does not know who wrote it.

You can also write a contract by hand, or let another tool write it. An Elasticsearch cluster that the operator does not manage, or a bucket that another tool provisions, looks the same to the consumer.

The group `providers.camunda.io` holds the kinds of a backend that runs through an operator that this operator does not install. Today these are `ECKSettings` and `CloudNativePGSettings`, the settings of the servers that run on ECK and on CloudNativePG. The backend publishes a contract of the core group `core.camunda.io`. A core kind never reads a kind of the providers group. It reads the contract. A core field that must point at an object of the providers group names the group, the kind, and the name of that object.

The operator validates every contract and reports the result on `Ready`. It checks that the referenced Secrets and resources exist. For a `DatabaseServerConfig` and a `SearchConfig`, it also connects to the server and reads its version. It provisions nothing from a contract.

[How the kinds relate](crds/index.md#how-the-kinds-relate) shows which kind writes and reads each contract.

## A class names who provides a server

A `DatabaseServer` does not say how it runs. It names a [DatabaseServerClass](crds/databaseserverclass.md), and the class names a controller in `spec.controller`. That controller provides the server. The operator brings the controller `camunda.io/cloudnative-pg` and creates its class `cloudnative-pg`. A plugin can bring a controller for another provider, for example a managed database of a cloud. A `SearchServer` names a [SearchServerClass](crds/searchserverclass.md) in the same way. The operator brings the controller `camunda.io/eck`, its class `eck`, and its settings kind `ECKSettings`.

No core controller of the operator serves a `DatabaseServer` or a `SearchServer`. The code of the controller `camunda.io/cloudnative-pg` is in `internal/controller/cloudnativepgserver`, `internal/controller/cloudnativepgclass`, and `pkg/components/cloudnativepg`. The code of `camunda.io/eck` is in `internal/controller/eckserver`, `internal/controller/eckclass`, and `pkg/components/eck`. The code that every class controller in this repository shares is in `pkg/serverclass`. It holds the class finalizer, the in-use check, the `Accepted` condition, and the creation of a shipped class.

The class follows three rules:

- The controller that a class names is the one writer of the status of that class and of each server of the class. A server of a class that no controller serves has no status.
- The settings of a controller are an object of its own kind, which the class names in `spec.parametersRef`. No core kind reads a settings object. Only the controller of the class reads it.
- A server publishes a `DatabaseServerConfig` or a `SearchConfig` like any other producer of a contract. Its consumers do not know which class provides it.

[Write a class controller](guides/writing-a-class-controller.md) describes the duties of a controller of a database class. [Write a search class controller](guides/writing-a-search-class-controller.md) describes what differs for a search class.

### What a second engine must add

The only search engine is `elasticsearch`. A second engine, such as OpenSearch, needs these parts:

- The value `opensearch` of the engine enum on the `SearchServer`, the `SearchConfig`, and the `CamundaRelease`.
- An entry in `pkg/searchengine` with the key set, the Optimize names, and the version floors.
- In the same entry, the exporter class with its retention fields, and the snapshot request without `feature_states`.
- A second form of credentials in the `SearchConfig`, for AWS request signing.
- A class with its controller and its own parameters kind, as [Write a search class controller](guides/writing-a-search-class-controller.md) describes.

## References and namespaces

A reference by name points into the namespace of the resource that holds it. A `CamundaCluster` in `my-cluster-ns` reads the contract of `spec.storage` and the `ObjectStorageConfig` of `backupStorageRef` in `my-cluster-ns`. A reference to a cluster-scoped kind carries a plain name. `CamundaPlatformConfig`, `ManagementAuthConfig`, `CamundaRelease`, `DatabaseServerClass`, `CloudNativePGSettings`, `SearchServerClass`, `ECKSettings`, and the two preset kinds are cluster-scoped.

The same rule holds for Secrets. A namespaced kind reads its Secrets from its own namespace, so its Secret references name a Secret and a key, and never a namespace. `CamundaPlatformConfig` and `ManagementAuthConfig` are cluster-scoped, so their Secret references also name a namespace. The operator copies those Secrets into each namespace that reads them. A preset names no namespace. A Secret reference on a preset resolves in the namespace of each cluster that inherits it.

A [CamundaManagementRelease](crds/camundamanagementrelease.md) holds the app versions of management planes and the initial major for new PostgreSQL servers. A `DatabaseServer` saves its choice before provisioning and reports the last confirmed major separately. The plane and server controllers resolve their own references and watch the release. A plane claim passes the selected name to both. The plane records the declared version on each workload and the last fully applied set in status.

The management plane is the one place where a resource reaches across namespaces. A `CamundaManagementCluster` selects `CamundaClusters` with `clusterSelector`, in the namespaces that `namespaceSelector` admits, and annotates the clusters that it serves. A `CamundaCluster` never references a management plane.

## Some settings are fixed at creation

A few fields cannot change after the resource exists. The API server rejects the change with the message of the rule:

| Field | Message |
| --- | --- |
| `spec.zeebe.storageClassName` of a `CamundaCluster` | `zeebe.storageClassName is immutable` |
| `spec.clusterRef` of a `CamundaOptimize` | `clusterRef is immutable: delete this CamundaOptimize and create a new one to attach it to another cluster` |
| `spec.class` of a `DatabaseServer` | `class is immutable` |
| `spec.identity.serviceAccountName` of a `DatabaseServer` | `identity.serviceAccountName is immutable` |
| `spec.storage.className` of a `DatabaseServer`, once set | `storage.className cannot change once set` |
| `spec.controller` of a `DatabaseServerClass` | `controller is immutable` |
| The whole spec of a logical backup, a logical restore, a `DatabaseBackup`, a `DatabaseRestore`, or a `PointInTimeRestore` | Starts with `spec is immutable`. To try again, create a new resource. |

## Status conventions

Every kind that the operator acts on reports conditions, and every one has an aggregate `Ready` condition. `status.observedGeneration` records the last generation that the operator processed. A `PluginRegistration` is different. The operator sets only its `Accepted` condition, and the plugin controller sets `Ready` and `status.observedGeneration`. A `DatabaseServerClass` reports only `Accepted`, and it has no `Ready` condition.

A kind that runs workloads also reports one condition per component, named `<Component>Ready`, for example `ZeebeReady`. `Ready` takes its reason and message from the component that needs attention. When every component is healthy, the reason is `Healthy`.

The reasons that you see most:

| Reason | Meaning |
| --- | --- |
| `Healthy` | Everything the resource needs is in place. |
| `Creating`, `Updating`, `Scaling` | The workloads roll out. |
| `Failing` | A workload does not reach the desired state. |
| `Degraded` | A workload is still not ready at the end of its grace period. It reports a partial state, for example some ready replicas or yellow Elasticsearch health. |
| `Down` | A workload is still not ready at the end of its grace period. It reports a critical state, for example no ready replica or red Elasticsearch health. |
| `Suspended` | `spec.suspend` is true. `Ready` is `True`, because the resource is in its desired state. |
| `SuspensionHeld` | A `CamundaCluster` carries a suspension hold. `Ready` is `False`, because another resource keeps the cluster stopped, not your spec. The message names each hold. |
| `Disabled` | The component is not part of the current topology. This is not an error. |
| `InvalidReference` | A referenced resource does not exist, or the merged configuration is invalid. The message names it. |
| `MissingSecret` | A referenced Secret or key does not exist. The message names it. |
| `ConnectionFailed` | An external system did not answer, or it refused the credentials. |
| `Error` | The operator hit an error. The message carries it. |

The page of each kind in the [CRD reference](crds/index.md) lists all its reasons and the step for each.

A workload gets a grace period to become ready. The grace period starts when the condition first reports a not-ready reason, such as `Creating` or `Blocked`, or when it changes from `True` to `False`. It starts again when the workload leaves `PrerequisiteNotMet`, `Disabled`, a suspension, or the `ClusterTaken` reason of a `DatabaseServer` or `SearchServer`. A change from `Creating` to `Updating` does not start it again. Until the grace period ends, the condition reports its progress or its wait: `Creating`, `Updating`, `Scaling`, `Failing`, or `Blocked`. After it ends, the condition reports `Degraded` or `Down` until the workload is ready again. By default, every grace period is 30 minutes. To change the values, see [Grace periods](installation.md#grace-periods).

The API server accepts a resource that names something you did not create yet, so you can create resources in any order. A resource waits with `InvalidReference` or `MissingSecret` until its references exist.

## How the operator writes

The operator applies the resources that it keeps in shape, such as the workloads, Services, and Secrets of a cluster, with Server-Side Apply. It owns only the fields that it sets. A field that you set by hand on such a resource stays until the operator sets that field. The Jobs of a backup or a restore are different: the operator creates each one once and does not update it.

The operator gives many objects a name that it derives from the resource, for example the ServiceAccount `my-cluster-camunda` or the Deployment `my-cluster-gateway`. When the resource no longer needs such an object, the operator deletes it only when the resource owns it. An object of that name that you created stays. When the resource needs an object of that name, the operator takes your object over, and from then on the resource owns it. An object that another resource controls is not taken over. A PodDisruptionBudget is an exception: the operator leaves yours unchanged and creates none, see [Use your own budget](guides/operations.md#use-your-own-budget).

## Claims

Claims sit above the core kinds. A [CamundaClusterClaim](crds/camundaclusterclaim.md) asks for a cluster under the policy of an [Environment](crds/environment.md). The operator turns it into one [PluginRequest](crds/pluginrequest.md) for each option that the claim selects, and into a `CamundaCluster` with the name of the claim. The plugins answer the requests, and their outputs fill fields of the `CamundaCluster`, such as `spec.storage`. The core kinds never read a claim, so a `CamundaCluster` that you write yourself works the same way. A [CamundaManagementClusterClaim](crds/camundamanagementclusterclaim.md) does the same for a management plane. Its requests give the databases and the URLs of the `CamundaManagementCluster`.

The fields that a claim writes have a field manager that starts with `CamundaClusterClaim/` or `CamundaManagementClusterClaim/`. A GitOps tool that writes the same field of a generated `CamundaCluster` reports a conflict with that manager. Set the field in `spec.cluster` or `spec.management` of the claim instead.

## Plugins

A plugin is a Helm chart that installs a plugin controller and one or more [PluginRegistrations](crds/pluginregistration.md). Each registration is an option of one or more [PluginSections](crds/pluginsection.md), for example "New S3 bucket" in the section `backup-storage`. The operator brings the core sections and seven [built-in registrations](crds/pluginregistration.md#built-in-registrations), and it serves the built-in registrations itself.

A claim selects at most one option in a section, or more than one in a section with `selection: Many`. For each option that it selects, the claim writes one [PluginRequest](crds/pluginrequest.md). The plugin controller of the registration answers the request with outputs in `status.outputs`. The claim fills fields of the `CamundaCluster` from these outputs, or of the `CamundaManagementCluster` for a management plane claim. It also gives the outputs of one section to the requests of other sections as inputs.

```mermaid
graph LR
    claim[CamundaClusterClaim] -->|one per option| req[PluginRequest]
    reg[PluginRegistration] -.->|option of| sec[PluginSection]
    req -.->|names| reg
    ctl[plugin controller] -->|outputs, status| req
    ctl -->|resources| res[bucket, role, Elasticsearch]
    ctl -->|Grant| grant[Grant]
    policy[admission policy] -.->|guards| grant
    claim -->|fields from outputs| cc[CamundaCluster]
```

Each object of the plugin kinds has its writers:

| Object | Written by | What you see |
| --- | --- | --- |
| `PluginSection` | The operator, for the core sections. A plugin chart, for a section that it brings. | The steps of the create flow of a claim. |
| `PluginRegistration` spec | The plugin controller, from its chart values. The operator, for the built-in registrations. | The options of each step. |
| `PluginRegistration` condition `Accepted` | The operator. | `False` when a section is missing, the operator version is outside the range, or two options of a section are `Default`. |
| `PluginRegistration` condition `Ready` | The plugin controller. The operator, for the built-in registrations. | The health of the plugin. The fleet manager offers the option only when `Accepted` and `Ready` are both `True`. |
| `PluginRequest` spec | The claim. | One request for each option that the claim selects. |
| `PluginRequest` status | The plugin controller of the registration. | The outputs, the health, and the resources of the request. |
| `Grant` spec | The plugin controller. | One permission that the cluster needs, for example access to its backup bucket. |
| `Grant` status | The identity extension of the cluster. | Whether the cloud identity of the cluster has the permission. |

One admission policy guards the grants. The operator installs it. The API server refuses a grant from a requester that does not have the verb `serve` on the registration of the grant. Thus a plugin cannot ask for permissions in the name of another plugin. See [Who can write a grant](crds/grant.md#who-can-write-a-grant).

The core kinds never read a plugin kind. A `CamundaCluster` that you write yourself needs no plugin.

## The fleet manager

The fleet manager is a web app that the chart installs when `fleetManager.enabled` is `true`, see [Install the fleet manager](fleet-manager/install.md). It runs in the release namespace under its own ServiceAccount. The ClusterRole of that ServiceAccount reads every kind of the operator. It also reads pods, Services, volume claims, and Secrets. The workloads of a resource carry the labels in [How a feature finds its workloads](#how-a-feature-finds-its-workloads). It can also write the claims, environments, presets, releases, platform configs, contracts, backups, restores, and namespaces. It cannot write a Secret, a `CamundaCluster`, or a `CamundaManagementCluster`.

People can sign in to the fleet manager through an OIDC provider, see [Sign-in and roles](fleet-manager/sign-in.md). The fleet manager then checks the role of the person, admin or cluster manager, on each request. The Kubernetes API sees only the ServiceAccount of the fleet manager, for each person. So the log of the fleet manager, and in Git mode the commit message, says who made a change. Without login, each person who reaches the fleet manager is an admin.

## The api module

To use the custom resources from Go, see [Use the API types from Go](go-api.md).

## Support policy

- **Camunda 8.9 and 8.10.** The operator runs Camunda 8.9 and 8.10. A `CamundaCluster`, `CamundaOptimize`, or `CamundaManagementCluster` on another minor reports `UnsupportedVersion`. The message contains `is not supported: the operator supports 8.9 and 8.10`.
- **Minor releases are the test matrix.** Each release of the operator is tested against the newest patch of each supported Camunda minor.
- **Elasticsearch through ECK, PostgreSQL through CloudNativePG.** A `SearchServer` of the class `eck` needs the ECK operator. A `DatabaseServer` of the class `cloudnative-pg` needs the CloudNativePG operator, and its point-in-time recovery also needs the Barman Cloud plugin and cert-manager. `Database` creates a logical database on any PostgreSQL server, whether a `DatabaseServer` runs it or you do. See [Installation](installation.md#requirements).
