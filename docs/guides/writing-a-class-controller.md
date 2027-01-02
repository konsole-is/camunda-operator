# Write a class controller

This guide is for the author of a controller that provides a [DatabaseServer](../crds/databaseserver.md) through another provider, for example a managed PostgreSQL service of a cloud. A [DatabaseServerClass](../crds/databaseserverclass.md) names such a controller in `spec.controller`. The controller serves each class that names it and each server of those classes. A plugin chart usually installs the controller. You can write it in any language. For a controller of a [SearchServerClass](../crds/searchserverclass.md), read [Write a search class controller](writing-a-search-class-controller.md) too.

The operator brings one class controller, `camunda.io/cloudnative-pg`. It follows the rules of this guide. Where it helps, a section says what that controller does.

The examples use the controller `example.com/managed-postgres`. It reads settings of the kind `ManagedPostgresSettings` in the group `example.com`. It runs in the namespace `camunda-plugins` under the ServiceAccount `managed-postgres-controller`. A person creates its class:

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServerClass
metadata:
  name: managed-postgres
spec:
  controller: example.com/managed-postgres
  parametersRef:
    group: example.com
    kind: ManagedPostgresSettings
    name: production
  sizes:
    - name: small
      description: For development.
      size:
        instanceClass: db.t4g.medium
