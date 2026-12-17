# Write a search class controller

This guide is for the author of a controller that provides a [SearchServer](../crds/searchserver.md) through another provider, for example a managed search service of a cloud. A [SearchServerClass](../crds/searchserverclass.md) names such a controller in `spec.controller`. The controller serves each class that names it and each server of those classes. A plugin chart usually installs the controller. You can write it in any language.

A search class controller has most of the duties of a database class controller. [Write a class controller](writing-a-class-controller.md) describes those duties. Read it first. This guide describes only what differs for a search server: the engine, the `SearchConfig`, and the snapshot repository.

The operator brings one search class controller, `camunda.io/eck`. It runs each server as an ECK `Elasticsearch`, and it follows the rules of this guide.

The examples use the controller `example.com/managed-search`. It reads settings of the kind `ManagedSearchSettings` in the group `example.com`. It runs in the namespace `camunda-plugins` under the ServiceAccount `managed-search-controller`. A person creates its class:

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServerClass
metadata:
  name: managed-search
spec:
  controller: example.com/managed-search
  parametersRef:
    group: example.com
    kind: ManagedSearchSettings
    name: production
  sizes:
    - name: small
      description: For development.
      size:
        instanceClass: search.m5.large
```

Name the controller with a domain that you own. `spec.controller` cannot change after the class is created.

## Duties and their checks

Each duty in this table has a conformance check. The duties that both kinds share link to the guide for database class controllers. Read `SearchServerClass` for `DatabaseServerClass`, `SearchServer` for `DatabaseServer`, and `SearchConfig` for `DatabaseServerConfig` there.

| Duty | Checks |
| --- | --- |
| [Serve only your classes and their servers](writing-a-class-controller.md#serve-only-your-classes-and-their-servers) | `SEARCH-CLASS-OWN-ONLY` |
| [Write Accepted on each class](writing-a-class-controller.md#write-accepted-on-each-class) | `SEARCH-CLASS-ACCEPTED` |
| [Keep a class while a server names it](writing-a-class-controller.md#keep-a-class-while-a-server-names-it) | `SEARCH-CLASS-FINALIZER` |
| [Report the status of each server](writing-a-class-controller.md#report-the-status-of-each-server) | `SEARCH-CLASS-SERVER-READY`, `SEARCH-CLASS-SIZE-FORM`, `SEARCH-CLASS-SETTINGS-MISSING` |
| [Serve the engine of the server](#serve-the-engine-of-the-server) | none |
| [Publish the SearchConfig](#publish-the-searchconfig) | `SEARCH-CLASS-CONTRACT`, `SEARCH-CLASS-CONTRACT-REACHABLE`, `SEARCH-CLASS-CONTRACT-RENAME` |
| [Register the snapshot repository](#register-the-snapshot-repository) | `SEARCH-CLASS-SNAPSHOT-REPOSITORY` |
| [Suspend](writing-a-class-controller.md#suspend) | `SEARCH-CLASS-SUSPEND` |
| [Delete](writing-a-class-controller.md#delete) | `SEARCH-CLASS-DELETE` |

`status.version` of a search server is the full version that the server runs, such as `9.2.4`. It comes from `spec.version`, or from `spec.searchServer` of the [CamundaRelease](../crds/camundarelease.md) that `spec.releaseRef` names.

A search server has no recovery request. A restore of a search server reads the snapshots of its repository.

## Serve the engine of the server

`spec.engine` names the search engine of the server. The only engine is `elasticsearch`. It cannot change after the server is created. When your class does not run the engine of a server, set `Ready` to `False` with reason `EngineNotServed`. Start nothing for that server.

```yaml
status:
  observedGeneration: 1
  conditions:
    - type: Ready
      status: "False"
      reason: EngineNotServed
      observedGeneration: 1
      message: The class managed-search does not run the engine elasticsearch.
```

## Publish the SearchConfig

Publish a [SearchConfig](../crds/searchconfig.md) with the name of `spec.searchConfig`, in the namespace of the server. Make the server the controller owner of the contract, so the contract goes with the server. Set these fields:

- `engine`, the `spec.engine` of the server.
- `endpoint`, an `http` or `https` URL that the operator and the Camunda cluster reach.
- `credentialsSecretRef`, a Secret in the same namespace with a user of the engine. The keys are `username` and `password` by default.
- `caSecretRef`, when the endpoint uses a certificate of a private authority.
- `nodeCount`, the number of data nodes. See [Node count](../crds/searchconfig.md#node-count).

```yaml
apiVersion: core.camunda.io/v1
kind: SearchConfig
metadata:
  name: orders-es
  namespace: my-cluster-ns
