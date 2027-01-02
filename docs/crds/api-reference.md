# API Reference

## Packages
- [core.camunda.io/v1](#corecamundaiov1)
- [fleet.camunda.io/v1alpha1](#fleetcamundaiov1alpha1)
- [plugins.camunda.io/v1alpha1](#pluginscamundaiov1alpha1)
- [providers.camunda.io/v1](#providerscamundaiov1)


## core.camunda.io/v1

Package v1 contains API Schema definitions for the core v1 API group.

### Resource Types
- [BackupSchedule](#backupschedule)
- [CamundaCluster](#camundacluster)
- [CamundaClusterPreset](#camundaclusterpreset)
- [CamundaManagementCluster](#camundamanagementcluster)
- [CamundaManagementRelease](#camundamanagementrelease)
- [CamundaOptimize](#camundaoptimize)
- [CamundaPlatformConfig](#camundaplatformconfig)
- [CamundaRelease](#camundarelease)
- [Database](#database)
- [DatabaseBackup](#databasebackup)
- [DatabaseConfig](#databaseconfig)
- [DatabaseRestore](#databaserestore)
- [DatabaseServer](#databaseserver)
- [DatabaseServerClass](#databaseserverclass)
- [DatabaseServerConfig](#databaseserverconfig)
- [LogicalBackupRDBMS](#logicalbackuprdbms)
- [LogicalBackupSearch](#logicalbackupsearch)
- [LogicalRestoreRDBMS](#logicalrestorerdbms)
- [LogicalRestoreSearch](#logicalrestoresearch)
- [ManagementAuthConfig](#managementauthconfig)
- [ObjectStorageConfig](#objectstorageconfig)
- [PointInTimeRestore](#pointintimerestore)
- [SearchConfig](#searchconfig)
- [SearchServer](#searchserver)
- [SearchServerClass](#searchserverclass)



#### AWSSecretStoreSpec



AWSSecretStoreSpec is a store in AWS Secrets Manager.



_Appears in:_
- [SecretStoreSpec](#secretstorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `region` _string_ | Region is the AWS region of the secrets. When it is not set, Camunda<br />takes the region from the AWS_REGION variable of the pod or from the<br />instance metadata of the node. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `pathPrefix` _string_ | PathPrefix is put in front of each secret name to form the AWS secret<br />ID, with no separator added. For example, the prefix camunda/ and the<br />secret db-password read the AWS secret camunda/db-password. |  | Optional: \{\} <br /> |
| `containerSecretId` _string_ | ContainerSecretID names one AWS secret whose value is a flat JSON<br />object. Each key of the object is one secret. PathPrefix applies to<br />this ID too. It cannot be set together with batch.enabled. |  | Pattern: `\S` <br />Optional: \{\} <br /> |
| `batch` _[SecretStoreBatchSpec](#secretstorebatchspec)_ | Batch reads several secrets in one call to AWS. The IAM role then<br />also needs the action secretsmanager:BatchGetSecretValue. |  | Optional: \{\} <br /> |


#### AdminMappingRule



AdminMappingRule gives the admin role to every token in which the claim
ClaimName holds the value ClaimValue.



_Appears in:_
- [ClusterAdminSpec](#clusteradminspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `id` _string_ | ID names the rule inside the cluster. The Admin web application lists it<br />under Mapping Rules. |  | MaxLength: 256 <br />MinLength: 1 <br /> |
| `claimName` _string_ | ClaimName is the name of a claim, or a JSONPath expression that points<br />at a claim. |  | MinLength: 1 <br /> |
| `claimValue` _string_ | ClaimValue is the value that the claim must hold for the rule to match. |  | MinLength: 1 <br /> |


#### AdminPasswordStatus



AdminPasswordStatus is the state of the admin credential of a basic-auth
cluster.



_Appears in:_
- [CamundaClusterStatus](#camundaclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `rotation` _string_ | Rotation is the last admin password rotation that the operator<br />applied. It is the value of spec.auth.basic.passwordRotation, after the<br />preset merge, that produced the password in the admin Secret. A<br />rotation is in progress while that value is not empty and differs from<br />this one. A cleared value does not stop a rotation that has started.<br />That rotation completes, and this field then records the value that<br />started it. A cluster that gets the value from its preset shows none in<br />its own spec. |  | Optional: \{\} <br /> |


#### AttachedClusterStatus



AttachedClusterStatus is one CamundaCluster that clusterSelector matched.



_Appears in:_
- [CamundaManagementClusterStatus](#camundamanagementclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the CamundaCluster. |  |  |
| `namespace` _string_ | Namespace is the namespace of the CamundaCluster. |  |  |
| `attached` _boolean_ | Attached shows whether the management plane serves this cluster.<br />Console and Hub list the cluster, and Web Modeler and Hub deploy to it,<br />only while this is true. |  |  |
| `reason` _string_ | Reason names what the management plane found on this cluster. It has<br />one of six values. Five values tell why the cluster is not attached.<br />ClaimedElsewhere means that another management plane holds the<br />cluster. NotReady means that the cluster publishes no gateway endpoints,<br />or that it changed while the operator claimed it. InvalidReference<br />means that the operator cannot read the platform config of the cluster.<br />It also means that the OIDC issuer of the cluster differs from the<br />issuer of the management plane. WriteFailed means that the API server refused the<br />write of the Console ping settings. UnsupportedVersion means that the<br />cluster runs a newer Camunda minor than the Management Identity of the<br />management plane. The sixth value, BasicAuthUserFailed, is on an<br />attached row. The management plane serves the cluster, but the user<br />that Web Modeler or Hub deploys with is missing on it. |  | Optional: \{\} <br /> |
| `message` _string_ | Message explains the reason in one sentence. |  | Optional: \{\} <br /> |


#### AttachedOptimizeStatus



AttachedOptimizeStatus is one CamundaOptimize whose login callback this
management plane registers.



_Appears in:_
- [CamundaManagementClusterStatus](#camundamanagementclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the CamundaOptimize. |  |  |
| `namespace` _string_ | Namespace is the namespace of the CamundaOptimize. |  |  |
| `externalUrl` _string_ | ExternalURL is spec.externalUrl of that CamundaOptimize. The registered<br />callback is this URL with the login path of Optimize. |  |  |


#### AuthenticationMethod

_Underlying type:_ _string_

AuthenticationMethod selects how users and clients authenticate against an
orchestration cluster.

_Validation:_
- Enum: [basic oidc]

_Appears in:_
- [PlatformAuthSpec](#platformauthspec)

| Field | Description |
| --- | --- |
| `basic` | AuthenticationMethodBasic selects username and password authentication<br />against users that the orchestration cluster stores itself.<br /> |
| `oidc` | AuthenticationMethodOIDC selects an external OIDC identity provider.<br /> |


#### AzureBlobCredentials



AzureBlobCredentials holds the static key of an Azure storage account.



_Appears in:_
- [AzureBlobStorageAuth](#azureblobstorageauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretRef` _[LocalSecretKeyRef](#localsecretkeyref)_ | SecretRef names the Secret key that holds the storage account key. |  |  |


#### AzureBlobStorage



AzureBlobStorage describes an Azure Blob Storage container.



_Appears in:_
- [ObjectStorageConfigSpec](#objectstorageconfigspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `accountName` _string_ | AccountName is the storage account that holds the container. |  | MinLength: 1 <br /> |
| `container` _string_ | Container is the blob container that consumers write to. |  | MinLength: 1 <br /> |
| `basePath` _string_ | BasePath is the blob prefix under which consumers write objects,<br />without leading or trailing slashes. Empty means the container root. |  | Pattern: `^[^/]+(/[^/]+)*$` <br />Optional: \{\} <br /> |
| `endpoint` _string_ | Endpoint is the URL of the blob service. Empty means the public Azure<br />endpoint of the account. Set it for Azurite and sovereign clouds. |  | Optional: \{\} <br /> |
| `auth` _[AzureBlobStorageAuth](#azureblobstorageauth)_ | Auth selects how consumers authenticate. An absent block means<br />workload identity through the ServiceAccount. | \{ type:workloadIdentity \} | Optional: \{\} <br /> |


#### AzureBlobStorageAuth



AzureBlobStorageAuth selects how consumers authenticate against an Azure
Blob container.



_Appears in:_
- [AzureBlobStorage](#azureblobstorage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ObjectStorageAuthType](#objectstorageauthtype)_ | Type is the authentication choice. Defaults to workloadIdentity. | workloadIdentity | Enum: [workloadIdentity credentials] <br />Optional: \{\} <br /> |
| `workloadIdentity` _[AzureBlobWorkloadIdentity](#azureblobworkloadidentity)_ | WorkloadIdentity names the trusted principal. It is valid only with<br />type workloadIdentity. With an empty or absent block, the operator adds<br />no annotation to the ServiceAccount. The operator still adds the<br />azure.workload.identity/use label to the pods. |  | Optional: \{\} <br /> |
| `credentials` _[AzureBlobCredentials](#azureblobcredentials)_ | Credentials is a static storage account key. Required with type<br />credentials. Forbidden with other types. |  | Optional: \{\} <br /> |


#### AzureBlobWorkloadIdentity



AzureBlobWorkloadIdentity names the Azure principal that the container
trusts. With an empty block, the operator adds no annotation to the
ServiceAccount of the consumer. The operator still adds the
azure.workload.identity/use label to the pods of the consumer.



_Appears in:_
- [AzureBlobStorageAuth](#azureblobstorageauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientId` _string_ | ClientID is the managed identity that consumers use. When set, the<br />operator puts it in the azure.workload.identity/client-id annotation<br />of a ServiceAccount that it creates for the consumer. On an existing<br />ServiceAccount, add the annotation yourself. |  | Optional: \{\} <br /> |


#### BackupCredentialsSpec



BackupCredentialsSpec configures the backup credentials Secret. The
operator creates it unless it is disabled.



_Appears in:_
- [DatabaseSpec](#databasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `disabled` _boolean_ | Disabled stops the operator from creating the backup user and Secret.<br />Defaults to false. |  | Optional: \{\} <br /> |
| `secretName` _string_ | SecretName is the name of the credentials Secret. The default comes<br />from the CR name, as the field that uses this type states. |  | Optional: \{\} <br /> |


#### BackupDumpSpec



BackupDumpSpec is the dump configuration of the cluster. It holds the pod
settings that a backup can also set for one run, and the image that runs
the dump. Only the cluster sets the image. The Job runs under the
ServiceAccount of the cluster, with the cloud identity and the database
credentials of the cluster. Thus the cluster owner chooses the program
that the Job runs, never the person who creates a LogicalBackupRDBMS. A
LogicalBackupRDBMS replaces all the pod settings and always uses the image
of the cluster.



_Appears in:_
- [ClusterBackupSpec](#clusterbackupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the dump pod. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the dump pod.<br />In the spec.dump of a LogicalBackupRDBMS, every name that starts with<br />PG or UPLOAD_ is reserved, and the API server refuses it. A PG* name is<br />connection policy, because libpq reads PGHOSTADDR, PGSERVICE,<br />PGOPTIONS, and more. UPLOAD_* is the upload contract. The variables of<br />a backup reach only the dump container, never the upload container.<br />Cloud SDKs read endpoint, proxy, and configuration variables from the<br />environment, and the author of a backup must not change where the dump<br />goes.<br />In the spec.backup.dump of the cluster, no name is reserved, and the<br />variables reach every container. The cluster owner sets the connection<br />policy, PGSSLMODE included. The same holds for the spec.pod of a<br />DatabaseBackup and of a DatabaseRestore.<br />Unlike the extraEnv of a workload, this list is atomic. One field<br />manager owns the whole list, because no extension adds entries to a<br />dump pod. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources of the dump pod. In the<br />spec.dump of a LogicalBackupRDBMS, every source needs a prefix that<br />cannot make a PG* or UPLOAD_* name. The writer of the referenced object<br />chooses its keys. As with ExtraEnv, the sources of a<br />backup reach only the dump container. The block of the cluster and the<br />spec.pod of a DatabaseBackup or a DatabaseRestore need no prefix, and<br />their sources reach every container. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the dump pod. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the dump pod. A service mesh<br />sidecar keeps running after the dump finishes, and the Job does not<br />complete. Set the injection annotation of the mesh to false here. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the dump pod. When set,<br />it replaces the block of a preset, with no merge. |  | Optional: \{\} <br /> |
| `scratchVolume` _[ScratchVolumeSpec](#scratchvolumespec)_ | ScratchVolume is where the pod writes the dump before the upload. When<br />set, it replaces the block of a preset, with no merge. The dump pod<br />runs with fsGroup 999, the postgres group. Thus pg_dump can write to a<br />volume that a storage class gives with the root owner. |  | Optional: \{\} <br /> |
| `activeDeadlineSeconds` _integer_ | ActiveDeadlineSeconds is the number of seconds that the dump Job can<br />run before it fails, counted from its start. When the dump block that<br />applies does not set it, the Job gets 86400 (24 hours). In the block of<br />the cluster, an unset value takes the value of the preset. The<br />spec.dump of a LogicalBackupRDBMS replaces the block of the cluster, so<br />an unset value there gives 86400, not the value of the cluster. An unset<br />value in the spec.pod of a DatabaseBackup or a DatabaseRestore also<br />gives 86400.<br />The default is large, so that a very large dump can complete. The Job<br />always has a deadline. A pod that cannot start uses no retry, so<br />without a deadline a broken Job stays active for the life of the<br />backup. A lower value fails a stuck dump sooner. A higher value gives a<br />long dump the time that it needs. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `postgresImage` _string_ | PostgresImage is the full image reference of the dump container. It<br />replaces the default postgres:&lt;major&gt; of the upstream registry. Set it<br />in an air-gapped installation, where the default image is not<br />available. |  | Optional: \{\} <br /> |


#### BackupPart



BackupPart is the observed state of one part of the backup set: the
web-application indices, the exported record indices, or the Zeebe
partitions.



_Appears in:_
- [LogicalBackupSearchStatus](#logicalbackupsearchstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `state` _[BackupPartState](#backuppartstate)_ | State is the state of this part. |  | Enum: [Pending InProgress Completed Failed] <br />Optional: \{\} <br /> |
| `failureReason` _string_ | FailureReason is set when State is Failed. |  | Optional: \{\} <br /> |


#### BackupPartState

_Underlying type:_ _string_

BackupPartState is the state of one part of the backup set.

_Validation:_
- Enum: [Pending InProgress Completed Failed]

_Appears in:_
- [BackupPart](#backuppart)

| Field | Description |
| --- | --- |
| `Pending` |  |
| `InProgress` |  |
| `Completed` |  |
| `Failed` |  |


#### BackupSchedule



BackupSchedule creates logical backups of one CamundaCluster on a cron
schedule, and deletes old backups that have its label. At each trigger, the
operator creates the backup kind for the storage type of the cluster. The
backup has the name &lt;schedule&gt;-&lt;unix-timestamp&gt; and the labels
camunda.io/cluster and camunda.io/backup-schedule. If a name is too long
for a resource name or a label value, the operator shortens it. Then it
adds a hash of the full name, so two long names stay different.

The backups have no owner reference to the schedule, so a deletion of the
schedule never deletes its backups. The schedule skips a trigger while a
reference does not resolve, and the Ready condition shows the reason. It
also skips a trigger while the cluster is suspended or cannot start a
backup yet. It skips a trigger too while a backup of this schedule is not
in a final phase. It records an event for these three skips, and no event
for a reference that does not resolve.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `BackupSchedule` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[BackupScheduleSpec](#backupschedulespec)_ | spec defines the desired state of BackupSchedule |  | Required: \{\} <br /> |
| `status` _[BackupScheduleStatus](#backupschedulestatus)_ | status defines the observed state of BackupSchedule |  | Optional: \{\} <br /> |


#### BackupScheduleSpec



BackupScheduleSpec is the backup policy of one cluster: when the schedule
creates a backup, and how many backups it keeps.



_Appears in:_
- [BackupSchedule](#backupschedule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clusterRef` _[ClusterRef](#clusterref)_ | ClusterRef references the CamundaCluster to back up. At each trigger,<br />the operator creates the backup kind for the storage type of the<br />cluster: LogicalBackupSearch or LogicalBackupRDBMS. |  | Required: \{\} <br /> |
| `schedule` _string_ | Schedule is when the backups run: a five-field cron expression<br />(minute, hour, day of month, month, day of week), evaluated in UTC. |  | Pattern: `^\s*([0-9A-Za-z*?,/-]+\s+)\{4\}[0-9A-Za-z*?,/-]+\s*$` <br />Required: \{\} <br /> |
| `retained` _[RetainedBackups](#retainedbackups)_ | Retained limits how many backups of this schedule stay. The schedule<br />counts and deletes the backups in its namespace whose<br />camunda.io/backup-schedule label names this schedule. A backup that you<br />create with that label counts too, and the schedule can delete it. The<br />schedule never deletes a backup that is not in a final phase. | \{  \} | Optional: \{\} <br /> |


#### BackupScheduleStatus



BackupScheduleStatus is the observed state of the schedule.



_Appears in:_
- [BackupSchedule](#backupschedule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `lastScheduleTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | LastScheduleTime is the last trigger that the schedule used, also when<br />it skipped the trigger. The schedule never tries a skipped trigger<br />again. |  | Optional: \{\} <br /> |
| `lastBackupName` _string_ | LastBackupName is the backup that the schedule created most recently. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state. The Ready condition has the<br />reason Healthy when the references and the cron expression are valid,<br />and InvalidReference when one of them is not. |  | Optional: \{\} <br /> |


#### BasicAuthSpec



BasicAuthSpec configures the admin credential of a basic-auth cluster.



_Appears in:_
- [ClusterAuthSpec](#clusterauthspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `adminEmail` _string_ | AdminEmail is the email address of the admin user that the operator<br />seeds. The orchestration cluster stores it on that user, and the Admin<br />web application shows it. Set the address of the person or the team<br />that owns the cluster.<br />When empty, the operator uses admin@example.com. RFC 2606 reserves this<br />domain for documentation, so the default is not the address of a real<br />person.<br />The operator applies a changed value to the running cluster. The<br />cluster validates the address and refuses a domain without a dot. When<br />the cluster refuses an address, AdminSecretReady shows its answer. |  | MaxLength: 253 <br />Pattern: `^$\|^[^@[:space:]]+@[^@[:space:]]+\.[^@[:space:]]+$` <br />Optional: \{\} <br /> |
| `passwordRotation` _string_ | PasswordRotation requests one rotation of the admin password. Set it<br />to a value that differs from the applied one, for example a date. The<br />operator generates a new password and sets it on the admin user of the<br />running cluster. Then it publishes the password in the admin Secret.<br />The connectors Deployment restarts with the new password. An empty<br />value never rotates. A suspended cluster rotates after it resumes.<br />status.adminPassword.rotation shows the applied value. A preset can set<br />this field. Then every cluster that references the preset rotates, and<br />each of these clusters reports its own status. |  | MaxLength: 253 <br />Optional: \{\} <br /> |




#### CPUAndMemory



CPUAndMemory is an amount of CPU and of memory, as Kubernetes quantities.



_Appears in:_
- [ServerResources](#serverresources)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cpu` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#quantity-resource-api)_ | CPU is an amount of CPU, for example 500m or 2. |  | Optional: \{\} <br /> |
| `memory` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#quantity-resource-api)_ | Memory is an amount of memory, for example 2Gi. |  | Optional: \{\} <br /> |


#### CamundaCluster



CamundaCluster describes one Camunda orchestration cluster: the Zeebe
brokers, the gateway, the web applications, and, when enabled, the
connectors runtime. The operator creates the StatefulSets, Deployments,
and Services of the cluster and keeps them in the declared state.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `CamundaCluster` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CamundaClusterSpec](#camundaclusterspec)_ | spec defines the desired state of CamundaCluster |  | Required: \{\} <br /> |
| `status` _[CamundaClusterStatus](#camundaclusterstatus)_ | status defines the observed state of CamundaCluster |  | Optional: \{\} <br /> |


#### CamundaClusterPreset



CamundaClusterPreset is a cluster-scoped baseline configuration for
CamundaCluster resources. It has no controller, creates nothing, and
reports no status. A CamundaCluster reads it through its presetRef and
merges its own fields over it, with the rules of the preset doc.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `CamundaClusterPreset` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CamundaClusterPresetSpec](#camundaclusterpresetspec)_ | spec defines the desired state of CamundaClusterPreset |  | Required: \{\} <br /> |


#### CamundaClusterPresetSpec



CamundaClusterPresetSpec defines the desired state of CamundaClusterPreset.



_Appears in:_
- [CamundaClusterPreset](#camundaclusterpreset)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cluster` _[CamundaClusterSpec](#camundaclusterspec)_ | Cluster is the configuration baseline that the clusters that reference<br />the preset get. It uses the CamundaCluster spec type. A preset must not<br />set the references of one cluster: platformConfigRef, presetRef,<br />releaseRef, storage, backupStorageRef, and documentStorageRef. It<br />must also not set externalUrl, serviceAccount, secrets,<br />connectors.serviceAccount.name, monitoring, suspend, or pause.<br />It must also not set the fields that belong to a CamundaRelease:<br />version and connectors.version. An explicit zero value, such as an<br />empty presetRef or suspend: false, counts as unset. Templated YAML<br />often renders unset fields in this way. The CamundaCluster doc gives<br />the details of each field. The CamundaClusterPreset doc gives the merge<br />rules. |  | Required: \{\} <br /> |


#### CamundaClusterSpec



CamundaClusterSpec defines the desired state of CamundaCluster.

A CamundaClusterPreset uses the same type as its baseline. For this
reason, the schema marks storage and platformConfigRef as optional, and
the CamundaCluster requires them. A preset refuses the fields that belong
to one cluster only.



_Appears in:_
- [CamundaCluster](#camundacluster)
- [CamundaClusterClaimSpec](#camundaclusterclaimspec)
- [CamundaClusterPresetSpec](#camundaclusterpresetspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `platformConfigRef` _string_ | PlatformConfigRef names the cluster-scoped CamundaPlatformConfig that<br />provides auth, license, and image repositories. Required on a<br />CamundaCluster, forbidden in a preset. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |
| `presetRef` _string_ | PresetRef names a cluster-scoped CamundaClusterPreset used as the<br />configuration baseline. The preset doc lists the merge rules. |  | Optional: \{\} <br /> |
| `releaseRef` _string_ | ReleaseRef names a cluster-scoped CamundaRelease that provides the<br />versions, the pinned images, and the environment of a version. It<br />merges over the preset and under this spec. Forbidden in a preset. |  | Optional: \{\} <br /> |
| `version` _string_ | Version is the Camunda version to deploy, as a full semantic version.<br />Required unless the resolved release provides it. Forbidden in a<br />preset. The operator refuses a version whose minor it does not support,<br />with Ready reason UnsupportedVersion, also when the version comes from<br />the release. The operator also refuses a version below the<br />version that the brokers run, with Ready reason VersionDowngradeRefused.<br />The annotation camunda.io/allow-version-downgrade on the CamundaCluster,<br />set to that version, permits it.<br />The operator also refuses a version more than one minor above the<br />version that the brokers run, in the same major, with Ready reason<br />VersionSkipRefused. No annotation permits that move. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `externalUrl` _string_ | ExternalURL is the external base URL of the cluster. The operator uses<br />it for OIDC redirect URLs and web application links. It creates no<br />Ingress. |  | Optional: \{\} <br /> |
| `serviceAccount` _[ServiceAccountSpec](#serviceaccountspec)_ | ServiceAccount configures the ServiceAccount of every workload except<br />the connectors, which connectors.serviceAccount configures. The<br />workloads get access to the buckets of backupStorageRef and<br />documentStorageRef through this identity. When the operator creates<br />the account, it adds the identity annotation of each bucket that names<br />one. When the annotations carry azure.workload.identity/client-id, the<br />pods of these workloads, the backup Jobs included, get the label<br />azure.workload.identity/use: "true". When name is unset, the account<br />is &lt;name&gt;-camunda. The pods need no account while neither the cluster<br />nor its preset sets this block and no referenced bucket uses workload<br />identity. The operator then deletes the account only when the cluster<br />owns it, because the operator created it or took it over. An account<br />of that name that you created stays. |  | Optional: \{\} <br /> |
| `secrets` _[SecretsSpec](#secretsspec)_ | Secrets configures the store that the cluster resolves process secrets<br />from: Kubernetes Secrets, AWS Secrets Manager, or GCP Secret Manager.<br />Every workload except the connectors reads the store. The AWS and GCP<br />stores authenticate through the workload identity of serviceAccount.<br />Needs Camunda 8.10 or later: on an older version, Ready is False with<br />reason UnsupportedVersion. Forbidden in a preset. |  | Optional: \{\} <br /> |
| `auth` _[ClusterAuthSpec](#clusterauthspec)_ | Auth holds the credentials of this cluster and the identities that get<br />its admin role. Under OIDC, it holds the client credentials and the<br />administrators. Under basic authentication, it holds the admin<br />credential that the operator owns. |  | Optional: \{\} <br /> |
| `zeebe` _[ZeebeSpec](#zeebespec)_ | Zeebe configures the brokers. |  | Optional: \{\} <br /> |
| `gateway` _[GatewaySpec](#gatewayspec)_ | Gateway configures the gateway. |  | Optional: \{\} <br /> |
| `operate` _[WebAppSpec](#webappspec)_ | Operate configures the Operate web application. |  | Optional: \{\} <br /> |
| `tasklist` _[WebAppSpec](#webappspec)_ | Tasklist configures the Tasklist web application. |  | Optional: \{\} <br /> |
| `admin` _[WebAppSpec](#webappspec)_ | Admin configures the Admin web application (Orchestration Cluster<br />Identity before Camunda 8.9). Its Spring profile is admin. |  | Optional: \{\} <br /> |
| `connectors` _[ConnectorsSpec](#connectorsspec)_ | Connectors configures the connectors runtime. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of every workload. A<br />per-component entry wins over an entry here with the same name.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />A CamundaManagementCluster that runs Console and serves this cluster<br />owns the four CAMUNDA_CONSOLE_PING_ entries. It replaces what you set<br />under these names. If your entry under one of these names has<br />valueFrom, the management cluster removes it. One entry cannot hold a<br />value and a reference together.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of<br />every workload. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of every workload pod. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of every workload pod. The keys<br />camunda.io/config-hash and camunda.io/service-account-hash belong to the<br />operator. A value for them here, or in the podAnnotations of a process,<br />does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of every workload that does<br />not set its own. When set, it replaces the scheduling block of a preset,<br />with no merge. |  | Optional: \{\} <br /> |
| `storage` _[ClusterStorage](#clusterstorage)_ | Storage names the storage contract of this cluster: a DatabaseConfig<br />or a SearchConfig, in the namespace of this cluster. Required on a<br />CamundaCluster, forbidden in a preset. One backend serves one<br />CamundaCluster. Two contracts that name one address are one backend. If<br />another cluster already holds the backend, the operator suspends this<br />cluster with Ready reason StorageAlreadyAttached. The suspension stays<br />until the other cluster moves to another backend or is deleted. |  | Optional: \{\} <br /> |
| `indexReplicas` _integer_ | IndexReplicas is the replica count of each index that the cluster<br />creates in an Elasticsearch secondary storage. When it is not set, the<br />nodeCount of the storage contract gives the count: 0 on one node, 1 on<br />two or more nodes. Without a nodeCount, Camunda keeps its own default.<br />When indexReplicas is not set and the extraEnv of a process sets a<br />legacy replica key, that process keeps the value of the key.<br />The cluster applies the count to its existing indices when it starts.<br />If the nodes cannot place the count, the operator keeps it and records<br />an IndexReplicasExceedNodes Warning event on the CamundaCluster. A<br />relational secondary<br />storage ignores this field. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `backupStorageRef` _string_ | BackupStorageRef names an ObjectStorageConfig, in the namespace of<br />this cluster, for backups. |  | Optional: \{\} <br /> |
| `documentStorageRef` _string_ | DocumentStorageRef names an ObjectStorageConfig, in the namespace of<br />this cluster, for document storage. |  | Optional: \{\} <br /> |
| `backup` _[ClusterBackupSpec](#clusterbackupspec)_ | Backup configures the backups of this cluster. It sets the schedule and<br />the retention of the primary-storage backups that Zeebe takes, and the<br />pod of the database dump Job. A preset can set this block, but not<br />backupStorageRef. The block applies only to a cluster with relational<br />secondary storage. Only such a cluster has continuous and scheduled<br />primary-storage backups and the dump Job. |  | Optional: \{\} <br /> |
| `monitoring` _[ClusterMonitoringSpec](#clustermonitoringspec)_ | Monitoring configures the monitoring integrations. |  | Optional: \{\} <br /> |
| `suspend` _boolean_ | Suspend scales every workload to zero and keeps the data. Defaults to<br />false. An annotation with the prefix suspension-hold.camunda.io/ on the<br />CamundaCluster also suspends it, whatever this field says. |  | Optional: \{\} <br /> |
| `pause` _boolean_ | Pause stops the reconciliation of this cluster: the operator changes no<br />workload and writes no status. It records a Paused event instead. Other<br />resources that use the cluster, such as a BackupSchedule or a restore,<br />still act on it. When you delete a paused cluster, the operator still<br />releases its storage backends. Defaults to false. |  | Optional: \{\} <br /> |


#### CamundaClusterStatus



CamundaClusterStatus is the observed state of a CamundaCluster.



_Appears in:_
- [CamundaCluster](#camundacluster)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `volumes` _[VolumeStatus](#volumestatus) array_ | Volumes lists the bound broker PersistentVolumeClaims and the capacity<br />that each one reports, sorted by name. |  | Optional: \{\} <br /> |
| `management` _[ManagementBinding](#managementbinding)_ | Management is the published address of the management API of this<br />cluster. Extensions read it and do not derive the Service name, the<br />port, and the authentication themselves. It is unset while the cluster<br />is suspended, so a consumer does not use an old endpoint. |  | Optional: \{\} <br /> |
| `gateway` _[GatewayBinding](#gatewaybinding)_ | Gateway is the published address of the client APIs of this cluster.<br />Extensions read it and do not derive the Service name and the ports<br />themselves. It is unset while the cluster is suspended, so a consumer<br />does not use an old endpoint. |  | Optional: \{\} <br /> |
| `endpoints` _[Endpoint](#endpoint) array_ | Endpoints lists the routes of this cluster, sorted by name: each path<br />on the external URL, with the Service and the port that serve it. An<br />access extension reads it and does not derive a Service from the mode<br />fields. The longest matching path prefix wins, and default takes every<br />path that no other entry names. The entries stay while the cluster is<br />suspended, because the Services stay. |  | Optional: \{\} <br /> |
| `adminPassword` _[AdminPasswordStatus](#adminpasswordstatus)_ | AdminPassword is the state of the admin credential of a basic-auth<br />cluster. It is unset under OIDC. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the ServiceAccount that the pods of this cluster<br />run under, except the connectors. It is empty when they run under the<br />default account of the namespace. An extension that runs a pod for<br />this cluster reads it and does not derive the name itself. |  | Optional: \{\} <br /> |
| `connectorsServiceAccountName` _string_ | ConnectorsServiceAccountName is the ServiceAccount that the connectors<br />pods run under. It is empty when neither the cluster nor its preset<br />sets connectors.serviceAccount, and when connectors are not enabled. |  | Optional: \{\} <br /> |
| `connectorsVersion` _string_ | ConnectorsVersion is the version of the connectors that the operator<br />deployed last, for example 8.9.7. It is empty when connectors are not<br />enabled, and before the first deployment. A failed check or a refused<br />change keeps the value, so it tells the version that runs and not the<br />one that spec.connectors.version asks for. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state. Ready holds the reason of a<br />failed pre-check, or it follows the conditions of the components that<br />the cluster needs. The per-process conditions (ZeebeReady, GatewayReady,<br />OperateReady, TasklistReady, AdminReady, ConnectorsReady) and<br />DisruptionBudgetsReady also appear here. |  | Optional: \{\} <br /> |


#### CamundaManagementCluster



CamundaManagementCluster describes one Camunda management plane: Management
Identity, an identity provider, and, when set, Console and Web Modeler or
Hub. The operator creates its Deployments and Services. It writes the
ManagementAuthConfig that Optimize reads. It attaches the management plane
to the orchestration clusters that clusterSelector matches.

The creation of a CamundaManagementCluster is a task for a platform
administrator. The selector reaches CamundaClusters in every namespace,
and the operator adds annotations to the clusters that it matches.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `CamundaManagementCluster` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CamundaManagementClusterSpec](#camundamanagementclusterspec)_ | spec defines the desired state of CamundaManagementCluster |  | Required: \{\} <br /> |
| `status` _[CamundaManagementClusterStatus](#camundamanagementclusterstatus)_ | status defines the observed state of CamundaManagementCluster |  | Optional: \{\} <br /> |


#### CamundaManagementClusterSpec



CamundaManagementClusterSpec describes one management plane: Management
Identity, its identity provider, and, when set, Console and Web Modeler on
Camunda 8.9 or Hub on Camunda 8.10.



_Appears in:_
- [CamundaManagementCluster](#camundamanagementcluster)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `releaseRef` _string_ | ReleaseRef names a CamundaManagementRelease. Each inline version takes precedence.<br />Without a release, set every enabled version on this plane. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `platformConfigRef` _string_ | PlatformConfigRef names the cluster-scoped CamundaPlatformConfig that<br />holds the license and the image settings. In the oidc mode, it also<br />holds the identity provider and every client of the management plane. |  | MinLength: 1 <br /> |
| `suspend` _boolean_ | Suspend scales every workload of this management cluster to zero. The<br />ManagementAuthConfig, the claims on the orchestration clusters, and the<br />Console ping settings stay. Thus nothing else must change while the<br />management plane is down. |  | Optional: \{\} <br /> |
| `clusterSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#labelselector-v1-meta)_ | ClusterSelector selects the CamundaClusters that Console and Web<br />Modeler, or Hub, serve, in every namespace that namespaceSelector<br />permits. An unset selector selects no cluster. An empty selector (\{\})<br />selects every cluster. |  | Optional: \{\} <br /> |
| `namespaceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#labelselector-v1-meta)_ | NamespaceSelector limits clusterSelector to the namespaces whose labels<br />match. It selects on the labels of the Namespace objects, as the<br />namespaceSelector of an admission webhook does. An unset or empty (\{\})<br />selector permits every namespace. |  | Optional: \{\} <br /> |
| `managementAuthConfigName` _string_ | ManagementAuthConfigName is the name of the cluster-scoped<br />ManagementAuthConfig that this management cluster writes. A<br />CamundaOptimize reads it through its managementAuthRef. Empty means the<br />name of this resource. |  | Optional: \{\} <br /> |
| `serviceAccount` _[ServiceAccountSpec](#serviceaccountspec)_ | ServiceAccount configures the ServiceAccount of every workload of this<br />management plane, except a component that sets a serviceAccount block of<br />its own. A PluginRequest of the plane targets this account, so the<br />access that a plugin grants goes to these workloads. When name is unset,<br />the account is &lt;name&gt;-management. No two accounts of one management<br />plane can have the same name, or Ready reports InvalidReference. The<br />name default needs create false. |  | Optional: \{\} <br /> |
| `identityProvider` _[IdentityProviderSpec](#identityproviderspec)_ | IdentityProvider selects where users authenticate. Exactly one of<br />keycloak, externalKeycloak, or oidc is set. |  |  |
| `identity` _[IdentitySpec](#identityspec)_ | Identity configures Management Identity. Console, Web Modeler, Hub, and<br />Optimize authenticate through it, so the operator always deploys it.<br />Identity 8.10 serves Hub and refuses Console and Web Modeler. Identity<br />8.9 serves Console and Web Modeler and refuses Hub. |  |  |
| `console` _[ConsoleSpec](#consolespec)_ | Console configures Console. While it is unset, the operator does not<br />deploy Console. |  | Optional: \{\} <br /> |
| `webModeler` _[WebModelerSpec](#webmodelerspec)_ | WebModeler configures Web Modeler. While it is unset, the operator does<br />not deploy Web Modeler. |  | Optional: \{\} <br /> |
| `hub` _[HubSpec](#hubspec)_ | Hub configures Camunda Hub, which replaces Console and Web Modeler in<br />Camunda 8.10. While it is unset, the operator does not deploy Hub. It<br />excludes console and webModeler, and it needs an identity version of<br />8.10 or later. |  | Optional: \{\} <br /> |


#### CamundaManagementClusterStatus



CamundaManagementClusterStatus is the observed state of a
CamundaManagementCluster.



_Appears in:_
- [CamundaManagementCluster](#camundamanagementcluster)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `versions` _[ManagementVersions](#managementversions)_ | Versions holds the last set of versions that the operator applied to the plane. |  | Optional: \{\} <br /> |
| `downgrade` _[ManagementDowngradeStatus](#managementdowngradestatus)_ | Downgrade records the last confirmation and any move still in progress. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `managementAuthConfig` _string_ | ManagementAuthConfig is the name of the ManagementAuthConfig that this<br />management cluster writes. A CamundaOptimize reads it through its<br />managementAuthRef. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the ServiceAccount that the workloads of this<br />management plane run under, except a component that sets a<br />serviceAccount block of its own. A PluginRequest of the plane targets<br />it. An extension that runs a pod for this plane reads it and does not<br />derive the name itself. |  | Optional: \{\} <br /> |
| `endpoints` _[Endpoint](#endpoint) array_ | Endpoints lists the routes of this management plane, sorted by name.<br />Each entry is a path on an external URL, with the Service and the port<br />that serve it. An access extension reads it and does not derive a<br />Service from the mode fields. The path of an entry is the path of the<br />external URL of its app, or / for a URL without a path. The entry<br />belongs to the host of that URL. keycloak is present in the keycloak<br />mode, and console while spec.console is set. web-modeler and<br />web-modeler-websockets are present while spec.webModeler is set, and<br />hub and hub-websockets while spec.hub is set. The longest matching path<br />prefix wins. The entries stay while the management plane<br />is suspended, because the Services stay. |  | Optional: \{\} <br /> |
| `clusters` _[AttachedClusterStatus](#attachedclusterstatus) array_ | Clusters lists every CamundaCluster that clusterSelector matched, and<br />shows whether the management plane serves it. |  | Optional: \{\} <br /> |
| `optimize` _[AttachedOptimizeStatus](#attachedoptimizestatus) array_ | Optimize lists every CamundaOptimize that names the ManagementAuthConfig<br />of this management cluster and sets spec.externalUrl, sorted by<br />namespace and name. The management plane registers the login callback<br />of each one on the Optimize client of the realm.<br />The list is empty in the oidc mode. In that mode, the identity provider<br />of the platform config holds the callback URLs. |  | Optional: \{\} <br /> |
| `callbackRealm` _[KeycloakRealmTarget](#keycloakrealmtarget)_ | CallbackRealm is the Keycloak realm that this management plane last<br />gave to Management Identity, in the externalKeycloak mode. Identity<br />registers the login callbacks of Optimize in this realm when it starts.<br />Thus the field appears with the realm, not with the first registration.<br />A value does not mean that the callbacks are still in the realm. When<br />the spec names another realm or the oidc mode, the operator first<br />removes the callbacks from this realm. The field stays until no<br />configuration of the old realm can write them back. That is the case<br />when no Management Identity pod of the old realm can run, and no<br />Deployment or ReplicaSet of it can start one. The field then disappears<br />or moves to the new realm. This change shows that the move is complete.<br />The field is absent after a move into the keycloak or the oidc mode.<br />It is also absent while no login callback of this operator is<br />registered anywhere and nothing can write one back. The operator runs the<br />Keycloak of the keycloak mode, and deletes it with the management plane<br />or when the plane leaves that mode. Thus the field never names the<br />realm of that Keycloak. During a move into either mode, the field still<br />names the realm that the plane leaves.<br />A Keycloak that is permanently gone never answers. To release its realm<br />with the callbacks in it, set the annotation<br />camunda.io/forget-callback-realm. Use the value that the<br />OptimizeCallbacksReady message names. |  | Optional: \{\} <br /> |
| `hub` _[HubStatus](#hubstatus)_ | Hub records the move of this management plane from Web Modeler to Hub.<br />It is absent while the plane ran neither of them. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state. Ready holds the reason of a<br />failed pre-check, or StepFailed for a failed step. When the write of<br />the ManagementAuthConfig is the first failed step, Ready holds<br />WriteFailed instead. In the oidc mode it holds ImmutableAfterStart when<br />spec.identity.admin changed after Management Identity first started.<br />Otherwise it follows DisruptionBudgetsReady and the conditions of the<br />deployed components. When all of them are True, a failed<br />OptimizeCallbacksReady makes Ready False with its reason. The<br />per-component conditions (KeycloakReady, IdentityReady, ConsoleReady,<br />WebModelerReady, HubReady, ManagementAuthReady, SecretsReady,<br />MirroredSecretsReady, ServiceAccountsReady), DisruptionBudgetsReady, and<br />OptimizeCallbacksReady also appear here. |  | Optional: \{\} <br /> |


#### CamundaManagementRelease



CamundaManagementRelease supplies a tested set of versions to any number of management planes.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `CamundaManagementRelease` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CamundaManagementReleaseSpec](#camundamanagementreleasespec)_ | spec defines the desired state of CamundaManagementRelease |  | Required: \{\} <br /> |


#### CamundaManagementReleaseSpec



CamundaManagementReleaseSpec gives the versions and environment of a
management plane. Only the apps that the plane selects run.



_Appears in:_
- [CamundaManagementRelease](#camundamanagementrelease)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `identity` _[ManagementAppRelease](#managementapprelease)_ | Identity sets the Management Identity version. Its minor determines which web apps the plane can run. |  |  |
| `keycloak` _[ManagementKeycloakRelease](#managementkeycloakrelease)_ | Keycloak applies only to Keycloak that the operator runs. Install the matching Keycloak Operator. |  | Optional: \{\} <br /> |
| `console` _[ManagementAppRelease](#managementapprelease)_ | Console supplies Console on 8.9. |  | Optional: \{\} <br /> |
| `webModeler` _[ManagementWebRelease](#managementwebrelease)_ | WebModeler supplies Web Modeler on 8.9. |  | Optional: \{\} <br /> |
| `hub` _[ManagementWebRelease](#managementwebrelease)_ | Hub supplies Camunda Hub on 8.10. |  | Optional: \{\} <br /> |
| `databaseServer` _[ManagementDatabaseRelease](#managementdatabaserelease)_ | DatabaseServer supplies the default PostgreSQL major for new built-in servers. External databases ignore it. |  | Optional: \{\} <br /> |
| `images` _[ManagementReleaseImages](#managementreleaseimages)_ | Images pins a full image by tag or digest. An inline version that differs from this release skips its pin. |  | Optional: \{\} <br /> |


#### CamundaOptimize



CamundaOptimize describes one Camunda Optimize instance attached to one
CamundaCluster. The operator creates a webapp Deployment, an importer
Deployment, and their Services. It also enables the Elasticsearch exporter
of the referenced cluster, so Optimize has data to import.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `CamundaOptimize` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CamundaOptimizeSpec](#camundaoptimizespec)_ | spec defines the desired state of CamundaOptimize |  | Required: \{\} <br /> |
| `status` _[CamundaOptimizeStatus](#camundaoptimizestatus)_ | status defines the observed state of CamundaOptimize |  | Optional: \{\} <br /> |


#### CamundaOptimizeSpec



CamundaOptimizeSpec is the desired state of one Optimize instance. It
attaches to one CamundaCluster and reads the data of that cluster from
Elasticsearch.

The spec has no platformConfigRef. The image repository and the license come
from the CamundaPlatformConfig of the referenced cluster, so Optimize and
the cluster cannot have different values.



_Appears in:_
- [CamundaOptimize](#camundaoptimize)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the Optimize version to deploy, as a full semantic version.<br />Camunda releases Optimize with the minor and the patch of the<br />orchestration cluster, so set it to the effective version of the<br />referenced cluster. If the major or the minor differs, Ready reports<br />VersionMismatch. |  | Pattern: `^\d+\.\d+\.\d+$` <br /> |
| `managementAuthRef` _string_ | ManagementAuthRef names the cluster-scoped ManagementAuthConfig that<br />provides the Management Identity OIDC configuration. Optimize<br />authenticates against Management Identity, not against the built-in<br />auth of the orchestration cluster. |  | MinLength: 1 <br /> |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach this Optimize. With a path,<br />such as https://camunda.example.com/optimize, Optimize serves under that<br />path, and status.endpoints routes that path. Without a path, Optimize<br />serves at the root of the host.<br />In the two Keycloak modes, the management plane of managementAuthRef<br />registers &lt;externalUrl&gt;/api/authentication/callback on the optimize<br />client of the realm. Thus a person who signs in here comes back here.<br />Without a URL, the plane registers no callback, and Keycloak refuses<br />the return. The exception is a callback that somebody added to the<br />realm manually.<br />In the oidc mode, the operator registers no callback. The identity<br />provider of the platform config holds the callback URLs, so add<br />&lt;externalUrl&gt;/api/authentication/callback there. |  | Optional: \{\} <br /> |
| `clusterRef` _[ClusterRef](#clusterref)_ | ClusterRef names the CamundaCluster that this Optimize instance reads.<br />The secondary storage of that cluster must be Elasticsearch. No other<br />CamundaOptimize can be attached to it.<br />The reference is immutable. A change to another cluster changes the pod<br />selectors of the Deployments, and Kubernetes does not permit that.<br />Also, the old cluster keeps the exporter settings of this Optimize. |  |  |
| `webapp` _[WorkloadSpec](#workloadspec)_ | Webapp configures the Deployment that serves the Optimize user<br />interface. It runs with data import off. |  | Optional: \{\} <br /> |
| `importer` _[WorkloadSpec](#workloadspec)_ | Importer configures the Deployment that imports the exported cluster<br />data into the Optimize indices. Optimize supports one active importer,<br />so replicas must be 0 or 1. With 0, the import stops, for example<br />during a restore or an index rewrite. The webapp continues to serve the<br />data that it already imported. |  | Optional: \{\} <br /> |
| `indexReplicas` _integer_ | IndexReplicas is the replica count of each Optimize index, and of each<br />zeebe-record index that the exporter of the cluster writes for this<br />Optimize. When it is not set, the nodeCount of the storage contract of<br />the cluster gives the count. The count is 0 on one node, and 1 on two or<br />more nodes.<br />Without a nodeCount, Optimize and the exporter keep their own defaults.<br />Optimize applies the count to its existing indices when it starts. The<br />exporter applies it to the next zeebe-record indices that it creates.<br />If the nodes cannot place the count, the operator keeps it and records<br />an IndexReplicasExceedNodes Warning event on the CamundaOptimize. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `monitoring` _[OptimizeMonitoringSpec](#optimizemonitoringspec)_ | Monitoring configures the monitoring integrations. |  | Optional: \{\} <br /> |


#### CamundaOptimizeStatus



CamundaOptimizeStatus is the observed state of a CamundaOptimize.



_Appears in:_
- [CamundaOptimize](#camundaoptimize)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state. Ready holds the reason of a<br />failed pre-check. Otherwise it follows the conditions of the two<br />workloads, DisruptionBudgetsReady, and MirroredSecretsReady when the<br />Optimize references a Secret in another namespace. The per-workload<br />conditions (WebappReady, ImporterReady), DisruptionBudgetsReady, and<br />MirroredSecretsReady also appear here. |  | Optional: \{\} <br /> |
| `suspendedBy` _[OptimizeSuspension](#optimizesuspension)_ | SuspendedBy tells why the Optimize workloads are at zero with the<br />referenced cluster. It is empty while they follow their spec. It stays<br />set while a failed check keeps them at zero after the cluster resumed. |  | Enum: [Cluster StorageClaim] <br />Optional: \{\} <br /> |
| `endpoints` _[Endpoint](#endpoint) array_ | Endpoints lists the routes of this Optimize: one entry, optimize, with<br />the webapp Service and its HTTP port. Its path prefix is the path of<br />spec.externalUrl without a trailing slash, or / when that path is empty.<br />An access extension reads it and does not derive the Service name. The entry<br />stays while the workloads are at zero with the cluster, because the<br />Service stays. It is empty before the first render. It is also empty<br />while another CamundaOptimize holds the cluster or the cluster is gone,<br />because the operator then deletes the webapp Service. |  | Optional: \{\} <br /> |
| `version` _string_ | Version is the Optimize version that the operator deployed last, for<br />example 8.9.30. A failed check or a refused change keeps the value, so<br />it tells the version that runs and not the one that spec.version asks<br />for. It is empty before the first deployment, while another<br />CamundaOptimize holds the cluster, and while the cluster is gone. |  | Optional: \{\} <br /> |
| `externalUrl` _string_ | ExternalURL is the spec.externalUrl that the operator deployed last,<br />under the same rules as version. |  | Optional: \{\} <br /> |
| `managementAuthRef` _string_ | ManagementAuthRef is the spec.managementAuthRef that the operator<br />deployed last, under the same rules as version. Hub links this<br />Optimize only while both this field and spec.managementAuthRef name<br />the ManagementAuthConfig of its management plane. |  | Optional: \{\} <br /> |


#### CamundaPlatformConfig



CamundaPlatformConfig is the cluster-scoped CRD that holds the platform
settings of an environment: the identity provider, the license, and the
image repositories. Every orchestration cluster that references it uses
these settings.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `CamundaPlatformConfig` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CamundaPlatformConfigSpec](#camundaplatformconfigspec)_ | spec defines the desired state of CamundaPlatformConfig |  | Required: \{\} <br /> |
| `status` _[CamundaPlatformConfigStatus](#camundaplatformconfigstatus)_ | status defines the observed state of CamundaPlatformConfig |  | Optional: \{\} <br /> |


#### CamundaPlatformConfigSpec



CamundaPlatformConfigSpec holds the settings that are the same for all
orchestration clusters of an environment.



_Appears in:_
- [CamundaPlatformConfig](#camundaplatformconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `auth` _[PlatformAuthSpec](#platformauthspec)_ | Auth holds the authentication settings of the orchestration clusters.<br />Unset means basic authentication. |  | Optional: \{\} <br /> |
| `licenseSecretRef` _[SecretKeyRef](#secretkeyref)_ | LicenseSecretRef names the Secret key that holds the Camunda license<br />key. Without it, clusters run in unlicensed non-production mode. |  | Optional: \{\} <br /> |
| `images` _[ImagesSpec](#imagesspec)_ | Images changes the default repositories, for example to a mirror.<br />Use a registry and repository without a tag. A registry with a port<br />needs a path, as in registry:5000/camunda/optimize. The component<br />version supplies the tag. A matching image pin on a cluster or<br />management release replaces the full reference. |  | Optional: \{\} <br /> |


#### CamundaPlatformConfigStatus



CamundaPlatformConfigStatus is the observed validation state of the
platform config.



_Appears in:_
- [CamundaPlatformConfig](#camundaplatformconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current validation state. The Ready condition<br />has the reasons Healthy or MissingSecret. |  | Optional: \{\} <br /> |


#### CamundaRelease



CamundaRelease is a cluster-scoped description of what a platform runs: the
versions, the pinned images, and the environment that a version needs. It
has no controller, creates nothing, and reports no status. A
CamundaCluster, a SearchServer, and a DatabaseServer each read it through
their releaseRef. A CamundaCluster merges it over its preset and under its
own spec. A SearchServer takes its default version from the release.
A DatabaseServer uses the default only to select its initial major.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `CamundaRelease` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CamundaReleaseSpec](#camundareleasespec)_ | spec defines the desired state of CamundaRelease |  | Required: \{\} <br /> |


#### CamundaReleaseSpec



CamundaReleaseSpec holds what a platform runs: the version of the
orchestration cluster, and the versions of its storage. It also holds the
image references that replace the images of these versions, and the
environment that a version needs.



_Appears in:_
- [CamundaRelease](#camundarelease)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the Camunda version of the orchestration cluster processes,<br />as a full semantic version. A cluster that references the release<br />refuses an effective version whose minor the operator does not support.<br />Its own spec.version wins over this value. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Required: \{\} <br /> |
| `connectors` _[ReleaseConnectorsSpec](#releaseconnectorsspec)_ | Connectors holds the version and the environment of the connectors<br />runtime. |  | Optional: \{\} <br /> |
| `searchServer` _[ReleaseSearchServerSpec](#releasesearchserverspec)_ | SearchServer holds the versions of the search servers of this release,<br />one for each search engine. A SearchServer takes the version of its<br />engine through its releaseRef. |  | Optional: \{\} <br /> |
| `databaseServer` _[ReleaseDatabaseServerSpec](#releasedatabaseserverspec)_ | DatabaseServer supplies the default PostgreSQL major for new servers that name this release. |  | Optional: \{\} <br /> |
| `images` _[ReleaseImagesSpec](#releaseimagesspec)_ | Images replaces the image reference of a process. The operator uses an<br />entry as it is, with its tag or digest. It changes only the image that<br />the operator pulls. The operator still uses the version above for the<br />version rules, the downgrade rule, and the environment that it<br />computes. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of every workload. The entries<br />merge by name over the preset entries and under the cluster entries. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of<br />every workload. They follow the preset sources and precede the cluster<br />sources. |  | Optional: \{\} <br /> |
| `zeebe` _[ReleaseEnvSpec](#releaseenvspec)_ | Zeebe holds the environment of the brokers. |  | Optional: \{\} <br /> |
| `gateway` _[ReleaseEnvSpec](#releaseenvspec)_ | Gateway holds the environment of the gateway. |  | Optional: \{\} <br /> |
| `operate` _[ReleaseEnvSpec](#releaseenvspec)_ | Operate holds the environment of Operate. |  | Optional: \{\} <br /> |
| `tasklist` _[ReleaseEnvSpec](#releaseenvspec)_ | Tasklist holds the environment of Tasklist. |  | Optional: \{\} <br /> |
| `admin` _[ReleaseEnvSpec](#releaseenvspec)_ | Admin holds the environment of the Admin web application. |  | Optional: \{\} <br /> |


#### ClassParametersRef



ClassParametersRef names the cluster-scoped settings object of
a class.



_Appears in:_
- [DatabaseServerClassSpec](#databaseserverclassspec)
- [SearchServerClassSpec](#searchserverclassspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `group` _string_ | Group is the API group of the settings object, for example<br />providers.camunda.io. |  | MaxLength: 253 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `kind` _string_ | Kind is the kind of the settings object, for example<br />CloudNativePGSettings. |  | MaxLength: 63 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `name` _string_ | Name is the name of the settings object. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Required: \{\} <br /> |


#### ClusterAdminSpec



ClusterAdminSpec holds the identities that get the admin role of one
cluster under OIDC. The identity provider authenticates a caller, and
nothing else authorizes one, so an OIDC cluster without this block has no
administrator. Basic authentication seeds its own administrator and ignores
the block.



_Appears in:_
- [ClusterAuthSpec](#clusterauthspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `users` _string array_ | Users are the values of the username claim that get the admin role. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `clients` _string array_ | Clients are the values of the client id claim that get the admin role.<br />A client entry matches only when the platform config sets<br />auth.oidc.clientIdClaim. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `mappingRules` _[AdminMappingRule](#adminmappingrule) array_ | MappingRules give the admin role to every token that holds a claim with<br />a given value. |  | Optional: \{\} <br /> |


#### ClusterAuthSpec



ClusterAuthSpec holds the credentials of one cluster and the identities
that get its admin role. Under OIDC it carries the client credentials,
which override the defaults of the platform config and of the preset, and
the identities of the administrators. A block that sets clientId replaces
the whole client: the audience and the client secret then come from this
block only. A block without clientId overrides the audience and the client
secret one by one. Under basic authentication it carries the basic block,
which configures the admin credential that the operator owns.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientId` _string_ | ClientID is the OIDC client ID of this cluster. A client ID replaces<br />the whole client: the audience and the client secret then come from<br />this block only. Requires clientSecretRef. |  | Optional: \{\} <br /> |
| `audience` _string_ | Audience is the audience that access tokens must carry. Defaults to<br />the client ID that the cluster uses. |  | Optional: \{\} <br /> |
| `clientSecretRef` _[LocalSecretKeyRef](#localsecretkeyref)_ | ClientSecretRef names the Secret that holds the OIDC client secret of<br />this cluster. Required when clientId is set. |  | Optional: \{\} <br /> |
| `admin` _[ClusterAdminSpec](#clusteradminspec)_ | Admin holds the identities that get the admin role of this cluster. It<br />applies under OIDC only. Basic authentication seeds its own<br />administrator and ignores this block. |  | Optional: \{\} <br /> |
| `basic` _[BasicAuthSpec](#basicauthspec)_ | Basic configures the admin credential that the operator owns. It<br />applies under basic authentication only. OIDC ignores this block, like<br />basic authentication ignores admin. |  | Optional: \{\} <br /> |


#### ClusterBackupSpec



ClusterBackupSpec configures the backups of one orchestration cluster.
spec.backupStorageRef sets where the backups go. This block is the policy,
so a preset can hold it for many clusters.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `primaryStorage` _[PrimaryStorageBackupSpec](#primarystoragebackupspec)_ | PrimaryStorage configures the backups that Zeebe takes of its own<br />primary storage. A point-in-time restore uses them. |  | Optional: \{\} <br /> |
| `dump` _[BackupDumpSpec](#backupdumpspec)_ | Dump configures the Job that writes the logical database to the backup<br />bucket. A LogicalBackupRDBMS can replace this block as a whole. |  | Optional: \{\} <br /> |


#### ClusterMonitoringSpec



ClusterMonitoringSpec groups the monitoring integrations of a
CamundaCluster.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serviceMonitor` _[ServiceMonitorSpec](#servicemonitorspec)_ | ServiceMonitor configures the Prometheus ServiceMonitors. When enabled,<br />the operator creates one ServiceMonitor for each process, with the name<br />of the workload. It scrapes /actuator/prometheus on the management port<br />9600 of a unified process, and on the HTTP port 8080 of connectors. |  | Optional: \{\} <br /> |


#### ClusterRef



ClusterRef references a CamundaCluster by name, in the namespace of the
referencing object. The reference cannot cross namespaces. For a backup,
the operator reads the Secrets of the cluster, runs a Job in its
namespace, and calls its management API. Thus the reference stays inside
the RBAC limits of the namespace of the CR. A user who can create the CR
in a namespace can back up the clusters of that namespace, and no others.



_Appears in:_
- [BackupScheduleSpec](#backupschedulespec)
- [CamundaClusterClaimStatus](#camundaclusterclaimstatus)
- [CamundaOptimizeSpec](#camundaoptimizespec)
- [GrantSpec](#grantspec)
- [LogicalBackupRDBMSSpec](#logicalbackuprdbmsspec)
- [LogicalBackupSearchSpec](#logicalbackupsearchspec)
- [LogicalRestoreRDBMSSpec](#logicalrestorerdbmsspec)
- [LogicalRestoreSearchSpec](#logicalrestoresearchspec)
- [PointInTimeRestoreSpec](#pointintimerestorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the CamundaCluster, in the namespace of this<br />object. |  | MinLength: 1 <br /> |


#### ClusterStorage



ClusterStorage names the storage contract of a cluster. Set exactly one
of database and search.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `database` _string_ | Database names a DatabaseConfig in the namespace of the cluster. The<br />cluster stores its secondary data in that relational database. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |
| `search` _string_ | Search names a SearchConfig in the namespace of the cluster. The<br />cluster stores its secondary data in that search engine. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |


#### ComponentMode

_Underlying type:_ _string_

ComponentMode says where a process of the unified binary runs.

_Validation:_
- Enum: [Standalone Embedded]

_Appears in:_
- [GatewaySpec](#gatewayspec)
- [WebAppSpec](#webappspec)

| Field | Description |
| --- | --- |
| `Standalone` | ComponentModeStandalone runs the process as its own Deployment of the<br />unified binary.<br /> |
| `Embedded` | ComponentModeEmbedded runs the process inside the nearest standalone<br />host up the chain: the gateway when it is standalone, otherwise zeebe.<br /> |


#### ConfidentialClientSpec



ConfidentialClientSpec is an identity provider client that authenticates
with a secret.



_Appears in:_
- [ManagementClients](#managementclients)
- [WebModelerAPIClientSpec](#webmodelerapiclientspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientId` _string_ | ClientID is the client id at the identity provider. |  | MinLength: 1 <br /> |
| `audience` _string_ | Audience is the audience that the component validates in access tokens.<br />Empty means the client id. |  | Optional: \{\} <br /> |
| `clientSecretRef` _[SecretKeyRef](#secretkeyref)_ | ClientSecretRef names the Secret key that holds the client secret. |  |  |


#### ConnectorsSpec



ConnectorsSpec configures the connectors runtime. It is a separate
application, never part of the unified binary, and always its own
Deployment.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled runs the connectors runtime when true. Defaults to false. |  | Optional: \{\} <br /> |
| `version` _string_ | Version is the version of the connectors bundle image, as a full<br />semantic version. Use the same minor as the cluster, such as 8.9.x for<br />a cluster on 8.9. The patch does not follow the cluster patch. Required<br />when connectors are enabled, unless the resolved release provides it.<br />Forbidden in a preset. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `serviceAccount` _[ServiceAccountSpec](#serviceaccountspec)_ | ServiceAccount configures the ServiceAccount of the connectors pods.<br />When unset, they run under the default ServiceAccount of the namespace.<br />When set, they run under &lt;name&gt;-connectors, or under name. Only<br />the annotations of this block go on the account, never the identities<br />of the buckets. When they carry azure.workload.identity/client-id, the<br />connectors pods get the label azure.workload.identity/use: "true". The<br />connectors never run under the cluster ServiceAccount: name must differ<br />from it, and a spec.serviceAccount.name of default needs this block, or<br />Ready reports InvalidReference. The name default needs create false. A<br />preset can set this block, except name. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas is the number of pods of this process. Defaults to 1. On a<br />CamundaCluster it has no effect on an embedded web application. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the container of this process. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. On a CamundaCluster, an entry here wins over a top-level entry<br />with the same name. The entries of an embedded web application apply to<br />its host process.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the pods of this process. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the pods of this process. In a<br />CamundaCluster, the keys camunda.io/config-hash and<br />camunda.io/service-account-hash belong to the operator, and a value for<br />them does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the pods of this process.<br />When set, it replaces all other scheduling blocks for this process, with<br />no merge. On a CamundaCluster, these are the top-level block and the<br />block of a preset. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many pods of this process the drain of a<br />node can stop at the same time. By default, a process with two or more<br />replicas loses at most one pod at a time. It has no effect on an<br />embedded web application, and none on the importer of a CamundaOptimize,<br />which runs one pod. |  | Optional: \{\} <br /> |


#### ConsoleSpec



ConsoleSpec configures Console.



_Appears in:_
- [CamundaManagementClusterSpec](#camundamanagementclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the Console version, as a full semantic version. The<br />operator refuses a version whose minor it does not support. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Console. Console serves<br />under the path of this URL. Every selected CamundaCluster reports to<br />Console through its Kubernetes Service. Thus the clusters do not need<br />an Ingress in front of Console. |  |  |
| `serviceAccount` _[ServiceAccountSpec](#serviceaccountspec)_ | ServiceAccount gives the Console pods a ServiceAccount of their own.<br />When unset, they run under spec.serviceAccount. When set, they run<br />under &lt;name&gt;-console, or under name, and they do not get the access<br />that a plugin grants to the account of spec.serviceAccount. The name<br />default needs create false. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas is the number of pods of this process. Defaults to 1. On a<br />CamundaCluster it has no effect on an embedded web application. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the container of this process. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. On a CamundaCluster, an entry here wins over a top-level entry<br />with the same name. The entries of an embedded web application apply to<br />its host process.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the pods of this process. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the pods of this process. In a<br />CamundaCluster, the keys camunda.io/config-hash and<br />camunda.io/service-account-hash belong to the operator, and a value for<br />them does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the pods of this process.<br />When set, it replaces all other scheduling blocks for this process, with<br />no merge. On a CamundaCluster, these are the top-level block and the<br />block of a preset. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many pods of this process the drain of a<br />node can stop at the same time. By default, a process with two or more<br />replicas loses at most one pod at a time. It has no effect on an<br />embedded web application, and none on the importer of a CamundaOptimize,<br />which runs one pod. |  | Optional: \{\} <br /> |


#### CredentialsSpec



CredentialsSpec names the Secret to which the operator writes generated
credentials, with the keys username and password. The Secret is in the
namespace of the CR.



_Appears in:_
- [BackupCredentialsSpec](#backupcredentialsspec)
- [DatabaseSpec](#databasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretName` _string_ | SecretName is the name of the credentials Secret. The default comes<br />from the CR name, as the field that uses this type states. |  | Optional: \{\} <br /> |


#### Database



Database creates a logical database and its users on an existing
PostgreSQL server with SQL. It publishes the result as a DatabaseConfig in
its own namespace. When you delete a Database, Kubernetes deletes the
published DatabaseConfig and Secrets.
The logical database and the SQL users stay on the server.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `Database` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[DatabaseSpec](#databasespec)_ | spec defines the desired state of Database |  | Required: \{\} <br /> |
| `status` _[DatabaseStatus](#databasestatus)_ | status defines the observed state of Database |  | Optional: \{\} <br /> |


#### DatabaseBackup



DatabaseBackup is one dump of a logical database to a bucket. It needs a
DatabaseConfig and an ObjectStorageConfig, and no CamundaCluster. The dump
is a pg_dump archive. A DatabaseRestore writes it back.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `DatabaseBackup` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[DatabaseBackupSpec](#databasebackupspec)_ | spec names the database and the bucket. It is immutable. A backup runs<br />one time. To try again, create a new resource. |  | Required: \{\} <br /> |
| `status` _[DatabaseBackupStatus](#databasebackupstatus)_ | status defines the observed state of the backup |  | Optional: \{\} <br /> |


#### DatabaseBackupPhase

_Underlying type:_ _string_

DatabaseBackupPhase is the phase of a DatabaseBackup. Completed and Failed
are final. To try again, create a new resource.

_Validation:_
- Enum: [Pending Running Completed Failed]

_Appears in:_
- [DatabaseBackupStatus](#databasebackupstatus)

| Field | Description |
| --- | --- |
| `Pending` | DatabaseBackupPending means that the backup did not start. A reference<br />does not resolve yet, or another writer holds the database.<br /> |
| `Running` | DatabaseBackupRunning means that the dump runs.<br /> |
| `Completed` | DatabaseBackupCompleted means that the dump is in the bucket and a<br />restore can read it.<br /> |
| `Failed` | DatabaseBackupFailed means that the backup failed. The message of the<br />Ready condition tells why.<br /> |


#### DatabaseBackupSpec



DatabaseBackupSpec names the database to dump and the bucket to write the
dump to.



_Appears in:_
- [DatabaseBackup](#databasebackup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `databaseConfigRef` _string_ | DatabaseConfigRef is the DatabaseConfig of the logical database to dump,<br />in the namespace of the backup. The dump connects as the user of its<br />backupCredentialsSecretRef. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `storageRef` _string_ | StorageRef is the ObjectStorageConfig of the bucket that receives the<br />dump, in the namespace of the backup. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the ServiceAccount that the pod of the backup runs<br />under. Empty means the default ServiceAccount of the namespace. A bucket<br />with workload identity needs an account that the identity is bound to.<br />Whoever can create a DatabaseBackup can run a pod under any account of<br />the namespace. Give that right only to a person who can create pods<br />there. |  | Optional: \{\} <br /> |
| `postgresImage` _string_ | PostgresImage is the full image reference of the dump container. Empty<br />means postgres:&lt;major&gt;, with the major version that the<br />DatabaseServerConfig reports. Set it in an air-gapped installation.<br />Whoever can create a DatabaseBackup chooses the program that runs with<br />the database credentials. Give that right only to a person who can<br />create pods in the namespace. |  | Optional: \{\} <br /> |
| `pod` _[DumpPodSpec](#dumppodspec)_ | Pod shapes the pod of the backup: resources, scratch volume, scheduling,<br />labels, annotations, and the deadline. Its extraEnv and extraEnvFrom<br />reach every container of the pod, the upload container included. |  | Optional: \{\} <br /> |
| `dumpEnv` _[DumpEnvSpec](#dumpenvspec)_ | DumpEnv is extra environment of the pg_dump container only. The upload<br />container never gets it. An extraEnv name cannot start with PG or<br />UPLOAD_, and the API server refuses such a name. Each extraEnvFrom<br />source needs a prefix that cannot make such a name. A source without a<br />safe prefix holds the backup in Pending with reason InvalidReference. |  | Optional: \{\} <br /> |


#### DatabaseBackupStatus



DatabaseBackupStatus is the observed state of one DatabaseBackup.



_Appears in:_
- [DatabaseBackup](#databasebackup)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[DatabaseBackupPhase](#databasebackupphase)_ | Phase is the phase of the backup. Completed and Failed are final. |  | Enum: [Pending Running Completed Failed] <br />Optional: \{\} <br /> |
| `jobName` _string_ | JobName is the Job that dumps and uploads the database, while the Job<br />exists. The operator removes the Job of a completed backup and clears<br />the name. A failed Job stays until the backup is deleted. |  | Optional: \{\} <br /> |
| `objectKey` _string_ | ObjectKey is the key of the dump in the bucket:<br />&lt;basePath&gt;/&lt;namespace&gt;/_databases/&lt;databaseConfigRef&gt;/&lt;uid&gt;/database.dump.<br />The uid is the UID of this backup. |  | Optional: \{\} <br /> |
| `bucketRef` _string_ | BucketRef is the ObjectStorageConfig that the dump went to. On deletion,<br />the operator removes the dump through this contract. |  | Optional: \{\} <br /> |
| `bucketLocation` _string_ | BucketLocation is the storage type, the bucket, the base path, and the<br />endpoint of the ObjectStorageConfig at the start. On deletion, the<br />operator removes the dump only while the contract still points there. |  | Optional: \{\} <br /> |
| `database` _[RecordedDatabase](#recordeddatabase)_ | Database is the logical database that the backup dumps, as it was at the<br />start. |  | Optional: \{\} <br /> |
| `firstFailedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | FirstFailedAt is when a dependency of the running backup first stopped<br />resolving. After 10 minutes the backup fails. It clears when the<br />dependency recovers. |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage tells why the backup failed. The Ready condition has the<br />same message. |  | Optional: \{\} <br /> |
| `completionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletionTime is when the backup reached a final phase. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions hold the Ready condition. Its reasons are Progressing,<br />Completed, Failed, InvalidReference, MissingSecret, MissingCredentials,<br />and DatabaseBusy. |  | Optional: \{\} <br /> |


#### DatabaseConfig



DatabaseConfig is the namespaced contract CRD that describes one logical
database: its server, its name, and its application credentials. The
components that connect to the database read it. Consumers find it by
name in their own namespace.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `DatabaseConfig` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[DatabaseConfigSpec](#databaseconfigspec)_ | spec defines the desired state of DatabaseConfig |  | Required: \{\} <br /> |
| `status` _[DatabaseConfigStatus](#databaseconfigstatus)_ | status defines the observed state of DatabaseConfig |  | Optional: \{\} <br /> |


#### DatabaseConfigSpec



DatabaseConfigSpec describes one logical database: its server, its name,
and its application credentials.



_Appears in:_
- [DatabaseConfig](#databaseconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serverRef` _string_ | ServerRef names the DatabaseServerConfig of the server that holds this<br />database. |  | MinLength: 1 <br /> |
| `databaseName` _string_ | DatabaseName is the name of the logical database on the server. |  | MinLength: 1 <br /> |
| `credentialsSecretRef` _[LocalCredentialsSecretRef](#localcredentialssecretref)_ | CredentialsSecretRef names an application user with read and write<br />access to the database. |  |  |
| `backupCredentialsSecretRef` _[LocalCredentialsSecretRef](#localcredentialssecretref)_ | BackupCredentialsSecretRef names a separate user with the privileges<br />to dump the database. Backups use this user. A restore uses the<br />application user of CredentialsSecretRef. |  | Optional: \{\} <br /> |


#### DatabaseConfigStatus



DatabaseConfigStatus is the observed validation state of the contract.



_Appears in:_
- [DatabaseConfig](#databaseconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current validation state. The Ready condition<br />has the reasons Healthy, InvalidReference, or MissingSecret. |  | Optional: \{\} <br /> |


#### DatabaseDumpObject



DatabaseDumpObject is one dump in a bucket.



_Appears in:_
- [DatabaseRestoreSource](#databaserestoresource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `storageRef` _string_ | StorageRef is the ObjectStorageConfig of the bucket that holds the dump,<br />in the namespace of the restore. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `key` _string_ | Key is the full key of the dump in the bucket, as the status.objectKey<br />of its DatabaseBackup gave it. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### DatabaseEngine

_Underlying type:_ _string_

DatabaseEngine identifies the database engine of a server.

_Validation:_
- Enum: [postgres]

_Appears in:_
- [DatabaseServerConfigSpec](#databaseserverconfigspec)

| Field | Description |
| --- | --- |
| `postgres` |  |


#### DatabaseRestore



DatabaseRestore writes one dump back into a logical database. The dump is
the one of a DatabaseBackup in source.backupRef, or a key in a bucket in
source.object. It drops every table, view, and sequence that the
application user owns, then runs pg_restore. It needs a DatabaseConfig and
an ObjectStorageConfig, and no CamundaCluster.

A restore without a controller owner of the group core.camunda.io holds
the database while it runs. No CamundaCluster starts on it, and another
restore of it waits. It does not stop a program that already uses the
database. Stop those first.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `DatabaseRestore` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[DatabaseRestoreSpec](#databaserestorespec)_ | spec names the database and the dump. It is immutable. A restore runs<br />one time. To try again, create a new resource. |  | Required: \{\} <br /> |
| `status` _[DatabaseRestoreStatus](#databaserestorestatus)_ | status defines the observed state of the restore |  | Optional: \{\} <br /> |


#### DatabaseRestorePhase

_Underlying type:_ _string_

DatabaseRestorePhase is the phase of a DatabaseRestore. Completed and Failed
are final. To try again, create a new resource.

_Validation:_
- Enum: [Pending Restoring Completed Failed]

_Appears in:_
- [DatabaseRestoreStatus](#databaserestorestatus)

| Field | Description |
| --- | --- |
| `Pending` | DatabaseRestorePending means that the restore did not start. A<br />reference does not resolve yet, or another writer holds the database.<br /> |
| `Restoring` | DatabaseRestoreRestoring means that the restore writes the dump into the<br />database.<br /> |
| `Completed` | DatabaseRestoreCompleted means that the database holds the data of the<br />dump.<br /> |
| `Failed` | DatabaseRestoreFailed means that the restore failed. The message of the<br />Ready condition tells why. The database can hold a partial restore.<br /> |


#### DatabaseRestoreSource



DatabaseRestoreSource is the dump that a restore reads. Set exactly one of
the two fields.



_Appears in:_
- [DatabaseRestoreSpec](#databaserestorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `backupRef` _[LogicalBackupRef](#logicalbackupref)_ | BackupRef names a Completed DatabaseBackup in the namespace of the<br />restore. The restore reads its dump through the ObjectStorageConfig that<br />the backup wrote to. |  | Optional: \{\} <br /> |
| `object` _[DatabaseDumpObject](#databasedumpobject)_ | Object names a dump in a bucket directly. It is the way back when the<br />DatabaseBackup is gone and only the bucket holds the dump, as after the<br />loss of a Kubernetes cluster. |  | Optional: \{\} <br /> |


#### DatabaseRestoreSpec



DatabaseRestoreSpec names the database to restore into and the dump to
restore.



_Appears in:_
- [DatabaseRestore](#databaserestore)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `databaseConfigRef` _string_ | DatabaseConfigRef is the DatabaseConfig of the logical database to<br />restore into, in the namespace of the restore. The restore connects as<br />the user of its credentialsSecretRef, because only the owner of a table<br />can drop it. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `source` _[DatabaseRestoreSource](#databaserestoresource)_ | Source is the dump to restore. |  | Required: \{\} <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the ServiceAccount that the pod of the restore<br />runs under. Empty means the default ServiceAccount of the namespace. A<br />bucket with workload identity needs an account that the identity is<br />bound to. Whoever can create a DatabaseRestore can run a pod under any<br />account of the namespace. Give that right only to a person who can<br />create pods there. |  | Optional: \{\} <br /> |
| `postgresImage` _string_ | PostgresImage is the full image reference of the containers that run<br />psql and pg_restore. Empty means postgres:&lt;major&gt;, with the major<br />version that the DatabaseServerConfig reports. Whoever can create a<br />DatabaseRestore chooses the program that runs with the database<br />credentials. Give that right only to a person who can create pods in<br />the namespace. |  | Optional: \{\} <br /> |
| `pod` _[DumpPodSpec](#dumppodspec)_ | Pod shapes the pod of the restore: resources, scratch volume,<br />scheduling, labels, annotations, and the deadline. Its extraEnv and<br />extraEnvFrom reach every container of the pod. |  | Optional: \{\} <br /> |


#### DatabaseRestoreStatus



DatabaseRestoreStatus is the observed state of one DatabaseRestore.



_Appears in:_
- [DatabaseRestore](#databaserestore)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[DatabaseRestorePhase](#databaserestorephase)_ | Phase is the phase of the restore. Completed and Failed are final. |  | Enum: [Pending Restoring Completed Failed] <br />Optional: \{\} <br /> |
| `jobName` _string_ | JobName is the Job that downloads the dump and runs pg_restore. A Job<br />that ends on its own stays until the restore is deleted, so its logs stay<br />available. A restore that fails while its Job runs deletes the Job. |  | Optional: \{\} <br /> |
| `backupUID` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | BackupUID is the UID of the DatabaseBackup of source.backupRef at the<br />start. A backup that is deleted and created again under the same name<br />is another backup, and the restore does not read it. |  | Optional: \{\} <br /> |
| `objectKey` _string_ | ObjectKey is the key of the dump that the restore reads. |  | Optional: \{\} <br /> |
| `bucketRef` _string_ | BucketRef is the ObjectStorageConfig that holds the dump. |  | Optional: \{\} <br /> |
| `bucketLocation` _string_ | BucketLocation is the storage type, the bucket, the base path, and the<br />endpoint of the ObjectStorageConfig at the start. The restore reads the<br />dump only while the contract still points there. |  | Optional: \{\} <br /> |
| `database` _[RecordedDatabase](#recordeddatabase)_ | Database is the logical database that the restore writes, as it was at<br />the start. |  | Optional: \{\} <br /> |
| `firstFailedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | FirstFailedAt is when a dependency of the running restore first stopped<br />resolving. After 10 minutes the restore fails. It clears when the<br />dependency recovers. |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage tells why the restore failed. The Ready condition has<br />the same message. |  | Optional: \{\} <br /> |
| `completionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletionTime is when the restore reached a final phase. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions hold the Ready condition. Its reasons are Progressing,<br />Completed, Failed, InvalidReference, MissingSecret, MissingCredentials,<br />and DatabaseBusy. |  | Optional: \{\} <br /> |


#### DatabaseServer



DatabaseServer is one PostgreSQL server. The controller that its
DatabaseServerClass names provides it, and only that controller writes its
status. A server of a class that no controller serves has no status. The
server publishes its connection details as a DatabaseServerConfig, which a
Database and a PointInTimeRestore use. One or more orchestration clusters
use the server, each through its own Database.

A PointInTimeRestore rolls the whole server back. It needs a server that
holds the database of its cluster and nothing else.

On create, the name must be a DNS-1035 label of at most 46 characters, so
that each class can name its resources after the server.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `DatabaseServer` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[DatabaseServerSpec](#databaseserverspec)_ | spec defines the desired state of DatabaseServer |  | Required: \{\} <br /> |
| `status` _[DatabaseServerStatus](#databaseserverstatus)_ | status defines the observed state of DatabaseServer |  | Optional: \{\} <br /> |


#### DatabaseServerClass



DatabaseServerClass is a cluster-scoped kind that names the controller that
serves a kind of database server, and the settings of that controller. The
operator creates the class cloudnative-pg with the settings default of
CloudNativePGSettings at its start, when they do not exist.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `DatabaseServerClass` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[DatabaseServerClassSpec](#databaseserverclassspec)_ | spec defines the desired state of DatabaseServerClass |  | Required: \{\} <br /> |
| `status` _[DatabaseServerClassStatus](#databaseserverclassstatus)_ | status defines the observed state of DatabaseServerClass |  | Optional: \{\} <br /> |


#### DatabaseServerClassSpec



DatabaseServerClassSpec defines the desired state of DatabaseServerClass.



_Appears in:_
- [DatabaseServerClass](#databaseserverclass)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `controller` _string_ | Controller names the controller that serves the database servers of<br />this class, as a name with a domain prefix, for example<br />camunda.io/cloudnative-pg. The operator serves the class<br />camunda.io/cloudnative-pg. A class that no controller serves gets no<br />status. Controller cannot change after the class is created. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/[a-z0-9]([-a-z0-9._]*[a-z0-9])?$` <br />Required: \{\} <br /> |
| `parametersRef` _[ClassParametersRef](#classparametersref)_ | ParametersRef names a cluster-scoped object that holds the settings of<br />the controller for this class. Its kind depends on the controller. The<br />class camunda.io/cloudnative-pg reads a CloudNativePGSettings of<br />providers.camunda.io. When the object is missing, or is of a kind that<br />the controller does not read, Accepted is False with the reason<br />InvalidParameters. |  | Optional: \{\} <br /> |
| `sizes` _[ServerSizeOffer](#serversizeoffer) array_ | Sizes are the sizes that the class offers. Each entry has a name, a<br />description, and a size. A tool such as the fleet manager copies the<br />values of an offer into a new server. A server does not keep the name<br />of the offer, so a change to an offer changes no server. A class<br />without sizes offers free input. A class offers at most 32 sizes.<br />An amount of an offer must not be negative, and a limit must not be<br />less than its request. When an offer breaks one of these rules,<br />Accepted is False with the reason InvalidSizes. The message names the<br />offer, the resource, and the amount. The servers of the class do not<br />read the offers, so they keep running. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### DatabaseServerClassStatus



DatabaseServerClassStatus is the observed state of a DatabaseServerClass.
Only the controller that the class names writes it.



_Appears in:_
- [DatabaseServerClass](#databaseserverclass)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the controller of the<br />class processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state of the class. The Accepted<br />condition has the reasons Accepted, InvalidParameters, and InvalidSizes. |  | Optional: \{\} <br /> |


#### DatabaseServerConfig



DatabaseServerConfig is the contract CRD that describes a database server:
the engine, the endpoint, the admin credentials, the server CA, and the point-in-time
recovery capability. The operator creates databases on the server and
validates the declared capabilities. A consumer reads it in its own
namespace. Thus all the RDBMS resources of a cluster are in the namespace
of that cluster.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `DatabaseServerConfig` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[DatabaseServerConfigSpec](#databaseserverconfigspec)_ | spec defines the desired state of DatabaseServerConfig |  | Required: \{\} <br /> |
| `status` _[DatabaseServerConfigStatus](#databaseserverconfigstatus)_ | status defines the observed state of DatabaseServerConfig |  | Optional: \{\} <br /> |


#### DatabaseServerConfigSpec



DatabaseServerConfigSpec describes a database server: the engine, the
endpoint, the admin credentials, the server CA, and the point-in-time recovery
capability.



_Appears in:_
- [DatabaseServerConfig](#databaseserverconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `engine` _[DatabaseEngine](#databaseengine)_ | Engine is the database engine of the server. See DatabaseEngine for<br />the accepted values. |  | Enum: [postgres] <br /> |
| `host` _string_ | Host is the host name or the address of the server. |  | MinLength: 1 <br /> |
| `port` _integer_ | Port is the port of the server. |  | Maximum: 65535 <br />Minimum: 1 <br /> |
| `adminCredentialsSecretRef` _[LocalCredentialsSecretRef](#localcredentialssecretref)_ | AdminCredentialsSecretRef names an admin user that can create databases<br />and roles. The operator uses it to probe the server and to create the<br />database and the roles of a Database. The Secret is in the namespace of<br />this contract. |  |  |
| `caSecretRef` _[LocalSecretKeyRef](#localsecretkeyref)_ | CASecretRef names a Secret and key in this namespace with one or more<br />public certificate authority (CA) certificates in PEM format. Supply it<br />for an external server. Keep private keys out of the bundle.<br />A managed server sets this field to null when it loses trust in its CA.<br />Without this reference the contract reports Ready=False. |  | Optional: \{\} <br /> |
| `pitr` _[PITRCapability](#pitrcapability)_ | PITR declares the point-in-time recovery capability of the server. |  | Optional: \{\} <br /> |
| `recovery` _[RecoveryRequest](#recoveryrequest)_ | Recovery asks for a rollback of the server to a point in time. A<br />consumer writes it. The answer is in pitr.lastRecovery, only when<br />pitr.recovery is operator. The request stays on the contract after the<br />answer, as the record of the last request. |  | Optional: \{\} <br /> |


#### DatabaseServerConfigStatus



DatabaseServerConfigStatus is the observed validation state of the contract.
It holds what the operator read from the server the last time that it
reached the server.



_Appears in:_
- [DatabaseServerConfig](#databaseserverconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `serverVersion` _string_ | ServerVersion is the major version that the server reported the last<br />time that the operator reached it, for example "17". A dump of a<br />database on this server uses client tools of this major version. Thus<br />a backup waits until the operator publishes it. |  | Optional: \{\} <br /> |
| `systemIdentifier` _string_ | SystemIdentifier is the identity of the PostgreSQL instance behind this<br />endpoint, as the server reported it on the last probe. It identifies<br />the server itself. Thus two contracts that describe one server with<br />different hosts publish the same value. The operator uses it to keep<br />each logical database unique. A change to the endpoint or to<br />adminCredentialsSecretRef clears it. |  | Optional: \{\} <br /> |
| `probedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | ProbedAt is when the operator last reached the server and read<br />ServerVersion and SystemIdentifier. The operator probes the server<br />again when this is older than the probe interval, or when the admin<br />credentials Secret changed. Between probes, it does not change.<br />A change to the endpoint or to adminCredentialsSecretRef clears this<br />field, and also ServerVersion, SystemIdentifier, ProbedEndpoint,<br />ProbedSecretName, ProbedSecretKeys, and ProbedSecretVersion. These<br />fields describe the server of the old spec. A change to another field,<br />for example a recovery request, does not clear them, because it cannot<br />move the server. |  | Optional: \{\} <br /> |
| `probedEndpoint` _string_ | ProbedEndpoint is the host and the port that the last probe reached, as<br />"&lt;host&gt;:&lt;port&gt;". With it, the operator knows whether a spec change<br />moves the server. |  | Optional: \{\} <br /> |
| `probedSecretName` _string_ | ProbedSecretName is the admin credentials Secret that the last probe<br />read. When the spec names another Secret, the operator clears the<br />record of the probe. |  | Optional: \{\} <br /> |
| `probedSecretKeys` _string_ | ProbedSecretKeys are the keys of that Secret that the last probe read,<br />as "&lt;usernameKey&gt;/&lt;passwordKey&gt;". One Secret can hold the credentials<br />of more than one user, so the keys identify the user. |  | Optional: \{\} <br /> |
| `probedSecretVersion` _string_ | ProbedSecretVersion is the resourceVersion of the admin credentials<br />Secret that the last probe used. When the Secret changes, the operator<br />probes again before the interval ends, so it validates new credentials<br />quickly. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current validation state. The Ready condition<br />has the reasons Healthy, InvalidReference, MissingSecret, or ConnectionFailed. |  | Optional: \{\} <br /> |


#### DatabaseServerPITR



DatabaseServerPITR asks for point-in-time recovery of a server.



_Appears in:_
- [DatabaseServerSpec](#databaseserverspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `retentionDays` _integer_ | RetentionDays is how far into the past a restore can reach. The<br />contract of the server publishes the same value.<br />The maximum is 36500 days, which is a hundred years. The operator counts<br />the reachable window in nanoseconds, and that count overflows at about<br />292 years. The maximum stays well below that limit. |  | Maximum: 36500 <br />Minimum: 1 <br />Required: \{\} <br /> |


#### DatabaseServerRecoveryStatus



DatabaseServerRecoveryStatus is the recovery request that the server works
on now, or the last one that it answered. With it, a recovery can
continue after an interruption.

It holds the whole answer, not a reference to it. The server publishes the
answer on a contract. If somebody deletes the contract and creates it
again, the server publishes the answer again from this status.



_Appears in:_
- [DatabaseServerStatus](#databaseserverstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requestID` _string_ | RequestID is the requestID of the request, as the contract carries it. |  |  |
| `contract` _string_ | Contract is the DatabaseServerConfig that carried the request. The<br />server answers on that contract. Until it answers, it does not change<br />the contract that it publishes. |  |  |
| `requestedBy` _string_ | RequestedBy is the requestedBy of the request, as the contract carries<br />it. |  |  |
| `targetTime` _string_ | TargetTime is the targetTime of the request, as the contract carries it. |  |  |
| `startedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | StartedAt is when the server took the request. The server waits up to<br />five minutes from this time for the archive to hold the requested<br />point. |  | Optional: \{\} <br /> |
| `result` _[RecoveryResult](#recoveryresult)_ | Result is the result that the server published for the request. It is<br />unset while the recovery runs. |  | Enum: [Completed Failed Unavailable] <br />Optional: \{\} <br /> |
| `message` _string_ | Message is the message that the server published with Result. |  | Optional: \{\} <br /> |
| `completedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletedAt is when the server answered the request. It is unset while<br />the recovery runs. |  | Optional: \{\} <br /> |


#### DatabaseServerSpec



DatabaseServerSpec defines the desired state of DatabaseServer.



_Appears in:_
- [DatabaseServer](#databaseserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `managementReleaseRef` _string_ | ManagementReleaseRef names the CamundaManagementRelease that supplies the initial<br />PostgreSQL major when version is absent. The server ignores the release after selection. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `class` _string_ | Class names the cluster-scoped DatabaseServerClass of the server. The<br />controller that the class names provides the server. Class cannot<br />change after the server is created. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Required: \{\} <br /> |
| `releaseRef` _string_ | ReleaseRef names the cluster-scoped CamundaRelease that supplies the initial<br />PostgreSQL major when version is absent. The server ignores the release after selection. |  | Optional: \{\} <br /> |
| `version` _string_ | Version sets the initial PostgreSQL major, such as "17". It overrides either<br />release. A new server needs this field unless a release supplies the major.<br />The server refuses a major below 14, even from a release. This is the lowest<br />major that the supported Camunda minors allow. A CamundaCluster refuses a<br />server below the minimum for its minor. Camunda 8.10 needs PostgreSQL 15 or later.<br />The server saves the choice before it creates storage. You can then omit<br />this field. Later edits cannot change the major. A conflicting version gives the Ready reason<br />VersionChangeRefused. Remove it or set it to the current major.<br />Reapplying the original manifest leaves the current major in use. |  | Pattern: `^\d+$` <br />Optional: \{\} <br /> |
| `size` _[ServerSize](#serversize)_ | Size is the size of each database instance. A class reads one form of<br />it. A class that runs the database in pods reads size.resources. A class<br />that orders a managed database reads size.instanceClass. A server that<br />lacks the form of its class is not Ready, with the reason<br />SizeFormMissing. An amount must not be negative, and a limit must not be<br />less than its request. |  | Optional: \{\} <br /> |
| `instances` _integer_ | Instances is the number of database instances. Defaults to 1. One<br />instance has no failover. If its node goes away, the server is down<br />until the volume is attached again. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `storage` _[ServerStorage](#serverstorage)_ | Storage is the storage of each database instance. A managed database<br />can run without it. Storage cannot be removed once set. |  | Optional: \{\} <br /> |
| `pitr` _[DatabaseServerPITR](#databaseserverpitr)_ | PITR asks for point-in-time recovery. Without it, no point-in-time<br />restore can reach the server, and its contract publishes<br />pitr.enabled false. |  | Optional: \{\} <br /> |
| `backupStorage` _[ServerBackupStorage](#serverbackupstorage)_ | BackupStorage names the bucket that a class uses for the backups of the<br />server. A class that keeps its own backups lists this field in<br />status.ignoredFields. The class cloudnative-pg needs it for pitr: a<br />server with pitr and no backupStorage is not Ready, with the reason<br />BackupStorageMissing. |  | Optional: \{\} <br /> |
| `identity` _[ServerIdentity](#serveridentity)_ | Identity is the identity of the workloads of the server. |  | Optional: \{\} <br /> |
| `parameters` _object (keys:string, values:string)_ | Parameters are PostgreSQL parameters, by name, such as max_connections<br />or work_mem. The settings of the class can give defaults. A value here<br />wins over the class default of the same name, one parameter at a time.<br />The API server refuses a name that the operator or the provider sets<br />itself, such as port, wal_level, archive_mode, or the recovery_target<br />names. It also refuses each name that starts with cnpg. The limit of 64<br />is for this field, and the class defaults have a limit of their own.<br />A name holds only lower-case letters, digits, and _, with at most one<br />dot, and starts with a letter or _, also after the dot. A value must not<br />hold a control character, such as a line break, or a backslash. The server runs without a parameter that breaks<br />these rules, and without one that the provider or PostgreSQL refuses.<br />ParametersReady reports each of these parameters, and the other<br />parameters still apply.<br />A change of some parameters restarts the instances. A server with one<br />instance is down during the restart. A class that cannot set parameters<br />lists this field in status.ignoredFields. |  | MaxProperties: 64 <br />Optional: \{\} <br /> |
| `databaseServerConfig` _string_ | DatabaseServerConfig names the DatabaseServerConfig that the server<br />publishes in its namespace. It holds the endpoint, the admin<br />credentials, and the point-in-time recovery capability of the server. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Required: \{\} <br /> |
| `suspend` _boolean_ | Suspend stops the database instances and keeps their data. Defaults to<br />false. When you set the field back to false, the instances start again<br />on the same data. |  | Optional: \{\} <br /> |


#### DatabaseServerStatus



DatabaseServerStatus is the observed state of a DatabaseServer.



_Appears in:_
- [DatabaseServer](#databaseserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the controller of the<br />class processed. |  | Optional: \{\} <br /> |
| `initialVersion` _string_ | InitialVersion is the PostgreSQL major that the class controller saved before<br />provisioning. It stays the same even if the running major changes. |  | Optional: \{\} <br /> |
| `initialVersionExplicit` _boolean_ | InitialVersionExplicit is true if spec.version supplied initialVersion.<br />Otherwise the server took the initial major from a release. |  | Optional: \{\} <br /> |
| `version` _string_ | Version is the last PostgreSQL major that the provider confirmed for the data<br />directory. It stays empty until the first observation and survives suspension. |  | Optional: \{\} <br /> |
| `ignoredFields` _string array_ | IgnoredFields lists each field of the spec that is set and that the<br />class of the server does not use. Each entry is a path from spec, for<br />example size.instanceClass. |  | Optional: \{\} <br /> |
| `parameters` _object (keys:string, values:string)_ | Parameters are the PostgreSQL parameters that the controller of the<br />class gives to its provider. They are the class defaults with<br />spec.parameters over them, without the names that ParametersReady reports<br />as refused or not applied. It can hold more names than spec.parameters. |  | Optional: \{\} <br /> |
| `reachableFrom` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | ReachableFrom is the start of the latest span in which a point-in-time<br />restore of the server can reach points without a break. reachableUntil<br />is the end of this span. A restore can reach some older points too, but<br />a gap lies between those and this span. A restore also cannot reach a<br />point older than spec.pitr.retentionDays. It is unset while no backup<br />can serve a restore. |  | Optional: \{\} <br /> |
| `reachableUntil` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | ReachableUntil is the end of the span that starts at reachableFrom. A<br />point-in-time restore of the server can reach only points before it.<br />It is unset when a restore can reach every point up to now. It is set,<br />for example, while the uploads of the backups fail, or after the backups<br />move back to an earlier location. It is also unset while reachableFrom<br />is unset. |  | Optional: \{\} <br /> |
| `objectStorageRefs` _string array_ | ObjectStorageRefs lists the ObjectStorageConfigs, in the namespace of<br />the server, whose buckets hold backups of the server. A bucket stays<br />listed after spec.backupStorage moves away from it, because it still<br />holds the backups that the server wrote there. |  | Optional: \{\} <br /> |
| `recovery` _[DatabaseServerRecoveryStatus](#databaseserverrecoverystatus)_ | Recovery is the recovery request that the server works on now, or the<br />last one it answered. The answer itself is published on the contract,<br />in spec.pitr.lastRecovery. |  | Optional: \{\} <br /> |
| `provider` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | Provider is the state that the controller of the class keeps for the<br />server. Only that controller writes and reads it. Its keys are not part<br />of the API, and no other reader can depend on them. |  | Type: object <br />Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state. Ready holds the reason of a<br />failed check (ClassNotAccepted, SizeFormMissing, StorageSizeMissing,<br />BackupStorageMissing, InvalidReference, and more), or the state of the<br />server. A class controller can report more condition types. The class<br />cloudnative-pg reports ClusterReady, ArchiveReady, ContractReady,<br />MonitoringReady, and ParametersReady. |  | Optional: \{\} <br /> |


#### DatabaseSpec



DatabaseSpec defines the desired state of Database.



_Appears in:_
- [Database](#database)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serverRef` _string_ | ServerRef names the DatabaseServerConfig, in this namespace, of the<br />server on which the operator creates the database. |  | MinLength: 1 <br /> |
| `databaseName` _string_ | DatabaseName is the name of the logical database to create, as a valid<br />PostgreSQL identifier. It must be unique on each PostgreSQL instance<br />that a contract reaches, not only on each contract. The operator<br />refuses a Database with the same databaseName as a Database of any<br />namespace on the same instance. |  | Pattern: `^[a-z_][a-z0-9_]\{0,62\}$` <br /> |
| `applicationCredentials` _[CredentialsSpec](#credentialsspec)_ | ApplicationCredentials configures the application credentials Secret.<br />The operator always creates it. The Secret name defaults to<br />&lt;CR name&gt;-credentials. |  | Optional: \{\} <br /> |
| `backupCredentials` _[BackupCredentialsSpec](#backupcredentialsspec)_ | BackupCredentials configures the backup credentials Secret. The<br />operator creates it unless it is disabled. The Secret name defaults to<br />&lt;CR name&gt;-backup-credentials. |  | Optional: \{\} <br /> |
| `databaseConfig` _string_ | DatabaseConfig names the DatabaseConfig that the operator creates in<br />the namespace of this Database. Defaults to the CR name. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |


#### DatabaseStatus



DatabaseStatus is the observed state of a Database.



_Appears in:_
- [Database](#database)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `collisionKey` _string_ | CollisionKey is the logical database that this Database last resolved:<br />the system identifier of the server and the database name. Every<br />Database records it, also a Database that loses the name to another.<br />Thus the field shows what a Database asked for, not what it owns. The<br />operator sets it only after it reaches the server. If the spec names a<br />missing server, the old key stays until that server answers. The same<br />applies to a server that is not probed for the current spec.<br />A Database whose Ready condition reports InvalidReference and names<br />another Database does not own the name that it shows here. The<br />operator never clears the field. Thus an owner whose server or<br />contract is gone keeps the logical database. Delete that Database to<br />release the name. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state. Ready holds the reason of a<br />failed pre-check (InvalidReference, MissingSecret,<br />ServerIdentityUnknown, ConnectionFailed). Otherwise it takes the status<br />and the reason of the BindingsReady condition, which also appears here. |  | Optional: \{\} <br /> |


#### DumpEnvSpec



DumpEnvSpec is environment that reaches the pg_dump container only.



_Appears in:_
- [DatabaseBackupSpec](#databasebackupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the pg_dump container. A<br />name that starts with PG or UPLOAD_ is reserved. The list is atomic. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources of the pg_dump container.<br />Each source needs a prefix that cannot make a PG* or UPLOAD_* name,<br />because the writer of the referenced object chooses its keys. |  | Optional: \{\} <br /> |


#### DumpPodSpec



DumpPodSpec configures the pod of the Job that dumps the logical database
of a relational cluster and uploads it to the backup bucket. It holds all
the settings that a backup can set for one run. The pod runs the dump and
then the upload, so one resource block sizes both. It never names the
image. BackupDumpSpec gives the reason. The spec.pod of a DatabaseBackup and
of a DatabaseRestore has the same shape.



_Appears in:_
- [BackupDumpSpec](#backupdumpspec)
- [DatabaseBackupSpec](#databasebackupspec)
- [DatabaseRestoreSpec](#databaserestorespec)
- [LogicalBackupRDBMSSpec](#logicalbackuprdbmsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the dump pod. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the dump pod.<br />In the spec.dump of a LogicalBackupRDBMS, every name that starts with<br />PG or UPLOAD_ is reserved, and the API server refuses it. A PG* name is<br />connection policy, because libpq reads PGHOSTADDR, PGSERVICE,<br />PGOPTIONS, and more. UPLOAD_* is the upload contract. The variables of<br />a backup reach only the dump container, never the upload container.<br />Cloud SDKs read endpoint, proxy, and configuration variables from the<br />environment, and the author of a backup must not change where the dump<br />goes.<br />In the spec.backup.dump of the cluster, no name is reserved, and the<br />variables reach every container. The cluster owner sets the connection<br />policy, PGSSLMODE included. The same holds for the spec.pod of a<br />DatabaseBackup and of a DatabaseRestore.<br />Unlike the extraEnv of a workload, this list is atomic. One field<br />manager owns the whole list, because no extension adds entries to a<br />dump pod. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources of the dump pod. In the<br />spec.dump of a LogicalBackupRDBMS, every source needs a prefix that<br />cannot make a PG* or UPLOAD_* name. The writer of the referenced object<br />chooses its keys. As with ExtraEnv, the sources of a<br />backup reach only the dump container. The block of the cluster and the<br />spec.pod of a DatabaseBackup or a DatabaseRestore need no prefix, and<br />their sources reach every container. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the dump pod. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the dump pod. A service mesh<br />sidecar keeps running after the dump finishes, and the Job does not<br />complete. Set the injection annotation of the mesh to false here. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the dump pod. When set,<br />it replaces the block of a preset, with no merge. |  | Optional: \{\} <br /> |
| `scratchVolume` _[ScratchVolumeSpec](#scratchvolumespec)_ | ScratchVolume is where the pod writes the dump before the upload. When<br />set, it replaces the block of a preset, with no merge. The dump pod<br />runs with fsGroup 999, the postgres group. Thus pg_dump can write to a<br />volume that a storage class gives with the root owner. |  | Optional: \{\} <br /> |
| `activeDeadlineSeconds` _integer_ | ActiveDeadlineSeconds is the number of seconds that the dump Job can<br />run before it fails, counted from its start. When the dump block that<br />applies does not set it, the Job gets 86400 (24 hours). In the block of<br />the cluster, an unset value takes the value of the preset. The<br />spec.dump of a LogicalBackupRDBMS replaces the block of the cluster, so<br />an unset value there gives 86400, not the value of the cluster. An unset<br />value in the spec.pod of a DatabaseBackup or a DatabaseRestore also<br />gives 86400.<br />The default is large, so that a very large dump can complete. The Job<br />always has a deadline. A pod that cannot start uses no retry, so<br />without a deadline a broken Job stays active for the life of the<br />backup. A lower value fails a stuck dump sooner. A higher value gives a<br />long dump the time that it needs. |  | Minimum: 1 <br />Optional: \{\} <br /> |


#### Endpoint



Endpoint is one route that a resource needs: a path on the external URL
and the Service and port that serve it.



_Appears in:_
- [CamundaClusterStatus](#camundaclusterstatus)
- [CamundaManagementClusterStatus](#camundamanagementclusterstatus)
- [CamundaOptimizeStatus](#camundaoptimizestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name identifies the route, for example operate or grpc. |  |  |
| `service` _string_ | Service is the name of a Service in the namespace of the resource. |  |  |
| `port` _integer_ | Port is the port of the Service. |  |  |
| `pathPrefix` _string_ | PathPrefix is the path that the route matches. It is empty for gRPC. |  | Optional: \{\} <br /> |
| `protocol` _[EndpointProtocol](#endpointprotocol)_ | Protocol is HTTP or GRPC. |  | Enum: [HTTP GRPC] <br /> |


#### EndpointProtocol

_Underlying type:_ _string_

EndpointProtocol is the protocol of a route.

_Validation:_
- Enum: [HTTP GRPC]

_Appears in:_
- [Endpoint](#endpoint)

| Field | Description |
| --- | --- |
| `HTTP` | EndpointProtocolHTTP is a route for HTTP traffic, matched by path prefix.<br /> |
| `GRPC` | EndpointProtocolGRPC is a route for gRPC traffic. It has no path prefix.<br /> |


#### ExternalKeycloakSpec



ExternalKeycloakSpec connects Management Identity to a Keycloak that you
run.



_Appears in:_
- [IdentityProviderSpec](#identityproviderspec)
- [ManagementIdentityProvider](#managementidentityprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | URL is the URL of Keycloak, with the /auth path when Keycloak has one.<br />Management Identity uses this URL, so it must resolve from inside the<br />Kubernetes cluster.<br />The operator appends /realms/&lt;realm&gt; to this URL, so the URL has no<br />query and no fragment. The URL is also in the annotations of the Lease<br />that claims the realm, so its length has a limit.<br />The URL has no user and no password. The operator does not support a<br />Keycloak behind a proxy that needs basic authentication. |  | MaxLength: 2048 <br /> |
| `realm` _string_ | Realm is the realm that Management Identity creates and uses. Empty<br />means camunda-platform. The realm is part of the issuer, the token, and<br />the JWKS URLs that Management Identity builds. Thus it holds only<br />letters, digits, dots, hyphens, and underscores, and its length has a<br />limit, as the URL has. |  | MaxLength: 255 <br />Optional: \{\} <br /> |
| `adminCredentialsSecretRef` _[LocalCredentialsSecretRef](#localcredentialssecretref)_ | AdminCredentialsSecretRef names the Secret with the Keycloak<br />administrator credentials. Management Identity uses them to create the<br />realm, the clients, and the initial administrator. |  |  |
| `caBundleSecretRef` _[LocalSecretKeyRef](#localsecretkeyref)_ | CABundleSecretRef names the Secret key that holds the certificate<br />authority of Keycloak, in PEM form. The operator signs in to Keycloak to<br />register the login callbacks of Optimize. It then trusts this authority<br />and the trust store of its own image. Set it when a public authority did<br />not sign the certificate of Keycloak. It is valid only with an https<br />url. |  | Optional: \{\} <br /> |


#### FileSecretStoreSpec



FileSecretStoreSpec is a store of secrets in Kubernetes Secrets.



_Appears in:_
- [SecretStoreSpec](#secretstorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretRefs` _[LocalSecretRef](#localsecretref) array_ | SecretRefs names the Secrets, in the namespace of the cluster, that<br />hold the secrets. Each key of a Secret is one secret: the key is the<br />name of the secret, and the value is its value. Camunda resolves only<br />a name of letters, digits, _ and -, so a key such as api.key does not<br />resolve. A missing Secret sets Ready to False with reason<br />MissingSecret. A key that two listed Secrets hold sets Ready to False<br />with reason InvalidReference. A changed value takes effect without a<br />restart of the pods. It arrives after the kubelet updates the files of<br />the pod and after the cache ttl. |  | MaxItems: 16 <br />MinItems: 1 <br /> |


#### GCPSecretStoreSpec



GCPSecretStoreSpec is a store in GCP Secret Manager.



_Appears in:_
- [SecretStoreSpec](#secretstorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `projectId` _string_ | ProjectID is the GCP project that holds the secrets. When it is not<br />set, Camunda takes the default project of the application default<br />credentials, for example from the GKE metadata server. Without one,<br />the pods fail to start. |  | Pattern: `\S` <br />Optional: \{\} <br /> |
| `pathPrefix` _string_ | PathPrefix is put in front of each secret name to form the GCP secret<br />ID, with no separator added. GCP secret IDs allow letters, digits, _<br />and - only, so use a prefix such as camunda-. |  | MaxLength: 255 <br />Pattern: `^[a-zA-Z0-9_-]*$` <br />Optional: \{\} <br /> |
| `endpoint` _string_ | Endpoint replaces the global Secret Manager endpoint, for example<br />with a regional endpoint such as<br />secretmanager.europe-west1.rep.googleapis.com:443. |  | Pattern: `\S` <br />Optional: \{\} <br /> |
| `containerSecretId` _string_ | ContainerSecretID names one GCP secret whose value is a flat JSON<br />object. Each key of the object is one secret. PathPrefix applies to<br />this ID too, and the two together are at most 255 characters. |  | MaxLength: 255 <br />Pattern: `^[a-zA-Z0-9_-]*$` <br />Optional: \{\} <br /> |


#### GCSCredentials



GCSCredentials holds the static key of a GCS bucket.



_Appears in:_
- [GCSStorageAuth](#gcsstorageauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretRef` _[LocalSecretKeyRef](#localsecretkeyref)_ | SecretRef names the Secret key that holds the service-account JSON<br />key. |  |  |


#### GCSStorage



GCSStorage describes a Google Cloud Storage bucket.



_Appears in:_
- [ObjectStorageConfigSpec](#objectstorageconfigspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `bucketName` _string_ | BucketName is the name of the bucket, as storage client SDKs use it. |  | MinLength: 1 <br /> |
| `basePath` _string_ | BasePath is the key prefix under which consumers write objects,<br />without leading or trailing slashes. Empty means the bucket root. |  | Pattern: `^[^/]+(/[^/]+)*$` <br />Optional: \{\} <br /> |
| `auth` _[GCSStorageAuth](#gcsstorageauth)_ | Auth selects how consumers authenticate. An absent block means<br />workload identity through the ServiceAccount. | \{ type:workloadIdentity \} | Optional: \{\} <br /> |


#### GCSStorageAuth



GCSStorageAuth selects how consumers authenticate against a GCS bucket.



_Appears in:_
- [GCSStorage](#gcsstorage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ObjectStorageAuthType](#objectstorageauthtype)_ | Type is the authentication choice. Defaults to workloadIdentity. | workloadIdentity | Enum: [workloadIdentity credentials] <br />Optional: \{\} <br /> |
| `workloadIdentity` _[GCSWorkloadIdentity](#gcsworkloadidentity)_ | WorkloadIdentity names the trusted principal. It is valid only with<br />type workloadIdentity. With an empty or absent block, the operator adds<br />no annotation. The identity must then be bound on the cloud side, for<br />example with Workload Identity Federation for GKE. |  | Optional: \{\} <br /> |
| `credentials` _[GCSCredentials](#gcscredentials)_ | Credentials is a static service-account key. Required with type<br />credentials. Forbidden with other types. |  | Optional: \{\} <br /> |


#### GCSWorkloadIdentity



GCSWorkloadIdentity names the Google principal that the bucket trusts. With
an empty block, the operator adds no annotation to the ServiceAccount of the
consumer. The identity must then be bound on the cloud side, for example
with Workload Identity Federation for GKE.



_Appears in:_
- [GCSStorageAuth](#gcsstorageauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serviceAccountEmail` _string_ | ServiceAccountEmail is the Google service account that consumers<br />impersonate. When set, the operator puts it in the<br />iam.gke.io/gcp-service-account annotation of a ServiceAccount that it<br />creates for the consumer. On an existing ServiceAccount, add the<br />annotation yourself. |  | Optional: \{\} <br /> |


#### GatewayBinding



GatewayBinding is the published in-cluster address of the client APIs of a
cluster. A client library takes the gRPC address as a host and a port, and
the REST address as a base URL. Each field holds the form that a client
takes.



_Appears in:_
- [CamundaClusterStatus](#camundaclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `grpcEndpoint` _string_ | GRPCEndpoint is the host and the port of the gRPC API, for example<br />my-cluster-gateway.my-cluster-ns.svc:26500. |  |  |
| `restEndpoint` _string_ | RESTEndpoint is the base URL of the orchestration cluster REST API, for<br />example http://my-cluster-gateway.my-cluster-ns.svc:8080. |  |  |


#### GatewaySpec



GatewaySpec configures the gateway.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `mode` _[ComponentMode](#componentmode)_ | Mode selects a Deployment of the unified binary (Standalone) or the<br />embedded gateway of the brokers (Embedded). Defaults to Standalone.<br />The workload fields have an effect only in Standalone mode. The<br />exception is extraEnv and extraEnvFrom: in Embedded mode, they apply to<br />the brokers. |  | Enum: [Standalone Embedded] <br />Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas is the number of pods of this process. Defaults to 1. On a<br />CamundaCluster it has no effect on an embedded web application. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the container of this process. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. On a CamundaCluster, an entry here wins over a top-level entry<br />with the same name. The entries of an embedded web application apply to<br />its host process.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the pods of this process. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the pods of this process. In a<br />CamundaCluster, the keys camunda.io/config-hash and<br />camunda.io/service-account-hash belong to the operator, and a value for<br />them does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the pods of this process.<br />When set, it replaces all other scheduling blocks for this process, with<br />no merge. On a CamundaCluster, these are the top-level block and the<br />block of a preset. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many pods of this process the drain of a<br />node can stop at the same time. By default, a process with two or more<br />replicas loses at most one pod at a time. It has no effect on an<br />embedded web application, and none on the importer of a CamundaOptimize,<br />which runs one pod. |  | Optional: \{\} <br /> |


#### HubMigrationPhase

_Underlying type:_ _string_

HubMigrationPhase is the step that the move of a management plane from Web
Modeler to Hub has reached.

_Validation:_
- Enum: [Quiesced Migrating Completed]

_Appears in:_
- [HubStatus](#hubstatus)

| Field | Description |
| --- | --- |
| `Quiesced` | HubMigrationQuiesced means that no Hub pod runs, and that Hub waits for<br />a backup of the database, or for its first migration pod.<br /> |
| `Migrating` | HubMigrationMigrating means that one Hub pod migrates the database. The<br />operator does not roll the migration back.<br /> |
| `Completed` | HubMigrationCompleted means that Hub serves from its database. The<br />migration does not run again while migratedDatabases lists it.<br /> |


#### HubSpec



HubSpec configures Camunda Hub. Hub runs as two workloads: the restapi
process and the websockets process.



_Appears in:_
- [CamundaManagementClusterSpec](#camundamanagementclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the Hub version, as a full semantic version. The operator<br />refuses a version below 8.10.0 and a version whose minor it does not<br />support. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Hub. Hub builds its login<br />redirects and the links in its notification emails from it. |  |  |
| `websocketsExternalUrl` _string_ | WebsocketsExternalURL is the URL where browsers reach the websockets<br />process. Hub sends live updates through it. |  |  |
| `databaseConfigRef` _string_ | DatabaseConfigRef names the DatabaseConfig of the Hub database, in the<br />namespace of this resource. Hub needs its own PostgreSQL database. |  | MinLength: 1 <br /> |
| `mail` _[WebModelerMailSpec](#webmodelermailspec)_ | Mail configures the SMTP server that Hub sends notifications through.<br />Hub does not start without mail.fromAddress. |  |  |
| `serviceAccount` _[ServiceAccountSpec](#serviceaccountspec)_ | ServiceAccount gives the Hub pods a ServiceAccount of their own. When<br />unset, they run under spec.serviceAccount. When set, they run under<br />&lt;name&gt;-hub, or under name, and they do not get the access that a plugin<br />grants to the account of spec.serviceAccount. The name default needs<br />create false. |  | Optional: \{\} <br /> |
| `restapi` _[WorkloadSpec](#workloadspec)_ | Restapi configures the workload of the restapi process. |  | Optional: \{\} <br /> |
| `websockets` _[WorkloadSpec](#workloadspec)_ | Websockets configures the workload of the websockets process. |  | Optional: \{\} <br /> |


#### HubStatus



HubStatus records the move of a management plane from Web Modeler to Hub.



_Appears in:_
- [CamundaManagementClusterStatus](#camundamanagementclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ranWebModeler` _boolean_ | RanWebModeler reports that the plane ran Web Modeler. Hub then starts on<br />a database with no completed migration only after a confirmed backup. |  | Optional: \{\} <br /> |
| `migration` _[HubMigrationPhase](#hubmigrationphase)_ | Migration is the step that the move to migrationDatabaseAddress has<br />reached. |  | Enum: [Quiesced Migrating Completed] <br />Optional: \{\} <br /> |
| `migrationDatabaseAddress` _string_ | MigrationDatabaseAddress is the database that migration and the backup<br />annotation belong to, as &lt;host&gt;:&lt;port&gt;/&lt;database&gt;, or as the reference<br />that Hub reads its datasource URL from. |  | Optional: \{\} <br /> |
| `interruptedDatabases` _string array_ | InterruptedDatabases are the databases whose migration stopped before it<br />completed, because Hub moved to another database or left the plane,<br />oldest first. Keep their backups from before the migration. Running Web<br />Modeler clears the list. Beyond 16 databases, the oldest one is dropped. |  | MaxItems: 16 <br />Optional: \{\} <br /> |
| `migratedDatabases` _string array_ | MigratedDatabases are the databases that a migration completed on since<br />Web Modeler last ran, oldest first. Hub starts on one of them without a<br />migration. Beyond 16 databases, the oldest one is dropped, and Hub<br />migrates it again when it returns to it. |  | MaxItems: 16 <br />Optional: \{\} <br /> |


#### IdentityAdminSpec



IdentityAdminSpec names the first administrator of the management plane.
Management Identity reads it only on the first start and stores the result
in its database.

In the oidc mode, the administrator is a claim of the tokens that the
provider issues. Set claimName and claimValue. A later change of the claim
shows ImmutableAfterStart. In the two Keycloak modes, the administrator is
the first Keycloak user. Set username. A later change creates a second
user, and the first user keeps its access.



_Appears in:_
- [IdentityOverrides](#identityoverrides)
- [IdentitySpec](#identityspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `claimName` _string_ | ClaimName is the token claim that identifies the administrator, for<br />example oid or sub. Set it in the oidc mode. The operator records the<br />claim as &lt;claimName&gt;=&lt;claimValue&gt; and splits it at the first equals<br />sign. Thus the name cannot hold an equals sign. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `claimValue` _string_ | ClaimValue is the value of the claim for the administrator.<br />Set it in the oidc mode. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `username` _string_ | Username is the name of the first Keycloak user. Set it in the keycloak<br />and the externalKeycloak modes. Management Identity creates the user on<br />its first start. A later change of this field creates a second user and<br />does not rename the first user. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `passwordSecretRef` _[LocalSecretKeyRef](#localsecretkeyref)_ | PasswordSecretRef names the Secret key that holds the password of the<br />first Keycloak user. The operator generates a password when this is<br />unset. |  | Optional: \{\} <br /> |
| `email` _string_ | Email is the email address of the first Keycloak user. Web Modeler<br />needs an address for every person who signs in. Thus it is required<br />when webModeler is set in a Keycloak mode. |  | MinLength: 3 <br />Optional: \{\} <br /> |


#### IdentityProviderSpec



IdentityProviderSpec holds one of the three identity provider modes.



_Appears in:_
- [CamundaManagementClusterSpec](#camundamanagementclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `keycloak` _[ManagedKeycloakSpec](#managedkeycloakspec)_ | Keycloak runs Keycloak through the Keycloak Operator. The Keycloak<br />Operator must be installed on the Kubernetes cluster. |  | Optional: \{\} <br /> |
| `externalKeycloak` _[ExternalKeycloakSpec](#externalkeycloakspec)_ | ExternalKeycloak connects Management Identity to a Keycloak that you<br />run. Management Identity still creates the realm, the clients, and the<br />initial administrator in it. |  | Optional: \{\} <br /> |
| `oidc` _[ManagementOIDCSpec](#managementoidcspec)_ | OIDC connects Management Identity to the identity provider of the<br />referenced CamundaPlatformConfig. |  | Optional: \{\} <br /> |


#### IdentitySpec



IdentitySpec configures Management Identity.

The operator owns the Keycloak URL and the realm of the container. Both
come from spec.identityProvider, so the API server refuses an extraEnv
entry for KEYCLOAK_URL or KEYCLOAK_REALM. In a Keycloak mode, this
management plane claims the realm that they name. With an override,
Management Identity writes the login callbacks of Optimize to another
realm. status.callbackRealm does not name that realm, the operator does
not remove the callbacks from it, and another management plane can hold
it.



_Appears in:_
- [CamundaManagementClusterSpec](#camundamanagementclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the Management Identity version, as a full semantic version.<br />The operator refuses a version whose minor it does not support. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Management Identity.<br />Identity registers it as the redirect URI of its own client. Identity<br />serves under the path of this URL, so it can share one host with<br />Keycloak, Console, and Web Modeler. A URL with a path other than "/"<br />must use https, because Camunda requires https for Identity under a<br />path. |  |  |
| `databaseConfigRef` _string_ | DatabaseConfigRef names the DatabaseConfig of the Management Identity<br />database, in the namespace of this resource. Identity needs its own<br />PostgreSQL database. |  | MinLength: 1 <br /> |
| `serviceAccount` _[ServiceAccountSpec](#serviceaccountspec)_ | ServiceAccount gives the Management Identity pods a ServiceAccount of their own.<br />When unset, they run under spec.serviceAccount. When set, they run<br />under &lt;name&gt;-identity, or under name, and they do not get the access that a<br />plugin grants to the account of spec.serviceAccount. The name default<br />needs create false. |  | Optional: \{\} <br /> |
| `admin` _[IdentityAdminSpec](#identityadminspec)_ | Admin names the first administrator of the management plane. |  |  |
| `replicas` _integer_ | Replicas is the number of pods of this process. Defaults to 1. On a<br />CamundaCluster it has no effect on an embedded web application. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the container of this process. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. On a CamundaCluster, an entry here wins over a top-level entry<br />with the same name. The entries of an embedded web application apply to<br />its host process.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the pods of this process. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the pods of this process. In a<br />CamundaCluster, the keys camunda.io/config-hash and<br />camunda.io/service-account-hash belong to the operator, and a value for<br />them does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the pods of this process.<br />When set, it replaces all other scheduling blocks for this process, with<br />no merge. On a CamundaCluster, these are the top-level block and the<br />block of a preset. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many pods of this process the drain of a<br />node can stop at the same time. By default, a process with two or more<br />replicas loses at most one pod at a time. It has no effect on an<br />embedded web application, and none on the importer of a CamundaOptimize,<br />which runs one pod. |  | Optional: \{\} <br /> |


#### ImagesSpec



ImagesSpec sets the default container repositories. Use lowercase names
without a tag or digest, for example mirror.example.com/camunda/optimize.
An unset field keeps the built-in repository. A matching release pin
takes precedence.



_Appears in:_
- [CamundaPlatformConfigSpec](#camundaplatformconfigspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `camunda` _string_ | Camunda is the image of the orchestration cluster processes. Defaults<br />to camunda/camunda. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `connectors` _string_ | Connectors is the image of the connectors runtime. Defaults to<br />camunda/connectors-bundle. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `optimize` _string_ | Optimize is the image of Optimize. Defaults to camunda/optimize. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `identity` _string_ | Identity is the image of Management Identity. Defaults to<br />camunda/identity. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `console` _string_ | Console is the image of Console. Defaults to camunda/console. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `webModelerRestapi` _string_ | WebModelerRestapi is the image of the Web Modeler restapi process.<br />Defaults to camunda/web-modeler-restapi. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `webModelerWebsockets` _string_ | WebModelerWebsockets is the image of the Web Modeler websockets<br />process. Defaults to camunda/web-modeler-websockets. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `hubRestapi` _string_ | HubRestapi is the image of the Hub restapi process. Defaults to<br />camunda/hub. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `hubWebsockets` _string_ | HubWebsockets is the image of the Hub websockets process. Defaults to<br />camunda/hub-websockets. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `keycloak` _string_ | Keycloak is the image of the Keycloak that the operator runs. Defaults<br />to camunda/keycloak. |  | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |


#### KeycloakRealmTarget



KeycloakRealmTarget is one Keycloak realm and how the operator signs in to
it. Two targets name the same realm when their url and their realm are
equal. Their administrators and certificate authorities can differ.



_Appears in:_
- [CamundaManagementClusterStatus](#camundamanagementclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `url` _string_ | URL is the URL of Keycloak that the operator uses, with the /auth path<br />when Keycloak has one. |  |  |
| `realm` _string_ | Realm is the Keycloak realm. |  |  |
| `adminCredentialsSecretRef` _[LocalCredentialsSecretRef](#localcredentialssecretref)_ | AdminCredentialsSecretRef names the Secret with the Keycloak<br />administrator that the operator signs in with, in the namespace of this<br />resource. |  |  |
| `caBundleSecretRef` _[LocalSecretKeyRef](#localsecretkeyref)_ | CABundleSecretRef names the Secret key with the certificate authority of<br />Keycloak, in the namespace of this resource. It is absent when a public<br />authority signed the certificate of Keycloak. |  | Optional: \{\} <br /> |


#### LocalCredentialsSecretRef



LocalCredentialsSecretRef references a username and password pair in a
Secret in the namespace of the object that holds the reference. Every
namespaced kind uses it, so a reference never reaches the credentials of
another namespace.



_Appears in:_
- [DatabaseConfigSpec](#databaseconfigspec)
- [DatabaseServerConfigSpec](#databaseserverconfigspec)
- [ExternalKeycloakSpec](#externalkeycloakspec)
- [KeycloakRealmTarget](#keycloakrealmtarget)
- [ManagementAuth](#managementauth)
- [SearchConfigSpec](#searchconfigspec)
- [WebModelerMailSpec](#webmodelermailspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the Secret that holds the credentials. |  | MinLength: 1 <br /> |
| `usernameKey` _string_ | UsernameKey is the key in the Secret that holds the plaintext username. | username | MinLength: 1 <br />Optional: \{\} <br /> |
| `passwordKey` _string_ | PasswordKey is the key in the Secret that holds the plaintext password. | password | MinLength: 1 <br />Optional: \{\} <br /> |


#### LocalSecretKeyRef



LocalSecretKeyRef references one value in a Secret in the namespace of the
object that holds the reference. Every namespaced kind uses it, so a
reference never reaches the Secrets of another namespace.



_Appears in:_
- [AzureBlobCredentials](#azureblobcredentials)
- [ClusterAuthSpec](#clusterauthspec)
- [DatabaseServerConfigSpec](#databaseserverconfigspec)
- [ExternalKeycloakSpec](#externalkeycloakspec)
- [GCSCredentials](#gcscredentials)
- [IdentityAdminSpec](#identityadminspec)
- [KeycloakRealmTarget](#keycloakrealmtarget)
- [SearchConfigSpec](#searchconfigspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the Secret that holds the value. |  | MinLength: 1 <br /> |
| `key` _string_ | Key is the key in the Secret that holds the value. |  | MinLength: 1 <br /> |


#### LocalSecretRef



LocalSecretRef references a whole Secret in the namespace of the object
that holds the reference.



_Appears in:_
- [FileSecretStoreSpec](#filesecretstorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the Secret. |  | MinLength: 1 <br /> |


#### LogicalBackupPhase

_Underlying type:_ _string_

LogicalBackupPhase is the phase of a backup that runs one time. Completed
and Failed are final. To try again, create a new CR.

_Validation:_
- Enum: [Pending Running Completed Failed]

_Appears in:_
- [LogicalBackupRDBMSStatus](#logicalbackuprdbmsstatus)
- [LogicalBackupSearchStatus](#logicalbackupsearchstatus)

| Field | Description |
| --- | --- |
| `Pending` | LogicalBackupPending means that the backup did not start its work. A<br />pre-check did not pass yet, or another backup of the same cluster runs.<br /> |
| `Running` | LogicalBackupRunning means that the backup runs.<br /> |
| `Completed` | LogicalBackupCompleted means that the backup finished and a restore can<br />use it.<br /> |
| `Failed` | LogicalBackupFailed means that the backup failed. The message of the<br />Ready condition names the failed step.<br /> |


#### LogicalBackupRDBMS



LogicalBackupRDBMS is one backup of an orchestration cluster with
relational secondary storage. It is a dump of the whole logical database in
the backup bucket, with one Zeebe backup. Camunda calls the Zeebe log and
snapshots its "primary storage", and the exported relational data its
"secondary storage". A Zeebe backup is the backup of the primary storage
that Camunda writes to the backup bucket, on a request through the
management API. A restore reads the exporter position from the restored
dump and selects the Zeebe backups that match it. Thus the pair is a
complete restore point.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `LogicalBackupRDBMS` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[LogicalBackupRDBMSSpec](#logicalbackuprdbmsspec)_ | spec defines the desired state of LogicalBackupRDBMS |  | Required: \{\} <br /> |
| `status` _[LogicalBackupRDBMSStatus](#logicalbackuprdbmsstatus)_ | status defines the observed state of LogicalBackupRDBMS |  | Optional: \{\} <br /> |


#### LogicalBackupRDBMSSpec



LogicalBackupRDBMSSpec identifies the cluster to back up. It is immutable.
A backup runs one time. To try again, create a new CR.



_Appears in:_
- [LogicalBackupRDBMS](#logicalbackuprdbms)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clusterRef` _[ClusterRef](#clusterref)_ | ClusterRef references the CamundaCluster to back up. The cluster must<br />store its data in a relational database and have a backupStorageRef. |  | Required: \{\} <br /> |
| `dump` _[DumpPodSpec](#dumppodspec)_ | Dump replaces all the pod settings of the spec.backup.dump block of<br />the cluster for this backup. When unset, the settings of the cluster<br />apply. The two never merge. The image of the dump is not one of these<br />settings. The Job runs under the ServiceAccount of the cluster, so the<br />image always comes from the block of the cluster.<br />The environment has limits too. The extraEnv of a backup cannot set a<br />name that starts with PG or UPLOAD_, and the API server refuses such a<br />name. Every extraEnvFrom source needs a prefix that cannot make such a<br />name. libpq prefers PGHOSTADDR over the PGHOST of the Job. Without the<br />limit, a source can send the dump, with the credentials of the Job, to<br />another host. The API server accepts a source without a safe prefix.<br />The backup then stays Pending with reason InvalidReference, and its<br />dump never starts.<br />The environment of this block reaches only the dump container, never<br />the upload container. Cloud SDKs read endpoint, proxy, and<br />configuration variables from the environment, and a backup must not<br />change where its dump goes. The block of the cluster has no prefix<br />limit, and its environment reaches every container. |  | Optional: \{\} <br /> |


#### LogicalBackupRDBMSStatus



LogicalBackupRDBMSStatus is the observed state of one backup operation.



_Appears in:_
- [LogicalBackupRDBMS](#logicalbackuprdbms)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[LogicalBackupPhase](#logicalbackupphase)_ | Phase is the phase of the backup. Completed and Failed are final. |  | Enum: [Pending Running Completed Failed] <br />Optional: \{\} <br /> |
| `step` _[LogicalBackupRDBMSStep](#logicalbackuprdbmsstep)_ | Step is the current step of the backup. After an interruption, the<br />backup continues at this step. |  | Enum: [Dumping ZeebeBackup] <br />Optional: \{\} <br /> |
| `backupId` _integer_ | BackupID identifies the dump object in the bucket. The operator sets<br />it one time, when the backup leaves Pending. |  | Optional: \{\} <br /> |
| `databaseBackup` _string_ | DatabaseBackup names the DatabaseBackup that holds the dump of this<br />backup. It has the name of this backup, and this backup controls it.<br />Deleting this backup deletes the DatabaseBackup and its dump. |  | Optional: \{\} <br /> |
| `objectKey` _string_ | ObjectKey is the full key of the dump in the backup bucket:<br />&lt;basePath&gt;/&lt;namespace&gt;/_databases/&lt;databaseConfig&gt;/&lt;uid&gt;/database.dump.<br />It is the key that the DatabaseBackup recorded, and the uid is the<br />UID of that DatabaseBackup. It is set when the dump completed. |  | Optional: \{\} <br /> |
| `zeebeBackupId` _integer_ | ZeebeBackupID is the id of the Zeebe backup that the cluster generated<br />after the dump. It is unset until the operator requests that backup. |  | Optional: \{\} <br /> |
| `zeebeBackupRequestedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | ZeebeBackupRequestedAt is when the operator requested the Zeebe<br />backup. It limits how long the operator waits for the cluster to report<br />the backup. |  | Optional: \{\} <br /> |
| `workloadConfigHash` _string_ | WorkloadConfigHash records the configuration of Zeebe when the backup<br />started. It is the config hash of the Zeebe pod template. The backup<br />starts only after every Zeebe pod runs this template, and the template<br />uses the bucket of the backup storage contract. The operator compares<br />it with the current hash before it creates the DatabaseBackup and<br />before it requests the Zeebe backup. It compares again until the Zeebe<br />backup is final. Before the request, a different hash fails the backup<br />after the grace period. After the request, a different hash fails the<br />backup at once, also when the Zeebe backup completed. The generation<br />of the cluster is not sufficient, because a change of a referenced<br />object changes the hash but not the generation. |  | Optional: \{\} <br /> |
| `clusterUID` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | ClusterUID records the CamundaCluster of the backup. A cluster that is<br />deleted and created again with the same name is another cluster, with<br />other primary storage. If the UID of the cluster changes, the backup<br />fails. Thus a dump never pairs with the Zeebe backup of another<br />cluster. |  | Optional: \{\} <br /> |
| `version` _string_ | Version is the Camunda version of the cluster when the backup started,<br />as the management binding reported it. A restore sets this version on<br />its target, and it refuses a backup that recorded no version of the<br />form x.y.z. A restore can read the version only here,<br />because a suspended cluster has no management binding. The backup<br />starts only when Zeebe runs this version. After the Zeebe backup<br />request, a poll that finds Zeebe on another version fails the backup<br />at once with both versions in the message. |  | Optional: \{\} <br /> |
| `firstFailedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | FirstFailedAt is when a dependency of the running backup first stopped<br />resolving, or the management API first stopped answering. The grace<br />period starts at this time. It clears when the backup recovers. |  | Optional: \{\} <br /> |
| `bucketRef` _string_ | BucketRef records the ObjectStorageConfig that the backup writes<br />through, the backupStorageRef of the cluster at the start. The<br />DatabaseBackup writes the dump through this contract, and the Zeebe<br />backup must go to the same bucket. |  | Optional: \{\} <br /> |
| `bucketLocation` _string_ | BucketLocation records the storage type, the bucket, the base path,<br />and the endpoint of the ObjectStorageConfig at the start. The backup<br />fails when the DatabaseBackup wrote the dump to another location, or<br />when the contract points somewhere else before the Zeebe backup. |  | Optional: \{\} <br /> |
| `bucketGeneration` _integer_ | BucketGeneration is the generation of the recorded ObjectStorageConfig<br />when the backup started. It is information only. BucketLocation<br />decides whether a deletion can run. |  | Optional: \{\} <br /> |
| `storageSizes` _[LogicalBackupStorageSizes](#logicalbackupstoragesizes)_ | StorageSizes are the effective restore sizes that the operator<br />recorded when the backup started. The RDBMS kind records only the Zeebe<br />size. |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage tells why the backup failed. It is set with the Failed<br />phase. The Ready condition has the same message. |  | Optional: \{\} <br /> |
| `completionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletionTime is when the backup reached a final phase. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state. The Ready condition has the<br />phase as its reason, and its message names a failed step. For a<br />Pending backup, Ready has the reason of the check that holds it, and<br />the message explains that check. While the DatabaseBackup waits,<br />Ready has its reason, for example MissingSecret, MissingCredentials,<br />or DatabaseBusy, and a message that starts with<br />"DatabaseBackup &lt;name&gt;:". |  | Optional: \{\} <br /> |


#### LogicalBackupRDBMSStep

_Underlying type:_ _string_

LogicalBackupRDBMSStep is the current step of the backup. After an
interruption, the backup continues at this step.

_Validation:_
- Enum: [Dumping ZeebeBackup]

_Appears in:_
- [LogicalBackupRDBMSStatus](#logicalbackuprdbmsstatus)

| Field | Description |
| --- | --- |
| `Dumping` | StepDumping runs the Job that writes the logical database to the<br />backup bucket.<br /> |
| `ZeebeBackup` | StepZeebeBackup requests one Zeebe backup directly after the dump, so<br />that the two make one restore point. A Zeebe backup is the backup that<br />Camunda takes of its primary storage: the Zeebe log and snapshots.<br /> |


#### LogicalBackupRef



LogicalBackupRef references a completed logical backup in the namespace of
the restore. The reference never crosses a namespace. The kind of the
restore sets the kind of the backup, so the reference holds only a name.



_Appears in:_
- [DatabaseRestoreSource](#databaserestoresource)
- [LogicalRestoreRDBMSSpec](#logicalrestorerdbmsspec)
- [LogicalRestoreSearchSpec](#logicalrestoresearchspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the backup, in the namespace of this restore. |  | MinLength: 1 <br />Required: \{\} <br /> |


#### LogicalBackupSearch



LogicalBackupSearch is one backup of a CamundaCluster with
search engine secondary storage. The backup is one set under one backup ID:
the web-application indices, the exported Zeebe record indices, and the
Zeebe partitions. The cluster continues to run during the backup, with
exporting soft-paused. A restore reads a completed backup by its backup ID
and its recorded snapshot names.

When you delete the resource, the operator tries to delete the stored
backup data. The deletion waits while the cluster publishes no management
binding, for example while it is suspended. It also waits while the pinned
bucket points elsewhere. The operator removes the resource and can leave
the data when the cluster is gone or was created again. The same applies
when the pinned bucket is gone. It also applies when the management client
cannot be built and the backup holds no pause of exporting.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `LogicalBackupSearch` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[LogicalBackupSearchSpec](#logicalbackupsearchspec)_ | spec identifies the cluster to back up. It is immutable. A backup runs<br />one time. To try again, create a new resource. |  | Required: \{\} <br /> |
| `status` _[LogicalBackupSearchStatus](#logicalbackupsearchstatus)_ | status defines the observed state of the backup |  | Optional: \{\} <br /> |


#### LogicalBackupSearchSpec



LogicalBackupSearchSpec identifies the cluster to back up. The whole
spec is immutable. A backup runs one time. To try again, create a new
resource.



_Appears in:_
- [LogicalBackupSearch](#logicalbackupsearch)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clusterRef` _[ClusterRef](#clusterref)_ | ClusterRef references the CamundaCluster to back up, in the namespace<br />of this backup. Its secondary storage must be a search engine. |  | Required: \{\} <br /> |


#### LogicalBackupSearchStatus



LogicalBackupSearchStatus is the progress of the backup to a final
phase.



_Appears in:_
- [LogicalBackupSearch](#logicalbackupsearch)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[LogicalBackupPhase](#logicalbackupphase)_ | Phase is the phase of the backup. Completed and Failed are final. |  | Enum: [Pending Running Completed Failed] <br />Optional: \{\} <br /> |
| `step` _[LogicalBackupSearchStep](#logicalbackupsearchstep)_ | Step is the current step of the backup. After an interruption, the<br />backup continues at this step. |  | Enum: [PauseExporting BackupHistory SnapshotRecords BackupRuntime ResumeExporting] <br />Optional: \{\} <br /> |
| `backupId` _integer_ | BackupID identifies every part of the backup set: the web-application<br />snapshots, the record snapshot, and the partition backup. A restore<br />finds the set by this ID. |  | Optional: \{\} <br /> |
| `partitionsCount` _integer_ | PartitionsCount is the partition count of the cluster when the backup<br />started. A restore must match it. |  | Optional: \{\} <br /> |
| `storageSizes` _[LogicalBackupStorageSizes](#logicalbackupstoragesizes)_ | StorageSizes are the effective restore sizes. The operator computes<br />them when the backup starts. If a value is not available then, the<br />operator adds it later while exporting runs: before the pause, or after<br />the resume. It does not add a value while exporting is paused. Thus an<br />absent value can still appear later in the backup. |  | Optional: \{\} <br /> |
| `history` _[BackupPart](#backuppart)_ | History is the backup of the web-application indices. |  | Optional: \{\} <br /> |
| `records` _[BackupPart](#backuppart)_ | Records is the snapshot of the exported Zeebe record indices. |  | Optional: \{\} <br /> |
| `runtime` _[BackupPart](#backuppart)_ | Runtime is the backup of the Zeebe partitions. |  | Optional: \{\} <br /> |
| `historySnapshots` _string array_ | HistorySnapshots names the snapshots of the web-application indices.<br />The operator records the names as soon as the management API gives<br />them. Thus the deletion of the backup and a restore can find the<br />snapshots after the cluster is gone. |  | Optional: \{\} <br /> |
| `repository` _string_ | Repository records the snapshot repository of every part of the set.<br />The operator records it when the backup starts, and every later step<br />and the deletion use this name. Thus the whole set goes to one<br />repository, also when the storage contract changes its repository<br />during the backup. The deletion also goes to the correct repository. |  | Optional: \{\} <br /> |
| `storage` _[PinnedStorage](#pinnedstorage)_ | Storage records the search engine destination of the set: the storage<br />contract and its endpoint when the backup started. The repository name<br />alone does not identify a cluster. If the storage contract or the<br />endpoint changes during the backup, the step fails. The deletion never<br />runs against another cluster. |  | Optional: \{\} <br /> |
| `workloadConfigHash` _string_ | WorkloadConfigHash records the configuration of Zeebe when the backup<br />started. It is the config hash of the Zeebe pod template. The backup<br />starts only after the cluster runs its current spec. Zeebe must also<br />run the search engine endpoint, the snapshot repository, and the bucket<br />that the contracts of the cluster declare. Until the runtime backup is final, each step compares<br />the current hash with this value, after it reads the state of its part.<br />If the hash differs, the step fails at once. The generation of the cluster is not sufficient, because<br />a change of a referenced object changes the hash but not the generation. |  | Optional: \{\} <br /> |
| `clusterUID` _string_ | ClusterUID records the identity of the CamundaCluster of the backup. A<br />cluster that is deleted and created again with the same name is<br />another cluster. This backup never paused the exporting of the new<br />cluster. Every management call after the start compares the cluster<br />with this UID. If they differ, the backup ends and does not change the<br />new cluster. |  | Optional: \{\} <br /> |
| `version` _string_ | Version is the Camunda version of the cluster when the backup started,<br />as the management binding reported it. A restore compares it with the<br />version of its target. A search backup restores only to the<br />same version. A restore can read the version only here, because a<br />suspended cluster has no management binding. The backup starts only<br />when Zeebe runs this version. If a step finds Zeebe on another version<br />before the runtime backup is final, the step fails at once with both<br />versions in the message. |  | Optional: \{\} <br /> |
| `historyRequestedTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | HistoryRequestedTime is when the operator decided to request the<br />backup of the web-application indices. The operator writes it before<br />it sends the request, so the decision stays after a lost response or a<br />restart. It shows that this backup intended to send the request. It<br />does not prove that a history backup with this ID belongs to this<br />backup. |  | Optional: \{\} <br /> |
| `historyAcceptedTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | HistoryAcceptedTime is when the cluster accepted the history backup<br />request of this backup. Only this field shows that the history backup<br />with this ID belongs to this backup. If such a history backup exists<br />without this field, the step fails, and the operator does not delete<br />its snapshots. A crash between the request and the write of this field<br />fails the backup. The cluster can then keep a history backup with this<br />ID, which you remove manually. |  | Optional: \{\} <br /> |
| `runtimeRequestedTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | RuntimeRequestedTime is when the operator decided to request the<br />runtime backup. The operator writes it before it sends the request, so<br />the decision stays after a lost response or a restart. It shows that<br />this backup intended to send the request. It does not prove that a<br />runtime backup with this ID belongs to this backup. |  | Optional: \{\} <br /> |
| `runtimeAcceptedTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | RuntimeAcceptedTime is when the cluster accepted the runtime backup<br />request of this backup. Only this field shows that the runtime backup<br />with this ID belongs to this backup. A runtime backup can exist without<br />this field. It happens after a lost response, or a partial take that<br />the cluster answered 503 or 409, or when another client used the ID<br />first. After a partial take, the backup sends the request again, as<br />runtimeUnavailableSince describes. In each other case the step fails,<br />and the operator does not delete that runtime backup. A crash between<br />the request and the write of this field fails the backup. The cluster<br />can then keep such a runtime backup, which you remove manually.<br />The cluster registers the backup some time after it accepts it. For a<br />short grace period after this time, the operator waits for an absent<br />backup. After the grace period, an absent backup fails the step. |  | Optional: \{\} <br /> |
| `runtimeUnavailableSince` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | RuntimeUnavailableSince is when the cluster first answered the runtime<br />backup request of this backup with 503, or with 409 while it scales.<br />Some partitions can take the backup before such an answer. While this<br />field is set, the operator sends the request again for a runtime backup<br />with this ID that it never saw accepted. The cluster accepts the request<br />when no partition holds a higher ID. |  | Optional: \{\} <br /> |
| `unreachableSince` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | UnreachableSince is when a step first failed to reach its endpoint,<br />the management API or the search engine. A first answer of the management<br />API that it cannot take the call now also sets it. Exporting can be<br />paused during every step, so the retries have a time limit. After the<br />limit, the step fails, and the backup resumes exporting. The field<br />clears when all calls succeed again. |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage names the failed step and its error. The operator<br />records it when a step fails and exporting must still resume. Thus the<br />final condition shows the reason after the resume. |  | Optional: \{\} <br /> |
| `resumeStartedTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | ResumeStartedTime is the start of the resume deadline. Only the time<br />of active resume attempts counts against the deadline. A time in which<br />the backup waits, for example for a suspended cluster or an<br />unpublished binding, moves the start forward and does not count. The<br />value stays after a restart of the operator. |  | Optional: \{\} <br /> |
| `lastResumeAttemptTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | LastResumeAttemptTime is when the last resume attempt ended. The time<br />from it to the start of the next attempt decides whether the start of<br />the deadline moves. The time inside an attempt always counts. |  | Optional: \{\} <br /> |
| `terminalReason` _string_ | TerminalReason is the Ready reason that the operator recorded when the<br />backup reached its final phase: Completed, Failed, or ResumeFailed. |  | Optional: \{\} <br /> |
| `resumeFailureMessage` _string_ | ResumeFailureMessage is the last error of the resume of exporting,<br />when the backup stopped the attempts. A backup that failed a step and<br />then failed to resume reports this field and FailureMessage. |  | Optional: \{\} <br /> |
| `completionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletionTime is when the backup reached a final phase. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state. The Ready condition shows the<br />backup with the reasons Progressing, Completed, Failed, ResumeFailed,<br />ClusterSuspended, BackupInProgress, StorageTypeMismatch,<br />InvalidReference, MissingSecret, and ConnectionFailed. |  | Optional: \{\} <br /> |


#### LogicalBackupSearchStep

_Underlying type:_ _string_

LogicalBackupSearchStep is the current step of the backup. After a
crash or a restart of the operator, the backup continues at this step.
The request to pause exporting can be sent again after a restart.

_Validation:_
- Enum: [PauseExporting BackupHistory SnapshotRecords BackupRuntime ResumeExporting]

_Appears in:_
- [LogicalBackupSearchStatus](#logicalbackupsearchstatus)

| Field | Description |
| --- | --- |
| `PauseExporting` |  |
| `BackupHistory` |  |
| `SnapshotRecords` |  |
| `BackupRuntime` |  |
| `ResumeExporting` |  |


#### LogicalBackupStorageSizes



LogicalBackupStorageSizes are the effective restore sizes of the
components that hold storage. The operator records them when a backup
starts, so that a restore can create volumes of the correct size. A value
that the operator cannot compute stays unset. A search backup can add a
missing value later, while exporting runs. The RDBMS kind never sets
Search, because it does not back up the data of a search engine.



_Appears in:_
- [LogicalBackupRDBMSStatus](#logicalbackuprdbmsstatus)
- [LogicalBackupSearchStatus](#logicalbackupsearchstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `search` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#quantity-resource-api)_ | Search is the effective restore size of one data volume of the search<br />engine. |  | Optional: \{\} <br /> |
| `zeebe` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#quantity-resource-api)_ | Zeebe is the effective restore size of one broker data volume. |  | Optional: \{\} <br /> |


#### LogicalRestorePhase

_Underlying type:_ _string_

LogicalRestorePhase is the phase of a logical restore that runs one time.
Completed and Failed are final. To try again, create a new resource. Both
logical restore kinds use it, because their phases are the same.

_Validation:_
- Enum: [Pending ValidatingCompatibility RestoringSecondaryStorage RestoringPrimaryStorage Completed Failed]

_Appears in:_
- [LogicalRestoreRDBMSStatus](#logicalrestorerdbmsstatus)
- [LogicalRestoreSearchStatus](#logicalrestoresearchstatus)

| Field | Description |
| --- | --- |
| `Pending` | LogicalRestorePending means that the restore did not start its work. A<br />pre-check stops it: the target cluster runs, another operation holds<br />the cluster, or the backup is not completed.<br /> |
| `ValidatingCompatibility` | LogicalRestoreValidatingCompatibility means that the operator compares<br />the backup with the target. It compares the storage type, the backup<br />bucket, the Camunda version, and, on a search restore, the<br />partition count.<br /> |
| `RestoringSecondaryStorage` | LogicalRestoreRestoringSecondaryStorage means that the operator writes<br />the backup into the secondary storage of the target.<br /> |
| `RestoringPrimaryStorage` | LogicalRestoreRestoringPrimaryStorage means that the operator created<br />the broker data volumes again and runs the restore application on them.<br /> |
| `Completed` | LogicalRestoreCompleted means that the restore finished. The operator<br />removes the Jobs of the brokers, so their pods release the broker data<br />volumes. It removes the suspension that it applied, so the target runs<br />again, unless its owner suspended it.<br /> |
| `Failed` | LogicalRestoreFailed means that the restore failed. The Ready condition<br />names the failed phase. The operator keeps the Jobs of the brokers,<br />because their logs show the cause. Thus a restore that reached<br />RestoringPrimaryStorage holds the broker data volumes until you delete<br />it. A restore that failed in an earlier phase records no Job in<br />PrimaryJobNames and holds no broker volume.<br /> |


#### LogicalRestoreRDBMS



LogicalRestoreRDBMS restores one completed LogicalBackupRDBMS into one
suspended CamundaCluster. The operator writes the dump into the logical
database of the target with pg_restore. Then it gives the brokers empty
data volumes and runs the Camunda restore application on them, one time
for each broker.

The restore prepares the target itself. It suspends the target, waits for
its brokers to stop, and sets spec.version to the Camunda version of the
backup. When it completes, it removes the suspension, but only a
suspension that it applied itself. A failed restore leaves the target
suspended. A restore that somebody deletes while it runs also leaves the
target suspended. Empty or half-written broker volumes cause more damage
under running brokers.

The restore keeps spec.version, with the field manager
camunda-operator/restore-version. The target runs the version of the
backup until another manager takes over or removes that field. A manifest
without spec.version does not change it, because server-side apply
removes a field only for the manager that set it. Thus a target of a newer
minor stays on the minor of the backup, and the owner must upgrade it
again.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `LogicalRestoreRDBMS` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[LogicalRestoreRDBMSSpec](#logicalrestorerdbmsspec)_ | spec names the backup to read and the cluster to restore into. It is<br />immutable. A restore runs one time. To try again, create a new<br />resource. |  | Required: \{\} <br /> |
| `status` _[LogicalRestoreRDBMSStatus](#logicalrestorerdbmsstatus)_ | status defines the observed state of the restore |  | Optional: \{\} <br /> |


#### LogicalRestoreRDBMSSpec



LogicalRestoreRDBMSSpec names the backup to restore and the cluster to
restore into. The whole spec is immutable. A restore runs one time. To try
again, create a new resource.



_Appears in:_
- [LogicalRestoreRDBMS](#logicalrestorerdbms)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `backupRef` _[LogicalBackupRef](#logicalbackupref)_ | BackupRef references the completed LogicalBackupRDBMS to restore from,<br />in the namespace of this restore. The DatabaseBackup that the backup<br />names in status.databaseBackup holds the dump, and it must exist and be<br />Completed. |  | Required: \{\} <br /> |
| `targetClusterRef` _[ClusterRef](#clusterref)_ | TargetClusterRef references the CamundaCluster to restore into. It<br />must name the cluster of the backup, because the restore application<br />reads the primary-storage backup under the prefix of that cluster. The<br />cluster must be suspended for the whole restore. |  | Required: \{\} <br /> |


#### LogicalRestoreRDBMSStatus



LogicalRestoreRDBMSStatus is the progress of the restore to a final phase.



_Appears in:_
- [LogicalRestoreRDBMS](#logicalrestorerdbms)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[LogicalRestorePhase](#logicalrestorephase)_ | Phase is the phase of the restore. After an interruption, the restore<br />continues at this phase. |  | Enum: [Pending ValidatingCompatibility RestoringSecondaryStorage RestoringPrimaryStorage Completed Failed] <br />Optional: \{\} <br /> |
| `backupId` _integer_ | BackupID is the id of the dump that the restore reads, as the backup<br />records it. The operator records it when the restore starts. Later<br />phases of the restore still read the backup resource, so keep it until<br />the restore completes. |  | Optional: \{\} <br /> |
| `backend` _string_ | Backend is the logical database that the restore writes, as the host,<br />the port, and the database name. The operator records it when the<br />restore starts. From then until the final phase, no other<br />CamundaCluster starts on this backend. The restore waits while its<br />target does not hold the backend. |  | Optional: \{\} <br /> |
| `contract` _string_ | Contract is the DatabaseServerConfig and the database name of Backend<br />when the restore started. When the DatabaseServerConfig moves to<br />another address, the restore still holds this contract. |  | Optional: \{\} <br /> |
| `databaseRestore` _string_ | DatabaseRestore names the DatabaseRestore that writes the dump of the<br />backup into the logical database of the target. It has the name of this<br />restore, and this restore controls it. |  | Optional: \{\} <br /> |
| `targetClusterUID` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | TargetClusterUID records the identity of the target cluster. A cluster<br />that is deleted and created again with the same name is another<br />cluster, and this restore does not apply to it. |  | Optional: \{\} <br /> |
| `brokers` _integer_ | Brokers is the broker count of the broker StatefulSet. The operator<br />records it before the restore deletes a volume. It sets how many<br />volumes the restore creates again and how many Jobs run. |  | Optional: \{\} <br /> |
| `primaryJobNames` _string array_ | PrimaryJobNames are the restore application Jobs, one for each broker,<br />in broker order. The operator records them before it creates the Jobs.<br />A completed restore removes these Jobs. The logs of these Jobs explain<br />a failed restore. |  | Optional: \{\} <br /> |
| `recreatedClaims` _string array_ | RecreatedClaims names the broker data claims that the restore deleted<br />and created again. Thus the restore does not delete a claim two times. |  | Optional: \{\} <br /> |
| `firstFailedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | FirstFailedAt is when a dependency of the running restore first stopped<br />resolving. The grace period starts at this time. The field can clear if<br />the dependency recovers before the restore deletes target indices or<br />records a recreated broker volume or a broker Job. After that point, the<br />field stays set, so a dependency that fails and recovers again and<br />again does not reset the grace period. |  | Optional: \{\} <br /> |
| `clusterSuspended` _boolean_ | ClusterSuspended records that this restore suspended its target<br />cluster. The restore removes that suspension when it reaches<br />Completed. A cluster that its owner suspended has no such record, so<br />it stays suspended. The cluster of a failed restore also stays<br />suspended. |  | Optional: \{\} <br /> |
| `terminalReason` _string_ | TerminalReason is the Ready reason that the operator recorded when the<br />restore reached its final phase. |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage names the failed phase and its error. The Ready<br />condition has the same message. |  | Optional: \{\} <br /> |
| `completionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletionTime is when the restore reached a final phase. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state of the restore. |  | Optional: \{\} <br /> |


#### LogicalRestoreSearch



LogicalRestoreSearch restores one completed
LogicalBackupSearch into one suspended CamundaCluster. It deletes
the Camunda indices of the target and restores every snapshot of the backup
into its search engine. Then it gives the brokers empty data volumes and
runs the Camunda restore application one time for each broker.

The restore prepares the target itself. It suspends the target, waits for
its brokers to stop, and sets spec.version to the Camunda version of the
backup. When it completes, it removes the suspension, but only a
suspension that it applied itself. A failed restore leaves the target
suspended. A restore that somebody deletes while it runs also leaves the
target suspended. Empty or half-written broker volumes cause more damage
under running brokers.

The restore keeps spec.version, with the field manager
camunda-operator/restore-version. The target runs the version of the
backup until another manager takes over or removes that field. A manifest
without spec.version does not change it, because server-side apply
removes a field only for the manager that set it. This applies also to a
target that gets its version from a release. The value of the restore wins
over the release until somebody removes the field.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `LogicalRestoreSearch` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[LogicalRestoreSearchSpec](#logicalrestoresearchspec)_ | spec names the backup to restore and the cluster to restore into. It<br />is immutable. A restore runs one time. To try again, create a new<br />resource. |  | Required: \{\} <br /> |
| `status` _[LogicalRestoreSearchStatus](#logicalrestoresearchstatus)_ | status defines the observed state of the restore |  | Optional: \{\} <br /> |


#### LogicalRestoreSearchSpec



LogicalRestoreSearchSpec names the backup to restore and the cluster
to restore into. The whole spec is immutable. A restore runs one time. To
try again, create a new resource.



_Appears in:_
- [LogicalRestoreSearch](#logicalrestoresearch)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `backupRef` _[LogicalBackupRef](#logicalbackupref)_ | BackupRef references the completed LogicalBackupSearch to<br />restore from, in the namespace of this restore. |  | Required: \{\} <br /> |
| `targetClusterRef` _[ClusterRef](#clusterref)_ | TargetClusterRef references the CamundaCluster to restore into. It<br />must name the cluster of the backup, because the restore application<br />reads the primary-storage backup under the prefix of that cluster. The<br />cluster must stay suspended for the whole restore. |  | Required: \{\} <br /> |


#### LogicalRestoreSearchStatus



LogicalRestoreSearchStatus is the progress of the restore to a
final phase.



_Appears in:_
- [LogicalRestoreSearch](#logicalrestoresearch)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[LogicalRestorePhase](#logicalrestorephase)_ | Phase is the phase of the restore. After an interruption, the restore<br />continues at this phase. |  | Enum: [Pending ValidatingCompatibility RestoringSecondaryStorage RestoringPrimaryStorage Completed Failed] <br />Optional: \{\} <br /> |
| `backupId` _integer_ | BackupID is the backup that the restore reads. The operator records it<br />when the restore starts. Later phases of the restore still read the<br />backup resource, so keep it until the restore completes. |  | Optional: \{\} <br /> |
| `backend` _string_ | Backend is the search engine that the restore writes, as the scheme,<br />the host, and the port. The operator records it when the restore<br />starts. From then until the final phase, and after it while<br />recoveryHeld is true, no other CamundaCluster starts on this backend.<br />The restore waits while its target does not hold the backend. |  | Optional: \{\} <br /> |
| `contract` _string_ | Contract is the SearchConfig that held the endpoint of<br />Backend when the restore started. When the endpoint of that contract<br />moves, the restore still holds this contract. |  | Optional: \{\} <br /> |
| `recoveryHeld` _boolean_ | RecoveryHeld is true while a failed or deleted restore keeps the<br />backend, because the search engine can still recover snapshots that the<br />restore asked for. While it is true, no other CamundaCluster starts on<br />the backend, and the target stays suspended. No other backup or restore<br />of the target starts. A deleted restore stays while it is true. It is<br />unset on a restore that was never held, and false when the hold ends. |  | Optional: \{\} <br /> |
| `recoveryUnknownSince` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | RecoveryUnknownSince is the start of the current period in which a held<br />restore cannot read the recovery from the search engine. If the recovery stays unknown for ten<br />minutes, the restore releases the backend. |  | Optional: \{\} <br /> |
| `repository` _string_ | Repository is the snapshot repository that the restore reads from, on<br />the search engine of the target. |  | Optional: \{\} <br /> |
| `restoredSnapshots` _string array_ | RestoredSnapshots names every snapshot that the restore asked<br />the search engine to restore. After the operator records the names, the<br />restore does not delete the indices again when it continues after an<br />interruption. |  | Optional: \{\} <br /> |
| `targetClusterUID` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | TargetClusterUID records the identity of the target cluster. A cluster<br />that is deleted and created again with the same name is another<br />cluster, and this restore does not apply to it. |  | Optional: \{\} <br /> |
| `brokers` _integer_ | Brokers is the broker count of the broker StatefulSet. The operator<br />records it before the restore deletes a volume. It sets how many<br />volumes the restore creates again and how many Jobs run. |  | Optional: \{\} <br /> |
| `primaryJobNames` _string array_ | PrimaryJobNames are the restore application Jobs, one for each broker,<br />in broker order. The operator records them before it creates the Jobs.<br />A completed restore removes these Jobs. The logs of these Jobs explain<br />a failed restore. |  | Optional: \{\} <br /> |
| `recreatedClaims` _string array_ | RecreatedClaims names the broker data claims that the restore deleted<br />and created again. Thus the restore does not delete a claim two times. |  | Optional: \{\} <br /> |
| `firstFailedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | FirstFailedAt is when a dependency of the running restore first stopped<br />resolving. The grace period starts at this time. The field can clear if<br />the dependency recovers before the restore deletes target indices or<br />records a recreated broker volume or a broker Job. After that point, the<br />field stays set, so a dependency that fails and recovers again and<br />again does not reset the grace period. |  | Optional: \{\} <br /> |
| `clusterSuspended` _boolean_ | ClusterSuspended records that this restore suspended its target<br />cluster. The restore removes that suspension when it reaches<br />Completed. A cluster that its owner suspended has no such record, so<br />it stays suspended. The cluster of a failed restore also stays<br />suspended. |  | Optional: \{\} <br /> |
| `terminalReason` _string_ | TerminalReason is the Ready reason that the operator recorded when the<br />restore reached its final phase. |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage names the failed phase and its error. The Ready<br />condition has the same message. |  | Optional: \{\} <br /> |
| `completionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletionTime is when the restore reached a final phase. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state of the restore. |  | Optional: \{\} <br /> |


#### ManagedKeycloakSpec



ManagedKeycloakSpec configures the Keycloak that the operator runs through
the Keycloak Operator.



_Appears in:_
- [IdentityProviderSpec](#identityproviderspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the Keycloak version, as a full semantic version. Camunda<br />8.9 supports only Keycloak 26. The default image is<br />camunda/keycloak:quay-optimized-&lt;version&gt;. A matching release pin<br />takes precedence over the platform repository. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Keycloak, with the /auth<br />path. It is the front-channel issuer of every token. Management<br />Identity uses the front-channel URL since 8.5.3, so the Identity pods<br />must also reach it. Management Identity administers Keycloak through<br />the Service that the Keycloak Operator creates, not through this URL.<br />The operator appends /realms/&lt;realm&gt; to this URL, so the URL has no<br />query and no fragment. |  |  |
| `databaseConfigRef` _string_ | DatabaseConfigRef names the DatabaseConfig of the Keycloak database, in<br />the namespace of this resource. Keycloak needs its own PostgreSQL<br />database. |  | MinLength: 1 <br /> |
| `replicas` _integer_ | Replicas is the number of Keycloak instances. Defaults to 1. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the Keycloak container. |  | Optional: \{\} <br /> |
| `serviceAccount` _[ServiceAccountSpec](#serviceaccountspec)_ | ServiceAccount gives the Keycloak pods a ServiceAccount of their own.<br />When unset, they run under spec.serviceAccount. When set, they run<br />under &lt;name&gt;-keycloak, or under name, and they do not get the access that a<br />plugin grants to the account of spec.serviceAccount. The name default<br />needs create false. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling constraints of the Keycloak pods. The Keycloak Operator<br />prefers separate nodes for these pods. From Keycloak 26.4,<br />topologySpreadConstraints replaces that preference, and podAntiAffinity<br />only adds a rule. Before 26.4, podAntiAffinity replaces the preference,<br />and topologySpreadConstraints only adds a rule. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many Keycloak pods the drain of a node<br />can stop at the same time. By default, a Keycloak with two or more<br />replicas loses at most one pod at a time. |  | Optional: \{\} <br /> |


#### ManagementAppRelease



ManagementAppRelease sets a version and environment for a single process.



_Appears in:_
- [CamundaManagementReleaseSpec](#camundamanagementreleasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the full version of the app. |  | Pattern: `^\d+\.\d+\.\d+$` <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. An entry here wins over a top-level entry of the release with<br />the same name. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |


#### ManagementAuth



ManagementAuth is how a consumer of the management binding authenticates.



_Appears in:_
- [ManagementBinding](#managementbinding)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `method` _[ManagementAuthMethod](#managementauthmethod)_ | Method is the authentication method of the management port. Camunda<br />8.9 serves the actuator endpoints without authentication, so the<br />operator publishes none. The value basic is for a user who adds a<br />Spring Security configuration to the port, and for a later Camunda<br />version that secures it. |  | Enum: [none basic] <br /> |
| `credentialsSecretRef` _[LocalCredentialsSecretRef](#localcredentialssecretref)_ | CredentialsSecretRef names the username and password of the management<br />port. It is set only when Method is basic. |  | Optional: \{\} <br /> |


#### ManagementAuthConfig



ManagementAuthConfig is the contract CRD that holds the Management Identity
OIDC configuration: the endpoints, the client credentials, and the
audience. Components outside the orchestration cluster, such as Optimize,
read it.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `ManagementAuthConfig` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[ManagementAuthConfigSpec](#managementauthconfigspec)_ | spec defines the desired state of ManagementAuthConfig |  | Required: \{\} <br /> |
| `status` _[ManagementAuthConfigStatus](#managementauthconfigstatus)_ | status defines the observed state of ManagementAuthConfig |  | Optional: \{\} <br /> |


#### ManagementAuthConfigSpec



ManagementAuthConfigSpec holds the Management Identity OIDC configuration:
the endpoints, the machine-to-machine client credentials, and the audience.



_Appears in:_
- [ManagementAuthConfig](#managementauthconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `baseUrl` _string_ | BaseURL is the base URL of the Management Identity service. |  |  |
| `issuerUrl` _string_ | IssuerURL is the OIDC issuer URL for the validation of tokens. |  |  |
| `issuerBackendUrl` _string_ | IssuerBackendURL is the issuer URL for calls between containers inside<br />the Kubernetes cluster. When empty, consumers use IssuerURL. |  | Optional: \{\} <br /> |
| `authUrl` _string_ | AuthURL is the OIDC authorization endpoint for the login redirects of<br />the browser. |  |  |
| `tokenUrl` _string_ | TokenURL is the OIDC token endpoint for machine-to-machine tokens. |  |  |
| `jwksUrl` _string_ | JwksURL is the JWKS endpoint that gives the token signing keys. |  |  |
| `clientId` _string_ | ClientID is the ID of the client that Optimize signs in with. |  | MinLength: 1 <br /> |
| `audience` _string_ | Audience is the audience that access tokens for this client must have. |  | MinLength: 1 <br /> |
| `additionalAudiences` _string array_ | AdditionalAudiences are the audiences of other applications that call<br />Optimize with the token of a person, for example Camunda Hub. Optimize<br />8.10 and later accepts a token with one of these audiences or with<br />Audience. An older Optimize ignores them. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |
| `usernameClaim` _string_ | UsernameClaim is the token claim that holds the username of a person.<br />Optimize 8.10 and later reads it. Empty means the default of Optimize,<br />which is "sub". |  | Optional: \{\} <br /> |
| `clientIdClaim` _string_ | ClientIDClaim is the token claim that holds the ID of a machine client.<br />Optimize 8.10 and later reads it. Empty means that Optimize treats each<br />token as the token of a person, and the Optimize API answers 401 to<br />each client. |  | Optional: \{\} <br /> |
| `clientSecretRef` _[SecretKeyRef](#secretkeyref)_ | ClientSecretRef names the Secret key that holds the secret of that<br />client. |  |  |


#### ManagementAuthConfigStatus



ManagementAuthConfigStatus is the observed validation state of the contract.



_Appears in:_
- [ManagementAuthConfig](#managementauthconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current validation state. The Ready condition<br />has the reasons Healthy or MissingSecret. |  | Optional: \{\} <br /> |


#### ManagementAuthMethod

_Underlying type:_ _string_

ManagementAuthMethod is how a consumer authenticates against the management
API of a cluster.

_Validation:_
- Enum: [none basic]

_Appears in:_
- [ManagementAuth](#managementauth)

| Field | Description |
| --- | --- |
| `none` |  |
| `basic` |  |


#### ManagementBinding



ManagementBinding is the published address of the management API of one
cluster. Extensions that operate the cluster, such as the backup kinds,
read it. They do not derive the Service name, the port, or the
authentication themselves. It is empty once a suspension has stopped the
brokers. When the operator fails to apply a change to the brokers, the
binding keeps its earlier value.



_Appears in:_
- [CamundaClusterStatus](#camundaclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `endpoint` _string_ | Endpoint is the base URL of the management API, for example<br />http://my-cluster-zeebe.my-namespace.svc:9600. |  |  |
| `auth` _[ManagementAuth](#managementauth)_ | Auth is how a consumer authenticates against the endpoint. |  |  |
| `version` _string_ | Version is the Camunda version of the cluster, for example 8.9.9. A<br />consumer selects its endpoint set from the minor version. |  |  |
| `partitions` _integer_ | Partitions is the partition count of the cluster. A restore must match<br />it, so a backup records it. |  |  |
| `backupRepository` _string_ | BackupRepository is the snapshot repository that the components write<br />backups to. It is set only on a cluster with Elasticsearch storage and a<br />backupStorageRef. It comes from the SearchConfig. |  | Optional: \{\} <br /> |


#### ManagementClients



ManagementClients names the identity provider client of each component of
the management plane. A CamundaManagementCluster reports InvalidReference
when a component that it deploys has no client here.



_Appears in:_
- [ManagementOIDCClientsSpec](#managementoidcclientsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `identity` _[ConfidentialClientSpec](#confidentialclientspec)_ | Identity is the client of Management Identity. |  | Optional: \{\} <br /> |
| `optimize` _[ConfidentialClientSpec](#confidentialclientspec)_ | Optimize is the client of Optimize. The ManagementAuthConfig that the<br />management cluster writes holds it, and Optimize reads it from there. |  | Optional: \{\} <br /> |
| `webModeler` _[PublicClientSpec](#publicclientspec)_ | WebModeler is the client of the user interface of Web Modeler, and of<br />Hub, which uses the same client. The browser holds no secret, so it is<br />a public client. |  | Optional: \{\} <br /> |
| `webModelerApi` _[WebModelerAPIClientSpec](#webmodelerapiclientspec)_ | WebModelerAPI is the client of the API of Web Modeler, and of Hub,<br />which uses the same client. |  | Optional: \{\} <br /> |
| `console` _[PublicClientSpec](#publicclientspec)_ | Console is the client of Console. The browser holds no secret, so it is<br />a public client. |  | Optional: \{\} <br /> |


#### ManagementDatabaseRelease



ManagementDatabaseRelease sets the version of a new PostgreSQL server.



_Appears in:_
- [CamundaManagementReleaseSpec](#camundamanagementreleasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the initial PostgreSQL major, such as "17". An explicit spec.version on the server wins.<br />Once the server saves its choice, changes to this release have no effect on that choice. |  | Pattern: `^\d+$` <br /> |


#### ManagementDowngrade



ManagementDowngrade confirms one downgrade on a specific plane.



_Appears in:_
- [CamundaManagementClusterClaimSpec](#camundamanagementclusterclaimspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `planeUID` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | PlaneUID identifies the plane, even after a replacement with the same name. |  | MinLength: 1 <br />Type: string <br /> |
| `sequence` _integer_ | Sequence is one more than status.downgrade.sequence, starting at one. |  | Minimum: 1 <br /> |
| `versions` _[ManagementVersions](#managementversions)_ | Versions lists the exact targets for all enabled apps. |  |  |


#### ManagementDowngradeStatus



ManagementDowngradeStatus records a confirmation before any workload changes.



_Appears in:_
- [CamundaManagementClusterStatus](#camundamanagementclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `sequence` _integer_ | Sequence is the last confirmation number that the plane accepted. |  |  |
| `inactive` _object (keys:string, values:string)_ | Inactive keeps the last applied version of each disabled app. Re-enabling it can reuse the same database. |  | Optional: \{\} <br /> |
| `observed` _object (keys:string, values:string)_ | Observed keeps the highest version seen for each app during a partial<br />rollout or a refused downgrade, even if a workload disappears. |  | Optional: \{\} <br /> |
| `target` _[ManagementVersions](#managementversions)_ | Target holds the approved versions until the apply succeeds or the target changes. |  | Optional: \{\} <br /> |


#### ManagementImage

_Underlying type:_ _string_

ManagementImage is a repository with an explicit tag or digest.

_Validation:_
- Pattern: `^(([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*|\[[a-fA-F0-9:]+\])(:[0-9]+)?/)?[a-z0-9]+(([._/]|__|-+)[a-z0-9]+)*(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}|(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127})?@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128}))$`

_Appears in:_
- [ManagementReleaseImages](#managementreleaseimages)



#### ManagementKeycloakRelease



ManagementKeycloakRelease sets the managed Keycloak image version and environment.



_Appears in:_
- [CamundaManagementReleaseSpec](#camundamanagementreleasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the Keycloak version without the image tag prefix. |  | Pattern: `^\d+\.\d+\.\d+$` <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv accepts literal values and Secret keys in the plane namespace. |  | Optional: \{\} <br /> |


#### ManagementOIDCClientsSpec



ManagementOIDCClientsSpec holds the identity provider clients of the
management plane.



_Appears in:_
- [OIDCSpec](#oidcspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clients` _[ManagementClients](#managementclients)_ | Clients holds one entry for each component of the management plane. |  |  |


#### ManagementOIDCSpec



ManagementOIDCSpec selects the identity provider of the referenced
CamundaPlatformConfig. The clients of the management plane are in that
config, under spec.auth.oidc.management.clients, so this block has no
fields.



_Appears in:_
- [IdentityProviderSpec](#identityproviderspec)
- [ManagementIdentityProvider](#managementidentityprovider)



#### ManagementReleaseImages



ManagementReleaseImages holds full image references for individual processes.



_Appears in:_
- [CamundaManagementReleaseSpec](#camundamanagementreleasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `identity` _[ManagementImage](#managementimage)_ | Identity is the image of Management Identity. |  | Pattern: `^(([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*\|\[[a-fA-F0-9:]+\])(:[0-9]+)?/)?[a-z0-9]+(([._/]\|__\|-+)[a-z0-9]+)*(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\}\|(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\})?@(sha256:[a-f0-9]\{64\}\|sha384:[a-f0-9]\{96\}\|sha512:[a-f0-9]\{128\}))$` <br />Optional: \{\} <br /> |
| `keycloak` _[ManagementImage](#managementimage)_ | Keycloak is the image of managed Keycloak. |  | Pattern: `^(([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*\|\[[a-fA-F0-9:]+\])(:[0-9]+)?/)?[a-z0-9]+(([._/]\|__\|-+)[a-z0-9]+)*(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\}\|(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\})?@(sha256:[a-f0-9]\{64\}\|sha384:[a-f0-9]\{96\}\|sha512:[a-f0-9]\{128\}))$` <br />Optional: \{\} <br /> |
| `console` _[ManagementImage](#managementimage)_ | Console is the image of Console. |  | Pattern: `^(([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*\|\[[a-fA-F0-9:]+\])(:[0-9]+)?/)?[a-z0-9]+(([._/]\|__\|-+)[a-z0-9]+)*(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\}\|(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\})?@(sha256:[a-f0-9]\{64\}\|sha384:[a-f0-9]\{96\}\|sha512:[a-f0-9]\{128\}))$` <br />Optional: \{\} <br /> |
| `webModelerRestapi` _[ManagementImage](#managementimage)_ | WebModelerRestapi is the image of the Web Modeler REST API. |  | Pattern: `^(([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*\|\[[a-fA-F0-9:]+\])(:[0-9]+)?/)?[a-z0-9]+(([._/]\|__\|-+)[a-z0-9]+)*(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\}\|(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\})?@(sha256:[a-f0-9]\{64\}\|sha384:[a-f0-9]\{96\}\|sha512:[a-f0-9]\{128\}))$` <br />Optional: \{\} <br /> |
| `webModelerWebsockets` _[ManagementImage](#managementimage)_ | WebModelerWebsockets is the image of the Web Modeler WebSocket server. |  | Pattern: `^(([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*\|\[[a-fA-F0-9:]+\])(:[0-9]+)?/)?[a-z0-9]+(([._/]\|__\|-+)[a-z0-9]+)*(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\}\|(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\})?@(sha256:[a-f0-9]\{64\}\|sha384:[a-f0-9]\{96\}\|sha512:[a-f0-9]\{128\}))$` <br />Optional: \{\} <br /> |
| `hubRestapi` _[ManagementImage](#managementimage)_ | HubRestapi is the image of the Hub REST API. |  | Pattern: `^(([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*\|\[[a-fA-F0-9:]+\])(:[0-9]+)?/)?[a-z0-9]+(([._/]\|__\|-+)[a-z0-9]+)*(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\}\|(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\})?@(sha256:[a-f0-9]\{64\}\|sha384:[a-f0-9]\{96\}\|sha512:[a-f0-9]\{128\}))$` <br />Optional: \{\} <br /> |
| `hubWebsockets` _[ManagementImage](#managementimage)_ | HubWebsockets is the image of the Hub WebSocket server. |  | Pattern: `^(([a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*\|\[[a-fA-F0-9:]+\])(:[0-9]+)?/)?[a-z0-9]+(([._/]\|__\|-+)[a-z0-9]+)*(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\}\|(:[a-zA-Z0-9_][a-zA-Z0-9_.-]\{0,127\})?@(sha256:[a-f0-9]\{64\}\|sha384:[a-f0-9]\{96\}\|sha512:[a-f0-9]\{128\}))$` <br />Optional: \{\} <br /> |


#### ManagementVersions



ManagementVersions holds the version of each component of a plane,
each as a full semantic version.



_Appears in:_
- [CamundaManagementClusterStatus](#camundamanagementclusterstatus)
- [ManagementDowngrade](#managementdowngrade)
- [ManagementDowngradeStatus](#managementdowngradestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `identity` _string_ | Identity is the Management Identity version, for example 8.9.10. |  | Pattern: `^\d+\.\d+\.\d+$` <br /> |
| `keycloak` _string_ | Keycloak is the Keycloak version. It is required in the keycloak mode.<br />Camunda 8.9 supports only Keycloak 26. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `console` _string_ | Console is the Console version. It is required while<br />spec.console is set. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `webModeler` _string_ | WebModeler is the Web Modeler version. It is required while<br />spec.webModeler is set. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `hub` _string_ | Hub is the Hub version, for example 8.10.9. It is required while<br />spec.hub is set. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |


#### ManagementWebRelease



ManagementWebRelease sets a shared version and separate environments for the two processes.



_Appears in:_
- [CamundaManagementReleaseSpec](#camundamanagementreleasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version tags both images. |  | Pattern: `^\d+\.\d+\.\d+$` <br /> |
| `restapi` _[ReleaseEnvSpec](#releaseenvspec)_ | Restapi adds environment variables to the REST API. |  | Optional: \{\} <br /> |
| `websockets` _[ReleaseEnvSpec](#releaseenvspec)_ | Websockets adds environment variables to the WebSocket server. |  | Optional: \{\} <br /> |


#### OIDCProviderType

_Underlying type:_ _string_

OIDCProviderType names the product behind an OIDC connection. Management
Identity reads it and changes how it resolves users and groups.



_Appears in:_
- [OIDCSpec](#oidcspec)

| Field | Description |
| --- | --- |
| `generic` | OIDCProviderGeneric fits any OIDC-compliant provider.<br /> |
| `microsoft` | OIDCProviderMicrosoft selects Microsoft Entra ID.<br /> |


#### OIDCSpec



OIDCSpec is the identity provider connection of a platform config. The
fields use the terms of OIDC discovery and work with any OIDC-compliant
provider.



_Appears in:_
- [PlatformAuthSpec](#platformauthspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `issuerUrl` _string_ | IssuerURL is the issuer URL of the identity provider. Consumers get the<br />endpoints from its OIDC discovery document, unless the endpoint fields<br />below set them. |  |  |
| `providerType` _[OIDCProviderType](#oidcprovidertype)_ | ProviderType names the kind of identity provider. Management Identity<br />reads it and changes how it resolves users and groups. Empty means<br />generic, which fits any OIDC-compliant provider. Set microsoft for<br />Microsoft Entra ID. |  | Enum: [generic microsoft] <br />Optional: \{\} <br /> |
| `jwksUrl` _string_ | JWKSURL is an explicit JWKS endpoint. It overrides the value from OIDC<br />discovery. |  | Optional: \{\} <br /> |
| `tokenUrl` _string_ | TokenURL is an explicit token endpoint. It overrides the value from OIDC<br />discovery. |  | Optional: \{\} <br /> |
| `authUrl` _string_ | AuthURL is an explicit authorization endpoint. It overrides the value<br />from OIDC discovery. |  | Optional: \{\} <br /> |
| `clientId` _string_ | ClientID is the default OIDC client ID of all clusters. A preset or a<br />cluster can set another value. |  | MinLength: 1 <br /> |
| `audience` _string_ | Audience is the audience that consumers validate in access tokens.<br />When empty, consumers use ClientID. |  | Optional: \{\} <br /> |
| `usernameClaim` _string_ | UsernameClaim is the token claim that holds the username of a person.<br />Empty means the default of the orchestration cluster, which is "sub". |  | Optional: \{\} <br /> |
| `clientIdClaim` _string_ | ClientIDClaim is the token claim that holds the id of a machine client.<br />Empty means that no claim identifies a client, and every token is a<br />person. The tokens of persons must not have this claim, because a<br />token with it is always a client. |  | Optional: \{\} <br /> |
| `clientSecretRef` _[SecretKeyRef](#secretkeyref)_ | ClientSecretRef names the Secret key that holds the default OIDC client<br />secret. |  |  |
| `management` _[ManagementOIDCClientsSpec](#managementoidcclientsspec)_ | Management holds the clients that the management plane uses at this<br />identity provider. A CamundaManagementCluster in the oidc mode reads<br />them. First register one client for each component at the provider. |  | Optional: \{\} <br /> |


#### ObjectStorageAuthType

_Underlying type:_ _string_

ObjectStorageAuthType selects how consumers authenticate against a bucket.

_Validation:_
- Enum: [workloadIdentity credentials]

_Appears in:_
- [AzureBlobStorageAuth](#azureblobstorageauth)
- [GCSStorageAuth](#gcsstorageauth)
- [S3StorageAuth](#s3storageauth)

| Field | Description |
| --- | --- |
| `workloadIdentity` |  |
| `credentials` |  |


#### ObjectStorageConfig



ObjectStorageConfig is the contract CRD that describes a bucket for
backups or document storage. It also describes how consumers
authenticate against the bucket: with workload identity on the
ServiceAccount of the consumer, or with static credentials in a Secret.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `ObjectStorageConfig` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[ObjectStorageConfigSpec](#objectstorageconfigspec)_ | spec defines the desired state of ObjectStorageConfig |  | Required: \{\} <br /> |
| `status` _[ObjectStorageConfigStatus](#objectstorageconfigstatus)_ | status defines the observed state of ObjectStorageConfig |  | Optional: \{\} <br /> |


#### ObjectStorageConfigSpec



ObjectStorageConfigSpec describes a bucket and how consumers authenticate
against it. The type field selects exactly one of the s3, gcs, and
azureBlob blocks.



_Appears in:_
- [ObjectStorageConfig](#objectstorageconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ObjectStorageType](#objectstoragetype)_ | Type selects the storage API of the bucket. |  | Enum: [S3 GCS AzureBlob] <br /> |
| `s3` _[S3Storage](#s3storage)_ | S3 describes an S3 or S3-compatible bucket. Required when type is S3.<br />Forbidden with other types. |  | Optional: \{\} <br /> |
| `gcs` _[GCSStorage](#gcsstorage)_ | GCS describes a Google Cloud Storage bucket. Required when type is<br />GCS. Forbidden with other types. |  | Optional: \{\} <br /> |
| `azureBlob` _[AzureBlobStorage](#azureblobstorage)_ | AzureBlob describes an Azure Blob Storage container. Required when<br />type is AzureBlob. Forbidden with other types. |  | Optional: \{\} <br /> |


#### ObjectStorageConfigStatus



ObjectStorageConfigStatus is the observed validation state of the contract.



_Appears in:_
- [ObjectStorageConfig](#objectstorageconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current validation state. The Ready<br />condition has the reasons Healthy and MissingSecret. |  | Optional: \{\} <br /> |




#### ObjectStorageType

_Underlying type:_ _string_

ObjectStorageType identifies the storage API of a bucket.

_Validation:_
- Enum: [S3 GCS AzureBlob]

_Appears in:_
- [ObjectStorageConfigSpec](#objectstorageconfigspec)

| Field | Description |
| --- | --- |
| `S3` |  |
| `GCS` |  |
| `AzureBlob` |  |


#### OptimizeMonitoringSpec



OptimizeMonitoringSpec groups the monitoring integrations of a
CamundaOptimize.



_Appears in:_
- [CamundaOptimizeSpec](#camundaoptimizespec)
- [OptimizeAttachment](#optimizeattachment)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serviceMonitor` _[ServiceMonitorSpec](#servicemonitorspec)_ | ServiceMonitor configures the Prometheus ServiceMonitors. When enabled,<br />the operator creates one ServiceMonitor for each Deployment, with the<br />name of the workload. It scrapes /actuator/prometheus on the management<br />port. |  | Optional: \{\} <br /> |


#### OptimizeSuspension

_Underlying type:_ _string_

OptimizeSuspension names why the Optimize workloads are at zero with the
cluster that they attach to.

_Validation:_
- Enum: [Cluster StorageClaim]

_Appears in:_
- [CamundaOptimizeStatus](#camundaoptimizestatus)

| Field | Description |
| --- | --- |
| `Cluster` | OptimizeSuspensionCluster means that the referenced cluster is<br />suspended, by spec.suspend or by a state in which the operator keeps it<br />at zero.<br /> |
| `StorageClaim` | OptimizeSuspensionStorageClaim means that the referenced cluster does<br />not hold the storage claim of its backend, or that another writer still<br />writes to that backend. The writer can be pods of another cluster or of<br />a previous Optimize instance, or a restore into another cluster.<br /> |


#### PITRCapability



PITRCapability declares the point-in-time recovery capability of a server:
continuous WAL archiving with the given retention.



_Appears in:_
- [DatabaseServerConfigSpec](#databaseserverconfigspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled reports whether the server performs continuous WAL archiving. | false | Optional: \{\} <br /> |
| `retentionPeriodDays` _integer_ | RetentionPeriodDays is how many days into the past a point-in-time<br />restore can go. Required when enabled is true.<br />The maximum is 36500 days, which is a hundred years. A reader counts<br />the reachable window in nanoseconds, and that count overflows at about<br />292 years. The maximum stays well below that limit. |  | Maximum: 36500 <br />Optional: \{\} <br /> |
| `recovery` _[RecoveryMode](#recoverymode)_ | Recovery says who rolls the server back to a point in time. Defaults to<br />external. The value operator means that the publisher of this contract<br />answers spec.recovery. It requires enabled: true. The value external<br />means that nobody answers, and you roll the server back manually. | external | Enum: [operator external] <br />Optional: \{\} <br /> |
| `lastRecovery` _[RecoveryOutcome](#recoveryoutcome)_ | LastRecovery is how the last recovery request ended. It is unset until<br />the first answer. The answer to each later request replaces it. |  | Optional: \{\} <br /> |


#### PartitionPosition



PartitionPosition is the exporter position of one partition, as the
pre-check read it from the restored database.



_Appears in:_
- [PointInTimeRestoreStatus](#pointintimerestorestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `partitionId` _integer_ | PartitionID is the Zeebe partition. |  |  |
| `lastUpdated` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | LastUpdated is the LAST_UPDATED value of the row of the partition in the<br />EXPORTER_POSITION table. |  |  |


#### PersistentVolumeClaimRetentionPolicy



PersistentVolumeClaimRetentionPolicy is like the StatefulSet field of the
same name, with only whenDeleted. There is no whenScaled choice. ECK
deletes the volume of each Elasticsearch node that it removes in a scale
down. The operator always keeps the volume of a broker that it removes in
a scale down.



_Appears in:_
- [ECKSettingsSpec](#ecksettingsspec)
- [ZeebeSpec](#zeebespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `whenDeleted` _[PersistentVolumeClaimRetentionPolicyType](#persistentvolumeclaimretentionpolicytype)_ | WhenDeleted is what happens to the data volumes when the resource is<br />deleted. Defaults to Delete. Delete removes them with the resource.<br />Retain keeps them, and a later resource with the same name attaches<br />them again. | Delete | Enum: [Retain Delete] <br />Optional: \{\} <br /> |


#### PersistentVolumeClaimRetentionPolicyType

_Underlying type:_ _string_

PersistentVolumeClaimRetentionPolicyType is what happens to the data
volumes of a resource (a SearchServer of the class eck, the brokers of a
CamundaCluster) when the resource is deleted.

_Validation:_
- Enum: [Retain Delete]

_Appears in:_
- [PersistentVolumeClaimRetentionPolicy](#persistentvolumeclaimretentionpolicy)

| Field | Description |
| --- | --- |
| `Retain` | RetainPersistentVolumeClaimRetentionPolicyType keeps the data volumes.<br />You remove the data manually. For a SearchServer of the class eck, the<br />ECK resource has the volume claim delete policy DeleteOnScaledownOnly.<br />For a CamundaCluster, the broker StatefulSet has whenDeleted Retain.<br /> |
| `Delete` | DeletePersistentVolumeClaimRetentionPolicyType deletes the data volumes<br />with the resource. For a SearchServer of the class eck, the ECK<br />resource has the volume claim delete policy<br />DeleteOnScaledownAndClusterDeletion, the ECK default. For a<br />CamundaCluster, the broker StatefulSet has whenDeleted Delete.<br /> |


#### PinnedStorage



PinnedStorage is the destination of a backup set, recorded when the backup
starts. It names the SearchConfig and the search engine endpoint that hold
the snapshots, and the backup bucket that holds the runtime backup.
status.repository records the name of the snapshot repository. Every step
checks the destination before it writes, and the operator checks it before
it deletes. Thus a destination that moves during the backup does not split
the set or send a deletion to the wrong place.



_Appears in:_
- [LogicalBackupSearchStatus](#logicalbackupsearchstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `searchConfig` _string_ | SearchConfig is the name of the SearchConfig, in the namespace of the<br />backup. |  |  |
| `endpoint` _string_ | Endpoint is the search engine endpoint that the SearchConfig named. |  |  |
| `bucketRef` _string_ | BucketRef is the ObjectStorageConfig that the cluster used for backups<br />when the backup started: its spec.backupStorageRef at that time. The<br />runtime backup goes to that bucket. |  |  |
| `bucketLocation` _string_ | BucketLocation is where that contract pointed: the storage type, the<br />bucket, the base path, and the endpoint. The steps write, and the<br />operator deletes, only while the contract still points there. |  |  |


#### PlatformAuthSpec



PlatformAuthSpec selects the authentication method of every orchestration
cluster that references the platform config.



_Appears in:_
- [CamundaPlatformConfigSpec](#camundaplatformconfigspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `method` _[AuthenticationMethod](#authenticationmethod)_ | Method is the authentication method. An unset auth block and an unset<br />method both mean basic. | basic | Enum: [basic oidc] <br />Optional: \{\} <br /> |
| `oidc` _[OIDCSpec](#oidcspec)_ | OIDC is the identity provider connection. Required when method is<br />oidc. Forbidden with other methods. |  | Optional: \{\} <br /> |


#### PodDisruptionBudgetSpec



PodDisruptionBudgetSpec configures the PodDisruptionBudget of one workload. It
limits how many pods of the workload evictions, such as those of a node
drain, can stop at the same time. The operator creates the budget only while
the workload has two or more replicas.

Kubernetes refuses to evict a pod that two budgets match. So the operator
deletes its budget when another PodDisruptionBudget in the namespace selects
the pods of the workload or has its name. It never changes the other budget.



_Appears in:_
- [ConnectorsSpec](#connectorsspec)
- [ConsoleOverrides](#consoleoverrides)
- [ConsoleSpec](#consolespec)
- [GatewaySpec](#gatewayspec)
- [IdentityOverrides](#identityoverrides)
- [IdentitySpec](#identityspec)
- [KeycloakOverrides](#keycloakoverrides)
- [ManagedKeycloakSpec](#managedkeycloakspec)
- [WebAppSpec](#webappspec)
- [WorkloadSpec](#workloadspec)
- [ZeebeSpec](#zeebespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled creates the PodDisruptionBudget. Defaults to true. |  | Optional: \{\} <br /> |
| `maxUnavailable` _integer_ | MaxUnavailable is how many pods of the workload can be unavailable<br />during an eviction. Defaults to 1. Zeebe brokers need a majority of the<br />copies of each partition. With a replicationFactor of 3, at most 1<br />broker can be unavailable. With 5, at most 2 can. |  | Minimum: 1 <br />Optional: \{\} <br /> |


#### PodMonitorSpec



PodMonitorSpec configures the Prometheus PodMonitor of a resource whose
pods serve their own metrics endpoint. A DatabaseServer scrapes the
metrics port of every CloudNativePG instance. The PodMonitor is created
only when the Kubernetes cluster serves the kind.



_Appears in:_
- [CloudNativePGMonitoring](#cloudnativepgmonitoring)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled creates the PodMonitor when true. Defaults to false. |  | Optional: \{\} <br /> |
| `labels` _object (keys:string, values:string)_ | Labels are extra labels applied to the PodMonitor. |  | Optional: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ | Annotations are extra annotations applied to the PodMonitor. |  | Optional: \{\} <br /> |
| `interval` _string_ | Interval is how often Prometheus scrapes the pods, as a Prometheus<br />duration such as 30s. Empty leaves the interval to the Prometheus<br />configuration. |  | Pattern: `^(0\|(([0-9]+)y)?(([0-9]+)w)?(([0-9]+)d)?(([0-9]+)h)?(([0-9]+)m)?(([0-9]+)s)?(([0-9]+)ms)?)$` <br />Optional: \{\} <br /> |


#### PointInTimeRestore



PointInTimeRestore brings the primary storage of a suspended CamundaCluster
with relational secondary storage to the same point in time as its
database. It reads the exporter position of every partition from that
database. Then it deletes and creates the broker data volumes again. Then
it runs the Camunda restore application with the requested point, one
time for each broker.

The database reaches that point in one of two ways. A DatabaseServerConfig
that declares pitr.recovery: operator is rolled back by its publisher. The
restore writes the request on the contract and waits for the answer. A
contract that declares external, the default, is rolled back before you
create the restore. The restore reads the database as it is.

The restore prepares the cluster itself. It suspends the cluster and waits
for its brokers to stop. When it completes, it removes the suspension, but
only a suspension that it applied itself. A failed restore leaves the
cluster suspended. A restore that somebody deletes while it runs also
leaves the cluster suspended. Empty or half-written broker volumes cause
more damage under running brokers.

It writes no version. This kind restores the primary storage of the
cluster from the continuous backups of the same cluster. Thus no backup
names a version other than the version that the cluster runs.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `PointInTimeRestore` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[PointInTimeRestoreSpec](#pointintimerestorespec)_ | spec names the cluster to restore and the point that its database<br />holds. It is immutable. A restore runs one time. To try again, create<br />a new resource. |  | Required: \{\} <br /> |
| `status` _[PointInTimeRestoreStatus](#pointintimerestorestatus)_ | status defines the observed state of the restore |  | Optional: \{\} <br /> |


#### PointInTimeRestorePhase

_Underlying type:_ _string_

PointInTimeRestorePhase is the phase of a restore that runs one time.
Completed and Failed are final. To try again, create a new resource.

_Validation:_
- Enum: [Pending RestoringDatabase ValidatingDatabaseState RestoringPrimaryStorage Completed Failed]

_Appears in:_
- [PointInTimeRestoreStatus](#pointintimerestorestatus)

| Field | Description |
| --- | --- |
| `Pending` | PointInTimeRestorePending means that the restore did not start its<br />work. A pre-check stops it: the cluster runs, the storage chain does<br />not resolve, or the database is ahead of spec.timestamp.<br /> |
| `RestoringDatabase` | PointInTimeRestoreRestoringDatabase means that the operator asked the<br />database server to roll back to spec.timestamp and waits for the<br />answer. The restore has this phase only when the DatabaseServerConfig<br />declares pitr.recovery: operator. A server that declares external rolls<br />back before you create the restore. The restore then goes directly to<br />ValidatingDatabaseState.<br /> |
| `ValidatingDatabaseState` | PointInTimeRestoreValidatingDatabaseState means that the operator reads<br />the exporter position of every partition from the restored database.<br />This happens before the operator changes a volume.<br /> |
| `RestoringPrimaryStorage` | PointInTimeRestoreRestoringPrimaryStorage means that the operator<br />created the broker data volumes again and runs the restore application<br />on them.<br /> |
| `Completed` | PointInTimeRestoreCompleted means that the restore finished. The<br />operator removes the Jobs of the brokers, so their pods release the<br />broker data volumes. It removes the suspension that it applied, so the<br />cluster runs again, unless its owner suspended it.<br /> |
| `Failed` | PointInTimeRestoreFailed means that the restore failed. The Ready<br />condition names the failed phase. The operator keeps the Jobs of the<br />brokers, because their logs show the cause. Thus a restore that reached<br />RestoringPrimaryStorage holds the broker data volumes until you delete<br />it. A restore that failed in an earlier phase records no Job in<br />PrimaryJobNames and holds nothing.<br /> |


#### PointInTimeRestoreSpec



PointInTimeRestoreSpec names the cluster to roll back and the point in time
to roll it back to. The whole spec is immutable.



_Appears in:_
- [PointInTimeRestore](#pointintimerestore)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clusterRef` _[ClusterRef](#clusterref)_ | ClusterRef references the CamundaCluster to restore, in the namespace<br />of this restore. Its secondary storage must be a relational database. |  | Required: \{\} <br /> |
| `timestamp` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | Timestamp is the point to restore to.<br />DatabaseServerConfig.spec.pitr.recovery sets who rolls the database<br />server back to it. With operator, the restore asks the server to roll<br />back to this point. With external, you roll the server back to it<br />before you create the restore.<br />Choose a point at least one backup interval before the cluster stopped<br />writing. Also choose a point inside the window in which Zeebe keeps its<br />primary-storage backups. The CamundaCluster sets these with<br />spec.backup.primaryStorage.schedule and retention.window. The defaults<br />are one hour and seven days. If no backup covers the point, the restore<br />fails after it erased the broker volumes.<br />The point must be inside the retention period of the database server,<br />and it must not be in the future. The operator does these two checks. |  | Required: \{\} <br /> |


#### PointInTimeRestoreStatus



PointInTimeRestoreStatus tracks the restore to a terminal phase.



_Appears in:_
- [PointInTimeRestore](#pointintimerestore)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `phase` _[PointInTimeRestorePhase](#pointintimerestorephase)_ | Phase is the phase of the restore. The restore continues from it after<br />an interruption. |  | Enum: [Pending RestoringDatabase ValidatingDatabaseState RestoringPrimaryStorage Completed Failed] <br />Optional: \{\} <br /> |
| `storage` _[PointInTimeRestoreStorage](#pointintimerestorestorage)_ | Storage records the storage chain that the restore validated. The<br />operator records it before it reads the database, and again after a<br />rollback that the restore asked for. If a later read does not agree,<br />the restore fails. |  | Optional: \{\} <br /> |
| `backend` _string_ | Backend names the database that the restore holds while its server<br />rolls back: the host, the port, and the database name. The operator<br />records it just before it asks for the rollback. It follows each<br />endpoint that the contract names. From then until the final phase, no<br />other CamundaCluster starts on this database, also when the contract<br />names another endpoint. A restore whose server<br />rolls back outside the operator records no backend. |  | Optional: \{\} <br /> |
| `observedPositions` _[PartitionPosition](#partitionposition) array_ | ObservedPositions are the exporter positions that the pre-check read,<br />in partition order. They show what the operator saw when the restore<br />passed the database-state check, or what stopped it. |  | Optional: \{\} <br /> |
| `targetClusterUID` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | TargetClusterUID records the identity of the target cluster. A cluster<br />that is deleted and created again with the same name is another<br />cluster, and this restore does not apply to it. |  | Optional: \{\} <br /> |
| `brokers` _integer_ | Brokers is the broker count of the broker StatefulSet. The operator<br />records it before the restore deletes a volume. It sets how many<br />volumes the restore creates again and how many Jobs run. |  | Optional: \{\} <br /> |
| `primaryJobNames` _string array_ | PrimaryJobNames are the restore application Jobs, one for each broker,<br />in broker order. The operator records them before it creates the Jobs.<br />A completed restore removes these Jobs. The logs of these Jobs explain<br />a failed restore. |  | Optional: \{\} <br /> |
| `recreatedClaims` _string array_ | RecreatedClaims names the broker data claims that the restore deleted<br />and created again. Thus the restore does not delete a claim two times. |  | Optional: \{\} <br /> |
| `firstFailedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | FirstFailedAt is when a dependency of the running restore first stopped<br />resolving. The grace period starts at this time. The field can clear if<br />the dependency recovers before the restore deletes target indices or<br />records a recreated broker volume or a broker Job. After that point, the<br />field stays set, so a dependency that fails and recovers again and<br />again does not reset the grace period. |  | Optional: \{\} <br /> |
| `clusterSuspended` _boolean_ | ClusterSuspended records that this restore suspended its target<br />cluster. The restore removes that suspension when it reaches<br />Completed. A cluster that its owner suspended has no such record, so<br />it stays suspended. The cluster of a failed restore also stays<br />suspended. |  | Optional: \{\} <br /> |
| `terminalReason` _string_ | TerminalReason is the Ready reason that the operator recorded when the<br />restore reached its final phase. |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage names the failed phase and its error. The Ready<br />condition has the same message. |  | Optional: \{\} <br /> |
| `completionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletionTime is when the restore reached a final phase. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state of the restore. |  | Optional: \{\} <br /> |


#### PointInTimeRestoreStorage



PointInTimeRestoreStorage is the identity of the storage chain that the
restore validated. It holds the contracts that the restore resolved, the
logical database that it read, and the server of that database. Each part
of the chain can change. The restore checks the server and the database
before it deletes anything. If a later read does not agree with this
record, it is another database, and the restore fails. A rollback that the
restore asked for replaces the record.



_Appears in:_
- [PointInTimeRestoreStatus](#pointintimerestorestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `databaseConfig` _string_ | DatabaseConfig is the storage contract of the cluster: the contract<br />of the logical database. |  |  |
| `databaseConfigUID` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | DatabaseConfigUID records the identity of that contract. Thus the<br />restore finds a contract that was deleted and created again with the<br />same name. |  | Optional: \{\} <br /> |
| `databaseServerConfig` _string_ | DatabaseServerConfig is the contract of the server that holds the<br />database and declares its point-in-time recovery. |  |  |
| `databaseServerConfigUID` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | DatabaseServerConfigUID records the identity of that contract. |  | Optional: \{\} <br /> |
| `databaseName` _string_ | DatabaseName is the logical database whose exporter position the<br />pre-check read. |  |  |
| `endpoint` _string_ | Endpoint is the host and port of the server, as the pre-check used it.<br />A contract that now names another endpoint names another server. |  |  |
| `systemIdentifier` _string_ | SystemIdentifier is the identity of the PostgreSQL instance behind that<br />endpoint, as the contract published it. The rule for a dedicated server<br />counted this identity. An endpoint that later reports another identity<br />is another instance. |  |  |


#### PrimaryStorageBackupSpec



PrimaryStorageBackupSpec configures the backup scheduler of Zeebe. On a
relational cluster, Camunda takes these backups itself, without a call
from the operator. They pair with the database dump. A restore reads the
exporter position from the restored database and selects the
primary-storage backups that match it.



_Appears in:_
- [ClusterBackupSpec](#clusterbackupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `continuous` _boolean_ | Continuous keeps every log segment until it is backed up, so that a<br />restore finds a range without gaps. Defaults to true on a relational<br />cluster with a backupStorageRef. A preset can turn it on for many<br />clusters, and one cluster can still turn it off. |  | Optional: \{\} <br /> |
| `schedule` _string_ | Schedule is the interval at which Zeebe takes a primary-storage<br />backup: an ISO 8601 duration, a CRON expression, or "none". Defaults<br />to PT1H. Always use a schedule with continuous. Otherwise the log grows<br />without limit. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `checkpointInterval` _string_ | CheckpointInterval is the interval at which Zeebe writes marker<br />checkpoints into the log stream, as an ISO 8601 duration of days and<br />time (P2DT3H, PT15M). Camunda parses no week, month, or year units.<br />It is the granularity of a point-in-time restore. Defaults to PT15M. |  | Pattern: `^P([0-9]+D(T(([0-9]+H)([0-9]+M)?([0-9]+([.][0-9]+)?S)?\|([0-9]+M)([0-9]+([.][0-9]+)?S)?\|[0-9]+([.][0-9]+)?S))?\|T(([0-9]+H)([0-9]+M)?([0-9]+([.][0-9]+)?S)?\|([0-9]+M)([0-9]+([.][0-9]+)?S)?\|[0-9]+([.][0-9]+)?S))$` <br />Optional: \{\} <br /> |
| `retention` _[PrimaryStorageRetentionSpec](#primarystorageretentionspec)_ | Retention bounds how long Zeebe keeps its primary-storage backups. |  | Optional: \{\} <br /> |


#### PrimaryStorageRetentionSpec



PrimaryStorageRetentionSpec bounds the primary-storage backups that Zeebe
keeps. Zeebe always keeps at least one backup, even outside the window.



_Appears in:_
- [PrimaryStorageBackupSpec](#primarystoragebackupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `window` _string_ | Window is how far back the backups stay available for a restore, as an<br />ISO 8601 duration of days and time (P7D, PT12H). Camunda parses no<br />week, month, or year units. Defaults to P7D. It limits the restore<br />window, so set it at least as long as the recovery point that the<br />cluster needs. A BackupSchedule can keep database dumps for longer than<br />this window. A restore of such an old dump is not possible. |  | Pattern: `^P([0-9]+D(T(([0-9]+H)([0-9]+M)?([0-9]+([.][0-9]+)?S)?\|([0-9]+M)([0-9]+([.][0-9]+)?S)?\|[0-9]+([.][0-9]+)?S))?\|T(([0-9]+H)([0-9]+M)?([0-9]+([.][0-9]+)?S)?\|([0-9]+M)([0-9]+([.][0-9]+)?S)?\|[0-9]+([.][0-9]+)?S))$` <br />Optional: \{\} <br /> |
| `cleanupSchedule` _string_ | CleanupSchedule is the interval at which Zeebe looks for backups<br />outside the window: an ISO 8601 duration, a CRON expression, or<br />"none". Defaults to PT1H. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### PublicClientSpec



PublicClientSpec is an identity provider client that a browser uses, so it
has no secret.



_Appears in:_
- [ManagementClients](#managementclients)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientId` _string_ | ClientID is the client id at the identity provider. |  | MinLength: 1 <br /> |
| `audience` _string_ | Audience is the audience that the component validates in access tokens.<br />Empty means the client id. |  | Optional: \{\} <br /> |


#### RecordedDatabase



RecordedDatabase is the logical database that a backup or a restore
started on. It does not change when the contracts change later.



_Appears in:_
- [DatabaseBackupStatus](#databasebackupstatus)
- [DatabaseRestoreStatus](#databaserestorestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `server` _string_ | Server is the name of the DatabaseServerConfig. |  | Optional: \{\} <br /> |
| `host` _string_ | Host is the host of the server. |  | Optional: \{\} <br /> |
| `port` _integer_ | Port is the port of the server. |  | Optional: \{\} <br /> |
| `name` _string_ | Name is the name of the logical database. |  | Optional: \{\} <br /> |
| `serverVersion` _string_ | ServerVersion is the major version of the server. The pod runs client<br />tools of this major. |  | Optional: \{\} <br /> |


#### RecoveryMode

_Underlying type:_ _string_

RecoveryMode says who rolls the server back to a point in time.

_Validation:_
- Enum: [operator external]

_Appears in:_
- [PITRCapability](#pitrcapability)

| Field | Description |
| --- | --- |
| `operator` | RecoveryModeOperator means that the publisher of this contract rolls<br />the server back when spec.recovery asks for it.<br /> |
| `external` | RecoveryModeExternal means that nobody answers spec.recovery. You roll<br />the server back manually, before the restore starts.<br /> |


#### RecoveryOutcome



RecoveryOutcome is how a recovery request ended. It repeats the request
that it answers. Thus a consumer knows whether it is the answer to its own
request.



_Appears in:_
- [PITRCapability](#pitrcapability)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requestID` _string_ | RequestID is the requestID of the request that this outcome answers. |  | Pattern: `^[0-9a-f]\{8\}-[0-9a-f]\{4\}-[0-9a-f]\{4\}-[0-9a-f]\{4\}-[0-9a-f]\{12\}$` <br /> |
| `requestedBy` _string_ | RequestedBy is the requestedBy of the request that this outcome<br />answers. |  | MaxLength: 507 <br />Pattern: `^[a-z0-9]([-a-z0-9.]*[a-z0-9])?/[a-z0-9]([-a-z0-9.]*[a-z0-9])?$` <br /> |
| `targetTime` _string_ | TargetTime is the targetTime of the request that this outcome answers,<br />in the same form as in the request. Thus a consumer can compare the<br />two as text. |  | Format: date-time <br />Pattern: `^\d\{4\}-\d\{2\}-\d\{2\}T\d\{2\}:\d\{2\}:\d\{2\}(\.\d+)?(Z\|[+-]\d\{2\}:\d\{2\})$` <br /> |
| `completedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletedAt is when the request ended. |  |  |
| `result` _[RecoveryResult](#recoveryresult)_ | Result is how the request ended. See RecoveryResult for the values. |  | Enum: [Completed Failed Unavailable] <br /> |
| `message` _string_ | Message says what happened. It is empty for a result of Completed. |  | Optional: \{\} <br /> |


#### RecoveryRequest



RecoveryRequest asks the publisher of this contract to roll the server back
to a point in time. A consumer writes it with its own field manager. The
publisher of the contract never writes this field, so the two writers
never conflict.



_Appears in:_
- [DatabaseServerConfigSpec](#databaseserverconfigspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requestID` _string_ | RequestID identifies this request, and only this one. A controller sets<br />the uid of the resource that asks. A manual request can use any UUID.<br />Two requests can name the same resource and the same point. The<br />RequestID tells them apart. A resource that is deleted and created<br />again with the same name is another requester. The answer to the first<br />request says nothing about the state that the second requester asks<br />for. |  | Pattern: `^[0-9a-f]\{8\}-[0-9a-f]\{4\}-[0-9a-f]\{4\}-[0-9a-f]\{4\}-[0-9a-f]\{12\}$` <br /> |
| `requestedBy` _string_ | RequestedBy is the namespace and the name of the resource that asks, as<br />"&lt;namespace&gt;/&lt;name&gt;". It comes back in pitr.lastRecovery. Thus the<br />requester can find its own answer. |  | MaxLength: 507 <br />Pattern: `^[a-z0-9]([-a-z0-9.]*[a-z0-9])?/[a-z0-9]([-a-z0-9.]*[a-z0-9])?$` <br /> |
| `targetTime` _string_ | TargetTime is the point to roll back to, as RFC 3339 with a zone, for<br />example 2026-08-20T14:30:00Z. The API server refuses a timestamp<br />without a zone. PostgreSQL reads such a timestamp as the local time of<br />the server, which can be a different point from the one that the<br />writer intended. |  | Format: date-time <br />Pattern: `^\d\{4\}-\d\{2\}-\d\{2\}T\d\{2\}:\d\{2\}:\d\{2\}(\.\d+)?(Z\|[+-]\d\{2\}:\d\{2\})$` <br /> |


#### RecoveryResult

_Underlying type:_ _string_

RecoveryResult is how a recovery request ended.

_Validation:_
- Enum: [Completed Failed Unavailable]

_Appears in:_
- [DatabaseServerRecoveryStatus](#databaseserverrecoverystatus)
- [RecoveryOutcome](#recoveryoutcome)

| Field | Description |
| --- | --- |
| `Completed` | RecoveryResultCompleted means that the server now holds the state of<br />the requested point.<br /> |
| `Failed` | RecoveryResultFailed means that the recovery started and did not<br />finish.<br /> |
| `Unavailable` | RecoveryResultUnavailable means that the server holds no copy of the<br />requested point, so it attempted no recovery.<br /> |


#### ReleaseConnectorsSpec



ReleaseConnectorsSpec is the connectors runtime of a release.



_Appears in:_
- [CamundaReleaseSpec](#camundareleasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the version of the connectors bundle image, as a full<br />semantic version. Use the same minor as the Camunda version of the<br />release. The patch does not follow the Camunda patch. A cluster that<br />runs connectors needs it from the release or from its own spec. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. An entry here wins over a top-level entry of the release with<br />the same name. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |


#### ReleaseDatabaseServerSpec



ReleaseDatabaseServerSpec is the PostgreSQL server of a release.



_Appears in:_
- [CamundaReleaseSpec](#camundareleasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the initial PostgreSQL major, such as "17". A server refuses a major below 14.<br />An explicit spec.version on the server wins. Once the server saves its choice,<br />changes to this release have no effect on that choice. |  | Pattern: `^\d+$` <br />Optional: \{\} <br /> |


#### ReleaseEnvSpec



ReleaseEnvSpec is the environment of one component that a release adds.



_Appears in:_
- [CamundaReleaseSpec](#camundareleasespec)
- [ManagementAppRelease](#managementapprelease)
- [ManagementWebRelease](#managementwebrelease)
- [ReleaseConnectorsSpec](#releaseconnectorsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. An entry here wins over a top-level entry of the release with<br />the same name. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |


#### ReleaseImagesSpec



ReleaseImagesSpec holds the image references that a release pins. Each
value is a complete reference, with its tag or digest.



_Appears in:_
- [CamundaReleaseSpec](#camundareleasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `camunda` _string_ | Camunda is the image of every orchestration cluster process. Unset<br />means the camunda image of the platform config at the version of the<br />release. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `connectors` _string_ | Connectors is the image of the connectors runtime. Unset means the<br />connectors image of the platform config at connectors.version. |  | MinLength: 1 <br />Optional: \{\} <br /> |


#### ReleaseSearchServerSpec



ReleaseSearchServerSpec is the search server of a release.



_Appears in:_
- [CamundaReleaseSpec](#camundareleasespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `versions` _[ReleaseSearchServerVersion](#releasesearchserverversion) array_ | Versions holds one version for each search engine, at most one entry<br />for an engine. A server that references the release reads the entry of<br />its engine. Its own spec.version wins over this value. |  | MaxItems: 8 <br />Optional: \{\} <br /> |


#### ReleaseSearchServerVersion



ReleaseSearchServerVersion is the version of one search engine in a
release.



_Appears in:_
- [ReleaseSearchServerSpec](#releasesearchserverspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `engine` _[SearchEngine](#searchengine)_ | Engine is the search engine of this entry. The only value is<br />elasticsearch. |  | Enum: [elasticsearch] <br />Required: \{\} <br /> |
| `version` _string_ | Version is the version of the search engine, as a full semantic<br />version. It has its own patch line, so it does not follow the Camunda<br />version. A server refuses an effective version below the floor of its<br />engine. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Required: \{\} <br /> |


#### RestoreProgress



RestoreProgress is the part of a restore status that every restore kind
has. Each restore status embeds it inline, so its fields appear directly
in the status.



_Appears in:_
- [LogicalRestoreRDBMSStatus](#logicalrestorerdbmsstatus)
- [LogicalRestoreSearchStatus](#logicalrestoresearchstatus)
- [PointInTimeRestoreStatus](#pointintimerestorestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `targetClusterUID` _[UID](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#uid-types-pkg)_ | TargetClusterUID records the identity of the target cluster. A cluster<br />that is deleted and created again with the same name is another<br />cluster, and this restore does not apply to it. |  | Optional: \{\} <br /> |
| `brokers` _integer_ | Brokers is the broker count of the broker StatefulSet. The operator<br />records it before the restore deletes a volume. It sets how many<br />volumes the restore creates again and how many Jobs run. |  | Optional: \{\} <br /> |
| `primaryJobNames` _string array_ | PrimaryJobNames are the restore application Jobs, one for each broker,<br />in broker order. The operator records them before it creates the Jobs.<br />A completed restore removes these Jobs. The logs of these Jobs explain<br />a failed restore. |  | Optional: \{\} <br /> |
| `recreatedClaims` _string array_ | RecreatedClaims names the broker data claims that the restore deleted<br />and created again. Thus the restore does not delete a claim two times. |  | Optional: \{\} <br /> |
| `firstFailedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | FirstFailedAt is when a dependency of the running restore first stopped<br />resolving. The grace period starts at this time. The field can clear if<br />the dependency recovers before the restore deletes target indices or<br />records a recreated broker volume or a broker Job. After that point, the<br />field stays set, so a dependency that fails and recovers again and<br />again does not reset the grace period. |  | Optional: \{\} <br /> |
| `clusterSuspended` _boolean_ | ClusterSuspended records that this restore suspended its target<br />cluster. The restore removes that suspension when it reaches<br />Completed. A cluster that its owner suspended has no such record, so<br />it stays suspended. The cluster of a failed restore also stays<br />suspended. |  | Optional: \{\} <br /> |
| `terminalReason` _string_ | TerminalReason is the Ready reason that the operator recorded when the<br />restore reached its final phase. |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage names the failed phase and its error. The Ready<br />condition has the same message. |  | Optional: \{\} <br /> |
| `completionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | CompletionTime is when the restore reached a final phase. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state of the restore. |  | Optional: \{\} <br /> |


#### RetainedBackups



RetainedBackups limits the backups that a schedule keeps, for each final
phase. When the count of a phase is more than its limit, the operator
deletes the oldest backups of that phase. The deletion also tries to
remove their stored backup data.



_Appears in:_
- [BackupScheduleAttachment](#backupscheduleattachment)
- [BackupScheduleSpec](#backupschedulespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `completed` _integer_ | Completed is how many completed backups the schedule keeps. | 7 | Minimum: 1 <br />Optional: \{\} <br /> |
| `failed` _integer_ | Failed is how many failed backups the schedule keeps. With zero, the<br />operator deletes a failed backup soon after it fails. | 3 | Minimum: 0 <br />Optional: \{\} <br /> |


#### S3Credentials



S3Credentials holds the static keys of an S3 bucket.



_Appears in:_
- [S3StorageAuth](#s3storageauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretRef` _[S3CredentialsSecretRef](#s3credentialssecretref)_ | SecretRef names the Secret keys that hold the access-key pair. |  |  |


#### S3CredentialsSecretRef



S3CredentialsSecretRef references an access-key pair in a Secret in the
namespace of the contract.



_Appears in:_
- [S3Credentials](#s3credentials)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the Secret that holds the keys. |  | MinLength: 1 <br /> |
| `accessKeyIdKey` _string_ | AccessKeyIDKey is the key in the Secret that holds the access key ID. |  | MinLength: 1 <br /> |
| `secretAccessKeyKey` _string_ | SecretAccessKeyKey is the key in the Secret that holds the secret<br />access key. |  | MinLength: 1 <br /> |


#### S3Storage



S3Storage describes an S3 or S3-compatible bucket.



_Appears in:_
- [ObjectStorageConfigSpec](#objectstorageconfigspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `bucketName` _string_ | BucketName is the name of the bucket, as storage client SDKs use it. |  | MinLength: 1 <br /> |
| `basePath` _string_ | BasePath is the key prefix under which consumers write objects,<br />without leading or trailing slashes. Empty means the bucket root. |  | Pattern: `^[^/]+(/[^/]+)*$` <br />Optional: \{\} <br /> |
| `region` _string_ | Region is the region of the bucket. Required unless endpoint is set. |  | Optional: \{\} <br /> |
| `endpoint` _string_ | Endpoint is the URL of an S3-compatible store (MinIO, Ceph, and more).<br />Empty means AWS S3, addressed through region. |  | Optional: \{\} <br /> |
| `forcePathStyle` _boolean_ | ForcePathStyle forces path-style bucket addressing. Set it for<br />S3-compatible stores that do not serve virtual-hosted-style requests. |  | Optional: \{\} <br /> |
| `auth` _[S3StorageAuth](#s3storageauth)_ | Auth selects how consumers authenticate. An absent block means<br />workload identity through the ServiceAccount. | \{ type:workloadIdentity \} | Optional: \{\} <br /> |


#### S3StorageAuth



S3StorageAuth selects how consumers authenticate against an S3 bucket.



_Appears in:_
- [S3Storage](#s3storage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ObjectStorageAuthType](#objectstorageauthtype)_ | Type is the authentication choice. Defaults to workloadIdentity. | workloadIdentity | Enum: [workloadIdentity credentials] <br />Optional: \{\} <br /> |
| `workloadIdentity` _[S3WorkloadIdentity](#s3workloadidentity)_ | WorkloadIdentity names the trusted principal. It is valid only with<br />type workloadIdentity. With an empty or absent block, the operator adds<br />no annotation. The identity must then be bound on the cloud side, for<br />example with EKS Pod Identity. |  | Optional: \{\} <br /> |
| `credentials` _[S3Credentials](#s3credentials)_ | Credentials are static keys. Required with type credentials. Forbidden<br />with other types. |  | Optional: \{\} <br /> |


#### S3WorkloadIdentity



S3WorkloadIdentity names the AWS principal that the bucket trusts. With an
empty block, the operator adds no annotation to the ServiceAccount of the
consumer. The identity must then be bound on the cloud side, for example
with EKS Pod Identity.



_Appears in:_
- [S3StorageAuth](#s3storageauth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `roleArn` _string_ | RoleARN is the IAM role that consumers assume. When set, the operator<br />puts it in the eks.amazonaws.com/role-arn annotation of a ServiceAccount<br />that it creates for the consumer (IRSA). On an existing ServiceAccount,<br />add the annotation yourself. |  | Optional: \{\} <br /> |


#### SchedulingSpec



SchedulingSpec holds the scheduling constraints of the pods of a resource.
When a resource sets its own block, it replaces the complete scheduling
block of its preset. The two blocks never merge field by field.



_Appears in:_
- [BackupDumpSpec](#backupdumpspec)
- [CamundaClusterSpec](#camundaclusterspec)
- [CloudNativePGSettingsSpec](#cloudnativepgsettingsspec)
- [ConnectorsSpec](#connectorsspec)
- [ConsoleOverrides](#consoleoverrides)
- [ConsoleSpec](#consolespec)
- [DumpPodSpec](#dumppodspec)
- [ECKSettingsSpec](#ecksettingsspec)
- [GatewaySpec](#gatewayspec)
- [IdentityOverrides](#identityoverrides)
- [IdentitySpec](#identityspec)
- [KeycloakOverrides](#keycloakoverrides)
- [ManagedKeycloakSpec](#managedkeycloakspec)
- [WebAppSpec](#webappspec)
- [WorkloadSpec](#workloadspec)
- [ZeebeSpec](#zeebespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `nodeAffinity` _[NodeAffinity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#nodeaffinity-v1-core)_ | NodeAffinity rules for the pods. |  | Optional: \{\} <br /> |
| `podAffinity` _[PodAffinity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#podaffinity-v1-core)_ | PodAffinity rules for the pods. |  | Optional: \{\} <br /> |
| `podAntiAffinity` _[PodAntiAffinity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#podantiaffinity-v1-core)_ | PodAntiAffinity rules for the pods. When this field is absent, the pods<br />of a Camunda process prefer separate nodes: the operator adds one<br />preferred rule with the topology key kubernetes.io/hostname. An empty<br />value (\{\}) turns that rule off, and a value with rules replaces it.<br />Elasticsearch and PostgreSQL pods prefer separate nodes too, and the<br />field has the same effect on them. A rule without a labelSelector<br />selects the pods of the same workload. The pod of a dump Job gets no<br />default rule and no default labelSelector. |  | Optional: \{\} <br /> |
| `topologySpreadConstraints` _[TopologySpreadConstraint](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#topologyspreadconstraint-v1-core) array_ | TopologySpreadConstraints spread the pods over zones, nodes, or another<br />topology. A constraint without a labelSelector counts the pods of the<br />same workload. The pod of a dump Job gets no default labelSelector. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#toleration-v1-core) array_ | Tolerations for the pods. |  | Optional: \{\} <br /> |


#### ScratchVolumeSpec



ScratchVolumeSpec sizes the volume that holds a database dump until the
upload. An unset block is an emptyDir with the limits of the node. A large
database can fill it.



_Appears in:_
- [BackupDumpSpec](#backupdumpspec)
- [DumpPodSpec](#dumppodspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `sizeLimit` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#quantity-resource-api)_ | SizeLimit is the size of the emptyDir that holds the dump. Set it to<br />the size the dump needs, with room to spare. |  | Optional: \{\} <br /> |
| `storageClassName` _string_ | StorageClassName makes the scratch volume a PersistentVolumeClaim of<br />this class, not an emptyDir. Use it when the dump is larger than the<br />ephemeral storage of a node. |  | Optional: \{\} <br /> |


#### SearchConfig



SearchConfig is the namespaced contract CRD that tells a consumer where a
search engine is and how to authenticate against it. A CamundaCluster
names it in spec.storage.search, in its own namespace.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `SearchConfig` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[SearchConfigSpec](#searchconfigspec)_ | spec defines the desired state of SearchConfig |  | Required: \{\} <br /> |
| `status` _[SearchConfigStatus](#searchconfigstatus)_ | status defines the observed state of SearchConfig |  | Optional: \{\} <br /> |


#### SearchConfigSpec



SearchConfigSpec tells a consumer where a search engine is and how to
authenticate against it.



_Appears in:_
- [SearchConfig](#searchconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `engine` _[SearchEngine](#searchengine)_ | Engine is the search engine at the endpoint. The only value is<br />elasticsearch. It cannot change after the SearchConfig is created.<br />To move to another engine, create a new SearchConfig. |  | Enum: [elasticsearch] <br /> |
| `endpoint` _string_ | Endpoint is the HTTP(S) endpoint of the search engine. |  |  |
| `credentialsSecretRef` _[LocalCredentialsSecretRef](#localcredentialssecretref)_ | CredentialsSecretRef names a basic-auth user with read and write<br />access to the Camunda indices. |  |  |
| `caSecretRef` _[LocalSecretKeyRef](#localsecretkeyref)_ | CASecretRef names the CA bundle that consumers use to verify the TLS<br />certificate of the endpoint. Set it when a well-known CA did not sign<br />the certificate of the endpoint. An example is the self-signed<br />certificate of a cluster that ECK runs. Omit it for an endpoint with a<br />publicly trusted certificate. It is valid only with an https endpoint. |  | Optional: \{\} <br /> |
| `snapshotRepository` _string_ | SnapshotRepository names the snapshot repository in this Elasticsearch<br />cluster that backups write to. A SearchServer of the class eck with a<br />backupStorage registers the repository and sets this field in the<br />SearchConfig that it publishes. For an Elasticsearch cluster that this<br />operator does not manage, register the repository yourself and then<br />set this field. A cluster that takes backups needs it, and reports<br />Ready reason InvalidReference without it. The operator asks the server<br />whether the repository is registered, and reports the answer in the<br />condition SnapshotRepositoryReady. The name is part of a URL path of<br />the Elasticsearch API, so it permits only a small set of characters. |  | MaxLength: 253 <br />Pattern: `^[a-zA-Z0-9][a-zA-Z0-9._-]*$` <br />Optional: \{\} <br /> |
| `nodeCount` _integer_ | NodeCount is the number of data nodes of the Elasticsearch cluster. A<br />SearchServer of the class eck sets it in the SearchConfig that it<br />publishes. For an Elasticsearch cluster that this operator does not<br />manage, set it yourself.<br />A consumer that sets no index replica count of its own gets 0 replicas<br />on one node and 1 replica on two or more nodes. Without a node count,<br />the consumer keeps the default of the Camunda application. |  | Minimum: 1 <br />Optional: \{\} <br /> |


#### SearchConfigStatus



SearchConfigStatus is the observed validation state of a SearchConfig.



_Appears in:_
- [SearchConfig](#searchconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the operator processed. |  | Optional: \{\} <br /> |
| `serverVersion` _string_ | ServerVersion is the version that the Elasticsearch server reported the<br />last time that the operator reached it, for example "9.4.10". A<br />CamundaCluster on this contract compares it with the Elasticsearch<br />floor of its Camunda minor. The cluster waits until the version<br />describes the server at the current endpoint. |  | Optional: \{\} <br /> |
| `probedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | ProbedAt is when the operator last reached the server and read<br />ServerVersion. The operator reaches the server again after a change to<br />the spec or to its Secrets, and at a regular interval. A failed attempt<br />does not change this field.<br />A change to the endpoint clears this field, ServerVersion, and<br />ProbedEndpoint, because they describe the server of the old endpoint. A<br />change to another field does not clear them. |  | Optional: \{\} <br /> |
| `probedEndpoint` _string_ | ProbedEndpoint is the endpoint that the last probe reached. With it,<br />the operator knows whether a spec change moves the server. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current validation state. The Ready condition<br />has the reasons Healthy, MissingSecret, InvalidReference, or<br />ConnectionFailed. The SnapshotRepositoryReady condition reports whether<br />the repository of spec.snapshotRepository is registered in the server.<br />Its reason is Registered (True), Missing (False), or NotProbed<br />(Unknown) when the operator did not get an answer. The condition is<br />absent when spec.snapshotRepository is empty, and it never changes<br />Ready. |  | Optional: \{\} <br /> |


#### SearchEngine

_Underlying type:_ _string_

SearchEngine is the search engine that a SearchConfig connects to.

_Validation:_
- Enum: [elasticsearch]

_Appears in:_
- [ReleaseSearchServerVersion](#releasesearchserverversion)
- [SearchConfigSpec](#searchconfigspec)
- [SearchServerSpec](#searchserverspec)

| Field | Description |
| --- | --- |
| `elasticsearch` |  |


#### SearchServer



SearchServer is one search server. The controller that its
SearchServerClass names provides it, and only that controller writes its
status. A server of a class that no controller serves has no status. The
server publishes its connection details as a SearchConfig, which a
CamundaCluster names in spec.storage.search.

On create, the name must be a DNS-1035 label of at most 36 characters, so
that each class can name its resources after the server.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `SearchServer` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[SearchServerSpec](#searchserverspec)_ | spec defines the desired state of SearchServer |  | Required: \{\} <br /> |
| `status` _[SearchServerStatus](#searchserverstatus)_ | status defines the observed state of SearchServer |  | Optional: \{\} <br /> |


#### SearchServerClass



SearchServerClass is a cluster-scoped kind that names the controller that
serves a kind of search server, and the settings of that controller. The
operator creates the class eck with the settings default of ECKSettings at
its start, when they do not exist.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `core.camunda.io/v1` | | |
| `kind` _string_ | `SearchServerClass` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[SearchServerClassSpec](#searchserverclassspec)_ | spec defines the desired state of SearchServerClass |  | Required: \{\} <br /> |
| `status` _[SearchServerClassStatus](#searchserverclassstatus)_ | status defines the observed state of SearchServerClass |  | Optional: \{\} <br /> |


#### SearchServerClassSpec



SearchServerClassSpec defines the desired state of SearchServerClass.



_Appears in:_
- [SearchServerClass](#searchserverclass)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `controller` _string_ | Controller names the controller that serves the search servers of this<br />class, as a name with a domain prefix, for example camunda.io/eck. The<br />operator serves the class camunda.io/eck. A class that no controller<br />serves gets no status. Controller cannot change after the class is<br />created. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/[a-z0-9]([-a-z0-9._]*[a-z0-9])?$` <br />Required: \{\} <br /> |
| `parametersRef` _[ClassParametersRef](#classparametersref)_ | ParametersRef names a cluster-scoped object that holds the settings of<br />the controller for this class. Its kind depends on the controller. The<br />class camunda.io/eck reads an ECKSettings of providers.camunda.io. When<br />the object is missing, or is of a kind that the controller does not<br />read, Accepted is False with the reason InvalidParameters. |  | Optional: \{\} <br /> |
| `sizes` _[ServerSizeOffer](#serversizeoffer) array_ | Sizes are the sizes that the class offers. Each entry has a name, a<br />description, and a size. A tool such as the fleet manager copies the<br />values of an offer into a new server. A server does not keep the name<br />of the offer, so a change to an offer changes no server. A class<br />without sizes offers free input. A class offers at most 32 sizes.<br />An amount of an offer must not be negative, and a limit must not be<br />less than its request. When an offer breaks one of these rules,<br />Accepted is False with the reason InvalidSizes. The message names the<br />offer, the resource, and the amount. The servers of the class do not<br />read the offers, so they keep running. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### SearchServerClassStatus



SearchServerClassStatus is the observed state of a SearchServerClass. Only
the controller that the class names writes it.



_Appears in:_
- [SearchServerClass](#searchserverclass)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the controller of the<br />class processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state of the class. The Accepted<br />condition has the reasons Accepted, InvalidParameters, and InvalidSizes. |  | Optional: \{\} <br /> |


#### SearchServerSpec



SearchServerSpec defines the desired state of SearchServer.



_Appears in:_
- [SearchServer](#searchserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `class` _string_ | Class names the cluster-scoped SearchServerClass of the server. The<br />controller that the class names provides the server. Class cannot<br />change after the server is created. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Required: \{\} <br /> |
| `engine` _[SearchEngine](#searchengine)_ | Engine is the search engine that the server runs. The only value is<br />elasticsearch. A server whose class does not serve its engine is not<br />Ready, with the reason EngineNotServed. Engine cannot change after the<br />server is created. To move to another engine, create a new server. |  | Enum: [elasticsearch] <br />Required: \{\} <br /> |
| `releaseRef` _string_ | ReleaseRef names a cluster-scoped CamundaRelease that provides the<br />version of the engine. A version on the server wins over the release. |  | Optional: \{\} <br /> |
| `version` _string_ | Version is the version of the engine to run, as a full semantic<br />version. For elasticsearch, the server refuses a version below 8.19,<br />and 9.0 and 9.1, also from the release, with Ready reason<br />UnsupportedVersion. Camunda 8.10 needs Elasticsearch 8.19 or later, or<br />9.4 or later. Required unless the release provides it. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `size` _[ServerSize](#serversize)_ | Size is the size of each instance of the server. A class reads one form<br />of it. A class that runs the search engine in pods reads<br />size.resources. A class that orders a managed search service reads<br />size.instanceClass. A server that lacks the form of its class is not<br />Ready, with the reason SizeFormMissing. An amount must not be negative,<br />and a limit must not be less than its request. |  | Optional: \{\} <br /> |
| `instances` _integer_ | Instances is the number of instances of the server. Defaults to 1. One<br />instance has no failover. If its node goes away, the server is down<br />until the volume is attached again. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `storage` _[ServerStorage](#serverstorage)_ | Storage is the storage of each instance of the server. A managed search<br />service can run without it. Storage cannot be removed once set. |  | Optional: \{\} <br /> |
| `backupStorage` _[ServerBackupStorage](#serverbackupstorage)_ | BackupStorage names the bucket for the backups of the server. The class<br />registers a snapshot repository in that bucket and publishes its name<br />in the SearchConfig. A CamundaCluster on this server needs it for<br />backups. The CamundaCluster must reference the same bucket. A class<br />that keeps its own backups lists this field in status.ignoredFields. |  | Optional: \{\} <br /> |
| `identity` _[ServerIdentity](#serveridentity)_ | Identity is the identity of the workloads of the server. |  | Optional: \{\} <br /> |
| `searchConfig` _string_ | SearchConfig names the SearchConfig that the server publishes in its<br />namespace. It holds the endpoint and the generated credentials of the<br />server. A CamundaCluster names it in spec.storage.search.<br />When a SearchConfig of that name exists and the server does not control<br />it, the server does not change it, and StorageContractReady reports<br />ContractTaken. Set another name in spec.searchConfig, or delete that<br />SearchConfig. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Required: \{\} <br /> |
| `suspend` _boolean_ | Suspend stops the instances of the server and keeps their data.<br />Defaults to false. When you set the field back to false, the instances<br />start again on the same data. |  | Optional: \{\} <br /> |


#### SearchServerStatus



SearchServerStatus is the observed state of a SearchServer.



_Appears in:_
- [SearchServer](#searchserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the controller of the<br />class processed. |  | Optional: \{\} <br /> |
| `version` _string_ | Version is the version of the engine that the server runs, as a full<br />semantic version. It comes from the server or from its release. During an<br />upgrade, or when the class cannot apply the change, the old version can<br />still run. It is empty until the controller of the class resolves the<br />references of the server for the first time. |  | Optional: \{\} <br /> |
| `ignoredFields` _string array_ | IgnoredFields lists each field of the spec that is set and that the<br />class of the server does not use. Each entry is a path from spec, for<br />example size.instanceClass. |  | Optional: \{\} <br /> |
| `snapshotRepository` _string_ | SnapshotRepository is the snapshot repository that the controller of<br />the class registered in the search engine for this server. The published<br />SearchConfig holds the same name. It is empty until the first<br />registration succeeds. It shows the last registration that succeeded,<br />not a new check that the repository still exists. |  | Optional: \{\} <br /> |
| `volumes` _[VolumeStatus](#volumestatus) array_ | Volumes lists the bound data PersistentVolumeClaims of the server and<br />the capacity that each one reports, sorted by name. |  | Optional: \{\} <br /> |
| `provider` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | Provider is the state that the controller of the class keeps for the<br />server. Only that controller writes and reads it. Its keys are not part<br />of the API, and no other reader can depend on them. |  | Type: object <br />Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions represent the current state. Ready holds the reason of a<br />failed check (ClassNotAccepted, SizeFormMissing, StorageSizeMissing,<br />EngineNotServed, InvalidReference, UnsupportedVersion, MissingSecret,<br />and more), or the state of the server. A class controller can report<br />more condition types. The class eck reports CredentialsReady,<br />ElasticsearchReady, StorageContractReady, KeystoreReady,<br />SnapshotRepositoryReady, and MetricsReady. |  | Optional: \{\} <br /> |


#### SecretCacheSpec



SecretCacheSpec configures the cache of resolved secrets.



_Appears in:_
- [SecretsSpec](#secretsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ttl` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#duration-v1-meta)_ | TTL is how long the cluster serves a resolved secret from the cache<br />before it reads the store again. It is a whole number of minutes, at<br />least 1m. Camunda defaults to 20m. |  | MaxLength: 32 <br />Type: string <br />Optional: \{\} <br /> |
| `maxSize` _integer_ | MaxSize is the largest number of secrets in the cache. Camunda<br />defaults to 1000. |  | Minimum: 1 <br />Optional: \{\} <br /> |


#### SecretKeyRef



SecretKeyRef references one value in a Secret in a named namespace. A
cluster-scoped kind uses it, because it has no namespace of its own. A
namespaced kind uses LocalSecretKeyRef.



_Appears in:_
- [CamundaPlatformConfigSpec](#camundaplatformconfigspec)
- [ConfidentialClientSpec](#confidentialclientspec)
- [ManagementAuthConfigSpec](#managementauthconfigspec)
- [OIDCSpec](#oidcspec)
- [WebModelerAPIClientSpec](#webmodelerapiclientspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the Secret that holds the value. |  | MinLength: 1 <br /> |
| `namespace` _string_ | Namespace is the namespace of the Secret. |  | MinLength: 1 <br /> |
| `key` _string_ | Key is the key in the Secret that holds the value. |  | MinLength: 1 <br /> |


#### SecretStoreBatchSpec



SecretStoreBatchSpec configures the batch reads of an AWS store.



_Appears in:_
- [AWSSecretStoreSpec](#awssecretstorespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled turns the batch reads on. Camunda defaults to false. |  | Optional: \{\} <br /> |
| `size` _integer_ | Size is the largest number of secrets in one batch read. Camunda<br />defaults to 20. |  | Maximum: 20 <br />Minimum: 1 <br />Optional: \{\} <br /> |


#### SecretStoreSpec



SecretStoreSpec selects the store of a cluster. Exactly one of file, aws,
and gcp is set.



_Appears in:_
- [SecretsSpec](#secretsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `file` _[FileSecretStoreSpec](#filesecretstorespec)_ | File reads secrets from Kubernetes Secrets in the namespace of the<br />cluster. |  | Optional: \{\} <br /> |
| `aws` _[AWSSecretStoreSpec](#awssecretstorespec)_ | AWS reads secrets from AWS Secrets Manager. |  | Optional: \{\} <br /> |
| `gcp` _[GCPSecretStoreSpec](#gcpsecretstorespec)_ | GCP reads secrets from GCP Secret Manager. |  | Optional: \{\} <br /> |


#### SecretsSpec



SecretsSpec configures the secret store that a cluster resolves process
secrets from. It is the Camunda configuration camunda.secrets, with the
store ID default. It needs Camunda 8.10 or later.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `store` _[SecretStoreSpec](#secretstorespec)_ | Store is the one store that the cluster reads secrets from. |  |  |
| `cache` _[SecretCacheSpec](#secretcachespec)_ | Cache configures the cache of resolved secrets. When it is not set,<br />Camunda keeps its defaults: a ttl of 20m and a maxSize of 1000. |  | Optional: \{\} <br /> |


#### ServerBackupStorage



ServerBackupStorage names the bucket for the backups of a server.



_Appears in:_
- [DatabaseServerSpec](#databaseserverspec)
- [SearchServerSpec](#searchserverspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `objectStorageRef` _string_ | ObjectStorageRef names an ObjectStorageConfig in the namespace of the<br />server. The server writes under a prefix of that bucket that only this<br />server uses. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Required: \{\} <br /> |


#### ServerIdentity



ServerIdentity is the identity of the workloads of a server.



_Appears in:_
- [DatabaseServerSpec](#databaseserverspec)
- [SearchServerSpec](#searchserverspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serviceAccountName` _string_ | ServiceAccountName is the ServiceAccount of the workloads of the server.<br />A class that runs pods creates it and runs each pod under it. The<br />server takes over an existing ServiceAccount of that name that no other<br />owner controls, and Kubernetes deletes the account with the server. When<br />unset, the class chooses the name. It cannot be added, changed, or<br />removed after the server is created. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Optional: \{\} <br /> |
| `serviceAccountAnnotations` _object (keys:string, values:string)_ | ServiceAccountAnnotations are set on that ServiceAccount. Usually these<br />are workload-identity annotations (IRSA, GCP Workload Identity, and<br />more) that give the workloads access to cloud resources. An annotation<br />set here wins over an annotation that the server adds with the same key. |  | Optional: \{\} <br /> |


#### ServerResources



ServerResources are the CPU and memory of each instance of a server. An
amount must not be negative, and a limit must not be less than its request.



_Appears in:_
- [ServerSize](#serversize)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `requests` _[CPUAndMemory](#cpuandmemory)_ | Requests are the CPU and memory that the scheduler keeps free for each<br />instance. |  | Optional: \{\} <br /> |
| `limits` _[CPUAndMemory](#cpuandmemory)_ | Limits are the most CPU and memory that each instance can use. |  | Optional: \{\} <br /> |


#### ServerSize



ServerSize is the size of a server. It has two forms. A class that runs the
server in pods reads resources. A class that orders a managed service from a
cloud provider reads instanceClass. A size can set both forms, so that one
value suits each kind of class.



_Appears in:_
- [DatabaseServerSpec](#databaseserverspec)
- [SearchServerSpec](#searchserverspec)
- [ServerSizeOffer](#serversizeoffer)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[ServerResources](#serverresources)_ | Resources are the CPU and memory of each instance of the server. |  | Optional: \{\} <br /> |
| `instanceClass` _string_ | InstanceClass is the instance type of a managed service, as the cloud<br />provider names it, for example db.t4g.medium. |  | MaxLength: 63 <br />Pattern: `^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$` <br />Optional: \{\} <br /> |


#### ServerSizeOffer



ServerSizeOffer is one size that a class offers.



_Appears in:_
- [DatabaseServerClassSpec](#databaseserverclassspec)
- [SearchServerClassSpec](#searchserverclassspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name identifies the offer in the class, for example small. |  | MaxLength: 63 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Required: \{\} <br /> |
| `description` _string_ | Description tells a person what the offer is for, for example "For<br />development". |  | MaxLength: 256 <br />Optional: \{\} <br /> |
| `size` _[ServerSize](#serversize)_ | Size is the size that the offer gives a server. |  | Required: \{\} <br /> |


#### ServerStorage



ServerStorage is the storage of each instance of a server.



_Appears in:_
- [DatabaseServerSpec](#databaseserverspec)
- [SearchServerSpec](#searchserverspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `size` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#quantity-resource-api)_ | Size is the size of the data volume of each instance. A class that runs<br />the server in pods needs it. A server of such a class without it is not<br />Ready, with the reason StorageSizeMissing.<br />Size can be added later. Once set, it cannot decrease and cannot be<br />removed, because a data volume cannot become smaller in place. |  | Optional: \{\} <br /> |
| `className` _string_ | ClassName is the StorageClass of the data volumes. When unset, the class<br />of the server chooses the StorageClass. ClassName cannot change once<br />set. |  | MaxLength: 253 <br />MinLength: 1 <br />Optional: \{\} <br /> |
| `encryption` _[ServerStorageEncryption](#serverstorageencryption)_ | Encryption is the key that encrypts the data at rest, for a class that<br />can use a key of its own. Encryption cannot change once set. |  | Optional: \{\} <br /> |


#### ServerStorageEncryption



ServerStorageEncryption names the key that encrypts the data of a server
at rest.



_Appears in:_
- [ServerStorage](#serverstorage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `keyRef` _string_ | KeyRef names the key, as the class of the server reads it, for example<br />the ARN of a key in AWS KMS. |  | MaxLength: 2048 <br />MinLength: 1 <br />Required: \{\} <br /> |


#### ServiceAccountSpec



ServiceAccountSpec configures the ServiceAccount of the pods of a resource.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)
- [CamundaManagementClusterSpec](#camundamanagementclusterspec)
- [ConnectorsSpec](#connectorsspec)
- [ConsoleSpec](#consolespec)
- [HubSpec](#hubspec)
- [IdentitySpec](#identityspec)
- [ManagedKeycloakSpec](#managedkeycloakspec)
- [WebModelerSpec](#webmodelerspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the ServiceAccount. When empty, the operator<br />derives the name from the name of the resource, as the doc of each kind<br />states. The cloud provider uses this name. A workload identity that<br />needs no annotation, such as EKS Pod Identity, binds the principal<br />system:serviceaccount:&lt;namespace&gt;:&lt;name&gt;. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |
| `create` _boolean_ | Create makes the operator create and own the ServiceAccount. Defaults<br />to true. False names a ServiceAccount that already exists. The operator<br />then does not create, annotate, or own it. If it does not exist, Ready<br />reports InvalidReference. Ready does not report it for connectors that<br />are not enabled. It also does not report it for a component of a<br />CamundaManagementCluster that does not run.<br />While create is false, the operator never takes ownership of the<br />ServiceAccount, because it deletes an owned one with the resource. A<br />switch to false removes the owner reference from the account that the<br />operator created. The account then stays when the resource is deleted.<br />With create true, the operator owns and annotates the account of that<br />name, also one that it did not create. An account that another<br />resource controls is not taken over, and the apply fails. |  | Optional: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ | Annotations to set on the ServiceAccount that the operator creates.<br />Usually these are workload-identity annotations (IRSA, GCP Workload<br />Identity, and more) that give the pods access to cloud resources, such<br />as the snapshot bucket for backups. Except on connectors.serviceAccount<br />of a CamundaCluster, the operator also adds the identity annotation of<br />each referenced bucket that names an identity. An annotation set here<br />wins over it. With create false, the operator sets no annotation. Add them<br />to the existing ServiceAccount yourself. |  | Optional: \{\} <br /> |


#### ServiceMonitorSpec



ServiceMonitorSpec configures the Prometheus ServiceMonitors of a resource
that runs workloads. The kind of the resource sets what Prometheus scrapes.
Elasticsearch serves no Prometheus endpoint, so a SearchServer of the class
eck deploys the prometheus-community elasticsearch_exporter and scrapes it. A
CamundaCluster scrapes /actuator/prometheus of every process. The operator
creates the ServiceMonitor only when the Kubernetes cluster serves the kind.



_Appears in:_
- [ClusterMonitoringSpec](#clustermonitoringspec)
- [ECKMonitoring](#eckmonitoring)
- [OptimizeMonitoringSpec](#optimizemonitoringspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled creates the ServiceMonitors (and, for a SearchServer of the<br />class eck, the exporter) when true. Defaults to false. |  | Optional: \{\} <br /> |
| `labels` _object (keys:string, values:string)_ | Labels are extra labels applied to the ServiceMonitor. |  | Optional: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ | Annotations are extra annotations applied to the ServiceMonitor. |  | Optional: \{\} <br /> |




#### VolumeStatus



VolumeStatus is the observed size of one data PersistentVolumeClaim of a
cluster. A status lists one entry for each bound claim, sorted by name.
Thus it also shows a resize of one claim outside the spec, for example by
an auto-resize controller.



_Appears in:_
- [CamundaClusterStatus](#camundaclusterstatus)
- [SearchServerStatus](#searchserverstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the PersistentVolumeClaim. |  |  |
| `capacity` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#quantity-resource-api)_ | Capacity is the storage capacity that the bound claim reports. |  |  |


#### WebAppSpec



WebAppSpec configures one of the web applications Operate, Tasklist, and
Admin.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `mode` _[ComponentMode](#componentmode)_ | Mode selects a Deployment of the unified binary that serves only this<br />application (Standalone) or the nearest standalone host up the chain<br />(Embedded). Defaults to Embedded. The workload fields have an effect<br />only in Standalone mode. The exception is extraEnv and extraEnvFrom: in<br />Embedded mode, they apply to the host process. |  | Enum: [Standalone Embedded] <br />Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas is the number of pods of this process. Defaults to 1. On a<br />CamundaCluster it has no effect on an embedded web application. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the container of this process. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. On a CamundaCluster, an entry here wins over a top-level entry<br />with the same name. The entries of an embedded web application apply to<br />its host process.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the pods of this process. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the pods of this process. In a<br />CamundaCluster, the keys camunda.io/config-hash and<br />camunda.io/service-account-hash belong to the operator, and a value for<br />them does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the pods of this process.<br />When set, it replaces all other scheduling blocks for this process, with<br />no merge. On a CamundaCluster, these are the top-level block and the<br />block of a preset. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many pods of this process the drain of a<br />node can stop at the same time. By default, a process with two or more<br />replicas loses at most one pod at a time. It has no effect on an<br />embedded web application, and none on the importer of a CamundaOptimize,<br />which runs one pod. |  | Optional: \{\} <br /> |


#### WebModelerAPIClientSpec



WebModelerAPIClientSpec is the client of the Web Modeler API. Web Modeler
validates two audiences: one for the API that its own user interface calls,
and one for the public API that your applications call.



_Appears in:_
- [ManagementClients](#managementclients)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientId` _string_ | ClientID is the client id at the identity provider. |  | MinLength: 1 <br /> |
| `audience` _string_ | Audience is the audience that the component validates in access tokens.<br />Empty means the client id. |  | Optional: \{\} <br /> |
| `clientSecretRef` _[SecretKeyRef](#secretkeyref)_ | ClientSecretRef names the Secret key that holds the client secret. |  |  |
| `publicApiAudience` _string_ | PublicAPIAudience is the audience of the Web Modeler public API. Empty<br />means web-modeler-public-api. |  | Optional: \{\} <br /> |


#### WebModelerMailSpec



WebModelerMailSpec configures the SMTP server of Web Modeler or of Hub.



_Appears in:_
- [HubOverrides](#huboverrides)
- [HubSpec](#hubspec)
- [WebModelerOverrides](#webmodeleroverrides)
- [WebModelerSpec](#webmodelerspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `smtpHost` _string_ | SMTPHost is the host name of the SMTP server. |  | MinLength: 1 <br /> |
| `smtpPort` _integer_ | SMTPPort is the port of the SMTP server. Defaults to 587. | 587 | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `fromAddress` _string_ | FromAddress is the address that Web Modeler or Hub sends from. |  | MinLength: 3 <br /> |
| `fromName` _string_ | FromName is the display name of the sender of Web Modeler or Hub mail. |  | Optional: \{\} <br /> |
| `tls` _boolean_ | TLS turns STARTTLS on. Defaults to true. |  | Optional: \{\} <br /> |
| `credentialsSecretRef` _[LocalCredentialsSecretRef](#localcredentialssecretref)_ | CredentialsSecretRef names the Secret with the user and the password of<br />the SMTP server. Leave it unset for a server that needs no credentials. |  | Optional: \{\} <br /> |


#### WebModelerSpec



WebModelerSpec configures Web Modeler. Web Modeler runs as two workloads:
the restapi process and the websockets process.



_Appears in:_
- [CamundaManagementClusterSpec](#camundamanagementclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Version is the Web Modeler version, as a full semantic version. The<br />operator refuses a version whose minor it does not support. |  | Pattern: `^\d+\.\d+\.\d+$` <br />Optional: \{\} <br /> |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Web Modeler. |  |  |
| `websocketsExternalUrl` _string_ | WebsocketsExternalURL is the URL where browsers reach the websockets<br />process. Web Modeler sends live updates through it. |  |  |
| `databaseConfigRef` _string_ | DatabaseConfigRef names the DatabaseConfig of the Web Modeler database,<br />in the namespace of this resource. Web Modeler needs its own PostgreSQL<br />database. |  | MinLength: 1 <br /> |
| `mail` _[WebModelerMailSpec](#webmodelermailspec)_ | Mail configures the SMTP server that Web Modeler sends notifications<br />through. Web Modeler does not start without it. |  |  |
| `serviceAccount` _[ServiceAccountSpec](#serviceaccountspec)_ | ServiceAccount gives the Web Modeler pods a ServiceAccount of their own.<br />When unset, they run under spec.serviceAccount. When set, they run<br />under &lt;name&gt;-web-modeler, or under name, and they do not get the access that a<br />plugin grants to the account of spec.serviceAccount. The name default<br />needs create false. |  | Optional: \{\} <br /> |
| `restapi` _[WorkloadSpec](#workloadspec)_ | Restapi configures the workload of the restapi process. |  | Optional: \{\} <br /> |
| `websockets` _[WorkloadSpec](#workloadspec)_ | Websockets configures the workload of the websockets process. |  | Optional: \{\} <br /> |


#### WorkloadSpec



WorkloadSpec holds the settings of one process: the size, the environment,
the pod metadata, and the scheduling. Every component block of a
CamundaCluster uses it, and so does each workload of a CamundaOptimize.



_Appears in:_
- [CamundaOptimizeSpec](#camundaoptimizespec)
- [ConnectorsSpec](#connectorsspec)
- [ConsoleOverrides](#consoleoverrides)
- [ConsoleSpec](#consolespec)
- [GatewaySpec](#gatewayspec)
- [HubOverrides](#huboverrides)
- [HubSpec](#hubspec)
- [IdentityOverrides](#identityoverrides)
- [IdentitySpec](#identityspec)
- [OptimizeAttachment](#optimizeattachment)
- [WebAppSpec](#webappspec)
- [WebModelerOverrides](#webmodeleroverrides)
- [WebModelerSpec](#webmodelerspec)
- [ZeebeSpec](#zeebespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `replicas` _integer_ | Replicas is the number of pods of this process. Defaults to 1. On a<br />CamundaCluster it has no effect on an embedded web application. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the container of this process. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. On a CamundaCluster, an entry here wins over a top-level entry<br />with the same name. The entries of an embedded web application apply to<br />its host process.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the pods of this process. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the pods of this process. In a<br />CamundaCluster, the keys camunda.io/config-hash and<br />camunda.io/service-account-hash belong to the operator, and a value for<br />them does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the pods of this process.<br />When set, it replaces all other scheduling blocks for this process, with<br />no merge. On a CamundaCluster, these are the top-level block and the<br />block of a preset. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many pods of this process the drain of a<br />node can stop at the same time. By default, a process with two or more<br />replicas loses at most one pod at a time. It has no effect on an<br />embedded web application, and none on the importer of a CamundaOptimize,<br />which runs one pod. |  | Optional: \{\} <br /> |


#### ZeebeSpec



ZeebeSpec configures the brokers. Zeebe is always a standalone StatefulSet
with persistent volumes.



_Appears in:_
- [CamundaClusterSpec](#camundaclusterspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `replicas` _integer_ | Replicas is the number of pods of this process. Defaults to 1. On a<br />CamundaCluster it has no effect on an embedded web application. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the container of this process. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. On a CamundaCluster, an entry here wins over a top-level entry<br />with the same name. The entries of an embedded web application apply to<br />its host process.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the pods of this process. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the pods of this process. In a<br />CamundaCluster, the keys camunda.io/config-hash and<br />camunda.io/service-account-hash belong to the operator, and a value for<br />them does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the pods of this process.<br />When set, it replaces all other scheduling blocks for this process, with<br />no merge. On a CamundaCluster, these are the top-level block and the<br />block of a preset. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many pods of this process the drain of a<br />node can stop at the same time. By default, a process with two or more<br />replicas loses at most one pod at a time. It has no effect on an<br />embedded web application, and none on the importer of a CamundaOptimize,<br />which runs one pod. |  | Optional: \{\} <br /> |
| `partitions` _integer_ | Partitions is the number of partitions. Defaults to 1. Once set, it can<br />neither be decreased nor removed. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `replicationFactor` _integer_ | ReplicationFactor is the number of brokers that hold a copy of each<br />partition. Defaults to 1. It must not exceed replicas. |  | Minimum: 1 <br />Optional: \{\} <br /> |
| `storageClassName` _string_ | StorageClassName is the StorageClass of the broker volumes. Defaults to<br />the default StorageClass of the Kubernetes cluster. The class cannot<br />change after the broker StatefulSet exists. The API server refuses a<br />change of a value that the CamundaCluster sets itself. A preset can<br />change the class, and a cluster that got its class from a preset can<br />set another one. A cluster whose broker StatefulSet exists, also a<br />suspended one, then keeps its class and records a<br />StorageClassChangeIgnored event. A cluster without a broker StatefulSet<br />takes the new class. Volumes that whenDeleted Retain kept from a<br />deleted cluster of the same name keep their class. |  | Optional: \{\} <br /> |
| `storageSize` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#quantity-resource-api)_ | StorageSize is the size of the data volume of each broker. Defaults to<br />10Gi. It can only grow. The API server refuses a change of this field<br />in a CamundaCluster to a smaller value. A smaller value is accepted when<br />the field was not set before, or when a preset lowers the size. A<br />cluster whose volumes are already larger then keeps that size and<br />records a StorageShrinkIgnored event.<br />When the size grows, the operator expands the existing claims in place.<br />The storage class must support volume expansion. |  | Optional: \{\} <br /> |
| `persistentVolumeClaimRetentionPolicy` _[PersistentVolumeClaimRetentionPolicy](#persistentvolumeclaimretentionpolicy)_ | PersistentVolumeClaimRetentionPolicy says what happens to the broker<br />volumes when the CamundaCluster is deleted. A scale-down and a<br />suspension always keep them. |  | Optional: \{\} <br /> |



## fleet.camunda.io/v1alpha1

Package v1alpha1 contains API Schema definitions for the fleet v1alpha1 API
group. The fleet manager writes the kinds of this group. An environment
sets the policy of its namespaces. A claim expands into a cluster or a
management cluster.

The v1alpha1 version has no compatibility promise. A later release can
change or remove any type, field, or value of this package.

### Resource Types
- [CamundaClusterClaim](#camundaclusterclaim)
- [CamundaManagementClusterClaim](#camundamanagementclusterclaim)
- [Environment](#environment)



#### BackupScheduleAttachment



BackupScheduleAttachment holds the BackupSchedule fields that a claim can
set. The claim controller sets the cluster reference to the cluster of the
claim.



_Appears in:_
- [ClusterAttachments](#clusterattachments)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `schedule` _string_ | Schedule is when the backups run: a five-field cron expression<br />(minute, hour, day of month, month, day of week), evaluated in UTC. |  | Pattern: `^\s*([0-9A-Za-z*?,/-]+\s+)\{4\}[0-9A-Za-z*?,/-]+\s*$` <br />Required: \{\} <br /> |
| `retained` _[RetainedBackups](#retainedbackups)_ | Retained limits how many backups of the schedule stay. Unset, the<br />defaults of the BackupSchedule apply. |  | Optional: \{\} <br /> |


#### CamundaClusterClaim



CamundaClusterClaim asks for one Camunda cluster. The cluster claim
controller expands it into a CamundaCluster of the same name, a
PluginRequest for each selection, and the attachments. The Environment of
the namespace sets which presets, releases, and registrations the claim can
use. The name is a DNS-1035 label of at most 40 characters. The claim adds
a suffix to it in the names of the resources that it writes, such as
&lt;claim&gt;-search-es-http.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `fleet.camunda.io/v1alpha1` | | |
| `kind` _string_ | `CamundaClusterClaim` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CamundaClusterClaimSpec](#camundaclusterclaimspec)_ | spec is the cluster that the claim asks for |  | Required: \{\} <br /> |
| `status` _[CamundaClusterClaimStatus](#camundaclusterclaimstatus)_ | status is the state of the claim |  | Optional: \{\} <br /> |


#### CamundaClusterClaimSpec



CamundaClusterClaimSpec is the cluster that a claim asks for. The cluster
claim controller expands it into a CamundaCluster, a PluginRequest for each
selection, and the attachments.



_Appears in:_
- [CamundaClusterClaim](#camundaclusterclaim)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `presetRef` _string_ | PresetRef names the CamundaClusterPreset of the cluster. When the<br />namespace belongs to an Environment, the Environment must list the<br />preset in spec.presets.camundaCluster. The claim controller checks a<br />change of an existing claim against the current Environment. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Required: \{\} <br /> |
| `releaseRef` _string_ | ReleaseRef names the CamundaRelease of the cluster, which sets its<br />versions. Empty means the default release of the Environment. The<br />claim controller checks a change of an existing claim against the<br />current Environment. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |
| `platformConfigRef` _string_ | PlatformConfigRef names the CamundaPlatformConfig of the cluster.<br />Empty means spec.platformConfigRef of the Environment. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |
| `cluster` _[CamundaClusterSpec](#camundaclusterspec)_ | Cluster holds the overrides of the cluster. It has the shape of the<br />CamundaCluster spec, and it merges over the preset and the release.<br />The API server refuses these fields here. suspend: false and an empty<br />presetRef, releaseRef, or backupStorageRef count as unset.<br />  - presetRef, releaseRef, platformConfigRef, and suspend: the claim<br />    has its own fields for them.<br />  - version and connectors.version: the release sets them. Use<br />    allowVersionDowngrade for a downgrade.<br />  - serviceAccount.name and connectors.serviceAccount.name: the claim<br />    controller sets them.<br />  - storage and backupStorageRef: the secondary-storage and<br />    backup-storage sections fill them.<br />A selected section fills these fields. The claim controller refuses a<br />claim that sets one of them with reason SlotConflict. Without a<br />selection in that section, the claim can set the field.<br />  - externalUrl: access.<br />  - serviceAccount.annotations: cloud-identity.<br />  - connectors.serviceAccount.annotations: connectors-permissions.<br />  - zeebe.storageClassName: volume-encryption. |  | Optional: \{\} <br /> |
| `plugins` _[PluginSelection](#pluginselection) array_ | Plugins are the registrations that the claim selects, one item for<br />each section and registration. The sections and their registrations<br />are fixed after creation. Only the parameters of a selection can<br />change. |  | MaxItems: 32 <br />Optional: \{\} <br /> |
| `attachments` _[ClusterAttachments](#clusterattachments)_ | Attachments are the resources that the claim controller attaches to<br />the cluster. |  | Optional: \{\} <br /> |
| `deletionPolicy` _[DeletionPolicy](#deletionpolicy)_ | DeletionPolicy says what happens to the resources of the plugin<br />requests when the claim is deleted. Delete deletes them. Orphan keeps<br />them. Empty means the deletion default that the claim recorded from its<br />Environment at creation, or Delete when it recorded none. The claim<br />controller refuses Orphan with the reason NotAllowed when a selected<br />registration does not support it. The CamundaCluster and the<br />attachments are always deleted with the claim, under their own<br />retention rules. |  | Enum: [Delete Orphan] <br />Optional: \{\} <br /> |
| `allowVersionDowngrade` _string_ | AllowVersionDowngrade is the target version of a confirmed downgrade,<br />as a full version such as 8.9.3. Set it to the version of the release<br />of the claim. The claim controller sets the annotation<br />camunda.io/allow-version-downgrade on the CamundaCluster to this<br />version, and keeps it until the operator removes it. A version that<br />the release does not have sets no annotation, and neither does a<br />CamundaCluster whose spec.version another writer set. While the<br />cluster is suspended, the claim controller neither adds nor removes<br />the annotation, so a downgrade set during a suspension waits for the<br />resume. The fleet manager clears the field after the cluster reports<br />the target version. |  | Pattern: `^(\d+\.\d+\.\d+)?$` <br />Optional: \{\} <br /> |
| `suspend` _boolean_ | Suspend scales every workload of the cluster to zero and keeps the<br />data. |  | Optional: \{\} <br /> |


#### CamundaClusterClaimStatus



CamundaClusterClaimStatus is the state of a CamundaClusterClaim. The
cluster claim controller writes it.



_Appears in:_
- [CamundaClusterClaim](#camundaclusterclaim)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the cluster claim<br />controller processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions report the state of the claim. Ready is False with reason<br />NoEnvironment, UnknownEnvironment, NotAllowed, MissingInput,<br />InvalidReference, SlotConflict, or WiringCycle when a check of the<br />claim fails. Otherwise Ready follows RequestsReady, ClusterReady, and<br />AttachmentsReady. When ClusterReady has the reason Creating, Updating,<br />Failing, Degraded, or Down, its message holds the Ready reason and<br />message of the CamundaCluster. If the CamundaCluster has no Ready<br />condition yet, the message says so. With other reasons, such as<br />Error or PrerequisiteNotMet, the message gives that cause. While the<br />claim is deleted and waits for objects, Ready is False with the reason<br />Deleting, and the message names those objects. |  | Optional: \{\} <br /> |
| `environment` _string_ | Environment is the Environment of the namespace when the claim was<br />created. It is empty when no Environment applied. |  | Optional: \{\} <br /> |
| `resolvedPolicy` _[ResolvedPolicy](#resolvedpolicy)_ | ResolvedPolicy is the policy that the claim recorded from its<br />Environment at creation. A later change of the Environment does not<br />change it. |  | Optional: \{\} <br /> |
| `requests` _[RequestStatus](#requeststatus) array_ | Requests is the state of each PluginRequest of the claim. |  | Optional: \{\} <br /> |
| `cluster` _[ClusterRef](#clusterref)_ | Cluster names the CamundaCluster of the claim. It is unset until the<br />claim controller writes the cluster. |  | Optional: \{\} <br /> |


#### CamundaManagementClusterClaim



CamundaManagementClusterClaim asks for a management plane that serves the
clusters of one or more environments. The plane claim controller writes a
CamundaManagementCluster with the name of the claim, and the
PluginRequests of the selected sections. The name is a DNS-1035 label of
at most 40 characters. The claim adds a suffix to it in the names of the
resources that it writes.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `fleet.camunda.io/v1alpha1` | | |
| `kind` _string_ | `CamundaManagementClusterClaim` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CamundaManagementClusterClaimSpec](#camundamanagementclusterclaimspec)_ | spec is the management plane that the claim asks for |  | Required: \{\} <br /> |
| `status` _[CamundaManagementClusterClaimStatus](#camundamanagementclusterclaimstatus)_ | status is the state of the claim |  | Optional: \{\} <br /> |


#### CamundaManagementClusterClaimSpec



CamundaManagementClusterClaimSpec is the management plane that a team asks
for. The plane claim controller writes one PluginRequest for each selected
section and one CamundaManagementCluster with the name of the claim.



_Appears in:_
- [CamundaManagementClusterClaim](#camundamanagementclusterclaim)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `environments` _string array_ | Environments are the names of the Environments that the plane serves.<br />The plane serves the CamundaClusters in the namespaces of these<br />environments. The claim controller refuses a name that no Environment<br />has, with the reason InvalidReference. |  | MaxItems: 64 <br />MinItems: 1 <br />items:MaxLength: 63 <br />items:MinLength: 1 <br /> |
| `clusterSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#labelselector-v1-meta)_ | ClusterSelector selects the CamundaClusters that Console and Web<br />Modeler, or Hub, serve, in the namespaces of the environments. An<br />unset selector selects no cluster. An empty selector (\{\}) selects<br />every cluster. |  | Optional: \{\} <br /> |
| `platformConfigRef` _string_ | PlatformConfigRef names the CamundaPlatformConfig of the plane. Empty<br />means the platformConfigRef of the Environment of the namespace of the<br />claim. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |
| `management` _[ManagementOverrides](#managementoverrides)_ | Management holds the settings of the plane that the claim can set: the<br />identity provider, Management Identity, Console, Web Modeler, and Hub.<br />The release supplies the versions. The database references come from the<br />management-database section. |  |  |
| `releaseRef` _string_ | ReleaseRef names a CamundaManagementRelease.<br />The Environment of the claim namespace must allow each new selection.<br />Leave it unset to follow the current default. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Optional: \{\} <br /> |
| `allowVersionDowngrade` _[ManagementDowngrade](#managementdowngrade)_ | AllowVersionDowngrade confirms one move to lower versions. Clear it after the move. |  | Optional: \{\} <br /> |
| `plugins` _[PluginSelection](#pluginselection) array_ | Plugins holds the registration that the claim selects for each<br />section, for example access and management-database. The sections and<br />their registrations are fixed after creation. Only the parameters can<br />change. |  | MaxItems: 32 <br />Optional: \{\} <br /> |
| `managementAuthConfigName` _string_ | ManagementAuthConfigName is the name of the cluster-scoped<br />ManagementAuthConfig that the plane writes. A CamundaOptimize reads it<br />through its managementAuthRef. Empty means the name of the claim. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |
| `deletionPolicy` _[DeletionPolicy](#deletionpolicy)_ | DeletionPolicy says what happens to the resources of the<br />PluginRequests of the claim when the claim is deleted. Delete deletes<br />them. Orphan keeps them. Empty means the deletion default that the<br />claim recorded from its Environment at creation, or Delete when it<br />recorded none. The claim controller refuses Orphan with the reason<br />NotAllowed when a selected registration does not support it. The<br />CamundaManagementCluster is always deleted with the claim. |  | Enum: [Delete Orphan] <br />Optional: \{\} <br /> |
| `suspend` _boolean_ | Suspend scales every workload of the plane to zero. The PluginRequests<br />do not change. |  | Optional: \{\} <br /> |


#### CamundaManagementClusterClaimStatus



CamundaManagementClusterClaimStatus is the state of a plane claim. The
plane claim controller writes it.



_Appears in:_
- [CamundaManagementClusterClaim](#camundamanagementclusterclaim)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the plane claim<br />controller processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions report the state of the claim. Ready is False with the<br />reason NoEnvironment, UnknownEnvironment, NotAllowed, MissingInput,<br />InvalidReference, SlotConflict, or WiringCycle when the plane claim<br />controller refuses the claim. The message names the cause. Otherwise<br />Ready follows RequestsReady and ManagementClusterReady. If both are<br />True but the database request reports Ready=False for its current<br />generation, the claim reports Ready=False with that reason and message.<br />When ManagementClusterReady has the reason Creating, Updating, Failing,<br />Degraded, or Down, its message holds the Ready reason and message of<br />the CamundaManagementCluster. If the CamundaManagementCluster has no<br />Ready condition yet, the message says so. With other reasons, such as<br />Error or PrerequisiteNotMet, the message gives that cause. While the<br />claim is deleted and waits for objects, Ready is False with the reason<br />Deleting, and the message names those objects. |  | Optional: \{\} <br /> |
| `environment` _string_ | Environment is the Environment of the namespace of the claim when the<br />claim was created. |  | Optional: \{\} <br /> |
| `resolvedPolicy` _[ResolvedPolicy](#resolvedpolicy)_ | ResolvedPolicy is the policy of the environment when the claim was<br />created. A later change of the environment does not change it. |  | Optional: \{\} <br /> |
| `requests` _[RequestStatus](#requeststatus) array_ | Requests lists the PluginRequests of the claim, one for each selected<br />section. |  | Optional: \{\} <br /> |
| `managementCluster` _[ManagementClusterRef](#managementclusterref)_ | ManagementCluster names the CamundaManagementCluster of the claim. It<br />has the name of the claim. |  | Optional: \{\} <br /> |


#### ClusterAttachments



ClusterAttachments are the resources that a claim attaches to its cluster.



_Appears in:_
- [CamundaClusterClaimSpec](#camundaclusterclaimspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `optimize` _[OptimizeAttachment](#optimizeattachment)_ | Optimize adds a CamundaOptimize named &lt;claim&gt;-optimize that reads the<br />cluster. Unset, the claim has no Optimize. |  | Optional: \{\} <br /> |
| `backupSchedule` _[BackupScheduleAttachment](#backupscheduleattachment)_ | BackupSchedule adds a BackupSchedule named &lt;claim&gt;-backups for the<br />cluster. Unset, the claim has no backup schedule. |  | Optional: \{\} <br /> |


#### ConsoleOverrides



ConsoleOverrides configures Console for a plane claim.



_Appears in:_
- [ManagementOverrides](#managementoverrides)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Console. The claim<br />controller refuses this field with the reason SlotConflict when the<br />access section has a selection, because the access section then gives<br />the URL. Without a selection, set it here. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas is the number of pods of this process. Defaults to 1. On a<br />CamundaCluster it has no effect on an embedded web application. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the container of this process. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. On a CamundaCluster, an entry here wins over a top-level entry<br />with the same name. The entries of an embedded web application apply to<br />its host process.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the pods of this process. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the pods of this process. In a<br />CamundaCluster, the keys camunda.io/config-hash and<br />camunda.io/service-account-hash belong to the operator, and a value for<br />them does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the pods of this process.<br />When set, it replaces all other scheduling blocks for this process, with<br />no merge. On a CamundaCluster, these are the top-level block and the<br />block of a preset. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many pods of this process the drain of a<br />node can stop at the same time. By default, a process with two or more<br />replicas loses at most one pod at a time. It has no effect on an<br />embedded web application, and none on the importer of a CamundaOptimize,<br />which runs one pod. |  | Optional: \{\} <br /> |


#### Environment



Environment sets the policy for the claims in its namespaces. The policy
names the releases, presets, and plugin registrations that a claim can use.
It also sets the parameter values and the deletion default. A namespace belongs to the Environment
that its label fleet.camunda.io/environment names. Without any
Environment, the modes and the parameter values of the registrations
apply. The name is at most 63 characters, because other objects carry it
in a label value.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `fleet.camunda.io/v1alpha1` | | |
| `kind` _string_ | `Environment` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[EnvironmentSpec](#environmentspec)_ | spec is the policy of the environment |  | Required: \{\} <br /> |
| `status` _[EnvironmentStatus](#environmentstatus)_ | status is the state of the environment |  | Optional: \{\} <br /> |


#### EnvironmentPresets



EnvironmentPresets lists the presets that the claims of an environment can
use, for each preset kind.



_Appears in:_
- [EnvironmentSpec](#environmentspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `camundaCluster` _string array_ | CamundaCluster are the names of the CamundaClusterPresets that a<br />cluster claim can use. |  | items:MinLength: 1 <br />Optional: \{\} <br /> |


#### EnvironmentReleases



EnvironmentReleases lists the releases that the claims of an environment
can use.



_Appears in:_
- [EnvironmentSpec](#environmentspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowed` _string array_ | Allowed lists the names of the releases that a claim can use. |  | MaxItems: 64 <br />items:MaxLength: 253 <br />items:MinLength: 1 <br />Optional: \{\} <br /> |
| `default` _string_ | Default is the release of a claim that names none. It is one of<br />allowed. |  | MaxLength: 253 <br />Optional: \{\} <br /> |


#### EnvironmentSpec



EnvironmentSpec is the policy that an Environment sets for the claims in
its namespaces. A namespace belongs to the Environment that its label
fleet.camunda.io/environment names.



_Appears in:_
- [Environment](#environment)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `displayName` _string_ | DisplayName is the name that the fleet manager shows for the<br />environment, at most 64 characters. It changes nothing for a claim. |  | MaxLength: 64 <br />Optional: \{\} <br /> |
| `color` _string_ | Color is the color that the fleet manager shows for the environment,<br />as a hex color such as #2E7D32. It changes nothing for a claim. |  | Pattern: `^#[0-9a-fA-F]\{6\}$` <br />Optional: \{\} <br /> |
| `platformConfigRef` _string_ | PlatformConfigRef names the CamundaPlatformConfig of a claim of the<br />environment that names none itself. |  | Optional: \{\} <br /> |
| `presets` _[EnvironmentPresets](#environmentpresets)_ | Presets lists, for each preset kind, the presets that a claim of the<br />environment can use. The claim controller checks a new claim, and a<br />preset change of an existing claim, against the current lists. A list<br />that is empty or not set allows no preset of its kind. A preset that<br />an existing claim already uses stays allowed when a list drops it. |  | Optional: \{\} <br /> |
| `databaseServerClasses` _string array_ | DatabaseServerClasses are the names of the DatabaseServerClasses that<br />the built-in PostgreSQL of a claim can use: the parameter class of the<br />registrations database-server and management-database-server. The<br />claim controller checks a new claim, and a class change of an existing<br />claim, against the current list. A list that is empty or not set<br />allows no class. A class that an existing claim already uses stays<br />allowed when the list drops it. |  | MaxItems: 64 <br />items:MinLength: 1 <br />Optional: \{\} <br /> |
| `searchServerClasses` _string array_ | SearchServerClasses are the names of the SearchServerClasses that the<br />built-in search server of a claim can use: the parameter class of the<br />registration search-server. The claim controller checks a new claim,<br />and a class change of an existing claim, against the current list. A<br />list that is empty or not set allows no class. A class that an existing<br />claim already uses stays allowed when the list drops it. |  | MaxItems: 64 <br />items:MinLength: 1 <br />Optional: \{\} <br /> |
| `releases` _[EnvironmentReleases](#environmentreleases)_ | Releases lists the CamundaReleases that a claim of the environment can<br />use. The claim controller checks a new claim, and a release change of<br />an existing claim, against the current list. |  | Optional: \{\} <br /> |
| `managementReleases` _[EnvironmentReleases](#environmentreleases)_ | ManagementReleases lists the CamundaManagementReleases that a plane claim can select. |  | Optional: \{\} <br /> |
| `sections` _object (keys:string, values:[SectionPolicy](#sectionpolicy))_ | Sections holds the policy of each PluginSection, by section name. A<br />claim of the environment can select only a registration that the<br />policy of its section allows. A section that is not listed offers<br />only the empty option. A change applies to new claims only. |  | MaxProperties: 64 <br />Optional: \{\} <br /> |
| `parameters` _object (keys:string, values:[ParameterPolicies](#parameterpolicies))_ | Parameters holds the policy of the parameters of each<br />PluginRegistration, by registration name and then by parameter name.<br />A parameter without a policy keeps the value of its registration, and<br />a claim cannot change it. A change applies to new claims only. |  | MaxProperties: 64 <br />Optional: \{\} <br /> |
| `deletionPolicy` _[DeletionPolicy](#deletionpolicy)_ | DeletionPolicy is the deletion policy of a claim of the environment<br />that sets none itself. Delete deletes the resources of its plugin<br />requests with the claim. Orphan keeps them. Unset means Delete. A<br />change applies to new claims only. | Delete | Enum: [Delete Orphan] <br />Optional: \{\} <br /> |
| `namespaceCreation` _[NamespaceCreation](#namespacecreation)_ | NamespaceCreation lets the create flow of the fleet manager create a<br />namespace in the environment. Unset, the create flow cannot create a<br />namespace. |  | Optional: \{\} <br /> |


#### EnvironmentStatus



EnvironmentStatus is the state of an Environment. The environment
controller writes it.



_Appears in:_
- [Environment](#environment)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation that the environment<br />controller processed. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions report the state of the environment. Ready is False with<br />reason InvalidReference when a release, preset, platform config,<br />section, or registration that the spec names does not exist. The<br />message names each missing object. |  | Optional: \{\} <br /> |
| `namespaces` _integer_ | Namespaces is the number of namespaces that carry the label of this<br />environment. It is unset until the environment controller counts the<br />namespaces. |  | Optional: \{\} <br /> |


#### HubOverrides



HubOverrides configures Hub for a plane claim.



_Appears in:_
- [ManagementOverrides](#managementoverrides)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Hub. The claim controller<br />refuses this field with the reason SlotConflict when the access section<br />has a selection, because the access section then gives the URL.<br />Without a selection, set it here. |  | Optional: \{\} <br /> |
| `websocketsExternalUrl` _string_ | WebsocketsExternalURL is the URL where browsers get the live updates<br />of Hub. The claim controller refuses this field with the reason<br />SlotConflict when the access section has a selection, because the<br />access section then gives the URL. Without a selection, set it here. |  | Optional: \{\} <br /> |
| `mail` _[WebModelerMailSpec](#webmodelermailspec)_ | Mail configures the SMTP server that Hub sends notifications through.<br />Hub does not start without mail.fromAddress. |  |  |
| `restapi` _[WorkloadSpec](#workloadspec)_ | Restapi configures the workload of the restapi process. |  | Optional: \{\} <br /> |
| `websockets` _[WorkloadSpec](#workloadspec)_ | Websockets configures the workload of the websockets process. |  | Optional: \{\} <br /> |


#### IdentityOverrides



IdentityOverrides configures Management Identity for a plane claim.



_Appears in:_
- [ManagementOverrides](#managementoverrides)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Management Identity. A URL<br />with a path other than / must use https. The claim controller refuses<br />this field with the reason SlotConflict when the access section has a<br />selection, because the access section then gives the URL. Without a<br />selection, set it here. |  | Optional: \{\} <br /> |
| `admin` _[IdentityAdminSpec](#identityadminspec)_ | Admin names the first administrator of the plane. Set claimName and<br />claimValue in the oidc mode, and username in the Keycloak modes.<br />Management Identity reads it only on its first start. |  |  |
| `replicas` _integer_ | Replicas is the number of pods of this process. Defaults to 1. On a<br />CamundaCluster it has no effect on an embedded web application. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the container of this process. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables of the container of this<br />process. On a CamundaCluster, an entry here wins over a top-level entry<br />with the same name. The entries of an embedded web application apply to<br />its host process.<br />The list merges by name under server-side apply. Each field manager owns<br />only the entries that it applies, so an extension controller can add its<br />own entry next to yours. One applied manifest cannot hold two entries<br />with the same name.<br />Two field managers that apply the same name do not conflict, because the<br />merge is per field inside the entry. One manager can own value and the<br />other valueFrom. A container rejects an entry that has both, so the API<br />server refuses to store such an entry. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the<br />container of this process. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels of the pods of this process. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations of the pods of this process. In a<br />CamundaCluster, the keys camunda.io/config-hash and<br />camunda.io/service-account-hash belong to the operator, and a value for<br />them does not reach the pods. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the pods of this process.<br />When set, it replaces all other scheduling blocks for this process, with<br />no merge. On a CamundaCluster, these are the top-level block and the<br />block of a preset. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many pods of this process the drain of a<br />node can stop at the same time. By default, a process with two or more<br />replicas loses at most one pod at a time. It has no effect on an<br />embedded web application, and none on the importer of a CamundaOptimize,<br />which runs one pod. |  | Optional: \{\} <br /> |


#### KeycloakOverrides



KeycloakOverrides configures the Keycloak that the operator runs for a
plane claim.



_Appears in:_
- [ManagementIdentityProvider](#managementidentityprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Keycloak, with the /auth<br />path and no query and no fragment. The claim controller refuses this<br />field with the reason SlotConflict when the access section has a<br />selection, because the access section then gives the URL. Without a<br />selection, set it here. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas is the number of Keycloak instances. Defaults to 1. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the Keycloak container. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling constraints of the Keycloak pods. |  | Optional: \{\} <br /> |
| `podDisruptionBudget` _[PodDisruptionBudgetSpec](#poddisruptionbudgetspec)_ | PodDisruptionBudget limits how many Keycloak pods the drain of a node<br />can stop at the same time. By default, a Keycloak with two or more<br />replicas loses at most one pod at a time. |  | Optional: \{\} <br /> |


#### LabelValue

_Underlying type:_ _string_

LabelValue is the value of a Kubernetes label.

_Validation:_
- MaxLength: 63
- Pattern: `^(([A-Za-z0-9][-A-Za-z0-9_.]*)?[A-Za-z0-9])?$`

_Appears in:_
- [NamespaceCreation](#namespacecreation)



#### ManagementClusterRef



ManagementClusterRef names a CamundaManagementCluster in the namespace of
the claim.



_Appears in:_
- [CamundaManagementClusterClaimStatus](#camundamanagementclusterclaimstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the CamundaManagementCluster. |  | MinLength: 1 <br /> |


#### ManagementIdentityProvider



ManagementIdentityProvider holds one of the three identity provider modes
of a plane claim.



_Appears in:_
- [ManagementOverrides](#managementoverrides)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `keycloak` _[KeycloakOverrides](#keycloakoverrides)_ | Keycloak runs Keycloak through the Keycloak Operator. The Keycloak<br />Operator must be installed on the Kubernetes cluster. The release must supply keycloak.version. |  | Optional: \{\} <br /> |
| `externalKeycloak` _[ExternalKeycloakSpec](#externalkeycloakspec)_ | ExternalKeycloak connects Management Identity to a Keycloak that you<br />run. |  | Optional: \{\} <br /> |
| `oidc` _[ManagementOIDCSpec](#managementoidcspec)_ | OIDC connects Management Identity to the identity provider of the<br />CamundaPlatformConfig of the plane. |  | Optional: \{\} <br /> |


#### ManagementOverrides



ManagementOverrides holds the settings of a management plane that a plane
claim can set. The claim controller writes them to the
CamundaManagementCluster.



_Appears in:_
- [CamundaManagementClusterClaimSpec](#camundamanagementclusterclaimspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `identityProvider` _[ManagementIdentityProvider](#managementidentityprovider)_ | IdentityProvider selects where users sign in. Exactly one of keycloak,<br />externalKeycloak, or oidc is set. The mode can change after creation. |  |  |
| `identity` _[IdentityOverrides](#identityoverrides)_ | Identity configures Management Identity. The plane always runs it. |  |  |
| `console` _[ConsoleOverrides](#consoleoverrides)_ | Console configures Console. While it is unset, the plane has no<br />Console. |  | Optional: \{\} <br /> |
| `webModeler` _[WebModelerOverrides](#webmodeleroverrides)_ | WebModeler configures Web Modeler. While it is unset, the plane has no<br />Web Modeler. |  | Optional: \{\} <br /> |
| `hub` _[HubOverrides](#huboverrides)_ | Hub configures Camunda Hub, which replaces Console and Web Modeler in<br />Camunda 8.10. While it is unset, the plane has no Hub. It excludes<br />console and webModeler, and it needs Management Identity 8.10 or later. |  | Optional: \{\} <br /> |


#### NamedValue



NamedValue is one choice of a claim-editable parameter.



_Appears in:_
- [ParameterPolicy](#parameterpolicy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is what the claim stores when it picks the choice, for example<br />sqs. It is unique in the list. |  | MaxLength: 63 <br />MinLength: 1 <br /> |
| `label` _string_ | Label is what the fleet manager shows for the choice, for example SQS<br />access. |  | MaxLength: 64 <br />MinLength: 1 <br /> |
| `value` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | Value is what the request gets, for example the ARN of a policy. It<br />can be any JSON value. |  |  |


#### NamespaceCreation



NamespaceCreation controls how the create flow of the fleet manager creates
a namespace in an environment. The create flow always sets the label
fleet.camunda.io/environment on the new namespace.



_Appears in:_
- [EnvironmentSpec](#environmentspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowed` _boolean_ | Allowed lets the create flow create a namespace in the environment. |  | Optional: \{\} <br /> |
| `labels` _object (keys:string, values:[LabelValue](#labelvalue))_ | Labels are fixed labels of a new namespace. Each is a valid label. The<br />label fleet.camunda.io/environment is not allowed here, because the<br />create flow sets it. |  | MaxProperties: 32 <br />Optional: \{\} <br /> |
| `requiredLabelKeys` _string array_ | RequiredLabelKeys are label keys, for example team. The create flow<br />asks for a value of each key and sets the label on the new namespace.<br />Each key is a valid label key. The key fleet.camunda.io/environment is<br />not allowed here. |  | MaxItems: 16 <br />items:MaxLength: 317 <br />Optional: \{\} <br /> |


#### OptimizeAttachment



OptimizeAttachment holds the CamundaOptimize fields that a claim can set.
The claim controller sets the version from the release and the cluster
reference to the cluster of the claim.



_Appears in:_
- [ClusterAttachments](#clusterattachments)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `managementAuthConfigRef` _string_ | ManagementAuthConfigRef names the cluster-scoped ManagementAuthConfig<br />that Optimize signs in against. The claim controller writes it to<br />managementAuthRef of the CamundaOptimize. |  | MaxLength: 253 <br />MinLength: 1 <br />Required: \{\} <br /> |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach this Optimize, with the<br />rules of externalUrl on the CamundaOptimize. The claim controller<br />refuses it with reason SlotConflict when the access section has a<br />selection, because that section fills it. |  | Optional: \{\} <br /> |
| `webapp` _[WorkloadSpec](#workloadspec)_ | Webapp configures the Deployment that serves the Optimize user<br />interface. |  | Optional: \{\} <br /> |
| `importer` _[WorkloadSpec](#workloadspec)_ | Importer configures the Deployment that imports the cluster data into<br />the Optimize indices. Optimize supports one active importer, so<br />replicas must be 0 or 1. |  | Optional: \{\} <br /> |
| `indexReplicas` _integer_ | IndexReplicas is the replica count of each Optimize index. Unset, the<br />storage of the cluster gives the count, as on the CamundaOptimize. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `monitoring` _[OptimizeMonitoringSpec](#optimizemonitoringspec)_ | Monitoring configures the monitoring integrations of Optimize. |  | Optional: \{\} <br /> |


#### ParameterPolicies

_Underlying type:_ _object (keys:string, values:[ParameterPolicy](#parameterpolicy))_

ParameterPolicies holds the policy of each parameter of one
PluginRegistration, by parameter name.

_Validation:_
- MaxProperties: 64

_Appears in:_
- [EnvironmentSpec](#environmentspec)
- [ResolvedPolicy](#resolvedpolicy)



#### ParameterPolicy



ParameterPolicy is the policy of an Environment for one parameter of a
PluginRegistration.



_Appears in:_
- [ParameterPolicies](#parameterpolicies)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `value` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | Value replaces the value that the registration gives the parameter. |  | Optional: \{\} <br /> |
| `claimEditable` _boolean_ | ClaimEditable lets a claim of the environment change the parameter.<br />Without it, the claim gets the value of the policy or of the<br />registration. |  | Optional: \{\} <br /> |
| `allowed` _[NamedValue](#namedvalue) array_ | Allowed are the choices that a claim can pick for the parameter. The<br />claim stores the name of a choice, or a list of names for an array<br />parameter. The claim controller puts the value of each choice in the<br />request, and refuses an unknown name with NotAllowed. Allowed needs<br />claimEditable. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### PluginSelection



PluginSelection is the registration that a claim selects for one section.



_Appears in:_
- [CamundaClusterClaimSpec](#camundaclusterclaimspec)
- [CamundaManagementClusterClaimSpec](#camundamanagementclusterclaimspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `section` _string_ | Section is the name of the PluginSection. |  | MaxLength: 253 <br />MinLength: 1 <br /> |
| `registration` _string_ | Registration is the name of the PluginRegistration. |  | MaxLength: 253 <br />MinLength: 1 <br /> |
| `parameters` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | Parameters are the parameter values of the selection. Only the<br />claim-editable parameters of the policy can differ from the policy<br />values. The claim controller refuses another change with NotAllowed. |  | Optional: \{\} <br /> |


#### RequestStatus



RequestStatus is the state of one PluginRequest of a claim.



_Appears in:_
- [CamundaClusterClaimStatus](#camundaclusterclaimstatus)
- [CamundaManagementClusterClaimStatus](#camundamanagementclusterclaimstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `section` _string_ | Section is the name of the PluginSection of the request. |  |  |
| `registration` _string_ | Registration is the name of the PluginRegistration of the request. |  |  |
| `name` _string_ | Name is the name of the PluginRequest. |  |  |
| `outputsReady` _[ConditionStatus](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#conditionstatus-v1-meta)_ | OutputsReady is the status of the OutputsReady condition of the<br />request. |  | Optional: \{\} <br /> |
| `ready` _[ConditionStatus](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#conditionstatus-v1-meta)_ | Ready is the status of the Ready condition of the request. |  | Optional: \{\} <br /> |


#### ResolvedPolicy



ResolvedPolicy is the policy that a claim recorded from its environment at
creation. A later change of the environment does not change it.



_Appears in:_
- [CamundaClusterClaimStatus](#camundaclusterclaimstatus)
- [CamundaManagementClusterClaimStatus](#camundamanagementclusterclaimstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `sections` _object (keys:string, values:[SectionPolicy](#sectionpolicy))_ | Sections holds the policy of each section, by section name. |  | MaxProperties: 64 <br />Optional: \{\} <br /> |
| `parameters` _object (keys:string, values:[ParameterPolicies](#parameterpolicies))_ | Parameters holds the parameter values and the claim-editable<br />parameters, by registration name. |  | MaxProperties: 64 <br />Optional: \{\} <br /> |
| `deletionPolicy` _[DeletionPolicy](#deletionpolicy)_ | DeletionPolicy is the deletion default of the environment. |  | Enum: [Delete Orphan] <br />Optional: \{\} <br /> |


#### SectionPolicy



SectionPolicy is the policy of an Environment for one PluginSection.



_Appears in:_
- [EnvironmentSpec](#environmentspec)
- [ResolvedPolicy](#resolvedpolicy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `required` _boolean_ | Required makes a claim of the environment select a registration of the<br />section. The fleet manager then hides the empty option. |  | Optional: \{\} <br /> |
| `default` _string_ | Default is the registration that the create flow of the fleet manager<br />preselects. It is empty or one of allowed. |  | MaxLength: 253 <br />Optional: \{\} <br /> |
| `allowed` _string array_ | Allowed are the names of the PluginRegistrations of the section that a<br />claim of the environment can select. With no item, a claim can select<br />only the empty option. |  | MaxItems: 64 <br />items:MaxLength: 253 <br />items:MinLength: 1 <br />Optional: \{\} <br /> |


#### WebModelerOverrides



WebModelerOverrides configures Web Modeler for a plane claim.



_Appears in:_
- [ManagementOverrides](#managementoverrides)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `externalUrl` _string_ | ExternalURL is the URL where browsers reach Web Modeler. The claim<br />controller refuses this field with the reason SlotConflict when the<br />access section has a selection, because the access section then gives<br />the URL. Without a selection, set it here. |  | Optional: \{\} <br /> |
| `websocketsExternalUrl` _string_ | WebsocketsExternalURL is the URL where browsers get the live updates<br />of Web Modeler. The claim controller refuses this field with the<br />reason SlotConflict when the access section has a selection, because<br />the access section then gives the URL. Without a selection, set it<br />here. |  | Optional: \{\} <br /> |
| `mail` _[WebModelerMailSpec](#webmodelermailspec)_ | Mail configures the SMTP server that Web Modeler sends notifications<br />through. Web Modeler does not start without it. |  |  |
| `restapi` _[WorkloadSpec](#workloadspec)_ | Restapi configures the workload of the restapi process. |  | Optional: \{\} <br /> |
| `websockets` _[WorkloadSpec](#workloadspec)_ | Websockets configures the workload of the websockets process. |  | Optional: \{\} <br /> |



## plugins.camunda.io/v1alpha1

Package v1alpha1 contains API Schema definitions for the plugins v1alpha1
API group. The kinds of this group connect the claims of the fleet manager
to the plugin controllers that serve them.

The v1alpha1 version has no compatibility promise. A later release can
change or remove any type, field, or value of this package.

### Resource Types
- [Grant](#grant)
- [PluginRegistration](#pluginregistration)
- [PluginRequest](#pluginrequest)
- [PluginSection](#pluginsection)



#### Choice



Choice is a preset or an existing resource that a claim can pick for a
parameter of a registration.



_Appears in:_
- [PluginRegistrationSpec](#pluginregistrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the value that the claim stores when it picks the choice. |  | MinLength: 1 <br /> |
| `specs` _[ChoiceSpec](#choicespec) array_ | Specs are the facts that the fleet manager shows for the choice, for<br />example the version, the node count, or the memory. |  | Optional: \{\} <br /> |


#### ChoiceSpec



ChoiceSpec is one fact of a choice.



_Appears in:_
- [Choice](#choice)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `label` _string_ | Label names the fact. |  | MinLength: 1 <br /> |
| `value` _string_ | Value is the value of the fact. |  |  |


#### ClaimKind

_Underlying type:_ _string_

ClaimKind names a claim kind of the fleet.camunda.io group.

_Validation:_
- Enum: [CamundaClusterClaim CamundaManagementClusterClaim]

_Appears in:_
- [ClaimRef](#claimref)
- [PluginSectionSpec](#pluginsectionspec)

| Field | Description |
| --- | --- |
| `CamundaClusterClaim` | ClaimKindCamundaClusterClaim is the claim of a CamundaCluster.<br /> |
| `CamundaManagementClusterClaim` | ClaimKindCamundaManagementClusterClaim is the claim of a<br />CamundaManagementCluster.<br /> |


#### ClaimRef



ClaimRef names the claim that wrote a request.



_Appears in:_
- [PluginRequestSpec](#pluginrequestspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `kind` _[ClaimKind](#claimkind)_ | Kind is the kind of the claim. |  | Enum: [CamundaClusterClaim CamundaManagementClusterClaim] <br /> |
| `name` _string_ | Name is the name of the claim, in the namespace of the request. |  | MinLength: 1 <br /> |


#### ControllerInfo



ControllerInfo identifies the plugin controller that serves a registration.



_Appears in:_
- [PluginRegistrationSpec](#pluginregistrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the plugin controller. |  | MinLength: 1 <br /> |
| `version` _string_ | Version is the version of the plugin controller, from its build info. |  | Optional: \{\} <br /> |


#### DeletionPolicy

_Underlying type:_ _string_

DeletionPolicy says what happens to the resources of a request when the
request is deleted.

_Validation:_
- Enum: [Delete Orphan]

_Appears in:_
- [CamundaClusterClaimSpec](#camundaclusterclaimspec)
- [CamundaManagementClusterClaimSpec](#camundamanagementclusterclaimspec)
- [EnvironmentSpec](#environmentspec)
- [PluginRegistrationSpec](#pluginregistrationspec)
- [PluginRequestSpec](#pluginrequestspec)
- [ResolvedPolicy](#resolvedpolicy)

| Field | Description |
| --- | --- |
| `Delete` | DeletionPolicyDelete deletes the resources that the plugin wrote.<br /> |
| `Orphan` | DeletionPolicyOrphan keeps the resources and removes their owner<br />reference to the request.<br /> |


#### Grant



Grant asks the identity of a cluster for one permission on behalf of a
PluginRequest. A plugin controller writes the spec, and the identity
extension of the cluster writes the status. The name is at most 63
characters, because other objects carry it in a label value.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `plugins.camunda.io/v1alpha1` | | |
| `kind` _string_ | `Grant` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[GrantSpec](#grantspec)_ | spec defines the desired state of Grant |  | Required: \{\} <br /> |
| `status` _[GrantStatus](#grantstatus)_ | status defines the observed state of Grant |  | Optional: \{\} <br /> |


#### GrantFormat

_Underlying type:_ _string_

GrantFormat is the format of the fragment of a grant. A later version adds
gcp-iam-binding and azure-role-assignment.

_Validation:_
- Enum: [aws-iam-statement]

_Appears in:_
- [GrantSpec](#grantspec)
- [GrantTemplate](#granttemplate)

| Field | Description |
| --- | --- |
| `aws-iam-statement` |  |


#### GrantSpec



GrantSpec is the desired state of a Grant. A plugin controller writes it.



_Appears in:_
- [Grant](#grant)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cluster` _[ClusterRef](#clusterref)_ | Cluster names the CamundaCluster whose identity gets the permission,<br />in the namespace of the grant. It cannot change after the grant is<br />created. |  |  |
| `template` _string_ | Template is the name of the grant template in the registration that<br />the fragment is rendered from. It cannot change after the grant is<br />created. |  | MinLength: 1 <br /> |
| `format` _[GrantFormat](#grantformat)_ | Format is the format of the fragment. It cannot change after the<br />grant is created. |  | Enum: [aws-iam-statement] <br /> |
| `fragment` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | Fragment is one permission statement, filled in from the template. It<br />is a JSON object. |  | Type: object <br /> |


#### GrantStatus



GrantStatus is the observed state of a Grant. The identity extension of
the cluster writes it.



_Appears in:_
- [Grant](#grant)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions are Applied, MatchesTemplate, and Ready. Applied is False<br />with reason OverCeiling, OverSizeLimit, or Rejected when the identity<br />extension refuses the fragment. MatchesTemplate is False with reason<br />TemplateChanged when the fragment no longer matches its template.<br />Ready is True with reason Healthy when both are True. Otherwise Ready<br />has the reason and the message of the first of them that is False. |  | Optional: \{\} <br /> |


#### GrantTemplate



GrantTemplate is one permission statement that a registration asks for,
with placeholders that the plugin fills for each request.



_Appears in:_
- [PluginRegistrationSpec](#pluginregistrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the template. A Grant names the template it was<br />rendered from. |  | MinLength: 1 <br /> |
| `format` _[GrantFormat](#grantformat)_ | Format is the format of the statement. |  | Enum: [aws-iam-statement] <br /> |
| `template` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | Template is the statement, with Go template placeholders such as<br />\{\{ .parameters.x \}\} and \{\{ .outputs.x \}\}. It is a JSON object, like<br />the fragment of a Grant. |  | Type: object <br /> |
| `description` _string_ | Description says what the permission is for. |  | Optional: \{\} <br /> |
| `requiresInputs` _string array_ | RequiresInputs names the inputs that must have a value before the<br />plugin writes the grant. |  | MaxItems: 32 <br />items:MaxLength: 63 <br />Optional: \{\} <br /> |


#### InputDecl



InputDecl declares a value that a registration reads from the output of
another section.



_Appears in:_
- [PluginRegistrationSpec](#pluginregistrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the input. The request carries its value under<br />this name. |  | MaxLength: 63 <br />MinLength: 1 <br /> |
| `from` _string_ | From names the output that gives the value, in the form<br />&lt;section&gt;/&lt;output&gt;. |  | Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*/[A-Za-z][A-Za-z0-9]*$` <br /> |
| `required` _boolean_ | Required refuses a selection of the option when the input has no value. |  | Optional: \{\} <br /> |
| `formats` _string array_ | Formats lists the formats of the value that the registration accepts,<br />for example aws-kms-arn. Empty accepts every format. |  | Optional: \{\} <br /> |


#### Limit



Limit is a value that the plugin chart fixes, which no Environment and no
claim can change.



_Appears in:_
- [PluginRegistrationSpec](#pluginregistrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `label` _string_ | Label names the limit. |  | MinLength: 1 <br /> |
| `value` _string_ | Value is the value of the limit. |  |  |
| `description` _string_ | Description says what the limit means for a claim. |  | Optional: \{\} <br /> |


#### Link



Link is a named URL that a plugin reports for a request, for example the
console page of a bucket.



_Appears in:_
- [PluginRequestStatus](#pluginrequeststatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name names the link. |  | MinLength: 1 <br /> |
| `url` _string_ | URL is the address of the link. |  | MinLength: 1 <br /> |


#### MetricQuery



MetricQuery is a Prometheus query that the fleet manager shows for a
request of the registration.



_Appears in:_
- [PluginRegistrationSpec](#pluginregistrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `label` _string_ | Label names the metric. |  | MinLength: 1 <br /> |
| `query` _string_ | Query is PromQL with Go template placeholders, for example<br />\{\{ .namespace \}\} and \{\{ .pods \}\}. |  | MinLength: 1 <br /> |
| `unit` _string_ | Unit is the unit of the value, for example bytes. |  | Optional: \{\} <br /> |


#### Mode

_Underlying type:_ _string_

Mode is the fallback of a registration when no Environment exists.

_Validation:_
- Enum: [Default Optional]

_Appears in:_
- [PluginRegistrationSpec](#pluginregistrationspec)

| Field | Description |
| --- | --- |
| `Default` | ModeDefault selects the option in a new claim.<br /> |
| `Optional` | ModeOptional offers the option, and a new claim does not select it.<br /> |


#### OnOrphan

_Underlying type:_ _string_

OnOrphan says what happens to a resource of a request with the deletion
policy Orphan.

_Validation:_
- Enum: [Kept Deleted]

_Appears in:_
- [ResourceRef](#resourceref)

| Field | Description |
| --- | --- |
| `Kept` | OnOrphanKept keeps the resource.<br /> |
| `Deleted` | OnOrphanDeleted deletes the resource, for example a route to a Service<br />that is gone.<br /> |


#### OutputDecl



OutputDecl declares a value that a plugin writes to the status of a request.



_Appears in:_
- [PluginRegistrationSpec](#pluginregistrationspec)
- [PluginSectionSpec](#pluginsectionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | Key is the key of the output in the status of the request. It starts<br />with a letter and holds only letters and digits. |  | Pattern: `^[A-Za-z][A-Za-z0-9]*$` <br /> |
| `description` _string_ | Description says what the value is. |  | Optional: \{\} <br /> |
| `format` _string_ | Format is the format of the value, for example aws-kms-arn. |  | Optional: \{\} <br /> |


#### PluginRegistration



PluginRegistration is one option that a plugin offers to the sections of
the create flow of a claim. The plugin controller writes it at startup from
its chart values, and the operator writes the built-in registrations. The
name is at most 63 characters, because other objects carry it in a label
value.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `plugins.camunda.io/v1alpha1` | | |
| `kind` _string_ | `PluginRegistration` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[PluginRegistrationSpec](#pluginregistrationspec)_ | spec defines the option |  | Required: \{\} <br /> |
| `status` _[PluginRegistrationStatus](#pluginregistrationstatus)_ | status defines the observed state of PluginRegistration |  | Optional: \{\} <br /> |


#### PluginRegistrationSpec



PluginRegistrationSpec describes one option that a plugin offers in one or
more sections: what it needs, what it writes, and which permissions it asks
for.



_Appears in:_
- [PluginRegistration](#pluginregistration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `sections` _string array_ | Sections lists the names of the PluginSections that the option serves. |  |  |
| `label` _string_ | Label is the name of the option in the fleet manager. It names the<br />outcome, for example "New S3 bucket". Display only. No controller reads<br />it. |  | MinLength: 1 <br /> |
| `description` _string_ | Description says what the option does. Display only. No controller<br />reads it. |  | Optional: \{\} <br /> |
| `docsUrl` _string_ | DocsURL is the address of the documentation of the option. Display<br />only. No controller reads it. |  | Optional: \{\} <br /> |
| `mode` _[Mode](#mode)_ | Mode says whether a new claim selects the option when no Environment<br />exists. |  | Enum: [Default Optional] <br /> |
| `controller` _[ControllerInfo](#controllerinfo)_ | Controller names the plugin controller that serves the option and its<br />version. Display only. No controller reads it. |  | Optional: \{\} <br /> |
| `serviceAccount` _[ServiceAccountRef](#serviceaccountref)_ | ServiceAccount is the ServiceAccount of the plugin controller. The app<br />shows it. The API server admits a Grant for the option only from a<br />requester that has the RBAC verb serve on this registration. |  |  |
| `operatorVersions` _string_ | OperatorVersions is the semver range of the operator versions that the<br />plugin supports, for example "&gt;=0.3.0 &lt;1.0.0". The operator reports a<br />range that does not hold its version, or that is not a valid range. |  | Optional: \{\} <br /> |
| `parameters` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | Parameters is the OpenAPI v3 schema of the parameters of a request for<br />the option. |  | Optional: \{\} <br /> |
| `parameterValues` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | ParameterValues are the parameter values that the admin set in the<br />plugin chart. An Environment can override them. |  | Optional: \{\} <br /> |
| `claimEditable` _string array_ | ClaimEditable lists the parameters that a claim can change when no<br />Environment says otherwise. |  | Optional: \{\} <br /> |
| `choices` _[Choice](#choice) array_ | Choices are the presets or existing resources that a claim can pick<br />for a parameter. The claim stores the name of the pick in its<br />parameters. Display only. No controller reads it. |  | Optional: \{\} <br /> |
| `inputs` _[InputDecl](#inputdecl) array_ | Inputs declares the values that the option reads from the outputs of<br />other sections. Each name is unique. |  | MaxItems: 32 <br />Optional: \{\} <br /> |
| `outputs` _[OutputDecl](#outputdecl) array_ | Outputs declares the values that the plugin writes to the status of a<br />request. It includes the outputs of each section that the option<br />serves. Each key is unique. |  | Optional: \{\} <br /> |
| `limits` _[Limit](#limit) array_ | Limits are the values that the plugin chart fixes, which no<br />Environment and no claim can change, for example a permissions<br />boundary. The plugin enforces them from its chart. Display only. No<br />controller reads it. |  | Optional: \{\} <br /> |
| `grantTemplates` _[GrantTemplate](#granttemplate) array_ | GrantTemplates are the permission statements that the option asks for,<br />one Grant for each template. Each name is unique. |  | MaxItems: 32 <br />Optional: \{\} <br /> |
| `deletionPolicies` _[DeletionPolicy](#deletionpolicy) array_ | DeletionPolicies lists the deletion policies that the plugin supports.<br />Every plugin supports Delete. |  | Enum: [Delete Orphan] <br />MaxItems: 2 <br /> |
| `metricQueries` _[MetricQuery](#metricquery) array_ | MetricQueries are the Prometheus queries that the fleet manager shows<br />for a request of the option. Display only. No controller reads it. |  | Optional: \{\} <br /> |


#### PluginRegistrationStatus



PluginRegistrationStatus is the observed state of a PluginRegistration.



_Appears in:_
- [PluginRegistration](#pluginregistration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the last generation of the registration that the<br />plugin controller processed. Only the plugin controller sets it, so the<br />field is absent until the plugin controller processes the registration.<br />The operator is the plugin controller of the built-in registrations<br />whose requests it serves. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions holds Accepted and Ready. The operator sets Accepted. Its<br />False reasons are SectionMissing, OperatorVersionUnsupported, and<br />DefaultConflict. The plugin controller sets Ready from its health and<br />its credentials. On the built-in registrations whose requests the<br />operator serves, the operator sets Ready. The fleet manager offers the<br />option only when both are True. |  | Optional: \{\} <br /> |


#### PluginRequest



PluginRequest asks a plugin for the resources of one section of a claim.
A claim controller writes the spec, and the plugin controller that serves
the registration writes the status. The claim names a request
&lt;claim&gt;-&lt;section&gt;, or &lt;claim&gt;-&lt;section&gt;-&lt;registration&gt; in a section with
selection Many. The name is at most 63 characters, because other objects
carry it in a label value. A longer name is cut and ends with a hash.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `plugins.camunda.io/v1alpha1` | | |
| `kind` _string_ | `PluginRequest` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[PluginRequestSpec](#pluginrequestspec)_ | spec defines the desired state of PluginRequest |  | Required: \{\} <br /> |
| `status` _[PluginRequestStatus](#pluginrequeststatus)_ | status defines the observed state of PluginRequest |  | Optional: \{\} <br /> |


#### PluginRequestSpec



PluginRequestSpec is the desired state of a PluginRequest. A claim
controller writes it.



_Appears in:_
- [PluginRequest](#pluginrequest)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `section` _string_ | Section is the name of the PluginSection that the request fills. It<br />cannot change after the request is created. |  | MinLength: 1 <br /> |
| `registration` _string_ | Registration is the name of the PluginRegistration that serves the<br />request. It cannot change after the request is created. |  | MinLength: 1 <br /> |
| `claimRef` _[ClaimRef](#claimref)_ | ClaimRef names the claim that wrote the request. It cannot change<br />after the request is created. |  |  |
| `target` _[TargetRef](#targetref)_ | Target names the resource that the request serves, before the<br />resource exists. target.kind and target.name cannot change after the<br />request is created. |  |  |
| `inputs` _object (keys:string, values:string)_ | Inputs are the values of the inputs of the registration, by input<br />name. The claim controller resolves them from the outputs of other<br />requests of the same claim. |  | Optional: \{\} <br /> |
| `parameters` _[JSON](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#json-v1-apiextensions-k8s-io)_ | Parameters are the settings of the request, as free-form JSON. The<br />plugin checks them against the parameter schema of the registration. |  | Optional: \{\} <br /> |
| `deletionPolicy` _[DeletionPolicy](#deletionpolicy)_ | DeletionPolicy says what the plugin does with the resources of the<br />request when the request is deleted. The claim controller copies it<br />from the claim before it deletes the request. |  | Enum: [Delete Orphan] <br /> |


#### PluginRequestStatus



PluginRequestStatus is the observed state of a PluginRequest. The plugin
controller that serves the registration writes it.



_Appears in:_
- [PluginRequest](#pluginrequest)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the generation of the spec that the plugin<br />processed last. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#condition-v1-meta) array_ | Conditions are OutputsReady and Ready. OutputsReady is True when the<br />outputs are written for the current generation. Ready is False with<br />reason GrantRejected while a Grant of the request has Ready=False.<br />Ready is False with reason WaitingForGrants while no Grant of the<br />request has Ready=False and a Grant does not have Ready=True yet. Ready<br />is False with reason WaitingForEndpoints while an access request waits<br />for the endpoints of its target. Ready is False with reason<br />InvalidParameters when the parameters do not pass the registration.<br />The plugin sets the other reasons. |  | Optional: \{\} <br /> |
| `outputs` _object (keys:string, values:string)_ | Outputs are the values that the plugin publishes for the request, by<br />output key. A reader trusts them only while OutputsReady is True and<br />the observedGeneration of that condition equals metadata.generation. |  | Optional: \{\} <br /> |
| `summary` _[SummaryItem](#summaryitem) array_ | Summary is a list of facts about the request, for display only. No<br />controller reads it. The first item is the headline. |  | Optional: \{\} <br /> |
| `summaryTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#time-v1-meta)_ | SummaryTime is when the plugin wrote the summary last, for display<br />only. |  | Optional: \{\} <br /> |
| `links` _[Link](#link) array_ | Links are named URLs about the request, for example the console page<br />of a bucket, for display only. |  | Optional: \{\} <br /> |
| `podSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#labelselector-v1-meta)_ | PodSelector selects the pods that the plugin runs for the request, for<br />display only. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRef](#resourceref) array_ | Resources are the resources that the plugin made for the request, in<br />the cluster or in a cloud, for display only. |  | Optional: \{\} <br /> |


#### PluginSection



PluginSection is one section of the create flow of a claim, such as
"Backup storage" or "Access". The operator writes the core sections, and a
plugin chart writes a section that it brings. The name is at most 63
characters, because other objects carry it in a label value.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `plugins.camunda.io/v1alpha1` | | |
| `kind` _string_ | `PluginSection` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[PluginSectionSpec](#pluginsectionspec)_ | spec defines the section |  | Required: \{\} <br /> |


#### PluginSectionSpec



PluginSectionSpec describes one section of the create flow of a claim. The
registrations that serve the section are its options.



_Appears in:_
- [PluginSection](#pluginsection)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `label` _string_ | Label is the name of the section in the fleet manager, for example<br />"Backup storage". Display only. No controller reads it. |  | MinLength: 1 <br /> |
| `description` _string_ | Description says what the section is for. Display only. No controller<br />reads it. |  | Optional: \{\} <br /> |
| `order` _integer_ | Order is the position of the section in the create flow. A section<br />with a lower value comes first. Display only. No controller reads it. |  | Optional: \{\} <br /> |
| `selection` _[Selection](#selection)_ | Selection says how many options of the section one claim can select. |  | Enum: [One Many] <br /> |
| `emptyOptionLabel` _string_ | EmptyOptionLabel is the label of the option that selects nothing, for<br />example "No backups". When it is empty, the section has no empty<br />option. Display only. No controller reads it. |  | Optional: \{\} <br /> |
| `slot` _[Slot](#slot)_ | Slot names the fields of the generated resource that the outputs of<br />the section fill. When it is empty, the outputs are only inputs of<br />other registrations. |  | Enum: [workloadIdentity volumeEncryption backupStorage secondaryStorage externalAccess managementDatabases connectorsIdentity] <br />Optional: \{\} <br /> |
| `appliesTo` _[ClaimKind](#claimkind) array_ | AppliesTo lists the claim kinds that can select an option of the<br />section. A claim of another kind that selects one is refused with<br />NotAllowed. For that kind, the section is never required, also when the<br />Environment marks it required. |  | Enum: [CamundaClusterClaim CamundaManagementClusterClaim] <br /> |
| `outputs` _[OutputDecl](#outputdecl) array_ | Outputs declares the outputs that every registration of the section<br />writes. |  | Optional: \{\} <br /> |


#### ResourceRef



ResourceRef is one resource that a plugin made for a request, in the
cluster or in a cloud.



_Appears in:_
- [PluginRequestStatus](#pluginrequeststatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `kind` _string_ | Kind is the kind of the resource, for example S3Bucket or StorageClass. |  | MinLength: 1 <br /> |
| `name` _string_ | Name is the name of the resource. |  | MinLength: 1 <br /> |
| `id` _string_ | ID is the identifier of the resource in its system, for example an ARN. |  | Optional: \{\} <br /> |
| `location` _string_ | Location is where the resource is, for example a cloud region. |  | Optional: \{\} <br /> |
| `role` _string_ | Role says what the resource does for the request. |  | Optional: \{\} <br /> |
| `onOrphan` _[OnOrphan](#onorphan)_ | OnOrphan says what happens to the resource with the deletion policy<br />Orphan. |  | Enum: [Kept Deleted] <br /> |


#### Selection

_Underlying type:_ _string_

Selection says how many options of a section one claim can select.

_Validation:_
- Enum: [One Many]

_Appears in:_
- [PluginSectionSpec](#pluginsectionspec)

| Field | Description |
| --- | --- |
| `One` | SelectionOne lets a claim select at most one option of the section.<br /> |
| `Many` | SelectionMany lets a claim select more than one option of the section.<br /> |


#### ServiceAccountRef



ServiceAccountRef names a ServiceAccount in a named namespace.



_Appears in:_
- [PluginRegistrationSpec](#pluginregistrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `namespace` _string_ | Namespace is the namespace of the ServiceAccount. |  | MaxLength: 63 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br /> |
| `name` _string_ | Name is the name of the ServiceAccount. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br /> |


#### Severity

_Underlying type:_ _string_

Severity is the weight of a summary item.

_Validation:_
- Enum: [Info Warning Error]

_Appears in:_
- [SummaryItem](#summaryitem)

| Field | Description |
| --- | --- |
| `Info` | SeverityInfo is a fact that needs no action.<br /> |
| `Warning` | SeverityWarning is a fact that needs attention soon.<br /> |
| `Error` | SeverityError is a fact that needs action now.<br /> |


#### Slot

_Underlying type:_ _string_

Slot names the fields of the generated resource that the outputs of a
section fill. The set is closed.

_Validation:_
- Enum: [workloadIdentity volumeEncryption backupStorage secondaryStorage externalAccess managementDatabases connectorsIdentity]

_Appears in:_
- [PluginSectionSpec](#pluginsectionspec)

| Field | Description |
| --- | --- |
| `workloadIdentity` | SlotWorkloadIdentity fills the ServiceAccount annotations of the cluster.<br /> |
| `volumeEncryption` | SlotVolumeEncryption fills the storage class of the Zeebe volumes.<br /> |
| `backupStorage` | SlotBackupStorage fills the backup storage reference of the cluster.<br /> |
| `secondaryStorage` | SlotSecondaryStorage fills spec.storage of the cluster.<br /> |
| `externalAccess` | SlotExternalAccess fills the external URLs of a cluster or a<br />management cluster.<br /> |
| `managementDatabases` | SlotManagementDatabases fills the database references of Keycloak,<br />Identity, Web Modeler, and Hub in a management cluster.<br /> |
| `connectorsIdentity` | SlotConnectorsIdentity fills the ServiceAccount annotations of the<br />Connectors.<br /> |


#### SummaryItem



SummaryItem is one fact that a plugin reports about a request.



_Appears in:_
- [PluginRequestStatus](#pluginrequeststatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `label` _string_ | Label names the fact. |  | MinLength: 1 <br /> |
| `value` _string_ | Value is the value of the fact. |  |  |
| `severity` _[Severity](#severity)_ | Severity is the weight of the fact. The fleet manager lists Warning<br />and Error items as warnings. | Info | Enum: [Info Warning Error] <br />Optional: \{\} <br /> |


#### TargetRef



TargetRef names the resource that a request serves. The claim names it
before the resource exists.



_Appears in:_
- [PluginRequestSpec](#pluginrequestspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `kind` _string_ | Kind is the kind of the resource, for example CamundaCluster. |  | MinLength: 1 <br /> |
| `name` _string_ | Name is the name of the resource, in the namespace of the request. |  | MinLength: 1 <br /> |
| `serviceAccountName` _string_ | ServiceAccountName is the ServiceAccount that the pods of the resource<br />run under. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Optional: \{\} <br /> |
| `additionalServiceAccounts` _string array_ | AdditionalServiceAccounts are the names of more ServiceAccounts that<br />the cloud identity of the request also trusts. Examples are the<br />ServiceAccounts of the built-in storage that takes the backup storage<br />input. Each name is a ServiceAccount in the namespace of the request.<br />A name with a namespace part is refused, so that a request never makes<br />a cloud identity trust a ServiceAccount of another namespace. |  | items:MaxLength: 253 <br />items:Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Optional: \{\} <br /> |



## providers.camunda.io/v1

Package v1 contains API Schema definitions for the providers v1 API group.
A kind of this group runs a backend through an operator that this operator
does not install, and publishes a contract of the core group. No kind of
the core group imports a type of this package.

### Resource Types
- [CloudNativePGSettings](#cloudnativepgsettings)
- [ECKSettings](#ecksettings)



#### CloudNativePGArchive



CloudNativePGArchive configures the continuous archive of the servers.



_Appears in:_
- [CloudNativePGSettingsSpec](#cloudnativepgsettingsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `baseBackupSchedule` _string_ | BaseBackupSchedule is when the server takes a base backup. It is the<br />six-field cron of CloudNativePG (seconds first, in UTC), or one of the<br />descriptors @yearly, @annually, @monthly, @weekly, @daily, @midnight,<br />@hourly and @every. The first base backup runs on the primary as soon<br />as the primary is healthy and Barman is ready, whatever the schedule<br />says. Recovery from the archive requires that backup to complete.<br />The API server refuses the five-field cron of a Kubernetes CronJob.<br />CloudNativePG reads the first field as seconds, so a five-field value<br />runs at a different time than intended.<br />Each field has the bounds that CloudNativePG accepts. Seconds and<br />minutes take 0-59, and hours take 0-23. The day of the month takes<br />1-31, and the month takes 1-12 or JAN-DEC. The day of the week takes<br />0-6 or SUN-SAT. The schema cannot find a range whose first value is<br />above its second, such as FRI-MON. The operator refuses such a range:<br />each class that points to these settings reports Accepted False with<br />the reason InvalidParameters.<br />A step has at most three digits. An @every number has at most six<br />digits on each side of the point. These limits are stricter than the<br />parser of CloudNativePG. That parser accepts a longer number, then<br />overflows and stops taking base backups. | 0 0 2 * * * | Pattern: `^(\s*([*?]\|[0-5]?\d(-[0-5]?\d)?)(/[1-9]\d\{0,2\})?(,([*?]\|[0-5]?\d(-[0-5]?\d)?)(/[1-9]\d\{0,2\})?)*\s+([*?]\|[0-5]?\d(-[0-5]?\d)?)(/[1-9]\d\{0,2\})?(,([*?]\|[0-5]?\d(-[0-5]?\d)?)(/[1-9]\d\{0,2\})?)*\s+([*?]\|([01]?\d\|2[0-3])(-([01]?\d\|2[0-3]))?)(/[1-9]\d\{0,2\})?(,([*?]\|([01]?\d\|2[0-3])(-([01]?\d\|2[0-3]))?)(/[1-9]\d\{0,2\})?)*\s+([*?]\|([1-9]\|[12]\d\|3[01])(-([1-9]\|[12]\d\|3[01]))?)(/[1-9]\d\{0,2\})?(,([*?]\|([1-9]\|[12]\d\|3[01])(-([1-9]\|[12]\d\|3[01]))?)(/[1-9]\d\{0,2\})?)*\s+([*?]\|([1-9]\|1[0-2]\|[Jj]([Aa][Nn]\|[Uu][LlNn])\|[Ff][Ee][Bb]\|[Mm][Aa][RrYy]\|[Aa]([Pp][Rr]\|[Uu][Gg])\|[Ss][Ee][Pp]\|[Oo][Cc][Tt]\|[Nn][Oo][Vv]\|[Dd][Ee][Cc])(-([1-9]\|1[0-2]\|[Jj]([Aa][Nn]\|[Uu][LlNn])\|[Ff][Ee][Bb]\|[Mm][Aa][RrYy]\|[Aa]([Pp][Rr]\|[Uu][Gg])\|[Ss][Ee][Pp]\|[Oo][Cc][Tt]\|[Nn][Oo][Vv]\|[Dd][Ee][Cc]))?)(/[1-9]\d\{0,2\})?(,([*?]\|([1-9]\|1[0-2]\|[Jj]([Aa][Nn]\|[Uu][LlNn])\|[Ff][Ee][Bb]\|[Mm][Aa][RrYy]\|[Aa]([Pp][Rr]\|[Uu][Gg])\|[Ss][Ee][Pp]\|[Oo][Cc][Tt]\|[Nn][Oo][Vv]\|[Dd][Ee][Cc])(-([1-9]\|1[0-2]\|[Jj]([Aa][Nn]\|[Uu][LlNn])\|[Ff][Ee][Bb]\|[Mm][Aa][RrYy]\|[Aa]([Pp][Rr]\|[Uu][Gg])\|[Ss][Ee][Pp]\|[Oo][Cc][Tt]\|[Nn][Oo][Vv]\|[Dd][Ee][Cc]))?)(/[1-9]\d\{0,2\})?)*\s+([*?]\|([0-6]\|[Ss]([Uu][Nn]\|[Aa][Tt])\|[Mm][Oo][Nn]\|[Tt]([Uu][Ee]\|[Hh][Uu])\|[Ww][Ee][Dd]\|[Ff][Rr][Ii])(-([0-6]\|[Ss]([Uu][Nn]\|[Aa][Tt])\|[Mm][Oo][Nn]\|[Tt]([Uu][Ee]\|[Hh][Uu])\|[Ww][Ee][Dd]\|[Ff][Rr][Ii]))?)(/[1-9]\d\{0,2\})?(,([*?]\|([0-6]\|[Ss]([Uu][Nn]\|[Aa][Tt])\|[Mm][Oo][Nn]\|[Tt]([Uu][Ee]\|[Hh][Uu])\|[Ww][Ee][Dd]\|[Ff][Rr][Ii])(-([0-6]\|[Ss]([Uu][Nn]\|[Aa][Tt])\|[Mm][Oo][Nn]\|[Tt]([Uu][Ee]\|[Hh][Uu])\|[Ww][Ee][Dd]\|[Ff][Rr][Ii]))?)(/[1-9]\d\{0,2\})?)*\s*\|@((year\|annual\|month\|week\|dai\|hour)ly\|midnight\|every (\d\{1,6\}(\.\d\{1,6\})?[hms])+))$` <br />Optional: \{\} <br /> |


#### CloudNativePGMonitoring



CloudNativePGMonitoring groups the Prometheus scraping integration of the
servers.



_Appears in:_
- [CloudNativePGSettingsSpec](#cloudnativepgsettingsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podMonitor` _[PodMonitorSpec](#podmonitorspec)_ | PodMonitor configures the Prometheus PodMonitor over the instance pods. |  | Optional: \{\} <br /> |


#### CloudNativePGSettings



CloudNativePGSettings is a cluster-scoped kind that holds the settings of
the CloudNativePG controller. A DatabaseServerClass points to it with
parametersRef. It has no status. A change reaches each server of each class
that points to it at the next reconcile of the server. The operator creates
the settings default at its start when they do not exist.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `providers.camunda.io/v1` | | |
| `kind` _string_ | `CloudNativePGSettings` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[CloudNativePGSettingsSpec](#cloudnativepgsettingsspec)_ | spec defines the settings of CloudNativePGSettings |  | Required: \{\} <br /> |


#### CloudNativePGSettingsSpec



CloudNativePGSettingsSpec defines the settings that the CloudNativePG
controller applies to each database server of a class that points to
them.



_Appears in:_
- [CloudNativePGSettings](#cloudnativepgsettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `imageRepository` _string_ | ImageRepository is the repository of the PostgreSQL image, for example<br />a mirror in an air-gapped cluster. The tag is the major version of the<br />server, so a replacement must publish the same tags. | ghcr.io/cloudnative-pg/postgresql | Pattern: `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]+(/[a-z0-9]+([._-][a-z0-9]+)*)+\|(/[a-z0-9]+([._-][a-z0-9]+)*)*)/?$` <br />Optional: \{\} <br /> |
| `storageClassName` _string_ | StorageClassName is the StorageClass of the data volumes. A server that<br />names a StorageClass of its own uses that one. When both are unset, the<br />volumes use the default StorageClass of the Kubernetes cluster. |  | Optional: \{\} <br /> |
| `walStorageSize` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#quantity-resource-api)_ | WALStorageSize puts the write-ahead log of each instance on a separate<br />volume of this size. When unset, the log stays on the data volume. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the instance pods. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels applied to the instance pods. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations applied to the instance pods. |  | Optional: \{\} <br /> |
| `monitoring` _[CloudNativePGMonitoring](#cloudnativepgmonitoring)_ | Monitoring configures the Prometheus scraping integration. |  | Optional: \{\} <br /> |
| `archive` _[CloudNativePGArchive](#cloudnativepgarchive)_ | Archive configures the continuous archive of a server that asks for<br />point-in-time recovery. | \{  \} | Optional: \{\} <br /> |
| `parameters` _object (keys:string, values:string)_ | Parameters are the default PostgreSQL parameters of each server, by<br />name. A server that sets a parameter of the same name in spec.parameters<br />uses its own value. The API server refuses the same names as on a<br />DatabaseServer.<br />Each server also refuses the names and values that a DatabaseServer<br />describes, and CloudNativePG refuses some more. ParametersReady on each<br />server reports them, and the other parameters still apply. A change of<br />some parameters restarts the instances of each server. |  | MaxProperties: 64 <br />Optional: \{\} <br /> |


#### ECKExporter



ECKExporter tunes the elasticsearch_exporter Deployment that
ServiceMonitorSpec.Enabled deploys.



_Appears in:_
- [ECKMonitoring](#eckmonitoring)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `image` _string_ | Image overrides the exporter image. Defaults to the pinned<br />quay.io/prometheuscommunity/elasticsearch-exporter release of the<br />operator. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#resourcerequirements-v1-core)_ | Resources are the CPU and memory of the exporter container. |  | Optional: \{\} <br /> |


#### ECKMonitoring



ECKMonitoring groups the Prometheus scraping integration of a server.



_Appears in:_
- [ECKSettingsSpec](#ecksettingsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serviceMonitor` _[ServiceMonitorSpec](#servicemonitorspec)_ | ServiceMonitor configures the exporter and the Prometheus<br />ServiceMonitor. |  | Optional: \{\} <br /> |
| `exporter` _[ECKExporter](#eckexporter)_ | Exporter tunes the exporter Deployment. |  | Optional: \{\} <br /> |


#### ECKSettings



ECKSettings is a cluster-scoped kind that holds the settings of the ECK
controller. A SearchServerClass points to it with parametersRef. It has no
status. A change reaches each server of each class that points to it at the
next reconcile of the server. A server is not Ready while its namespace
lacks a Secret, a ConfigMap, or a key that the settings need. A reference
with optional set to true is not needed. The operator creates the settings
default at its start when they do not exist.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `providers.camunda.io/v1` | | |
| `kind` _string_ | `ECKSettings` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[ECKSettingsSpec](#ecksettingsspec)_ | spec defines the settings of ECKSettings |  | Required: \{\} <br /> |


#### ECKSettingsSpec



ECKSettingsSpec defines the settings that the ECK controller applies to
each search server of a class that points to them.



_Appears in:_
- [ECKSettings](#ecksettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `storageClassName` _string_ | StorageClassName is the StorageClass of the data volumes. A server that<br />names a StorageClass of its own uses that one. When both are unset, the<br />volumes use the default StorageClass of the Kubernetes cluster. The<br />StorageClass of a server cannot change after its ECK Elasticsearch<br />resource exists. A server whose ECK resource exists keeps its<br />StorageClass and records a StorageClassChangeIgnored event. A server<br />without an ECK resource takes the new StorageClass, also a suspended<br />server when it resumes. Volumes that a suspension or whenDeleted Retain<br />kept keep their StorageClass. |  | Optional: \{\} <br /> |
| `scheduling` _[SchedulingSpec](#schedulingspec)_ | Scheduling holds the scheduling constraints of the Elasticsearch pods. |  | Optional: \{\} <br /> |
| `podLabels` _object (keys:string, values:string)_ | PodLabels are extra labels applied to the Elasticsearch pods. |  | Optional: \{\} <br /> |
| `podAnnotations` _object (keys:string, values:string)_ | PodAnnotations are extra annotations applied to the Elasticsearch pods.<br />The key camunda.io/service-account-hash belongs to the operator, and a<br />value for it does not reach the pods. |  | Optional: \{\} <br /> |
| `monitoring` _[ECKMonitoring](#eckmonitoring)_ | Monitoring configures the Prometheus scraping integration. |  | Optional: \{\} <br /> |
| `extraEnv` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envvar-v1-core) array_ | ExtraEnv are extra environment variables for every Elasticsearch node.<br />Each ConfigMap and Secret that a variable reads must exist in the<br />namespace of every server of each class that points to these settings.<br />A reference with optional set to true can be missing. |  | Optional: \{\} <br /> |
| `extraEnvFrom` _[EnvFromSource](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.37/#envfromsource-v1-core) array_ | ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) for<br />every Elasticsearch node. Each source without optional set to true must<br />exist in the namespace of every server of each class that points to<br />these settings. |  | Optional: \{\} <br /> |
| `secureSettings` _[SecureSettingsSource](#securesettingssource) array_ | SecureSettings are Secrets that ECK loads into the keystore of every<br />node. Each Secret must exist in the namespace of every server of each<br />class that points to these settings. The operator adds the credentials<br />of the backupStorage of a server to the keystore itself. Use this field<br />for all other keystore entries. |  | Optional: \{\} <br /> |
| `persistentVolumeClaimRetentionPolicy` _[PersistentVolumeClaimRetentionPolicy](#persistentvolumeclaimretentionpolicy)_ | PersistentVolumeClaimRetentionPolicy says what happens to the data<br />volumes when a SearchServer is deleted. Suspension always keeps them. |  | Optional: \{\} <br /> |


#### SecureSettingEntry



SecureSettingEntry projects one key of a Secret to a named entry of the
Elasticsearch keystore.



_Appears in:_
- [SecureSettingsSource](#securesettingssource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | Key in the Secret. |  | MinLength: 1 <br /> |
| `path` _string_ | Path is the keystore entry that the key becomes, for example<br />s3.client.default.access_key. |  | MinLength: 1 <br /> |


#### SecureSettingsSource



SecureSettingsSource references a Secret that ECK loads into the keystore
of every Elasticsearch node. Elasticsearch reads credentials only from the
keystore, never from the settings of a snapshot repository.



_Appears in:_
- [ECKSettingsSpec](#ecksettingsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secretName` _string_ | SecretName is the Secret, in the namespace of the server that loads<br />it. |  | MinLength: 1 <br /> |
| `entries` _[SecureSettingEntry](#securesettingentry) array_ | Entries maps single keys to keystore entries. An empty list loads<br />every key of the Secret under its own name. |  | Optional: \{\} <br /> |