```

Name the controller with a domain that you own. `spec.controller` cannot change after the class is created.

## Duties and their checks

Each duty in this table has a conformance check. [What the checks cannot prove](#what-the-checks-cannot-prove) names the duties that no check covers. [Run the conformance checks](#run-the-conformance-checks) tells you how to run them against your controller.

| Duty | Checks |
| --- | --- |
| [Serve only your classes and their servers](#serve-only-your-classes-and-their-servers) | `CLASS-OWN-ONLY` |
| [Write Accepted on each class](#write-accepted-on-each-class) | `CLASS-ACCEPTED` |
| [Keep a class while a server names it](#keep-a-class-while-a-server-names-it) | `CLASS-FINALIZER` |
| [Report the status of each server](#report-the-status-of-each-server) | `CLASS-SERVER-READY`, `CLASS-SIZE-FORM`, `CLASS-SETTINGS-MISSING` |
| [Publish the DatabaseServerConfig](#publish-the-databaseserverconfig) | `CLASS-CONTRACT`, `CLASS-CONTRACT-REACHABLE`, `CLASS-CONTRACT-RENAME` |
| [Serve a recovery request](#serve-a-recovery-request) | `CLASS-RESTORE-SPAN`, `CLASS-RECOVERY` |
| [Suspend](#suspend) | `CLASS-SUSPEND` |
| [Delete](#delete) | `CLASS-DELETE` |

## Serve only your classes and their servers

A class is yours when its `spec.controller` is your name. A server is yours when the class that its `spec.class` names is yours. Leave every other class and server alone. Write no status, no event, and no object for them. Also leave a server alone when its class does not exist.

A person sees the result in the status. Each class and each server has the status of one controller only. A server of a class that no controller serves has no status at all.

Check: `CLASS-OWN-ONLY`

## Write Accepted on each class

Write the condition `Accepted` on each of your classes, with the `observedGeneration` of the class. Set `status.observedGeneration` too. Use the reasons of the API:

| Reason | When |
| --- | --- |
| `Accepted` | You can serve the class. |
| `InvalidParameters` | `parametersRef` names an object that does not exist, of a kind that you do not read, or with a value that you cannot use. |
| `InvalidSizes` | An offer of `spec.sizes` has a negative amount, or a limit that is less than its request. |

The message says what to correct. A person reads it in `kubectl get databaseserverclass`:

```
NAME               ACCEPTED   REASON              CONTROLLER                     AGE
managed-postgres   False      InvalidParameters   example.com/managed-postgres   2m
```

A server never reads the size offers of its class. So an offer that you refuse does not stop the servers of the class. The controller `camunda.io/cloudnative-pg` works this way.

Check: `CLASS-ACCEPTED`

## Keep a class while a server names it

Put a finalizer with the name of your controller, here `example.com/managed-postgres`, on each of your classes. When a person deletes the class, remove the finalizer only when no `DatabaseServer` names the class. Read the servers live for this check. A cache can miss a server that was just created.

A person sees that the deletion of the class waits while a server names it. The controller `camunda.io/cloudnative-pg` holds the finalizer `camunda.io/cloudnative-pg`.

Check: `CLASS-FINALIZER`

## Report the status of each server

Write the status of each of your servers. `kubectl get databaseserver` shows `Ready`, its reason, and the class. Set these fields:

- The condition `Ready`, and `status.observedGeneration`. Give `Ready` the `observedGeneration` of the server too.
- `status.initialVersion`, the PostgreSQL major that you saved before provisioning. Set `status.initialVersionExplicit` to true when the server specified that major.
- `status.version`, the last major that the provider confirmed for the data directory, such as `17`. Leave it empty until then.
- `status.ignoredFields`, each field that is set and that your class does not use, as a path from `spec`.
- `status.parameters`, the PostgreSQL parameters that you give to your provider. See [PostgreSQL parameters](#postgresql-parameters).

Read the live database and its storage before you choose a default. Check the owner and the published endpoint, including after a recovery. Stop database changes with `PostgresVersionUncertain` if you cannot verify the major for existing data. Remove your contract, backup schedule and `PodMonitor` if they target another owner's cluster.

For a new server, use `spec.version` when the server sets it.
Otherwise read `spec.databaseServer.version` from the release that the server names.

| Built-in option | Server field | Release kind |
| --- | --- | --- |
| `database-server` | `spec.releaseRef` | [CamundaRelease](../crds/camundarelease.md) |
| `management-database-server` | `spec.managementReleaseRef` | [CamundaManagementRelease](../crds/camundamanagementrelease.md) |

Watch both kinds for missing defaults. The two kinds can share a name. The API rejects a server that sets both references.
Save the initial choice in status and return. If the write fails, leave the provider untouched. Read the saved choice on the next pass before you create storage. Keep a copy on the provider so you can verify the choice if the server loses status.

After selection, ignore release edits and deletion. Keep the last confirmed major through suspension and restart. Use the initial major until the first confirmation. Never copy a requested target into `status.version`.

A later `spec.version` can repeat the original explicit choice or acknowledge the current major. For a different major, report `VersionChangeRefused` and continue maintenance on the current major. Changing the major requires a separate upgrade.

The operator supports PostgreSQL 14 and later. When no version resolves, the class `cloudnative-pg` reports `Ready` `False` with reason `InvalidReference`. When the initial version is below 14, the reason is `UnsupportedVersion`.

When a check of the server fails, set `Ready` to `False` with a reason of the API. The message names the field:

| Reason | When |
| --- | --- |
| `ClassNotAccepted` | The settings of the class do not resolve, for example because they are missing. Do not change what runs. A new server gets the same reason and starts nothing. An invalid size offer is not a reason to stop a server. |
| `SizeFormMissing` | The server does not set the form of `size` that your class reads. A managed database reads `size.instanceClass`. |
| `StorageSizeMissing` | Your class needs `storage.size`, and the server sets none. |
| `BackupStorageMissing` | The server sets `pitr`, your class needs `backupStorage` for it, and the server sets none. |

You can add more condition types for the parts of your server, as `ClusterReady` and `ArchiveReady` of the class `cloudnative-pg`.

A class that orders a managed database can list the fields that it does not use:

```yaml
status:
  observedGeneration: 2
  initialVersion: "17"
  initialVersionExplicit: true
  version: "17"
  ignoredFields:
    - size.resources
    - identity
  conditions:
    - type: Ready
      status: "True"
      reason: Healthy
      observedGeneration: 2
