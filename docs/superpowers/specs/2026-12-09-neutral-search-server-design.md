# A provider-neutral search server with a class

Design for epic #1260. Date: 2026-12-09.

## Intent

A platform operator asks for a search engine with one neutral resource, `SearchServer`. A class decides
who provides it. The search side then has the same model as the database side has after #1201.

The reason is OpenSearch. Most teams that run their own search engine for Camunda run OpenSearch, and
the operator has no place for it today. This epic does not add OpenSearch. It removes what stands in the
way, so that a later change or a plugin adds it with no new model.

## Goals

- A neutral `SearchServer` in the core group names a `SearchServerClass`. The controller of the class
  serves it.
- The ECK controller serves the shipped class `eck`. `ECKSettings` holds what is the same for each
  server of a class.
- `ElasticsearchCluster` and `ElasticsearchClusterPreset` are removed.
- Each thing that differs for an engine comes from one package. No reader of the contract branches on
  the engine.
- No kind name or field name of the neutral API says Elasticsearch. This includes the backup and
  restore kinds.
- A controller outside the operator can serve a class of its own.
- Claims and the fleet manager select a search engine by class.

## Non-goals

- OpenSearch itself: the engine value `opensearch`, its Camunda settings, and a controller that runs it.
- A managed search service of a cloud.
- A migration path. Nobody runs the project. A person creates the changed objects again.
- A change to the database side. `DatabaseServer` keeps its bare version in the release and gets no
  `engine` field. #564 owns that question.
- A change to how plugins answer requests for buckets, keys, identity, and routes.
- A move of a running cluster from one engine to another.

## Anti-goals

The work fails, even if each test passes, when one of these is true:

- A controller or component branches on the engine in its own code.
- The engine enum accepts `opensearch` before a controller and tests exist for it.
- A Go package outside the ECK packages and their tests imports an ECK type.
- An e2e suite for a cluster on Elasticsearch changes an assertion. Only manifests and names change.
- The search side copies the class code of the database side, so that two copies can drift.

## Constraints

- Each managed resource is applied with server-side apply. The status of an object has one writer and
  is written once for each reconcile through the ocf `FlushStatus`.
- A workload does not know the features that attach to it. A kind reads contracts, never the kind of
  another provider.
- The `api` module does not import controller-runtime.
- The plugins repository pins the `api` module. It moves its pin after each part.
- Camunda decides which engine versions a Camunda version supports. The e2e matrix pins them.
- Where this design leaves a behavior open, the behavior of `DatabaseServer` and `DatabaseServerClass`
  is the answer.

## Approaches

### Where the engine differences live

One way fits. A package `pkg/searchengine` resolves the engine of a `SearchConfig` once into a plain
value. Each reader takes that value. An interface with one implementation for each engine was refused:
it puts a switch behind each method, and the maintainer rejects that shape.

### The order of the work

Three orders were compared.

1. **Seam first, then swap.** The engine package comes first and has no API change. Then the neutral
   kinds replace the old kinds. Then the backup kinds get neutral names. Then the fleet manager, the
   conformance checks, and the guide. **Picked.** It is the order of #1201, and the e2e suites stay
   green after each part.
2. **Build `SearchServer` next to `ElasticsearchCluster`, then switch and delete.** Each step is
   smaller. But two controllers do one job for a time, and with no users nothing needs that overlap.
3. **One swap with the engine package inside it.** Fewer pull requests. But the part with the most
   risk then also holds a refactor of each reader.

The maintainer picked order 1 on 2026-12-09.

## Design

Each line marked **Decided** is a decision of the maintainer. Each line marked **Call** is a decision
of this design that the maintainer saw and did not refuse, or that the builder can change with a
reason.

### The kinds

```yaml
apiVersion: core.camunda.io/v1
kind: SearchServer
metadata:
  name: orders-search
  namespace: orders
spec:
  class: eck                    # fixed at creation
  engine: elasticsearch         # fixed at creation
  releaseRef: camunda-8-10      # or version: 9.4.1
  size:
    resources:
      requests: { cpu: "2", memory: 4Gi }
  instances: 3
  storage:
    size: 64Gi
    className: orders-encrypted
  backupStorage:
    objectStorageRef: orders-backups
  identity:
    serviceAccountName: orders-search
  searchConfig: orders-search   # the contract to publish
  suspend: false
---
apiVersion: core.camunda.io/v1
kind: SearchServerClass         # cluster-scoped
metadata:
  name: eck
spec:
  controller: camunda.io/eck    # fixed at creation
  parametersRef:
    group: providers.camunda.io
    kind: ECKSettings
    name: default
  sizes:
    - name: small
      size:
        resources:
          requests: { cpu: "1", memory: 2Gi }
---
apiVersion: providers.camunda.io/v1
kind: ECKSettings               # cluster-scoped, no status
metadata:
  name: default
spec:
  storageClassName: standard
  scheduling: {}
  podLabels: {}
  podAnnotations: {}
  monitoring: {}
  extraEnv: []
  extraEnvFrom: []
  secureSettings: []
  persistentVolumeClaimRetentionPolicy: {}
```

