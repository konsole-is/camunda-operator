import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{t}from"./react-CZ2p1054.js";import{t as a}from"./jsx-runtime-CGaD2xCj.js";import{n,t as i}from"./createLucideIcon-BZ_dJVvi.js";import{r,t as o}from"./kinds-B9Qn5GbY.js";var s,c;function l(){return(l=e((()=>{n(),(s={name:`circle-question-mark`,size:24,node:[[`circle`,{cx:`12`,cy:`12`,r:`10`,key:`1mglay`}],[`path`,{d:`M9 9.5a3 2.5 0 0 1 6 0c0 2-2 2-3 3.5`,key:`1k8m61`}],[`path`,{d:`M12 17h.01`,key:`p32p05`}]],aliases:[`help-circle`,`circle-help`]}).node,c=i(s)})))()}var u;function d(){return(d=e((()=>{u={"core.camunda.io":{BackupSchedule:{spec:{description:`spec defines the desired state of BackupSchedule`,anchor:`#backupschedule`},"spec.clusterRef":{description:`ClusterRef references the CamundaCluster to back up. At each trigger,
the operator creates the backup kind for the storage type of the
cluster: LogicalBackupSearch or LogicalBackupRDBMS.`,anchor:`#backupschedulespec`},"spec.clusterRef.name":{description:`Name is the name of the CamundaCluster, in the namespace of this
object.`,anchor:`#clusterref`},"spec.retained":{description:`Retained limits how many backups of this schedule stay. The schedule
counts and deletes the backups in its namespace whose
camunda.io/backup-schedule label names this schedule. A backup that you
create with that label counts too, and the schedule can delete it. The
schedule never deletes a backup that is not in a final phase.`,anchor:`#backupschedulespec`},"spec.retained.completed":{description:`Completed is how many completed backups the schedule keeps.`,anchor:`#retainedbackups`},"spec.retained.failed":{description:`Failed is how many failed backups the schedule keeps. With zero, the
operator deletes a failed backup soon after it fails.`,anchor:`#retainedbackups`},"spec.schedule":{description:`Schedule is when the backups run: a five-field cron expression
(minute, hour, day of month, month, day of week), evaluated in UTC.`,anchor:`#backupschedulespec`},status:{description:`status defines the observed state of BackupSchedule`,anchor:`#backupschedule`},"status.conditions":{description:`Conditions represent the current state. The Ready condition has the
reason Healthy when the references and the cron expression are valid,
and InvalidReference when one of them is not.`,anchor:`#backupschedulestatus`},"status.lastBackupName":{description:`LastBackupName is the backup that the schedule created most recently.`,anchor:`#backupschedulestatus`},"status.lastScheduleTime":{description:`LastScheduleTime is the last trigger that the schedule used, also when
it skipped the trigger. The schedule never tries a skipped trigger
again.`,anchor:`#backupschedulestatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#backupschedulestatus`}},CamundaCluster:{spec:{description:`spec defines the desired state of CamundaCluster`,anchor:`#camundacluster`},"spec.admin":{description:`Admin configures the Admin web application (Orchestration Cluster
Identity before Camunda 8.9). Its Spring profile is admin.`,anchor:`#camundaclusterspec`},"spec.admin.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#webappspec`},"spec.admin.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#webappspec`},"spec.admin.mode":{description:`Mode selects a Deployment of the unified binary that serves only this
application (Standalone) or the nearest standalone host up the chain
(Embedded). Defaults to Embedded. The workload fields have an effect
only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
Embedded mode, they apply to the host process.`,anchor:`#webappspec`},"spec.admin.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#webappspec`},"spec.admin.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#webappspec`},"spec.admin.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.admin.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.admin.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#webappspec`},"spec.admin.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#webappspec`},"spec.admin.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#webappspec`},"spec.admin.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#webappspec`},"spec.admin.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.admin.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.admin.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.admin.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.admin.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.auth":{description:`Auth holds the credentials of this cluster and the identities that get
its admin role. Under OIDC, it holds the client credentials and the
administrators. Under basic authentication, it holds the admin
credential that the operator owns.`,anchor:`#camundaclusterspec`},"spec.auth.admin":{description:`Admin holds the identities that get the admin role of this cluster. It
applies under OIDC only. Basic authentication seeds its own
administrator and ignores this block.`,anchor:`#clusterauthspec`},"spec.auth.admin.clients":{description:`Clients are the values of the client id claim that get the admin role.
A client entry matches only when the platform config sets
auth.oidc.clientIdClaim.`,anchor:`#clusteradminspec`},"spec.auth.admin.mappingRules":{description:`MappingRules give the admin role to every token that holds a claim with
a given value.`,anchor:`#clusteradminspec`},"spec.auth.admin.mappingRules.claimName":{description:`ClaimName is the name of a claim, or a JSONPath expression that points
at a claim.`,anchor:`#adminmappingrule`},"spec.auth.admin.mappingRules.claimValue":{description:`ClaimValue is the value that the claim must hold for the rule to match.`,anchor:`#adminmappingrule`},"spec.auth.admin.mappingRules.id":{description:`ID names the rule inside the cluster. The Admin web application lists it
under Mapping Rules.`,anchor:`#adminmappingrule`},"spec.auth.admin.users":{description:`Users are the values of the username claim that get the admin role.`,anchor:`#clusteradminspec`},"spec.auth.audience":{description:`Audience is the audience that access tokens must carry. Defaults to
the client ID that the cluster uses.`,anchor:`#clusterauthspec`},"spec.auth.basic":{description:`Basic configures the admin credential that the operator owns. It
applies under basic authentication only. OIDC ignores this block, like
basic authentication ignores admin.`,anchor:`#clusterauthspec`},"spec.auth.basic.adminEmail":{description:`AdminEmail is the email address of the admin user that the operator
seeds. The orchestration cluster stores it on that user, and the Admin
web application shows it. Set the address of the person or the team
that owns the cluster.

When empty, the operator uses admin@example.com. RFC 2606 reserves this
domain for documentation, so the default is not the address of a real
person.

The operator applies a changed value to the running cluster. The
cluster validates the address and refuses a domain without a dot. When
the cluster refuses an address, AdminSecretReady shows its answer.`,anchor:`#basicauthspec`},"spec.auth.basic.passwordRotation":{description:`PasswordRotation requests one rotation of the admin password. Set it
to a value that differs from the applied one, for example a date. The
operator generates a new password and sets it on the admin user of the
running cluster. Then it publishes the password in the admin Secret.
The connectors Deployment restarts with the new password. An empty
value never rotates. A suspended cluster rotates after it resumes.

status.adminPassword.rotation shows the applied value. A preset can set
this field. Then every cluster that references the preset rotates, and
each of these clusters reports its own status.`,anchor:`#basicauthspec`},"spec.auth.clientId":{description:`ClientID is the OIDC client ID of this cluster. A client ID replaces
the whole client: the audience and the client secret then come from
this block only. Requires clientSecretRef.`,anchor:`#clusterauthspec`},"spec.auth.clientSecretRef":{description:`ClientSecretRef names the Secret that holds the OIDC client secret of
this cluster. Required when clientId is set.`,anchor:`#clusterauthspec`},"spec.auth.clientSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.auth.clientSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.backup":{description:`Backup configures the backups of this cluster. It sets the schedule and
the retention of the primary-storage backups that Zeebe takes, and the
pod of the database dump Job. A preset can set this block, but not
backupStorageRef. The block applies only to a cluster with relational
secondary storage. Only such a cluster has continuous and scheduled
primary-storage backups and the dump Job.`,anchor:`#camundaclusterspec`},"spec.backup.dump":{description:`Dump configures the Job that writes the logical database to the backup
bucket. A LogicalBackupRDBMS can replace this block as a whole.`,anchor:`#clusterbackupspec`},"spec.backup.dump.activeDeadlineSeconds":{description:`ActiveDeadlineSeconds is the number of seconds that the dump Job can
run before it fails, counted from its start. When the dump block that
applies does not set it, the Job gets 86400 (24 hours). In the block of
the cluster, an unset value takes the value of the preset. The
spec.dump of a LogicalBackupRDBMS replaces the block of the cluster, so
an unset value there gives 86400, not the value of the cluster. An unset
value in the spec.pod of a DatabaseBackup or a DatabaseRestore also
gives 86400.

The default is large, so that a very large dump can complete. The Job
always has a deadline. A pod that cannot start uses no retry, so
without a deadline a broken Job stays active for the life of the
backup. A lower value fails a stuck dump sooner. A higher value gives a
long dump the time that it needs.`,anchor:`#backupdumpspec`},"spec.backup.dump.extraEnv":{description:`ExtraEnv are extra environment variables of the dump pod.

In the spec.dump of a LogicalBackupRDBMS, every name that starts with
PG or UPLOAD_ is reserved, and the API server refuses it. A PG* name is
connection policy, because libpq reads PGHOSTADDR, PGSERVICE,
PGOPTIONS, and more. UPLOAD_* is the upload contract. The variables of
a backup reach only the dump container, never the upload container.
Cloud SDKs read endpoint, proxy, and configuration variables from the
environment, and the author of a backup must not change where the dump
goes.

In the spec.backup.dump of the cluster, no name is reserved, and the
variables reach every container. The cluster owner sets the connection
policy, PGSSLMODE included. The same holds for the spec.pod of a
DatabaseBackup and of a DatabaseRestore.

Unlike the extraEnv of a workload, this list is atomic. One field
manager owns the whole list, because no extension adds entries to a
dump pod.`,anchor:`#backupdumpspec`},"spec.backup.dump.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources of the dump pod. In the
spec.dump of a LogicalBackupRDBMS, every source needs a prefix that
cannot make a PG* or UPLOAD_* name. The writer of the referenced object
chooses its keys. As with ExtraEnv, the sources of a
backup reach only the dump container. The block of the cluster and the
spec.pod of a DatabaseBackup or a DatabaseRestore need no prefix, and
their sources reach every container.`,anchor:`#backupdumpspec`},"spec.backup.dump.podAnnotations":{description:`PodAnnotations are extra annotations of the dump pod. A service mesh
sidecar keeps running after the dump finishes, and the Job does not
complete. Set the injection annotation of the mesh to false here.`,anchor:`#backupdumpspec`},"spec.backup.dump.podLabels":{description:`PodLabels are extra labels of the dump pod.`,anchor:`#backupdumpspec`},"spec.backup.dump.postgresImage":{description:`PostgresImage is the full image reference of the dump container. It
replaces the default postgres:<major> of the upstream registry. Set it
in an air-gapped installation, where the default image is not
available.`,anchor:`#backupdumpspec`},"spec.backup.dump.resources":{description:`Resources are the CPU and memory of the dump pod.`,anchor:`#backupdumpspec`},"spec.backup.dump.scheduling":{description:`Scheduling holds the scheduling constraints of the dump pod. When set,
it replaces the block of a preset, with no merge.`,anchor:`#backupdumpspec`},"spec.backup.dump.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.backup.dump.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.backup.dump.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.backup.dump.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.backup.dump.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.backup.dump.scratchVolume":{description:`ScratchVolume is where the pod writes the dump before the upload. When
set, it replaces the block of a preset, with no merge. The dump pod
runs with fsGroup 999, the postgres group. Thus pg_dump can write to a
volume that a storage class gives with the root owner.`,anchor:`#backupdumpspec`},"spec.backup.dump.scratchVolume.sizeLimit":{description:`SizeLimit is the size of the emptyDir that holds the dump. Set it to
the size the dump needs, with room to spare.`,anchor:`#scratchvolumespec`},"spec.backup.dump.scratchVolume.storageClassName":{description:`StorageClassName makes the scratch volume a PersistentVolumeClaim of
this class, not an emptyDir. Use it when the dump is larger than the
ephemeral storage of a node.`,anchor:`#scratchvolumespec`},"spec.backup.primaryStorage":{description:`PrimaryStorage configures the backups that Zeebe takes of its own
primary storage. A point-in-time restore uses them.`,anchor:`#clusterbackupspec`},"spec.backup.primaryStorage.checkpointInterval":{description:`CheckpointInterval is the interval at which Zeebe writes marker
checkpoints into the log stream, as an ISO 8601 duration of days and
time (P2DT3H, PT15M). Camunda parses no week, month, or year units.
It is the granularity of a point-in-time restore. Defaults to PT15M.`,anchor:`#primarystoragebackupspec`},"spec.backup.primaryStorage.continuous":{description:`Continuous keeps every log segment until it is backed up, so that a
restore finds a range without gaps. Defaults to true on a relational
cluster with a backupStorageRef. A preset can turn it on for many
clusters, and one cluster can still turn it off.`,anchor:`#primarystoragebackupspec`},"spec.backup.primaryStorage.retention":{description:`Retention bounds how long Zeebe keeps its primary-storage backups.`,anchor:`#primarystoragebackupspec`},"spec.backup.primaryStorage.retention.cleanupSchedule":{description:`CleanupSchedule is the interval at which Zeebe looks for backups
outside the window: an ISO 8601 duration, a CRON expression, or
"none". Defaults to PT1H.`,anchor:`#primarystorageretentionspec`},"spec.backup.primaryStorage.retention.window":{description:`Window is how far back the backups stay available for a restore, as an
ISO 8601 duration of days and time (P7D, PT12H). Camunda parses no
week, month, or year units. Defaults to P7D. It limits the restore
window, so set it at least as long as the recovery point that the
cluster needs. A BackupSchedule can keep database dumps for longer than
this window. A restore of such an old dump is not possible.`,anchor:`#primarystorageretentionspec`},"spec.backup.primaryStorage.schedule":{description:`Schedule is the interval at which Zeebe takes a primary-storage
backup: an ISO 8601 duration, a CRON expression, or "none". Defaults
to PT1H. Always use a schedule with continuous. Otherwise the log grows
without limit.`,anchor:`#primarystoragebackupspec`},"spec.backupStorageRef":{description:`BackupStorageRef names an ObjectStorageConfig, in the namespace of
this cluster, for backups.`,anchor:`#camundaclusterspec`},"spec.connectors":{description:`Connectors configures the connectors runtime.`,anchor:`#camundaclusterspec`},"spec.connectors.enabled":{description:`Enabled runs the connectors runtime when true. Defaults to false.`,anchor:`#connectorsspec`},"spec.connectors.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#connectorsspec`},"spec.connectors.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#connectorsspec`},"spec.connectors.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#connectorsspec`},"spec.connectors.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#connectorsspec`},"spec.connectors.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.connectors.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.connectors.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#connectorsspec`},"spec.connectors.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#connectorsspec`},"spec.connectors.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#connectorsspec`},"spec.connectors.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#connectorsspec`},"spec.connectors.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.connectors.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.connectors.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.connectors.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.connectors.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.connectors.serviceAccount":{description:`ServiceAccount configures the ServiceAccount of the connectors pods.
When unset, they run under the default ServiceAccount of the namespace.
When set, they run under <name>-connectors, or under name. Only
the annotations of this block go on the account, never the identities
of the buckets. When they carry azure.workload.identity/client-id, the
connectors pods get the label azure.workload.identity/use: "true". The
connectors never run under the cluster ServiceAccount: name must differ
from it, and a spec.serviceAccount.name of default needs this block, or
Ready reports InvalidReference. The name default needs create false. A
preset can set this block, except name.`,anchor:`#connectorsspec`},"spec.connectors.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.connectors.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.connectors.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.connectors.version":{description:`Version is the version of the connectors bundle image, as a full
semantic version. Use the same minor as the cluster, such as 8.9.x for
a cluster on 8.9. The patch does not follow the cluster patch. Required
when connectors are enabled, unless the resolved release provides it.
Forbidden in a preset.`,anchor:`#connectorsspec`},"spec.documentStorageRef":{description:`DocumentStorageRef names an ObjectStorageConfig, in the namespace of
this cluster, for document storage.`,anchor:`#camundaclusterspec`},"spec.externalUrl":{description:`ExternalURL is the external base URL of the cluster. The operator uses
it for OIDC redirect URLs and web application links. It creates no
Ingress.`,anchor:`#camundaclusterspec`},"spec.extraEnv":{description:`ExtraEnv are extra environment variables of every workload. A
per-component entry wins over an entry here with the same name.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

A CamundaManagementCluster that runs Console and serves this cluster
owns the four CAMUNDA_CONSOLE_PING_ entries. It replaces what you set
under these names. If your entry under one of these names has
valueFrom, the management cluster removes it. One entry cannot hold a
value and a reference together.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#camundaclusterspec`},"spec.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of
every workload.`,anchor:`#camundaclusterspec`},"spec.gateway":{description:`Gateway configures the gateway.`,anchor:`#camundaclusterspec`},"spec.gateway.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#gatewayspec`},"spec.gateway.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#gatewayspec`},"spec.gateway.mode":{description:`Mode selects a Deployment of the unified binary (Standalone) or the
embedded gateway of the brokers (Embedded). Defaults to Standalone.
The workload fields have an effect only in Standalone mode. The
exception is extraEnv and extraEnvFrom: in Embedded mode, they apply to
the brokers.`,anchor:`#gatewayspec`},"spec.gateway.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#gatewayspec`},"spec.gateway.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#gatewayspec`},"spec.gateway.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.gateway.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.gateway.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#gatewayspec`},"spec.gateway.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#gatewayspec`},"spec.gateway.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#gatewayspec`},"spec.gateway.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#gatewayspec`},"spec.gateway.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.gateway.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.gateway.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.gateway.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.gateway.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.indexReplicas":{description:`IndexReplicas is the replica count of each index that the cluster
creates in an Elasticsearch secondary storage. When it is not set, the
nodeCount of the storage contract gives the count: 0 on one node, 1 on
two or more nodes. Without a nodeCount, Camunda keeps its own default.
When indexReplicas is not set and the extraEnv of a process sets a
legacy replica key, that process keeps the value of the key.

The cluster applies the count to its existing indices when it starts.
If the nodes cannot place the count, the operator keeps it and records
an IndexReplicasExceedNodes Warning event on the CamundaCluster. A
relational secondary
storage ignores this field.`,anchor:`#camundaclusterspec`},"spec.monitoring":{description:`Monitoring configures the monitoring integrations.`,anchor:`#camundaclusterspec`},"spec.monitoring.serviceMonitor":{description:`ServiceMonitor configures the Prometheus ServiceMonitors. When enabled,
the operator creates one ServiceMonitor for each process, with the name
of the workload. It scrapes /actuator/prometheus on the management port
9600 of a unified process, and on the HTTP port 8080 of connectors.`,anchor:`#clustermonitoringspec`},"spec.monitoring.serviceMonitor.annotations":{description:`Annotations are extra annotations applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.monitoring.serviceMonitor.enabled":{description:`Enabled creates the ServiceMonitors (and, for a SearchServer of the
class eck, the exporter) when true. Defaults to false.`,anchor:`#servicemonitorspec`},"spec.monitoring.serviceMonitor.labels":{description:`Labels are extra labels applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.operate":{description:`Operate configures the Operate web application.`,anchor:`#camundaclusterspec`},"spec.operate.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#webappspec`},"spec.operate.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#webappspec`},"spec.operate.mode":{description:`Mode selects a Deployment of the unified binary that serves only this
application (Standalone) or the nearest standalone host up the chain
(Embedded). Defaults to Embedded. The workload fields have an effect
only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
Embedded mode, they apply to the host process.`,anchor:`#webappspec`},"spec.operate.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#webappspec`},"spec.operate.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#webappspec`},"spec.operate.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.operate.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.operate.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#webappspec`},"spec.operate.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#webappspec`},"spec.operate.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#webappspec`},"spec.operate.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#webappspec`},"spec.operate.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.operate.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.operate.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.operate.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.operate.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.pause":{description:`Pause stops the reconciliation of this cluster: the operator changes no
workload and writes no status. It records a Paused event instead. Other
resources that use the cluster, such as a BackupSchedule or a restore,
still act on it. When you delete a paused cluster, the operator still
releases its storage backends. Defaults to false.`,anchor:`#camundaclusterspec`},"spec.platformConfigRef":{description:`PlatformConfigRef names the cluster-scoped CamundaPlatformConfig that
provides auth, license, and image repositories. Required on a
CamundaCluster, forbidden in a preset.`,anchor:`#camundaclusterspec`},"spec.podAnnotations":{description:`PodAnnotations are extra annotations of every workload pod. The keys
camunda.io/config-hash and camunda.io/service-account-hash belong to the
operator. A value for them here, or in the podAnnotations of a process,
does not reach the pods.`,anchor:`#camundaclusterspec`},"spec.podLabels":{description:`PodLabels are extra labels of every workload pod.`,anchor:`#camundaclusterspec`},"spec.presetRef":{description:`PresetRef names a cluster-scoped CamundaClusterPreset used as the
configuration baseline. The preset doc lists the merge rules.`,anchor:`#camundaclusterspec`},"spec.releaseRef":{description:`ReleaseRef names a cluster-scoped CamundaRelease that provides the
versions, the pinned images, and the environment of a version. It
merges over the preset and under this spec. Forbidden in a preset.`,anchor:`#camundaclusterspec`},"spec.scheduling":{description:`Scheduling holds the scheduling constraints of every workload that does
not set its own. When set, it replaces the scheduling block of a preset,
with no merge.`,anchor:`#camundaclusterspec`},"spec.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.secrets":{description:`Secrets configures the store that the cluster resolves process secrets
from: Kubernetes Secrets, AWS Secrets Manager, or GCP Secret Manager.
Every workload except the connectors reads the store. The AWS and GCP
stores authenticate through the workload identity of serviceAccount.
Needs Camunda 8.10 or later: on an older version, Ready is False with
reason UnsupportedVersion. Forbidden in a preset.`,anchor:`#camundaclusterspec`},"spec.secrets.cache":{description:`Cache configures the cache of resolved secrets. When it is not set,
Camunda keeps its defaults: a ttl of 20m and a maxSize of 1000.`,anchor:`#secretsspec`},"spec.secrets.cache.maxSize":{description:`MaxSize is the largest number of secrets in the cache. Camunda
defaults to 1000.`,anchor:`#secretcachespec`},"spec.secrets.cache.ttl":{description:`TTL is how long the cluster serves a resolved secret from the cache
before it reads the store again. It is a whole number of minutes, at
least 1m. Camunda defaults to 20m.`,anchor:`#secretcachespec`},"spec.secrets.store":{description:`Store is the one store that the cluster reads secrets from.`,anchor:`#secretsspec`},"spec.secrets.store.aws":{description:`AWS reads secrets from AWS Secrets Manager.`,anchor:`#secretstorespec`},"spec.secrets.store.aws.batch":{description:`Batch reads several secrets in one call to AWS. The IAM role then
also needs the action secretsmanager:BatchGetSecretValue.`,anchor:`#awssecretstorespec`},"spec.secrets.store.aws.batch.enabled":{description:`Enabled turns the batch reads on. Camunda defaults to false.`,anchor:`#secretstorebatchspec`},"spec.secrets.store.aws.batch.size":{description:`Size is the largest number of secrets in one batch read. Camunda
defaults to 20.`,anchor:`#secretstorebatchspec`},"spec.secrets.store.aws.containerSecretId":{description:`ContainerSecretID names one AWS secret whose value is a flat JSON
object. Each key of the object is one secret. PathPrefix applies to
this ID too. It cannot be set together with batch.enabled.`,anchor:`#awssecretstorespec`},"spec.secrets.store.aws.pathPrefix":{description:`PathPrefix is put in front of each secret name to form the AWS secret
ID, with no separator added. For example, the prefix camunda/ and the
secret db-password read the AWS secret camunda/db-password.`,anchor:`#awssecretstorespec`},"spec.secrets.store.aws.region":{description:`Region is the AWS region of the secrets. When it is not set, Camunda
takes the region from the AWS_REGION variable of the pod or from the
instance metadata of the node.`,anchor:`#awssecretstorespec`},"spec.secrets.store.file":{description:`File reads secrets from Kubernetes Secrets in the namespace of the
cluster.`,anchor:`#secretstorespec`},"spec.secrets.store.file.secretRefs":{description:`SecretRefs names the Secrets, in the namespace of the cluster, that
hold the secrets. Each key of a Secret is one secret: the key is the
name of the secret, and the value is its value. Camunda resolves only
a name of letters, digits, _ and -, so a key such as api.key does not
resolve. A missing Secret sets Ready to False with reason
MissingSecret. A key that two listed Secrets hold sets Ready to False
with reason InvalidReference. A changed value takes effect without a
restart of the pods. It arrives after the kubelet updates the files of
the pod and after the cache ttl.`,anchor:`#filesecretstorespec`},"spec.secrets.store.file.secretRefs.name":{description:`Name is the name of the Secret.`,anchor:`#localsecretref`},"spec.secrets.store.gcp":{description:`GCP reads secrets from GCP Secret Manager.`,anchor:`#secretstorespec`},"spec.secrets.store.gcp.containerSecretId":{description:`ContainerSecretID names one GCP secret whose value is a flat JSON
object. Each key of the object is one secret. PathPrefix applies to
this ID too, and the two together are at most 255 characters.`,anchor:`#gcpsecretstorespec`},"spec.secrets.store.gcp.endpoint":{description:`Endpoint replaces the global Secret Manager endpoint, for example
with a regional endpoint such as
secretmanager.europe-west1.rep.googleapis.com:443.`,anchor:`#gcpsecretstorespec`},"spec.secrets.store.gcp.pathPrefix":{description:`PathPrefix is put in front of each secret name to form the GCP secret
ID, with no separator added. GCP secret IDs allow letters, digits, _
and - only, so use a prefix such as camunda-.`,anchor:`#gcpsecretstorespec`},"spec.secrets.store.gcp.projectId":{description:`ProjectID is the GCP project that holds the secrets. When it is not
set, Camunda takes the default project of the application default
credentials, for example from the GKE metadata server. Without one,
the pods fail to start.`,anchor:`#gcpsecretstorespec`},"spec.serviceAccount":{description:`ServiceAccount configures the ServiceAccount of every workload except
the connectors, which connectors.serviceAccount configures. The
workloads get access to the buckets of backupStorageRef and
documentStorageRef through this identity. When the operator creates
the account, it adds the identity annotation of each bucket that names
one. When the annotations carry azure.workload.identity/client-id, the
pods of these workloads, the backup Jobs included, get the label
azure.workload.identity/use: "true". When name is unset, the account
is <name>-camunda. The pods need no account while neither the cluster
nor its preset sets this block and no referenced bucket uses workload
identity. The operator then deletes the account only when the cluster
owns it, because the operator created it or took it over. An account
of that name that you created stays.`,anchor:`#camundaclusterspec`},"spec.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.storage":{description:`Storage names the storage contract of this cluster: a DatabaseConfig
or a SearchConfig, in the namespace of this cluster. Required on a
CamundaCluster, forbidden in a preset. One backend serves one
CamundaCluster. Two contracts that name one address are one backend. If
another cluster already holds the backend, the operator suspends this
cluster with Ready reason StorageAlreadyAttached. The suspension stays
until the other cluster moves to another backend or is deleted.`,anchor:`#camundaclusterspec`},"spec.storage.database":{description:`Database names a DatabaseConfig in the namespace of the cluster. The
cluster stores its secondary data in that relational database.`,anchor:`#clusterstorage`},"spec.storage.search":{description:`Search names a SearchConfig in the namespace of the cluster. The
cluster stores its secondary data in that search engine.`,anchor:`#clusterstorage`},"spec.suspend":{description:`Suspend scales every workload to zero and keeps the data. Defaults to
false. An annotation with the prefix suspension-hold.camunda.io/ on the
CamundaCluster also suspends it, whatever this field says.`,anchor:`#camundaclusterspec`},"spec.tasklist":{description:`Tasklist configures the Tasklist web application.`,anchor:`#camundaclusterspec`},"spec.tasklist.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#webappspec`},"spec.tasklist.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#webappspec`},"spec.tasklist.mode":{description:`Mode selects a Deployment of the unified binary that serves only this
application (Standalone) or the nearest standalone host up the chain
(Embedded). Defaults to Embedded. The workload fields have an effect
only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
Embedded mode, they apply to the host process.`,anchor:`#webappspec`},"spec.tasklist.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#webappspec`},"spec.tasklist.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#webappspec`},"spec.tasklist.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.tasklist.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.tasklist.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#webappspec`},"spec.tasklist.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#webappspec`},"spec.tasklist.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#webappspec`},"spec.tasklist.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#webappspec`},"spec.tasklist.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.tasklist.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.tasklist.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.tasklist.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.tasklist.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.version":{description:`Version is the Camunda version to deploy, as a full semantic version.
Required unless the resolved release provides it. Forbidden in a
preset. The operator refuses a version whose minor it does not support,
with Ready reason UnsupportedVersion, also when the version comes from
the release. The operator also refuses a version below the
version that the brokers run, with Ready reason VersionDowngradeRefused.
The annotation camunda.io/allow-version-downgrade on the CamundaCluster,
set to that version, permits it.
The operator also refuses a version more than one minor above the
version that the brokers run, in the same major, with Ready reason
VersionSkipRefused. No annotation permits that move.`,anchor:`#camundaclusterspec`},"spec.zeebe":{description:`Zeebe configures the brokers.`,anchor:`#camundaclusterspec`},"spec.zeebe.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#zeebespec`},"spec.zeebe.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#zeebespec`},"spec.zeebe.partitions":{description:`Partitions is the number of partitions. Defaults to 1. Once set, it can
neither be decreased nor removed.`,anchor:`#zeebespec`},"spec.zeebe.persistentVolumeClaimRetentionPolicy":{description:`PersistentVolumeClaimRetentionPolicy says what happens to the broker
volumes when the CamundaCluster is deleted. A scale-down and a
suspension always keep them.`,anchor:`#zeebespec`},"spec.zeebe.persistentVolumeClaimRetentionPolicy.whenDeleted":{description:`WhenDeleted is what happens to the data volumes when the resource is
deleted. Defaults to Delete. Delete removes them with the resource.
Retain keeps them, and a later resource with the same name attaches
them again.`,anchor:`#persistentvolumeclaimretentionpolicy`},"spec.zeebe.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#zeebespec`},"spec.zeebe.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#zeebespec`},"spec.zeebe.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.zeebe.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.zeebe.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#zeebespec`},"spec.zeebe.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#zeebespec`},"spec.zeebe.replicationFactor":{description:`ReplicationFactor is the number of brokers that hold a copy of each
partition. Defaults to 1. It must not exceed replicas.`,anchor:`#zeebespec`},"spec.zeebe.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#zeebespec`},"spec.zeebe.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#zeebespec`},"spec.zeebe.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.zeebe.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.zeebe.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.zeebe.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.zeebe.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.zeebe.storageClassName":{description:`StorageClassName is the StorageClass of the broker volumes. Defaults to
the default StorageClass of the Kubernetes cluster. The class cannot
change after the broker StatefulSet exists. The API server refuses a
change of a value that the CamundaCluster sets itself. A preset can
change the class, and a cluster that got its class from a preset can
set another one. A cluster whose broker StatefulSet exists, also a
suspended one, then keeps its class and records a
StorageClassChangeIgnored event. A cluster without a broker StatefulSet
takes the new class. Volumes that whenDeleted Retain kept from a
deleted cluster of the same name keep their class.`,anchor:`#zeebespec`},"spec.zeebe.storageSize":{description:`StorageSize is the size of the data volume of each broker. Defaults to
10Gi. It can only grow. The API server refuses a change of this field
in a CamundaCluster to a smaller value. A smaller value is accepted when
the field was not set before, or when a preset lowers the size. A
cluster whose volumes are already larger then keeps that size and
records a StorageShrinkIgnored event.
When the size grows, the operator expands the existing claims in place.
The storage class must support volume expansion.`,anchor:`#zeebespec`},status:{description:`status defines the observed state of CamundaCluster`,anchor:`#camundacluster`},"status.adminPassword":{description:`AdminPassword is the state of the admin credential of a basic-auth
cluster. It is unset under OIDC.`,anchor:`#camundaclusterstatus`},"status.adminPassword.rotation":{description:`Rotation is the last admin password rotation that the operator
applied. It is the value of spec.auth.basic.passwordRotation, after the
preset merge, that produced the password in the admin Secret. A
rotation is in progress while that value is not empty and differs from
this one. A cleared value does not stop a rotation that has started.
That rotation completes, and this field then records the value that
started it. A cluster that gets the value from its preset shows none in
its own spec.`,anchor:`#adminpasswordstatus`},"status.conditions":{description:`Conditions represent the current state. Ready holds the reason of a
failed pre-check, or it follows the conditions of the components that
the cluster needs. The per-process conditions (ZeebeReady, GatewayReady,
OperateReady, TasklistReady, AdminReady, ConnectorsReady) and
DisruptionBudgetsReady also appear here.`,anchor:`#camundaclusterstatus`},"status.connectorsServiceAccountName":{description:`ConnectorsServiceAccountName is the ServiceAccount that the connectors
pods run under. It is empty when neither the cluster nor its preset
sets connectors.serviceAccount, and when connectors are not enabled.`,anchor:`#camundaclusterstatus`},"status.connectorsVersion":{description:`ConnectorsVersion is the version of the connectors that the operator
deployed last, for example 8.9.7. It is empty when connectors are not
enabled, and before the first deployment. A failed check or a refused
change keeps the value, so it tells the version that runs and not the
one that spec.connectors.version asks for.`,anchor:`#camundaclusterstatus`},"status.endpoints":{description:`Endpoints lists the routes of this cluster, sorted by name: each path
on the external URL, with the Service and the port that serve it. An
access extension reads it and does not derive a Service from the mode
fields. The longest matching path prefix wins, and default takes every
path that no other entry names. The entries stay while the cluster is
suspended, because the Services stay.`,anchor:`#camundaclusterstatus`},"status.endpoints.name":{description:`Name identifies the route, for example operate or grpc.`,anchor:`#endpoint`},"status.endpoints.pathPrefix":{description:`PathPrefix is the path that the route matches. It is empty for gRPC.`,anchor:`#endpoint`},"status.endpoints.port":{description:`Port is the port of the Service.`,anchor:`#endpoint`},"status.endpoints.protocol":{description:`Protocol is HTTP or GRPC.`,anchor:`#endpoint`},"status.endpoints.service":{description:`Service is the name of a Service in the namespace of the resource.`,anchor:`#endpoint`},"status.gateway":{description:`Gateway is the published address of the client APIs of this cluster.
Extensions read it and do not derive the Service name and the ports
themselves. It is unset while the cluster is suspended, so a consumer
does not use an old endpoint.`,anchor:`#camundaclusterstatus`},"status.gateway.grpcEndpoint":{description:`GRPCEndpoint is the host and the port of the gRPC API, for example
my-cluster-gateway.my-cluster-ns.svc:26500.`,anchor:`#gatewaybinding`},"status.gateway.restEndpoint":{description:`RESTEndpoint is the base URL of the orchestration cluster REST API, for
example http://my-cluster-gateway.my-cluster-ns.svc:8080.`,anchor:`#gatewaybinding`},"status.management":{description:`Management is the published address of the management API of this
cluster. Extensions read it and do not derive the Service name, the
port, and the authentication themselves. It is unset while the cluster
is suspended, so a consumer does not use an old endpoint.`,anchor:`#camundaclusterstatus`},"status.management.auth":{description:`Auth is how a consumer authenticates against the endpoint.`,anchor:`#managementbinding`},"status.management.auth.credentialsSecretRef":{description:`CredentialsSecretRef names the username and password of the management
port. It is set only when Method is basic.`,anchor:`#managementauth`},"status.management.auth.credentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"status.management.auth.credentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"status.management.auth.credentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"status.management.auth.method":{description:`Method is the authentication method of the management port. Camunda
8.9 serves the actuator endpoints without authentication, so the
operator publishes none. The value basic is for a user who adds a
Spring Security configuration to the port, and for a later Camunda
version that secures it.`,anchor:`#managementauth`},"status.management.backupRepository":{description:`BackupRepository is the snapshot repository that the components write
backups to. It is set only on a cluster with Elasticsearch storage and a
backupStorageRef. It comes from the SearchConfig.`,anchor:`#managementbinding`},"status.management.endpoint":{description:`Endpoint is the base URL of the management API, for example
http://my-cluster-zeebe.my-namespace.svc:9600.`,anchor:`#managementbinding`},"status.management.partitions":{description:`Partitions is the partition count of the cluster. A restore must match
it, so a backup records it.`,anchor:`#managementbinding`},"status.management.version":{description:`Version is the Camunda version of the cluster, for example 8.9.9. A
consumer selects its endpoint set from the minor version.`,anchor:`#managementbinding`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#camundaclusterstatus`},"status.serviceAccountName":{description:`ServiceAccountName is the ServiceAccount that the pods of this cluster
run under, except the connectors. It is empty when they run under the
default account of the namespace. An extension that runs a pod for
this cluster reads it and does not derive the name itself.`,anchor:`#camundaclusterstatus`},"status.volumes":{description:`Volumes lists the bound broker PersistentVolumeClaims and the capacity
that each one reports, sorted by name.`,anchor:`#camundaclusterstatus`},"status.volumes.capacity":{description:`Capacity is the storage capacity that the bound claim reports.`,anchor:`#volumestatus`},"status.volumes.name":{description:`Name is the name of the PersistentVolumeClaim.`,anchor:`#volumestatus`}},CamundaClusterPreset:{spec:{description:`spec defines the desired state of CamundaClusterPreset`,anchor:`#camundaclusterpreset`},"spec.cluster":{description:`Cluster is the configuration baseline that the clusters that reference
the preset get. It uses the CamundaCluster spec type. A preset must not
set the references of one cluster: platformConfigRef, presetRef,
releaseRef, storage, backupStorageRef, and documentStorageRef. It
must also not set externalUrl, serviceAccount, secrets,
connectors.serviceAccount.name, monitoring, suspend, or pause.
It must also not set the fields that belong to a CamundaRelease:
version and connectors.version. An explicit zero value, such as an
empty presetRef or suspend: false, counts as unset. Templated YAML
often renders unset fields in this way. The CamundaCluster doc gives
the details of each field. The CamundaClusterPreset doc gives the merge
rules.`,anchor:`#camundaclusterpresetspec`},"spec.cluster.admin":{description:`Admin configures the Admin web application (Orchestration Cluster
Identity before Camunda 8.9). Its Spring profile is admin.`,anchor:`#camundaclusterspec`},"spec.cluster.admin.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#webappspec`},"spec.cluster.admin.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#webappspec`},"spec.cluster.admin.mode":{description:`Mode selects a Deployment of the unified binary that serves only this
application (Standalone) or the nearest standalone host up the chain
(Embedded). Defaults to Embedded. The workload fields have an effect
only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
Embedded mode, they apply to the host process.`,anchor:`#webappspec`},"spec.cluster.admin.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#webappspec`},"spec.cluster.admin.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#webappspec`},"spec.cluster.admin.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.admin.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.admin.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#webappspec`},"spec.cluster.admin.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#webappspec`},"spec.cluster.admin.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#webappspec`},"spec.cluster.admin.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#webappspec`},"spec.cluster.admin.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.admin.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.admin.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.admin.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.admin.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.auth":{description:`Auth holds the credentials of this cluster and the identities that get
its admin role. Under OIDC, it holds the client credentials and the
administrators. Under basic authentication, it holds the admin
credential that the operator owns.`,anchor:`#camundaclusterspec`},"spec.cluster.auth.admin":{description:`Admin holds the identities that get the admin role of this cluster. It
applies under OIDC only. Basic authentication seeds its own
administrator and ignores this block.`,anchor:`#clusterauthspec`},"spec.cluster.auth.admin.clients":{description:`Clients are the values of the client id claim that get the admin role.
A client entry matches only when the platform config sets
auth.oidc.clientIdClaim.`,anchor:`#clusteradminspec`},"spec.cluster.auth.admin.mappingRules":{description:`MappingRules give the admin role to every token that holds a claim with
a given value.`,anchor:`#clusteradminspec`},"spec.cluster.auth.admin.mappingRules.claimName":{description:`ClaimName is the name of a claim, or a JSONPath expression that points
at a claim.`,anchor:`#adminmappingrule`},"spec.cluster.auth.admin.mappingRules.claimValue":{description:`ClaimValue is the value that the claim must hold for the rule to match.`,anchor:`#adminmappingrule`},"spec.cluster.auth.admin.mappingRules.id":{description:`ID names the rule inside the cluster. The Admin web application lists it
under Mapping Rules.`,anchor:`#adminmappingrule`},"spec.cluster.auth.admin.users":{description:`Users are the values of the username claim that get the admin role.`,anchor:`#clusteradminspec`},"spec.cluster.auth.audience":{description:`Audience is the audience that access tokens must carry. Defaults to
the client ID that the cluster uses.`,anchor:`#clusterauthspec`},"spec.cluster.auth.basic":{description:`Basic configures the admin credential that the operator owns. It
applies under basic authentication only. OIDC ignores this block, like
basic authentication ignores admin.`,anchor:`#clusterauthspec`},"spec.cluster.auth.basic.adminEmail":{description:`AdminEmail is the email address of the admin user that the operator
seeds. The orchestration cluster stores it on that user, and the Admin
web application shows it. Set the address of the person or the team
that owns the cluster.

When empty, the operator uses admin@example.com. RFC 2606 reserves this
domain for documentation, so the default is not the address of a real
person.

The operator applies a changed value to the running cluster. The
cluster validates the address and refuses a domain without a dot. When
the cluster refuses an address, AdminSecretReady shows its answer.`,anchor:`#basicauthspec`},"spec.cluster.auth.basic.passwordRotation":{description:`PasswordRotation requests one rotation of the admin password. Set it
to a value that differs from the applied one, for example a date. The
operator generates a new password and sets it on the admin user of the
running cluster. Then it publishes the password in the admin Secret.
The connectors Deployment restarts with the new password. An empty
value never rotates. A suspended cluster rotates after it resumes.

status.adminPassword.rotation shows the applied value. A preset can set
this field. Then every cluster that references the preset rotates, and
each of these clusters reports its own status.`,anchor:`#basicauthspec`},"spec.cluster.auth.clientId":{description:`ClientID is the OIDC client ID of this cluster. A client ID replaces
the whole client: the audience and the client secret then come from
this block only. Requires clientSecretRef.`,anchor:`#clusterauthspec`},"spec.cluster.auth.clientSecretRef":{description:`ClientSecretRef names the Secret that holds the OIDC client secret of
this cluster. Required when clientId is set.`,anchor:`#clusterauthspec`},"spec.cluster.auth.clientSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.cluster.auth.clientSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.cluster.backup":{description:`Backup configures the backups of this cluster. It sets the schedule and
the retention of the primary-storage backups that Zeebe takes, and the
pod of the database dump Job. A preset can set this block, but not
backupStorageRef. The block applies only to a cluster with relational
secondary storage. Only such a cluster has continuous and scheduled
primary-storage backups and the dump Job.`,anchor:`#camundaclusterspec`},"spec.cluster.backup.dump":{description:`Dump configures the Job that writes the logical database to the backup
bucket. A LogicalBackupRDBMS can replace this block as a whole.`,anchor:`#clusterbackupspec`},"spec.cluster.backup.dump.activeDeadlineSeconds":{description:`ActiveDeadlineSeconds is the number of seconds that the dump Job can
run before it fails, counted from its start. When the dump block that
applies does not set it, the Job gets 86400 (24 hours). In the block of
the cluster, an unset value takes the value of the preset. The
spec.dump of a LogicalBackupRDBMS replaces the block of the cluster, so
an unset value there gives 86400, not the value of the cluster. An unset
value in the spec.pod of a DatabaseBackup or a DatabaseRestore also
gives 86400.

The default is large, so that a very large dump can complete. The Job
always has a deadline. A pod that cannot start uses no retry, so
without a deadline a broken Job stays active for the life of the
backup. A lower value fails a stuck dump sooner. A higher value gives a
long dump the time that it needs.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.extraEnv":{description:`ExtraEnv are extra environment variables of the dump pod.

In the spec.dump of a LogicalBackupRDBMS, every name that starts with
PG or UPLOAD_ is reserved, and the API server refuses it. A PG* name is
connection policy, because libpq reads PGHOSTADDR, PGSERVICE,
PGOPTIONS, and more. UPLOAD_* is the upload contract. The variables of
a backup reach only the dump container, never the upload container.
Cloud SDKs read endpoint, proxy, and configuration variables from the
environment, and the author of a backup must not change where the dump
goes.

In the spec.backup.dump of the cluster, no name is reserved, and the
variables reach every container. The cluster owner sets the connection
policy, PGSSLMODE included. The same holds for the spec.pod of a
DatabaseBackup and of a DatabaseRestore.

Unlike the extraEnv of a workload, this list is atomic. One field
manager owns the whole list, because no extension adds entries to a
dump pod.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources of the dump pod. In the
spec.dump of a LogicalBackupRDBMS, every source needs a prefix that
cannot make a PG* or UPLOAD_* name. The writer of the referenced object
chooses its keys. As with ExtraEnv, the sources of a
backup reach only the dump container. The block of the cluster and the
spec.pod of a DatabaseBackup or a DatabaseRestore need no prefix, and
their sources reach every container.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.podAnnotations":{description:`PodAnnotations are extra annotations of the dump pod. A service mesh
sidecar keeps running after the dump finishes, and the Job does not
complete. Set the injection annotation of the mesh to false here.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.podLabels":{description:`PodLabels are extra labels of the dump pod.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.postgresImage":{description:`PostgresImage is the full image reference of the dump container. It
replaces the default postgres:<major> of the upstream registry. Set it
in an air-gapped installation, where the default image is not
available.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.resources":{description:`Resources are the CPU and memory of the dump pod.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.scheduling":{description:`Scheduling holds the scheduling constraints of the dump pod. When set,
it replaces the block of a preset, with no merge.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scratchVolume":{description:`ScratchVolume is where the pod writes the dump before the upload. When
set, it replaces the block of a preset, with no merge. The dump pod
runs with fsGroup 999, the postgres group. Thus pg_dump can write to a
volume that a storage class gives with the root owner.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.scratchVolume.sizeLimit":{description:`SizeLimit is the size of the emptyDir that holds the dump. Set it to
the size the dump needs, with room to spare.`,anchor:`#scratchvolumespec`},"spec.cluster.backup.dump.scratchVolume.storageClassName":{description:`StorageClassName makes the scratch volume a PersistentVolumeClaim of
this class, not an emptyDir. Use it when the dump is larger than the
ephemeral storage of a node.`,anchor:`#scratchvolumespec`},"spec.cluster.backup.primaryStorage":{description:`PrimaryStorage configures the backups that Zeebe takes of its own
primary storage. A point-in-time restore uses them.`,anchor:`#clusterbackupspec`},"spec.cluster.backup.primaryStorage.checkpointInterval":{description:`CheckpointInterval is the interval at which Zeebe writes marker
checkpoints into the log stream, as an ISO 8601 duration of days and
time (P2DT3H, PT15M). Camunda parses no week, month, or year units.
It is the granularity of a point-in-time restore. Defaults to PT15M.`,anchor:`#primarystoragebackupspec`},"spec.cluster.backup.primaryStorage.continuous":{description:`Continuous keeps every log segment until it is backed up, so that a
restore finds a range without gaps. Defaults to true on a relational
cluster with a backupStorageRef. A preset can turn it on for many
clusters, and one cluster can still turn it off.`,anchor:`#primarystoragebackupspec`},"spec.cluster.backup.primaryStorage.retention":{description:`Retention bounds how long Zeebe keeps its primary-storage backups.`,anchor:`#primarystoragebackupspec`},"spec.cluster.backup.primaryStorage.retention.cleanupSchedule":{description:`CleanupSchedule is the interval at which Zeebe looks for backups
outside the window: an ISO 8601 duration, a CRON expression, or
"none". Defaults to PT1H.`,anchor:`#primarystorageretentionspec`},"spec.cluster.backup.primaryStorage.retention.window":{description:`Window is how far back the backups stay available for a restore, as an
ISO 8601 duration of days and time (P7D, PT12H). Camunda parses no
week, month, or year units. Defaults to P7D. It limits the restore
window, so set it at least as long as the recovery point that the
cluster needs. A BackupSchedule can keep database dumps for longer than
this window. A restore of such an old dump is not possible.`,anchor:`#primarystorageretentionspec`},"spec.cluster.backup.primaryStorage.schedule":{description:`Schedule is the interval at which Zeebe takes a primary-storage
backup: an ISO 8601 duration, a CRON expression, or "none". Defaults
to PT1H. Always use a schedule with continuous. Otherwise the log grows
without limit.`,anchor:`#primarystoragebackupspec`},"spec.cluster.backupStorageRef":{description:`BackupStorageRef names an ObjectStorageConfig, in the namespace of
this cluster, for backups.`,anchor:`#camundaclusterspec`},"spec.cluster.connectors":{description:`Connectors configures the connectors runtime.`,anchor:`#camundaclusterspec`},"spec.cluster.connectors.enabled":{description:`Enabled runs the connectors runtime when true. Defaults to false.`,anchor:`#connectorsspec`},"spec.cluster.connectors.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#connectorsspec`},"spec.cluster.connectors.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#connectorsspec`},"spec.cluster.connectors.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#connectorsspec`},"spec.cluster.connectors.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#connectorsspec`},"spec.cluster.connectors.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.connectors.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.connectors.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#connectorsspec`},"spec.cluster.connectors.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#connectorsspec`},"spec.cluster.connectors.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#connectorsspec`},"spec.cluster.connectors.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#connectorsspec`},"spec.cluster.connectors.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.connectors.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.connectors.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.connectors.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.connectors.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.connectors.serviceAccount":{description:`ServiceAccount configures the ServiceAccount of the connectors pods.
When unset, they run under the default ServiceAccount of the namespace.
When set, they run under <name>-connectors, or under name. Only
the annotations of this block go on the account, never the identities
of the buckets. When they carry azure.workload.identity/client-id, the
connectors pods get the label azure.workload.identity/use: "true". The
connectors never run under the cluster ServiceAccount: name must differ
from it, and a spec.serviceAccount.name of default needs this block, or
Ready reports InvalidReference. The name default needs create false. A
preset can set this block, except name.`,anchor:`#connectorsspec`},"spec.cluster.connectors.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.cluster.connectors.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.cluster.connectors.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.cluster.connectors.version":{description:`Version is the version of the connectors bundle image, as a full
semantic version. Use the same minor as the cluster, such as 8.9.x for
a cluster on 8.9. The patch does not follow the cluster patch. Required
when connectors are enabled, unless the resolved release provides it.
Forbidden in a preset.`,anchor:`#connectorsspec`},"spec.cluster.documentStorageRef":{description:`DocumentStorageRef names an ObjectStorageConfig, in the namespace of
this cluster, for document storage.`,anchor:`#camundaclusterspec`},"spec.cluster.externalUrl":{description:`ExternalURL is the external base URL of the cluster. The operator uses
it for OIDC redirect URLs and web application links. It creates no
Ingress.`,anchor:`#camundaclusterspec`},"spec.cluster.extraEnv":{description:`ExtraEnv are extra environment variables of every workload. A
per-component entry wins over an entry here with the same name.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

A CamundaManagementCluster that runs Console and serves this cluster
owns the four CAMUNDA_CONSOLE_PING_ entries. It replaces what you set
under these names. If your entry under one of these names has
valueFrom, the management cluster removes it. One entry cannot hold a
value and a reference together.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#camundaclusterspec`},"spec.cluster.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of
every workload.`,anchor:`#camundaclusterspec`},"spec.cluster.gateway":{description:`Gateway configures the gateway.`,anchor:`#camundaclusterspec`},"spec.cluster.gateway.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#gatewayspec`},"spec.cluster.gateway.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#gatewayspec`},"spec.cluster.gateway.mode":{description:`Mode selects a Deployment of the unified binary (Standalone) or the
embedded gateway of the brokers (Embedded). Defaults to Standalone.
The workload fields have an effect only in Standalone mode. The
exception is extraEnv and extraEnvFrom: in Embedded mode, they apply to
the brokers.`,anchor:`#gatewayspec`},"spec.cluster.gateway.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#gatewayspec`},"spec.cluster.gateway.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#gatewayspec`},"spec.cluster.gateway.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.gateway.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.gateway.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#gatewayspec`},"spec.cluster.gateway.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#gatewayspec`},"spec.cluster.gateway.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#gatewayspec`},"spec.cluster.gateway.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#gatewayspec`},"spec.cluster.gateway.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.gateway.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.gateway.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.gateway.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.gateway.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.indexReplicas":{description:`IndexReplicas is the replica count of each index that the cluster
creates in an Elasticsearch secondary storage. When it is not set, the
nodeCount of the storage contract gives the count: 0 on one node, 1 on
two or more nodes. Without a nodeCount, Camunda keeps its own default.
When indexReplicas is not set and the extraEnv of a process sets a
legacy replica key, that process keeps the value of the key.

The cluster applies the count to its existing indices when it starts.
If the nodes cannot place the count, the operator keeps it and records
an IndexReplicasExceedNodes Warning event on the CamundaCluster. A
relational secondary
storage ignores this field.`,anchor:`#camundaclusterspec`},"spec.cluster.monitoring":{description:`Monitoring configures the monitoring integrations.`,anchor:`#camundaclusterspec`},"spec.cluster.monitoring.serviceMonitor":{description:`ServiceMonitor configures the Prometheus ServiceMonitors. When enabled,
the operator creates one ServiceMonitor for each process, with the name
of the workload. It scrapes /actuator/prometheus on the management port
9600 of a unified process, and on the HTTP port 8080 of connectors.`,anchor:`#clustermonitoringspec`},"spec.cluster.monitoring.serviceMonitor.annotations":{description:`Annotations are extra annotations applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.cluster.monitoring.serviceMonitor.enabled":{description:`Enabled creates the ServiceMonitors (and, for a SearchServer of the
class eck, the exporter) when true. Defaults to false.`,anchor:`#servicemonitorspec`},"spec.cluster.monitoring.serviceMonitor.labels":{description:`Labels are extra labels applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.cluster.operate":{description:`Operate configures the Operate web application.`,anchor:`#camundaclusterspec`},"spec.cluster.operate.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#webappspec`},"spec.cluster.operate.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#webappspec`},"spec.cluster.operate.mode":{description:`Mode selects a Deployment of the unified binary that serves only this
application (Standalone) or the nearest standalone host up the chain
(Embedded). Defaults to Embedded. The workload fields have an effect
only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
Embedded mode, they apply to the host process.`,anchor:`#webappspec`},"spec.cluster.operate.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#webappspec`},"spec.cluster.operate.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#webappspec`},"spec.cluster.operate.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.operate.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.operate.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#webappspec`},"spec.cluster.operate.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#webappspec`},"spec.cluster.operate.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#webappspec`},"spec.cluster.operate.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#webappspec`},"spec.cluster.operate.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.operate.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.operate.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.operate.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.operate.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.pause":{description:`Pause stops the reconciliation of this cluster: the operator changes no
workload and writes no status. It records a Paused event instead. Other
resources that use the cluster, such as a BackupSchedule or a restore,
still act on it. When you delete a paused cluster, the operator still
releases its storage backends. Defaults to false.`,anchor:`#camundaclusterspec`},"spec.cluster.platformConfigRef":{description:`PlatformConfigRef names the cluster-scoped CamundaPlatformConfig that
provides auth, license, and image repositories. Required on a
CamundaCluster, forbidden in a preset.`,anchor:`#camundaclusterspec`},"spec.cluster.podAnnotations":{description:`PodAnnotations are extra annotations of every workload pod. The keys
camunda.io/config-hash and camunda.io/service-account-hash belong to the
operator. A value for them here, or in the podAnnotations of a process,
does not reach the pods.`,anchor:`#camundaclusterspec`},"spec.cluster.podLabels":{description:`PodLabels are extra labels of every workload pod.`,anchor:`#camundaclusterspec`},"spec.cluster.presetRef":{description:`PresetRef names a cluster-scoped CamundaClusterPreset used as the
configuration baseline. The preset doc lists the merge rules.`,anchor:`#camundaclusterspec`},"spec.cluster.releaseRef":{description:`ReleaseRef names a cluster-scoped CamundaRelease that provides the
versions, the pinned images, and the environment of a version. It
merges over the preset and under this spec. Forbidden in a preset.`,anchor:`#camundaclusterspec`},"spec.cluster.scheduling":{description:`Scheduling holds the scheduling constraints of every workload that does
not set its own. When set, it replaces the scheduling block of a preset,
with no merge.`,anchor:`#camundaclusterspec`},"spec.cluster.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.secrets":{description:`Secrets configures the store that the cluster resolves process secrets
from: Kubernetes Secrets, AWS Secrets Manager, or GCP Secret Manager.
Every workload except the connectors reads the store. The AWS and GCP
stores authenticate through the workload identity of serviceAccount.
Needs Camunda 8.10 or later: on an older version, Ready is False with
reason UnsupportedVersion. Forbidden in a preset.`,anchor:`#camundaclusterspec`},"spec.cluster.secrets.cache":{description:`Cache configures the cache of resolved secrets. When it is not set,
Camunda keeps its defaults: a ttl of 20m and a maxSize of 1000.`,anchor:`#secretsspec`},"spec.cluster.secrets.cache.maxSize":{description:`MaxSize is the largest number of secrets in the cache. Camunda
defaults to 1000.`,anchor:`#secretcachespec`},"spec.cluster.secrets.cache.ttl":{description:`TTL is how long the cluster serves a resolved secret from the cache
before it reads the store again. It is a whole number of minutes, at
least 1m. Camunda defaults to 20m.`,anchor:`#secretcachespec`},"spec.cluster.secrets.store":{description:`Store is the one store that the cluster reads secrets from.`,anchor:`#secretsspec`},"spec.cluster.secrets.store.aws":{description:`AWS reads secrets from AWS Secrets Manager.`,anchor:`#secretstorespec`},"spec.cluster.secrets.store.aws.batch":{description:`Batch reads several secrets in one call to AWS. The IAM role then
also needs the action secretsmanager:BatchGetSecretValue.`,anchor:`#awssecretstorespec`},"spec.cluster.secrets.store.aws.batch.enabled":{description:`Enabled turns the batch reads on. Camunda defaults to false.`,anchor:`#secretstorebatchspec`},"spec.cluster.secrets.store.aws.batch.size":{description:`Size is the largest number of secrets in one batch read. Camunda
defaults to 20.`,anchor:`#secretstorebatchspec`},"spec.cluster.secrets.store.aws.containerSecretId":{description:`ContainerSecretID names one AWS secret whose value is a flat JSON
object. Each key of the object is one secret. PathPrefix applies to
this ID too. It cannot be set together with batch.enabled.`,anchor:`#awssecretstorespec`},"spec.cluster.secrets.store.aws.pathPrefix":{description:`PathPrefix is put in front of each secret name to form the AWS secret
ID, with no separator added. For example, the prefix camunda/ and the
secret db-password read the AWS secret camunda/db-password.`,anchor:`#awssecretstorespec`},"spec.cluster.secrets.store.aws.region":{description:`Region is the AWS region of the secrets. When it is not set, Camunda
takes the region from the AWS_REGION variable of the pod or from the
instance metadata of the node.`,anchor:`#awssecretstorespec`},"spec.cluster.secrets.store.file":{description:`File reads secrets from Kubernetes Secrets in the namespace of the
cluster.`,anchor:`#secretstorespec`},"spec.cluster.secrets.store.file.secretRefs":{description:`SecretRefs names the Secrets, in the namespace of the cluster, that
hold the secrets. Each key of a Secret is one secret: the key is the
name of the secret, and the value is its value. Camunda resolves only
a name of letters, digits, _ and -, so a key such as api.key does not
resolve. A missing Secret sets Ready to False with reason
MissingSecret. A key that two listed Secrets hold sets Ready to False
with reason InvalidReference. A changed value takes effect without a
restart of the pods. It arrives after the kubelet updates the files of
the pod and after the cache ttl.`,anchor:`#filesecretstorespec`},"spec.cluster.secrets.store.file.secretRefs.name":{description:`Name is the name of the Secret.`,anchor:`#localsecretref`},"spec.cluster.secrets.store.gcp":{description:`GCP reads secrets from GCP Secret Manager.`,anchor:`#secretstorespec`},"spec.cluster.secrets.store.gcp.containerSecretId":{description:`ContainerSecretID names one GCP secret whose value is a flat JSON
object. Each key of the object is one secret. PathPrefix applies to
this ID too, and the two together are at most 255 characters.`,anchor:`#gcpsecretstorespec`},"spec.cluster.secrets.store.gcp.endpoint":{description:`Endpoint replaces the global Secret Manager endpoint, for example
with a regional endpoint such as
secretmanager.europe-west1.rep.googleapis.com:443.`,anchor:`#gcpsecretstorespec`},"spec.cluster.secrets.store.gcp.pathPrefix":{description:`PathPrefix is put in front of each secret name to form the GCP secret
ID, with no separator added. GCP secret IDs allow letters, digits, _
and - only, so use a prefix such as camunda-.`,anchor:`#gcpsecretstorespec`},"spec.cluster.secrets.store.gcp.projectId":{description:`ProjectID is the GCP project that holds the secrets. When it is not
set, Camunda takes the default project of the application default
credentials, for example from the GKE metadata server. Without one,
the pods fail to start.`,anchor:`#gcpsecretstorespec`},"spec.cluster.serviceAccount":{description:`ServiceAccount configures the ServiceAccount of every workload except
the connectors, which connectors.serviceAccount configures. The
workloads get access to the buckets of backupStorageRef and
documentStorageRef through this identity. When the operator creates
the account, it adds the identity annotation of each bucket that names
one. When the annotations carry azure.workload.identity/client-id, the
pods of these workloads, the backup Jobs included, get the label
azure.workload.identity/use: "true". When name is unset, the account
is <name>-camunda. The pods need no account while neither the cluster
nor its preset sets this block and no referenced bucket uses workload
identity. The operator then deletes the account only when the cluster
owns it, because the operator created it or took it over. An account
of that name that you created stays.`,anchor:`#camundaclusterspec`},"spec.cluster.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.cluster.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.cluster.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.cluster.storage":{description:`Storage names the storage contract of this cluster: a DatabaseConfig
or a SearchConfig, in the namespace of this cluster. Required on a
CamundaCluster, forbidden in a preset. One backend serves one
CamundaCluster. Two contracts that name one address are one backend. If
another cluster already holds the backend, the operator suspends this
cluster with Ready reason StorageAlreadyAttached. The suspension stays
until the other cluster moves to another backend or is deleted.`,anchor:`#camundaclusterspec`},"spec.cluster.storage.database":{description:`Database names a DatabaseConfig in the namespace of the cluster. The
cluster stores its secondary data in that relational database.`,anchor:`#clusterstorage`},"spec.cluster.storage.search":{description:`Search names a SearchConfig in the namespace of the cluster. The
cluster stores its secondary data in that search engine.`,anchor:`#clusterstorage`},"spec.cluster.suspend":{description:`Suspend scales every workload to zero and keeps the data. Defaults to
false. An annotation with the prefix suspension-hold.camunda.io/ on the
CamundaCluster also suspends it, whatever this field says.`,anchor:`#camundaclusterspec`},"spec.cluster.tasklist":{description:`Tasklist configures the Tasklist web application.`,anchor:`#camundaclusterspec`},"spec.cluster.tasklist.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#webappspec`},"spec.cluster.tasklist.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#webappspec`},"spec.cluster.tasklist.mode":{description:`Mode selects a Deployment of the unified binary that serves only this
application (Standalone) or the nearest standalone host up the chain
(Embedded). Defaults to Embedded. The workload fields have an effect
only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
Embedded mode, they apply to the host process.`,anchor:`#webappspec`},"spec.cluster.tasklist.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#webappspec`},"spec.cluster.tasklist.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#webappspec`},"spec.cluster.tasklist.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.tasklist.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.tasklist.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#webappspec`},"spec.cluster.tasklist.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#webappspec`},"spec.cluster.tasklist.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#webappspec`},"spec.cluster.tasklist.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#webappspec`},"spec.cluster.tasklist.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.tasklist.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.tasklist.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.tasklist.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.tasklist.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.version":{description:`Version is the Camunda version to deploy, as a full semantic version.
Required unless the resolved release provides it. Forbidden in a
preset. The operator refuses a version whose minor it does not support,
with Ready reason UnsupportedVersion, also when the version comes from
the release. The operator also refuses a version below the
version that the brokers run, with Ready reason VersionDowngradeRefused.
The annotation camunda.io/allow-version-downgrade on the CamundaCluster,
set to that version, permits it.
The operator also refuses a version more than one minor above the
version that the brokers run, in the same major, with Ready reason
VersionSkipRefused. No annotation permits that move.`,anchor:`#camundaclusterspec`},"spec.cluster.zeebe":{description:`Zeebe configures the brokers.`,anchor:`#camundaclusterspec`},"spec.cluster.zeebe.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#zeebespec`},"spec.cluster.zeebe.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#zeebespec`},"spec.cluster.zeebe.partitions":{description:`Partitions is the number of partitions. Defaults to 1. Once set, it can
neither be decreased nor removed.`,anchor:`#zeebespec`},"spec.cluster.zeebe.persistentVolumeClaimRetentionPolicy":{description:`PersistentVolumeClaimRetentionPolicy says what happens to the broker
volumes when the CamundaCluster is deleted. A scale-down and a
suspension always keep them.`,anchor:`#zeebespec`},"spec.cluster.zeebe.persistentVolumeClaimRetentionPolicy.whenDeleted":{description:`WhenDeleted is what happens to the data volumes when the resource is
deleted. Defaults to Delete. Delete removes them with the resource.
Retain keeps them, and a later resource with the same name attaches
them again.`,anchor:`#persistentvolumeclaimretentionpolicy`},"spec.cluster.zeebe.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#zeebespec`},"spec.cluster.zeebe.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#zeebespec`},"spec.cluster.zeebe.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.zeebe.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.zeebe.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#zeebespec`},"spec.cluster.zeebe.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#zeebespec`},"spec.cluster.zeebe.replicationFactor":{description:`ReplicationFactor is the number of brokers that hold a copy of each
partition. Defaults to 1. It must not exceed replicas.`,anchor:`#zeebespec`},"spec.cluster.zeebe.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#zeebespec`},"spec.cluster.zeebe.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#zeebespec`},"spec.cluster.zeebe.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.storageClassName":{description:`StorageClassName is the StorageClass of the broker volumes. Defaults to
the default StorageClass of the Kubernetes cluster. The class cannot
change after the broker StatefulSet exists. The API server refuses a
change of a value that the CamundaCluster sets itself. A preset can
change the class, and a cluster that got its class from a preset can
set another one. A cluster whose broker StatefulSet exists, also a
suspended one, then keeps its class and records a
StorageClassChangeIgnored event. A cluster without a broker StatefulSet
takes the new class. Volumes that whenDeleted Retain kept from a
deleted cluster of the same name keep their class.`,anchor:`#zeebespec`},"spec.cluster.zeebe.storageSize":{description:`StorageSize is the size of the data volume of each broker. Defaults to
10Gi. It can only grow. The API server refuses a change of this field
in a CamundaCluster to a smaller value. A smaller value is accepted when
the field was not set before, or when a preset lowers the size. A
cluster whose volumes are already larger then keeps that size and
records a StorageShrinkIgnored event.
When the size grows, the operator expands the existing claims in place.
The storage class must support volume expansion.`,anchor:`#zeebespec`}},CamundaManagementCluster:{spec:{description:`spec defines the desired state of CamundaManagementCluster`,anchor:`#camundamanagementcluster`},"spec.clusterSelector":{description:`ClusterSelector selects the CamundaClusters that Console and Web
Modeler, or Hub, serve, in every namespace that namespaceSelector
permits. An unset selector selects no cluster. An empty selector ({})
selects every cluster.`,anchor:`#camundamanagementclusterspec`},"spec.console":{description:`Console configures Console. While it is unset, the operator does not
deploy Console.`,anchor:`#camundamanagementclusterspec`},"spec.console.externalUrl":{description:`ExternalURL is the URL where browsers reach Console. Console serves
under the path of this URL. Every selected CamundaCluster reports to
Console through its Kubernetes Service. Thus the clusters do not need
an Ingress in front of Console.`,anchor:`#consolespec`},"spec.console.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#consolespec`},"spec.console.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#consolespec`},"spec.console.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#consolespec`},"spec.console.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#consolespec`},"spec.console.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.console.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.console.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#consolespec`},"spec.console.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#consolespec`},"spec.console.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#consolespec`},"spec.console.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#consolespec`},"spec.console.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.console.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.console.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.console.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.console.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.console.serviceAccount":{description:`ServiceAccount gives the Console pods a ServiceAccount of their own.
When unset, they run under spec.serviceAccount. When set, they run
under <name>-console, or under name, and they do not get the access
that a plugin grants to the account of spec.serviceAccount. The name
default needs create false.`,anchor:`#consolespec`},"spec.console.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.console.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.console.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.console.version":{description:`Version is the Console version, as a full semantic version. The
operator refuses a version whose minor it does not support.`,anchor:`#consolespec`},"spec.hub":{description:`Hub configures Camunda Hub, which replaces Console and Web Modeler in
Camunda 8.10. While it is unset, the operator does not deploy Hub. It
excludes console and webModeler, and it needs an identity version of
8.10 or later.`,anchor:`#camundamanagementclusterspec`},"spec.hub.databaseConfigRef":{description:`DatabaseConfigRef names the DatabaseConfig of the Hub database, in the
namespace of this resource. Hub needs its own PostgreSQL database.`,anchor:`#hubspec`},"spec.hub.externalUrl":{description:`ExternalURL is the URL where browsers reach Hub. Hub builds its login
redirects and the links in its notification emails from it.`,anchor:`#hubspec`},"spec.hub.mail":{description:`Mail configures the SMTP server that Hub sends notifications through.
Hub does not start without mail.fromAddress.`,anchor:`#hubspec`},"spec.hub.mail.credentialsSecretRef":{description:`CredentialsSecretRef names the Secret with the user and the password of
the SMTP server. Leave it unset for a server that needs no credentials.`,anchor:`#webmodelermailspec`},"spec.hub.mail.credentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.hub.mail.credentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.hub.mail.credentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.hub.mail.fromAddress":{description:`FromAddress is the address that Web Modeler or Hub sends from.`,anchor:`#webmodelermailspec`},"spec.hub.mail.fromName":{description:`FromName is the display name of the sender of Web Modeler or Hub mail.`,anchor:`#webmodelermailspec`},"spec.hub.mail.smtpHost":{description:`SMTPHost is the host name of the SMTP server.`,anchor:`#webmodelermailspec`},"spec.hub.mail.smtpPort":{description:`SMTPPort is the port of the SMTP server. Defaults to 587.`,anchor:`#webmodelermailspec`},"spec.hub.mail.tls":{description:`TLS turns STARTTLS on. Defaults to true.`,anchor:`#webmodelermailspec`},"spec.hub.restapi":{description:`Restapi configures the workload of the restapi process.`,anchor:`#hubspec`},"spec.hub.restapi.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.hub.restapi.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.hub.restapi.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.hub.restapi.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.hub.restapi.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.hub.restapi.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.hub.restapi.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.hub.restapi.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.hub.restapi.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.hub.restapi.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.hub.restapi.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.hub.restapi.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.hub.restapi.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.hub.restapi.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.hub.restapi.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.hub.serviceAccount":{description:`ServiceAccount gives the Hub pods a ServiceAccount of their own. When
unset, they run under spec.serviceAccount. When set, they run under
<name>-hub, or under name, and they do not get the access that a plugin
grants to the account of spec.serviceAccount. The name default needs
create false.`,anchor:`#hubspec`},"spec.hub.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.hub.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.hub.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.hub.version":{description:`Version is the Hub version, as a full semantic version. The operator
refuses a version below 8.10.0 and a version whose minor it does not
support.`,anchor:`#hubspec`},"spec.hub.websockets":{description:`Websockets configures the workload of the websockets process.`,anchor:`#hubspec`},"spec.hub.websockets.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.hub.websockets.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.hub.websockets.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.hub.websockets.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.hub.websockets.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.hub.websockets.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.hub.websockets.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.hub.websockets.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.hub.websockets.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.hub.websockets.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.hub.websockets.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.hub.websockets.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.hub.websockets.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.hub.websockets.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.hub.websockets.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.hub.websocketsExternalUrl":{description:`WebsocketsExternalURL is the URL where browsers reach the websockets
process. Hub sends live updates through it.`,anchor:`#hubspec`},"spec.identity":{description:`Identity configures Management Identity. Console, Web Modeler, Hub, and
Optimize authenticate through it, so the operator always deploys it.
Identity 8.10 serves Hub and refuses Console and Web Modeler. Identity
8.9 serves Console and Web Modeler and refuses Hub.`,anchor:`#camundamanagementclusterspec`},"spec.identity.admin":{description:`Admin names the first administrator of the management plane.`,anchor:`#identityspec`},"spec.identity.admin.claimName":{description:`ClaimName is the token claim that identifies the administrator, for
example oid or sub. Set it in the oidc mode. The operator records the
claim as <claimName>=<claimValue> and splits it at the first equals
sign. Thus the name cannot hold an equals sign.`,anchor:`#identityadminspec`},"spec.identity.admin.claimValue":{description:`ClaimValue is the value of the claim for the administrator.
Set it in the oidc mode.`,anchor:`#identityadminspec`},"spec.identity.admin.email":{description:`Email is the email address of the first Keycloak user. Web Modeler
needs an address for every person who signs in. Thus it is required
when webModeler is set in a Keycloak mode.`,anchor:`#identityadminspec`},"spec.identity.admin.passwordSecretRef":{description:`PasswordSecretRef names the Secret key that holds the password of the
first Keycloak user. The operator generates a password when this is
unset.`,anchor:`#identityadminspec`},"spec.identity.admin.passwordSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.identity.admin.passwordSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.identity.admin.username":{description:`Username is the name of the first Keycloak user. Set it in the keycloak
and the externalKeycloak modes. Management Identity creates the user on
its first start. A later change of this field creates a second user and
does not rename the first user.`,anchor:`#identityadminspec`},"spec.identity.databaseConfigRef":{description:`DatabaseConfigRef names the DatabaseConfig of the Management Identity
database, in the namespace of this resource. Identity needs its own
PostgreSQL database.`,anchor:`#identityspec`},"spec.identity.externalUrl":{description:`ExternalURL is the URL where browsers reach Management Identity.
Identity registers it as the redirect URI of its own client. Identity
serves under the path of this URL, so it can share one host with
Keycloak, Console, and Web Modeler. A URL with a path other than "/"
must use https, because Camunda requires https for Identity under a
path.`,anchor:`#identityspec`},"spec.identity.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#identityspec`},"spec.identity.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#identityspec`},"spec.identity.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#identityspec`},"spec.identity.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#identityspec`},"spec.identity.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.identity.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.identity.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#identityspec`},"spec.identity.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#identityspec`},"spec.identity.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#identityspec`},"spec.identity.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#identityspec`},"spec.identity.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.identity.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.identity.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.identity.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.identity.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.identity.serviceAccount":{description:`ServiceAccount gives the Management Identity pods a ServiceAccount of their own.
When unset, they run under spec.serviceAccount. When set, they run
under <name>-identity, or under name, and they do not get the access that a
plugin grants to the account of spec.serviceAccount. The name default
needs create false.`,anchor:`#identityspec`},"spec.identity.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.identity.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.identity.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.identity.version":{description:`Version is the Management Identity version, as a full semantic version.
The operator refuses a version whose minor it does not support.`,anchor:`#identityspec`},"spec.identityProvider":{description:`IdentityProvider selects where users authenticate. Exactly one of
keycloak, externalKeycloak, or oidc is set.`,anchor:`#camundamanagementclusterspec`},"spec.identityProvider.externalKeycloak":{description:`ExternalKeycloak connects Management Identity to a Keycloak that you
run. Management Identity still creates the realm, the clients, and the
initial administrator in it.`,anchor:`#identityproviderspec`},"spec.identityProvider.externalKeycloak.adminCredentialsSecretRef":{description:`AdminCredentialsSecretRef names the Secret with the Keycloak
administrator credentials. Management Identity uses them to create the
realm, the clients, and the initial administrator.`,anchor:`#externalkeycloakspec`},"spec.identityProvider.externalKeycloak.adminCredentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.identityProvider.externalKeycloak.adminCredentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.identityProvider.externalKeycloak.adminCredentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.identityProvider.externalKeycloak.caBundleSecretRef":{description:`CABundleSecretRef names the Secret key that holds the certificate
authority of Keycloak, in PEM form. The operator signs in to Keycloak to
register the login callbacks of Optimize. It then trusts this authority
and the trust store of its own image. Set it when a public authority did
not sign the certificate of Keycloak. It is valid only with an https
url.`,anchor:`#externalkeycloakspec`},"spec.identityProvider.externalKeycloak.caBundleSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.identityProvider.externalKeycloak.caBundleSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.identityProvider.externalKeycloak.realm":{description:`Realm is the realm that Management Identity creates and uses. Empty
means camunda-platform. The realm is part of the issuer, the token, and
the JWKS URLs that Management Identity builds. Thus it holds only
letters, digits, dots, hyphens, and underscores, and its length has a
limit, as the URL has.`,anchor:`#externalkeycloakspec`},"spec.identityProvider.externalKeycloak.url":{description:`URL is the URL of Keycloak, with the /auth path when Keycloak has one.
Management Identity uses this URL, so it must resolve from inside the
Kubernetes cluster.

The operator appends /realms/<realm> to this URL, so the URL has no
query and no fragment. The URL is also in the annotations of the Lease
that claims the realm, so its length has a limit.

The URL has no user and no password. The operator does not support a
Keycloak behind a proxy that needs basic authentication.`,anchor:`#externalkeycloakspec`},"spec.identityProvider.keycloak":{description:`Keycloak runs Keycloak through the Keycloak Operator. The Keycloak
Operator must be installed on the Kubernetes cluster.`,anchor:`#identityproviderspec`},"spec.identityProvider.keycloak.databaseConfigRef":{description:`DatabaseConfigRef names the DatabaseConfig of the Keycloak database, in
the namespace of this resource. Keycloak needs its own PostgreSQL
database.`,anchor:`#managedkeycloakspec`},"spec.identityProvider.keycloak.externalUrl":{description:`ExternalURL is the URL where browsers reach Keycloak, with the /auth
path. It is the front-channel issuer of every token. Management
Identity uses the front-channel URL since 8.5.3, so the Identity pods
must also reach it. Management Identity administers Keycloak through
the Service that the Keycloak Operator creates, not through this URL.

The operator appends /realms/<realm> to this URL, so the URL has no
query and no fragment.`,anchor:`#managedkeycloakspec`},"spec.identityProvider.keycloak.podDisruptionBudget":{description:`PodDisruptionBudget limits how many Keycloak pods the drain of a node
can stop at the same time. By default, a Keycloak with two or more
replicas loses at most one pod at a time.`,anchor:`#managedkeycloakspec`},"spec.identityProvider.keycloak.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.identityProvider.keycloak.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.identityProvider.keycloak.replicas":{description:`Replicas is the number of Keycloak instances. Defaults to 1.`,anchor:`#managedkeycloakspec`},"spec.identityProvider.keycloak.resources":{description:`Resources are the CPU and memory of the Keycloak container.`,anchor:`#managedkeycloakspec`},"spec.identityProvider.keycloak.scheduling":{description:`Scheduling constraints of the Keycloak pods. The Keycloak Operator
prefers separate nodes for these pods. From Keycloak 26.4,
topologySpreadConstraints replaces that preference, and podAntiAffinity
only adds a rule. Before 26.4, podAntiAffinity replaces the preference,
and topologySpreadConstraints only adds a rule.`,anchor:`#managedkeycloakspec`},"spec.identityProvider.keycloak.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.identityProvider.keycloak.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.identityProvider.keycloak.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.identityProvider.keycloak.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.identityProvider.keycloak.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.identityProvider.keycloak.serviceAccount":{description:`ServiceAccount gives the Keycloak pods a ServiceAccount of their own.
When unset, they run under spec.serviceAccount. When set, they run
under <name>-keycloak, or under name, and they do not get the access that a
plugin grants to the account of spec.serviceAccount. The name default
needs create false.`,anchor:`#managedkeycloakspec`},"spec.identityProvider.keycloak.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.identityProvider.keycloak.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.identityProvider.keycloak.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.identityProvider.keycloak.version":{description:`Version is the Keycloak version, as a full semantic version. Camunda
8.9 supports only Keycloak 26. The default image is
camunda/keycloak:quay-optimized-<version>. A matching release pin
takes precedence over the platform repository.`,anchor:`#managedkeycloakspec`},"spec.identityProvider.oidc":{description:`OIDC connects Management Identity to the identity provider of the
referenced CamundaPlatformConfig.`,anchor:`#identityproviderspec`},"spec.managementAuthConfigName":{description:`ManagementAuthConfigName is the name of the cluster-scoped
ManagementAuthConfig that this management cluster writes. A
CamundaOptimize reads it through its managementAuthRef. Empty means the
name of this resource.`,anchor:`#camundamanagementclusterspec`},"spec.namespaceSelector":{description:`NamespaceSelector limits clusterSelector to the namespaces whose labels
match. It selects on the labels of the Namespace objects, as the
namespaceSelector of an admission webhook does. An unset or empty ({})
selector permits every namespace.`,anchor:`#camundamanagementclusterspec`},"spec.platformConfigRef":{description:`PlatformConfigRef names the cluster-scoped CamundaPlatformConfig that
holds the license and the image settings. In the oidc mode, it also
holds the identity provider and every client of the management plane.`,anchor:`#camundamanagementclusterspec`},"spec.releaseRef":{description:`ReleaseRef names a CamundaManagementRelease. Each inline version takes precedence.
Without a release, set every enabled version on this plane.`,anchor:`#camundamanagementclusterspec`},"spec.serviceAccount":{description:`ServiceAccount configures the ServiceAccount of every workload of this
management plane, except a component that sets a serviceAccount block of
its own. A PluginRequest of the plane targets this account, so the
access that a plugin grants goes to these workloads. When name is unset,
the account is <name>-management. No two accounts of one management
plane can have the same name, or Ready reports InvalidReference. The
name default needs create false.`,anchor:`#camundamanagementclusterspec`},"spec.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.suspend":{description:`Suspend scales every workload of this management cluster to zero. The
ManagementAuthConfig, the claims on the orchestration clusters, and the
Console ping settings stay. Thus nothing else must change while the
management plane is down.`,anchor:`#camundamanagementclusterspec`},"spec.webModeler":{description:`WebModeler configures Web Modeler. While it is unset, the operator does
not deploy Web Modeler.`,anchor:`#camundamanagementclusterspec`},"spec.webModeler.databaseConfigRef":{description:`DatabaseConfigRef names the DatabaseConfig of the Web Modeler database,
in the namespace of this resource. Web Modeler needs its own PostgreSQL
database.`,anchor:`#webmodelerspec`},"spec.webModeler.externalUrl":{description:`ExternalURL is the URL where browsers reach Web Modeler.`,anchor:`#webmodelerspec`},"spec.webModeler.mail":{description:`Mail configures the SMTP server that Web Modeler sends notifications
through. Web Modeler does not start without it.`,anchor:`#webmodelerspec`},"spec.webModeler.mail.credentialsSecretRef":{description:`CredentialsSecretRef names the Secret with the user and the password of
the SMTP server. Leave it unset for a server that needs no credentials.`,anchor:`#webmodelermailspec`},"spec.webModeler.mail.credentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.webModeler.mail.credentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.webModeler.mail.credentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.webModeler.mail.fromAddress":{description:`FromAddress is the address that Web Modeler or Hub sends from.`,anchor:`#webmodelermailspec`},"spec.webModeler.mail.fromName":{description:`FromName is the display name of the sender of Web Modeler or Hub mail.`,anchor:`#webmodelermailspec`},"spec.webModeler.mail.smtpHost":{description:`SMTPHost is the host name of the SMTP server.`,anchor:`#webmodelermailspec`},"spec.webModeler.mail.smtpPort":{description:`SMTPPort is the port of the SMTP server. Defaults to 587.`,anchor:`#webmodelermailspec`},"spec.webModeler.mail.tls":{description:`TLS turns STARTTLS on. Defaults to true.`,anchor:`#webmodelermailspec`},"spec.webModeler.restapi":{description:`Restapi configures the workload of the restapi process.`,anchor:`#webmodelerspec`},"spec.webModeler.restapi.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.webModeler.restapi.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.webModeler.restapi.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.webModeler.restapi.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.webModeler.restapi.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.webModeler.restapi.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.webModeler.restapi.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.webModeler.restapi.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.webModeler.restapi.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.webModeler.restapi.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.webModeler.restapi.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.webModeler.restapi.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.webModeler.restapi.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.webModeler.restapi.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.webModeler.restapi.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.webModeler.serviceAccount":{description:`ServiceAccount gives the Web Modeler pods a ServiceAccount of their own.
When unset, they run under spec.serviceAccount. When set, they run
under <name>-web-modeler, or under name, and they do not get the access that a
plugin grants to the account of spec.serviceAccount. The name default
needs create false.`,anchor:`#webmodelerspec`},"spec.webModeler.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.webModeler.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.webModeler.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.webModeler.version":{description:`Version is the Web Modeler version, as a full semantic version. The
operator refuses a version whose minor it does not support.`,anchor:`#webmodelerspec`},"spec.webModeler.websockets":{description:`Websockets configures the workload of the websockets process.`,anchor:`#webmodelerspec`},"spec.webModeler.websockets.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.webModeler.websockets.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.webModeler.websockets.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.webModeler.websockets.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.webModeler.websockets.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.webModeler.websockets.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.webModeler.websockets.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.webModeler.websockets.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.webModeler.websockets.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.webModeler.websockets.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.webModeler.websockets.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.webModeler.websockets.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.webModeler.websockets.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.webModeler.websockets.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.webModeler.websockets.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.webModeler.websocketsExternalUrl":{description:`WebsocketsExternalURL is the URL where browsers reach the websockets
process. Web Modeler sends live updates through it.`,anchor:`#webmodelerspec`},status:{description:`status defines the observed state of CamundaManagementCluster`,anchor:`#camundamanagementcluster`},"status.callbackRealm":{description:`CallbackRealm is the Keycloak realm that this management plane last
gave to Management Identity, in the externalKeycloak mode. Identity
registers the login callbacks of Optimize in this realm when it starts.
Thus the field appears with the realm, not with the first registration.

A value does not mean that the callbacks are still in the realm. When
the spec names another realm or the oidc mode, the operator first
removes the callbacks from this realm. The field stays until no
configuration of the old realm can write them back. That is the case
when no Management Identity pod of the old realm can run, and no
Deployment or ReplicaSet of it can start one. The field then disappears
or moves to the new realm. This change shows that the move is complete.

The field is absent after a move into the keycloak or the oidc mode.
It is also absent while no login callback of this operator is
registered anywhere and nothing can write one back. The operator runs the
Keycloak of the keycloak mode, and deletes it with the management plane
or when the plane leaves that mode. Thus the field never names the
realm of that Keycloak. During a move into either mode, the field still
names the realm that the plane leaves.

A Keycloak that is permanently gone never answers. To release its realm
with the callbacks in it, set the annotation
camunda.io/forget-callback-realm. Use the value that the
OptimizeCallbacksReady message names.`,anchor:`#camundamanagementclusterstatus`},"status.callbackRealm.adminCredentialsSecretRef":{description:`AdminCredentialsSecretRef names the Secret with the Keycloak
administrator that the operator signs in with, in the namespace of this
resource.`,anchor:`#keycloakrealmtarget`},"status.callbackRealm.adminCredentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"status.callbackRealm.adminCredentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"status.callbackRealm.adminCredentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"status.callbackRealm.caBundleSecretRef":{description:`CABundleSecretRef names the Secret key with the certificate authority of
Keycloak, in the namespace of this resource. It is absent when a public
authority signed the certificate of Keycloak.`,anchor:`#keycloakrealmtarget`},"status.callbackRealm.caBundleSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"status.callbackRealm.caBundleSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"status.callbackRealm.realm":{description:`Realm is the Keycloak realm.`,anchor:`#keycloakrealmtarget`},"status.callbackRealm.url":{description:`URL is the URL of Keycloak that the operator uses, with the /auth path
when Keycloak has one.`,anchor:`#keycloakrealmtarget`},"status.clusters":{description:`Clusters lists every CamundaCluster that clusterSelector matched, and
shows whether the management plane serves it.`,anchor:`#camundamanagementclusterstatus`},"status.clusters.attached":{description:`Attached shows whether the management plane serves this cluster.
Console and Hub list the cluster, and Web Modeler and Hub deploy to it,
only while this is true.`,anchor:`#attachedclusterstatus`},"status.clusters.message":{description:`Message explains the reason in one sentence.`,anchor:`#attachedclusterstatus`},"status.clusters.name":{description:`Name is the name of the CamundaCluster.`,anchor:`#attachedclusterstatus`},"status.clusters.namespace":{description:`Namespace is the namespace of the CamundaCluster.`,anchor:`#attachedclusterstatus`},"status.clusters.reason":{description:`Reason names what the management plane found on this cluster. It has
one of six values. Five values tell why the cluster is not attached.
ClaimedElsewhere means that another management plane holds the
cluster. NotReady means that the cluster publishes no gateway endpoints,
or that it changed while the operator claimed it. InvalidReference
means that the operator cannot read the platform config of the cluster.
It also means that the OIDC issuer of the cluster differs from the
issuer of the management plane. WriteFailed means that the API server refused the
write of the Console ping settings. UnsupportedVersion means that the
cluster runs a newer Camunda minor than the Management Identity of the
management plane. The sixth value, BasicAuthUserFailed, is on an
attached row. The management plane serves the cluster, but the user
that Web Modeler or Hub deploys with is missing on it.`,anchor:`#attachedclusterstatus`},"status.conditions":{description:`Conditions represent the current state. Ready holds the reason of a
failed pre-check, or StepFailed for a failed step. When the write of
the ManagementAuthConfig is the first failed step, Ready holds
WriteFailed instead. In the oidc mode it holds ImmutableAfterStart when
spec.identity.admin changed after Management Identity first started.
Otherwise it follows DisruptionBudgetsReady and the conditions of the
deployed components. When all of them are True, a failed
OptimizeCallbacksReady makes Ready False with its reason. The
per-component conditions (KeycloakReady, IdentityReady, ConsoleReady,
WebModelerReady, HubReady, ManagementAuthReady, SecretsReady,
MirroredSecretsReady, ServiceAccountsReady), DisruptionBudgetsReady, and
OptimizeCallbacksReady also appear here.`,anchor:`#camundamanagementclusterstatus`},"status.downgrade":{description:`Downgrade records the last confirmation and any move still in progress.`,anchor:`#camundamanagementclusterstatus`},"status.downgrade.inactive":{description:`Inactive keeps the last applied version of each disabled app. Re-enabling it can reuse the same database.`,anchor:`#managementdowngradestatus`},"status.downgrade.observed":{description:`Observed keeps the highest version seen for each app during a partial
rollout or a refused downgrade, even if a workload disappears.`,anchor:`#managementdowngradestatus`},"status.downgrade.sequence":{description:`Sequence is the last confirmation number that the plane accepted.`,anchor:`#managementdowngradestatus`},"status.downgrade.target":{description:`Target holds the approved versions until the apply succeeds or the target changes.`,anchor:`#managementdowngradestatus`},"status.downgrade.target.console":{description:`Console is the Console version. It is required while
spec.console is set.`,anchor:`#managementversions`},"status.downgrade.target.hub":{description:`Hub is the Hub version, for example 8.10.9. It is required while
spec.hub is set.`,anchor:`#managementversions`},"status.downgrade.target.identity":{description:`Identity is the Management Identity version, for example 8.9.10.`,anchor:`#managementversions`},"status.downgrade.target.keycloak":{description:`Keycloak is the Keycloak version. It is required in the keycloak mode.
Camunda 8.9 supports only Keycloak 26.`,anchor:`#managementversions`},"status.downgrade.target.webModeler":{description:`WebModeler is the Web Modeler version. It is required while
spec.webModeler is set.`,anchor:`#managementversions`},"status.endpoints":{description:`Endpoints lists the routes of this management plane, sorted by name.
Each entry is a path on an external URL, with the Service and the port
that serve it. An access extension reads it and does not derive a
Service from the mode fields. The path of an entry is the path of the
external URL of its app, or / for a URL without a path. The entry
belongs to the host of that URL. keycloak is present in the keycloak
mode, and console while spec.console is set. web-modeler and
web-modeler-websockets are present while spec.webModeler is set, and
hub and hub-websockets while spec.hub is set. The longest matching path
prefix wins. The entries stay while the management plane
is suspended, because the Services stay.`,anchor:`#camundamanagementclusterstatus`},"status.endpoints.name":{description:`Name identifies the route, for example operate or grpc.`,anchor:`#endpoint`},"status.endpoints.pathPrefix":{description:`PathPrefix is the path that the route matches. It is empty for gRPC.`,anchor:`#endpoint`},"status.endpoints.port":{description:`Port is the port of the Service.`,anchor:`#endpoint`},"status.endpoints.protocol":{description:`Protocol is HTTP or GRPC.`,anchor:`#endpoint`},"status.endpoints.service":{description:`Service is the name of a Service in the namespace of the resource.`,anchor:`#endpoint`},"status.hub":{description:`Hub records the move of this management plane from Web Modeler to Hub.
It is absent while the plane ran neither of them.`,anchor:`#camundamanagementclusterstatus`},"status.hub.interruptedDatabases":{description:`InterruptedDatabases are the databases whose migration stopped before it
completed, because Hub moved to another database or left the plane,
oldest first. Keep their backups from before the migration. Running Web
Modeler clears the list. Beyond 16 databases, the oldest one is dropped.`,anchor:`#hubstatus`},"status.hub.migratedDatabases":{description:`MigratedDatabases are the databases that a migration completed on since
Web Modeler last ran, oldest first. Hub starts on one of them without a
migration. Beyond 16 databases, the oldest one is dropped, and Hub
migrates it again when it returns to it.`,anchor:`#hubstatus`},"status.hub.migration":{description:`Migration is the step that the move to migrationDatabaseAddress has
reached.`,anchor:`#hubstatus`},"status.hub.migrationDatabaseAddress":{description:`MigrationDatabaseAddress is the database that migration and the backup
annotation belong to, as <host>:<port>/<database>, or as the reference
that Hub reads its datasource URL from.`,anchor:`#hubstatus`},"status.hub.ranWebModeler":{description:`RanWebModeler reports that the plane ran Web Modeler. Hub then starts on
a database with no completed migration only after a confirmed backup.`,anchor:`#hubstatus`},"status.managementAuthConfig":{description:`ManagementAuthConfig is the name of the ManagementAuthConfig that this
management cluster writes. A CamundaOptimize reads it through its
managementAuthRef.`,anchor:`#camundamanagementclusterstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#camundamanagementclusterstatus`},"status.optimize":{description:`Optimize lists every CamundaOptimize that names the ManagementAuthConfig
of this management cluster and sets spec.externalUrl, sorted by
namespace and name. The management plane registers the login callback
of each one on the Optimize client of the realm.

The list is empty in the oidc mode. In that mode, the identity provider
of the platform config holds the callback URLs.`,anchor:`#camundamanagementclusterstatus`},"status.optimize.externalUrl":{description:`ExternalURL is spec.externalUrl of that CamundaOptimize. The registered
callback is this URL with the login path of Optimize.`,anchor:`#attachedoptimizestatus`},"status.optimize.name":{description:`Name is the name of the CamundaOptimize.`,anchor:`#attachedoptimizestatus`},"status.optimize.namespace":{description:`Namespace is the namespace of the CamundaOptimize.`,anchor:`#attachedoptimizestatus`},"status.serviceAccountName":{description:`ServiceAccountName is the ServiceAccount that the workloads of this
management plane run under, except a component that sets a
serviceAccount block of its own. A PluginRequest of the plane targets
it. An extension that runs a pod for this plane reads it and does not
derive the name itself.`,anchor:`#camundamanagementclusterstatus`},"status.versions":{description:`Versions holds the last set of versions that the operator applied to the plane.`,anchor:`#camundamanagementclusterstatus`},"status.versions.console":{description:`Console is the Console version. It is required while
spec.console is set.`,anchor:`#managementversions`},"status.versions.hub":{description:`Hub is the Hub version, for example 8.10.9. It is required while
spec.hub is set.`,anchor:`#managementversions`},"status.versions.identity":{description:`Identity is the Management Identity version, for example 8.9.10.`,anchor:`#managementversions`},"status.versions.keycloak":{description:`Keycloak is the Keycloak version. It is required in the keycloak mode.
Camunda 8.9 supports only Keycloak 26.`,anchor:`#managementversions`},"status.versions.webModeler":{description:`WebModeler is the Web Modeler version. It is required while
spec.webModeler is set.`,anchor:`#managementversions`}},CamundaManagementRelease:{spec:{description:`spec defines the desired state of CamundaManagementRelease`,anchor:`#camundamanagementrelease`},"spec.console":{description:`Console supplies Console on 8.9.`,anchor:`#camundamanagementreleasespec`},"spec.console.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#managementapprelease`},"spec.console.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#managementapprelease`},"spec.console.version":{description:`Version is the full version of the app.`,anchor:`#managementapprelease`},"spec.databaseServer":{description:`DatabaseServer supplies the default PostgreSQL major for new built-in servers. External databases ignore it.`,anchor:`#camundamanagementreleasespec`},"spec.databaseServer.version":{description:`Version is the initial PostgreSQL major, such as "17". An explicit spec.version on the server wins.
Once the server saves its choice, changes to this release have no effect on that choice.`,anchor:`#managementdatabaserelease`},"spec.hub":{description:`Hub supplies Camunda Hub on 8.10.`,anchor:`#camundamanagementreleasespec`},"spec.hub.restapi":{description:`Restapi adds environment variables to the REST API.`,anchor:`#managementwebrelease`},"spec.hub.restapi.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseenvspec`},"spec.hub.restapi.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseenvspec`},"spec.hub.version":{description:`Version tags both images.`,anchor:`#managementwebrelease`},"spec.hub.websockets":{description:`Websockets adds environment variables to the WebSocket server.`,anchor:`#managementwebrelease`},"spec.hub.websockets.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseenvspec`},"spec.hub.websockets.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseenvspec`},"spec.identity":{description:`Identity sets the Management Identity version. Its minor determines which web apps the plane can run.`,anchor:`#camundamanagementreleasespec`},"spec.identity.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#managementapprelease`},"spec.identity.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#managementapprelease`},"spec.identity.version":{description:`Version is the full version of the app.`,anchor:`#managementapprelease`},"spec.images":{description:`Images pins a full image by tag or digest. An inline version that differs from this release skips its pin.`,anchor:`#camundamanagementreleasespec`},"spec.images.console":{description:`Console is the image of Console.`,anchor:`#managementreleaseimages`},"spec.images.hubRestapi":{description:`HubRestapi is the image of the Hub REST API.`,anchor:`#managementreleaseimages`},"spec.images.hubWebsockets":{description:`HubWebsockets is the image of the Hub WebSocket server.`,anchor:`#managementreleaseimages`},"spec.images.identity":{description:`Identity is the image of Management Identity.`,anchor:`#managementreleaseimages`},"spec.images.keycloak":{description:`Keycloak is the image of managed Keycloak.`,anchor:`#managementreleaseimages`},"spec.images.webModelerRestapi":{description:`WebModelerRestapi is the image of the Web Modeler REST API.`,anchor:`#managementreleaseimages`},"spec.images.webModelerWebsockets":{description:`WebModelerWebsockets is the image of the Web Modeler WebSocket server.`,anchor:`#managementreleaseimages`},"spec.keycloak":{description:`Keycloak applies only to Keycloak that the operator runs. Install the matching Keycloak Operator.`,anchor:`#camundamanagementreleasespec`},"spec.keycloak.extraEnv":{description:`ExtraEnv accepts literal values and Secret keys in the plane namespace.`,anchor:`#managementkeycloakrelease`},"spec.keycloak.version":{description:`Version is the Keycloak version without the image tag prefix.`,anchor:`#managementkeycloakrelease`},"spec.webModeler":{description:`WebModeler supplies Web Modeler on 8.9.`,anchor:`#camundamanagementreleasespec`},"spec.webModeler.restapi":{description:`Restapi adds environment variables to the REST API.`,anchor:`#managementwebrelease`},"spec.webModeler.restapi.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseenvspec`},"spec.webModeler.restapi.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseenvspec`},"spec.webModeler.version":{description:`Version tags both images.`,anchor:`#managementwebrelease`},"spec.webModeler.websockets":{description:`Websockets adds environment variables to the WebSocket server.`,anchor:`#managementwebrelease`},"spec.webModeler.websockets.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseenvspec`},"spec.webModeler.websockets.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseenvspec`}},CamundaOptimize:{spec:{description:`spec defines the desired state of CamundaOptimize`,anchor:`#camundaoptimize`},"spec.clusterRef":{description:`ClusterRef names the CamundaCluster that this Optimize instance reads.
The secondary storage of that cluster must be Elasticsearch. No other
CamundaOptimize can be attached to it.

The reference is immutable. A change to another cluster changes the pod
selectors of the Deployments, and Kubernetes does not permit that.
Also, the old cluster keeps the exporter settings of this Optimize.`,anchor:`#camundaoptimizespec`},"spec.clusterRef.name":{description:`Name is the name of the CamundaCluster, in the namespace of this
object.`,anchor:`#clusterref`},"spec.externalUrl":{description:`ExternalURL is the URL where browsers reach this Optimize. With a path,
such as https://camunda.example.com/optimize, Optimize serves under that
path, and status.endpoints routes that path. Without a path, Optimize
serves at the root of the host.

In the two Keycloak modes, the management plane of managementAuthRef
registers <externalUrl>/api/authentication/callback on the optimize
client of the realm. Thus a person who signs in here comes back here.
Without a URL, the plane registers no callback, and Keycloak refuses
the return. The exception is a callback that somebody added to the
realm manually.

In the oidc mode, the operator registers no callback. The identity
provider of the platform config holds the callback URLs, so add
<externalUrl>/api/authentication/callback there.`,anchor:`#camundaoptimizespec`},"spec.importer":{description:`Importer configures the Deployment that imports the exported cluster
data into the Optimize indices. Optimize supports one active importer,
so replicas must be 0 or 1. With 0, the import stops, for example
during a restore or an index rewrite. The webapp continues to serve the
data that it already imported.`,anchor:`#camundaoptimizespec`},"spec.importer.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.importer.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.importer.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.importer.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.importer.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.importer.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.importer.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.importer.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.importer.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.importer.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.importer.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.importer.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.importer.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.importer.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.importer.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.indexReplicas":{description:`IndexReplicas is the replica count of each Optimize index, and of each
zeebe-record index that the exporter of the cluster writes for this
Optimize. When it is not set, the nodeCount of the storage contract of
the cluster gives the count. The count is 0 on one node, and 1 on two or
more nodes.
Without a nodeCount, Optimize and the exporter keep their own defaults.

Optimize applies the count to its existing indices when it starts. The
exporter applies it to the next zeebe-record indices that it creates.
If the nodes cannot place the count, the operator keeps it and records
an IndexReplicasExceedNodes Warning event on the CamundaOptimize.`,anchor:`#camundaoptimizespec`},"spec.managementAuthRef":{description:`ManagementAuthRef names the cluster-scoped ManagementAuthConfig that
provides the Management Identity OIDC configuration. Optimize
authenticates against Management Identity, not against the built-in
auth of the orchestration cluster.`,anchor:`#camundaoptimizespec`},"spec.monitoring":{description:`Monitoring configures the monitoring integrations.`,anchor:`#camundaoptimizespec`},"spec.monitoring.serviceMonitor":{description:`ServiceMonitor configures the Prometheus ServiceMonitors. When enabled,
the operator creates one ServiceMonitor for each Deployment, with the
name of the workload. It scrapes /actuator/prometheus on the management
port.`,anchor:`#optimizemonitoringspec`},"spec.monitoring.serviceMonitor.annotations":{description:`Annotations are extra annotations applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.monitoring.serviceMonitor.enabled":{description:`Enabled creates the ServiceMonitors (and, for a SearchServer of the
class eck, the exporter) when true. Defaults to false.`,anchor:`#servicemonitorspec`},"spec.monitoring.serviceMonitor.labels":{description:`Labels are extra labels applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.version":{description:`Version is the Optimize version to deploy, as a full semantic version.
Camunda releases Optimize with the minor and the patch of the
orchestration cluster, so set it to the effective version of the
referenced cluster. If the major or the minor differs, Ready reports
VersionMismatch.`,anchor:`#camundaoptimizespec`},"spec.webapp":{description:`Webapp configures the Deployment that serves the Optimize user
interface. It runs with data import off.`,anchor:`#camundaoptimizespec`},"spec.webapp.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.webapp.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.webapp.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.webapp.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.webapp.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.webapp.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.webapp.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.webapp.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.webapp.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.webapp.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.webapp.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.webapp.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.webapp.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.webapp.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.webapp.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},status:{description:`status defines the observed state of CamundaOptimize`,anchor:`#camundaoptimize`},"status.conditions":{description:`Conditions represent the current state. Ready holds the reason of a
failed pre-check. Otherwise it follows the conditions of the two
workloads, DisruptionBudgetsReady, and MirroredSecretsReady when the
Optimize references a Secret in another namespace. The per-workload
conditions (WebappReady, ImporterReady), DisruptionBudgetsReady, and
MirroredSecretsReady also appear here.`,anchor:`#camundaoptimizestatus`},"status.endpoints":{description:`Endpoints lists the routes of this Optimize: one entry, optimize, with
the webapp Service and its HTTP port. Its path prefix is the path of
spec.externalUrl without a trailing slash, or / when that path is empty.
An access extension reads it and does not derive the Service name. The entry
stays while the workloads are at zero with the cluster, because the
Service stays. It is empty before the first render. It is also empty
while another CamundaOptimize holds the cluster or the cluster is gone,
because the operator then deletes the webapp Service.`,anchor:`#camundaoptimizestatus`},"status.endpoints.name":{description:`Name identifies the route, for example operate or grpc.`,anchor:`#endpoint`},"status.endpoints.pathPrefix":{description:`PathPrefix is the path that the route matches. It is empty for gRPC.`,anchor:`#endpoint`},"status.endpoints.port":{description:`Port is the port of the Service.`,anchor:`#endpoint`},"status.endpoints.protocol":{description:`Protocol is HTTP or GRPC.`,anchor:`#endpoint`},"status.endpoints.service":{description:`Service is the name of a Service in the namespace of the resource.`,anchor:`#endpoint`},"status.externalUrl":{description:`ExternalURL is the spec.externalUrl that the operator deployed last,
under the same rules as version.`,anchor:`#camundaoptimizestatus`},"status.managementAuthRef":{description:`ManagementAuthRef is the spec.managementAuthRef that the operator
deployed last, under the same rules as version. Hub links this
Optimize only while both this field and spec.managementAuthRef name
the ManagementAuthConfig of its management plane.`,anchor:`#camundaoptimizestatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#camundaoptimizestatus`},"status.suspendedBy":{description:`SuspendedBy tells why the Optimize workloads are at zero with the
referenced cluster. It is empty while they follow their spec. It stays
set while a failed check keeps them at zero after the cluster resumed.`,anchor:`#camundaoptimizestatus`},"status.version":{description:`Version is the Optimize version that the operator deployed last, for
example 8.9.30. A failed check or a refused change keeps the value, so
it tells the version that runs and not the one that spec.version asks
for. It is empty before the first deployment, while another
CamundaOptimize holds the cluster, and while the cluster is gone.`,anchor:`#camundaoptimizestatus`}},CamundaPlatformConfig:{spec:{description:`spec defines the desired state of CamundaPlatformConfig`,anchor:`#camundaplatformconfig`},"spec.auth":{description:`Auth holds the authentication settings of the orchestration clusters.
Unset means basic authentication.`,anchor:`#camundaplatformconfigspec`},"spec.auth.method":{description:`Method is the authentication method. An unset auth block and an unset
method both mean basic.`,anchor:`#platformauthspec`},"spec.auth.oidc":{description:`OIDC is the identity provider connection. Required when method is
oidc. Forbidden with other methods.`,anchor:`#platformauthspec`},"spec.auth.oidc.audience":{description:`Audience is the audience that consumers validate in access tokens.
When empty, consumers use ClientID.`,anchor:`#oidcspec`},"spec.auth.oidc.authUrl":{description:`AuthURL is an explicit authorization endpoint. It overrides the value
from OIDC discovery.`,anchor:`#oidcspec`},"spec.auth.oidc.clientId":{description:`ClientID is the default OIDC client ID of all clusters. A preset or a
cluster can set another value.`,anchor:`#oidcspec`},"spec.auth.oidc.clientIdClaim":{description:`ClientIDClaim is the token claim that holds the id of a machine client.
Empty means that no claim identifies a client, and every token is a
person. The tokens of persons must not have this claim, because a
token with it is always a client.`,anchor:`#oidcspec`},"spec.auth.oidc.clientSecretRef":{description:`ClientSecretRef names the Secret key that holds the default OIDC client
secret.`,anchor:`#oidcspec`},"spec.auth.oidc.clientSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.auth.oidc.clientSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.auth.oidc.clientSecretRef.namespace":{description:`Namespace is the namespace of the Secret.`,anchor:`#secretkeyref`},"spec.auth.oidc.issuerUrl":{description:`IssuerURL is the issuer URL of the identity provider. Consumers get the
endpoints from its OIDC discovery document, unless the endpoint fields
below set them.`,anchor:`#oidcspec`},"spec.auth.oidc.jwksUrl":{description:`JWKSURL is an explicit JWKS endpoint. It overrides the value from OIDC
discovery.`,anchor:`#oidcspec`},"spec.auth.oidc.management":{description:`Management holds the clients that the management plane uses at this
identity provider. A CamundaManagementCluster in the oidc mode reads
them. First register one client for each component at the provider.`,anchor:`#oidcspec`},"spec.auth.oidc.management.clients":{description:`Clients holds one entry for each component of the management plane.`,anchor:`#managementoidcclientsspec`},"spec.auth.oidc.management.clients.console":{description:`Console is the client of Console. The browser holds no secret, so it is
a public client.`,anchor:`#managementclients`},"spec.auth.oidc.management.clients.console.audience":{description:`Audience is the audience that the component validates in access tokens.
Empty means the client id.`,anchor:`#publicclientspec`},"spec.auth.oidc.management.clients.console.clientId":{description:`ClientID is the client id at the identity provider.`,anchor:`#publicclientspec`},"spec.auth.oidc.management.clients.identity":{description:`Identity is the client of Management Identity.`,anchor:`#managementclients`},"spec.auth.oidc.management.clients.identity.audience":{description:`Audience is the audience that the component validates in access tokens.
Empty means the client id.`,anchor:`#confidentialclientspec`},"spec.auth.oidc.management.clients.identity.clientId":{description:`ClientID is the client id at the identity provider.`,anchor:`#confidentialclientspec`},"spec.auth.oidc.management.clients.identity.clientSecretRef":{description:`ClientSecretRef names the Secret key that holds the client secret.`,anchor:`#confidentialclientspec`},"spec.auth.oidc.management.clients.identity.clientSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.auth.oidc.management.clients.identity.clientSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.auth.oidc.management.clients.identity.clientSecretRef.namespace":{description:`Namespace is the namespace of the Secret.`,anchor:`#secretkeyref`},"spec.auth.oidc.management.clients.optimize":{description:`Optimize is the client of Optimize. The ManagementAuthConfig that the
management cluster writes holds it, and Optimize reads it from there.`,anchor:`#managementclients`},"spec.auth.oidc.management.clients.optimize.audience":{description:`Audience is the audience that the component validates in access tokens.
Empty means the client id.`,anchor:`#confidentialclientspec`},"spec.auth.oidc.management.clients.optimize.clientId":{description:`ClientID is the client id at the identity provider.`,anchor:`#confidentialclientspec`},"spec.auth.oidc.management.clients.optimize.clientSecretRef":{description:`ClientSecretRef names the Secret key that holds the client secret.`,anchor:`#confidentialclientspec`},"spec.auth.oidc.management.clients.optimize.clientSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.auth.oidc.management.clients.optimize.clientSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.auth.oidc.management.clients.optimize.clientSecretRef.namespace":{description:`Namespace is the namespace of the Secret.`,anchor:`#secretkeyref`},"spec.auth.oidc.management.clients.webModeler":{description:`WebModeler is the client of the user interface of Web Modeler, and of
Hub, which uses the same client. The browser holds no secret, so it is
a public client.`,anchor:`#managementclients`},"spec.auth.oidc.management.clients.webModeler.audience":{description:`Audience is the audience that the component validates in access tokens.
Empty means the client id.`,anchor:`#publicclientspec`},"spec.auth.oidc.management.clients.webModeler.clientId":{description:`ClientID is the client id at the identity provider.`,anchor:`#publicclientspec`},"spec.auth.oidc.management.clients.webModelerApi":{description:`WebModelerAPI is the client of the API of Web Modeler, and of Hub,
which uses the same client.`,anchor:`#managementclients`},"spec.auth.oidc.management.clients.webModelerApi.audience":{description:`Audience is the audience that the component validates in access tokens.
Empty means the client id.`,anchor:`#webmodelerapiclientspec`},"spec.auth.oidc.management.clients.webModelerApi.clientId":{description:`ClientID is the client id at the identity provider.`,anchor:`#webmodelerapiclientspec`},"spec.auth.oidc.management.clients.webModelerApi.clientSecretRef":{description:`ClientSecretRef names the Secret key that holds the client secret.`,anchor:`#webmodelerapiclientspec`},"spec.auth.oidc.management.clients.webModelerApi.clientSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.auth.oidc.management.clients.webModelerApi.clientSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.auth.oidc.management.clients.webModelerApi.clientSecretRef.namespace":{description:`Namespace is the namespace of the Secret.`,anchor:`#secretkeyref`},"spec.auth.oidc.management.clients.webModelerApi.publicApiAudience":{description:`PublicAPIAudience is the audience of the Web Modeler public API. Empty
means web-modeler-public-api.`,anchor:`#webmodelerapiclientspec`},"spec.auth.oidc.providerType":{description:`ProviderType names the kind of identity provider. Management Identity
reads it and changes how it resolves users and groups. Empty means
generic, which fits any OIDC-compliant provider. Set microsoft for
Microsoft Entra ID.`,anchor:`#oidcspec`},"spec.auth.oidc.tokenUrl":{description:`TokenURL is an explicit token endpoint. It overrides the value from OIDC
discovery.`,anchor:`#oidcspec`},"spec.auth.oidc.usernameClaim":{description:`UsernameClaim is the token claim that holds the username of a person.
Empty means the default of the orchestration cluster, which is "sub".`,anchor:`#oidcspec`},"spec.images":{description:`Images changes the default repositories, for example to a mirror.
Use a registry and repository without a tag. A registry with a port
needs a path, as in registry:5000/camunda/optimize. The component
version supplies the tag. A matching image pin on a cluster or
management release replaces the full reference.`,anchor:`#camundaplatformconfigspec`},"spec.images.camunda":{description:`Camunda is the image of the orchestration cluster processes. Defaults
to camunda/camunda.`,anchor:`#imagesspec`},"spec.images.connectors":{description:`Connectors is the image of the connectors runtime. Defaults to
camunda/connectors-bundle.`,anchor:`#imagesspec`},"spec.images.console":{description:`Console is the image of Console. Defaults to camunda/console.`,anchor:`#imagesspec`},"spec.images.hubRestapi":{description:`HubRestapi is the image of the Hub restapi process. Defaults to
camunda/hub.`,anchor:`#imagesspec`},"spec.images.hubWebsockets":{description:`HubWebsockets is the image of the Hub websockets process. Defaults to
camunda/hub-websockets.`,anchor:`#imagesspec`},"spec.images.identity":{description:`Identity is the image of Management Identity. Defaults to
camunda/identity.`,anchor:`#imagesspec`},"spec.images.keycloak":{description:`Keycloak is the image of the Keycloak that the operator runs. Defaults
to camunda/keycloak.`,anchor:`#imagesspec`},"spec.images.optimize":{description:`Optimize is the image of Optimize. Defaults to camunda/optimize.`,anchor:`#imagesspec`},"spec.images.webModelerRestapi":{description:`WebModelerRestapi is the image of the Web Modeler restapi process.
Defaults to camunda/web-modeler-restapi.`,anchor:`#imagesspec`},"spec.images.webModelerWebsockets":{description:`WebModelerWebsockets is the image of the Web Modeler websockets
process. Defaults to camunda/web-modeler-websockets.`,anchor:`#imagesspec`},"spec.licenseSecretRef":{description:`LicenseSecretRef names the Secret key that holds the Camunda license
key. Without it, clusters run in unlicensed non-production mode.`,anchor:`#camundaplatformconfigspec`},"spec.licenseSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.licenseSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.licenseSecretRef.namespace":{description:`Namespace is the namespace of the Secret.`,anchor:`#secretkeyref`},status:{description:`status defines the observed state of CamundaPlatformConfig`,anchor:`#camundaplatformconfig`},"status.conditions":{description:`Conditions represent the current validation state. The Ready condition
has the reasons Healthy or MissingSecret.`,anchor:`#camundaplatformconfigstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#camundaplatformconfigstatus`}},CamundaRelease:{spec:{description:`spec defines the desired state of CamundaRelease`,anchor:`#camundarelease`},"spec.admin":{description:`Admin holds the environment of the Admin web application.`,anchor:`#camundareleasespec`},"spec.admin.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseenvspec`},"spec.admin.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseenvspec`},"spec.connectors":{description:`Connectors holds the version and the environment of the connectors
runtime.`,anchor:`#camundareleasespec`},"spec.connectors.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseconnectorsspec`},"spec.connectors.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseconnectorsspec`},"spec.connectors.version":{description:`Version is the version of the connectors bundle image, as a full
semantic version. Use the same minor as the Camunda version of the
release. The patch does not follow the Camunda patch. A cluster that
runs connectors needs it from the release or from its own spec.`,anchor:`#releaseconnectorsspec`},"spec.databaseServer":{description:`DatabaseServer supplies the default PostgreSQL major for new servers that name this release.`,anchor:`#camundareleasespec`},"spec.databaseServer.version":{description:`Version is the initial PostgreSQL major, such as "17". A server refuses a major below 14.
An explicit spec.version on the server wins. Once the server saves its choice,
changes to this release have no effect on that choice.`,anchor:`#releasedatabaseserverspec`},"spec.extraEnv":{description:`ExtraEnv are extra environment variables of every workload. The entries
merge by name over the preset entries and under the cluster entries.`,anchor:`#camundareleasespec`},"spec.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of
every workload. They follow the preset sources and precede the cluster
sources.`,anchor:`#camundareleasespec`},"spec.gateway":{description:`Gateway holds the environment of the gateway.`,anchor:`#camundareleasespec`},"spec.gateway.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseenvspec`},"spec.gateway.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseenvspec`},"spec.images":{description:`Images replaces the image reference of a process. The operator uses an
entry as it is, with its tag or digest. It changes only the image that
the operator pulls. The operator still uses the version above for the
version rules, the downgrade rule, and the environment that it
computes.`,anchor:`#camundareleasespec`},"spec.images.camunda":{description:`Camunda is the image of every orchestration cluster process. Unset
means the camunda image of the platform config at the version of the
release.`,anchor:`#releaseimagesspec`},"spec.images.connectors":{description:`Connectors is the image of the connectors runtime. Unset means the
connectors image of the platform config at connectors.version.`,anchor:`#releaseimagesspec`},"spec.operate":{description:`Operate holds the environment of Operate.`,anchor:`#camundareleasespec`},"spec.operate.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseenvspec`},"spec.operate.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseenvspec`},"spec.searchServer":{description:`SearchServer holds the versions of the search servers of this release,
one for each search engine. A SearchServer takes the version of its
engine through its releaseRef.`,anchor:`#camundareleasespec`},"spec.searchServer.versions":{description:`Versions holds one version for each search engine, at most one entry
for an engine. A server that references the release reads the entry of
its engine. Its own spec.version wins over this value.`,anchor:`#releasesearchserverspec`},"spec.searchServer.versions.engine":{description:`Engine is the search engine of this entry. The only value is
elasticsearch.`,anchor:`#releasesearchserverversion`},"spec.searchServer.versions.version":{description:`Version is the version of the search engine, as a full semantic
version. It has its own patch line, so it does not follow the Camunda
version. A server refuses an effective version below the floor of its
engine.`,anchor:`#releasesearchserverversion`},"spec.tasklist":{description:`Tasklist holds the environment of Tasklist.`,anchor:`#camundareleasespec`},"spec.tasklist.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseenvspec`},"spec.tasklist.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseenvspec`},"spec.version":{description:`Version is the Camunda version of the orchestration cluster processes,
as a full semantic version. A cluster that references the release
refuses an effective version whose minor the operator does not support.
Its own spec.version wins over this value.`,anchor:`#camundareleasespec`},"spec.zeebe":{description:`Zeebe holds the environment of the brokers.`,anchor:`#camundareleasespec`},"spec.zeebe.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. An entry here wins over a top-level entry of the release with
the same name.`,anchor:`#releaseenvspec`},"spec.zeebe.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#releaseenvspec`}},Database:{spec:{description:`spec defines the desired state of Database`,anchor:`#database`},"spec.applicationCredentials":{description:`ApplicationCredentials configures the application credentials Secret.
The operator always creates it. The Secret name defaults to
<CR name>-credentials.`,anchor:`#databasespec`},"spec.applicationCredentials.secretName":{description:`SecretName is the name of the credentials Secret. The default comes
from the CR name, as the field that uses this type states.`,anchor:`#credentialsspec`},"spec.backupCredentials":{description:`BackupCredentials configures the backup credentials Secret. The
operator creates it unless it is disabled. The Secret name defaults to
<CR name>-backup-credentials.`,anchor:`#databasespec`},"spec.backupCredentials.disabled":{description:`Disabled stops the operator from creating the backup user and Secret.
Defaults to false.`,anchor:`#backupcredentialsspec`},"spec.backupCredentials.secretName":{description:`SecretName is the name of the credentials Secret. The default comes
from the CR name, as the field that uses this type states.`,anchor:`#backupcredentialsspec`},"spec.databaseConfig":{description:`DatabaseConfig names the DatabaseConfig that the operator creates in
the namespace of this Database. Defaults to the CR name.`,anchor:`#databasespec`},"spec.databaseName":{description:`DatabaseName is the name of the logical database to create, as a valid
PostgreSQL identifier. It must be unique on each PostgreSQL instance
that a contract reaches, not only on each contract. The operator
refuses a Database with the same databaseName as a Database of any
namespace on the same instance.`,anchor:`#databasespec`},"spec.serverRef":{description:`ServerRef names the DatabaseServerConfig, in this namespace, of the
server on which the operator creates the database.`,anchor:`#databasespec`},status:{description:`status defines the observed state of Database`,anchor:`#database`},"status.collisionKey":{description:`CollisionKey is the logical database that this Database last resolved:
the system identifier of the server and the database name. Every
Database records it, also a Database that loses the name to another.
Thus the field shows what a Database asked for, not what it owns. The
operator sets it only after it reaches the server. If the spec names a
missing server, the old key stays until that server answers. The same
applies to a server that is not probed for the current spec.

A Database whose Ready condition reports InvalidReference and names
another Database does not own the name that it shows here. The
operator never clears the field. Thus an owner whose server or
contract is gone keeps the logical database. Delete that Database to
release the name.`,anchor:`#databasestatus`},"status.conditions":{description:`Conditions represent the current state. Ready holds the reason of a
failed pre-check (InvalidReference, MissingSecret,
ServerIdentityUnknown, ConnectionFailed). Otherwise it takes the status
and the reason of the BindingsReady condition, which also appears here.`,anchor:`#databasestatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#databasestatus`}},DatabaseBackup:{spec:{description:`spec names the database and the bucket. It is immutable. A backup runs
one time. To try again, create a new resource.`,anchor:`#databasebackup`},"spec.databaseConfigRef":{description:`DatabaseConfigRef is the DatabaseConfig of the logical database to dump,
in the namespace of the backup. The dump connects as the user of its
backupCredentialsSecretRef.`,anchor:`#databasebackupspec`},"spec.dumpEnv":{description:`DumpEnv is extra environment of the pg_dump container only. The upload
container never gets it. An extraEnv name cannot start with PG or
UPLOAD_, and the API server refuses such a name. Each extraEnvFrom
source needs a prefix that cannot make such a name. A source without a
safe prefix holds the backup in Pending with reason InvalidReference.`,anchor:`#databasebackupspec`},"spec.dumpEnv.extraEnv":{description:`ExtraEnv are extra environment variables of the pg_dump container. A
name that starts with PG or UPLOAD_ is reserved. The list is atomic.`,anchor:`#dumpenvspec`},"spec.dumpEnv.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources of the pg_dump container.
Each source needs a prefix that cannot make a PG* or UPLOAD_* name,
because the writer of the referenced object chooses its keys.`,anchor:`#dumpenvspec`},"spec.pod":{description:`Pod shapes the pod of the backup: resources, scratch volume, scheduling,
labels, annotations, and the deadline. Its extraEnv and extraEnvFrom
reach every container of the pod, the upload container included.`,anchor:`#databasebackupspec`},"spec.pod.activeDeadlineSeconds":{description:`ActiveDeadlineSeconds is the number of seconds that the dump Job can
run before it fails, counted from its start. When the dump block that
applies does not set it, the Job gets 86400 (24 hours). In the block of
the cluster, an unset value takes the value of the preset. The
spec.dump of a LogicalBackupRDBMS replaces the block of the cluster, so
an unset value there gives 86400, not the value of the cluster. An unset
value in the spec.pod of a DatabaseBackup or a DatabaseRestore also
gives 86400.

The default is large, so that a very large dump can complete. The Job
always has a deadline. A pod that cannot start uses no retry, so
without a deadline a broken Job stays active for the life of the
backup. A lower value fails a stuck dump sooner. A higher value gives a
long dump the time that it needs.`,anchor:`#dumppodspec`},"spec.pod.extraEnv":{description:`ExtraEnv are extra environment variables of the dump pod.

In the spec.dump of a LogicalBackupRDBMS, every name that starts with
PG or UPLOAD_ is reserved, and the API server refuses it. A PG* name is
connection policy, because libpq reads PGHOSTADDR, PGSERVICE,
PGOPTIONS, and more. UPLOAD_* is the upload contract. The variables of
a backup reach only the dump container, never the upload container.
Cloud SDKs read endpoint, proxy, and configuration variables from the
environment, and the author of a backup must not change where the dump
goes.

In the spec.backup.dump of the cluster, no name is reserved, and the
variables reach every container. The cluster owner sets the connection
policy, PGSSLMODE included. The same holds for the spec.pod of a
DatabaseBackup and of a DatabaseRestore.

Unlike the extraEnv of a workload, this list is atomic. One field
manager owns the whole list, because no extension adds entries to a
dump pod.`,anchor:`#dumppodspec`},"spec.pod.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources of the dump pod. In the
spec.dump of a LogicalBackupRDBMS, every source needs a prefix that
cannot make a PG* or UPLOAD_* name. The writer of the referenced object
chooses its keys. As with ExtraEnv, the sources of a
backup reach only the dump container. The block of the cluster and the
spec.pod of a DatabaseBackup or a DatabaseRestore need no prefix, and
their sources reach every container.`,anchor:`#dumppodspec`},"spec.pod.podAnnotations":{description:`PodAnnotations are extra annotations of the dump pod. A service mesh
sidecar keeps running after the dump finishes, and the Job does not
complete. Set the injection annotation of the mesh to false here.`,anchor:`#dumppodspec`},"spec.pod.podLabels":{description:`PodLabels are extra labels of the dump pod.`,anchor:`#dumppodspec`},"spec.pod.resources":{description:`Resources are the CPU and memory of the dump pod.`,anchor:`#dumppodspec`},"spec.pod.scheduling":{description:`Scheduling holds the scheduling constraints of the dump pod. When set,
it replaces the block of a preset, with no merge.`,anchor:`#dumppodspec`},"spec.pod.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.pod.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.pod.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.pod.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.pod.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.pod.scratchVolume":{description:`ScratchVolume is where the pod writes the dump before the upload. When
set, it replaces the block of a preset, with no merge. The dump pod
runs with fsGroup 999, the postgres group. Thus pg_dump can write to a
volume that a storage class gives with the root owner.`,anchor:`#dumppodspec`},"spec.pod.scratchVolume.sizeLimit":{description:`SizeLimit is the size of the emptyDir that holds the dump. Set it to
the size the dump needs, with room to spare.`,anchor:`#scratchvolumespec`},"spec.pod.scratchVolume.storageClassName":{description:`StorageClassName makes the scratch volume a PersistentVolumeClaim of
this class, not an emptyDir. Use it when the dump is larger than the
ephemeral storage of a node.`,anchor:`#scratchvolumespec`},"spec.postgresImage":{description:`PostgresImage is the full image reference of the dump container. Empty
means postgres:<major>, with the major version that the
DatabaseServerConfig reports. Set it in an air-gapped installation.
Whoever can create a DatabaseBackup chooses the program that runs with
the database credentials. Give that right only to a person who can
create pods in the namespace.`,anchor:`#databasebackupspec`},"spec.serviceAccountName":{description:`ServiceAccountName is the ServiceAccount that the pod of the backup runs
under. Empty means the default ServiceAccount of the namespace. A bucket
with workload identity needs an account that the identity is bound to.
Whoever can create a DatabaseBackup can run a pod under any account of
the namespace. Give that right only to a person who can create pods
there.`,anchor:`#databasebackupspec`},"spec.storageRef":{description:`StorageRef is the ObjectStorageConfig of the bucket that receives the
dump, in the namespace of the backup.`,anchor:`#databasebackupspec`},status:{description:`status defines the observed state of the backup`,anchor:`#databasebackup`},"status.bucketLocation":{description:`BucketLocation is the storage type, the bucket, the base path, and the
endpoint of the ObjectStorageConfig at the start. On deletion, the
operator removes the dump only while the contract still points there.`,anchor:`#databasebackupstatus`},"status.bucketRef":{description:`BucketRef is the ObjectStorageConfig that the dump went to. On deletion,
the operator removes the dump through this contract.`,anchor:`#databasebackupstatus`},"status.completionTime":{description:`CompletionTime is when the backup reached a final phase.`,anchor:`#databasebackupstatus`},"status.conditions":{description:`Conditions hold the Ready condition. Its reasons are Progressing,
Completed, Failed, InvalidReference, MissingSecret, MissingCredentials,
and DatabaseBusy.`,anchor:`#databasebackupstatus`},"status.database":{description:`Database is the logical database that the backup dumps, as it was at the
start.`,anchor:`#databasebackupstatus`},"status.database.host":{description:`Host is the host of the server.`,anchor:`#recordeddatabase`},"status.database.name":{description:`Name is the name of the logical database.`,anchor:`#recordeddatabase`},"status.database.port":{description:`Port is the port of the server.`,anchor:`#recordeddatabase`},"status.database.server":{description:`Server is the name of the DatabaseServerConfig.`,anchor:`#recordeddatabase`},"status.database.serverVersion":{description:`ServerVersion is the major version of the server. The pod runs client
tools of this major.`,anchor:`#recordeddatabase`},"status.failureMessage":{description:`FailureMessage tells why the backup failed. The Ready condition has the
same message.`,anchor:`#databasebackupstatus`},"status.firstFailedAt":{description:`FirstFailedAt is when a dependency of the running backup first stopped
resolving. After 10 minutes the backup fails. It clears when the
dependency recovers.`,anchor:`#databasebackupstatus`},"status.jobName":{description:`JobName is the Job that dumps and uploads the database, while the Job
exists. The operator removes the Job of a completed backup and clears
the name. A failed Job stays until the backup is deleted.`,anchor:`#databasebackupstatus`},"status.objectKey":{description:`ObjectKey is the key of the dump in the bucket:
<basePath>/<namespace>/_databases/<databaseConfigRef>/<uid>/database.dump.
The uid is the UID of this backup.`,anchor:`#databasebackupstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#databasebackupstatus`},"status.phase":{description:`Phase is the phase of the backup. Completed and Failed are final.`,anchor:`#databasebackupstatus`}},DatabaseConfig:{spec:{description:`spec defines the desired state of DatabaseConfig`,anchor:`#databaseconfig`},"spec.backupCredentialsSecretRef":{description:`BackupCredentialsSecretRef names a separate user with the privileges
to dump the database. Backups use this user. A restore uses the
application user of CredentialsSecretRef.`,anchor:`#databaseconfigspec`},"spec.backupCredentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.backupCredentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.backupCredentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.credentialsSecretRef":{description:`CredentialsSecretRef names an application user with read and write
access to the database.`,anchor:`#databaseconfigspec`},"spec.credentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.credentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.credentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.databaseName":{description:`DatabaseName is the name of the logical database on the server.`,anchor:`#databaseconfigspec`},"spec.serverRef":{description:`ServerRef names the DatabaseServerConfig of the server that holds this
database.`,anchor:`#databaseconfigspec`},status:{description:`status defines the observed state of DatabaseConfig`,anchor:`#databaseconfig`},"status.conditions":{description:`Conditions represent the current validation state. The Ready condition
has the reasons Healthy, InvalidReference, or MissingSecret.`,anchor:`#databaseconfigstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#databaseconfigstatus`}},DatabaseRestore:{spec:{description:`spec names the database and the dump. It is immutable. A restore runs
one time. To try again, create a new resource.`,anchor:`#databaserestore`},"spec.databaseConfigRef":{description:`DatabaseConfigRef is the DatabaseConfig of the logical database to
restore into, in the namespace of the restore. The restore connects as
the user of its credentialsSecretRef, because only the owner of a table
can drop it.`,anchor:`#databaserestorespec`},"spec.pod":{description:`Pod shapes the pod of the restore: resources, scratch volume,
scheduling, labels, annotations, and the deadline. Its extraEnv and
extraEnvFrom reach every container of the pod.`,anchor:`#databaserestorespec`},"spec.pod.activeDeadlineSeconds":{description:`ActiveDeadlineSeconds is the number of seconds that the dump Job can
run before it fails, counted from its start. When the dump block that
applies does not set it, the Job gets 86400 (24 hours). In the block of
the cluster, an unset value takes the value of the preset. The
spec.dump of a LogicalBackupRDBMS replaces the block of the cluster, so
an unset value there gives 86400, not the value of the cluster. An unset
value in the spec.pod of a DatabaseBackup or a DatabaseRestore also
gives 86400.

The default is large, so that a very large dump can complete. The Job
always has a deadline. A pod that cannot start uses no retry, so
without a deadline a broken Job stays active for the life of the
backup. A lower value fails a stuck dump sooner. A higher value gives a
long dump the time that it needs.`,anchor:`#dumppodspec`},"spec.pod.extraEnv":{description:`ExtraEnv are extra environment variables of the dump pod.

In the spec.dump of a LogicalBackupRDBMS, every name that starts with
PG or UPLOAD_ is reserved, and the API server refuses it. A PG* name is
connection policy, because libpq reads PGHOSTADDR, PGSERVICE,
PGOPTIONS, and more. UPLOAD_* is the upload contract. The variables of
a backup reach only the dump container, never the upload container.
Cloud SDKs read endpoint, proxy, and configuration variables from the
environment, and the author of a backup must not change where the dump
goes.

In the spec.backup.dump of the cluster, no name is reserved, and the
variables reach every container. The cluster owner sets the connection
policy, PGSSLMODE included. The same holds for the spec.pod of a
DatabaseBackup and of a DatabaseRestore.

Unlike the extraEnv of a workload, this list is atomic. One field
manager owns the whole list, because no extension adds entries to a
dump pod.`,anchor:`#dumppodspec`},"spec.pod.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources of the dump pod. In the
spec.dump of a LogicalBackupRDBMS, every source needs a prefix that
cannot make a PG* or UPLOAD_* name. The writer of the referenced object
chooses its keys. As with ExtraEnv, the sources of a
backup reach only the dump container. The block of the cluster and the
spec.pod of a DatabaseBackup or a DatabaseRestore need no prefix, and
their sources reach every container.`,anchor:`#dumppodspec`},"spec.pod.podAnnotations":{description:`PodAnnotations are extra annotations of the dump pod. A service mesh
sidecar keeps running after the dump finishes, and the Job does not
complete. Set the injection annotation of the mesh to false here.`,anchor:`#dumppodspec`},"spec.pod.podLabels":{description:`PodLabels are extra labels of the dump pod.`,anchor:`#dumppodspec`},"spec.pod.resources":{description:`Resources are the CPU and memory of the dump pod.`,anchor:`#dumppodspec`},"spec.pod.scheduling":{description:`Scheduling holds the scheduling constraints of the dump pod. When set,
it replaces the block of a preset, with no merge.`,anchor:`#dumppodspec`},"spec.pod.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.pod.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.pod.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.pod.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.pod.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.pod.scratchVolume":{description:`ScratchVolume is where the pod writes the dump before the upload. When
set, it replaces the block of a preset, with no merge. The dump pod
runs with fsGroup 999, the postgres group. Thus pg_dump can write to a
volume that a storage class gives with the root owner.`,anchor:`#dumppodspec`},"spec.pod.scratchVolume.sizeLimit":{description:`SizeLimit is the size of the emptyDir that holds the dump. Set it to
the size the dump needs, with room to spare.`,anchor:`#scratchvolumespec`},"spec.pod.scratchVolume.storageClassName":{description:`StorageClassName makes the scratch volume a PersistentVolumeClaim of
this class, not an emptyDir. Use it when the dump is larger than the
ephemeral storage of a node.`,anchor:`#scratchvolumespec`},"spec.postgresImage":{description:`PostgresImage is the full image reference of the containers that run
psql and pg_restore. Empty means postgres:<major>, with the major
version that the DatabaseServerConfig reports. Whoever can create a
DatabaseRestore chooses the program that runs with the database
credentials. Give that right only to a person who can create pods in
the namespace.`,anchor:`#databaserestorespec`},"spec.serviceAccountName":{description:`ServiceAccountName is the ServiceAccount that the pod of the restore
runs under. Empty means the default ServiceAccount of the namespace. A
bucket with workload identity needs an account that the identity is
bound to. Whoever can create a DatabaseRestore can run a pod under any
account of the namespace. Give that right only to a person who can
create pods there.`,anchor:`#databaserestorespec`},"spec.source":{description:`Source is the dump to restore.`,anchor:`#databaserestorespec`},"spec.source.backupRef":{description:`BackupRef names a Completed DatabaseBackup in the namespace of the
restore. The restore reads its dump through the ObjectStorageConfig that
the backup wrote to.`,anchor:`#databaserestoresource`},"spec.source.backupRef.name":{description:`Name is the name of the backup, in the namespace of this restore.`,anchor:`#logicalbackupref`},"spec.source.object":{description:`Object names a dump in a bucket directly. It is the way back when the
DatabaseBackup is gone and only the bucket holds the dump, as after the
loss of a Kubernetes cluster.`,anchor:`#databaserestoresource`},"spec.source.object.key":{description:`Key is the full key of the dump in the bucket, as the status.objectKey
of its DatabaseBackup gave it.`,anchor:`#databasedumpobject`},"spec.source.object.storageRef":{description:`StorageRef is the ObjectStorageConfig of the bucket that holds the dump,
in the namespace of the restore.`,anchor:`#databasedumpobject`},status:{description:`status defines the observed state of the restore`,anchor:`#databaserestore`},"status.backupUID":{description:`BackupUID is the UID of the DatabaseBackup of source.backupRef at the
start. A backup that is deleted and created again under the same name
is another backup, and the restore does not read it.`,anchor:`#databaserestorestatus`},"status.bucketLocation":{description:`BucketLocation is the storage type, the bucket, the base path, and the
endpoint of the ObjectStorageConfig at the start. The restore reads the
dump only while the contract still points there.`,anchor:`#databaserestorestatus`},"status.bucketRef":{description:`BucketRef is the ObjectStorageConfig that holds the dump.`,anchor:`#databaserestorestatus`},"status.completionTime":{description:`CompletionTime is when the restore reached a final phase.`,anchor:`#databaserestorestatus`},"status.conditions":{description:`Conditions hold the Ready condition. Its reasons are Progressing,
Completed, Failed, InvalidReference, MissingSecret, MissingCredentials,
and DatabaseBusy.`,anchor:`#databaserestorestatus`},"status.database":{description:`Database is the logical database that the restore writes, as it was at
the start.`,anchor:`#databaserestorestatus`},"status.database.host":{description:`Host is the host of the server.`,anchor:`#recordeddatabase`},"status.database.name":{description:`Name is the name of the logical database.`,anchor:`#recordeddatabase`},"status.database.port":{description:`Port is the port of the server.`,anchor:`#recordeddatabase`},"status.database.server":{description:`Server is the name of the DatabaseServerConfig.`,anchor:`#recordeddatabase`},"status.database.serverVersion":{description:`ServerVersion is the major version of the server. The pod runs client
tools of this major.`,anchor:`#recordeddatabase`},"status.failureMessage":{description:`FailureMessage tells why the restore failed. The Ready condition has
the same message.`,anchor:`#databaserestorestatus`},"status.firstFailedAt":{description:`FirstFailedAt is when a dependency of the running restore first stopped
resolving. After 10 minutes the restore fails. It clears when the
dependency recovers.`,anchor:`#databaserestorestatus`},"status.jobName":{description:`JobName is the Job that downloads the dump and runs pg_restore. A Job
that ends on its own stays until the restore is deleted, so its logs stay
available. A restore that fails while its Job runs deletes the Job.`,anchor:`#databaserestorestatus`},"status.objectKey":{description:`ObjectKey is the key of the dump that the restore reads.`,anchor:`#databaserestorestatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#databaserestorestatus`},"status.phase":{description:`Phase is the phase of the restore. Completed and Failed are final.`,anchor:`#databaserestorestatus`}},DatabaseServer:{spec:{description:`spec defines the desired state of DatabaseServer`,anchor:`#databaseserver`},"spec.backupStorage":{description:`BackupStorage names the bucket that a class uses for the backups of the
server. A class that keeps its own backups lists this field in
status.ignoredFields. The class cloudnative-pg needs it for pitr: a
server with pitr and no backupStorage is not Ready, with the reason
BackupStorageMissing.`,anchor:`#databaseserverspec`},"spec.backupStorage.objectStorageRef":{description:`ObjectStorageRef names an ObjectStorageConfig in the namespace of the
server. The server writes under a prefix of that bucket that only this
server uses.`,anchor:`#serverbackupstorage`},"spec.class":{description:`Class names the cluster-scoped DatabaseServerClass of the server. The
controller that the class names provides the server. Class cannot
change after the server is created.`,anchor:`#databaseserverspec`},"spec.databaseServerConfig":{description:`DatabaseServerConfig names the DatabaseServerConfig that the server
publishes in its namespace. It holds the endpoint, the admin
credentials, and the point-in-time recovery capability of the server.`,anchor:`#databaseserverspec`},"spec.identity":{description:`Identity is the identity of the workloads of the server.`,anchor:`#databaseserverspec`},"spec.identity.serviceAccountAnnotations":{description:`ServiceAccountAnnotations are set on that ServiceAccount. Usually these
are workload-identity annotations (IRSA, GCP Workload Identity, and
more) that give the workloads access to cloud resources. An annotation
set here wins over an annotation that the server adds with the same key.`,anchor:`#serveridentity`},"spec.identity.serviceAccountName":{description:`ServiceAccountName is the ServiceAccount of the workloads of the server.
A class that runs pods creates it and runs each pod under it. The
server takes over an existing ServiceAccount of that name that no other
owner controls, and Kubernetes deletes the account with the server. When
unset, the class chooses the name. It cannot be added, changed, or
removed after the server is created.`,anchor:`#serveridentity`},"spec.instances":{description:`Instances is the number of database instances. Defaults to 1. One
instance has no failover. If its node goes away, the server is down
until the volume is attached again.`,anchor:`#databaseserverspec`},"spec.managementReleaseRef":{description:`ManagementReleaseRef names the CamundaManagementRelease that supplies the initial
PostgreSQL major when version is absent. The server ignores the release after selection.`,anchor:`#databaseserverspec`},"spec.parameters":{description:`Parameters are PostgreSQL parameters, by name, such as max_connections
or work_mem. The settings of the class can give defaults. A value here
wins over the class default of the same name, one parameter at a time.

The API server refuses a name that the operator or the provider sets
itself, such as port, wal_level, archive_mode, or the recovery_target
names. It also refuses each name that starts with cnpg. The limit of 64
is for this field, and the class defaults have a limit of their own.

A name holds only lower-case letters, digits, and _, with at most one
dot, and starts with a letter or _, also after the dot. A value must not
hold a control character, such as a line break, or a backslash. The server runs without a parameter that breaks
these rules, and without one that the provider or PostgreSQL refuses.
ParametersReady reports each of these parameters, and the other
parameters still apply.

A change of some parameters restarts the instances. A server with one
instance is down during the restart. A class that cannot set parameters
lists this field in status.ignoredFields.`,anchor:`#databaseserverspec`},"spec.pitr":{description:`PITR asks for point-in-time recovery. Without it, no point-in-time
restore can reach the server, and its contract publishes
pitr.enabled false.`,anchor:`#databaseserverspec`},"spec.pitr.retentionDays":{description:`RetentionDays is how far into the past a restore can reach. The
contract of the server publishes the same value.

The maximum is 36500 days, which is a hundred years. The operator counts
the reachable window in nanoseconds, and that count overflows at about
292 years. The maximum stays well below that limit.`,anchor:`#databaseserverpitr`},"spec.releaseRef":{description:`ReleaseRef names the cluster-scoped CamundaRelease that supplies the initial
PostgreSQL major when version is absent. The server ignores the release after selection.`,anchor:`#databaseserverspec`},"spec.size":{description:`Size is the size of each database instance. A class reads one form of
it. A class that runs the database in pods reads size.resources. A class
that orders a managed database reads size.instanceClass. A server that
lacks the form of its class is not Ready, with the reason
SizeFormMissing. An amount must not be negative, and a limit must not be
less than its request.`,anchor:`#databaseserverspec`},"spec.size.instanceClass":{description:`InstanceClass is the instance type of a managed service, as the cloud
provider names it, for example db.t4g.medium.`,anchor:`#serversize`},"spec.size.resources":{description:`Resources are the CPU and memory of each instance of the server.`,anchor:`#serversize`},"spec.size.resources.limits":{description:`Limits are the most CPU and memory that each instance can use.`,anchor:`#serverresources`},"spec.size.resources.limits.cpu":{description:`CPU is an amount of CPU, for example 500m or 2.`,anchor:`#cpuandmemory`},"spec.size.resources.limits.memory":{description:`Memory is an amount of memory, for example 2Gi.`,anchor:`#cpuandmemory`},"spec.size.resources.requests":{description:`Requests are the CPU and memory that the scheduler keeps free for each
instance.`,anchor:`#serverresources`},"spec.size.resources.requests.cpu":{description:`CPU is an amount of CPU, for example 500m or 2.`,anchor:`#cpuandmemory`},"spec.size.resources.requests.memory":{description:`Memory is an amount of memory, for example 2Gi.`,anchor:`#cpuandmemory`},"spec.storage":{description:`Storage is the storage of each database instance. A managed database
can run without it. Storage cannot be removed once set.`,anchor:`#databaseserverspec`},"spec.storage.className":{description:`ClassName is the StorageClass of the data volumes. When unset, the class
of the server chooses the StorageClass. ClassName cannot change once
set.`,anchor:`#serverstorage`},"spec.storage.encryption":{description:`Encryption is the key that encrypts the data at rest, for a class that
can use a key of its own. Encryption cannot change once set.`,anchor:`#serverstorage`},"spec.storage.encryption.keyRef":{description:`KeyRef names the key, as the class of the server reads it, for example
the ARN of a key in AWS KMS.`,anchor:`#serverstorageencryption`},"spec.storage.size":{description:`Size is the size of the data volume of each instance. A class that runs
the server in pods needs it. A server of such a class without it is not
Ready, with the reason StorageSizeMissing.

Size can be added later. Once set, it cannot decrease and cannot be
removed, because a data volume cannot become smaller in place.`,anchor:`#serverstorage`},"spec.suspend":{description:`Suspend stops the database instances and keeps their data. Defaults to
false. When you set the field back to false, the instances start again
on the same data.`,anchor:`#databaseserverspec`},"spec.version":{description:`Version sets the initial PostgreSQL major, such as "17". It overrides either
release. A new server needs this field unless a release supplies the major.
The server refuses a major below 14, even from a release. This is the lowest
major that the supported Camunda minors allow. A CamundaCluster refuses a
server below the minimum for its minor. Camunda 8.10 needs PostgreSQL 15 or later.

The server saves the choice before it creates storage. You can then omit
this field. Later edits cannot change the major. A conflicting version gives the Ready reason
VersionChangeRefused. Remove it or set it to the current major.
Reapplying the original manifest leaves the current major in use.`,anchor:`#databaseserverspec`},status:{description:`status defines the observed state of DatabaseServer`,anchor:`#databaseserver`},"status.conditions":{description:`Conditions represent the current state. Ready holds the reason of a
failed check (ClassNotAccepted, SizeFormMissing, StorageSizeMissing,
BackupStorageMissing, InvalidReference, and more), or the state of the
server. A class controller can report more condition types. The class
cloudnative-pg reports ClusterReady, ArchiveReady, ContractReady,
MonitoringReady, and ParametersReady.`,anchor:`#databaseserverstatus`},"status.ignoredFields":{description:`IgnoredFields lists each field of the spec that is set and that the
class of the server does not use. Each entry is a path from spec, for
example size.instanceClass.`,anchor:`#databaseserverstatus`},"status.initialVersion":{description:`InitialVersion is the PostgreSQL major that the class controller saved before
provisioning. It stays the same even if the running major changes.`,anchor:`#databaseserverstatus`},"status.initialVersionExplicit":{description:`InitialVersionExplicit is true if spec.version supplied initialVersion.
Otherwise the server took the initial major from a release.`,anchor:`#databaseserverstatus`},"status.objectStorageRefs":{description:`ObjectStorageRefs lists the ObjectStorageConfigs, in the namespace of
the server, whose buckets hold backups of the server. A bucket stays
listed after spec.backupStorage moves away from it, because it still
holds the backups that the server wrote there.`,anchor:`#databaseserverstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the controller of the
class processed.`,anchor:`#databaseserverstatus`},"status.parameters":{description:`Parameters are the PostgreSQL parameters that the controller of the
class gives to its provider. They are the class defaults with
spec.parameters over them, without the names that ParametersReady reports
as refused or not applied. It can hold more names than spec.parameters.`,anchor:`#databaseserverstatus`},"status.provider":{description:`Provider is the state that the controller of the class keeps for the
server. Only that controller writes and reads it. Its keys are not part
of the API, and no other reader can depend on them.`,anchor:`#databaseserverstatus`},"status.reachableFrom":{description:`ReachableFrom is the start of the latest span in which a point-in-time
restore of the server can reach points without a break. reachableUntil
is the end of this span. A restore can reach some older points too, but
a gap lies between those and this span. A restore also cannot reach a
point older than spec.pitr.retentionDays. It is unset while no backup
can serve a restore.`,anchor:`#databaseserverstatus`},"status.reachableUntil":{description:`ReachableUntil is the end of the span that starts at reachableFrom. A
point-in-time restore of the server can reach only points before it.
It is unset when a restore can reach every point up to now. It is set,
for example, while the uploads of the backups fail, or after the backups
move back to an earlier location. It is also unset while reachableFrom
is unset.`,anchor:`#databaseserverstatus`},"status.recovery":{description:`Recovery is the recovery request that the server works on now, or the
last one it answered. The answer itself is published on the contract,
in spec.pitr.lastRecovery.`,anchor:`#databaseserverstatus`},"status.recovery.completedAt":{description:`CompletedAt is when the server answered the request. It is unset while
the recovery runs.`,anchor:`#databaseserverrecoverystatus`},"status.recovery.contract":{description:`Contract is the DatabaseServerConfig that carried the request. The
server answers on that contract. Until it answers, it does not change
the contract that it publishes.`,anchor:`#databaseserverrecoverystatus`},"status.recovery.message":{description:`Message is the message that the server published with Result.`,anchor:`#databaseserverrecoverystatus`},"status.recovery.requestID":{description:`RequestID is the requestID of the request, as the contract carries it.`,anchor:`#databaseserverrecoverystatus`},"status.recovery.requestedBy":{description:`RequestedBy is the requestedBy of the request, as the contract carries
it.`,anchor:`#databaseserverrecoverystatus`},"status.recovery.result":{description:`Result is the result that the server published for the request. It is
unset while the recovery runs.`,anchor:`#databaseserverrecoverystatus`},"status.recovery.startedAt":{description:`StartedAt is when the server took the request. The server waits up to
five minutes from this time for the archive to hold the requested
point.`,anchor:`#databaseserverrecoverystatus`},"status.recovery.targetTime":{description:`TargetTime is the targetTime of the request, as the contract carries it.`,anchor:`#databaseserverrecoverystatus`},"status.version":{description:`Version is the last PostgreSQL major that the provider confirmed for the data
directory. It stays empty until the first observation and survives suspension.`,anchor:`#databaseserverstatus`}},DatabaseServerClass:{spec:{description:`spec defines the desired state of DatabaseServerClass`,anchor:`#databaseserverclass`},"spec.controller":{description:`Controller names the controller that serves the database servers of
this class, as a name with a domain prefix, for example
camunda.io/cloudnative-pg. The operator serves the class
camunda.io/cloudnative-pg. A class that no controller serves gets no
status. Controller cannot change after the class is created.`,anchor:`#databaseserverclassspec`},"spec.parametersRef":{description:`ParametersRef names a cluster-scoped object that holds the settings of
the controller for this class. Its kind depends on the controller. The
class camunda.io/cloudnative-pg reads a CloudNativePGSettings of
providers.camunda.io. When the object is missing, or is of a kind that
the controller does not read, Accepted is False with the reason
InvalidParameters.`,anchor:`#databaseserverclassspec`},"spec.parametersRef.group":{description:`Group is the API group of the settings object, for example
providers.camunda.io.`,anchor:`#classparametersref`},"spec.parametersRef.kind":{description:`Kind is the kind of the settings object, for example
CloudNativePGSettings.`,anchor:`#classparametersref`},"spec.parametersRef.name":{description:`Name is the name of the settings object.`,anchor:`#classparametersref`},"spec.sizes":{description:`Sizes are the sizes that the class offers. Each entry has a name, a
description, and a size. A tool such as the fleet manager copies the
values of an offer into a new server. A server does not keep the name
of the offer, so a change to an offer changes no server. A class
without sizes offers free input. A class offers at most 32 sizes.

An amount of an offer must not be negative, and a limit must not be
less than its request. When an offer breaks one of these rules,
Accepted is False with the reason InvalidSizes. The message names the
offer, the resource, and the amount. The servers of the class do not
read the offers, so they keep running.`,anchor:`#databaseserverclassspec`},"spec.sizes.description":{description:`Description tells a person what the offer is for, for example "For
development".`,anchor:`#serversizeoffer`},"spec.sizes.name":{description:`Name identifies the offer in the class, for example small.`,anchor:`#serversizeoffer`},"spec.sizes.size":{description:`Size is the size that the offer gives a server.`,anchor:`#serversizeoffer`},"spec.sizes.size.instanceClass":{description:`InstanceClass is the instance type of a managed service, as the cloud
provider names it, for example db.t4g.medium.`,anchor:`#serversize`},"spec.sizes.size.resources":{description:`Resources are the CPU and memory of each instance of the server.`,anchor:`#serversize`},"spec.sizes.size.resources.limits":{description:`Limits are the most CPU and memory that each instance can use.`,anchor:`#serverresources`},"spec.sizes.size.resources.limits.cpu":{description:`CPU is an amount of CPU, for example 500m or 2.`,anchor:`#cpuandmemory`},"spec.sizes.size.resources.limits.memory":{description:`Memory is an amount of memory, for example 2Gi.`,anchor:`#cpuandmemory`},"spec.sizes.size.resources.requests":{description:`Requests are the CPU and memory that the scheduler keeps free for each
instance.`,anchor:`#serverresources`},"spec.sizes.size.resources.requests.cpu":{description:`CPU is an amount of CPU, for example 500m or 2.`,anchor:`#cpuandmemory`},"spec.sizes.size.resources.requests.memory":{description:`Memory is an amount of memory, for example 2Gi.`,anchor:`#cpuandmemory`},status:{description:`status defines the observed state of DatabaseServerClass`,anchor:`#databaseserverclass`},"status.conditions":{description:`Conditions represent the current state of the class. The Accepted
condition has the reasons Accepted, InvalidParameters, and InvalidSizes.`,anchor:`#databaseserverclassstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the controller of the
class processed.`,anchor:`#databaseserverclassstatus`}},DatabaseServerConfig:{spec:{description:`spec defines the desired state of DatabaseServerConfig`,anchor:`#databaseserverconfig`},"spec.adminCredentialsSecretRef":{description:`AdminCredentialsSecretRef names an admin user that can create databases
and roles. The operator uses it to probe the server and to create the
database and the roles of a Database. The Secret is in the namespace of
this contract.`,anchor:`#databaseserverconfigspec`},"spec.adminCredentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.adminCredentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.adminCredentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.caSecretRef":{description:`CASecretRef names a Secret and key in this namespace with one or more
public certificate authority (CA) certificates in PEM format. Supply it
for an external server. Keep private keys out of the bundle.
A managed server sets this field to null when it loses trust in its CA.
Without this reference the contract reports Ready=False.`,anchor:`#databaseserverconfigspec`},"spec.caSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.caSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.engine":{description:`Engine is the database engine of the server. See DatabaseEngine for
the accepted values.`,anchor:`#databaseserverconfigspec`},"spec.host":{description:`Host is the host name or the address of the server.`,anchor:`#databaseserverconfigspec`},"spec.pitr":{description:`PITR declares the point-in-time recovery capability of the server.`,anchor:`#databaseserverconfigspec`},"spec.pitr.enabled":{description:`Enabled reports whether the server performs continuous WAL archiving.`,anchor:`#pitrcapability`},"spec.pitr.lastRecovery":{description:`LastRecovery is how the last recovery request ended. It is unset until
the first answer. The answer to each later request replaces it.`,anchor:`#pitrcapability`},"spec.pitr.lastRecovery.completedAt":{description:`CompletedAt is when the request ended.`,anchor:`#recoveryoutcome`},"spec.pitr.lastRecovery.message":{description:`Message says what happened. It is empty for a result of Completed.`,anchor:`#recoveryoutcome`},"spec.pitr.lastRecovery.requestID":{description:`RequestID is the requestID of the request that this outcome answers.`,anchor:`#recoveryoutcome`},"spec.pitr.lastRecovery.requestedBy":{description:`RequestedBy is the requestedBy of the request that this outcome
answers.`,anchor:`#recoveryoutcome`},"spec.pitr.lastRecovery.result":{description:`Result is how the request ended. See RecoveryResult for the values.`,anchor:`#recoveryoutcome`},"spec.pitr.lastRecovery.targetTime":{description:`TargetTime is the targetTime of the request that this outcome answers,
in the same form as in the request. Thus a consumer can compare the
two as text.`,anchor:`#recoveryoutcome`},"spec.pitr.recovery":{description:`Recovery says who rolls the server back to a point in time. Defaults to
external. The value operator means that the publisher of this contract
answers spec.recovery. It requires enabled: true. The value external
means that nobody answers, and you roll the server back manually.`,anchor:`#pitrcapability`},"spec.pitr.retentionPeriodDays":{description:`RetentionPeriodDays is how many days into the past a point-in-time
restore can go. Required when enabled is true.

The maximum is 36500 days, which is a hundred years. A reader counts
the reachable window in nanoseconds, and that count overflows at about
292 years. The maximum stays well below that limit.`,anchor:`#pitrcapability`},"spec.port":{description:`Port is the port of the server.`,anchor:`#databaseserverconfigspec`},"spec.recovery":{description:`Recovery asks for a rollback of the server to a point in time. A
consumer writes it. The answer is in pitr.lastRecovery, only when
pitr.recovery is operator. The request stays on the contract after the
answer, as the record of the last request.`,anchor:`#databaseserverconfigspec`},"spec.recovery.requestID":{description:`RequestID identifies this request, and only this one. A controller sets
the uid of the resource that asks. A manual request can use any UUID.
Two requests can name the same resource and the same point. The
RequestID tells them apart. A resource that is deleted and created
again with the same name is another requester. The answer to the first
request says nothing about the state that the second requester asks
for.`,anchor:`#recoveryrequest`},"spec.recovery.requestedBy":{description:`RequestedBy is the namespace and the name of the resource that asks, as
"<namespace>/<name>". It comes back in pitr.lastRecovery. Thus the
requester can find its own answer.`,anchor:`#recoveryrequest`},"spec.recovery.targetTime":{description:`TargetTime is the point to roll back to, as RFC 3339 with a zone, for
example 2026-08-20T14:30:00Z. The API server refuses a timestamp
without a zone. PostgreSQL reads such a timestamp as the local time of
the server, which can be a different point from the one that the
writer intended.`,anchor:`#recoveryrequest`},status:{description:`status defines the observed state of DatabaseServerConfig`,anchor:`#databaseserverconfig`},"status.conditions":{description:`Conditions represent the current validation state. The Ready condition
has the reasons Healthy, InvalidReference, MissingSecret, or ConnectionFailed.`,anchor:`#databaseserverconfigstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#databaseserverconfigstatus`},"status.probedAt":{description:`ProbedAt is when the operator last reached the server and read
ServerVersion and SystemIdentifier. The operator probes the server
again when this is older than the probe interval, or when the admin
credentials Secret changed. Between probes, it does not change.

A change to the endpoint or to adminCredentialsSecretRef clears this
field, and also ServerVersion, SystemIdentifier, ProbedEndpoint,
ProbedSecretName, ProbedSecretKeys, and ProbedSecretVersion. These
fields describe the server of the old spec. A change to another field,
for example a recovery request, does not clear them, because it cannot
move the server.`,anchor:`#databaseserverconfigstatus`},"status.probedEndpoint":{description:`ProbedEndpoint is the host and the port that the last probe reached, as
"<host>:<port>". With it, the operator knows whether a spec change
moves the server.`,anchor:`#databaseserverconfigstatus`},"status.probedSecretKeys":{description:`ProbedSecretKeys are the keys of that Secret that the last probe read,
as "<usernameKey>/<passwordKey>". One Secret can hold the credentials
of more than one user, so the keys identify the user.`,anchor:`#databaseserverconfigstatus`},"status.probedSecretName":{description:`ProbedSecretName is the admin credentials Secret that the last probe
read. When the spec names another Secret, the operator clears the
record of the probe.`,anchor:`#databaseserverconfigstatus`},"status.probedSecretVersion":{description:`ProbedSecretVersion is the resourceVersion of the admin credentials
Secret that the last probe used. When the Secret changes, the operator
probes again before the interval ends, so it validates new credentials
quickly.`,anchor:`#databaseserverconfigstatus`},"status.serverVersion":{description:`ServerVersion is the major version that the server reported the last
time that the operator reached it, for example "17". A dump of a
database on this server uses client tools of this major version. Thus
a backup waits until the operator publishes it.`,anchor:`#databaseserverconfigstatus`},"status.systemIdentifier":{description:`SystemIdentifier is the identity of the PostgreSQL instance behind this
endpoint, as the server reported it on the last probe. It identifies
the server itself. Thus two contracts that describe one server with
different hosts publish the same value. The operator uses it to keep
each logical database unique. A change to the endpoint or to
adminCredentialsSecretRef clears it.`,anchor:`#databaseserverconfigstatus`}},LogicalBackupRDBMS:{spec:{description:`spec defines the desired state of LogicalBackupRDBMS`,anchor:`#logicalbackuprdbms`},"spec.clusterRef":{description:`ClusterRef references the CamundaCluster to back up. The cluster must
store its data in a relational database and have a backupStorageRef.`,anchor:`#logicalbackuprdbmsspec`},"spec.clusterRef.name":{description:`Name is the name of the CamundaCluster, in the namespace of this
object.`,anchor:`#clusterref`},"spec.dump":{description:`Dump replaces all the pod settings of the spec.backup.dump block of
the cluster for this backup. When unset, the settings of the cluster
apply. The two never merge. The image of the dump is not one of these
settings. The Job runs under the ServiceAccount of the cluster, so the
image always comes from the block of the cluster.

The environment has limits too. The extraEnv of a backup cannot set a
name that starts with PG or UPLOAD_, and the API server refuses such a
name. Every extraEnvFrom source needs a prefix that cannot make such a
name. libpq prefers PGHOSTADDR over the PGHOST of the Job. Without the
limit, a source can send the dump, with the credentials of the Job, to
another host. The API server accepts a source without a safe prefix.
The backup then stays Pending with reason InvalidReference, and its
dump never starts.

The environment of this block reaches only the dump container, never
the upload container. Cloud SDKs read endpoint, proxy, and
configuration variables from the environment, and a backup must not
change where its dump goes. The block of the cluster has no prefix
limit, and its environment reaches every container.`,anchor:`#logicalbackuprdbmsspec`},"spec.dump.activeDeadlineSeconds":{description:`ActiveDeadlineSeconds is the number of seconds that the dump Job can
run before it fails, counted from its start. When the dump block that
applies does not set it, the Job gets 86400 (24 hours). In the block of
the cluster, an unset value takes the value of the preset. The
spec.dump of a LogicalBackupRDBMS replaces the block of the cluster, so
an unset value there gives 86400, not the value of the cluster. An unset
value in the spec.pod of a DatabaseBackup or a DatabaseRestore also
gives 86400.

The default is large, so that a very large dump can complete. The Job
always has a deadline. A pod that cannot start uses no retry, so
without a deadline a broken Job stays active for the life of the
backup. A lower value fails a stuck dump sooner. A higher value gives a
long dump the time that it needs.`,anchor:`#dumppodspec`},"spec.dump.extraEnv":{description:`ExtraEnv are extra environment variables of the dump pod.

In the spec.dump of a LogicalBackupRDBMS, every name that starts with
PG or UPLOAD_ is reserved, and the API server refuses it. A PG* name is
connection policy, because libpq reads PGHOSTADDR, PGSERVICE,
PGOPTIONS, and more. UPLOAD_* is the upload contract. The variables of
a backup reach only the dump container, never the upload container.
Cloud SDKs read endpoint, proxy, and configuration variables from the
environment, and the author of a backup must not change where the dump
goes.

In the spec.backup.dump of the cluster, no name is reserved, and the
variables reach every container. The cluster owner sets the connection
policy, PGSSLMODE included. The same holds for the spec.pod of a
DatabaseBackup and of a DatabaseRestore.

Unlike the extraEnv of a workload, this list is atomic. One field
manager owns the whole list, because no extension adds entries to a
dump pod.`,anchor:`#dumppodspec`},"spec.dump.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources of the dump pod. In the
spec.dump of a LogicalBackupRDBMS, every source needs a prefix that
cannot make a PG* or UPLOAD_* name. The writer of the referenced object
chooses its keys. As with ExtraEnv, the sources of a
backup reach only the dump container. The block of the cluster and the
spec.pod of a DatabaseBackup or a DatabaseRestore need no prefix, and
their sources reach every container.`,anchor:`#dumppodspec`},"spec.dump.podAnnotations":{description:`PodAnnotations are extra annotations of the dump pod. A service mesh
sidecar keeps running after the dump finishes, and the Job does not
complete. Set the injection annotation of the mesh to false here.`,anchor:`#dumppodspec`},"spec.dump.podLabels":{description:`PodLabels are extra labels of the dump pod.`,anchor:`#dumppodspec`},"spec.dump.resources":{description:`Resources are the CPU and memory of the dump pod.`,anchor:`#dumppodspec`},"spec.dump.scheduling":{description:`Scheduling holds the scheduling constraints of the dump pod. When set,
it replaces the block of a preset, with no merge.`,anchor:`#dumppodspec`},"spec.dump.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.dump.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.dump.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.dump.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.dump.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.dump.scratchVolume":{description:`ScratchVolume is where the pod writes the dump before the upload. When
set, it replaces the block of a preset, with no merge. The dump pod
runs with fsGroup 999, the postgres group. Thus pg_dump can write to a
volume that a storage class gives with the root owner.`,anchor:`#dumppodspec`},"spec.dump.scratchVolume.sizeLimit":{description:`SizeLimit is the size of the emptyDir that holds the dump. Set it to
the size the dump needs, with room to spare.`,anchor:`#scratchvolumespec`},"spec.dump.scratchVolume.storageClassName":{description:`StorageClassName makes the scratch volume a PersistentVolumeClaim of
this class, not an emptyDir. Use it when the dump is larger than the
ephemeral storage of a node.`,anchor:`#scratchvolumespec`},status:{description:`status defines the observed state of LogicalBackupRDBMS`,anchor:`#logicalbackuprdbms`},"status.backupId":{description:`BackupID identifies the dump object in the bucket. The operator sets
it one time, when the backup leaves Pending.`,anchor:`#logicalbackuprdbmsstatus`},"status.bucketGeneration":{description:`BucketGeneration is the generation of the recorded ObjectStorageConfig
when the backup started. It is information only. BucketLocation
decides whether a deletion can run.`,anchor:`#logicalbackuprdbmsstatus`},"status.bucketLocation":{description:`BucketLocation records the storage type, the bucket, the base path,
and the endpoint of the ObjectStorageConfig at the start. The backup
fails when the DatabaseBackup wrote the dump to another location, or
when the contract points somewhere else before the Zeebe backup.`,anchor:`#logicalbackuprdbmsstatus`},"status.bucketRef":{description:`BucketRef records the ObjectStorageConfig that the backup writes
through, the backupStorageRef of the cluster at the start. The
DatabaseBackup writes the dump through this contract, and the Zeebe
backup must go to the same bucket.`,anchor:`#logicalbackuprdbmsstatus`},"status.clusterUID":{description:`ClusterUID records the CamundaCluster of the backup. A cluster that is
deleted and created again with the same name is another cluster, with
other primary storage. If the UID of the cluster changes, the backup
fails. Thus a dump never pairs with the Zeebe backup of another
cluster.`,anchor:`#logicalbackuprdbmsstatus`},"status.completionTime":{description:`CompletionTime is when the backup reached a final phase.`,anchor:`#logicalbackuprdbmsstatus`},"status.conditions":{description:`Conditions represent the current state. The Ready condition has the
phase as its reason, and its message names a failed step. For a
Pending backup, Ready has the reason of the check that holds it, and
the message explains that check. While the DatabaseBackup waits,
Ready has its reason, for example MissingSecret, MissingCredentials,
or DatabaseBusy, and a message that starts with
"DatabaseBackup <name>:".`,anchor:`#logicalbackuprdbmsstatus`},"status.databaseBackup":{description:`DatabaseBackup names the DatabaseBackup that holds the dump of this
backup. It has the name of this backup, and this backup controls it.
Deleting this backup deletes the DatabaseBackup and its dump.`,anchor:`#logicalbackuprdbmsstatus`},"status.failureMessage":{description:`FailureMessage tells why the backup failed. It is set with the Failed
phase. The Ready condition has the same message.`,anchor:`#logicalbackuprdbmsstatus`},"status.firstFailedAt":{description:`FirstFailedAt is when a dependency of the running backup first stopped
resolving, or the management API first stopped answering. The grace
period starts at this time. It clears when the backup recovers.`,anchor:`#logicalbackuprdbmsstatus`},"status.objectKey":{description:`ObjectKey is the full key of the dump in the backup bucket:
<basePath>/<namespace>/_databases/<databaseConfig>/<uid>/database.dump.
It is the key that the DatabaseBackup recorded, and the uid is the
UID of that DatabaseBackup. It is set when the dump completed.`,anchor:`#logicalbackuprdbmsstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#logicalbackuprdbmsstatus`},"status.phase":{description:`Phase is the phase of the backup. Completed and Failed are final.`,anchor:`#logicalbackuprdbmsstatus`},"status.step":{description:`Step is the current step of the backup. After an interruption, the
backup continues at this step.`,anchor:`#logicalbackuprdbmsstatus`},"status.storageSizes":{description:`StorageSizes are the effective restore sizes that the operator
recorded when the backup started. The RDBMS kind records only the Zeebe
size.`,anchor:`#logicalbackuprdbmsstatus`},"status.storageSizes.search":{description:`Search is the effective restore size of one data volume of the search
engine.`,anchor:`#logicalbackupstoragesizes`},"status.storageSizes.zeebe":{description:`Zeebe is the effective restore size of one broker data volume.`,anchor:`#logicalbackupstoragesizes`},"status.version":{description:`Version is the Camunda version of the cluster when the backup started,
as the management binding reported it. A restore sets this version on
its target, and it refuses a backup that recorded no version of the
form x.y.z. A restore can read the version only here,
because a suspended cluster has no management binding. The backup
starts only when Zeebe runs this version. After the Zeebe backup
request, a poll that finds Zeebe on another version fails the backup
at once with both versions in the message.`,anchor:`#logicalbackuprdbmsstatus`},"status.workloadConfigHash":{description:`WorkloadConfigHash records the configuration of Zeebe when the backup
started. It is the config hash of the Zeebe pod template. The backup
starts only after every Zeebe pod runs this template, and the template
uses the bucket of the backup storage contract. The operator compares
it with the current hash before it creates the DatabaseBackup and
before it requests the Zeebe backup. It compares again until the Zeebe
backup is final. Before the request, a different hash fails the backup
after the grace period. After the request, a different hash fails the
backup at once, also when the Zeebe backup completed. The generation
of the cluster is not sufficient, because a change of a referenced
object changes the hash but not the generation.`,anchor:`#logicalbackuprdbmsstatus`},"status.zeebeBackupId":{description:`ZeebeBackupID is the id of the Zeebe backup that the cluster generated
after the dump. It is unset until the operator requests that backup.`,anchor:`#logicalbackuprdbmsstatus`},"status.zeebeBackupRequestedAt":{description:`ZeebeBackupRequestedAt is when the operator requested the Zeebe
backup. It limits how long the operator waits for the cluster to report
the backup.`,anchor:`#logicalbackuprdbmsstatus`}},LogicalBackupSearch:{spec:{description:`spec identifies the cluster to back up. It is immutable. A backup runs
one time. To try again, create a new resource.`,anchor:`#logicalbackupsearch`},"spec.clusterRef":{description:`ClusterRef references the CamundaCluster to back up, in the namespace
of this backup. Its secondary storage must be a search engine.`,anchor:`#logicalbackupsearchspec`},"spec.clusterRef.name":{description:`Name is the name of the CamundaCluster, in the namespace of this
object.`,anchor:`#clusterref`},status:{description:`status defines the observed state of the backup`,anchor:`#logicalbackupsearch`},"status.backupId":{description:`BackupID identifies every part of the backup set: the web-application
snapshots, the record snapshot, and the partition backup. A restore
finds the set by this ID.`,anchor:`#logicalbackupsearchstatus`},"status.clusterUID":{description:`ClusterUID records the identity of the CamundaCluster of the backup. A
cluster that is deleted and created again with the same name is
another cluster. This backup never paused the exporting of the new
cluster. Every management call after the start compares the cluster
with this UID. If they differ, the backup ends and does not change the
new cluster.`,anchor:`#logicalbackupsearchstatus`},"status.completionTime":{description:`CompletionTime is when the backup reached a final phase.`,anchor:`#logicalbackupsearchstatus`},"status.conditions":{description:`Conditions represent the current state. The Ready condition shows the
backup with the reasons Progressing, Completed, Failed, ResumeFailed,
ClusterSuspended, BackupInProgress, StorageTypeMismatch,
InvalidReference, MissingSecret, and ConnectionFailed.`,anchor:`#logicalbackupsearchstatus`},"status.failureMessage":{description:`FailureMessage names the failed step and its error. The operator
records it when a step fails and exporting must still resume. Thus the
final condition shows the reason after the resume.`,anchor:`#logicalbackupsearchstatus`},"status.history":{description:`History is the backup of the web-application indices.`,anchor:`#logicalbackupsearchstatus`},"status.history.failureReason":{description:`FailureReason is set when State is Failed.`,anchor:`#backuppart`},"status.history.state":{description:`State is the state of this part.`,anchor:`#backuppart`},"status.historyAcceptedTime":{description:`HistoryAcceptedTime is when the cluster accepted the history backup
request of this backup. Only this field shows that the history backup
with this ID belongs to this backup. If such a history backup exists
without this field, the step fails, and the operator does not delete
its snapshots. A crash between the request and the write of this field
fails the backup. The cluster can then keep a history backup with this
ID, which you remove manually.`,anchor:`#logicalbackupsearchstatus`},"status.historyRequestedTime":{description:`HistoryRequestedTime is when the operator decided to request the
backup of the web-application indices. The operator writes it before
it sends the request, so the decision stays after a lost response or a
restart. It shows that this backup intended to send the request. It
does not prove that a history backup with this ID belongs to this
backup.`,anchor:`#logicalbackupsearchstatus`},"status.historySnapshots":{description:`HistorySnapshots names the snapshots of the web-application indices.
The operator records the names as soon as the management API gives
them. Thus the deletion of the backup and a restore can find the
snapshots after the cluster is gone.`,anchor:`#logicalbackupsearchstatus`},"status.lastResumeAttemptTime":{description:`LastResumeAttemptTime is when the last resume attempt ended. The time
from it to the start of the next attempt decides whether the start of
the deadline moves. The time inside an attempt always counts.`,anchor:`#logicalbackupsearchstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#logicalbackupsearchstatus`},"status.partitionsCount":{description:`PartitionsCount is the partition count of the cluster when the backup
started. A restore must match it.`,anchor:`#logicalbackupsearchstatus`},"status.phase":{description:`Phase is the phase of the backup. Completed and Failed are final.`,anchor:`#logicalbackupsearchstatus`},"status.records":{description:`Records is the snapshot of the exported Zeebe record indices.`,anchor:`#logicalbackupsearchstatus`},"status.records.failureReason":{description:`FailureReason is set when State is Failed.`,anchor:`#backuppart`},"status.records.state":{description:`State is the state of this part.`,anchor:`#backuppart`},"status.repository":{description:`Repository records the snapshot repository of every part of the set.
The operator records it when the backup starts, and every later step
and the deletion use this name. Thus the whole set goes to one
repository, also when the storage contract changes its repository
during the backup. The deletion also goes to the correct repository.`,anchor:`#logicalbackupsearchstatus`},"status.resumeFailureMessage":{description:`ResumeFailureMessage is the last error of the resume of exporting,
when the backup stopped the attempts. A backup that failed a step and
then failed to resume reports this field and FailureMessage.`,anchor:`#logicalbackupsearchstatus`},"status.resumeStartedTime":{description:`ResumeStartedTime is the start of the resume deadline. Only the time
of active resume attempts counts against the deadline. A time in which
the backup waits, for example for a suspended cluster or an
unpublished binding, moves the start forward and does not count. The
value stays after a restart of the operator.`,anchor:`#logicalbackupsearchstatus`},"status.runtime":{description:`Runtime is the backup of the Zeebe partitions.`,anchor:`#logicalbackupsearchstatus`},"status.runtime.failureReason":{description:`FailureReason is set when State is Failed.`,anchor:`#backuppart`},"status.runtime.state":{description:`State is the state of this part.`,anchor:`#backuppart`},"status.runtimeAcceptedTime":{description:`RuntimeAcceptedTime is when the cluster accepted the runtime backup
request of this backup. Only this field shows that the runtime backup
with this ID belongs to this backup. A runtime backup can exist without
this field. It happens after a lost response, or a partial take that
the cluster answered 503 or 409, or when another client used the ID
first. After a partial take, the backup sends the request again, as
runtimeUnavailableSince describes. In each other case the step fails,
and the operator does not delete that runtime backup. A crash between
the request and the write of this field fails the backup. The cluster
can then keep such a runtime backup, which you remove manually.

The cluster registers the backup some time after it accepts it. For a
short grace period after this time, the operator waits for an absent
backup. After the grace period, an absent backup fails the step.`,anchor:`#logicalbackupsearchstatus`},"status.runtimeRequestedTime":{description:`RuntimeRequestedTime is when the operator decided to request the
runtime backup. The operator writes it before it sends the request, so
the decision stays after a lost response or a restart. It shows that
this backup intended to send the request. It does not prove that a
runtime backup with this ID belongs to this backup.`,anchor:`#logicalbackupsearchstatus`},"status.runtimeUnavailableSince":{description:`RuntimeUnavailableSince is when the cluster first answered the runtime
backup request of this backup with 503, or with 409 while it scales.
Some partitions can take the backup before such an answer. While this
field is set, the operator sends the request again for a runtime backup
with this ID that it never saw accepted. The cluster accepts the request
when no partition holds a higher ID.`,anchor:`#logicalbackupsearchstatus`},"status.step":{description:`Step is the current step of the backup. After an interruption, the
backup continues at this step.`,anchor:`#logicalbackupsearchstatus`},"status.storage":{description:`Storage records the search engine destination of the set: the storage
contract and its endpoint when the backup started. The repository name
alone does not identify a cluster. If the storage contract or the
endpoint changes during the backup, the step fails. The deletion never
runs against another cluster.`,anchor:`#logicalbackupsearchstatus`},"status.storage.bucketLocation":{description:`BucketLocation is where that contract pointed: the storage type, the
bucket, the base path, and the endpoint. The steps write, and the
operator deletes, only while the contract still points there.`,anchor:`#pinnedstorage`},"status.storage.bucketRef":{description:`BucketRef is the ObjectStorageConfig that the cluster used for backups
when the backup started: its spec.backupStorageRef at that time. The
runtime backup goes to that bucket.`,anchor:`#pinnedstorage`},"status.storage.endpoint":{description:`Endpoint is the search engine endpoint that the SearchConfig named.`,anchor:`#pinnedstorage`},"status.storage.searchConfig":{description:`SearchConfig is the name of the SearchConfig, in the namespace of the
backup.`,anchor:`#pinnedstorage`},"status.storageSizes":{description:`StorageSizes are the effective restore sizes. The operator computes
them when the backup starts. If a value is not available then, the
operator adds it later while exporting runs: before the pause, or after
the resume. It does not add a value while exporting is paused. Thus an
absent value can still appear later in the backup.`,anchor:`#logicalbackupsearchstatus`},"status.storageSizes.search":{description:`Search is the effective restore size of one data volume of the search
engine.`,anchor:`#logicalbackupstoragesizes`},"status.storageSizes.zeebe":{description:`Zeebe is the effective restore size of one broker data volume.`,anchor:`#logicalbackupstoragesizes`},"status.terminalReason":{description:`TerminalReason is the Ready reason that the operator recorded when the
backup reached its final phase: Completed, Failed, or ResumeFailed.`,anchor:`#logicalbackupsearchstatus`},"status.unreachableSince":{description:`UnreachableSince is when a step first failed to reach its endpoint,
the management API or the search engine. A first answer of the management
API that it cannot take the call now also sets it. Exporting can be
paused during every step, so the retries have a time limit. After the
limit, the step fails, and the backup resumes exporting. The field
clears when all calls succeed again.`,anchor:`#logicalbackupsearchstatus`},"status.version":{description:`Version is the Camunda version of the cluster when the backup started,
as the management binding reported it. A restore compares it with the
version of its target. A search backup restores only to the
same version. A restore can read the version only here, because a
suspended cluster has no management binding. The backup starts only
when Zeebe runs this version. If a step finds Zeebe on another version
before the runtime backup is final, the step fails at once with both
versions in the message.`,anchor:`#logicalbackupsearchstatus`},"status.workloadConfigHash":{description:`WorkloadConfigHash records the configuration of Zeebe when the backup
started. It is the config hash of the Zeebe pod template. The backup
starts only after the cluster runs its current spec. Zeebe must also
run the search engine endpoint, the snapshot repository, and the bucket
that the contracts of the cluster declare. Until the runtime backup is final, each step compares
the current hash with this value, after it reads the state of its part.
If the hash differs, the step fails at once. The generation of the cluster is not sufficient, because
a change of a referenced object changes the hash but not the generation.`,anchor:`#logicalbackupsearchstatus`}},LogicalRestoreRDBMS:{spec:{description:`spec names the backup to read and the cluster to restore into. It is
immutable. A restore runs one time. To try again, create a new
resource.`,anchor:`#logicalrestorerdbms`},"spec.backupRef":{description:`BackupRef references the completed LogicalBackupRDBMS to restore from,
in the namespace of this restore. The DatabaseBackup that the backup
names in status.databaseBackup holds the dump, and it must exist and be
Completed.`,anchor:`#logicalrestorerdbmsspec`},"spec.backupRef.name":{description:`Name is the name of the backup, in the namespace of this restore.`,anchor:`#logicalbackupref`},"spec.targetClusterRef":{description:`TargetClusterRef references the CamundaCluster to restore into. It
must name the cluster of the backup, because the restore application
reads the primary-storage backup under the prefix of that cluster. The
cluster must be suspended for the whole restore.`,anchor:`#logicalrestorerdbmsspec`},"spec.targetClusterRef.name":{description:`Name is the name of the CamundaCluster, in the namespace of this
object.`,anchor:`#clusterref`},status:{description:`status defines the observed state of the restore`,anchor:`#logicalrestorerdbms`},"status.backend":{description:`Backend is the logical database that the restore writes, as the host,
the port, and the database name. The operator records it when the
restore starts. From then until the final phase, no other
CamundaCluster starts on this backend. The restore waits while its
target does not hold the backend.`,anchor:`#logicalrestorerdbmsstatus`},"status.backupId":{description:`BackupID is the id of the dump that the restore reads, as the backup
records it. The operator records it when the restore starts. Later
phases of the restore still read the backup resource, so keep it until
the restore completes.`,anchor:`#logicalrestorerdbmsstatus`},"status.brokers":{description:`Brokers is the broker count of the broker StatefulSet. The operator
records it before the restore deletes a volume. It sets how many
volumes the restore creates again and how many Jobs run.`,anchor:`#logicalrestorerdbmsstatus`},"status.clusterSuspended":{description:`ClusterSuspended records that this restore suspended its target
cluster. The restore removes that suspension when it reaches
Completed. A cluster that its owner suspended has no such record, so
it stays suspended. The cluster of a failed restore also stays
suspended.`,anchor:`#logicalrestorerdbmsstatus`},"status.completionTime":{description:`CompletionTime is when the restore reached a final phase.`,anchor:`#logicalrestorerdbmsstatus`},"status.conditions":{description:`Conditions represent the current state of the restore.`,anchor:`#logicalrestorerdbmsstatus`},"status.contract":{description:`Contract is the DatabaseServerConfig and the database name of Backend
when the restore started. When the DatabaseServerConfig moves to
another address, the restore still holds this contract.`,anchor:`#logicalrestorerdbmsstatus`},"status.databaseRestore":{description:`DatabaseRestore names the DatabaseRestore that writes the dump of the
backup into the logical database of the target. It has the name of this
restore, and this restore controls it.`,anchor:`#logicalrestorerdbmsstatus`},"status.failureMessage":{description:`FailureMessage names the failed phase and its error. The Ready
condition has the same message.`,anchor:`#logicalrestorerdbmsstatus`},"status.firstFailedAt":{description:`FirstFailedAt is when a dependency of the running restore first stopped
resolving. The grace period starts at this time. The field can clear if
the dependency recovers before the restore deletes target indices or
records a recreated broker volume or a broker Job. After that point, the
field stays set, so a dependency that fails and recovers again and
again does not reset the grace period.`,anchor:`#logicalrestorerdbmsstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#logicalrestorerdbmsstatus`},"status.phase":{description:`Phase is the phase of the restore. After an interruption, the restore
continues at this phase.`,anchor:`#logicalrestorerdbmsstatus`},"status.primaryJobNames":{description:`PrimaryJobNames are the restore application Jobs, one for each broker,
in broker order. The operator records them before it creates the Jobs.
A completed restore removes these Jobs. The logs of these Jobs explain
a failed restore.`,anchor:`#logicalrestorerdbmsstatus`},"status.recreatedClaims":{description:`RecreatedClaims names the broker data claims that the restore deleted
and created again. Thus the restore does not delete a claim two times.`,anchor:`#logicalrestorerdbmsstatus`},"status.targetClusterUID":{description:`TargetClusterUID records the identity of the target cluster. A cluster
that is deleted and created again with the same name is another
cluster, and this restore does not apply to it.`,anchor:`#logicalrestorerdbmsstatus`},"status.terminalReason":{description:`TerminalReason is the Ready reason that the operator recorded when the
restore reached its final phase.`,anchor:`#logicalrestorerdbmsstatus`}},LogicalRestoreSearch:{spec:{description:`spec names the backup to restore and the cluster to restore into. It
is immutable. A restore runs one time. To try again, create a new
resource.`,anchor:`#logicalrestoresearch`},"spec.backupRef":{description:`BackupRef references the completed LogicalBackupSearch to
restore from, in the namespace of this restore.`,anchor:`#logicalrestoresearchspec`},"spec.backupRef.name":{description:`Name is the name of the backup, in the namespace of this restore.`,anchor:`#logicalbackupref`},"spec.targetClusterRef":{description:`TargetClusterRef references the CamundaCluster to restore into. It
must name the cluster of the backup, because the restore application
reads the primary-storage backup under the prefix of that cluster. The
cluster must stay suspended for the whole restore.`,anchor:`#logicalrestoresearchspec`},"spec.targetClusterRef.name":{description:`Name is the name of the CamundaCluster, in the namespace of this
object.`,anchor:`#clusterref`},status:{description:`status defines the observed state of the restore`,anchor:`#logicalrestoresearch`},"status.backend":{description:`Backend is the search engine that the restore writes, as the scheme,
the host, and the port. The operator records it when the restore
starts. From then until the final phase, and after it while
recoveryHeld is true, no other CamundaCluster starts on this backend.
The restore waits while its target does not hold the backend.`,anchor:`#logicalrestoresearchstatus`},"status.backupId":{description:`BackupID is the backup that the restore reads. The operator records it
when the restore starts. Later phases of the restore still read the
backup resource, so keep it until the restore completes.`,anchor:`#logicalrestoresearchstatus`},"status.brokers":{description:`Brokers is the broker count of the broker StatefulSet. The operator
records it before the restore deletes a volume. It sets how many
volumes the restore creates again and how many Jobs run.`,anchor:`#logicalrestoresearchstatus`},"status.clusterSuspended":{description:`ClusterSuspended records that this restore suspended its target
cluster. The restore removes that suspension when it reaches
Completed. A cluster that its owner suspended has no such record, so
it stays suspended. The cluster of a failed restore also stays
suspended.`,anchor:`#logicalrestoresearchstatus`},"status.completionTime":{description:`CompletionTime is when the restore reached a final phase.`,anchor:`#logicalrestoresearchstatus`},"status.conditions":{description:`Conditions represent the current state of the restore.`,anchor:`#logicalrestoresearchstatus`},"status.contract":{description:`Contract is the SearchConfig that held the endpoint of
Backend when the restore started. When the endpoint of that contract
moves, the restore still holds this contract.`,anchor:`#logicalrestoresearchstatus`},"status.failureMessage":{description:`FailureMessage names the failed phase and its error. The Ready
condition has the same message.`,anchor:`#logicalrestoresearchstatus`},"status.firstFailedAt":{description:`FirstFailedAt is when a dependency of the running restore first stopped
resolving. The grace period starts at this time. The field can clear if
the dependency recovers before the restore deletes target indices or
records a recreated broker volume or a broker Job. After that point, the
field stays set, so a dependency that fails and recovers again and
again does not reset the grace period.`,anchor:`#logicalrestoresearchstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#logicalrestoresearchstatus`},"status.phase":{description:`Phase is the phase of the restore. After an interruption, the restore
continues at this phase.`,anchor:`#logicalrestoresearchstatus`},"status.primaryJobNames":{description:`PrimaryJobNames are the restore application Jobs, one for each broker,
in broker order. The operator records them before it creates the Jobs.
A completed restore removes these Jobs. The logs of these Jobs explain
a failed restore.`,anchor:`#logicalrestoresearchstatus`},"status.recoveryHeld":{description:`RecoveryHeld is true while a failed or deleted restore keeps the
backend, because the search engine can still recover snapshots that the
restore asked for. While it is true, no other CamundaCluster starts on
the backend, and the target stays suspended. No other backup or restore
of the target starts. A deleted restore stays while it is true. It is
unset on a restore that was never held, and false when the hold ends.`,anchor:`#logicalrestoresearchstatus`},"status.recoveryUnknownSince":{description:`RecoveryUnknownSince is the start of the current period in which a held
restore cannot read the recovery from the search engine. If the recovery stays unknown for ten
minutes, the restore releases the backend.`,anchor:`#logicalrestoresearchstatus`},"status.recreatedClaims":{description:`RecreatedClaims names the broker data claims that the restore deleted
and created again. Thus the restore does not delete a claim two times.`,anchor:`#logicalrestoresearchstatus`},"status.repository":{description:`Repository is the snapshot repository that the restore reads from, on
the search engine of the target.`,anchor:`#logicalrestoresearchstatus`},"status.restoredSnapshots":{description:`RestoredSnapshots names every snapshot that the restore asked
the search engine to restore. After the operator records the names, the
restore does not delete the indices again when it continues after an
interruption.`,anchor:`#logicalrestoresearchstatus`},"status.targetClusterUID":{description:`TargetClusterUID records the identity of the target cluster. A cluster
that is deleted and created again with the same name is another
cluster, and this restore does not apply to it.`,anchor:`#logicalrestoresearchstatus`},"status.terminalReason":{description:`TerminalReason is the Ready reason that the operator recorded when the
restore reached its final phase.`,anchor:`#logicalrestoresearchstatus`}},ManagementAuthConfig:{spec:{description:`spec defines the desired state of ManagementAuthConfig`,anchor:`#managementauthconfig`},"spec.additionalAudiences":{description:`AdditionalAudiences are the audiences of other applications that call
Optimize with the token of a person, for example Camunda Hub. Optimize
8.10 and later accepts a token with one of these audiences or with
Audience. An older Optimize ignores them.`,anchor:`#managementauthconfigspec`},"spec.audience":{description:`Audience is the audience that access tokens for this client must have.`,anchor:`#managementauthconfigspec`},"spec.authUrl":{description:`AuthURL is the OIDC authorization endpoint for the login redirects of
the browser.`,anchor:`#managementauthconfigspec`},"spec.baseUrl":{description:`BaseURL is the base URL of the Management Identity service.`,anchor:`#managementauthconfigspec`},"spec.clientId":{description:`ClientID is the ID of the client that Optimize signs in with.`,anchor:`#managementauthconfigspec`},"spec.clientIdClaim":{description:`ClientIDClaim is the token claim that holds the ID of a machine client.
Optimize 8.10 and later reads it. Empty means that Optimize treats each
token as the token of a person, and the Optimize API answers 401 to
each client.`,anchor:`#managementauthconfigspec`},"spec.clientSecretRef":{description:`ClientSecretRef names the Secret key that holds the secret of that
client.`,anchor:`#managementauthconfigspec`},"spec.clientSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.clientSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#secretkeyref`},"spec.clientSecretRef.namespace":{description:`Namespace is the namespace of the Secret.`,anchor:`#secretkeyref`},"spec.issuerBackendUrl":{description:`IssuerBackendURL is the issuer URL for calls between containers inside
the Kubernetes cluster. When empty, consumers use IssuerURL.`,anchor:`#managementauthconfigspec`},"spec.issuerUrl":{description:`IssuerURL is the OIDC issuer URL for the validation of tokens.`,anchor:`#managementauthconfigspec`},"spec.jwksUrl":{description:`JwksURL is the JWKS endpoint that gives the token signing keys.`,anchor:`#managementauthconfigspec`},"spec.tokenUrl":{description:`TokenURL is the OIDC token endpoint for machine-to-machine tokens.`,anchor:`#managementauthconfigspec`},"spec.usernameClaim":{description:`UsernameClaim is the token claim that holds the username of a person.
Optimize 8.10 and later reads it. Empty means the default of Optimize,
which is "sub".`,anchor:`#managementauthconfigspec`},status:{description:`status defines the observed state of ManagementAuthConfig`,anchor:`#managementauthconfig`},"status.conditions":{description:`Conditions represent the current validation state. The Ready condition
has the reasons Healthy or MissingSecret.`,anchor:`#managementauthconfigstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#managementauthconfigstatus`}},ObjectStorageConfig:{spec:{description:`spec defines the desired state of ObjectStorageConfig`,anchor:`#objectstorageconfig`},"spec.azureBlob":{description:`AzureBlob describes an Azure Blob Storage container. Required when
type is AzureBlob. Forbidden with other types.`,anchor:`#objectstorageconfigspec`},"spec.azureBlob.accountName":{description:`AccountName is the storage account that holds the container.`,anchor:`#azureblobstorage`},"spec.azureBlob.auth":{description:`Auth selects how consumers authenticate. An absent block means
workload identity through the ServiceAccount.`,anchor:`#azureblobstorage`},"spec.azureBlob.auth.credentials":{description:`Credentials is a static storage account key. Required with type
credentials. Forbidden with other types.`,anchor:`#azureblobstorageauth`},"spec.azureBlob.auth.credentials.secretRef":{description:`SecretRef names the Secret key that holds the storage account key.`,anchor:`#azureblobcredentials`},"spec.azureBlob.auth.credentials.secretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.azureBlob.auth.credentials.secretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.azureBlob.auth.type":{description:`Type is the authentication choice. Defaults to workloadIdentity.`,anchor:`#azureblobstorageauth`},"spec.azureBlob.auth.workloadIdentity":{description:`WorkloadIdentity names the trusted principal. It is valid only with
type workloadIdentity. With an empty or absent block, the operator adds
no annotation to the ServiceAccount. The operator still adds the
azure.workload.identity/use label to the pods.`,anchor:`#azureblobstorageauth`},"spec.azureBlob.auth.workloadIdentity.clientId":{description:`ClientID is the managed identity that consumers use. When set, the
operator puts it in the azure.workload.identity/client-id annotation
of a ServiceAccount that it creates for the consumer. On an existing
ServiceAccount, add the annotation yourself.`,anchor:`#azureblobworkloadidentity`},"spec.azureBlob.basePath":{description:`BasePath is the blob prefix under which consumers write objects,
without leading or trailing slashes. Empty means the container root.`,anchor:`#azureblobstorage`},"spec.azureBlob.container":{description:`Container is the blob container that consumers write to.`,anchor:`#azureblobstorage`},"spec.azureBlob.endpoint":{description:`Endpoint is the URL of the blob service. Empty means the public Azure
endpoint of the account. Set it for Azurite and sovereign clouds.`,anchor:`#azureblobstorage`},"spec.gcs":{description:`GCS describes a Google Cloud Storage bucket. Required when type is
GCS. Forbidden with other types.`,anchor:`#objectstorageconfigspec`},"spec.gcs.auth":{description:`Auth selects how consumers authenticate. An absent block means
workload identity through the ServiceAccount.`,anchor:`#gcsstorage`},"spec.gcs.auth.credentials":{description:`Credentials is a static service-account key. Required with type
credentials. Forbidden with other types.`,anchor:`#gcsstorageauth`},"spec.gcs.auth.credentials.secretRef":{description:`SecretRef names the Secret key that holds the service-account JSON
key.`,anchor:`#gcscredentials`},"spec.gcs.auth.credentials.secretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.gcs.auth.credentials.secretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.gcs.auth.type":{description:`Type is the authentication choice. Defaults to workloadIdentity.`,anchor:`#gcsstorageauth`},"spec.gcs.auth.workloadIdentity":{description:`WorkloadIdentity names the trusted principal. It is valid only with
type workloadIdentity. With an empty or absent block, the operator adds
no annotation. The identity must then be bound on the cloud side, for
example with Workload Identity Federation for GKE.`,anchor:`#gcsstorageauth`},"spec.gcs.auth.workloadIdentity.serviceAccountEmail":{description:`ServiceAccountEmail is the Google service account that consumers
impersonate. When set, the operator puts it in the
iam.gke.io/gcp-service-account annotation of a ServiceAccount that it
creates for the consumer. On an existing ServiceAccount, add the
annotation yourself.`,anchor:`#gcsworkloadidentity`},"spec.gcs.basePath":{description:`BasePath is the key prefix under which consumers write objects,
without leading or trailing slashes. Empty means the bucket root.`,anchor:`#gcsstorage`},"spec.gcs.bucketName":{description:`BucketName is the name of the bucket, as storage client SDKs use it.`,anchor:`#gcsstorage`},"spec.s3":{description:`S3 describes an S3 or S3-compatible bucket. Required when type is S3.
Forbidden with other types.`,anchor:`#objectstorageconfigspec`},"spec.s3.auth":{description:`Auth selects how consumers authenticate. An absent block means
workload identity through the ServiceAccount.`,anchor:`#s3storage`},"spec.s3.auth.credentials":{description:`Credentials are static keys. Required with type credentials. Forbidden
with other types.`,anchor:`#s3storageauth`},"spec.s3.auth.credentials.secretRef":{description:`SecretRef names the Secret keys that hold the access-key pair.`,anchor:`#s3credentials`},"spec.s3.auth.credentials.secretRef.accessKeyIdKey":{description:`AccessKeyIDKey is the key in the Secret that holds the access key ID.`,anchor:`#s3credentialssecretref`},"spec.s3.auth.credentials.secretRef.name":{description:`Name is the name of the Secret that holds the keys.`,anchor:`#s3credentialssecretref`},"spec.s3.auth.credentials.secretRef.secretAccessKeyKey":{description:`SecretAccessKeyKey is the key in the Secret that holds the secret
access key.`,anchor:`#s3credentialssecretref`},"spec.s3.auth.type":{description:`Type is the authentication choice. Defaults to workloadIdentity.`,anchor:`#s3storageauth`},"spec.s3.auth.workloadIdentity":{description:`WorkloadIdentity names the trusted principal. It is valid only with
type workloadIdentity. With an empty or absent block, the operator adds
no annotation. The identity must then be bound on the cloud side, for
example with EKS Pod Identity.`,anchor:`#s3storageauth`},"spec.s3.auth.workloadIdentity.roleArn":{description:`RoleARN is the IAM role that consumers assume. When set, the operator
puts it in the eks.amazonaws.com/role-arn annotation of a ServiceAccount
that it creates for the consumer (IRSA). On an existing ServiceAccount,
add the annotation yourself.`,anchor:`#s3workloadidentity`},"spec.s3.basePath":{description:`BasePath is the key prefix under which consumers write objects,
without leading or trailing slashes. Empty means the bucket root.`,anchor:`#s3storage`},"spec.s3.bucketName":{description:`BucketName is the name of the bucket, as storage client SDKs use it.`,anchor:`#s3storage`},"spec.s3.endpoint":{description:`Endpoint is the URL of an S3-compatible store (MinIO, Ceph, and more).
Empty means AWS S3, addressed through region.`,anchor:`#s3storage`},"spec.s3.forcePathStyle":{description:`ForcePathStyle forces path-style bucket addressing. Set it for
S3-compatible stores that do not serve virtual-hosted-style requests.`,anchor:`#s3storage`},"spec.s3.region":{description:`Region is the region of the bucket. Required unless endpoint is set.`,anchor:`#s3storage`},"spec.type":{description:`Type selects the storage API of the bucket.`,anchor:`#objectstorageconfigspec`},status:{description:`status defines the observed state of ObjectStorageConfig`,anchor:`#objectstorageconfig`},"status.conditions":{description:`Conditions represent the current validation state. The Ready
condition has the reasons Healthy and MissingSecret.`,anchor:`#objectstorageconfigstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#objectstorageconfigstatus`}},PointInTimeRestore:{spec:{description:`spec names the cluster to restore and the point that its database
holds. It is immutable. A restore runs one time. To try again, create
a new resource.`,anchor:`#pointintimerestore`},"spec.clusterRef":{description:`ClusterRef references the CamundaCluster to restore, in the namespace
of this restore. Its secondary storage must be a relational database.`,anchor:`#pointintimerestorespec`},"spec.clusterRef.name":{description:`Name is the name of the CamundaCluster, in the namespace of this
object.`,anchor:`#clusterref`},"spec.timestamp":{description:`Timestamp is the point to restore to.
DatabaseServerConfig.spec.pitr.recovery sets who rolls the database
server back to it. With operator, the restore asks the server to roll
back to this point. With external, you roll the server back to it
before you create the restore.

Choose a point at least one backup interval before the cluster stopped
writing. Also choose a point inside the window in which Zeebe keeps its
primary-storage backups. The CamundaCluster sets these with
spec.backup.primaryStorage.schedule and retention.window. The defaults
are one hour and seven days. If no backup covers the point, the restore
fails after it erased the broker volumes.

The point must be inside the retention period of the database server,
and it must not be in the future. The operator does these two checks.`,anchor:`#pointintimerestorespec`},status:{description:`status defines the observed state of the restore`,anchor:`#pointintimerestore`},"status.backend":{description:`Backend names the database that the restore holds while its server
rolls back: the host, the port, and the database name. The operator
records it just before it asks for the rollback. It follows each
endpoint that the contract names. From then until the final phase, no
other CamundaCluster starts on this database, also when the contract
names another endpoint. A restore whose server
rolls back outside the operator records no backend.`,anchor:`#pointintimerestorestatus`},"status.brokers":{description:`Brokers is the broker count of the broker StatefulSet. The operator
records it before the restore deletes a volume. It sets how many
volumes the restore creates again and how many Jobs run.`,anchor:`#pointintimerestorestatus`},"status.clusterSuspended":{description:`ClusterSuspended records that this restore suspended its target
cluster. The restore removes that suspension when it reaches
Completed. A cluster that its owner suspended has no such record, so
it stays suspended. The cluster of a failed restore also stays
suspended.`,anchor:`#pointintimerestorestatus`},"status.completionTime":{description:`CompletionTime is when the restore reached a final phase.`,anchor:`#pointintimerestorestatus`},"status.conditions":{description:`Conditions represent the current state of the restore.`,anchor:`#pointintimerestorestatus`},"status.failureMessage":{description:`FailureMessage names the failed phase and its error. The Ready
condition has the same message.`,anchor:`#pointintimerestorestatus`},"status.firstFailedAt":{description:`FirstFailedAt is when a dependency of the running restore first stopped
resolving. The grace period starts at this time. The field can clear if
the dependency recovers before the restore deletes target indices or
records a recreated broker volume or a broker Job. After that point, the
field stays set, so a dependency that fails and recovers again and
again does not reset the grace period.`,anchor:`#pointintimerestorestatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#pointintimerestorestatus`},"status.observedPositions":{description:`ObservedPositions are the exporter positions that the pre-check read,
in partition order. They show what the operator saw when the restore
passed the database-state check, or what stopped it.`,anchor:`#pointintimerestorestatus`},"status.observedPositions.lastUpdated":{description:`LastUpdated is the LAST_UPDATED value of the row of the partition in the
EXPORTER_POSITION table.`,anchor:`#partitionposition`},"status.observedPositions.partitionId":{description:`PartitionID is the Zeebe partition.`,anchor:`#partitionposition`},"status.phase":{description:`Phase is the phase of the restore. The restore continues from it after
an interruption.`,anchor:`#pointintimerestorestatus`},"status.primaryJobNames":{description:`PrimaryJobNames are the restore application Jobs, one for each broker,
in broker order. The operator records them before it creates the Jobs.
A completed restore removes these Jobs. The logs of these Jobs explain
a failed restore.`,anchor:`#pointintimerestorestatus`},"status.recreatedClaims":{description:`RecreatedClaims names the broker data claims that the restore deleted
and created again. Thus the restore does not delete a claim two times.`,anchor:`#pointintimerestorestatus`},"status.storage":{description:`Storage records the storage chain that the restore validated. The
operator records it before it reads the database, and again after a
rollback that the restore asked for. If a later read does not agree,
the restore fails.`,anchor:`#pointintimerestorestatus`},"status.storage.databaseConfig":{description:`DatabaseConfig is the storage contract of the cluster: the contract
of the logical database.`,anchor:`#pointintimerestorestorage`},"status.storage.databaseConfigUID":{description:`DatabaseConfigUID records the identity of that contract. Thus the
restore finds a contract that was deleted and created again with the
same name.`,anchor:`#pointintimerestorestorage`},"status.storage.databaseName":{description:`DatabaseName is the logical database whose exporter position the
pre-check read.`,anchor:`#pointintimerestorestorage`},"status.storage.databaseServerConfig":{description:`DatabaseServerConfig is the contract of the server that holds the
database and declares its point-in-time recovery.`,anchor:`#pointintimerestorestorage`},"status.storage.databaseServerConfigUID":{description:`DatabaseServerConfigUID records the identity of that contract.`,anchor:`#pointintimerestorestorage`},"status.storage.endpoint":{description:`Endpoint is the host and port of the server, as the pre-check used it.
A contract that now names another endpoint names another server.`,anchor:`#pointintimerestorestorage`},"status.storage.systemIdentifier":{description:`SystemIdentifier is the identity of the PostgreSQL instance behind that
endpoint, as the contract published it. The rule for a dedicated server
counted this identity. An endpoint that later reports another identity
is another instance.`,anchor:`#pointintimerestorestorage`},"status.targetClusterUID":{description:`TargetClusterUID records the identity of the target cluster. A cluster
that is deleted and created again with the same name is another
cluster, and this restore does not apply to it.`,anchor:`#pointintimerestorestatus`},"status.terminalReason":{description:`TerminalReason is the Ready reason that the operator recorded when the
restore reached its final phase.`,anchor:`#pointintimerestorestatus`}},SearchConfig:{spec:{description:`spec defines the desired state of SearchConfig`,anchor:`#searchconfig`},"spec.caSecretRef":{description:`CASecretRef names the CA bundle that consumers use to verify the TLS
certificate of the endpoint. Set it when a well-known CA did not sign
the certificate of the endpoint. An example is the self-signed
certificate of a cluster that ECK runs. Omit it for an endpoint with a
publicly trusted certificate. It is valid only with an https endpoint.`,anchor:`#searchconfigspec`},"spec.caSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.caSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.credentialsSecretRef":{description:`CredentialsSecretRef names a basic-auth user with read and write
access to the Camunda indices.`,anchor:`#searchconfigspec`},"spec.credentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.credentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.credentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.endpoint":{description:`Endpoint is the HTTP(S) endpoint of the search engine.`,anchor:`#searchconfigspec`},"spec.engine":{description:`Engine is the search engine at the endpoint. The only value is
elasticsearch. It cannot change after the SearchConfig is created.
To move to another engine, create a new SearchConfig.`,anchor:`#searchconfigspec`},"spec.nodeCount":{description:`NodeCount is the number of data nodes of the Elasticsearch cluster. A
SearchServer of the class eck sets it in the SearchConfig that it
publishes. For an Elasticsearch cluster that this operator does not
manage, set it yourself.
A consumer that sets no index replica count of its own gets 0 replicas
on one node and 1 replica on two or more nodes. Without a node count,
the consumer keeps the default of the Camunda application.`,anchor:`#searchconfigspec`},"spec.snapshotRepository":{description:`SnapshotRepository names the snapshot repository in this Elasticsearch
cluster that backups write to. A SearchServer of the class eck with a
backupStorage registers the repository and sets this field in the
SearchConfig that it publishes. For an Elasticsearch cluster that this
operator does not manage, register the repository yourself and then
set this field. A cluster that takes backups needs it, and reports
Ready reason InvalidReference without it. The operator asks the server
whether the repository is registered, and reports the answer in the
condition SnapshotRepositoryReady. The name is part of a URL path of
the Elasticsearch API, so it permits only a small set of characters.`,anchor:`#searchconfigspec`},status:{description:`status defines the observed state of SearchConfig`,anchor:`#searchconfig`},"status.conditions":{description:`Conditions represent the current validation state. The Ready condition
has the reasons Healthy, MissingSecret, InvalidReference, or
ConnectionFailed. The SnapshotRepositoryReady condition reports whether
the repository of spec.snapshotRepository is registered in the server.
Its reason is Registered (True), Missing (False), or NotProbed
(Unknown) when the operator did not get an answer. The condition is
absent when spec.snapshotRepository is empty, and it never changes
Ready.`,anchor:`#searchconfigstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the operator processed.`,anchor:`#searchconfigstatus`},"status.probedAt":{description:`ProbedAt is when the operator last reached the server and read
ServerVersion. The operator reaches the server again after a change to
the spec or to its Secrets, and at a regular interval. A failed attempt
does not change this field.

A change to the endpoint clears this field, ServerVersion, and
ProbedEndpoint, because they describe the server of the old endpoint. A
change to another field does not clear them.`,anchor:`#searchconfigstatus`},"status.probedEndpoint":{description:`ProbedEndpoint is the endpoint that the last probe reached. With it,
the operator knows whether a spec change moves the server.`,anchor:`#searchconfigstatus`},"status.serverVersion":{description:`ServerVersion is the version that the Elasticsearch server reported the
last time that the operator reached it, for example "9.4.10". A
CamundaCluster on this contract compares it with the Elasticsearch
floor of its Camunda minor. The cluster waits until the version
describes the server at the current endpoint.`,anchor:`#searchconfigstatus`}},SearchServer:{spec:{description:`spec defines the desired state of SearchServer`,anchor:`#searchserver`},"spec.backupStorage":{description:`BackupStorage names the bucket for the backups of the server. The class
registers a snapshot repository in that bucket and publishes its name
in the SearchConfig. A CamundaCluster on this server needs it for
backups. The CamundaCluster must reference the same bucket. A class
that keeps its own backups lists this field in status.ignoredFields.`,anchor:`#searchserverspec`},"spec.backupStorage.objectStorageRef":{description:`ObjectStorageRef names an ObjectStorageConfig in the namespace of the
server. The server writes under a prefix of that bucket that only this
server uses.`,anchor:`#serverbackupstorage`},"spec.class":{description:`Class names the cluster-scoped SearchServerClass of the server. The
controller that the class names provides the server. Class cannot
change after the server is created.`,anchor:`#searchserverspec`},"spec.engine":{description:`Engine is the search engine that the server runs. The only value is
elasticsearch. A server whose class does not serve its engine is not
Ready, with the reason EngineNotServed. Engine cannot change after the
server is created. To move to another engine, create a new server.`,anchor:`#searchserverspec`},"spec.identity":{description:`Identity is the identity of the workloads of the server.`,anchor:`#searchserverspec`},"spec.identity.serviceAccountAnnotations":{description:`ServiceAccountAnnotations are set on that ServiceAccount. Usually these
are workload-identity annotations (IRSA, GCP Workload Identity, and
more) that give the workloads access to cloud resources. An annotation
set here wins over an annotation that the server adds with the same key.`,anchor:`#serveridentity`},"spec.identity.serviceAccountName":{description:`ServiceAccountName is the ServiceAccount of the workloads of the server.
A class that runs pods creates it and runs each pod under it. The
server takes over an existing ServiceAccount of that name that no other
owner controls, and Kubernetes deletes the account with the server. When
unset, the class chooses the name. It cannot be added, changed, or
removed after the server is created.`,anchor:`#serveridentity`},"spec.instances":{description:`Instances is the number of instances of the server. Defaults to 1. One
instance has no failover. If its node goes away, the server is down
until the volume is attached again.`,anchor:`#searchserverspec`},"spec.releaseRef":{description:`ReleaseRef names a cluster-scoped CamundaRelease that provides the
version of the engine. A version on the server wins over the release.`,anchor:`#searchserverspec`},"spec.searchConfig":{description:`SearchConfig names the SearchConfig that the server publishes in its
namespace. It holds the endpoint and the generated credentials of the
server. A CamundaCluster names it in spec.storage.search.
When a SearchConfig of that name exists and the server does not control
it, the server does not change it, and StorageContractReady reports
ContractTaken. Set another name in spec.searchConfig, or delete that
SearchConfig.`,anchor:`#searchserverspec`},"spec.size":{description:`Size is the size of each instance of the server. A class reads one form
of it. A class that runs the search engine in pods reads
size.resources. A class that orders a managed search service reads
size.instanceClass. A server that lacks the form of its class is not
Ready, with the reason SizeFormMissing. An amount must not be negative,
and a limit must not be less than its request.`,anchor:`#searchserverspec`},"spec.size.instanceClass":{description:`InstanceClass is the instance type of a managed service, as the cloud
provider names it, for example db.t4g.medium.`,anchor:`#serversize`},"spec.size.resources":{description:`Resources are the CPU and memory of each instance of the server.`,anchor:`#serversize`},"spec.size.resources.limits":{description:`Limits are the most CPU and memory that each instance can use.`,anchor:`#serverresources`},"spec.size.resources.limits.cpu":{description:`CPU is an amount of CPU, for example 500m or 2.`,anchor:`#cpuandmemory`},"spec.size.resources.limits.memory":{description:`Memory is an amount of memory, for example 2Gi.`,anchor:`#cpuandmemory`},"spec.size.resources.requests":{description:`Requests are the CPU and memory that the scheduler keeps free for each
instance.`,anchor:`#serverresources`},"spec.size.resources.requests.cpu":{description:`CPU is an amount of CPU, for example 500m or 2.`,anchor:`#cpuandmemory`},"spec.size.resources.requests.memory":{description:`Memory is an amount of memory, for example 2Gi.`,anchor:`#cpuandmemory`},"spec.storage":{description:`Storage is the storage of each instance of the server. A managed search
service can run without it. Storage cannot be removed once set.`,anchor:`#searchserverspec`},"spec.storage.className":{description:`ClassName is the StorageClass of the data volumes. When unset, the class
of the server chooses the StorageClass. ClassName cannot change once
set.`,anchor:`#serverstorage`},"spec.storage.encryption":{description:`Encryption is the key that encrypts the data at rest, for a class that
can use a key of its own. Encryption cannot change once set.`,anchor:`#serverstorage`},"spec.storage.encryption.keyRef":{description:`KeyRef names the key, as the class of the server reads it, for example
the ARN of a key in AWS KMS.`,anchor:`#serverstorageencryption`},"spec.storage.size":{description:`Size is the size of the data volume of each instance. A class that runs
the server in pods needs it. A server of such a class without it is not
Ready, with the reason StorageSizeMissing.

Size can be added later. Once set, it cannot decrease and cannot be
removed, because a data volume cannot become smaller in place.`,anchor:`#serverstorage`},"spec.suspend":{description:`Suspend stops the instances of the server and keeps their data.
Defaults to false. When you set the field back to false, the instances
start again on the same data.`,anchor:`#searchserverspec`},"spec.version":{description:`Version is the version of the engine to run, as a full semantic
version. For elasticsearch, the server refuses a version below 8.19,
and 9.0 and 9.1, also from the release, with Ready reason
UnsupportedVersion. Camunda 8.10 needs Elasticsearch 8.19 or later, or
9.4 or later. Required unless the release provides it.`,anchor:`#searchserverspec`},status:{description:`status defines the observed state of SearchServer`,anchor:`#searchserver`},"status.conditions":{description:`Conditions represent the current state. Ready holds the reason of a
failed check (ClassNotAccepted, SizeFormMissing, StorageSizeMissing,
EngineNotServed, InvalidReference, UnsupportedVersion, MissingSecret,
and more), or the state of the server. A class controller can report
more condition types. The class eck reports CredentialsReady,
ElasticsearchReady, StorageContractReady, KeystoreReady,
SnapshotRepositoryReady, and MetricsReady.`,anchor:`#searchserverstatus`},"status.ignoredFields":{description:`IgnoredFields lists each field of the spec that is set and that the
class of the server does not use. Each entry is a path from spec, for
example size.instanceClass.`,anchor:`#searchserverstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the controller of the
class processed.`,anchor:`#searchserverstatus`},"status.provider":{description:`Provider is the state that the controller of the class keeps for the
server. Only that controller writes and reads it. Its keys are not part
of the API, and no other reader can depend on them.`,anchor:`#searchserverstatus`},"status.snapshotRepository":{description:`SnapshotRepository is the snapshot repository that the controller of
the class registered in the search engine for this server. The published
SearchConfig holds the same name. It is empty until the first
registration succeeds. It shows the last registration that succeeded,
not a new check that the repository still exists.`,anchor:`#searchserverstatus`},"status.version":{description:`Version is the version of the engine that the server runs, as a full
semantic version. It comes from the server or from its release. During an
upgrade, or when the class cannot apply the change, the old version can
still run. It is empty until the controller of the class resolves the
references of the server for the first time.`,anchor:`#searchserverstatus`},"status.volumes":{description:`Volumes lists the bound data PersistentVolumeClaims of the server and
the capacity that each one reports, sorted by name.`,anchor:`#searchserverstatus`},"status.volumes.capacity":{description:`Capacity is the storage capacity that the bound claim reports.`,anchor:`#volumestatus`},"status.volumes.name":{description:`Name is the name of the PersistentVolumeClaim.`,anchor:`#volumestatus`}},SearchServerClass:{spec:{description:`spec defines the desired state of SearchServerClass`,anchor:`#searchserverclass`},"spec.controller":{description:`Controller names the controller that serves the search servers of this
class, as a name with a domain prefix, for example camunda.io/eck. The
operator serves the class camunda.io/eck. A class that no controller
serves gets no status. Controller cannot change after the class is
created.`,anchor:`#searchserverclassspec`},"spec.parametersRef":{description:`ParametersRef names a cluster-scoped object that holds the settings of
the controller for this class. Its kind depends on the controller. The
class camunda.io/eck reads an ECKSettings of providers.camunda.io. When
the object is missing, or is of a kind that the controller does not
read, Accepted is False with the reason InvalidParameters.`,anchor:`#searchserverclassspec`},"spec.parametersRef.group":{description:`Group is the API group of the settings object, for example
providers.camunda.io.`,anchor:`#classparametersref`},"spec.parametersRef.kind":{description:`Kind is the kind of the settings object, for example
CloudNativePGSettings.`,anchor:`#classparametersref`},"spec.parametersRef.name":{description:`Name is the name of the settings object.`,anchor:`#classparametersref`},"spec.sizes":{description:`Sizes are the sizes that the class offers. Each entry has a name, a
description, and a size. A tool such as the fleet manager copies the
values of an offer into a new server. A server does not keep the name
of the offer, so a change to an offer changes no server. A class
without sizes offers free input. A class offers at most 32 sizes.

An amount of an offer must not be negative, and a limit must not be
less than its request. When an offer breaks one of these rules,
Accepted is False with the reason InvalidSizes. The message names the
offer, the resource, and the amount. The servers of the class do not
read the offers, so they keep running.`,anchor:`#searchserverclassspec`},"spec.sizes.description":{description:`Description tells a person what the offer is for, for example "For
development".`,anchor:`#serversizeoffer`},"spec.sizes.name":{description:`Name identifies the offer in the class, for example small.`,anchor:`#serversizeoffer`},"spec.sizes.size":{description:`Size is the size that the offer gives a server.`,anchor:`#serversizeoffer`},"spec.sizes.size.instanceClass":{description:`InstanceClass is the instance type of a managed service, as the cloud
provider names it, for example db.t4g.medium.`,anchor:`#serversize`},"spec.sizes.size.resources":{description:`Resources are the CPU and memory of each instance of the server.`,anchor:`#serversize`},"spec.sizes.size.resources.limits":{description:`Limits are the most CPU and memory that each instance can use.`,anchor:`#serverresources`},"spec.sizes.size.resources.limits.cpu":{description:`CPU is an amount of CPU, for example 500m or 2.`,anchor:`#cpuandmemory`},"spec.sizes.size.resources.limits.memory":{description:`Memory is an amount of memory, for example 2Gi.`,anchor:`#cpuandmemory`},"spec.sizes.size.resources.requests":{description:`Requests are the CPU and memory that the scheduler keeps free for each
instance.`,anchor:`#serverresources`},"spec.sizes.size.resources.requests.cpu":{description:`CPU is an amount of CPU, for example 500m or 2.`,anchor:`#cpuandmemory`},"spec.sizes.size.resources.requests.memory":{description:`Memory is an amount of memory, for example 2Gi.`,anchor:`#cpuandmemory`},status:{description:`status defines the observed state of SearchServerClass`,anchor:`#searchserverclass`},"status.conditions":{description:`Conditions represent the current state of the class. The Accepted
condition has the reasons Accepted, InvalidParameters, and InvalidSizes.`,anchor:`#searchserverclassstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the controller of the
class processed.`,anchor:`#searchserverclassstatus`}}},"fleet.camunda.io":{CamundaClusterClaim:{spec:{description:`spec is the cluster that the claim asks for`,anchor:`#camundaclusterclaim`},"spec.allowVersionDowngrade":{description:`AllowVersionDowngrade is the target version of a confirmed downgrade,
as a full version such as 8.9.3. Set it to the version of the release
of the claim. The claim controller sets the annotation
camunda.io/allow-version-downgrade on the CamundaCluster to this
version, and keeps it until the operator removes it. A version that
the release does not have sets no annotation, and neither does a
CamundaCluster whose spec.version another writer set. While the
cluster is suspended, the claim controller neither adds nor removes
the annotation, so a downgrade set during a suspension waits for the
resume. The fleet manager clears the field after the cluster reports
the target version.`,anchor:`#camundaclusterclaimspec`},"spec.attachments":{description:`Attachments are the resources that the claim controller attaches to
the cluster.`,anchor:`#camundaclusterclaimspec`},"spec.attachments.backupSchedule":{description:`BackupSchedule adds a BackupSchedule named <claim>-backups for the
cluster. Unset, the claim has no backup schedule.`,anchor:`#clusterattachments`},"spec.attachments.backupSchedule.retained":{description:`Retained limits how many backups of the schedule stay. Unset, the
defaults of the BackupSchedule apply.`,anchor:`#backupscheduleattachment`},"spec.attachments.backupSchedule.retained.completed":{description:`Completed is how many completed backups the schedule keeps.`,anchor:`#retainedbackups`},"spec.attachments.backupSchedule.retained.failed":{description:`Failed is how many failed backups the schedule keeps. With zero, the
operator deletes a failed backup soon after it fails.`,anchor:`#retainedbackups`},"spec.attachments.backupSchedule.schedule":{description:`Schedule is when the backups run: a five-field cron expression
(minute, hour, day of month, month, day of week), evaluated in UTC.`,anchor:`#backupscheduleattachment`},"spec.attachments.optimize":{description:`Optimize adds a CamundaOptimize named <claim>-optimize that reads the
cluster. Unset, the claim has no Optimize.`,anchor:`#clusterattachments`},"spec.attachments.optimize.externalUrl":{description:`ExternalURL is the URL where browsers reach this Optimize, with the
rules of externalUrl on the CamundaOptimize. The claim controller
refuses it with reason SlotConflict when the access section has a
selection, because that section fills it.`,anchor:`#optimizeattachment`},"spec.attachments.optimize.importer":{description:`Importer configures the Deployment that imports the cluster data into
the Optimize indices. Optimize supports one active importer, so
replicas must be 0 or 1.`,anchor:`#optimizeattachment`},"spec.attachments.optimize.importer.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.attachments.optimize.importer.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.attachments.optimize.importer.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.attachments.optimize.importer.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.attachments.optimize.importer.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.attachments.optimize.importer.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.attachments.optimize.importer.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.attachments.optimize.importer.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.attachments.optimize.importer.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.attachments.optimize.importer.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.attachments.optimize.importer.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.attachments.optimize.importer.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.attachments.optimize.importer.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.attachments.optimize.importer.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.attachments.optimize.importer.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.attachments.optimize.indexReplicas":{description:`IndexReplicas is the replica count of each Optimize index. Unset, the
storage of the cluster gives the count, as on the CamundaOptimize.`,anchor:`#optimizeattachment`},"spec.attachments.optimize.managementAuthConfigRef":{description:`ManagementAuthConfigRef names the cluster-scoped ManagementAuthConfig
that Optimize signs in against. The claim controller writes it to
managementAuthRef of the CamundaOptimize.`,anchor:`#optimizeattachment`},"spec.attachments.optimize.monitoring":{description:`Monitoring configures the monitoring integrations of Optimize.`,anchor:`#optimizeattachment`},"spec.attachments.optimize.monitoring.serviceMonitor":{description:`ServiceMonitor configures the Prometheus ServiceMonitors. When enabled,
the operator creates one ServiceMonitor for each Deployment, with the
name of the workload. It scrapes /actuator/prometheus on the management
port.`,anchor:`#optimizemonitoringspec`},"spec.attachments.optimize.monitoring.serviceMonitor.annotations":{description:`Annotations are extra annotations applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.attachments.optimize.monitoring.serviceMonitor.enabled":{description:`Enabled creates the ServiceMonitors (and, for a SearchServer of the
class eck, the exporter) when true. Defaults to false.`,anchor:`#servicemonitorspec`},"spec.attachments.optimize.monitoring.serviceMonitor.labels":{description:`Labels are extra labels applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.attachments.optimize.webapp":{description:`Webapp configures the Deployment that serves the Optimize user
interface.`,anchor:`#optimizeattachment`},"spec.attachments.optimize.webapp.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.attachments.optimize.webapp.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.attachments.optimize.webapp.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.attachments.optimize.webapp.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.attachments.optimize.webapp.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.attachments.optimize.webapp.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.attachments.optimize.webapp.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.attachments.optimize.webapp.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.attachments.optimize.webapp.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.attachments.optimize.webapp.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.attachments.optimize.webapp.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.attachments.optimize.webapp.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.attachments.optimize.webapp.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.attachments.optimize.webapp.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.attachments.optimize.webapp.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster":{description:`Cluster holds the overrides of the cluster. It has the shape of the
CamundaCluster spec, and it merges over the preset and the release.

The API server refuses these fields here. suspend: false and an empty
presetRef, releaseRef, or backupStorageRef count as unset.
  - presetRef, releaseRef, platformConfigRef, and suspend: the claim
    has its own fields for them.
  - version and connectors.version: the release sets them. Use
    allowVersionDowngrade for a downgrade.
  - serviceAccount.name and connectors.serviceAccount.name: the claim
    controller sets them.
  - storage and backupStorageRef: the secondary-storage and
    backup-storage sections fill them.

A selected section fills these fields. The claim controller refuses a
claim that sets one of them with reason SlotConflict. Without a
selection in that section, the claim can set the field.
  - externalUrl: access.
  - serviceAccount.annotations: cloud-identity.
  - connectors.serviceAccount.annotations: connectors-permissions.
  - zeebe.storageClassName: volume-encryption.`,anchor:`#camundaclusterclaimspec`},"spec.cluster.admin":{description:`Admin configures the Admin web application (Orchestration Cluster
Identity before Camunda 8.9). Its Spring profile is admin.`,anchor:`#camundaclusterspec`},"spec.cluster.admin.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#webappspec`},"spec.cluster.admin.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#webappspec`},"spec.cluster.admin.mode":{description:`Mode selects a Deployment of the unified binary that serves only this
application (Standalone) or the nearest standalone host up the chain
(Embedded). Defaults to Embedded. The workload fields have an effect
only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
Embedded mode, they apply to the host process.`,anchor:`#webappspec`},"spec.cluster.admin.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#webappspec`},"spec.cluster.admin.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#webappspec`},"spec.cluster.admin.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.admin.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.admin.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#webappspec`},"spec.cluster.admin.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#webappspec`},"spec.cluster.admin.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#webappspec`},"spec.cluster.admin.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#webappspec`},"spec.cluster.admin.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.admin.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.admin.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.admin.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.admin.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.auth":{description:`Auth holds the credentials of this cluster and the identities that get
its admin role. Under OIDC, it holds the client credentials and the
administrators. Under basic authentication, it holds the admin
credential that the operator owns.`,anchor:`#camundaclusterspec`},"spec.cluster.auth.admin":{description:`Admin holds the identities that get the admin role of this cluster. It
applies under OIDC only. Basic authentication seeds its own
administrator and ignores this block.`,anchor:`#clusterauthspec`},"spec.cluster.auth.admin.clients":{description:`Clients are the values of the client id claim that get the admin role.
A client entry matches only when the platform config sets
auth.oidc.clientIdClaim.`,anchor:`#clusteradminspec`},"spec.cluster.auth.admin.mappingRules":{description:`MappingRules give the admin role to every token that holds a claim with
a given value.`,anchor:`#clusteradminspec`},"spec.cluster.auth.admin.mappingRules.claimName":{description:`ClaimName is the name of a claim, or a JSONPath expression that points
at a claim.`,anchor:`#adminmappingrule`},"spec.cluster.auth.admin.mappingRules.claimValue":{description:`ClaimValue is the value that the claim must hold for the rule to match.`,anchor:`#adminmappingrule`},"spec.cluster.auth.admin.mappingRules.id":{description:`ID names the rule inside the cluster. The Admin web application lists it
under Mapping Rules.`,anchor:`#adminmappingrule`},"spec.cluster.auth.admin.users":{description:`Users are the values of the username claim that get the admin role.`,anchor:`#clusteradminspec`},"spec.cluster.auth.audience":{description:`Audience is the audience that access tokens must carry. Defaults to
the client ID that the cluster uses.`,anchor:`#clusterauthspec`},"spec.cluster.auth.basic":{description:`Basic configures the admin credential that the operator owns. It
applies under basic authentication only. OIDC ignores this block, like
basic authentication ignores admin.`,anchor:`#clusterauthspec`},"spec.cluster.auth.basic.adminEmail":{description:`AdminEmail is the email address of the admin user that the operator
seeds. The orchestration cluster stores it on that user, and the Admin
web application shows it. Set the address of the person or the team
that owns the cluster.

When empty, the operator uses admin@example.com. RFC 2606 reserves this
domain for documentation, so the default is not the address of a real
person.

The operator applies a changed value to the running cluster. The
cluster validates the address and refuses a domain without a dot. When
the cluster refuses an address, AdminSecretReady shows its answer.`,anchor:`#basicauthspec`},"spec.cluster.auth.basic.passwordRotation":{description:`PasswordRotation requests one rotation of the admin password. Set it
to a value that differs from the applied one, for example a date. The
operator generates a new password and sets it on the admin user of the
running cluster. Then it publishes the password in the admin Secret.
The connectors Deployment restarts with the new password. An empty
value never rotates. A suspended cluster rotates after it resumes.

status.adminPassword.rotation shows the applied value. A preset can set
this field. Then every cluster that references the preset rotates, and
each of these clusters reports its own status.`,anchor:`#basicauthspec`},"spec.cluster.auth.clientId":{description:`ClientID is the OIDC client ID of this cluster. A client ID replaces
the whole client: the audience and the client secret then come from
this block only. Requires clientSecretRef.`,anchor:`#clusterauthspec`},"spec.cluster.auth.clientSecretRef":{description:`ClientSecretRef names the Secret that holds the OIDC client secret of
this cluster. Required when clientId is set.`,anchor:`#clusterauthspec`},"spec.cluster.auth.clientSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.cluster.auth.clientSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.cluster.backup":{description:`Backup configures the backups of this cluster. It sets the schedule and
the retention of the primary-storage backups that Zeebe takes, and the
pod of the database dump Job. A preset can set this block, but not
backupStorageRef. The block applies only to a cluster with relational
secondary storage. Only such a cluster has continuous and scheduled
primary-storage backups and the dump Job.`,anchor:`#camundaclusterspec`},"spec.cluster.backup.dump":{description:`Dump configures the Job that writes the logical database to the backup
bucket. A LogicalBackupRDBMS can replace this block as a whole.`,anchor:`#clusterbackupspec`},"spec.cluster.backup.dump.activeDeadlineSeconds":{description:`ActiveDeadlineSeconds is the number of seconds that the dump Job can
run before it fails, counted from its start. When the dump block that
applies does not set it, the Job gets 86400 (24 hours). In the block of
the cluster, an unset value takes the value of the preset. The
spec.dump of a LogicalBackupRDBMS replaces the block of the cluster, so
an unset value there gives 86400, not the value of the cluster. An unset
value in the spec.pod of a DatabaseBackup or a DatabaseRestore also
gives 86400.

The default is large, so that a very large dump can complete. The Job
always has a deadline. A pod that cannot start uses no retry, so
without a deadline a broken Job stays active for the life of the
backup. A lower value fails a stuck dump sooner. A higher value gives a
long dump the time that it needs.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.extraEnv":{description:`ExtraEnv are extra environment variables of the dump pod.

In the spec.dump of a LogicalBackupRDBMS, every name that starts with
PG or UPLOAD_ is reserved, and the API server refuses it. A PG* name is
connection policy, because libpq reads PGHOSTADDR, PGSERVICE,
PGOPTIONS, and more. UPLOAD_* is the upload contract. The variables of
a backup reach only the dump container, never the upload container.
Cloud SDKs read endpoint, proxy, and configuration variables from the
environment, and the author of a backup must not change where the dump
goes.

In the spec.backup.dump of the cluster, no name is reserved, and the
variables reach every container. The cluster owner sets the connection
policy, PGSSLMODE included. The same holds for the spec.pod of a
DatabaseBackup and of a DatabaseRestore.

Unlike the extraEnv of a workload, this list is atomic. One field
manager owns the whole list, because no extension adds entries to a
dump pod.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources of the dump pod. In the
spec.dump of a LogicalBackupRDBMS, every source needs a prefix that
cannot make a PG* or UPLOAD_* name. The writer of the referenced object
chooses its keys. As with ExtraEnv, the sources of a
backup reach only the dump container. The block of the cluster and the
spec.pod of a DatabaseBackup or a DatabaseRestore need no prefix, and
their sources reach every container.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.podAnnotations":{description:`PodAnnotations are extra annotations of the dump pod. A service mesh
sidecar keeps running after the dump finishes, and the Job does not
complete. Set the injection annotation of the mesh to false here.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.podLabels":{description:`PodLabels are extra labels of the dump pod.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.postgresImage":{description:`PostgresImage is the full image reference of the dump container. It
replaces the default postgres:<major> of the upstream registry. Set it
in an air-gapped installation, where the default image is not
available.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.resources":{description:`Resources are the CPU and memory of the dump pod.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.scheduling":{description:`Scheduling holds the scheduling constraints of the dump pod. When set,
it replaces the block of a preset, with no merge.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.backup.dump.scratchVolume":{description:`ScratchVolume is where the pod writes the dump before the upload. When
set, it replaces the block of a preset, with no merge. The dump pod
runs with fsGroup 999, the postgres group. Thus pg_dump can write to a
volume that a storage class gives with the root owner.`,anchor:`#backupdumpspec`},"spec.cluster.backup.dump.scratchVolume.sizeLimit":{description:`SizeLimit is the size of the emptyDir that holds the dump. Set it to
the size the dump needs, with room to spare.`,anchor:`#scratchvolumespec`},"spec.cluster.backup.dump.scratchVolume.storageClassName":{description:`StorageClassName makes the scratch volume a PersistentVolumeClaim of
this class, not an emptyDir. Use it when the dump is larger than the
ephemeral storage of a node.`,anchor:`#scratchvolumespec`},"spec.cluster.backup.primaryStorage":{description:`PrimaryStorage configures the backups that Zeebe takes of its own
primary storage. A point-in-time restore uses them.`,anchor:`#clusterbackupspec`},"spec.cluster.backup.primaryStorage.checkpointInterval":{description:`CheckpointInterval is the interval at which Zeebe writes marker
checkpoints into the log stream, as an ISO 8601 duration of days and
time (P2DT3H, PT15M). Camunda parses no week, month, or year units.
It is the granularity of a point-in-time restore. Defaults to PT15M.`,anchor:`#primarystoragebackupspec`},"spec.cluster.backup.primaryStorage.continuous":{description:`Continuous keeps every log segment until it is backed up, so that a
restore finds a range without gaps. Defaults to true on a relational
cluster with a backupStorageRef. A preset can turn it on for many
clusters, and one cluster can still turn it off.`,anchor:`#primarystoragebackupspec`},"spec.cluster.backup.primaryStorage.retention":{description:`Retention bounds how long Zeebe keeps its primary-storage backups.`,anchor:`#primarystoragebackupspec`},"spec.cluster.backup.primaryStorage.retention.cleanupSchedule":{description:`CleanupSchedule is the interval at which Zeebe looks for backups
outside the window: an ISO 8601 duration, a CRON expression, or
"none". Defaults to PT1H.`,anchor:`#primarystorageretentionspec`},"spec.cluster.backup.primaryStorage.retention.window":{description:`Window is how far back the backups stay available for a restore, as an
ISO 8601 duration of days and time (P7D, PT12H). Camunda parses no
week, month, or year units. Defaults to P7D. It limits the restore
window, so set it at least as long as the recovery point that the
cluster needs. A BackupSchedule can keep database dumps for longer than
this window. A restore of such an old dump is not possible.`,anchor:`#primarystorageretentionspec`},"spec.cluster.backup.primaryStorage.schedule":{description:`Schedule is the interval at which Zeebe takes a primary-storage
backup: an ISO 8601 duration, a CRON expression, or "none". Defaults
to PT1H. Always use a schedule with continuous. Otherwise the log grows
without limit.`,anchor:`#primarystoragebackupspec`},"spec.cluster.backupStorageRef":{description:`BackupStorageRef names an ObjectStorageConfig, in the namespace of
this cluster, for backups.`,anchor:`#camundaclusterspec`},"spec.cluster.connectors":{description:`Connectors configures the connectors runtime.`,anchor:`#camundaclusterspec`},"spec.cluster.connectors.enabled":{description:`Enabled runs the connectors runtime when true. Defaults to false.`,anchor:`#connectorsspec`},"spec.cluster.connectors.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#connectorsspec`},"spec.cluster.connectors.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#connectorsspec`},"spec.cluster.connectors.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#connectorsspec`},"spec.cluster.connectors.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#connectorsspec`},"spec.cluster.connectors.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.connectors.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.connectors.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#connectorsspec`},"spec.cluster.connectors.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#connectorsspec`},"spec.cluster.connectors.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#connectorsspec`},"spec.cluster.connectors.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#connectorsspec`},"spec.cluster.connectors.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.connectors.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.connectors.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.connectors.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.connectors.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.connectors.serviceAccount":{description:`ServiceAccount configures the ServiceAccount of the connectors pods.
When unset, they run under the default ServiceAccount of the namespace.
When set, they run under <name>-connectors, or under name. Only
the annotations of this block go on the account, never the identities
of the buckets. When they carry azure.workload.identity/client-id, the
connectors pods get the label azure.workload.identity/use: "true". The
connectors never run under the cluster ServiceAccount: name must differ
from it, and a spec.serviceAccount.name of default needs this block, or
Ready reports InvalidReference. The name default needs create false. A
preset can set this block, except name.`,anchor:`#connectorsspec`},"spec.cluster.connectors.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.cluster.connectors.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.cluster.connectors.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.cluster.connectors.version":{description:`Version is the version of the connectors bundle image, as a full
semantic version. Use the same minor as the cluster, such as 8.9.x for
a cluster on 8.9. The patch does not follow the cluster patch. Required
when connectors are enabled, unless the resolved release provides it.
Forbidden in a preset.`,anchor:`#connectorsspec`},"spec.cluster.documentStorageRef":{description:`DocumentStorageRef names an ObjectStorageConfig, in the namespace of
this cluster, for document storage.`,anchor:`#camundaclusterspec`},"spec.cluster.externalUrl":{description:`ExternalURL is the external base URL of the cluster. The operator uses
it for OIDC redirect URLs and web application links. It creates no
Ingress.`,anchor:`#camundaclusterspec`},"spec.cluster.extraEnv":{description:`ExtraEnv are extra environment variables of every workload. A
per-component entry wins over an entry here with the same name.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

A CamundaManagementCluster that runs Console and serves this cluster
owns the four CAMUNDA_CONSOLE_PING_ entries. It replaces what you set
under these names. If your entry under one of these names has
valueFrom, the management cluster removes it. One entry cannot hold a
value and a reference together.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#camundaclusterspec`},"spec.cluster.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of
every workload.`,anchor:`#camundaclusterspec`},"spec.cluster.gateway":{description:`Gateway configures the gateway.`,anchor:`#camundaclusterspec`},"spec.cluster.gateway.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#gatewayspec`},"spec.cluster.gateway.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#gatewayspec`},"spec.cluster.gateway.mode":{description:`Mode selects a Deployment of the unified binary (Standalone) or the
embedded gateway of the brokers (Embedded). Defaults to Standalone.
The workload fields have an effect only in Standalone mode. The
exception is extraEnv and extraEnvFrom: in Embedded mode, they apply to
the brokers.`,anchor:`#gatewayspec`},"spec.cluster.gateway.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#gatewayspec`},"spec.cluster.gateway.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#gatewayspec`},"spec.cluster.gateway.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.gateway.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.gateway.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#gatewayspec`},"spec.cluster.gateway.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#gatewayspec`},"spec.cluster.gateway.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#gatewayspec`},"spec.cluster.gateway.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#gatewayspec`},"spec.cluster.gateway.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.gateway.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.gateway.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.gateway.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.gateway.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.indexReplicas":{description:`IndexReplicas is the replica count of each index that the cluster
creates in an Elasticsearch secondary storage. When it is not set, the
nodeCount of the storage contract gives the count: 0 on one node, 1 on
two or more nodes. Without a nodeCount, Camunda keeps its own default.
When indexReplicas is not set and the extraEnv of a process sets a
legacy replica key, that process keeps the value of the key.

The cluster applies the count to its existing indices when it starts.
If the nodes cannot place the count, the operator keeps it and records
an IndexReplicasExceedNodes Warning event on the CamundaCluster. A
relational secondary
storage ignores this field.`,anchor:`#camundaclusterspec`},"spec.cluster.monitoring":{description:`Monitoring configures the monitoring integrations.`,anchor:`#camundaclusterspec`},"spec.cluster.monitoring.serviceMonitor":{description:`ServiceMonitor configures the Prometheus ServiceMonitors. When enabled,
the operator creates one ServiceMonitor for each process, with the name
of the workload. It scrapes /actuator/prometheus on the management port
9600 of a unified process, and on the HTTP port 8080 of connectors.`,anchor:`#clustermonitoringspec`},"spec.cluster.monitoring.serviceMonitor.annotations":{description:`Annotations are extra annotations applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.cluster.monitoring.serviceMonitor.enabled":{description:`Enabled creates the ServiceMonitors (and, for a SearchServer of the
class eck, the exporter) when true. Defaults to false.`,anchor:`#servicemonitorspec`},"spec.cluster.monitoring.serviceMonitor.labels":{description:`Labels are extra labels applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.cluster.operate":{description:`Operate configures the Operate web application.`,anchor:`#camundaclusterspec`},"spec.cluster.operate.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#webappspec`},"spec.cluster.operate.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#webappspec`},"spec.cluster.operate.mode":{description:`Mode selects a Deployment of the unified binary that serves only this
application (Standalone) or the nearest standalone host up the chain
(Embedded). Defaults to Embedded. The workload fields have an effect
only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
Embedded mode, they apply to the host process.`,anchor:`#webappspec`},"spec.cluster.operate.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#webappspec`},"spec.cluster.operate.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#webappspec`},"spec.cluster.operate.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.operate.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.operate.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#webappspec`},"spec.cluster.operate.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#webappspec`},"spec.cluster.operate.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#webappspec`},"spec.cluster.operate.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#webappspec`},"spec.cluster.operate.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.operate.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.operate.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.operate.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.operate.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.pause":{description:`Pause stops the reconciliation of this cluster: the operator changes no
workload and writes no status. It records a Paused event instead. Other
resources that use the cluster, such as a BackupSchedule or a restore,
still act on it. When you delete a paused cluster, the operator still
releases its storage backends. Defaults to false.`,anchor:`#camundaclusterspec`},"spec.cluster.platformConfigRef":{description:`PlatformConfigRef names the cluster-scoped CamundaPlatformConfig that
provides auth, license, and image repositories. Required on a
CamundaCluster, forbidden in a preset.`,anchor:`#camundaclusterspec`},"spec.cluster.podAnnotations":{description:`PodAnnotations are extra annotations of every workload pod. The keys
camunda.io/config-hash and camunda.io/service-account-hash belong to the
operator. A value for them here, or in the podAnnotations of a process,
does not reach the pods.`,anchor:`#camundaclusterspec`},"spec.cluster.podLabels":{description:`PodLabels are extra labels of every workload pod.`,anchor:`#camundaclusterspec`},"spec.cluster.presetRef":{description:`PresetRef names a cluster-scoped CamundaClusterPreset used as the
configuration baseline. The preset doc lists the merge rules.`,anchor:`#camundaclusterspec`},"spec.cluster.releaseRef":{description:`ReleaseRef names a cluster-scoped CamundaRelease that provides the
versions, the pinned images, and the environment of a version. It
merges over the preset and under this spec. Forbidden in a preset.`,anchor:`#camundaclusterspec`},"spec.cluster.scheduling":{description:`Scheduling holds the scheduling constraints of every workload that does
not set its own. When set, it replaces the scheduling block of a preset,
with no merge.`,anchor:`#camundaclusterspec`},"spec.cluster.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.secrets":{description:`Secrets configures the store that the cluster resolves process secrets
from: Kubernetes Secrets, AWS Secrets Manager, or GCP Secret Manager.
Every workload except the connectors reads the store. The AWS and GCP
stores authenticate through the workload identity of serviceAccount.
Needs Camunda 8.10 or later: on an older version, Ready is False with
reason UnsupportedVersion. Forbidden in a preset.`,anchor:`#camundaclusterspec`},"spec.cluster.secrets.cache":{description:`Cache configures the cache of resolved secrets. When it is not set,
Camunda keeps its defaults: a ttl of 20m and a maxSize of 1000.`,anchor:`#secretsspec`},"spec.cluster.secrets.cache.maxSize":{description:`MaxSize is the largest number of secrets in the cache. Camunda
defaults to 1000.`,anchor:`#secretcachespec`},"spec.cluster.secrets.cache.ttl":{description:`TTL is how long the cluster serves a resolved secret from the cache
before it reads the store again. It is a whole number of minutes, at
least 1m. Camunda defaults to 20m.`,anchor:`#secretcachespec`},"spec.cluster.secrets.store":{description:`Store is the one store that the cluster reads secrets from.`,anchor:`#secretsspec`},"spec.cluster.secrets.store.aws":{description:`AWS reads secrets from AWS Secrets Manager.`,anchor:`#secretstorespec`},"spec.cluster.secrets.store.aws.batch":{description:`Batch reads several secrets in one call to AWS. The IAM role then
also needs the action secretsmanager:BatchGetSecretValue.`,anchor:`#awssecretstorespec`},"spec.cluster.secrets.store.aws.batch.enabled":{description:`Enabled turns the batch reads on. Camunda defaults to false.`,anchor:`#secretstorebatchspec`},"spec.cluster.secrets.store.aws.batch.size":{description:`Size is the largest number of secrets in one batch read. Camunda
defaults to 20.`,anchor:`#secretstorebatchspec`},"spec.cluster.secrets.store.aws.containerSecretId":{description:`ContainerSecretID names one AWS secret whose value is a flat JSON
object. Each key of the object is one secret. PathPrefix applies to
this ID too. It cannot be set together with batch.enabled.`,anchor:`#awssecretstorespec`},"spec.cluster.secrets.store.aws.pathPrefix":{description:`PathPrefix is put in front of each secret name to form the AWS secret
ID, with no separator added. For example, the prefix camunda/ and the
secret db-password read the AWS secret camunda/db-password.`,anchor:`#awssecretstorespec`},"spec.cluster.secrets.store.aws.region":{description:`Region is the AWS region of the secrets. When it is not set, Camunda
takes the region from the AWS_REGION variable of the pod or from the
instance metadata of the node.`,anchor:`#awssecretstorespec`},"spec.cluster.secrets.store.file":{description:`File reads secrets from Kubernetes Secrets in the namespace of the
cluster.`,anchor:`#secretstorespec`},"spec.cluster.secrets.store.file.secretRefs":{description:`SecretRefs names the Secrets, in the namespace of the cluster, that
hold the secrets. Each key of a Secret is one secret: the key is the
name of the secret, and the value is its value. Camunda resolves only
a name of letters, digits, _ and -, so a key such as api.key does not
resolve. A missing Secret sets Ready to False with reason
MissingSecret. A key that two listed Secrets hold sets Ready to False
with reason InvalidReference. A changed value takes effect without a
restart of the pods. It arrives after the kubelet updates the files of
the pod and after the cache ttl.`,anchor:`#filesecretstorespec`},"spec.cluster.secrets.store.file.secretRefs.name":{description:`Name is the name of the Secret.`,anchor:`#localsecretref`},"spec.cluster.secrets.store.gcp":{description:`GCP reads secrets from GCP Secret Manager.`,anchor:`#secretstorespec`},"spec.cluster.secrets.store.gcp.containerSecretId":{description:`ContainerSecretID names one GCP secret whose value is a flat JSON
object. Each key of the object is one secret. PathPrefix applies to
this ID too, and the two together are at most 255 characters.`,anchor:`#gcpsecretstorespec`},"spec.cluster.secrets.store.gcp.endpoint":{description:`Endpoint replaces the global Secret Manager endpoint, for example
with a regional endpoint such as
secretmanager.europe-west1.rep.googleapis.com:443.`,anchor:`#gcpsecretstorespec`},"spec.cluster.secrets.store.gcp.pathPrefix":{description:`PathPrefix is put in front of each secret name to form the GCP secret
ID, with no separator added. GCP secret IDs allow letters, digits, _
and - only, so use a prefix such as camunda-.`,anchor:`#gcpsecretstorespec`},"spec.cluster.secrets.store.gcp.projectId":{description:`ProjectID is the GCP project that holds the secrets. When it is not
set, Camunda takes the default project of the application default
credentials, for example from the GKE metadata server. Without one,
the pods fail to start.`,anchor:`#gcpsecretstorespec`},"spec.cluster.serviceAccount":{description:`ServiceAccount configures the ServiceAccount of every workload except
the connectors, which connectors.serviceAccount configures. The
workloads get access to the buckets of backupStorageRef and
documentStorageRef through this identity. When the operator creates
the account, it adds the identity annotation of each bucket that names
one. When the annotations carry azure.workload.identity/client-id, the
pods of these workloads, the backup Jobs included, get the label
azure.workload.identity/use: "true". When name is unset, the account
is <name>-camunda. The pods need no account while neither the cluster
nor its preset sets this block and no referenced bucket uses workload
identity. The operator then deletes the account only when the cluster
owns it, because the operator created it or took it over. An account
of that name that you created stays.`,anchor:`#camundaclusterspec`},"spec.cluster.serviceAccount.annotations":{description:`Annotations to set on the ServiceAccount that the operator creates.
Usually these are workload-identity annotations (IRSA, GCP Workload
Identity, and more) that give the pods access to cloud resources, such
as the snapshot bucket for backups. Except on connectors.serviceAccount
of a CamundaCluster, the operator also adds the identity annotation of
each referenced bucket that names an identity. An annotation set here
wins over it. With create false, the operator sets no annotation. Add them
to the existing ServiceAccount yourself.`,anchor:`#serviceaccountspec`},"spec.cluster.serviceAccount.create":{description:`Create makes the operator create and own the ServiceAccount. Defaults
to true. False names a ServiceAccount that already exists. The operator
then does not create, annotate, or own it. If it does not exist, Ready
reports InvalidReference. Ready does not report it for connectors that
are not enabled. It also does not report it for a component of a
CamundaManagementCluster that does not run.
While create is false, the operator never takes ownership of the
ServiceAccount, because it deletes an owned one with the resource. A
switch to false removes the owner reference from the account that the
operator created. The account then stays when the resource is deleted.
With create true, the operator owns and annotates the account of that
name, also one that it did not create. An account that another
resource controls is not taken over, and the apply fails.`,anchor:`#serviceaccountspec`},"spec.cluster.serviceAccount.name":{description:`Name is the name of the ServiceAccount. When empty, the operator
derives the name from the name of the resource, as the doc of each kind
states. The cloud provider uses this name. A workload identity that
needs no annotation, such as EKS Pod Identity, binds the principal
system:serviceaccount:<namespace>:<name>.`,anchor:`#serviceaccountspec`},"spec.cluster.storage":{description:`Storage names the storage contract of this cluster: a DatabaseConfig
or a SearchConfig, in the namespace of this cluster. Required on a
CamundaCluster, forbidden in a preset. One backend serves one
CamundaCluster. Two contracts that name one address are one backend. If
another cluster already holds the backend, the operator suspends this
cluster with Ready reason StorageAlreadyAttached. The suspension stays
until the other cluster moves to another backend or is deleted.`,anchor:`#camundaclusterspec`},"spec.cluster.storage.database":{description:`Database names a DatabaseConfig in the namespace of the cluster. The
cluster stores its secondary data in that relational database.`,anchor:`#clusterstorage`},"spec.cluster.storage.search":{description:`Search names a SearchConfig in the namespace of the cluster. The
cluster stores its secondary data in that search engine.`,anchor:`#clusterstorage`},"spec.cluster.suspend":{description:`Suspend scales every workload to zero and keeps the data. Defaults to
false. An annotation with the prefix suspension-hold.camunda.io/ on the
CamundaCluster also suspends it, whatever this field says.`,anchor:`#camundaclusterspec`},"spec.cluster.tasklist":{description:`Tasklist configures the Tasklist web application.`,anchor:`#camundaclusterspec`},"spec.cluster.tasklist.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#webappspec`},"spec.cluster.tasklist.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#webappspec`},"spec.cluster.tasklist.mode":{description:`Mode selects a Deployment of the unified binary that serves only this
application (Standalone) or the nearest standalone host up the chain
(Embedded). Defaults to Embedded. The workload fields have an effect
only in Standalone mode. The exception is extraEnv and extraEnvFrom: in
Embedded mode, they apply to the host process.`,anchor:`#webappspec`},"spec.cluster.tasklist.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#webappspec`},"spec.cluster.tasklist.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#webappspec`},"spec.cluster.tasklist.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.tasklist.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.tasklist.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#webappspec`},"spec.cluster.tasklist.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#webappspec`},"spec.cluster.tasklist.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#webappspec`},"spec.cluster.tasklist.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#webappspec`},"spec.cluster.tasklist.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.tasklist.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.tasklist.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.tasklist.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.tasklist.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.version":{description:`Version is the Camunda version to deploy, as a full semantic version.
Required unless the resolved release provides it. Forbidden in a
preset. The operator refuses a version whose minor it does not support,
with Ready reason UnsupportedVersion, also when the version comes from
the release. The operator also refuses a version below the
version that the brokers run, with Ready reason VersionDowngradeRefused.
The annotation camunda.io/allow-version-downgrade on the CamundaCluster,
set to that version, permits it.
The operator also refuses a version more than one minor above the
version that the brokers run, in the same major, with Ready reason
VersionSkipRefused. No annotation permits that move.`,anchor:`#camundaclusterspec`},"spec.cluster.zeebe":{description:`Zeebe configures the brokers.`,anchor:`#camundaclusterspec`},"spec.cluster.zeebe.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#zeebespec`},"spec.cluster.zeebe.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#zeebespec`},"spec.cluster.zeebe.partitions":{description:`Partitions is the number of partitions. Defaults to 1. Once set, it can
neither be decreased nor removed.`,anchor:`#zeebespec`},"spec.cluster.zeebe.persistentVolumeClaimRetentionPolicy":{description:`PersistentVolumeClaimRetentionPolicy says what happens to the broker
volumes when the CamundaCluster is deleted. A scale-down and a
suspension always keep them.`,anchor:`#zeebespec`},"spec.cluster.zeebe.persistentVolumeClaimRetentionPolicy.whenDeleted":{description:`WhenDeleted is what happens to the data volumes when the resource is
deleted. Defaults to Delete. Delete removes them with the resource.
Retain keeps them, and a later resource with the same name attaches
them again.`,anchor:`#persistentvolumeclaimretentionpolicy`},"spec.cluster.zeebe.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#zeebespec`},"spec.cluster.zeebe.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#zeebespec`},"spec.cluster.zeebe.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.zeebe.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.cluster.zeebe.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#zeebespec`},"spec.cluster.zeebe.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#zeebespec`},"spec.cluster.zeebe.replicationFactor":{description:`ReplicationFactor is the number of brokers that hold a copy of each
partition. Defaults to 1. It must not exceed replicas.`,anchor:`#zeebespec`},"spec.cluster.zeebe.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#zeebespec`},"spec.cluster.zeebe.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#zeebespec`},"spec.cluster.zeebe.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.cluster.zeebe.storageClassName":{description:`StorageClassName is the StorageClass of the broker volumes. Defaults to
the default StorageClass of the Kubernetes cluster. The class cannot
change after the broker StatefulSet exists. The API server refuses a
change of a value that the CamundaCluster sets itself. A preset can
change the class, and a cluster that got its class from a preset can
set another one. A cluster whose broker StatefulSet exists, also a
suspended one, then keeps its class and records a
StorageClassChangeIgnored event. A cluster without a broker StatefulSet
takes the new class. Volumes that whenDeleted Retain kept from a
deleted cluster of the same name keep their class.`,anchor:`#zeebespec`},"spec.cluster.zeebe.storageSize":{description:`StorageSize is the size of the data volume of each broker. Defaults to
10Gi. It can only grow. The API server refuses a change of this field
in a CamundaCluster to a smaller value. A smaller value is accepted when
the field was not set before, or when a preset lowers the size. A
cluster whose volumes are already larger then keeps that size and
records a StorageShrinkIgnored event.
When the size grows, the operator expands the existing claims in place.
The storage class must support volume expansion.`,anchor:`#zeebespec`},"spec.deletionPolicy":{description:`DeletionPolicy says what happens to the resources of the plugin
requests when the claim is deleted. Delete deletes them. Orphan keeps
them. Empty means the deletion default that the claim recorded from its
Environment at creation, or Delete when it recorded none. The claim
controller refuses Orphan with the reason NotAllowed when a selected
registration does not support it. The CamundaCluster and the
attachments are always deleted with the claim, under their own
retention rules.`,anchor:`#camundaclusterclaimspec`},"spec.platformConfigRef":{description:`PlatformConfigRef names the CamundaPlatformConfig of the cluster.
Empty means spec.platformConfigRef of the Environment.`,anchor:`#camundaclusterclaimspec`},"spec.plugins":{description:`Plugins are the registrations that the claim selects, one item for
each section and registration. The sections and their registrations
are fixed after creation. Only the parameters of a selection can
change.`,anchor:`#camundaclusterclaimspec`},"spec.plugins.parameters":{description:`Parameters are the parameter values of the selection. Only the
claim-editable parameters of the policy can differ from the policy
values. The claim controller refuses another change with NotAllowed.`,anchor:`#pluginselection`},"spec.plugins.registration":{description:`Registration is the name of the PluginRegistration.`,anchor:`#pluginselection`},"spec.plugins.section":{description:`Section is the name of the PluginSection.`,anchor:`#pluginselection`},"spec.presetRef":{description:`PresetRef names the CamundaClusterPreset of the cluster. When the
namespace belongs to an Environment, the Environment must list the
preset in spec.presets.camundaCluster. The claim controller checks a
change of an existing claim against the current Environment.`,anchor:`#camundaclusterclaimspec`},"spec.releaseRef":{description:`ReleaseRef names the CamundaRelease of the cluster, which sets its
versions. Empty means the default release of the Environment. The
claim controller checks a change of an existing claim against the
current Environment.`,anchor:`#camundaclusterclaimspec`},"spec.suspend":{description:`Suspend scales every workload of the cluster to zero and keeps the
data.`,anchor:`#camundaclusterclaimspec`},status:{description:`status is the state of the claim`,anchor:`#camundaclusterclaim`},"status.cluster":{description:`Cluster names the CamundaCluster of the claim. It is unset until the
claim controller writes the cluster.`,anchor:`#camundaclusterclaimstatus`},"status.cluster.name":{description:`Name is the name of the CamundaCluster, in the namespace of this
object.`,anchor:`#clusterref`},"status.conditions":{description:`Conditions report the state of the claim. Ready is False with reason
NoEnvironment, UnknownEnvironment, NotAllowed, MissingInput,
InvalidReference, SlotConflict, or WiringCycle when a check of the
claim fails. Otherwise Ready follows RequestsReady, ClusterReady, and
AttachmentsReady. When ClusterReady has the reason Creating, Updating,
Failing, Degraded, or Down, its message holds the Ready reason and
message of the CamundaCluster. If the CamundaCluster has no Ready
condition yet, the message says so. With other reasons, such as
Error or PrerequisiteNotMet, the message gives that cause. While the
claim is deleted and waits for objects, Ready is False with the reason
Deleting, and the message names those objects.`,anchor:`#camundaclusterclaimstatus`},"status.environment":{description:`Environment is the Environment of the namespace when the claim was
created. It is empty when no Environment applied.`,anchor:`#camundaclusterclaimstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the cluster claim
controller processed.`,anchor:`#camundaclusterclaimstatus`},"status.requests":{description:`Requests is the state of each PluginRequest of the claim.`,anchor:`#camundaclusterclaimstatus`},"status.requests.name":{description:`Name is the name of the PluginRequest.`,anchor:`#requeststatus`},"status.requests.outputsReady":{description:`OutputsReady is the status of the OutputsReady condition of the
request.`,anchor:`#requeststatus`},"status.requests.ready":{description:`Ready is the status of the Ready condition of the request.`,anchor:`#requeststatus`},"status.requests.registration":{description:`Registration is the name of the PluginRegistration of the request.`,anchor:`#requeststatus`},"status.requests.section":{description:`Section is the name of the PluginSection of the request.`,anchor:`#requeststatus`},"status.resolvedPolicy":{description:`ResolvedPolicy is the policy that the claim recorded from its
Environment at creation. A later change of the Environment does not
change it.`,anchor:`#camundaclusterclaimstatus`},"status.resolvedPolicy.deletionPolicy":{description:`DeletionPolicy is the deletion default of the environment.`,anchor:`#resolvedpolicy`},"status.resolvedPolicy.parameters":{description:`Parameters holds the parameter values and the claim-editable
parameters, by registration name.`,anchor:`#resolvedpolicy`},"status.resolvedPolicy.sections":{description:`Sections holds the policy of each section, by section name.`,anchor:`#resolvedpolicy`}},CamundaManagementClusterClaim:{spec:{description:`spec is the management plane that the claim asks for`,anchor:`#camundamanagementclusterclaim`},"spec.allowVersionDowngrade":{description:`AllowVersionDowngrade confirms one move to lower versions. Clear it after the move.`,anchor:`#camundamanagementclusterclaimspec`},"spec.allowVersionDowngrade.planeUID":{description:`PlaneUID identifies the plane, even after a replacement with the same name.`,anchor:`#managementdowngrade`},"spec.allowVersionDowngrade.sequence":{description:`Sequence is one more than status.downgrade.sequence, starting at one.`,anchor:`#managementdowngrade`},"spec.allowVersionDowngrade.versions":{description:`Versions lists the exact targets for all enabled apps.`,anchor:`#managementdowngrade`},"spec.allowVersionDowngrade.versions.console":{description:`Console is the Console version. It is required while
spec.console is set.`,anchor:`#managementversions`},"spec.allowVersionDowngrade.versions.hub":{description:`Hub is the Hub version, for example 8.10.9. It is required while
spec.hub is set.`,anchor:`#managementversions`},"spec.allowVersionDowngrade.versions.identity":{description:`Identity is the Management Identity version, for example 8.9.10.`,anchor:`#managementversions`},"spec.allowVersionDowngrade.versions.keycloak":{description:`Keycloak is the Keycloak version. It is required in the keycloak mode.
Camunda 8.9 supports only Keycloak 26.`,anchor:`#managementversions`},"spec.allowVersionDowngrade.versions.webModeler":{description:`WebModeler is the Web Modeler version. It is required while
spec.webModeler is set.`,anchor:`#managementversions`},"spec.clusterSelector":{description:`ClusterSelector selects the CamundaClusters that Console and Web
Modeler, or Hub, serve, in the namespaces of the environments. An
unset selector selects no cluster. An empty selector ({}) selects
every cluster.`,anchor:`#camundamanagementclusterclaimspec`},"spec.deletionPolicy":{description:`DeletionPolicy says what happens to the resources of the
PluginRequests of the claim when the claim is deleted. Delete deletes
them. Orphan keeps them. Empty means the deletion default that the
claim recorded from its Environment at creation, or Delete when it
recorded none. The claim controller refuses Orphan with the reason
NotAllowed when a selected registration does not support it. The
CamundaManagementCluster is always deleted with the claim.`,anchor:`#camundamanagementclusterclaimspec`},"spec.environments":{description:`Environments are the names of the Environments that the plane serves.
The plane serves the CamundaClusters in the namespaces of these
environments. The claim controller refuses a name that no Environment
has, with the reason InvalidReference.`,anchor:`#camundamanagementclusterclaimspec`},"spec.management":{description:`Management holds the settings of the plane that the claim can set: the
identity provider, Management Identity, Console, Web Modeler, and Hub.
The release supplies the versions. The database references come from the
management-database section.`,anchor:`#camundamanagementclusterclaimspec`},"spec.management.console":{description:`Console configures Console. While it is unset, the plane has no
Console.`,anchor:`#managementoverrides`},"spec.management.console.externalUrl":{description:`ExternalURL is the URL where browsers reach Console. The claim
controller refuses this field with the reason SlotConflict when the
access section has a selection, because the access section then gives
the URL. Without a selection, set it here.`,anchor:`#consoleoverrides`},"spec.management.console.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#consoleoverrides`},"spec.management.console.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#consoleoverrides`},"spec.management.console.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#consoleoverrides`},"spec.management.console.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#consoleoverrides`},"spec.management.console.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.management.console.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.management.console.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#consoleoverrides`},"spec.management.console.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#consoleoverrides`},"spec.management.console.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#consoleoverrides`},"spec.management.console.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#consoleoverrides`},"spec.management.console.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.console.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.console.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.console.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.management.console.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.hub":{description:`Hub configures Camunda Hub, which replaces Console and Web Modeler in
Camunda 8.10. While it is unset, the plane has no Hub. It excludes
console and webModeler, and it needs Management Identity 8.10 or later.`,anchor:`#managementoverrides`},"spec.management.hub.externalUrl":{description:`ExternalURL is the URL where browsers reach Hub. The claim controller
refuses this field with the reason SlotConflict when the access section
has a selection, because the access section then gives the URL.
Without a selection, set it here.`,anchor:`#huboverrides`},"spec.management.hub.mail":{description:`Mail configures the SMTP server that Hub sends notifications through.
Hub does not start without mail.fromAddress.`,anchor:`#huboverrides`},"spec.management.hub.mail.credentialsSecretRef":{description:`CredentialsSecretRef names the Secret with the user and the password of
the SMTP server. Leave it unset for a server that needs no credentials.`,anchor:`#webmodelermailspec`},"spec.management.hub.mail.credentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.management.hub.mail.credentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.management.hub.mail.credentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.management.hub.mail.fromAddress":{description:`FromAddress is the address that Web Modeler or Hub sends from.`,anchor:`#webmodelermailspec`},"spec.management.hub.mail.fromName":{description:`FromName is the display name of the sender of Web Modeler or Hub mail.`,anchor:`#webmodelermailspec`},"spec.management.hub.mail.smtpHost":{description:`SMTPHost is the host name of the SMTP server.`,anchor:`#webmodelermailspec`},"spec.management.hub.mail.smtpPort":{description:`SMTPPort is the port of the SMTP server. Defaults to 587.`,anchor:`#webmodelermailspec`},"spec.management.hub.mail.tls":{description:`TLS turns STARTTLS on. Defaults to true.`,anchor:`#webmodelermailspec`},"spec.management.hub.restapi":{description:`Restapi configures the workload of the restapi process.`,anchor:`#huboverrides`},"spec.management.hub.restapi.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.management.hub.restapi.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.management.hub.restapi.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.management.hub.restapi.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.management.hub.restapi.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.management.hub.restapi.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.management.hub.restapi.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.management.hub.restapi.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.management.hub.restapi.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.management.hub.restapi.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.management.hub.restapi.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.hub.restapi.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.hub.restapi.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.hub.restapi.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.management.hub.restapi.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.hub.websockets":{description:`Websockets configures the workload of the websockets process.`,anchor:`#huboverrides`},"spec.management.hub.websockets.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.management.hub.websockets.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.management.hub.websockets.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.management.hub.websockets.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.management.hub.websockets.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.management.hub.websockets.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.management.hub.websockets.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.management.hub.websockets.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.management.hub.websockets.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.management.hub.websockets.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.management.hub.websockets.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.hub.websockets.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.hub.websockets.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.hub.websockets.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.management.hub.websockets.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.hub.websocketsExternalUrl":{description:`WebsocketsExternalURL is the URL where browsers get the live updates
of Hub. The claim controller refuses this field with the reason
SlotConflict when the access section has a selection, because the
access section then gives the URL. Without a selection, set it here.`,anchor:`#huboverrides`},"spec.management.identity":{description:`Identity configures Management Identity. The plane always runs it.`,anchor:`#managementoverrides`},"spec.management.identity.admin":{description:`Admin names the first administrator of the plane. Set claimName and
claimValue in the oidc mode, and username in the Keycloak modes.
Management Identity reads it only on its first start.`,anchor:`#identityoverrides`},"spec.management.identity.admin.claimName":{description:`ClaimName is the token claim that identifies the administrator, for
example oid or sub. Set it in the oidc mode. The operator records the
claim as <claimName>=<claimValue> and splits it at the first equals
sign. Thus the name cannot hold an equals sign.`,anchor:`#identityadminspec`},"spec.management.identity.admin.claimValue":{description:`ClaimValue is the value of the claim for the administrator.
Set it in the oidc mode.`,anchor:`#identityadminspec`},"spec.management.identity.admin.email":{description:`Email is the email address of the first Keycloak user. Web Modeler
needs an address for every person who signs in. Thus it is required
when webModeler is set in a Keycloak mode.`,anchor:`#identityadminspec`},"spec.management.identity.admin.passwordSecretRef":{description:`PasswordSecretRef names the Secret key that holds the password of the
first Keycloak user. The operator generates a password when this is
unset.`,anchor:`#identityadminspec`},"spec.management.identity.admin.passwordSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.management.identity.admin.passwordSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.management.identity.admin.username":{description:`Username is the name of the first Keycloak user. Set it in the keycloak
and the externalKeycloak modes. Management Identity creates the user on
its first start. A later change of this field creates a second user and
does not rename the first user.`,anchor:`#identityadminspec`},"spec.management.identity.externalUrl":{description:`ExternalURL is the URL where browsers reach Management Identity. A URL
with a path other than / must use https. The claim controller refuses
this field with the reason SlotConflict when the access section has a
selection, because the access section then gives the URL. Without a
selection, set it here.`,anchor:`#identityoverrides`},"spec.management.identity.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#identityoverrides`},"spec.management.identity.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#identityoverrides`},"spec.management.identity.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#identityoverrides`},"spec.management.identity.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#identityoverrides`},"spec.management.identity.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.management.identity.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.management.identity.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#identityoverrides`},"spec.management.identity.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#identityoverrides`},"spec.management.identity.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#identityoverrides`},"spec.management.identity.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#identityoverrides`},"spec.management.identity.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.identity.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.identity.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.identity.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.management.identity.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.identityProvider":{description:`IdentityProvider selects where users sign in. Exactly one of keycloak,
externalKeycloak, or oidc is set. The mode can change after creation.`,anchor:`#managementoverrides`},"spec.management.identityProvider.externalKeycloak":{description:`ExternalKeycloak connects Management Identity to a Keycloak that you
run.`,anchor:`#managementidentityprovider`},"spec.management.identityProvider.externalKeycloak.adminCredentialsSecretRef":{description:`AdminCredentialsSecretRef names the Secret with the Keycloak
administrator credentials. Management Identity uses them to create the
realm, the clients, and the initial administrator.`,anchor:`#externalkeycloakspec`},"spec.management.identityProvider.externalKeycloak.adminCredentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.management.identityProvider.externalKeycloak.adminCredentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.management.identityProvider.externalKeycloak.adminCredentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.management.identityProvider.externalKeycloak.caBundleSecretRef":{description:`CABundleSecretRef names the Secret key that holds the certificate
authority of Keycloak, in PEM form. The operator signs in to Keycloak to
register the login callbacks of Optimize. It then trusts this authority
and the trust store of its own image. Set it when a public authority did
not sign the certificate of Keycloak. It is valid only with an https
url.`,anchor:`#externalkeycloakspec`},"spec.management.identityProvider.externalKeycloak.caBundleSecretRef.key":{description:`Key is the key in the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.management.identityProvider.externalKeycloak.caBundleSecretRef.name":{description:`Name is the name of the Secret that holds the value.`,anchor:`#localsecretkeyref`},"spec.management.identityProvider.externalKeycloak.realm":{description:`Realm is the realm that Management Identity creates and uses. Empty
means camunda-platform. The realm is part of the issuer, the token, and
the JWKS URLs that Management Identity builds. Thus it holds only
letters, digits, dots, hyphens, and underscores, and its length has a
limit, as the URL has.`,anchor:`#externalkeycloakspec`},"spec.management.identityProvider.externalKeycloak.url":{description:`URL is the URL of Keycloak, with the /auth path when Keycloak has one.
Management Identity uses this URL, so it must resolve from inside the
Kubernetes cluster.

The operator appends /realms/<realm> to this URL, so the URL has no
query and no fragment. The URL is also in the annotations of the Lease
that claims the realm, so its length has a limit.

The URL has no user and no password. The operator does not support a
Keycloak behind a proxy that needs basic authentication.`,anchor:`#externalkeycloakspec`},"spec.management.identityProvider.keycloak":{description:`Keycloak runs Keycloak through the Keycloak Operator. The Keycloak
Operator must be installed on the Kubernetes cluster. The release must supply keycloak.version.`,anchor:`#managementidentityprovider`},"spec.management.identityProvider.keycloak.externalUrl":{description:`ExternalURL is the URL where browsers reach Keycloak, with the /auth
path and no query and no fragment. The claim controller refuses this
field with the reason SlotConflict when the access section has a
selection, because the access section then gives the URL. Without a
selection, set it here.`,anchor:`#keycloakoverrides`},"spec.management.identityProvider.keycloak.podDisruptionBudget":{description:`PodDisruptionBudget limits how many Keycloak pods the drain of a node
can stop at the same time. By default, a Keycloak with two or more
replicas loses at most one pod at a time.`,anchor:`#keycloakoverrides`},"spec.management.identityProvider.keycloak.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.management.identityProvider.keycloak.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.management.identityProvider.keycloak.replicas":{description:`Replicas is the number of Keycloak instances. Defaults to 1.`,anchor:`#keycloakoverrides`},"spec.management.identityProvider.keycloak.resources":{description:`Resources are the CPU and memory of the Keycloak container.`,anchor:`#keycloakoverrides`},"spec.management.identityProvider.keycloak.scheduling":{description:`Scheduling constraints of the Keycloak pods.`,anchor:`#keycloakoverrides`},"spec.management.identityProvider.keycloak.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.identityProvider.keycloak.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.identityProvider.keycloak.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.identityProvider.keycloak.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.management.identityProvider.keycloak.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.identityProvider.oidc":{description:`OIDC connects Management Identity to the identity provider of the
CamundaPlatformConfig of the plane.`,anchor:`#managementidentityprovider`},"spec.management.webModeler":{description:`WebModeler configures Web Modeler. While it is unset, the plane has no
Web Modeler.`,anchor:`#managementoverrides`},"spec.management.webModeler.externalUrl":{description:`ExternalURL is the URL where browsers reach Web Modeler. The claim
controller refuses this field with the reason SlotConflict when the
access section has a selection, because the access section then gives
the URL. Without a selection, set it here.`,anchor:`#webmodeleroverrides`},"spec.management.webModeler.mail":{description:`Mail configures the SMTP server that Web Modeler sends notifications
through. Web Modeler does not start without it.`,anchor:`#webmodeleroverrides`},"spec.management.webModeler.mail.credentialsSecretRef":{description:`CredentialsSecretRef names the Secret with the user and the password of
the SMTP server. Leave it unset for a server that needs no credentials.`,anchor:`#webmodelermailspec`},"spec.management.webModeler.mail.credentialsSecretRef.name":{description:`Name is the name of the Secret that holds the credentials.`,anchor:`#localcredentialssecretref`},"spec.management.webModeler.mail.credentialsSecretRef.passwordKey":{description:`PasswordKey is the key in the Secret that holds the plaintext password.`,anchor:`#localcredentialssecretref`},"spec.management.webModeler.mail.credentialsSecretRef.usernameKey":{description:`UsernameKey is the key in the Secret that holds the plaintext username.`,anchor:`#localcredentialssecretref`},"spec.management.webModeler.mail.fromAddress":{description:`FromAddress is the address that Web Modeler or Hub sends from.`,anchor:`#webmodelermailspec`},"spec.management.webModeler.mail.fromName":{description:`FromName is the display name of the sender of Web Modeler or Hub mail.`,anchor:`#webmodelermailspec`},"spec.management.webModeler.mail.smtpHost":{description:`SMTPHost is the host name of the SMTP server.`,anchor:`#webmodelermailspec`},"spec.management.webModeler.mail.smtpPort":{description:`SMTPPort is the port of the SMTP server. Defaults to 587.`,anchor:`#webmodelermailspec`},"spec.management.webModeler.mail.tls":{description:`TLS turns STARTTLS on. Defaults to true.`,anchor:`#webmodelermailspec`},"spec.management.webModeler.restapi":{description:`Restapi configures the workload of the restapi process.`,anchor:`#webmodeleroverrides`},"spec.management.webModeler.restapi.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.management.webModeler.restapi.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.management.webModeler.restapi.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.management.webModeler.restapi.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.management.webModeler.restapi.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.management.webModeler.restapi.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.management.webModeler.restapi.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.management.webModeler.restapi.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.management.webModeler.restapi.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.management.webModeler.restapi.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.management.webModeler.restapi.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.webModeler.restapi.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.webModeler.restapi.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.webModeler.restapi.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.management.webModeler.restapi.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.webModeler.websockets":{description:`Websockets configures the workload of the websockets process.`,anchor:`#webmodeleroverrides`},"spec.management.webModeler.websockets.extraEnv":{description:`ExtraEnv are extra environment variables of the container of this
process. On a CamundaCluster, an entry here wins over a top-level entry
with the same name. The entries of an embedded web application apply to
its host process.

The list merges by name under server-side apply. Each field manager owns
only the entries that it applies, so an extension controller can add its
own entry next to yours. One applied manifest cannot hold two entries
with the same name.

Two field managers that apply the same name do not conflict, because the
merge is per field inside the entry. One manager can own value and the
other valueFrom. A container rejects an entry that has both, so the API
server refuses to store such an entry.`,anchor:`#workloadspec`},"spec.management.webModeler.websockets.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) of the
container of this process.`,anchor:`#workloadspec`},"spec.management.webModeler.websockets.podAnnotations":{description:`PodAnnotations are extra annotations of the pods of this process. In a
CamundaCluster, the keys camunda.io/config-hash and
camunda.io/service-account-hash belong to the operator, and a value for
them does not reach the pods.`,anchor:`#workloadspec`},"spec.management.webModeler.websockets.podDisruptionBudget":{description:`PodDisruptionBudget limits how many pods of this process the drain of a
node can stop at the same time. By default, a process with two or more
replicas loses at most one pod at a time. It has no effect on an
embedded web application, and none on the importer of a CamundaOptimize,
which runs one pod.`,anchor:`#workloadspec`},"spec.management.webModeler.websockets.podDisruptionBudget.enabled":{description:`Enabled creates the PodDisruptionBudget. Defaults to true.`,anchor:`#poddisruptionbudgetspec`},"spec.management.webModeler.websockets.podDisruptionBudget.maxUnavailable":{description:`MaxUnavailable is how many pods of the workload can be unavailable
during an eviction. Defaults to 1. Zeebe brokers need a majority of the
copies of each partition. With a replicationFactor of 3, at most 1
broker can be unavailable. With 5, at most 2 can.`,anchor:`#poddisruptionbudgetspec`},"spec.management.webModeler.websockets.podLabels":{description:`PodLabels are extra labels of the pods of this process.`,anchor:`#workloadspec`},"spec.management.webModeler.websockets.replicas":{description:`Replicas is the number of pods of this process. Defaults to 1. On a
CamundaCluster it has no effect on an embedded web application.`,anchor:`#workloadspec`},"spec.management.webModeler.websockets.resources":{description:`Resources are the CPU and memory of the container of this process.`,anchor:`#workloadspec`},"spec.management.webModeler.websockets.scheduling":{description:`Scheduling holds the scheduling constraints of the pods of this process.
When set, it replaces all other scheduling blocks for this process, with
no merge. On a CamundaCluster, these are the top-level block and the
block of a preset.`,anchor:`#workloadspec`},"spec.management.webModeler.websockets.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.webModeler.websockets.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.management.webModeler.websockets.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.webModeler.websockets.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.management.webModeler.websockets.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.management.webModeler.websocketsExternalUrl":{description:`WebsocketsExternalURL is the URL where browsers get the live updates
of Web Modeler. The claim controller refuses this field with the
reason SlotConflict when the access section has a selection, because
the access section then gives the URL. Without a selection, set it
here.`,anchor:`#webmodeleroverrides`},"spec.managementAuthConfigName":{description:`ManagementAuthConfigName is the name of the cluster-scoped
ManagementAuthConfig that the plane writes. A CamundaOptimize reads it
through its managementAuthRef. Empty means the name of the claim.`,anchor:`#camundamanagementclusterclaimspec`},"spec.platformConfigRef":{description:`PlatformConfigRef names the CamundaPlatformConfig of the plane. Empty
means the platformConfigRef of the Environment of the namespace of the
claim.`,anchor:`#camundamanagementclusterclaimspec`},"spec.plugins":{description:`Plugins holds the registration that the claim selects for each
section, for example access and management-database. The sections and
their registrations are fixed after creation. Only the parameters can
change.`,anchor:`#camundamanagementclusterclaimspec`},"spec.plugins.parameters":{description:`Parameters are the parameter values of the selection. Only the
claim-editable parameters of the policy can differ from the policy
values. The claim controller refuses another change with NotAllowed.`,anchor:`#pluginselection`},"spec.plugins.registration":{description:`Registration is the name of the PluginRegistration.`,anchor:`#pluginselection`},"spec.plugins.section":{description:`Section is the name of the PluginSection.`,anchor:`#pluginselection`},"spec.releaseRef":{description:`ReleaseRef names a CamundaManagementRelease.
The Environment of the claim namespace must allow each new selection.
Leave it unset to follow the current default.`,anchor:`#camundamanagementclusterclaimspec`},"spec.suspend":{description:`Suspend scales every workload of the plane to zero. The PluginRequests
do not change.`,anchor:`#camundamanagementclusterclaimspec`},status:{description:`status is the state of the claim`,anchor:`#camundamanagementclusterclaim`},"status.conditions":{description:`Conditions report the state of the claim. Ready is False with the
reason NoEnvironment, UnknownEnvironment, NotAllowed, MissingInput,
InvalidReference, SlotConflict, or WiringCycle when the plane claim
controller refuses the claim. The message names the cause. Otherwise
Ready follows RequestsReady and ManagementClusterReady. If both are
True but the database request reports Ready=False for its current
generation, the claim reports Ready=False with that reason and message.
When ManagementClusterReady has the reason Creating, Updating, Failing,
Degraded, or Down, its message holds the Ready reason and message of
the CamundaManagementCluster. If the CamundaManagementCluster has no
Ready condition yet, the message says so. With other reasons, such as
Error or PrerequisiteNotMet, the message gives that cause. While the
claim is deleted and waits for objects, Ready is False with the reason
Deleting, and the message names those objects.`,anchor:`#camundamanagementclusterclaimstatus`},"status.environment":{description:`Environment is the Environment of the namespace of the claim when the
claim was created.`,anchor:`#camundamanagementclusterclaimstatus`},"status.managementCluster":{description:`ManagementCluster names the CamundaManagementCluster of the claim. It
has the name of the claim.`,anchor:`#camundamanagementclusterclaimstatus`},"status.managementCluster.name":{description:`Name is the name of the CamundaManagementCluster.`,anchor:`#managementclusterref`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the plane claim
controller processed.`,anchor:`#camundamanagementclusterclaimstatus`},"status.requests":{description:`Requests lists the PluginRequests of the claim, one for each selected
section.`,anchor:`#camundamanagementclusterclaimstatus`},"status.requests.name":{description:`Name is the name of the PluginRequest.`,anchor:`#requeststatus`},"status.requests.outputsReady":{description:`OutputsReady is the status of the OutputsReady condition of the
request.`,anchor:`#requeststatus`},"status.requests.ready":{description:`Ready is the status of the Ready condition of the request.`,anchor:`#requeststatus`},"status.requests.registration":{description:`Registration is the name of the PluginRegistration of the request.`,anchor:`#requeststatus`},"status.requests.section":{description:`Section is the name of the PluginSection of the request.`,anchor:`#requeststatus`},"status.resolvedPolicy":{description:`ResolvedPolicy is the policy of the environment when the claim was
created. A later change of the environment does not change it.`,anchor:`#camundamanagementclusterclaimstatus`},"status.resolvedPolicy.deletionPolicy":{description:`DeletionPolicy is the deletion default of the environment.`,anchor:`#resolvedpolicy`},"status.resolvedPolicy.parameters":{description:`Parameters holds the parameter values and the claim-editable
parameters, by registration name.`,anchor:`#resolvedpolicy`},"status.resolvedPolicy.sections":{description:`Sections holds the policy of each section, by section name.`,anchor:`#resolvedpolicy`}},Environment:{spec:{description:`spec is the policy of the environment`,anchor:`#environment`},"spec.color":{description:`Color is the color that the fleet manager shows for the environment,
as a hex color such as #2E7D32. It changes nothing for a claim.`,anchor:`#environmentspec`},"spec.databaseServerClasses":{description:`DatabaseServerClasses are the names of the DatabaseServerClasses that
the built-in PostgreSQL of a claim can use: the parameter class of the
registrations database-server and management-database-server. The
claim controller checks a new claim, and a class change of an existing
claim, against the current list. A list that is empty or not set
allows no class. A class that an existing claim already uses stays
allowed when the list drops it.`,anchor:`#environmentspec`},"spec.deletionPolicy":{description:`DeletionPolicy is the deletion policy of a claim of the environment
that sets none itself. Delete deletes the resources of its plugin
requests with the claim. Orphan keeps them. Unset means Delete. A
change applies to new claims only.`,anchor:`#environmentspec`},"spec.displayName":{description:`DisplayName is the name that the fleet manager shows for the
environment, at most 64 characters. It changes nothing for a claim.`,anchor:`#environmentspec`},"spec.managementReleases":{description:`ManagementReleases lists the CamundaManagementReleases that a plane claim can select.`,anchor:`#environmentspec`},"spec.managementReleases.allowed":{description:`Allowed lists the names of the releases that a claim can use.`,anchor:`#environmentreleases`},"spec.managementReleases.default":{description:`Default is the release of a claim that names none. It is one of
allowed.`,anchor:`#environmentreleases`},"spec.namespaceCreation":{description:`NamespaceCreation lets the create flow of the fleet manager create a
namespace in the environment. Unset, the create flow cannot create a
namespace.`,anchor:`#environmentspec`},"spec.namespaceCreation.allowed":{description:`Allowed lets the create flow create a namespace in the environment.`,anchor:`#namespacecreation`},"spec.namespaceCreation.labels":{description:`Labels are fixed labels of a new namespace. Each is a valid label. The
label fleet.camunda.io/environment is not allowed here, because the
create flow sets it.`,anchor:`#namespacecreation`},"spec.namespaceCreation.requiredLabelKeys":{description:`RequiredLabelKeys are label keys, for example team. The create flow
asks for a value of each key and sets the label on the new namespace.
Each key is a valid label key. The key fleet.camunda.io/environment is
not allowed here.`,anchor:`#namespacecreation`},"spec.parameters":{description:`Parameters holds the policy of the parameters of each
PluginRegistration, by registration name and then by parameter name.
A parameter without a policy keeps the value of its registration, and
a claim cannot change it. A change applies to new claims only.`,anchor:`#environmentspec`},"spec.platformConfigRef":{description:`PlatformConfigRef names the CamundaPlatformConfig of a claim of the
environment that names none itself.`,anchor:`#environmentspec`},"spec.presets":{description:`Presets lists, for each preset kind, the presets that a claim of the
environment can use. The claim controller checks a new claim, and a
preset change of an existing claim, against the current lists. A list
that is empty or not set allows no preset of its kind. A preset that
an existing claim already uses stays allowed when a list drops it.`,anchor:`#environmentspec`},"spec.presets.camundaCluster":{description:`CamundaCluster are the names of the CamundaClusterPresets that a
cluster claim can use.`,anchor:`#environmentpresets`},"spec.releases":{description:`Releases lists the CamundaReleases that a claim of the environment can
use. The claim controller checks a new claim, and a release change of
an existing claim, against the current list.`,anchor:`#environmentspec`},"spec.releases.allowed":{description:`Allowed lists the names of the releases that a claim can use.`,anchor:`#environmentreleases`},"spec.releases.default":{description:`Default is the release of a claim that names none. It is one of
allowed.`,anchor:`#environmentreleases`},"spec.searchServerClasses":{description:`SearchServerClasses are the names of the SearchServerClasses that the
built-in search server of a claim can use: the parameter class of the
registration search-server. The claim controller checks a new claim,
and a class change of an existing claim, against the current list. A
list that is empty or not set allows no class. A class that an existing
claim already uses stays allowed when the list drops it.`,anchor:`#environmentspec`},"spec.sections":{description:`Sections holds the policy of each PluginSection, by section name. A
claim of the environment can select only a registration that the
policy of its section allows. A section that is not listed offers
only the empty option. A change applies to new claims only.`,anchor:`#environmentspec`},status:{description:`status is the state of the environment`,anchor:`#environment`},"status.conditions":{description:`Conditions report the state of the environment. Ready is False with
reason InvalidReference when a release, preset, platform config,
section, or registration that the spec names does not exist. The
message names each missing object.`,anchor:`#environmentstatus`},"status.namespaces":{description:`Namespaces is the number of namespaces that carry the label of this
environment. It is unset until the environment controller counts the
namespaces.`,anchor:`#environmentstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation that the environment
controller processed.`,anchor:`#environmentstatus`}}},"plugins.camunda.io":{Grant:{spec:{description:`spec defines the desired state of Grant`,anchor:`#grant`},"spec.cluster":{description:`Cluster names the CamundaCluster whose identity gets the permission,
in the namespace of the grant. It cannot change after the grant is
created.`,anchor:`#grantspec`},"spec.cluster.name":{description:`Name is the name of the CamundaCluster, in the namespace of this
object.`,anchor:`#clusterref`},"spec.format":{description:`Format is the format of the fragment. It cannot change after the
grant is created.`,anchor:`#grantspec`},"spec.fragment":{description:`Fragment is one permission statement, filled in from the template. It
is a JSON object.`,anchor:`#grantspec`},"spec.template":{description:`Template is the name of the grant template in the registration that
the fragment is rendered from. It cannot change after the grant is
created.`,anchor:`#grantspec`},status:{description:`status defines the observed state of Grant`,anchor:`#grant`},"status.conditions":{description:`Conditions are Applied, MatchesTemplate, and Ready. Applied is False
with reason OverCeiling, OverSizeLimit, or Rejected when the identity
extension refuses the fragment. MatchesTemplate is False with reason
TemplateChanged when the fragment no longer matches its template.
Ready is True with reason Healthy when both are True. Otherwise Ready
has the reason and the message of the first of them that is False.`,anchor:`#grantstatus`}},PluginRegistration:{spec:{description:`spec defines the option`,anchor:`#pluginregistration`},"spec.choices":{description:`Choices are the presets or existing resources that a claim can pick
for a parameter. The claim stores the name of the pick in its
parameters. Display only. No controller reads it.`,anchor:`#pluginregistrationspec`},"spec.choices.name":{description:`Name is the value that the claim stores when it picks the choice.`,anchor:`#choice`},"spec.choices.specs":{description:`Specs are the facts that the fleet manager shows for the choice, for
example the version, the node count, or the memory.`,anchor:`#choice`},"spec.choices.specs.label":{description:`Label names the fact.`,anchor:`#choicespec`},"spec.choices.specs.value":{description:`Value is the value of the fact.`,anchor:`#choicespec`},"spec.claimEditable":{description:`ClaimEditable lists the parameters that a claim can change when no
Environment says otherwise.`,anchor:`#pluginregistrationspec`},"spec.controller":{description:`Controller names the plugin controller that serves the option and its
version. Display only. No controller reads it.`,anchor:`#pluginregistrationspec`},"spec.controller.name":{description:`Name is the name of the plugin controller.`,anchor:`#controllerinfo`},"spec.controller.version":{description:`Version is the version of the plugin controller, from its build info.`,anchor:`#controllerinfo`},"spec.deletionPolicies":{description:`DeletionPolicies lists the deletion policies that the plugin supports.
Every plugin supports Delete.`,anchor:`#pluginregistrationspec`},"spec.description":{description:`Description says what the option does. Display only. No controller
reads it.`,anchor:`#pluginregistrationspec`},"spec.docsUrl":{description:`DocsURL is the address of the documentation of the option. Display
only. No controller reads it.`,anchor:`#pluginregistrationspec`},"spec.grantTemplates":{description:`GrantTemplates are the permission statements that the option asks for,
one Grant for each template. Each name is unique.`,anchor:`#pluginregistrationspec`},"spec.grantTemplates.description":{description:`Description says what the permission is for.`,anchor:`#granttemplate`},"spec.grantTemplates.format":{description:`Format is the format of the statement.`,anchor:`#granttemplate`},"spec.grantTemplates.name":{description:`Name is the name of the template. A Grant names the template it was
rendered from.`,anchor:`#granttemplate`},"spec.grantTemplates.requiresInputs":{description:`RequiresInputs names the inputs that must have a value before the
plugin writes the grant.`,anchor:`#granttemplate`},"spec.grantTemplates.template":{description:`Template is the statement, with Go template placeholders such as
{{ .parameters.x }} and {{ .outputs.x }}. It is a JSON object, like
the fragment of a Grant.`,anchor:`#granttemplate`},"spec.inputs":{description:`Inputs declares the values that the option reads from the outputs of
other sections. Each name is unique.`,anchor:`#pluginregistrationspec`},"spec.inputs.formats":{description:`Formats lists the formats of the value that the registration accepts,
for example aws-kms-arn. Empty accepts every format.`,anchor:`#inputdecl`},"spec.inputs.from":{description:`From names the output that gives the value, in the form
<section>/<output>.`,anchor:`#inputdecl`},"spec.inputs.name":{description:`Name is the name of the input. The request carries its value under
this name.`,anchor:`#inputdecl`},"spec.inputs.required":{description:`Required refuses a selection of the option when the input has no value.`,anchor:`#inputdecl`},"spec.label":{description:`Label is the name of the option in the fleet manager. It names the
outcome, for example "New S3 bucket". Display only. No controller reads
it.`,anchor:`#pluginregistrationspec`},"spec.limits":{description:`Limits are the values that the plugin chart fixes, which no
Environment and no claim can change, for example a permissions
boundary. The plugin enforces them from its chart. Display only. No
controller reads it.`,anchor:`#pluginregistrationspec`},"spec.limits.description":{description:`Description says what the limit means for a claim.`,anchor:`#limit`},"spec.limits.label":{description:`Label names the limit.`,anchor:`#limit`},"spec.limits.value":{description:`Value is the value of the limit.`,anchor:`#limit`},"spec.metricQueries":{description:`MetricQueries are the Prometheus queries that the fleet manager shows
for a request of the option. Display only. No controller reads it.`,anchor:`#pluginregistrationspec`},"spec.metricQueries.label":{description:`Label names the metric.`,anchor:`#metricquery`},"spec.metricQueries.query":{description:`Query is PromQL with Go template placeholders, for example
{{ .namespace }} and {{ .pods }}.`,anchor:`#metricquery`},"spec.metricQueries.unit":{description:`Unit is the unit of the value, for example bytes.`,anchor:`#metricquery`},"spec.mode":{description:`Mode says whether a new claim selects the option when no Environment
exists.`,anchor:`#pluginregistrationspec`},"spec.operatorVersions":{description:`OperatorVersions is the semver range of the operator versions that the
plugin supports, for example ">=0.3.0 <1.0.0". The operator reports a
range that does not hold its version, or that is not a valid range.`,anchor:`#pluginregistrationspec`},"spec.outputs":{description:`Outputs declares the values that the plugin writes to the status of a
request. It includes the outputs of each section that the option
serves. Each key is unique.`,anchor:`#pluginregistrationspec`},"spec.outputs.description":{description:`Description says what the value is.`,anchor:`#outputdecl`},"spec.outputs.format":{description:`Format is the format of the value, for example aws-kms-arn.`,anchor:`#outputdecl`},"spec.outputs.key":{description:`Key is the key of the output in the status of the request. It starts
with a letter and holds only letters and digits.`,anchor:`#outputdecl`},"spec.parameterValues":{description:`ParameterValues are the parameter values that the admin set in the
plugin chart. An Environment can override them.`,anchor:`#pluginregistrationspec`},"spec.parameters":{description:`Parameters is the OpenAPI v3 schema of the parameters of a request for
the option.`,anchor:`#pluginregistrationspec`},"spec.sections":{description:`Sections lists the names of the PluginSections that the option serves.`,anchor:`#pluginregistrationspec`},"spec.serviceAccount":{description:`ServiceAccount is the ServiceAccount of the plugin controller. The app
shows it. The API server admits a Grant for the option only from a
requester that has the RBAC verb serve on this registration.`,anchor:`#pluginregistrationspec`},"spec.serviceAccount.name":{description:`Name is the name of the ServiceAccount.`,anchor:`#serviceaccountref`},"spec.serviceAccount.namespace":{description:`Namespace is the namespace of the ServiceAccount.`,anchor:`#serviceaccountref`},status:{description:`status defines the observed state of PluginRegistration`,anchor:`#pluginregistration`},"status.conditions":{description:`Conditions holds Accepted and Ready. The operator sets Accepted. Its
False reasons are SectionMissing, OperatorVersionUnsupported, and
DefaultConflict. The plugin controller sets Ready from its health and
its credentials. On the built-in registrations whose requests the
operator serves, the operator sets Ready. The fleet manager offers the
option only when both are True.`,anchor:`#pluginregistrationstatus`},"status.observedGeneration":{description:`ObservedGeneration is the last generation of the registration that the
plugin controller processed. Only the plugin controller sets it, so the
field is absent until the plugin controller processes the registration.
The operator is the plugin controller of the built-in registrations
whose requests it serves.`,anchor:`#pluginregistrationstatus`}},PluginRequest:{spec:{description:`spec defines the desired state of PluginRequest`,anchor:`#pluginrequest`},"spec.claimRef":{description:`ClaimRef names the claim that wrote the request. It cannot change
after the request is created.`,anchor:`#pluginrequestspec`},"spec.claimRef.kind":{description:`Kind is the kind of the claim.`,anchor:`#claimref`},"spec.claimRef.name":{description:`Name is the name of the claim, in the namespace of the request.`,anchor:`#claimref`},"spec.deletionPolicy":{description:`DeletionPolicy says what the plugin does with the resources of the
request when the request is deleted. The claim controller copies it
from the claim before it deletes the request.`,anchor:`#pluginrequestspec`},"spec.inputs":{description:`Inputs are the values of the inputs of the registration, by input
name. The claim controller resolves them from the outputs of other
requests of the same claim.`,anchor:`#pluginrequestspec`},"spec.parameters":{description:`Parameters are the settings of the request, as free-form JSON. The
plugin checks them against the parameter schema of the registration.`,anchor:`#pluginrequestspec`},"spec.registration":{description:`Registration is the name of the PluginRegistration that serves the
request. It cannot change after the request is created.`,anchor:`#pluginrequestspec`},"spec.section":{description:`Section is the name of the PluginSection that the request fills. It
cannot change after the request is created.`,anchor:`#pluginrequestspec`},"spec.target":{description:`Target names the resource that the request serves, before the
resource exists. target.kind and target.name cannot change after the
request is created.`,anchor:`#pluginrequestspec`},"spec.target.additionalServiceAccounts":{description:`AdditionalServiceAccounts are the names of more ServiceAccounts that
the cloud identity of the request also trusts. Examples are the
ServiceAccounts of the built-in storage that takes the backup storage
input. Each name is a ServiceAccount in the namespace of the request.
A name with a namespace part is refused, so that a request never makes
a cloud identity trust a ServiceAccount of another namespace.`,anchor:`#targetref`},"spec.target.kind":{description:`Kind is the kind of the resource, for example CamundaCluster.`,anchor:`#targetref`},"spec.target.name":{description:`Name is the name of the resource, in the namespace of the request.`,anchor:`#targetref`},"spec.target.serviceAccountName":{description:`ServiceAccountName is the ServiceAccount that the pods of the resource
run under.`,anchor:`#targetref`},status:{description:`status defines the observed state of PluginRequest`,anchor:`#pluginrequest`},"status.conditions":{description:`Conditions are OutputsReady and Ready. OutputsReady is True when the
outputs are written for the current generation. Ready is False with
reason GrantRejected while a Grant of the request has Ready=False.
Ready is False with reason WaitingForGrants while no Grant of the
request has Ready=False and a Grant does not have Ready=True yet. Ready
is False with reason WaitingForEndpoints while an access request waits
for the endpoints of its target. Ready is False with reason
InvalidParameters when the parameters do not pass the registration.
The plugin sets the other reasons.`,anchor:`#pluginrequeststatus`},"status.links":{description:`Links are named URLs about the request, for example the console page
of a bucket, for display only.`,anchor:`#pluginrequeststatus`},"status.links.name":{description:`Name names the link.`,anchor:`#link`},"status.links.url":{description:`URL is the address of the link.`,anchor:`#link`},"status.observedGeneration":{description:`ObservedGeneration is the generation of the spec that the plugin
processed last.`,anchor:`#pluginrequeststatus`},"status.outputs":{description:`Outputs are the values that the plugin publishes for the request, by
output key. A reader trusts them only while OutputsReady is True and
the observedGeneration of that condition equals metadata.generation.`,anchor:`#pluginrequeststatus`},"status.podSelector":{description:`PodSelector selects the pods that the plugin runs for the request, for
display only.`,anchor:`#pluginrequeststatus`},"status.resources":{description:`Resources are the resources that the plugin made for the request, in
the cluster or in a cloud, for display only.`,anchor:`#pluginrequeststatus`},"status.resources.id":{description:`ID is the identifier of the resource in its system, for example an ARN.`,anchor:`#resourceref`},"status.resources.kind":{description:`Kind is the kind of the resource, for example S3Bucket or StorageClass.`,anchor:`#resourceref`},"status.resources.location":{description:`Location is where the resource is, for example a cloud region.`,anchor:`#resourceref`},"status.resources.name":{description:`Name is the name of the resource.`,anchor:`#resourceref`},"status.resources.onOrphan":{description:`OnOrphan says what happens to the resource with the deletion policy
Orphan.`,anchor:`#resourceref`},"status.resources.role":{description:`Role says what the resource does for the request.`,anchor:`#resourceref`},"status.summary":{description:`Summary is a list of facts about the request, for display only. No
controller reads it. The first item is the headline.`,anchor:`#pluginrequeststatus`},"status.summary.label":{description:`Label names the fact.`,anchor:`#summaryitem`},"status.summary.severity":{description:`Severity is the weight of the fact. The fleet manager lists Warning
and Error items as warnings.`,anchor:`#summaryitem`},"status.summary.value":{description:`Value is the value of the fact.`,anchor:`#summaryitem`},"status.summaryTime":{description:`SummaryTime is when the plugin wrote the summary last, for display
only.`,anchor:`#pluginrequeststatus`}},PluginSection:{spec:{description:`spec defines the section`,anchor:`#pluginsection`},"spec.appliesTo":{description:`AppliesTo lists the claim kinds that can select an option of the
section. A claim of another kind that selects one is refused with
NotAllowed. For that kind, the section is never required, also when the
Environment marks it required.`,anchor:`#pluginsectionspec`},"spec.description":{description:`Description says what the section is for. Display only. No controller
reads it.`,anchor:`#pluginsectionspec`},"spec.emptyOptionLabel":{description:`EmptyOptionLabel is the label of the option that selects nothing, for
example "No backups". When it is empty, the section has no empty
option. Display only. No controller reads it.`,anchor:`#pluginsectionspec`},"spec.label":{description:`Label is the name of the section in the fleet manager, for example
"Backup storage". Display only. No controller reads it.`,anchor:`#pluginsectionspec`},"spec.order":{description:`Order is the position of the section in the create flow. A section
with a lower value comes first. Display only. No controller reads it.`,anchor:`#pluginsectionspec`},"spec.outputs":{description:`Outputs declares the outputs that every registration of the section
writes.`,anchor:`#pluginsectionspec`},"spec.outputs.description":{description:`Description says what the value is.`,anchor:`#outputdecl`},"spec.outputs.format":{description:`Format is the format of the value, for example aws-kms-arn.`,anchor:`#outputdecl`},"spec.outputs.key":{description:`Key is the key of the output in the status of the request. It starts
with a letter and holds only letters and digits.`,anchor:`#outputdecl`},"spec.selection":{description:`Selection says how many options of the section one claim can select.`,anchor:`#pluginsectionspec`},"spec.slot":{description:`Slot names the fields of the generated resource that the outputs of
the section fill. When it is empty, the outputs are only inputs of
other registrations.`,anchor:`#pluginsectionspec`}}},"providers.camunda.io":{CloudNativePGSettings:{spec:{description:`spec defines the settings of CloudNativePGSettings`,anchor:`#cloudnativepgsettings`},"spec.archive":{description:`Archive configures the continuous archive of a server that asks for
point-in-time recovery.`,anchor:`#cloudnativepgsettingsspec`},"spec.archive.baseBackupSchedule":{description:`BaseBackupSchedule is when the server takes a base backup. It is the
six-field cron of CloudNativePG (seconds first, in UTC), or one of the
descriptors @yearly, @annually, @monthly, @weekly, @daily, @midnight,
@hourly and @every. The first base backup runs on the primary as soon
as the primary is healthy and Barman is ready, whatever the schedule
says. Recovery from the archive requires that backup to complete.

The API server refuses the five-field cron of a Kubernetes CronJob.
CloudNativePG reads the first field as seconds, so a five-field value
runs at a different time than intended.

Each field has the bounds that CloudNativePG accepts. Seconds and
minutes take 0-59, and hours take 0-23. The day of the month takes
1-31, and the month takes 1-12 or JAN-DEC. The day of the week takes
0-6 or SUN-SAT. The schema cannot find a range whose first value is
above its second, such as FRI-MON. The operator refuses such a range:
each class that points to these settings reports Accepted False with
the reason InvalidParameters.

A step has at most three digits. An @every number has at most six
digits on each side of the point. These limits are stricter than the
parser of CloudNativePG. That parser accepts a longer number, then
overflows and stops taking base backups.`,anchor:`#cloudnativepgarchive`},"spec.imageRepository":{description:`ImageRepository is the repository of the PostgreSQL image, for example
a mirror in an air-gapped cluster. The tag is the major version of the
server, so a replacement must publish the same tags.`,anchor:`#cloudnativepgsettingsspec`},"spec.monitoring":{description:`Monitoring configures the Prometheus scraping integration.`,anchor:`#cloudnativepgsettingsspec`},"spec.monitoring.podMonitor":{description:`PodMonitor configures the Prometheus PodMonitor over the instance pods.`,anchor:`#cloudnativepgmonitoring`},"spec.monitoring.podMonitor.annotations":{description:`Annotations are extra annotations applied to the PodMonitor.`,anchor:`#podmonitorspec`},"spec.monitoring.podMonitor.enabled":{description:`Enabled creates the PodMonitor when true. Defaults to false.`,anchor:`#podmonitorspec`},"spec.monitoring.podMonitor.interval":{description:`Interval is how often Prometheus scrapes the pods, as a Prometheus
duration such as 30s. Empty leaves the interval to the Prometheus
configuration.`,anchor:`#podmonitorspec`},"spec.monitoring.podMonitor.labels":{description:`Labels are extra labels applied to the PodMonitor.`,anchor:`#podmonitorspec`},"spec.parameters":{description:`Parameters are the default PostgreSQL parameters of each server, by
name. A server that sets a parameter of the same name in spec.parameters
uses its own value. The API server refuses the same names as on a
DatabaseServer.

Each server also refuses the names and values that a DatabaseServer
describes, and CloudNativePG refuses some more. ParametersReady on each
server reports them, and the other parameters still apply. A change of
some parameters restarts the instances of each server.`,anchor:`#cloudnativepgsettingsspec`},"spec.podAnnotations":{description:`PodAnnotations are extra annotations applied to the instance pods.`,anchor:`#cloudnativepgsettingsspec`},"spec.podLabels":{description:`PodLabels are extra labels applied to the instance pods.`,anchor:`#cloudnativepgsettingsspec`},"spec.scheduling":{description:`Scheduling holds the scheduling constraints of the instance pods.`,anchor:`#cloudnativepgsettingsspec`},"spec.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.storageClassName":{description:`StorageClassName is the StorageClass of the data volumes. A server that
names a StorageClass of its own uses that one. When both are unset, the
volumes use the default StorageClass of the Kubernetes cluster.`,anchor:`#cloudnativepgsettingsspec`},"spec.walStorageSize":{description:`WALStorageSize puts the write-ahead log of each instance on a separate
volume of this size. When unset, the log stays on the data volume.`,anchor:`#cloudnativepgsettingsspec`}},ECKSettings:{spec:{description:`spec defines the settings of ECKSettings`,anchor:`#ecksettings`},"spec.extraEnv":{description:`ExtraEnv are extra environment variables for every Elasticsearch node.
Each ConfigMap and Secret that a variable reads must exist in the
namespace of every server of each class that points to these settings.
A reference with optional set to true can be missing.`,anchor:`#ecksettingsspec`},"spec.extraEnvFrom":{description:`ExtraEnvFrom are extra environment sources (ConfigMaps, Secrets) for
every Elasticsearch node. Each source without optional set to true must
exist in the namespace of every server of each class that points to
these settings.`,anchor:`#ecksettingsspec`},"spec.monitoring":{description:`Monitoring configures the Prometheus scraping integration.`,anchor:`#ecksettingsspec`},"spec.monitoring.exporter":{description:`Exporter tunes the exporter Deployment.`,anchor:`#eckmonitoring`},"spec.monitoring.exporter.image":{description:`Image overrides the exporter image. Defaults to the pinned
quay.io/prometheuscommunity/elasticsearch-exporter release of the
operator.`,anchor:`#eckexporter`},"spec.monitoring.exporter.resources":{description:`Resources are the CPU and memory of the exporter container.`,anchor:`#eckexporter`},"spec.monitoring.serviceMonitor":{description:`ServiceMonitor configures the exporter and the Prometheus
ServiceMonitor.`,anchor:`#eckmonitoring`},"spec.monitoring.serviceMonitor.annotations":{description:`Annotations are extra annotations applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.monitoring.serviceMonitor.enabled":{description:`Enabled creates the ServiceMonitors (and, for a SearchServer of the
class eck, the exporter) when true. Defaults to false.`,anchor:`#servicemonitorspec`},"spec.monitoring.serviceMonitor.labels":{description:`Labels are extra labels applied to the ServiceMonitor.`,anchor:`#servicemonitorspec`},"spec.persistentVolumeClaimRetentionPolicy":{description:`PersistentVolumeClaimRetentionPolicy says what happens to the data
volumes when a SearchServer is deleted. Suspension always keeps them.`,anchor:`#ecksettingsspec`},"spec.persistentVolumeClaimRetentionPolicy.whenDeleted":{description:`WhenDeleted is what happens to the data volumes when the resource is
deleted. Defaults to Delete. Delete removes them with the resource.
Retain keeps them, and a later resource with the same name attaches
them again.`,anchor:`#persistentvolumeclaimretentionpolicy`},"spec.podAnnotations":{description:`PodAnnotations are extra annotations applied to the Elasticsearch pods.
The key camunda.io/service-account-hash belongs to the operator, and a
value for it does not reach the pods.`,anchor:`#ecksettingsspec`},"spec.podLabels":{description:`PodLabels are extra labels applied to the Elasticsearch pods.`,anchor:`#ecksettingsspec`},"spec.scheduling":{description:`Scheduling holds the scheduling constraints of the Elasticsearch pods.`,anchor:`#ecksettingsspec`},"spec.scheduling.nodeAffinity":{description:`NodeAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.scheduling.podAffinity":{description:`PodAffinity rules for the pods.`,anchor:`#schedulingspec`},"spec.scheduling.podAntiAffinity":{description:`PodAntiAffinity rules for the pods. When this field is absent, the pods
of a Camunda process prefer separate nodes: the operator adds one
preferred rule with the topology key kubernetes.io/hostname. An empty
value ({}) turns that rule off, and a value with rules replaces it.
Elasticsearch and PostgreSQL pods prefer separate nodes too, and the
field has the same effect on them. A rule without a labelSelector
selects the pods of the same workload. The pod of a dump Job gets no
default rule and no default labelSelector.`,anchor:`#schedulingspec`},"spec.scheduling.tolerations":{description:`Tolerations for the pods.`,anchor:`#schedulingspec`},"spec.scheduling.topologySpreadConstraints":{description:`TopologySpreadConstraints spread the pods over zones, nodes, or another
topology. A constraint without a labelSelector counts the pods of the
same workload. The pod of a dump Job gets no default labelSelector.`,anchor:`#schedulingspec`},"spec.secureSettings":{description:`SecureSettings are Secrets that ECK loads into the keystore of every
node. Each Secret must exist in the namespace of every server of each
class that points to these settings. The operator adds the credentials
of the backupStorage of a server to the keystore itself. Use this field
for all other keystore entries.`,anchor:`#ecksettingsspec`},"spec.secureSettings.entries":{description:`Entries maps single keys to keystore entries. An empty list loads
every key of the Secret under its own name.`,anchor:`#securesettingssource`},"spec.secureSettings.entries.key":{description:`Key in the Secret.`,anchor:`#securesettingentry`},"spec.secureSettings.entries.path":{description:`Path is the keystore entry that the key becomes, for example
s3.client.default.access_key.`,anchor:`#securesettingentry`},"spec.secureSettings.secretName":{description:`SecretName is the Secret, in the namespace of the server that loads
it.`,anchor:`#securesettingssource`},"spec.storageClassName":{description:`StorageClassName is the StorageClass of the data volumes. A server that
names a StorageClass of its own uses that one. When both are unset, the
volumes use the default StorageClass of the Kubernetes cluster. The
StorageClass of a server cannot change after its ECK Elasticsearch
resource exists. A server whose ECK resource exists keeps its
StorageClass and records a StorageClassChangeIgnored event. A server
without an ECK resource takes the new StorageClass, also a suspended
server when it resumes. Volumes that a suspension or whenDeleted Retain
kept keep their StorageClass.`,anchor:`#ecksettingsspec`}}}}})))()}var f;function p(){return(p=e((()=>{f=`https://konsole-is.github.io/camunda-operator/`})))()}function m(e,t,a){let n=_(u,e),i=n&&_(n,t),r=i&&_(i,a);return r?.description?r:void 0}function h(e,t,a){for(let n=a.length;n>0;n--){let i=m(e,t,a.slice(0,n).join(`.`));if(i)return i}}function g(e){let t={};for(let a of e){if(!a.docNames)continue;let{kind:e}=a.target,n=h(o[e].group,e,a.docNames);n&&(t[a.key]=n)}return t}function _(e,t){return Object.hasOwn(e,t)?e[t]:void 0}function v(){return(v=e((()=>{d(),r()})))()}function y({label:e,doc:t,operatorVersion:a,defaultOpen:n=!1}){let i=(0,x.useId)(),[r,o]=(0,x.useState)(n),s=(0,x.useRef)(null);return t?.description?(0,b.jsxs)(`span`,{className:`relative inline-flex align-middle`,onMouseEnter:()=>o(!0),onMouseLeave:e=>{e.currentTarget.contains(document.activeElement)||o(!1)},onFocus:()=>o(!0),onBlur:e=>{e.currentTarget.contains(e.relatedTarget)||o(!1)},onKeyDown:e=>{e.key===`Escape`&&(s.current?.focus(),o(!1))},children:[(0,b.jsx)(`button`,{ref:s,type:`button`,"aria-label":`About ${e}`,"aria-expanded":r,"aria-controls":i,className:`inline-flex size-6 items-center justify-center rounded-full text-muted outline-none hover:text-text focus-visible:ring-3 focus-visible:ring-ring/50`,children:(0,b.jsx)(c,{"aria-hidden":!0,className:`size-4`})}),r&&(0,b.jsx)(`span`,{className:`absolute top-full left-0 z-20 pt-1`,ref:e=>{if(!e)return;let{left:t,right:a}=e.getBoundingClientRect(),n=a-document.documentElement.clientWidth;n>0&&(e.style.left=`${-Math.min(n,t)}px`)},children:(0,b.jsxs)(`span`,{id:i,role:`note`,className:`flex w-72 max-w-[calc(100vw-2rem)] flex-col gap-2 rounded-md border border-border bg-panel-2 p-3 text-sm font-normal text-text-2 shadow-lg`,children:[t.description.split(/\n{2,}/).map(e=>e.replace(/\s*\n\s*/g,` `).trim()).map((e,t)=>(0,b.jsx)(`span`,{children:e},t)),(0,b.jsx)(`a`,{href:function(e,t){let a=/^v?(\d+)\.(\d+)\.\d+$/.exec(e),n=a?`${a[1]}.${a[2]}`:`dev`;return`${f}${n}/crds/api-reference/${t}`}(a,t.anchor),target:`_blank`,rel:`noreferrer`,className:`relative text-info underline-offset-4 hit-area hover:underline`,children:`API reference`})]})})]}):null}var b,x;function S(){return(S=e((()=>{b=a(),l(),x=t(),p()})))()}export{v as a,g as i,S as n,m as r,y as t};