```

The built-in options of a claim read the same status. The summary of the request shows `orders-pg, PostgreSQL 17, Ready`, or `orders-pg, updating` while the `observedGeneration` of the server or of `Ready` is behind. See [PostgreSQL](../crds/pluginrequest.md#postgresql).

Checks: `CLASS-SERVER-READY`, `CLASS-SIZE-FORM`, `CLASS-SETTINGS-MISSING`

## PostgreSQL parameters

`spec.parameters` holds PostgreSQL parameters by name. The API server already refuses the names that a contract or a recovery depends on, such as `port` and `wal_level`. Do one of these:

- If your provider cannot set parameters, list `parameters` in `status.ignoredFields` while the map is not empty.
- If it can, give it the parameters. Settings of your class can hold defaults, and a value of the server wins over the default of the same name. Write the map that you give to the provider to `status.parameters`.

The API server refuses only the denied names. It does not check the form of a name or the characters of a value, because that rule costs more than its budget. Check them before you give a parameter to your provider. A name holds only lower-case letters, digits, and `_`, with at most one dot, and starts with a letter or `_`, also after the dot. A value holds no control character and no backslash. A configuration file can take a line of its own from a name with a line break, and PostgreSQL reads `PORT` and `port ` as `port`. The Go module of the API gives the rules as `ValidPostgresParameterName`, `DeniedPostgresParameter`, and `ValidPostgresParameterValue`.

The limit of 64 names is for `spec.parameters` and for the defaults of your class each. Give your provider the merged map whole, and do not limit `status.parameters`.

Report the parameters on the condition `ParametersReady`, and keep it out of `Ready`. A parameter that your provider refuses must not stop the other changes of the server. Leave it out, apply the rest, and report `ParametersReady` `False` with reason `ParameterRefused`. The message names each parameter with the cause. PostgreSQL can refuse a value that your provider took. Run without that parameter while the value stays the same, and report `ParameterNotApplied`. Report `Healthy` only when you know that PostgreSQL runs each parameter. Until then, report the status `Unknown` with reason `ParametersNotChecked`, and say why in the message. For a value that waits for a restart of PostgreSQL, use reason `ParameterPendingRestart` instead:

```yaml
status:
  parameters:
    work_mem: 16MB
  conditions:
    - type: ParametersReady
      status: "False"
      reason: ParameterRefused
      message: "The server does not give these parameters to PostgreSQL: shared_preload_libraries: the provider sets this parameter itself."
```

The class `cloudnative-pg` asks CloudNativePG with a dry run of the apply of its cluster, and leaves out each parameter that the answer names. It reads the configuration files of PostgreSQL for a value that PostgreSQL did not apply.

## Keep your own state in status.provider

`status.provider` is a free-form object for your controller alone. Keep there what you must remember between two passes, for example the identifier of the instance at the cloud. No other reader depends on its keys, and you can change them in any release. The controller `camunda.io/cloudnative-pg` keeps the name of its CloudNativePG cluster and the history of its archives there.

## Publish the DatabaseServerConfig

Publish a [DatabaseServerConfig](../crds/databaseserverconfig.md) with the name of `spec.databaseServerConfig`, in the namespace of the server. It carries `engine: postgres`, the host, the port, and `adminCredentialsSecretRef`. That Secret is in the same namespace, with the keys `username` and `password`. Make the server the controller owner of the contract, so the contract goes with the server.

Verify the server certificate against the endpoint and CA. Publish a separate Secret in the same namespace with one key. Choose any valid Secret key, such as `ca.crt`. Put only public CA certificates in PEM format in that key. Never publish a private key. Set `spec.caSecretRef` on the contract to that Secret and key. The `CLASS-CONTRACT` check reads this bundle.

Publish a new copy before you switch CAs. Keep earlier copies for clients that still use them. During recovery, publish the new endpoint, admin credentials and CA reference in one apply. If verification fails, withdraw the CA reference and keep the recovery records.

Apply only the fields that you own, with server-side apply and a field manager of your own. Never replace the whole object. A `PointInTimeRestore` writes `spec.recovery` on the same contract with its own field manager, `camunda-operator/pointintimerestore-recovery`. A replace erases that request.

```yaml
apiVersion: core.camunda.io/v1
kind: DatabaseServerConfig
metadata:
  name: orders-pg
  namespace: my-cluster-ns