spec:
  engine: elasticsearch
  endpoint: "https://orders-es.example.com:9200"
  credentialsSecretRef:
    name: orders-es-user
  nodeCount: 3
```

Do not write a contract of that name that another owner holds. The class `eck` then reports the reason `ContractTaken`. When `spec.searchConfig` changes, publish the contract under the new name and remove the old one.

The operator checks each contract. It connects to the endpoint with the credentials, reads the version of the engine, and reports `Ready` on the contract. So the operator must be able to reach the endpoint over the network. A person sees the result with `kubectl get searchconfig`.

Checks: `SEARCH-CLASS-CONTRACT`, `SEARCH-CLASS-CONTRACT-REACHABLE`, `SEARCH-CLASS-CONTRACT-RENAME`

## Register the snapshot repository

A server with `spec.backupStorage` takes part in the backups of its Camunda cluster. The field names an [ObjectStorageConfig](../crds/objectstorageconfig.md) in the namespace of the server. For that bucket, do these steps:

1. Register a snapshot repository on the engine with the name `<namespace>.<name>` of the server, for example `my-cluster-ns.orders-es`.
2. Give the engine access to the bucket, for example with the credentials of the bucket or a cloud identity.
3. When the registration succeeds, write the name in `status.snapshotRepository` of the server and in `spec.snapshotRepository` of the contract. Leave both empty until then.

```yaml
apiVersion: core.camunda.io/v1
kind: SearchConfig
metadata:
  name: orders-es
  namespace: my-cluster-ns
spec:
  snapshotRepository: my-cluster-ns.orders-es
  # ... the rest of your contract
```

The operator asks the engine whether the repository exists, and writes the answer in the condition `SnapshotRepositoryReady` of the contract. The user of `credentialsSecretRef` needs the right to read the repository. See [Snapshot repository](../crds/searchconfig.md#snapshot-repository). If the operator answers `Missing` for the current generation of the contract, `SEARCH-CLASS-SNAPSHOT-REPOSITORY` fails at once. The engine then has no repository of the name that you published.

```yaml
status:
  conditions:
    - type: SnapshotRepositoryReady
      status: "True"
      reason: Registered
      message: Snapshot repository my-cluster-ns.orders-es is registered in Elasticsearch
```

A class that keeps the backups of the server by other means lists `backupStorage` in `status.ignoredFields`. The Camunda cluster of such a server cannot take backups through the operator. For the conformance run of such a class, leave `backupStorage` out of the server template.

Check: `SEARCH-CLASS-SNAPSHOT-REPOSITORY`

## Run the conformance checks

The search class checks tell you whether your controller does each duty of this guide. They run against a live cluster and use only the Kubernetes API, so they work with any provider. The conformance suite of plugins publishes them, as the module, the binary `plugin-conformance`, and the image of [Run the conformance suite](writing-a-plugin.md#run-the-conformance-suite). Use the release of the operator that your controller builds against.

### What the cluster needs

The checks run against a cluster that has these parts:

- The operator chart of the same release.
- Your controller, your class, and the settings that the class names.
- When your server template sets `backupStorage`, the namespace of the run, with the `ObjectStorageConfig` of that bucket and its Secret. Without them, every check fails at once.
- For `SEARCH-CLASS-CONTRACT-REACHABLE` and `SEARCH-CLASS-SNAPSHOT-REPOSITORY`, a network path from the operator to your engine.
- When your class reads either size form and has no `parametersRef`, room for a second search engine. The server of the copy of your class then starts one too.

The run creates the same objects as a run of the database class checks. See [What the cluster needs](writing-a-class-controller.md#what-the-cluster-needs). The checks read the Secret of the contract, and they delete what a deleted server of the run left behind. They use these rights, which a cluster admin has:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: search-class-conformance
rules:
- apiGroups: ["core.camunda.io"]
  resources: ["searchserverclasses"]
  verbs: ["get", "create", "delete"]
- apiGroups: ["core.camunda.io"]
  resources: ["searchservers"]
  verbs: ["get", "create", "patch", "delete"]
- apiGroups: ["core.camunda.io"]
  resources: ["searchconfigs"]
  verbs: ["get", "list", "delete"]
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

Write a config file with the key `searchClass`, for example `search-class-conformance.yaml`:

```yaml
searchClass: managed-search
namespace: conformance-managed-search
server:
  engine: elasticsearch
  version: "9.2.4"
  size:
    instanceClass: search.m5.large
  storage:
    size: 20Gi
  backupStorage:
    objectStorageRef: conformance-bucket
sizeForm: instanceClass
timeouts:
  ready: 30m
