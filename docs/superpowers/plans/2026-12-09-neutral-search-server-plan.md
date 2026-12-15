# Neutral Search Server Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace `ElasticsearchCluster` with a provider-neutral `SearchServer` that a class controller serves, with every engine difference resolved in one package.

**Architecture:** Four parts land on `main` in order. Part 1 adds `pkg/searchengine` and moves every reader of a `SearchConfig` onto it, with no kind added or removed. Part 2 swaps the kinds and puts the ECK controller behind a class. Part 3 renames the backup kinds. Part 4 adds conformance, the guide, and the fleet manager pages.

**Tech Stack:** Go 1.27, controller-runtime, ocf (operator-component-framework), kubebuilder markers with CEL, Ginkgo/Gomega for controller tests, testify for unit tests, Next.js for `fleet-manager/`.

**Spec:** `/home/aegir/Documents/personal/camunda-operator/docs/superpowers/specs/2026-12-09-neutral-search-server-design.md` (local, gitignored, main checkout only).

**Scope of this file:** the PR breakdown of all four parts, and the task list of part 1 (#1311). Each later part gets its own plan file when it starts, because its tasks depend on the code that the part before it leaves. This is how #1201 ran.

## Global Constraints

- Apply every managed resource with server-side apply. Write the status of a CR once per reconcile through the ocf `FlushStatus`.
- The `api` module never imports controller-runtime.
- No controller or component branches on the engine in its own code. `pkg/searchengine` is the only place that names an engine.
- The engine enum accepts only `elasticsearch`. Do not add `opensearch`.
- No Go package outside the ECK packages and their tests imports an ECK type (`github.com/elastic/cloud-on-k8s`).
- An e2e suite or a golden snapshot for a cluster on Elasticsearch changes names and manifests only, never an assertion. In part 1 no golden file changes at all.
- No migration code, no upgrade notes, no compatibility shim for a renamed or removed field.
- Tests: testify `assert`/`require` in unit tests, never `t.Fatal`. Test helpers stay in `_test.go` files.
- Comments and messages follow `feature-dev-workflow:writing-code-comments`, `how-we-write-go`, and `simple-english:simple-english`. Log messages follow the Kubernetes style in `AGENTS.md`.
- Every heavy command (tests, lint, generators, envtest) runs through `feature-dev-workflow:bounding-heavy-commands`, under `env -u GOROOT`.
- Camunda facts (key names, env names, versions) come from the `camunda-docs` MCP server or the source tests in the repository, never from memory.
- `docs/superpowers/` is gitignored. Never commit a file from it.

## PR breakdown

| Part | Issue | Branch | Target | Content |
| --- | --- | --- | --- | --- |
| 1 | #1311 | `refactor/resolve-search-engine-once` | `main` | `pkg/searchengine`, every reader on it, `SearchConfig.spec.engine` fixed |
| 2a | #1312 | `refactor/share-class-plumbing` | `main` | Neutral Go names for the size types, shared class plumbing extracted from the CloudNativePG packages, no behavior change |
| 2b | #1312 | `feat/neutral-search-server` | `main`, with sub-PRs into the branch | The kinds, `ECKSettings`, the ECK controllers, the release field, the option `search-server`, `Environment.spec.searchServerClasses`, the claim key prefix, removal of the old kinds, fleet manager and docs follow |
| 3 | #1313 | `refactor/neutral-backup-kind-names` | `main` | `LogicalBackupSearch`, `LogicalRestoreSearch` |
| 4 | #1314 | `feat/search-class-conformance` | `main`, with sub-PRs into the branch | Conformance checks, guide, architecture list, fleet manager class pages and `ECKSettings` editor |

The parts run in sequence. Parts 2b, 3, and 4 touch the same docs, fleet manager files, and e2e suites, so parallel work across parts costs more in conflicts than it saves. Inside 2b and 4, the plan of that part names the sub-PRs that can run in parallel and their contracts.

## Contracts

| Name | Producer (issue) | Consumer (issue) | Shape | Realization |
| --- | --- | --- | --- | --- |
| `search-engine-value` | #1311 | #1312, #1313, #1314 | `searchengine.For(v1.SearchEngine) (Engine, error)` and `clusterstorage.Storage.Engine` as in Task 1 and Task 2 | merged to `main` before the consumers start |

Part 1 is one PR with sequential tasks, so it needs no contract inside it.

## Conventions

- **Layout.** The engine value is in `pkg/searchengine`. Snapshot repository settings are in `pkg/snapshotrepository`. ECK code after part 2 is in `internal/controller/eckserver`, `internal/controller/eckclass`, and `pkg/components/eck`, as the CloudNativePG packages are laid out.
- **Naming.** A Go identifier outside `pkg/searchengine`, `pkg/camundaconfig`, and the ECK packages does not contain `Elasticsearch` unless it is an API kind that part 3 renames. New neutral identifiers say `Search`: `SearchAdmin`, `SearchServer`.
- **Interfaces.** A reader gets the engine from `Storage.Engine`. It never calls `searchengine.For` itself when it holds a `Storage`, and it never compares `Engine.Name` with a constant.
- **Vocabulary.** "search engine" for the product (Elasticsearch, OpenSearch), "search server" for the resource, "class" for the provider choice, "contract" for `SearchConfig`. Messages name the product through `Engine.DisplayName`.
- **Idiom.** Resolve once, pass the value. No interface with one implementation for each engine, and no `switch` on an engine name outside `searchengine.For`.
- **Commits.** `<type>(<area>): <imperative summary> (#<issue>)`, with the area as in `git log` (`searchengine`, `clusterstorage`, `camundacluster`, `camundaoptimize`, `api`).

## Review Focus

- A `SearchConfig` whose `spec.engine` the operator does not know (an object stored before a CRD change, or a CRD applied without its enum): the resolver returns a `Failure` that names the contract and the engine. No reader panics or renders empty keys. Test in Task 2.
- A cluster on a relational database: `Storage.Engine` is the zero value, and no reader of it runs. `Storage.CamundaType()` still returns `rdbms`. Test in Task 2.
- A `SearchConfig` without `caSecretRef`: the rendered env has no security keys, exactly as before. The golden snapshots in Task 3 prove it by not changing.
- An Optimize whose cluster moves from one contract to another with the same engine: the exporter patch keeps the same keys, so server-side apply removes nothing. Test in Task 4.
- An update of a `SearchConfig` that sets `spec.engine` to the same value, with other fields changed: the API server accepts it. Test in Task 6.

---

## Part 1: resolve what differs for a search engine in one package (#1311)

**Files that change:**

- Create: `pkg/searchengine/engine.go`, `pkg/searchengine/doc.go`, `pkg/searchengine/engine_test.go`, `pkg/searchengine/readers_test.go`
- Create: `pkg/snapshotrepository/` (moved code, Task 5)
- Modify: `pkg/clusterstorage/{storage.go,resolve.go,esadmin.go,claimkey.go,doc.go}`
- Modify: `pkg/camundaversion/facts.go` (only if Task 1 needs an exported accessor)
- Modify: `pkg/components/camundacluster/{render.go,backup.go,truststore.go}`, `internal/controller/camundacluster/{precheck.go,storagefloor.go,indexreplicas.go,backup.go}`
- Modify: `pkg/components/camundaoptimize/{render.go,exporter.go}`, `internal/controller/camundaoptimize/precheck.go`
- Modify: `internal/controller/logicalbackupelasticsearch/admit.go`, `internal/controller/logicalrestoreelasticsearch/secondary.go`, `internal/controller/searchconfig/controller.go`, `pkg/components/elasticsearchcluster/{components.go,snapshotstorage.go}`
- Modify: `api/v1/searchconfig_types.go`, `api/v1/searchconfig_types_test.go` (or the file that holds the CEL tests of the kind), `docs/crds/searchconfig.md`, generated CRD and API docs

Work in the worktree `.claude/worktrees/resolve-search-engine-once` on the branch `refactor/resolve-search-engine-once`, created from `origin/main`.

### Task 1: The engine value

**Files:**
- Create: `pkg/searchengine/doc.go`, `pkg/searchengine/engine.go`
- Test: `pkg/searchengine/engine_test.go`

**Interfaces:**
- Consumes: `v1.SearchEngine`, `v1.SearchEngineElasticsearch` (`api/v1/searchconfig_types.go`), `camundaconfig.Key` and the existing `Key*Elasticsearch*` constants (`pkg/camundaconfig/keys.go`), `camundaversion.Facts` and `camundaversion.ESFloor` (`pkg/camundaversion/facts.go`).
- Produces:

```go
// Engine is what differs for one search engine. Callers read its fields
// and never compare Name with a constant.
type Engine struct {
	Name        v1.SearchEngine
	DisplayName string // "Elasticsearch", for messages
	CamundaType string // value of camunda.data.secondary-storage.type
	Storage     StorageKeys
	Exporter    Exporter
	Optimize    OptimizeEnv
}

// StorageKeys are the keys of the orchestration cluster for the engine.
type StorageKeys struct {
	URL, Username, Password, IndexReplicas                                    camundaconfig.Key
	SecurityEnabled, SecurityCertificatePath, SecurityVerifyHostname, SecuritySelfSigned camundaconfig.Key
	BackupRepositoryName                                                      camundaconfig.Key
}

// Exporter is the record exporter that Optimize reads.
type Exporter struct {
	ClassName string // value, "io.camunda.zeebe.exporter.ElasticsearchExporter"
	ClassNameKey, URL, IndexPrefix, Username, Password, IndexReplicas camundaconfig.Key
}

// OptimizeEnv holds the Optimize environment variable names for the engine.
type OptimizeEnv struct {
	Database                                            string // value of CAMUNDA_OPTIMIZE_DATABASE
	Host, Port, Username, Password                      string
	SSLEnabled, CertificateAuthorities, SelfSigned       string
	IndexReplicas                                       string
}

func For(engine v1.SearchEngine) (Engine, error)
func (e Engine) AllowsVersion(facts camundaversion.Facts, version string) bool
func (e Engine) FloorText(facts camundaversion.Facts) string
```

The key constants stay in `pkg/camundaconfig`, because its registry lists them. `Engine` refers to them. The Optimize env names move from the `env*` constants of `pkg/components/camundaoptimize/render.go` into `For`, with their comments.

- [ ] **Step 1: Write the failing tests** in `engine_test.go`:
  - `TestForElasticsearch`: `For(v1.SearchEngineElasticsearch)` returns no error, and `assert.Equal` on every field against the literal of today. For the keys, compare with the `camundaconfig` constants (`camundaconfig.KeyElasticsearchURL`, ...). For Optimize, compare with the literal strings: `"elasticsearch"`, `"OPTIMIZE_ELASTICSEARCH_HOST"`, `"OPTIMIZE_ELASTICSEARCH_HTTP_PORT"`, `"CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_USERNAME"`, `"CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_PASSWORD"`, `"CAMUNDA_OPTIMIZE_ELASTICSEARCH_SSL_ENABLED"`, `"CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_SSL_CERTIFICATE_AUTHORITIES"`, `"CAMUNDA_OPTIMIZE_ELASTICSEARCH_SECURITY_SSL_SELF_SIGNED"`, `"CAMUNDA_OPTIMIZE_ELASTICSEARCH_SETTINGS_INDEX_NUMBER_OF_REPLICAS"`. `CamundaType` is `"elasticsearch"`, `DisplayName` is `"Elasticsearch"`, `Exporter.ClassName` is `"io.camunda.zeebe.exporter.ElasticsearchExporter"`.
  - `TestForUnknownEngine`: `For("opensearch")` and `For("")` return an error whose text contains the name in quotes.
  - `TestAllowsVersion`: for the facts of 8.9 and 8.10, the same table of versions as the existing `ESFloor.AllowsVersion` test, through `Engine.AllowsVersion`.
- [ ] **Step 2: Run** `go test ./pkg/searchengine/` (bounded). Expected: FAIL, the package does not compile.
- [ ] **Step 3: Implement** `For`, the types, and the two floor methods. `For` holds the one `switch` on the engine name. The floor methods delegate to `facts.Elasticsearch`.
- [ ] **Step 4: Run** the tests. Expected: PASS.
- [ ] **Step 5: Commit** `feat(searchengine): resolve what differs for a search engine in one value (#1311)`.

### Task 2: The resolved storage carries the engine

**Files:**
- Modify: `pkg/clusterstorage/storage.go`, `resolve.go`, `esadmin.go`, `doc.go`
- Test: the existing `_test.go` files of the package

**Interfaces:**
- Consumes: `searchengine.For`, `searchengine.Engine`.
- Produces:
  - `Storage.Engine searchengine.Engine`, set by `Ref.Resolve` and `ResolveContract` for `KindSearch`, zero for `KindDatabase`.
  - `func (s Storage) CamundaType() string`: `s.Engine.CamundaType` for `KindSearch`, `"rdbms"` for `KindDatabase`. `Kind.CamundaType` is removed.
  - A new `Failure` cause for an engine that `For` refuses, next to the causes that exist (name it in the style of `CauseWrongKind`). Its message names the `SearchConfig` and the engine.
  - `ElasticsearchAdmin` is renamed `SearchAdmin`. Its error texts say "the search engine credentials" and "the search engine CA".
- The claim key and the contract string keep the prefix `elasticsearch|` in this part. The constant that holds it is no longer tied to `CamundaType`. Part 2 changes the prefix.

- [ ] **Step 1: Write the failing tests:** a resolve of a cluster on a `SearchConfig` returns `Storage.Engine.Name == v1.SearchEngineElasticsearch` and `Storage.CamundaType() == "elasticsearch"`. A resolve of a cluster on a `DatabaseConfig` returns a zero `Engine` and `CamundaType() == "rdbms"`. A resolve of a `SearchConfig` with `spec.engine: "other"` (built in the test with a fake client, which skips the enum) returns the new failure cause and no error. The claim key of a search storage still starts with `elasticsearch|`.
- [ ] **Step 2: Run** `go test ./pkg/clusterstorage/`. Expected: FAIL to compile.
- [ ] **Step 3: Implement.** Update each caller of `Kind.CamundaType` and `ElasticsearchAdmin` so that the module builds (`go build ./...`, `go vet -tags=e2e ./test/e2e/`).
- [ ] **Step 4: Run** the package tests and `go build ./...`. Expected: PASS.
- [ ] **Step 5: Commit** `refactor(clusterstorage): carry the search engine with the resolved storage (#1311)`.

### Task 3: The cluster reads the engine

**Files:**
- Modify: `pkg/components/camundacluster/render.go` (`storageEnv`, the legacy replica env), `backup.go` (repository name key), `truststore.go` (comments and names only where they say Elasticsearch for a neutral thing)
- Modify: `internal/controller/camundacluster/storagefloor.go`, `precheck.go`, `indexreplicas.go`, `backup.go`
- Test: the existing unit and golden tests of both packages

**Interfaces:**
- Consumes: `Storage.Engine.Storage.*` keys, `Storage.CamundaType()`, `Engine.AllowsVersion`, `Engine.FloorText`, `Engine.DisplayName`.
- Produces: nothing new.

- [ ] **Step 1: Run** the golden and unit tests of both packages before any edit, and keep the result as the baseline.
- [ ] **Step 2: Replace** each `camundaconfig.KeyElasticsearch*` and `KeyBackupRepositoryName` use with the field of `in.Storage.Engine.Storage`. Replace the Elasticsearch floor code in `storagefloor.go` with the two `Engine` methods. Replace the word "Elasticsearch" in event and condition messages with `Engine.DisplayName`, so that the text of today does not change.
- [ ] **Step 3: Add one test** to the render tests: with a `Storage` whose `Engine` has every `StorageKeys` field set to a distinct fake key, the rendered env uses those keys and none of the `camundaconfig` Elasticsearch constants. This pins that the renderer has no fixed engine key.
- [ ] **Step 4: Run** the tests. Expected: PASS, and `git status --porcelain` shows no changed golden file.
- [ ] **Step 5: Commit** `refactor(camundacluster): read the storage keys from the search engine (#1311)`.

### Task 4: Optimize reads the engine

**Files:**
- Modify: `pkg/components/camundaoptimize/render.go`, `exporter.go`, `render_source_test.go` (it proves each env name against a Camunda clone, and must now read the names from `searchengine`)
- Modify: `internal/controller/camundaoptimize/precheck.go` and the caller of `ExporterEnv`
- Test: the existing tests of both packages

**Interfaces:**
- Consumes: `Engine.Optimize.*`, `Engine.Exporter.*`.
- Produces: `func ExporterEnv(engine searchengine.Engine, storage v1.SearchConfigSpec, replicas *int32) []corev1.EnvVar`. The constant `ExporterClassName` is removed, and its comment moves to `searchengine`.

- [ ] **Step 1: Write the failing tests:** `ExporterEnv` with the Elasticsearch engine returns the same entries as today (copy the expectation of the existing test). `ExporterEnv` with an engine of fake exporter keys returns only those keys. A second render test does the same for the Optimize container env.
- [ ] **Step 2: Run** `go test ./pkg/components/camundaoptimize/`. Expected: FAIL to compile.
- [ ] **Step 3: Implement.** Remove the `envElasticsearch*` and `databaseElasticsearch` constants from `render.go`. The renderer takes the engine from its input, which the controller fills from the resolved storage.
- [ ] **Step 4: Run** the tests of both packages. Expected: PASS, no golden file changed.
- [ ] **Step 5: Commit** `refactor(camundaoptimize): read the env names and the exporter from the search engine (#1311)`.

### Task 5: Backup, restore, the probe, and the repository settings

**Files:**
- Create: `pkg/snapshotrepository/` with the code moved from `pkg/components/elasticsearchcluster/`: `RepositoryName`, `RepositoryBasePath`, `RepositoryConfig`, `RepositoryConfigAt`, and their tests. Keep the function names.
- Modify: `pkg/components/elasticsearchcluster/{components.go,snapshotstorage.go}` and `internal/controller/elasticsearchcluster/snapshotrepository.go` to call the new package
- Modify: `internal/controller/logicalrestoreelasticsearch/secondary.go` to call the new package. It must no longer import `pkg/components/elasticsearchcluster`.
- Modify: `internal/controller/logicalbackupelasticsearch/admit.go` (the env comparison uses `Engine.Storage.URL.Env()` and `Engine.Storage.BackupRepositoryName.Env()`)
- Modify: `internal/controller/searchconfig/controller.go` (the Ready message uses `Engine.DisplayName`, and an engine that `For` refuses gives `Ready` false with the reason `InvalidReference`)

**Interfaces:**
- Consumes: `searchengine.For` (the probe holds a `SearchConfig`, not a `Storage`), `Storage.Engine`.
- Produces: `pkg/snapshotrepository` with the four functions above. It imports no ECK type.

- [ ] **Step 1: Move** the repository code and its tests with `git mv` where a whole file moves. Run `go build ./...` and the moved tests. Expected: PASS.
- [ ] **Step 2: Write the failing test** for the probe: a `SearchConfig` with an unknown engine gets `Ready` false, reason `InvalidReference`, and a message that names the engine.
- [ ] **Step 3: Implement** the three reader changes.
- [ ] **Step 4: Run** `go test ./internal/controller/searchconfig/ ./internal/controller/logicalbackupelasticsearch/ ./internal/controller/logicalrestoreelasticsearch/ ./pkg/snapshotrepository/ ./pkg/components/elasticsearchcluster/`. Expected: PASS.
- [ ] **Step 5: Commit** `refactor(snapshotrepository): move the repository settings out of the ECK components (#1311)` and `refactor(logicalbackup): read the engine keys from the search engine (#1311)`.

### Task 6: The engine of a contract is fixed, and the guard test

**Files:**
- Modify: `api/v1/searchconfig_types.go` (CEL on `Engine`: `rule="self == oldSelf",message="engine is immutable"`), its GoDoc, and the CEL test file of the kind
- Create: `pkg/searchengine/readers_test.go`
- Modify: `docs/crds/searchconfig.md`
- Generated: `make manifests generate`, `make api-docs`, `make fleet-generate`, `make fleet-scenarios`

- [ ] **Step 1: Write the failing API test:** an update that changes `spec.engine` is refused with "engine is immutable". An update that changes `spec.endpoint` and keeps the engine is accepted.
- [ ] **Step 2: Add** the marker, run `make manifests generate`, and run the API test (`go -C api test ./...` or the envtest suite that holds CEL tests of the kind). Expected: PASS.
- [ ] **Step 3: Write the guard test** `TestNoReaderNamesAnEngine` in `readers_test.go`. It walks the non-test `.go` files of the root module and fails when a file outside this allow list contains an identifier that matches `Key(Exporter)?Elasticsearch\w*` or a string literal that contains `OPTIMIZE_ELASTICSEARCH`: `pkg/searchengine/`, `pkg/camundaconfig/`, `pkg/components/elasticsearchcluster/`, `pkg/wrappers/eckelasticsearch/`, `internal/controller/elasticsearchcluster/`. The failure message lists each file and line.
- [ ] **Step 4: Run** it. Expected: PASS. A failure here means a reader that Tasks 3 to 5 missed. Fix the reader, not the allow list.
- [ ] **Step 5: Update** `docs/crds/searchconfig.md` (load `writing-operator-docs` first): `engine` cannot change after creation. Run `make api-docs`, `make fleet-generate`, `make fleet-scenarios`.
- [ ] **Step 6: Run every gate** of `CLAUDE.md` § Commands that applies: `go test ./...`, `go -C api test ./...`, `go -C conformance test ./...`, `make lint`, `make manifests generate`, `make api-docs`, `make merge-fixtures`, `make claimpolicy-fixtures`, `go vet -tags=e2e ./test/e2e/`, `mkdocs build --strict`, `make docs-sentences`, `make fleet-generate`, `make fleet-scenarios`, and the other `fleet-*` gates if `fleet-manager/src/generated` changed. Each generator leaves `git status --porcelain` empty after its commit.
- [ ] **Step 7: Commit** `feat(api): fix the engine of a SearchConfig after creation (#1311)` and `test(searchengine): fail when a reader names an engine (#1311)`.

### Part 1 wrap-up

- [ ] Local review by a fresh reviewer before the PR, against this plan, the spec, and `ocf:structuring-operators`.
- [ ] Open the PR to `main` with `feature-dev-workflow:opening-a-pull-request`: `refactor(searchengine): resolve what differs for a search engine in one package`, body `Closes #1311`. The user merges it.
- [ ] After the merge: write the plan of part 2a and 2b from the merged code.

## Parts 2 to 4: what their plans must carry

Each bullet is a requirement of the spec that the plan of the part turns into tasks.

**Part 2a (#1312), shared plumbing, to `main`.** Neutral Go names for `DatabaseServerSize`, `DatabaseServerResources`, `DatabaseServerSizeOffer`, and `DatabaseServerClassParametersRef`, with unchanged JSON and CRD output. One package for accept, the class finalizer, the in-use check, the startup objects, and the served-class lookup, generic over the server and class kinds. The CloudNativePG controllers call it. `make manifests` leaves no diff in the database CRDs.

**Part 2b (#1312), the swap.** `SearchServer`, `SearchServerClass`, `ECKSettings` with the fields and rules of the spec. `eckclass` and `eckserver` controllers on the shared plumbing. Startup objects `eck` and `default`. `CamundaRelease.spec.searchServer.versions`. Option `search-server`, `Environment.spec.searchServerClasses`. Claim key prefix `search|`. Reasons `EngineNotServed` and the neutral ones. `status.volumes` and `status.snapshotRepository` neutral. Removal of `ElasticsearchCluster`, its preset, `spec.presets.elasticsearchCluster`, and the option `elasticsearch`, with the hand edit of `PROJECT` that `AGENTS.md` describes. Kinds scaffolded with `kubebuilder create api` and the three hand fixes of `AGENTS.md`. Fleet manager, scenarios, samples, `config/example`, docs, and e2e manifests follow. The guard test of part 1 updates its allow list to the new ECK packages.

**Part 3 (#1313).** The two kind renames with their controllers, labels, `storageSizes` field, `BackupSchedule` mapping, samples, docs, fleet manager, and e2e. `PROJECT` hand edit for the removed kinds.

**Part 4 (#1314).** Search class checks in `conformance/` with a reference controller and self-test, the e2e job for the class `eck`, the guide with its test, the architecture list for a second engine, and the fleet manager class pages with the `ECKSettings` editor and stories.