- **Decided.** The names are `SearchServer`, `SearchServerClass`, and `ECKSettings`. The controller
  name is `camunda.io/eck`. The shipped class is `eck` and the shipped settings object is `default`.
- **Decided.** `spec.engine` of a server is required and fixed at creation. Its only value is
  `elasticsearch`. A class controller that does not serve the engine of a server sets `Ready` to false
  with the reason `EngineNotServed`.
- **Decided.** `SearchConfig.spec.engine` is fixed after creation.
- **Decided.** The neutral fields are `class`, `engine`, `releaseRef` or `version`, `size`,
  `instances`, `storage` (`size`, `className`, `encryption.keyRef`), `backupStorage.objectStorageRef`,
  `identity`, `searchConfig`, and `suspend`. A server has no `pitr`.
- **Decided.** `ECKSettings` holds scheduling, pod labels and annotations, monitoring with the
  exporter, extra env, keystore entries, the volume retention policy, and the default storage class.
- **Call.** The validation rules of the shared fields are the rules of `DatabaseServer`: `storage.size`
  does not decrease, `storage.className` and `storage.encryption` do not change once set, and
  `identity.serviceAccountName` is fixed.
- **Call.** `ECKSettings` has no image field. ECK selects the image from the version. An image
  override is a later addition.
- **Call.** The status of a server has `observedGeneration`, `version`, `ignoredFields`,
  `snapshotRepository`, `volumes`, a free-form `provider` block, and `conditions`. `volumes` stays a
  neutral field with the type of today, because the claim summary, the fleet manager, and an e2e
  assertion read it. A provider with no volumes leaves it empty.
- **Call.** The version of a server can change after creation, as today. The class `eck` passes a new
  version to ECK, and ECK refuses a downgrade. The refusal of a major change on `DatabaseServer` does
  not apply to a search server.
- **Call.** A Secret that `ECKSettings` names (keystore entries, extra env sources) resolves in the
  namespace of each server. A missing one makes that server not `Ready`.
- **Call.** The neutral `Ready` reasons are those of the database side that apply
  (`ClassNotAccepted`, `SizeFormMissing`, `StorageSizeMissing`) plus `EngineNotServed`. The conditions
  of the ECK controller keep their names of today.
- **Call.** A provider lists each field that it does not use in `status.ignoredFields`. The class
  `eck` ignores `size.instanceClass` and `storage.encryption.keyRef`.

### Shared with the database side

- **Call.** The size type, the size offer, and the settings reference of a class are one Go type each
  for both sides. `DatabaseServerSize` and its related types get neutral Go names. Their JSON does not
  change. `pkg/serversize` serves both sides.
- **Call.** The class plumbing is shared code, not a copy: accept a class, the finalizer of a class,
  the in-use check, the objects that the operator creates at its start, and the lookup of the class
  that a controller serves. The builder extracts it from the CloudNativePG packages into a package that
  both class controllers call. The CloudNativePG behavior does not change.

### The release

```yaml
kind: CamundaRelease
spec:
  searchServer:
    versions:
      - engine: elasticsearch
        version: 9.4.1
```

- **Decided.** `spec.elasticsearch` becomes `spec.searchServer.versions`, a list with one entry for
  each engine, keyed by `engine`. One release stays the tested set for a Camunda version.
- A server reads the entry for its engine. Its own `spec.version` wins. A server with no version from
  either source is not `Ready`, and the message names the release and the engine.
- The version floor for each engine and Camunda minor comes from the engine package.

### The ECK controller

- The packages are `internal/controller/eckserver`, `internal/controller/eckclass`, and
  `pkg/components/eck`, as the CloudNativePG packages are named.
- The server controller reconciles only a server whose class names `camunda.io/eck`. For another
  server it writes nothing, records no event, and reports no metric.
- The class controller is the one writer of the status of a server and of its class. It writes
  `Accepted` on its class. A class holds its finalizer while a server uses it.
- The operator creates the settings object `default` and the class `eck` at its start when they do not
  exist. It never updates an existing one.
- The merge of a preset goes. The controller reads the settings of the class live, then the release,
  then the server.
- A server of the class `eck` publishes a `SearchConfig` with the fields of today.
- The behavior of today stays: the storage guards, the snapshot repository registration, suspension
  that keeps the volumes, and `ECKNotInstalled` when ECK is not installed.
- **Decided.** The snapshot repository is a duty of each class. For the bucket that
  `backupStorage.objectStorageRef` names, the class controller registers a repository on its engine
  under the naming rule of the operator, and gives the engine access to the bucket by its own means.
  The class `eck` copies the keys into the keystore, as today. The contract carries only the
  repository name, and the restore keeps its derivation of the bucket path from that name. The guide
  states the duty and a conformance check tests it. The other candidate was a bucket path in the
  contract. It lost because it changes the contract and the class still does the access work.