skip:
  - id: SEARCH-CLASS-CONTRACT-REACHABLE
    reason: The cluster of the test cannot reach the search network.
  - id: SEARCH-CLASS-SNAPSHOT-REPOSITORY
    reason: The cluster of the test cannot reach the search network.
```

`searchClass` is the name of your class. `server` is the spec of the server that starts a search engine, without `class` and `searchConfig`. It needs `engine` and `version`. `sizeForm` is the form of `size` that your class reads: `resources` or `instanceClass`. Leave it out when your class reads either form. A file holds one of `registration`, `class`, and `searchClass`.

The `timeouts` are optional. A search run has no `recovery` key, and the binary refuses a file that sets it. Without the keys, the run waits for these times:

| Key | Wait | Default |
| --- | --- | --- |
| `status` | For a status that needs no running server, such as `Accepted` or a refusal. | 2 minutes |
| `ready` | For `Ready=True` on the server, for a reachable contract, and for a registered snapshot repository. | 20 minutes |
| `suspend` | For each half of the suspend and the resume. | 15 minutes |
| `deletion` | For each deletion, the cleanup at the end included. | 15 minutes |
| `quiet` | For a write that must not happen. | 30 seconds |

Run the binary as for a plugin. It prints the same lines, writes the same report, and exits with the same codes:

```bash
plugin-conformance --config search-class-conformance.yaml --report search-class-conformance-report.xml
```

### Run the checks from Go

`conformance.RunSearchClass` runs each check as a subtest of your test, named by the check ID:

```go
package plugin_test

import (
	"testing"
	"time"

	"k8s.io/apimachinery/pkg/api/resource"

	v1 "github.com/konsole-is/camunda-operator/api/v1"
	"github.com/konsole-is/camunda-operator/conformance"
)