spec:
  engine: postgres
  host: orders-pg.abc123.eu-west-1.rds.amazonaws.com
  port: 5432
  adminCredentialsSecretRef:
    name: orders-pg-admin
  caSecretRef:
    name: orders-pg-ca
    key: ca.crt
```

Do not write a contract of that name that another owner holds. The class `cloudnative-pg` then reports the reason `ContractTaken`. When `spec.databaseServerConfig` changes, publish the contract under the new name and remove the old one. Do not remove a contract while a recovery runs. After the recovery, keep the contract that `status.recovery.contract` names, because a `PointInTimeRestore` reads the answer from it.

The operator checks each contract: it connects to the host and port with the admin credentials and reports `Ready` on the contract. So the operator must be able to reach that host over the network. A person sees the result with `kubectl get databaseserverconfig`. A `Database` on the contract waits with reason `ServerIdentityUnknown` until the check passes.

Checks: `CLASS-CONTRACT`, `CLASS-CONTRACT-REACHABLE`, `CLASS-CONTRACT-RENAME`

## Serve a recovery request

Declare `pitr` on the contract only for a server whose `spec.pitr` you serve. Publish `pitr.enabled: true` and `pitr.retentionPeriodDays` with the value of `spec.pitr.retentionDays`. Add `pitr.recovery: operator` only when you roll the server back on request. Without `spec.pitr`, publish `pitr.enabled: false`.

A [PointInTimeRestore](../crds/pointintimerestore.md) writes `spec.recovery` on the contract with a `requestID`, `requestedBy`, and `targetTime`. Roll the whole server back to `targetTime`. Then write the answer in `spec.pitr.lastRecovery` of the same contract, with the fields of the request, `completedAt`, `result`, and a `message`. [Recovery request](../crds/databaseserverconfig.md#recovery-request) gives the meaning of each `result`. A new `requestID` starts a new rollback, even for the same point.

Record the request in `status.recovery` of the server when you take it, with `startedAt`. Add `result`, `message`, and `completedAt` when you answer. If the contract is deleted and created again, publish the answer again from `status.recovery`.

```yaml
status:
  recovery:
    requestID: 3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e
    contract: orders-pg
    requestedBy: my-cluster-ns/my-restore
    targetTime: "2026-08-20T14:30:00Z"
    startedAt: "2026-08-20T14:55:03Z"
    result: Completed
    completedAt: "2026-08-20T15:02:11Z"
  reachableFrom: "2026-07-25T09:58:00Z"
  objectStorageRefs:
    - orders-backup