- No controller that is not an ECK package imports `pkg/components/eck`. The restore controller builds
  the repository settings from that package today. That code moves to a place with no ECK type.

### The engine package

`pkg/searchengine` has one function that turns an engine name into a value, and it returns an error
for a name that it does not know. `pkg/clusterstorage` resolves the value with the storage of a
cluster, so each caller gets it with the contract. The value holds what differs for an engine:

- the Camunda storage type and the key set of the orchestration cluster, where only the engine segment
  differs
- the Optimize database value and its env names, which differ name by name
- the class name and the key prefix of the exporter that Optimize reads
- the key of the backup repository name
- the version floor for each Camunda minor
- how the version probe reads the version of a server

The readers that move onto it are the cluster components and controller, Optimize and its exporter
patch, the backup and restore controllers, `BackupSchedule`, and the `SearchConfig` version probe.

- **Call.** The prefix of the claim key and of the contract string becomes the storage kind, not the
  engine name. Two engines on one endpoint are not possible, so the kind is enough. The change comes
  with the part that swaps the kinds, not with the engine package.
- The snapshot requests of today hold no field that only one engine accepts, so the value has no entry
  for them. A second engine adds one if it needs it.
- **Call.** `pkg/esadmin` keeps its name. Both engines serve its REST calls. It is not API.

### Claims and the environment

- **Decided.** A new built-in option `search-server` replaces `elasticsearch`. It is in the section
  `secondary-storage` and is the default option, as `elasticsearch` is today. A claim can edit `class`
  and `overrides`. `Environment` gets `spec.searchServerClasses`, and an empty list allows no class.
  `spec.presets.elasticsearchCluster` goes.
- **Call.** The parameters are `class` and `releaseRef` (both required) and `engine` with the default
  `elasticsearch`. The overrides are `size`, `instances`, and `storageSize`. The overrides for
  scheduling and pod labels go, as on the database side.
- **Call.** The output stays `storage` with `{"search": <name>}`. The handler keeps the live class and
  never decreases the live storage size, as the database handler does.
- The option `existing-search` does not change.

### Backup and restore kinds

- **Decided.** `LogicalBackupElasticsearch` becomes `LogicalBackupSearch`, and
  `LogicalRestoreElasticsearch` becomes `LogicalRestoreSearch`. This is its own part.
- The rename covers the labels, the controller packages, the status field `storageSizes.elasticsearch`,
  the `BackupSchedule` mapping, the docs, the fleet manager, and the e2e suites. The behavior does not
  change.

### Conformance, the fleet manager, and the docs

- **Call.** The conformance module gets a short set of checks for a search class: accepted, server
  ready, own servers only, contract, snapshot repository, suspend, finalizer, and delete. The built-in class passes them in
  CI. The guide for a search class controller is tested against the check list, as the database guide
  is.
- The fleet manager offers the allowed classes and their size offers in the create flow of a cluster.
  It shows the class of a server and has a page for search classes and an editor for `ECKSettings`. No
  page names `ElasticsearchClusterPreset`.
- The docs get a page for each new kind and a guide for a class controller of a search engine. The
  architecture page gets a list of what a second engine must add: the engine value, the entries of the
  engine package, and a class with its controller.

### What a second engine must add

This list is for the docs. The epic builds none of it.

- the value `opensearch` of the engine enum on the server, the contract, and the release
- an entry in the engine package: the key set, the Optimize names, the exporter class with its
  retention fields, the snapshot request without `feature_states`, and the version floors
- AWS request signing. Camunda has a flag for it on OpenSearch only. The contract requires a user and
  a password today, so the contract needs a second form of credentials.
- a class with its controller and its settings kind

### Fields that were hard to place

The epic asks for this list. It is the input for the first second provider.

- Node roles and topology: a server is one set of equal nodes. `instances` is the only setting.
- Heap: no field. It comes from `size.resources` and from `extraEnv` in the settings.
- Shards and index replicas: they are on the consumers (`CamundaCluster`, `CamundaOptimize`), not on
  the server.
- Keystore entries and extra env: they are in `ECKSettings`, so they are the same for each server of a
  class. A server that needs its own values uses another class.
- The snapshot repository: its registration is engine work that the class controller does. The
  contract carries only its name.

## Implementation breakdown

Four parts, in this order: the engine package, the kinds with the ECK controller behind its class, the
neutral names of the backup kinds, and the fleet manager with conformance and the guide. Each part
keeps each gate green by itself, so the part with the kinds also changes the claim handler, the fleet
manager, and its scenarios as far as the removed kinds require.

## Left to the builder

- The name of the shared package for the class plumbing, and the neutral Go names of the shared types.
- The print columns of the new kinds and of the release.
- The exact condition and reason names beyond the ones above.
- The check IDs of the search class checks, and how much of the class harness they share.
- The name suffix of the server that a claim creates.