func TestSearchClassConformance(t *testing.T) {
	storage := resource.MustParse("20Gi")

	conformance.RunSearchClass(t, conformance.SearchClassConfig{
		Class:     "managed-search",
		Namespace: "conformance-managed-search",
		Server: v1.SearchServerSpec{
			Engine:  v1.SearchEngineElasticsearch,
			Version: "9.2.4",
			Size:    &v1.ServerSize{InstanceClass: "search.m5.large"},
			Storage: &v1.ServerStorage{Size: &storage},
			BackupStorage: &v1.ServerBackupStorage{
				ObjectStorageRef: "conformance-bucket",
			},
		},
		SizeForm: conformance.SizeFormInstanceClass,
		Timeouts: conformance.ClassTimeouts{Ready: 30 * time.Minute},
		Skip: []conformance.Skip{
			{
				ID:     conformance.SearchClassContractReachable,
				Reason: "The cluster of the test cannot reach the search network.",
			},
			{
				ID:     conformance.SearchClassSnapshotRepository,
				Reason: "The cluster of the test cannot reach the search network.",
			},
		},
	})
}
```

The fields of `SearchClassConfig` are the keys of the config file. A search run does not use `Timeouts.Recovery`. `conformance.ExecuteSearchClass` runs the same checks outside a test and returns one result for each check.

### Skip a check

A run can skip only a check that has `Yes` in the column "Skippable" of [The checks](#the-checks). Each skip needs a reason, and the report shows it. Skip `SEARCH-CLASS-CONTRACT-REACHABLE` when the operator cannot reach your engine from the cluster of the test. Skip `SEARCH-CLASS-SNAPSHOT-REPOSITORY` for the same reason, because the operator then cannot ask your engine for the repository. The examples above skip both.

Three checks skip themselves, and the report shows the reason:

- `SEARCH-CLASS-SIZE-FORM` skips itself when `sizeForm` is empty.
- `SEARCH-CLASS-SETTINGS-MISSING` skips itself when your class has no `parametersRef`.
- `SEARCH-CLASS-SNAPSHOT-REPOSITORY` skips itself when the template sets no `backupStorage`, or when your class lists `backupStorage` in `status.ignoredFields`.

### The checks

The run runs the checks in this order:

| Check | What it checks | Skippable |
| --- | --- | --- |
| `SEARCH-CLASS-ACCEPTED` | The class gets Accepted=True for its generation. A copy of the class whose `parametersRef` names a missing object gets Accepted=False with the reason InvalidParameters. A class without `parametersRef` gets only the first half. | No |
| `SEARCH-CLASS-SERVER-READY` | A server of the template gets Ready=True and `status.observedGeneration` for its generation, and the `status.version` of `spec.version`. Each entry of `status.ignoredFields` is a field that the server sets. | No |
| `SEARCH-CLASS-SIZE-FORM` | A server that sets only the other size form gets Ready=False with the reason SizeFormMissing, and the message names the size form of the class. | Yes |
| `SEARCH-CLASS-SETTINGS-MISSING` | A server of the copy of the class, whose settings are missing, gets Ready=False with the reason ClassNotAccepted. | Yes |
| `SEARCH-CLASS-OWN-ONLY` | A class of another controller, its server, and a server of a missing class get no status, finalizer, contract, or event in the quiet window. | No |
| `SEARCH-CLASS-CONTRACT` | The SearchConfig of `spec.searchConfig` has the server as controller owner, the engine of the server, an endpoint, and a Secret with the credentials. | No |
| `SEARCH-CLASS-CONTRACT-REACHABLE` | The operator reaches the server through the contract: the contract gets Ready=True for its generation. | Yes |
| `SEARCH-CLASS-CONTRACT-RENAME` | After a change of `spec.searchConfig`, the contract of the new name has the server as controller owner. The contract of the old name is gone. | No |
| `SEARCH-CLASS-SNAPSHOT-REPOSITORY` | With `spec.backupStorage`, `status.snapshotRepository` of the server and `spec.snapshotRepository` of its contract name the repository `<namespace>.<name>` of the server. The contract gets SnapshotRepositoryReady=True for its generation. | Yes |
| `SEARCH-CLASS-SUSPEND` | With `spec.suspend` true, the server gets Ready=True with the reason Suspended and keeps its contract. With `spec.suspend` false again, it gets Ready=True with another reason. | No |
| `SEARCH-CLASS-FINALIZER` | A deleted class that a server names stays for the quiet window. It is gone after the server is gone. | No |
| `SEARCH-CLASS-DELETE` | After the server is deleted, the server and its contract are gone, and no Secret or SearchConfig has an owner reference to it. | No |

### What the checks cannot prove

- A check that waits for a write that must not happen sees only its quiet window. `SEARCH-CLASS-OWN-ONLY` and `SEARCH-CLASS-FINALIZER` pass for a controller that writes later.
- The checks do not connect to the engine. `SEARCH-CLASS-SNAPSHOT-REPOSITORY` reads the answer of the operator, so it cannot prove that a snapshot works.
- The checks do not reach your provider. They cannot prove that a deleted server left nothing behind there.
- `SEARCH-CLASS-SUSPEND` reads only `Ready`. It cannot prove that the engine stopped, or that it kept its data.
- No check covers the reason `EngineNotServed`, the version from `spec.releaseRef`, `caSecretRef`, or `nodeCount`.

## Give the controller its rights

The plugin chart gives the ServiceAccount of the controller a ClusterRole, bound with a ClusterRoleBinding, as [Give the controller its rights](writing-a-class-controller.md#give-the-controller-its-rights) shows. Use the search kinds in the rules:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: managed-search-controller
rules:
- apiGroups: ["core.camunda.io"]
  resources: ["searchserverclasses", "searchservers", "camundareleases", "objectstorageconfigs"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["core.camunda.io"]
  resources: ["searchserverclasses", "searchservers"]
  verbs: ["update", "patch"]
- apiGroups: ["core.camunda.io"]
  resources: ["searchserverclasses/status", "searchservers/status"]
  verbs: ["get", "update", "patch"]
- apiGroups: ["core.camunda.io"]
  resources: ["searchserverclasses/finalizers", "searchservers/finalizers"]
  verbs: ["update"]
- apiGroups: ["core.camunda.io"]
  resources: ["searchconfigs"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
- apiGroups: [""]
  resources: ["secrets"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
- apiGroups: ["example.com"]
  resources: ["managedsearchsettings"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["events.k8s.io"]
  resources: ["events"]
  verbs: ["create", "patch"]
```

## Classes and plugin requests

A claim gets a search server of your class through a built-in option, as for a database class. See [Classes and plugin requests](writing-a-class-controller.md#classes-and-plugin-requests). In a namespace of an [Environment](../crds/environment.md), the class must be in `spec.searchServerClasses`.

## Let the fleet manager read your settings

The page of a search class in the fleet manager shows the settings object of the class. Give the fleet manager `get` on your settings kind. Use a ClusterRole, as [Let the fleet manager read your settings](writing-a-class-controller.md#let-the-fleet-manager-read-your-settings) shows. [Search classes](../fleet-manager/search-classes.md) shows the page.

## Related

- [SearchServerClass](../crds/searchserverclass.md): the class that names your controller.
- [SearchServer](../crds/searchserver.md): the server that your controller provides, and the status of the class `eck`.
- [SearchConfig](../crds/searchconfig.md): the contract that your controller publishes, and the snapshot repository.
- [Write a class controller](writing-a-class-controller.md): the duties that both kinds share.
- [Write a plugin](writing-a-plugin.md): a registration and the requests of a claim.