```

Set `status.reachableFrom` and `status.reachableUntil` to the latest span in which a restore can reach every point of the server:

- `status.reachableFrom` is the start of the span. No gap in the backups lies inside the span. A restore can still reach some points before the last gap.
- `status.reachableUntil` is the end of the span. A restore must reach every point before it. Leave it unset when the span runs up to now. Set it when the span ends earlier, for example while the uploads of the backups fail.
- Leave both fields unset while no backup can serve a restore.

In the fleet manager, [Restore to a point in time](../fleet-manager/backups.md#restore-to-a-point-in-time) offers only the points in this span. Set `status.objectStorageRefs` to the `ObjectStorageConfig` objects whose buckets hold backups of the server. A class that keeps its backups in the cloud and not in a bucket lists `backupStorage` in `status.ignoredFields`.

The answer must repeat `requestID`, `requestedBy`, and `targetTime` of the request exactly. After `result: Completed`, the restore continues only when the contract is `Ready` for its current generation and has `status.systemIdentifier`. So point `spec.host` at the recovered server, with admin credentials that work there. Until then, the restore waits, as [Who rolls the database back](../crds/pointintimerestore.md#who-rolls-the-database-back) describes. The recovered server must report the same `status.systemIdentifier` as before.

Checks: `CLASS-RESTORE-SPAN`, `CLASS-RECOVERY`

## Suspend

`spec.suspend: true` asks you to stop the server and keep its data. When it is stopped, set `Ready` to `True` with reason `Suspended`. Keep the contract published while the server is suspended. When the field goes back to `false`, start the server on the same data. Then give `Ready` another reason, such as `Healthy`. The class `cloudnative-pg` also refuses a recovery request with `result: Failed` while the server is suspended.

Check: `CLASS-SUSPEND`

## Delete

When a person deletes a server, remove what you created for it, the contract included. Give each object that you create in Kubernetes an owner reference to the server. Kubernetes then removes these objects with the server. The class `cloudnative-pg` works this way. A resource outside Kubernetes, such as a database at a cloud, needs a finalizer on the server. Name it after your controller. Remove the resource first, then the finalizer. Say in the docs of your plugin what happens to the data at the provider. The class `cloudnative-pg` removes the instances and their volumes, and keeps the objects in the bucket.

Check: `CLASS-DELETE`

## What the API server refuses

The API server checks these rules before your controller sees a change, so you do not check them again:

- `spec.class` cannot change.
- `storage.size` cannot decrease, and `storage` cannot be removed once set.
- `storage.className` and `storage.encryption` cannot change once set.
- `identity.serviceAccountName` cannot change after the server is created.
- `size` needs `resources`, `instanceClass`, or both, with no negative amount and no limit below its request.
- `parameters` holds at most 64 names, and none that the operator or a provider sets itself. See [the validation rules of DatabaseServer](../crds/databaseserver.md#validation-rules).

A change that the API server accepts and that your provider cannot do is yours to refuse on `Ready`. For example, the class `cloudnative-pg` refuses an edit to `spec.version` that requests another major with reason `VersionChangeRefused`.

## Run the conformance checks

The class checks tell you whether your controller does each duty of this guide. They run against a live cluster and use only the Kubernetes API, so they work with any provider. The conformance suite of plugins publishes them, as the module, the binary `plugin-conformance`, and the image of [Run the conformance suite](writing-a-plugin.md#run-the-conformance-suite). Use the release of the operator that your controller builds against.

### What the cluster needs

The checks run against a cluster that has these parts:

- The operator chart of the same release.
- Your controller, your class, and the settings that the class names.
- When your server template sets `backupStorage`, the namespace of the run, with the `ObjectStorageConfig` of that bucket and its Secret. Without them, every check fails at once.
- For `CLASS-CONTRACT-REACHABLE`, a network path from the operator to your database.
- When your class reads either size form and has no `parametersRef`, room for a second database. The server of the copy of your class then starts one too.

The run creates one server from your template, and that server starts a database. It also creates a copy of your class, and a class of the controller `conformance.camunda.io/unserved`. When your class has `parametersRef`, the copy names settings that do not exist. The other servers of the run are servers that your class must refuse or leave alone. Each object carries the label `conformance.camunda.io/run`. At the end, the run deletes every object that it created. When the namespace is missing, the run creates it and deletes it at the end. A namespace that exists stays.

The checks write a recovery request on the contract of the server, under the field manager `plugin-conformance/recovery`. They read the admin credentials and CA Secrets. They also delete what a deleted server of the run left behind. They use these rights, which a cluster admin has:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: class-conformance
rules:
- apiGroups: ["core.camunda.io"]
  resources: ["databaseserverclasses"]
  verbs: ["get", "create", "delete"]
- apiGroups: ["core.camunda.io"]
  resources: ["databaseservers"]
  verbs: ["get", "create", "patch", "delete"]
- apiGroups: ["core.camunda.io"]
  resources: ["databaseserverconfigs"]
  verbs: ["get", "list", "patch", "delete"]
- apiGroups: ["core.camunda.io"]
  resources: ["objectstorageconfigs"]
  verbs: ["get"]
- apiGroups: [""]
  resources: ["secrets"]
  verbs: ["get", "list", "delete"]
- apiGroups: [""]
  resources: ["events"]
  verbs: ["list"]
- apiGroups: [""]
  resources: ["namespaces"]
  verbs: ["get", "create", "delete"]
```

### Run the binary

Write a config file with the key `class`, for example `class-conformance.yaml`:

```yaml
class: managed-postgres
namespace: conformance-managed-postgres
server:
  version: "17"
  size:
    instanceClass: db.t4g.medium
  storage:
    size: 20Gi
  pitr:
    retentionDays: 1
  backupStorage:
    objectStorageRef: conformance-bucket
sizeForm: instanceClass
timeouts:
  ready: 30m
  recovery: 45m
skip:
  - id: CLASS-CONTRACT-REACHABLE
    reason: The cluster of the test cannot reach the database network.
```

`class` is the name of your class. `server` is the spec of the server that starts a database, without `class` and `databaseServerConfig`. It needs `version`. It needs `pitr` too, unless the run skips both `CLASS-RESTORE-SPAN` and `CLASS-RECOVERY`. `sizeForm` is the form of `size` that your class reads: `resources` or `instanceClass`. Leave it out when your class reads either form. A file holds one of `registration`, `class`, and `searchClass`.

The `timeouts` are optional. Without them, the run waits for these times:

| Key | Wait | Default |
| --- | --- | --- |
| `status` | For a status that needs no database, such as `Accepted` or a refusal. | 2 minutes |
| `ready` | For `Ready=True` on the server, and for a reachable contract. | 20 minutes |
| `recovery` | For the restore span, for `status.reachableUntil` to reach the target time of the recovery, and for the answer. | 30 minutes |
| `suspend` | For each half of the suspend and the resume. | 15 minutes |
| `deletion` | For each deletion, the cleanup at the end included. | 15 minutes |
| `quiet` | For a write that must not happen. | 30 seconds |

Run the binary as for a plugin. It prints the same lines, writes the same report, and exits with the same codes:

```bash
plugin-conformance --config class-conformance.yaml --report class-conformance-report.xml
```

### Run the checks from Go

`conformance.RunClass` runs each check as a subtest of your test, named by the check ID:

```go
package plugin_test

import (
	"testing"
	"time"

	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/conformance"
)

func TestClassConformance(t *testing.T) {
	storage := resource.MustParse("20Gi")

	conformance.RunClass(t, conformance.ClassConfig{
		Class:     "managed-postgres",
		Namespace: "conformance-managed-postgres",
		Server: v1.DatabaseServerSpec{
			Version: "17",
			Size:    &v1.ServerSize{InstanceClass: "db.t4g.medium"},
			Storage: &v1.ServerStorage{Size: &storage},
			PITR:    &v1.DatabaseServerPITR{RetentionDays: 1},
			BackupStorage: &v1.ServerBackupStorage{
				ObjectStorageRef: "conformance-bucket",
			},
		},
		SizeForm: conformance.SizeFormInstanceClass,
		Timeouts: conformance.ClassTimeouts{Ready: 30 * time.Minute, Recovery: 45 * time.Minute},
		Skip: []conformance.Skip{{
			ID:     conformance.ClassContractReachable,
			Reason: "The cluster of the test cannot reach the database network.",
		}},
	})
}
```

The fields of `ClassConfig` are the keys of the config file. `conformance.ExecuteClass` runs the same checks outside a test and returns one result for each check.

### Skip a check

A run can skip only a check that has `Yes` in the column "Skippable" of [The checks](#the-checks). Each skip needs a reason, and the report shows it. Skip `CLASS-CONTRACT-REACHABLE` when the operator cannot reach your database from the cluster of the test. Skip `CLASS-RECOVERY` when your contract publishes `recovery: external`. Skip `CLASS-RESTORE-SPAN` too when your class reports no restore span.

Two checks skip themselves. `CLASS-SIZE-FORM` skips itself when `sizeForm` is empty. `CLASS-SETTINGS-MISSING` skips itself when your class has no `parametersRef`.

### The checks

The run runs the checks in this order:

| Check | What it checks | Skippable |
| --- | --- | --- |
| `CLASS-ACCEPTED` | The class gets Accepted=True for its generation. A copy of the class whose `parametersRef` names a missing object gets Accepted=False with the reason InvalidParameters. A class without `parametersRef` gets only the first half. | No |
| `CLASS-SERVER-READY` | A server of the template gets Ready=True and `status.observedGeneration` for its generation. It records the explicit `spec.version` in `status.initialVersion` with `status.initialVersionExplicit` true and reports the same running major in `status.version`. Each entry of `status.ignoredFields` is a field that the server sets. | No |
| `CLASS-SIZE-FORM` | A server that sets only the other size form gets Ready=False with the reason SizeFormMissing, and the message names the size form of the class. | Yes |
| `CLASS-SETTINGS-MISSING` | A server of the copy of the class, whose settings are missing, gets Ready=False with the reason ClassNotAccepted. | Yes |
| `CLASS-OWN-ONLY` | A class of another controller, its server, and a server of a missing class get no status, finalizer, contract, or event in the quiet window. | No |
| `CLASS-CONTRACT` | The server controls the contract named by `spec.databaseServerConfig`. It names the engine, host, port, admin credentials and a separate Secret with only public CA certificates. Its `pitr` matches `spec.pitr`. | No |
| `CLASS-CONTRACT-REACHABLE` | The operator reaches the server through the contract: the contract gets Ready=True for its generation, and a `status.systemIdentifier`. | Yes |
| `CLASS-CONTRACT-RENAME` | After a change of `spec.databaseServerConfig`, the contract of the new name has the server as controller owner. The contract of the old name is gone. | No |
| `CLASS-RESTORE-SPAN` | `status.reachableFrom` is set and not later than now. `status.reachableUntil` is unset, or between `reachableFrom` and now. `status.objectStorageRefs` holds the bucket of `spec.backupStorage`, or `status.ignoredFields` holds `backupStorage`. | Yes |
| `CLASS-RECOVERY` | A recovery request on the contract gets the answer Completed in `spec.pitr.lastRecovery` and in `status.recovery`. `spec.recovery` stays on the contract, and the server gets Ready=True again. When `CLASS-CONTRACT-REACHABLE` runs, a probe after the answer reads the same `status.systemIdentifier`. | Yes |
| `CLASS-SUSPEND` | With `spec.suspend` true, the server gets Ready=True with the reason Suspended and keeps its contract. With `spec.suspend` false again, it gets Ready=True with another reason. | No |
| `CLASS-FINALIZER` | A deleted class that a server names stays for the quiet window. It is gone after the server is gone. | No |
| `CLASS-DELETE` | After the server is deleted, the server and its contract are gone, and no Secret or DatabaseServerConfig has an owner reference to it. | No |

### What the checks cannot prove

- A check that waits for a write that must not happen sees only its quiet window. `CLASS-OWN-ONLY` and `CLASS-FINALIZER` pass for a controller that writes later.
- The checks do not connect to PostgreSQL. They cannot prove that a recovered server holds the data of the target time, or that the whole server went back.
- The checks do not ask for a point outside the restore span, so they do not prove that such a request fails.
- The checks do not reach your provider. They cannot prove that a deleted server left nothing behind there.
- `CLASS-SUSPEND` reads only `Ready`. It cannot prove that the database stopped, or that it kept its data.
- No check covers the [PostgreSQL parameters](#postgresql-parameters): `status.parameters`, `ParametersReady`, and `parameters` in `status.ignoredFields`.
- No check covers the version from `spec.releaseRef` or `spec.managementReleaseRef`, or the reasons `StorageSizeMissing` and `BackupStorageMissing`.
- No check deletes the contract. So no check proves that you publish the recovery answer again on a contract that is created again.

## Give the controller its rights

The plugin chart gives the ServiceAccount of the controller a ClusterRole, bound with a ClusterRoleBinding. A [Grant](../crds/grant.md) is not the way: a grant gives a permission to a Camunda cluster, not to a controller.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: managed-postgres-controller
rules:
- apiGroups: ["core.camunda.io"]
  resources: ["databaseserverclasses", "databaseservers", "camundareleases", "camundamanagementreleases", "objectstorageconfigs"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["core.camunda.io"]
  resources: ["databaseserverclasses", "databaseservers"]
  verbs: ["update", "patch"]
- apiGroups: ["core.camunda.io"]
  resources: ["databaseserverclasses/status", "databaseservers/status"]
  verbs: ["get", "update", "patch"]
- apiGroups: ["core.camunda.io"]
  resources: ["databaseserverclasses/finalizers", "databaseservers/finalizers"]
  verbs: ["update"]
- apiGroups: ["core.camunda.io"]
  resources: ["databaseserverconfigs"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
- apiGroups: [""]
  resources: ["secrets"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
- apiGroups: ["example.com"]
  resources: ["managedpostgressettings"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["events.k8s.io"]
  resources: ["events"]
  verbs: ["create", "patch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: managed-postgres-controller
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: managed-postgres-controller
subjects:
- kind: ServiceAccount
  namespace: camunda-plugins
  name: managed-postgres-controller
```

The `update` and `patch` verbs on the classes and the servers write the finalizers. The `/finalizers` rule lets the controller set owner references that block the deletion of the owner, on a cluster that checks this permission. The `secrets` rule is for the admin credentials that the contract names. Add the rules for the other objects that your controller writes.

## Classes and plugin requests

A class controller serves servers, not [PluginRequests](../crds/pluginrequest.md). A claim gets a server of your class through the built-in options `database-server` and `management-database-server`. Their parameter `class` names the class, and the operator creates a `DatabaseServer` of that class. Your controller then serves it like any other server. In a namespace of an [Environment](../crds/environment.md), the class must be in `spec.databaseServerClasses`.

The built-in options set `size`, `instances`, and `storage` of the server, and `parameters` when the option or the claim gives some. `database-server` also sets `identity`, and it sets `pitr` and `backupStorage` when the claim gives a bucket and a retention. List each field that your class does not use in `status.ignoredFields`.

Your plugin answers a `PluginRequest` only for a registration of its own. [Write a plugin](writing-a-plugin.md) describes that part.

## Let the fleet manager read your settings

The page of a class in the fleet manager shows the settings object of the class as read-only YAML. The fleet manager can read your settings kind only when your chart gives it that right. Add a ClusterRole with the label `fleet.camunda.io/read-class-settings: "true"` and `get` on your kind:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: managed-postgres-settings-reader
  labels:
    fleet.camunda.io/read-class-settings: "true"
rules:
- apiGroups: ["example.com"]
  resources: ["managedpostgressettings"]
  verbs: ["get"]
```

`resources` holds the plural name of your kind, as your CRD names it. Grant only `get` on your settings kind. The page shows each object that this ClusterRole lets the fleet manager read. The fleet manager chart adds the rules of each ClusterRole with this label to a ClusterRole of its own, so your chart needs no binding. Without this ClusterRole, the page says that the fleet manager has no right to read your kind. The fleet manager never reads a Secret or a kind of the Kubernetes core API group (`apiVersion: v1`) as settings. Your settings kind must be cluster-scoped. [Database classes](../fleet-manager/database-classes.md) shows the page.

## Related

- [DatabaseServerClass](../crds/databaseserverclass.md): the class that names your controller.
- [DatabaseServer](../crds/databaseserver.md): the server that your controller provides, and the status of the class `cloudnative-pg`.
- [DatabaseServerConfig](../crds/databaseserverconfig.md): the contract that your controller publishes, and the recovery request.
- [PointInTimeRestore](../crds/pointintimerestore.md): the restore that asks your controller for a rollback.
- [Write a plugin](writing-a-plugin.md): a registration and the requests of a claim.
