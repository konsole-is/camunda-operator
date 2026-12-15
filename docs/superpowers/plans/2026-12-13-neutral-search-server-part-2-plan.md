# Neutral Search Server, Part 2 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give the search side the class model of the database side: first share the size types and the class plumbing (2a), then replace `ElasticsearchCluster` with `SearchServer` behind a class (2b).

**Architecture:** 2a is one PR to `main` with no behavior change. It gives the size types neutral Go names and moves the class plumbing out of the CloudNativePG packages into `pkg/serverclass`, which works on a plain value that each controller builds from its own class kind. 2b is a feature branch with sub-PRs and gets its task list in the second half of this file when 2a is merged.

**Tech Stack:** Go 1.27, controller-runtime, ocf, kubebuilder markers with CEL, Ginkgo/Gomega (envtest), testify.

**Spec:** `/home/aegir/Documents/personal/camunda-operator/docs/superpowers/specs/2026-12-09-neutral-search-server-design.md` (section "Shared with the database side" for 2a). Parent plan with the conventions of the epic: `/home/aegir/Documents/personal/camunda-operator/docs/superpowers/plans/2026-12-09-neutral-search-server-plan.md`.

## Global Constraints

- 2a changes no behavior: no condition, reason, message, event, finalizer name, RBAC rule, or JSON field changes. No golden snapshot changes. The only generated text that changes is the description of a renamed type.
- The JSON of `DatabaseServer`, `DatabaseServerClass`, and the plugin parameter schemas does not change.
- The search side must not copy the class code. After 2a the CloudNativePG packages hold no second copy of what `pkg/serverclass` does.
- Idiom: resolve once, pass the value. Each controller reduces its class object to one `serverclass.Class` value. No interface with one implementation for each kind, and no type switch on a kind inside `pkg/serverclass`.
- `pkg/serverclass` imports no CloudNativePG type and no `api/providers` type. It is under `pkg/`, not under `internal/controller/` (a test of `internal/reconcilers` expects each package there to start a controller).
- The `api` module never imports controller-runtime. The conformance module imports only the `api` module, so it and `conformance/echoclass` keep their own class logic.
- Apply with server-side apply. Status is written once for each reconcile through the ocf `FlushStatus`.
- No migration code and no compatibility alias for a renamed type.
- Tests: testify `assert`/`require` in unit tests, never `t.Fatal`. Ginkgo/Gomega in controller suites. Helpers stay in `_test.go` files. A moved test keeps each case it has.
- Comments follow `feature-dev-workflow:writing-code-comments` and `how-we-write-go`: short, no semicolons, none of "may", "would", "could", "should", no history. A moved comment loses the words that name PostgreSQL or CloudNativePG where the code is now neutral.
- Every heavy command runs through `feature-dev-workflow:bounding-heavy-commands`, under `env -u GOROOT`.
- `docs/superpowers/` is gitignored. Never commit a file from it.
- Commits: `<type>(<area>): <imperative summary> (#1312)`.

## Review Focus

- A class of another controller: the shared code writes nothing to it, adds no finalizer, and reports no metric. Covered by the kept envtest spec "leaves a class of another controller alone" and a unit test of `Serves` in Task 2.
- A class with no `parametersRef`: accepted, and the settings result is "none". Unit test in Task 2.
- A class that is deleted while a server names it only in the live read (the cache is behind): the finalizer stays. The kept test `TestReconcileKeepsTheFinalizerWhileALiveReadFindsAServer` must pass against the shared code in Task 3.
- A conflict on the finalizer patch: a requeue, never an error and never a retry loop. Kept test `TestReconcileRequeuesWhenTheClassChangedSinceTheRead`, Task 3.
- A shipped object that a person deleted after the start: it stays deleted until the next start. Kept spec in `shipped_test.go`, Task 4.

---

## Part 2a: share the size types and the class plumbing (#1312)

Branch `refactor/share-class-plumbing` from `origin/main`, worktree `.claude/worktrees/share-class-plumbing`. One PR to `main` with `Towards #1312`.

### Task 1: Neutral Go names for the size types

**Files:**
- Rename: `api/v1/databaseserversize_types.go` to `api/v1/serversize_types.go`
- Modify: `api/v1/databaseserverclass_types.go`, `api/v1/databaseserver_types.go`, every Go file that names the types (the CloudNativePG packages and tests, `internal/controller/plugins/builtin/{postgresql,managementdatabase,adapter}`, `pkg/components/managementdatabases`, `pkg/serversize`, `conformance/`, `test/e2e/`), `docs/guides/writing-a-class-controller.md` (the Go example)
- Generated: `api/v1/zz_generated.deepcopy.go`, `config/crd/bases`, `docs/crds/api-reference.md`, `fleet-manager/src/generated`

**Interfaces:**
- Produces, in `api/v1`:
  - `ServerSize` (was `DatabaseServerSize`)
  - `ServerResources` (was `DatabaseServerResources`)
  - `ServerSizeOffer` (was `DatabaseServerSizeOffer`)
  - `ClassParametersRef` (was `DatabaseServerClassParametersRef`)
  - `CPUAndMemory` keeps its name.
  Fields, JSON tags, markers, and CEL rules do not change.

- [ ] **Step 1:** Rename the four types and the file with `gopls rename` or a careful search and replace over the three modules. The GoDoc of each type starts with its new name and says "a server", not "a database server", where the sentence is about the shared type.
- [ ] **Step 2:** `pkg/serversize`: `func Check(size v1.ServerSize) error`. Its package comment says that it checks the size of a server of any class.
- [ ] **Step 3:** Run `make manifests generate`, `make api-docs`, `make fleet-generate`. Expected: the CRD schemas differ only in the description text of the renamed types. `git diff --stat config/crd` shows no structural change (check with `git diff config/crd | grep '^[+-]' | grep -v description` giving only the `+++`/`---` lines and wrapped description lines).
- [ ] **Step 4:** Run the tests of the three modules, `go build ./...`, `go vet -tags=e2e ./test/e2e/`, `make lint`. Expected: pass, 0 issues.
- [ ] **Step 5:** `grep -rn "DatabaseServerSize\|DatabaseServerResources\|DatabaseServerClassParametersRef" --include=*.go --include=*.md . ` (outside `docs/superpowers`, `site`, `node_modules`) finds nothing.
- [ ] **Step 6:** Commit `refactor(api): give the server size types neutral names (#1312)`.

### Task 2: `pkg/serverclass`: the class value, serving, and acceptance

**Files:**
- Create: `pkg/serverclass/doc.go`, `pkg/serverclass/class.go`, `pkg/serverclass/accept.go`
- Test: `pkg/serverclass/class_test.go`, `pkg/serverclass/accept_test.go`
- Modify: `pkg/components/cloudnativepg/settings.go`, `internal/controller/cloudnativepgclass/{controller.go,watches.go}`, `internal/controller/cloudnativepgserver/{class.go,watches.go,precheck.go}` and their tests

**Interfaces:**
- Consumes: `v1.ServerSizeOffer`, `v1.ClassParametersRef` (Task 1), `serversize.Check`, `conditions.PreCheckFailure`.
- Produces (fit a parameter list to the code where a caller needs it, and keep the names):

```go
// Class is what a class controller reads of a class, whatever its kind.
type Class struct {
	Name          string
	Controller    string
	ParametersRef *v1.ClassParametersRef
	Sizes         []v1.ServerSizeOffer
}

// Serves reports whether the controller named controller serves the class.
func (c Class) Serves(controller string) bool

// PointsTo reports whether the class is served by controller and names the
// settings object name of the kind settings.
func (c Class) PointsTo(controller string, settings schema.GroupKind, name string) bool

// SettingsName returns the name of the settings object of the class.
// It returns "" for a class with no parametersRef, and an
// InvalidParameters failure for a ref of another group or kind.
func (c Class) SettingsName(settings schema.GroupKind) (string, *conditions.PreCheckFailure)

// CheckSizes returns an InvalidSizes failure that names each size offer
// that serversize.Check refuses.
func (c Class) CheckSizes() *conditions.PreCheckFailure

// Accepted returns the Accepted condition of a class: True for a nil
// failure, with the message that controller serves the class.
func Accepted(controller string, failure *conditions.PreCheckFailure) metav1.Condition
```

  Each controller package gets one unexported function that builds the value from its kind, for example `func classOf(class *v1.DatabaseServerClass) serverclass.Class` in `pkg/components/cloudnativepg` (exported there if both CloudNativePG controllers need it).

- [ ] **Step 1: Write the failing tests** in `pkg/serverclass`: `TestServesItsController`, `TestPointsToNeedsControllerGroupKindAndName` (table: each of the four mismatches is false), `TestSettingsNameOfAClassWithoutARef` (empty name, nil failure), `TestSettingsNameRefusesAnotherKind` (reason `InvalidParameters`, the message text of today), `TestCheckSizesNamesEachRefusedOffer` (reason `InvalidSizes`, message `Size offer "x": ...` for each, joined as today), `TestAcceptedOfAFailure` and `TestAcceptedOfNoFailure` (the exact condition of today). Take the expected texts from the code and tests of `pkg/components/cloudnativepg` on `main`.
- [ ] **Step 2:** Run `go test ./pkg/serverclass/`. Expected: FAIL, the package does not build.
- [ ] **Step 3: Implement** `class.go` and `accept.go`.
- [ ] **Step 4: Move the callers.** `cloudnativepg.AcceptClass`, `ResolveSettings`, and `PointsTo` keep their signatures and call the shared code for everything that is not CloudNativePG: the ref check, the size offers, the condition. What stays in the CloudNativePG package: the read of `CloudNativePGSettings`, the "not found" failure, and the check of the base backup schedule. `cloudnativepgclass` uses `Serves` for its predicate and its early return, and `Accepted` for the condition. `cloudnativepgserver.servedClass` uses `Serves`. Delete each line that the shared code now does.
- [ ] **Step 5:** Run the tests of `./pkg/serverclass/`, `./pkg/components/cloudnativepg/`, `./internal/controller/cloudnativepgclass/...`, `./internal/controller/cloudnativepgserver/...`. Expected: PASS with no test expectation changed.
- [ ] **Step 6:** Commit `refactor(serverclass): share how a controller accepts and serves a class (#1312)`.

### Task 3: The finalizer of a class, the in-use check, and the watches

**Files:**
- Create: `pkg/serverclass/finalizer.go`, `pkg/serverclass/inuse.go`, `pkg/serverclass/finalizer_test.go`, `pkg/serverclass/inuse_test.go`
- Modify: `pkg/refindex/databaseserverclass.go` (and its test), `internal/controller/cloudnativepgclass/{controller.go,watches.go}`, `internal/controller/cloudnativepgserver/watches.go`

**Interfaces:**
- Produces:

```go
// Servers names the server kind of a class kind: the list to read, the
// cache index on the class name, and how to read the class name of a server.
type Servers struct {
	List    func() client.ObjectList
	Field   string
	ClassOf func(client.Object) string
}

// InUse reports whether a server names the class. It reads the cache by
// the index first and then every server live, because the API server has
// no field selector for the class of a server.
func (s Servers) InUse(ctx context.Context, cached, live client.Reader, class string) (bool, error)

// SetFinalizer adds or removes the finalizer on the class with an
// optimistic lock. keep says which.
func SetFinalizer(ctx context.Context, c client.Client, class client.Object, finalizer string, keep bool) error

// SettleFinalizer turns a conflict of SetFinalizer into a requeue.
func SettleFinalizer(err error) (ctrl.Result, error)
```

  In `pkg/refindex`: one function that registers the class index of a server kind for a field name, used by `EnsureDatabaseServerClassIndex`. The field name `databaseserver.spec.class` does not change.

- [ ] **Step 1: Write the failing tests** with a fake client: `TestInUseFindsAServerInTheCache`, `TestInUseFindsAServerOnlyInTheLiveRead`, `TestInUseOfAnUnusedClass`, `TestSetFinalizerAddsAndRemoves`, `TestSettleFinalizerRequeuesOnAConflict` (a conflict gives `RequeueAfter` of `ownerstatus.ConflictRequeue` and no error, any other error comes back).
- [ ] **Step 2:** Run them. Expected: FAIL to build.
- [ ] **Step 3: Implement**, by moving the bodies of `inUse`, `setFinalizer`, and `settleFinalizer` out of `cloudnativepgclass/controller.go`.
- [ ] **Step 4: Move the callers.** `cloudnativepgclass` keeps the decision (remove on a deleted unused class, keep on a deleted used class, add otherwise) and calls the shared functions. The map functions `classOf` (server to class) and the class-to-servers enqueue use the `Servers` value where that removes a copy. Leave a map function alone if sharing it needs more code than it removes, and say so in the report.
- [ ] **Step 5:** Run the tests of `./pkg/serverclass/`, `./pkg/refindex/`, both CloudNativePG controller packages. Expected: PASS, with `finalizer_test.go` of `cloudnativepgclass` unchanged.
- [ ] **Step 6:** Commit `refactor(serverclass): share the finalizer and the in-use check of a class (#1312)`.

### Task 4: The objects that the operator creates at its start

**Files:**
- Create: `pkg/serverclass/shipped.go`, `pkg/serverclass/shipped_test.go`
- Modify: `internal/controller/cloudnativepgclass/shipped.go` (and `shipped_test.go` only where a constructor name changes), `internal/reconcilers/reconcilers.go`

**Interfaces:**
- Produces:

```go
// Shipped creates the objects of a class controller that the operator
// ships, when they do not exist. It never updates one that exists.
type Shipped struct{ /* unexported */ }

// NewShipped returns a Shipped that creates objects in the order given.
// name is the name in its log lines.
func NewShipped(c client.Client, name string, objects func() []client.Object) *Shipped

func (s *Shipped) Start(ctx context.Context) error
func (s *Shipped) NeedLeaderElection() bool
func (s *Shipped) Apply(ctx context.Context) error
```

- [ ] **Step 1: Write the failing tests** with a fake client: `TestApplyCreatesEachObjectInOrder`, `TestApplyKeepsAnObjectThatExists` (a changed spec stays), `TestApplyToleratesAnObjectCreatedInBetween` (AlreadyExists is no error), `TestShippedNeedsLeaderElection`.
- [ ] **Step 2:** Run them. Expected: FAIL to build.
- [ ] **Step 3: Implement** by moving `Start`, `NeedLeaderElection`, `Apply`, and `createIfAbsent`, with the retry and its `maxRetryDelay`.
- [ ] **Step 4:** `cloudnativepgclass.NewShipped(c)` stays as the constructor that `internal/reconcilers` calls. It returns the shared type with the two CloudNativePG objects. The RBAC markers stay in `cloudnativepgclass/shipped.go`.
- [ ] **Step 5:** Run the tests of `./pkg/serverclass/`, `./internal/controller/cloudnativepgclass/...`, `./internal/reconcilers/...`. Expected: PASS. Then `make manifests`: `git status --porcelain config` prints nothing.
- [ ] **Step 6:** Commit `refactor(serverclass): share the startup objects of a class controller (#1312)`.

### Task 5: No copy left, and every gate

**Files:**
- Modify: `docs/architecture.md` (one short paragraph, only if the page describes where the class code lives), `docs/guides/writing-a-class-controller.md` (only type names from Task 1)

- [ ] **Step 1:** Read `internal/controller/cloudnativepgclass`, `internal/controller/cloudnativepgserver/{class.go,watches.go}`, and `pkg/components/cloudnativepg/settings.go` once more against `pkg/serverclass`. Each thing that a second class controller needs and that is not about CloudNativePG is in the shared package. List in the report what stayed and why.
- [ ] **Step 2:** Run every gate of `CLAUDE.md` that applies: `make setup-envtest`, the tests of the three modules, `make lint`, `make manifests generate`, `make api-docs`, `make merge-fixtures`, `make claimpolicy-fixtures`, `go vet -tags=e2e ./test/e2e/`, `mkdocs build --strict`, `make docs-sentences`, `make fleet-generate`, `make fleet-scenarios`, and the `fleet-*` gates if a file under `fleet-manager/` changed. Each generator leaves `git status --porcelain` empty.
- [ ] **Step 3:** Commit what the gates changed, if anything: `chore(serverclass): regenerate after the shared class code (#1312)`.

### Wrap-up of 2a

Fresh local review of the whole branch, one fix wave, then the PR `refactor(serverclass): share the class plumbing and the size types of a server` to `main` with `Towards #1312`. The user merges.

---

## Part 2b: the swap (#1312)

Written 2026-12-13 from `main` at 5df9f5c23 (2a merged as #1317). Inventory of the old kinds: `docs/superpowers/plans/2026-12-13-part-2b-inventory.md`. Spec sections: "The kinds", "The release", "The ECK controller", "Claims and the environment".

### Model

- Feature branch `feat/neutral-search-server` off `main`, integration worktree `.claude/worktrees/neutral-search-server`. Sub-PRs target the feature branch with `Towards #1312`. The integration PR to `main` carries `Closes #1312`, and the user merges it.
- `sub_pr_approval: autonomous`, `sub_pr_review_loop: on` (a local fresh reviewer first, then Copilot by manual request, until a clean round), `sub_pr_target: feature-branch`. A sub-PR merges when its review is clean and Lint, Tests, and Chart pass. e2e runs in CI on the integration PR.
- Inside the feature branch the old and the new kinds exist side by side until S6. Each sub-PR keeps every gate green by itself. The integration diff shows only the swap.

### Global constraints of 2b (in addition to the list at the top)

- The engine enum accepts only `elasticsearch`.
- No Go package outside `pkg/components/eck`, `pkg/wrappers/eckelasticsearch`, `internal/controller/eckserver`, `internal/controller/eckclass`, and their tests imports an ECK type or `pkg/components/eck`.
- No controller or component branches on the engine. A reader gets the engine from `clusterstorage.Storage.Engine` or from `searchengine.For`, once.
- The search side copies no class code: `eckclass` and `eckserver` call `pkg/serverclass` through one `serverclass.Controller` value in `pkg/components/eck`.
- An e2e suite or a golden snapshot for a cluster on Elasticsearch changes names and manifests only, never an assertion.
- New kinds are scaffolded with `kubebuilder create api` and get the three hand fixes of `AGENTS.md`. A removed kind gets the hand edit of `PROJECT`, and the PR body says so.
- Where the spec leaves a behavior open, the behavior of `DatabaseServer` and `DatabaseServerClass` is the answer. Read the CloudNativePG code first.
- Camunda facts come from the `camunda-docs` MCP server or from tests in the repository.

### Sub-PRs

| # | Branch | After | Content |
| --- | --- | --- | --- |
| S1 | `feat/neutral-search-server--api` | — | The three kinds and their CRDs, shared field types with neutral Go names, `CamundaRelease.spec.searchServer.versions`, `Environment.spec.searchServerClasses`, reason `EngineNotServed`, the version floor on `searchengine.Engine`, the claim key prefix `search` |
| S2 | `feat/neutral-search-server--eck` | S1 | `pkg/components/eck`, `internal/controller/eckclass`, `internal/controller/eckserver` on `pkg/serverclass`, shipped `eck` and `default`, schema and controller suites, goldens, the settings-not-found helper in `pkg/serverclass`, CRDs and roles join the kustomizations, samples |
| S3 | `feat/neutral-search-server--claims` | S2 | Option `search-server` with its handler, schema, registration, `claimpolicy` on `searchServerClasses`, the `Environment` controller, `camundaclusterclaim` names, conformance schema copy, claim policy fixtures, the two claim e2e suites. The option `elasticsearch` and the readers of `presets.elasticsearchCluster` go. Parallel with S4. |
| S4 | `feat/neutral-search-server--manifests` | S2 | Every e2e suite that creates or reads an `ElasticsearchCluster` (not the two of S3), `config/samples`, `config/example`, `hack/exampleversions`, `test/utils` label and `test-e2e.yml`, the docs pages and guides, `README.md`, `mkdocs.yml`. Parallel with S3. |
| S5 | `feat/neutral-search-server--fleet` | S3 | The hand-written fleet manager files: storage step of the create flow on classes and size offers, the builtin storage view, usage, policy, the presets pages without the Elasticsearch preset, the release editor on `searchServer.versions`, the hand-written scenario files, stories and tests |
| S6 | `feat/neutral-search-server--remove` | S3, S4, S5 | Removal of `ElasticsearchCluster`, `ElasticsearchClusterPreset`, their controller, component, wrapper, and merge fixtures, `CamundaRelease.spec.elasticsearch`, `Environment.spec.presets.elasticsearchCluster`, `labels.ElasticsearchClusterKey`, `hack/fleetchart` and `hack/tsfielddocs` entries, `PROJECT` blocks, RBAC roles. The guard allow list of `pkg/searchengine/readers_test.go` names only the new packages. Every generator. |

Then `feature-dev-workflow:reviewing-feature-progress`, the integration PR, and its review loop.

### Contracts

| Name | Producer | Consumers | Shape | Realization |
| --- | --- | --- | --- | --- |
| `search-server-api` | S1 | S2-S6 | The Go types and JSON of `SearchServer`, `SearchServerClass`, `ECKSettings` as in S1 Task 2, `ReleaseSearchServerSpec`, `Environment.spec.searchServerClasses` | merged into the feature branch before S2 starts |
| `eck-names` | S2 | S3, S4, S5 | `eck.ControllerName = "camunda.io/eck"`, `eck.ShippedClass = "eck"`, `eck.ShippedSettings = "default"`, `eck.SettingsKind = "ECKSettings"`, `eck.ServiceAccountName(server)`, pod label `camunda.io/search-server=<name>`, published `SearchConfig` named `spec.searchConfig`, conditions of today | merged before S3 and S4 start |
| `search-server-option` | S3 | S4 (docs), S5 | Registration `search-server`, section `secondary-storage`, default option. Parameters: `class` (required), `releaseRef` (required), `engine` (default `elasticsearch`), `size`, `instances`, `storageSize`, and the same three under `overrides`. A claim edits `class` and `overrides`. Backing object `SearchServer <claim>-search`. Output `storage` = `{"search": <name>}`. Allowed classes from `Environment.spec.searchServerClasses`, an empty list allows none. | fixed here, so S4 can run next to S3. S5 starts after S3 merged. |

### Conventions of 2b

- **Layout.** As the CloudNativePG packages: `pkg/components/eck/{settings.go,resolve.go,ignored.go,components.go,metrics.go,snapshotstorage.go}`, `internal/controller/eckclass/{controller.go,watches.go,shipped.go}`, `internal/controller/eckserver/{controller.go,class.go or none,precheck.go,watches.go,storage.go,snapshotrepository.go}`. Index in `pkg/refindex/searchserverclass.go`.
- **Naming.** Go identifiers say `SearchServer`, never `Elasticsearch`, outside the ECK packages and `pkg/searchengine`. Field index names: `searchserver.spec.class`, `searchserver.spec.releaseRef`. Controller names are the package names.
- **Conditions.** The component conditions keep their names of today (`CredentialsReady`, `ElasticsearchReady`, `StorageContractReady`, `KeystoreReady`, `SnapshotRepositoryReady`, `MetricsReady`). Neutral `Ready` reasons: `ClassNotAccepted`, `SizeFormMissing`, `StorageSizeMissing`, `EngineNotServed`, plus `InvalidReference`, `UnsupportedVersion`, `MissingSecret`, `ECKNotInstalled` as today.
- **Idiom.** Resolve once: `eck.Resolve(server, settings, release)` returns one value with every setting that the components read, as `cloudnativepg` does. No preset merge.
- **Vocabulary.** "search server" for the resource, "class" for the provider choice, "settings" for `ECKSettings`, "contract" for `SearchConfig`.

### Review Focus of 2b

- A `SearchServer` whose class names another controller: `eckserver` writes nothing, records no event, and reports no metric. Envtest in S2.
- A `SearchServer` with an engine that the class does not serve: not possible while the enum has one value, so the check is a unit test of the pre-check with a hand-built server, reason `EngineNotServed`. S2.
- A server with neither `version` nor a release entry for its engine: `Ready` false, and the message names the release and the engine. S2.
- A Secret that `ECKSettings` names and that is missing in the namespace of one server: only that server is not `Ready`. S2.
- A shipped class or settings object that an administrator changed: the start of the operator leaves it. S2, through `serverclass.Shipped`.
- An `Environment` with an empty `searchServerClasses`: a claim with the option `search-server` is refused with the message form of `databaseServerClasses`. S3.
- A live server whose claim asks for a smaller storage size or another class: the handler keeps the live values and warns in the summary. S3.

### S1: the API

One worktree, tasks in sequence with `superpowers:subagent-driven-development`.

**Task 1: Neutral names for the field types that both server kinds share.**
`DatabaseServerStorage` → `ServerStorage`, `DatabaseServerEncryption` → `ServerStorageEncryption`, `DatabaseServerIdentity` → `ServerIdentity`, `DatabaseServerBackupStorage` → `ServerBackupStorage`, moved to `api/v1/serverfields_types.go` with their markers and CEL rules unchanged. `DatabaseServerPITR` and the status types stay. JSON and CRD schemas change in description text only. GoDoc says "a server" where the type is shared. Regenerate (`make manifests generate`, `make api-docs`, `make fleet-generate`). Proof: the filtered CRD diff shows description lines only. Commit `refactor(api): give the shared server field types neutral names (#1312)`.

**Task 2: The three kinds.**
Scaffold with `kubebuilder create api --group core --version v1 --kind SearchServer --resource --controller=false`, the same for `SearchServerClass`, and `--group providers --kind ECKSettings`. Apply the three hand fixes of `AGENTS.md` (the CRDs, roles, and samples do not join the kustomizations until S2).

```go
// api/v1/searchserver_types.go
type SearchServerSpec struct {
    Class         string               `json:"class"`               // required, immutable, name pattern and MaxLength of DatabaseServerSpec.Class
    Engine        SearchEngine         `json:"engine"`              // required, immutable ("engine is immutable"), the enum of SearchConfig
    ReleaseRef    string               `json:"releaseRef,omitempty"`
    Version       string               `json:"version,omitempty"`   // Pattern ^\d+\.\d+\.\d+$
    Size          *ServerSize          `json:"size,omitempty"`
    Instances     *int32               `json:"instances,omitempty"` // Minimum=1
    Storage       *ServerStorage       `json:"storage,omitempty"`
    BackupStorage *ServerBackupStorage `json:"backupStorage,omitempty"`
    Identity      *ServerIdentity      `json:"identity,omitempty"`
    SearchConfig  string               `json:"searchConfig"`        // required, name pattern, MaxLength=253
    Suspend       bool                 `json:"suspend,omitempty"`
}
type SearchServerStatus struct {
    ObservedGeneration int64                 `json:"observedGeneration,omitempty"`
    Version            string                `json:"version,omitempty"`
    IgnoredFields      []string              `json:"ignoredFields,omitempty"`  // listType=set
    SnapshotRepository string                `json:"snapshotRepository,omitempty"`
    Volumes            []VolumeStatus        `json:"volumes,omitempty"`        // listType=map, listMapKey=name
    Provider           *apiextensionsv1.JSON `json:"provider,omitempty"`
    Conditions         []metav1.Condition    `json:"conditions,omitempty"`     // listType=map, listMapKey=type
}
// api/v1/searchserverclass_types.go: the spec of DatabaseServerClassSpec field for field
type SearchServerClassSpec struct {
    Controller    string              `json:"controller"`              // immutable
    ParametersRef *ClassParametersRef `json:"parametersRef,omitempty"`
    Sizes         []ServerSizeOffer   `json:"sizes,omitempty"`         // listMapKey=name, MaxItems=32
}
// api/providers/v1/ecksettings_types.go: cluster-scoped, no status
type ECKSettingsSpec struct {
    StorageClassName *string
    Scheduling       *camundav1.SchedulingSpec
    PodLabels, PodAnnotations map[string]string
    Monitoring       *MonitoringSpec          // the type of ElasticsearchClusterSpec today
    ExtraEnv         []corev1.EnvVar
    ExtraEnvFrom     []corev1.EnvFromSource
    SecureSettings   []SecureSettingsSource
    PersistentVolumeClaimRetentionPolicy *camundav1.PersistentVolumeClaimRetentionPolicy
}
```

Rules on `SearchServerSpec`, each copied from `DatabaseServerSpec` with its message: `class` and `engine` do not change, the size rules, `storage` cannot be removed, `identity.serviceAccountName` does not change, and exactly as there, whether `releaseRef` or `version` is needed is a controller check and not a schema rule. Print columns of `SearchServer`: Class, Engine, Ready, Reason, Version, Age. Of `SearchServerClass`: Controller, Accepted, Age. The methods that the ocf status flush needs (`GetStatusConditions`, `GetKind`, `SetObservedGeneration`) as on `DatabaseServer` and `DatabaseServerClass`. The condition `Accepted` and its reasons are the existing constants. New reason constant `ReasonEngineNotServed = "EngineNotServed"` next to the other neutral reasons.
Tests in the `api` module: scheme registration of the three kinds (`api/v1/groupversion_info_test.go` now expects the core group to know `SearchServer` and `SearchServerClass`, and still not the two old kinds), deep-copy round trips as the neighbors have. `internal/manager/manager_test.go` expects the three GVKs. Commit `feat(api): add SearchServer, SearchServerClass, and ECKSettings (#1312)`.

**Task 3: The release and the environment.**
`CamundaReleaseSpec.SearchServer *ReleaseSearchServerSpec` with `Versions []ReleaseSearchServerVersion` (`listType=map`, `listMapKey=engine`, MaxItems=8), each `{Engine SearchEngine (required), Version string (required, the version pattern)}`. `spec.elasticsearch` stays until S6. Print column `Search` (priority 1) with the JSONPath of the first entry's version. `EnvironmentSpec.SearchServerClasses []string` with the markers of `DatabaseServerClasses`. One helper in the `api` module next to the release type: `func (r *CamundaRelease) SearchServerVersion(engine SearchEngine) string` (empty when there is no entry), with a table test. Docs: `docs/crds/camundarelease.md` and `docs/crds/environment.md` get the new fields (load `writing-operator-docs`). Regenerate. Commit `feat(api): add the search server versions of a release and the search classes of an environment (#1312)`.

**Task 4: The version floor is a field of the engine.**
`searchengine.Engine` gets the floor that `camundaversion.LowestElasticsearchFloor()` and `floorFacts`/`belowFloor` answer today, set in `For` (note of the part 1 review). The callers (`internal/controller/camundacluster/storagefloor.go`, `pkg/components/elasticsearchcluster/presetmerge.go`) read it from the engine. No message changes. Unit test in `pkg/searchengine`. Commit `refactor(searchengine): carry the version floor on the engine (#1312)`.

**Task 5: The claim key says the storage kind.**
`pkg/clusterstorage/storage.go`: `searchClaimPrefix = "search"`. `ClaimKey` gives `search|<endpoint>` and `Contract` gives `search|<ns>/<name>`. Update each test and golden that asserts the literal (list in the inventory, section "Claim key"), `docs/crds/logicalrestoreelasticsearch.md`, `docs/crds/camundacluster.md`, and run `make fleet-scenarios`. `TestSearchClaimKeyPrefixIsNotTheCamundaType` keeps its intent. Commit `refactor(clusterstorage): key a search claim by the storage kind (#1312)`.

**Task 6: Every gate.** As Task 5 of 2a, with the fleet gates because generated fleet files change.

Wrap-up of S1: whole-branch review, one fix wave, sub-PR `feat(api): add the neutral search server kinds` with `Towards #1312`, review loop, merge into the feature branch.

### S2 to S6

Each gets its task list in this file when it starts, from the merged feature branch, as S1 above. What each list must carry is in the table, the contracts, the conventions, the review focus, and the inventory. Notes that must not get lost:

- S2: `eck.Controller = serverclass.Controller{...}` with `Classes` on `SearchServerClass` and `Servers` on `SearchServer`. The class controller's `Reconcile` is the kind-specific skeleton of `cloudnativepgclass.Reconcile`. Add `serverclass` helper for the settings-not-found failure and use it from both sides. The component code moves by copy from `pkg/components/elasticsearchcluster` (the old package stays until S6), with `presetmerge.go` replaced by `resolve.go`. The watches on `ObjectStorageConfig` and bucket Secrets read `spec.backupStorage.objectStorageRef` of the server. The storage class guard goes if the CEL rule of `ServerStorage` already fixes the class. `ignoredFields`: `size.instanceClass`, `storage.encryption.keyRef`. The component client stays `credentials.NewApplyClient(eckelasticsearch.NewApplyClient(...))`. `withouteck` suite moves. The guard allow list gains the new packages.
- S3: template `internal/controller/plugins/builtin/postgresql`. `adapter.KindSearchServer`, `BackingSuffixSearchServer = "-search"`. `KeepLiveClass`, `KeepLiveStorageClass`, `KeepLiveServerStorageSize`, `CheckServerSize` are reused. The fleet policy mirror under `fleet-manager/src/lib/policy` changes here as far as the shared claim policy fixtures need.
- S4: no assertion of an e2e suite changes. `ELASTICSEARCH_VERSION` of the matrix and Renovate stay. `go vet -tags=e2e` is the local proof.
- S5: no hover interactions. Short doc texts. The class pages and the `ECKSettings` editor are part 4, not here.
- S6: `kubectl apply -k config/samples/` must still work. `make helm-generate` is not committed, but `hack/helmcrds` and `hack/helmschema` must run clean.

### The plugins repository (decided with the user 2026-12-13)

One PR in `konsole-is/camunda-operator-plugins` after part 3 (#1313) merges, not one after each part. It moves the `api` and `conformance` pins past parts 2b and 3 and follows in the tests: `test/e2e/fixtures_test.go` (preset → `SearchServerClass` and the shipped class, `spec.elasticsearch` → `spec.searchServer.versions`, option `elasticsearch` → `search-server`), `test/e2e/{aws,baremetal,eks}_test.go` (`presets.elasticsearchCluster` → `searchServerClasses`, `LogicalBackupElasticsearch` → `LogicalBackupSearch`), `internal/gatewayaccess/plugin_envtest_test.go` (target kind string). The AWS suites give the search engine a bucket and an identity: check the new ServiceAccount name and pod label of S2 there. No plugin code imports the old kinds (checked on plugins `main` at 2194d97). The cloud e2e suites run on demand by label only.

### Handoffs from S1 (2026-12-13)

- S3 (claims): `docs/crds/environment.md` describes `searchServerClasses` but its References table, mermaid graph, `NotAllowed` paragraph, and Related list do not name it yet. The change that makes the claim policy read the list adds them.
- S2 (eck): a `SearchServer` name is at most 36 characters, the limit of an ECK Elasticsearch name. Check every derived name against 36 + suffix.
- S2 (eck): a server whose namespace lacks a Secret or ConfigMap that `ECKSettings` names is not Ready. The API descriptions say so.

### S2: the ECK class and server

Branch `feat/neutral-search-server--eck` off the feature branch after S1 merged. Worktree `.claude/worktrees/neutral-search-server--eck`. Run the tasks in order with `superpowers:subagent-driven-development`. S2 adds the ECK class controller and the ECK server controller on the new API, next to the old `ElasticsearchCluster` controller. It changes no consumer: `CamundaCluster`, claims, backups, restore, the fleet manager pages, the docs pages of the kinds, and e2e stay as they are. Two tasks edit the old packages, and only to move shared code: Task 3 (snapshot storage and the Camunda role) and Task 1 (CloudNativePG onto the shared settings read). The PR body says that `PROJECT` got two hand edits (`controller: true` on `SearchServer` and `SearchServerClass`), as #1250 did for `DatabaseServerClass`.

Before each task: load `how-we-write-go`, `ocf:structuring-operators`, and `ocf:building-components` (and `ocf:testing-operators` for goldens). Run each heavy command through `feature-dev-workflow:bounding-heavy-commands`, under `env -u GOROOT`. Run `make setup-envtest` once per worktree.

**Task 1: One read of the class settings and one size conversion for both class controllers**

Files:
- Modify: `pkg/serverclass/controller.go`, `pkg/serversize/serversize.go`, `pkg/components/cloudnativepg/settings.go`, `pkg/components/cloudnativepg/resolve.go`
- Test: `pkg/serverclass/controller_test.go`, `pkg/serversize/serversize_test.go`

Produces:

```go
// ReadSettings reads the settings object of class c into settings. It
// returns false for a class with no parametersRef. A ref of another group or
// kind than k.Settings, and a settings object that does not exist, return a
// *conditions.PreCheckFailure with reason v1.ReasonInvalidParameters. Any
// other error is a failed read.
func (k Controller) ReadSettings(ctx context.Context, r client.Reader, c Class, settings client.Object) (bool, error)

// Requirements maps size.resources to the resources of a container. It
// keeps only cpu and memory, and leaves out a list that sets neither.
func Requirements(size *v1.ServerResources) *corev1.ResourceRequirements
```

Behavior that the tests pin:
- The not-found message is `<k.Settings.Kind> "<name>" not found`, the CloudNativePG text of today. The wrong-kind message is the message of `SettingsName` today.
- `cloudnativepg.ResolveSettings` calls `Controller.ReadSettings` and keeps only its base backup schedule check. `cloudnativepg.Resolve` calls `serversize.Requirements` and deletes `resourceRequirements` and `resourceList`.
- New tests: `TestReadSettingsOfAClassWithoutARef`, `TestReadSettingsRefusesAnotherKind`, `TestReadSettingsOfMissingSettings`, `TestReadSettingsReturnsAFailedRead`, `TestRequirementsKeepsCPUAndMemory`, `TestRequirementsLeavesOutAnEmptyList`.

Commit: `refactor(serverclass): read the settings of a class and the size of a server in one place (#1312)`

Gates: the tests of `./pkg/serverclass/`, `./pkg/serversize/`, `./pkg/components/cloudnativepg/`, `./internal/controller/cloudnativepgclass/...`, `./internal/controller/cloudnativepgserver/...` pass with no test expectation changed, and no golden changes. `make lint` gives 0 issues.

**Task 2: The condition vocabulary of the search kinds**

Files:
- Create: `api/v1/serverclass_conditions.go`. Move `ConditionAccepted`, `ReasonAccepted`, `ReasonInvalidParameters`, and `ReasonInvalidSizes` out of `databaseserverclass_types.go` into this file, with their GoDoc made neutral ("a class").
- Modify: `api/v1/searchserver_types.go`, `hack/tsconditions/main.go` (package comment included)
- Test: `api/v1/conditiontypes_test.go`, `hack/tsconditions/main_test.go`
- Generated: `fleet-manager/src/generated/conditions.ts`, `docs/crds/api-reference.md` if it changes

Produces, in `api/v1/searchserver_types.go`:

```go
// ReasonECKNotInstalled is the Ready reason of a SearchServer of the class
// eck on an operator that started without the ECK CRDs.
const ReasonECKNotInstalled = "ECKNotInstalled"

// The component conditions of a SearchServer of the class eck.
const (
	ConditionCredentialsReady        = "CredentialsReady"
	ConditionElasticsearchReady      = "ElasticsearchReady"
	ConditionStorageContractReady    = "StorageContractReady"
	ConditionKeystoreReady           = "KeystoreReady"
	ConditionSnapshotRepositoryReady = "SnapshotRepositoryReady"
	ConditionMetricsReady            = "MetricsReady"
)
```

The const block in `serverclass_conditions.go` carries the marker `// +tsconditions:kinds=DatabaseServerClass,SearchServerClass`.

Behavior that the tests pin:
- `tsconditions` gives each `Condition*` constant of a const block with that marker to each named kind of the group, whatever the file declares. A file that holds only marked blocks and declares no kind passes. A marker that names a kind the group does not declare fails the run with `+tsconditions:kinds names <Kind>, which the group <group> does not declare`. Unmarked constants keep the rules of today.
- Tests: `TestAMarkedBlockBelongsToEachNamedKind`, `TestAMarkedBlockInAFileWithoutAKind`, `TestAMarkerThatNamesAnUnknownKindFails`.
- The generated sets are exact. `coreSearchServerConditionTypes` is `CredentialsReady, ElasticsearchReady, KeystoreReady, MetricsReady, MirroredSecretsReady, Ready, SnapshotRepositoryReady, StorageContractReady`. `coreSearchServerClassConditionTypes` is `Accepted, MirroredSecretsReady, Ready`. `coreDatabaseServerClassConditionTypes` and `providersElasticsearchClusterConditionTypes` do not change.
- `api/v1/conditiontypes_test.go` asserts the six stored strings and `ECKNotInstalled`. The constants in `api/providers/v1/elasticsearchcluster_types.go` stay until S6.

Commit: `feat(api): give the eck conditions and Accepted to the search kinds (#1312)`

Gates: `go -C api test ./...`, `go test ./hack/tsconditions/`, `make manifests generate`, `make api-docs`, and `make fleet-generate`, with `git status --porcelain` showing only the expected `conditions.ts` lines. Then `make fleet-lint` and `make lint`.

**Task 3: `pkg/components/eck` starts with the code that both ECK component packages share**

Files:
- Create: `pkg/components/eck/doc.go`, `pkg/components/eck/snapshotstorage.go`, `pkg/components/eck/credentials.go`
- Modify: `pkg/components/elasticsearchcluster/{snapshotstorage.go,components.go}`, `internal/controller/elasticsearchcluster/snapshotrepository.go` (the type name only), `pkg/searchengine/readers_test.go`, `internal/controller/conformance/imports_test.go`
- Test: `pkg/components/eck/snapshotstorage_test.go`. Each case of `pkg/components/elasticsearchcluster/snapshotstorage_test.go` that tests the resolution, the keystore entries, or the mutations moves here unchanged.

Produces:

```go
// SnapshotStorage is the resolved bucket of a search server.
type SnapshotStorage struct {
	Config      *v1.ObjectStorageConfig
	Credentials *objectstore.Credentials
}

func (s *SnapshotStorage) Mutations() []eckelasticsearch.Mutation
func (s *SnapshotStorage) KeystoreEntries() map[string][]byte
func (s *SnapshotStorage) IdentityAnnotations() map[string]string
func (s *SnapshotStorage) WorkloadIdentity() bool
func (s *SnapshotStorage) HasRepository() bool
func (s *SnapshotStorage) Keystore() bool

// The file-realm user and the role that Camunda holds.
const (
	Username     = "camunda"
	UserRole     = "camunda"
	UsernameKey  = "username"
	PasswordKey  = "password"
	RolesKey     = "roles"
	RolesFileKey = "roles.yml"
)
const CamundaRole = `...` // the text of camundaRole today, byte for byte
```

Behavior that the tests pin:
- The old package keeps `KeystoreComponent`, `KeystoreSecretName`, and every name function. It calls `eck.SnapshotStorage` and `eck.CamundaRole`. No golden under `pkg/components/elasticsearchcluster/testdata` changes.
- The allow list of `TestNoReaderNamesAnEngine` adds `pkg/components/eck/`, `internal/controller/eckserver/`, and `internal/controller/eckclass/`.
- New `TestOnlyTheECKPackagesImportItsTypes`, built like the CloudNativePG guard. The guarded imports are `github.com/elastic/cloud-on-k8s/`, `.../pkg/wrappers/eckelasticsearch`, `.../pkg/components/eck` (exact path), and `.../pkg/components/elasticsearchcluster`. The allowed packages are `pkg/components/eck`, `pkg/wrappers/eckelasticsearch`, `internal/controller/eckserver`, `internal/controller/eckclass`, `internal/manager`, `test/e2e`, and `test/utils`. A list marked "until S6" holds `pkg/components/elasticsearchcluster`, `internal/controller/elasticsearchcluster`, and `internal/controller/plugins/builtin/elasticsearch`. A list marked "until S3" holds `pkg/components/camundaclusterclaim`.

Commit: `refactor(eck): share the snapshot storage and the Camunda role of the ECK packages (#1312)`

Gates: the tests of `./pkg/components/eck/`, `./pkg/components/elasticsearchcluster/` (no `-update`), `./internal/controller/elasticsearchcluster/...`, `./pkg/searchengine/`, `./internal/controller/conformance/`. Then `make lint`.

**Task 4: Resolve a search server of the class eck**

Files:
- Create: `pkg/components/eck/{settings.go,resolve.go,ignored.go,names.go}`, `pkg/refindex/searchserverclass.go`
- Modify: `pkg/labels/labels.go` (constant, helper, package comment), `docs/architecture.md` (one row in the label table)
- Test: `pkg/components/eck/{settings_test.go,resolve_test.go,ignored_test.go,names_test.go,accept_test.go}`, `pkg/refindex/searchserverclass_test.go`, `pkg/labels/labels_test.go`

Produces:

```go
const (
	ControllerName  = "camunda.io/eck"
	ShippedClass    = "eck"
	ShippedSettings = "default"
	SettingsKind    = "ECKSettings"
)

// Controller serves SearchServerClasses whose spec.controller is
// ControllerName, with ECKSettings, and their SearchServers.
var Controller = serverclass.Controller{
	Name:     ControllerName,
	Settings: schema.GroupKind{Group: providersv1.GroupVersion.Group, Kind: SettingsKind},
	Classes:  serverclass.Classes{ /* SearchServerClass, SearchServerClassList, ClassOf */ },
	Servers:  serverclass.Servers{ /* SearchServer, SearchServerList, refindex.SearchServerClassField, refindex.SearchServerClass */ },
}

func ClassOf(class *v1.SearchServerClass) serverclass.Class
func ResolveSettings(ctx context.Context, r client.Reader, class serverclass.Class) (*providersv1.ECKSettingsSpec, error)
func AcceptClass(ctx context.Context, r client.Reader, class serverclass.Class) (*providersv1.ECKSettingsSpec, error)
func CheckEngine(spec v1.SearchServerSpec) *conditions.PreCheckFailure
func Resolve(server *v1.SearchServer, settings *providersv1.ECKSettingsSpec, release *v1.CamundaRelease) (Resolved, error)
func IgnoredFields(spec v1.SearchServerSpec) []string

func ElasticsearchName(server *v1.SearchServer) string  // <name>
func ServiceAccountName(server *v1.SearchServer) string // identity.serviceAccountName, else <name>-es
func UserSecretName(server *v1.SearchServer) string     // <name>-es-user
func RolesSecretName(server *v1.SearchServer) string    // <name>-es-roles
func KeystoreSecretName(server *v1.SearchServer) string // <name>-es-snapshot-keystore
func CACertSecretName(server *v1.SearchServer) string   // <name>-es-http-certs-public
func HTTPEndpoint(server *v1.SearchServer) string       // https://<name>-es-http.<namespace>.svc:9200

type Resolved struct {
	Version                   string
	Engine                    v1.SearchEngine
	SearchConfig              string
	Instances                 int32
	Resources                 *corev1.ResourceRequirements
	StorageSize               resource.Quantity
	StorageClassName          *string
	ServiceAccountName        string
	ServiceAccountAnnotations map[string]string
	Scheduling                *v1.SchedulingSpec
	PodLabels, PodAnnotations map[string]string
	Monitoring                *providersv1.MonitoringSpec
	ExtraEnv                  []corev1.EnvVar
	ExtraEnvFrom              []corev1.EnvFromSource
	SecureSettings            []providersv1.SecureSettingsSource
	RetentionPolicy           *v1.PersistentVolumeClaimRetentionPolicy
	BackupStorageRef          string
	Suspend                   bool
}
```

In `pkg/refindex`: `const SearchServerClassField = "searchserver.spec.class"` and `func SearchServerClass(o client.Object) string`. In `pkg/labels`: `SearchServerKey = "camunda.io/search-server"` and `func SearchServer(name string) Owner`.

Behavior that the tests pin (the reasons are constants of `api/v1`):
- `CheckEngine` gives `EngineNotServed` with `the class <class> serves the engine elasticsearch, and the server asks for <engine>` for a hand-built spec with `Engine: "opensearch"`.
- `Resolve` gives `SizeFormMissing` with `the class <class> reads size.resources, and the server sets none`. It gives `StorageSizeMissing` with `the class <class> needs spec.storage.size for the data volume of each instance, and the server sets none`.
- Version: `spec.version` wins over `release.SearchServerVersion(spec.Engine)`. With neither, the reason is `InvalidReference`. With a release the message is `CamundaRelease "<ref>" has no version for the engine <engine>, and the server sets none`. Without a release it is `the server sets no version for the engine <engine> and names no releaseRef`.
- Floor: through `searchengine.For(spec.Engine)`, `AllowsLowestVersion`, and `LowestFloorText`. The reason is `UnsupportedVersion` with `Camunda needs <LowestFloorText>: the server version is <v>`. A table test refuses 8.18.3, 9.0.4, and 9.1.2 from the spec and from the release, and accepts 8.19.0, 9.2.0, and 9.4.1.
- Defaults: `Instances` is 1 without `spec.instances`. `StorageClassName` is `storage.className`, else `settings.storageClassName`, else nil. `Resources` comes from `serversize.Requirements`. A nil settings is empty. The result shares no memory with settings or release.
- `IgnoredFields` gives `size.instanceClass` and `storage.encryption` when set, and nothing else.
- `TestDerivedNamesFitAThirtySixCharacterServer` checks that each derived name is at most 63 characters for a 36-character name.
- `ResolveSettings` and `AcceptClass` go through `Controller.ReadSettings` and `CheckSizes`, with the messages of Task 1.

Commit: `feat(eck): resolve a search server of the class eck (#1312)`

Gates: the tests of `./pkg/components/eck/`, `./pkg/refindex/`, `./pkg/labels/`. Then `make lint`, `mkdocs build --strict`, and `make docs-sentences`.

**Task 5: Render the ECK resources of a search server**

Files:
- Create: `pkg/components/eck/components.go` (elasticsearch, storage contract, `RequestedStorage`, mutations), `pkg/components/eck/metrics.go`. `credentials.go` gains `CredentialsComponent` and `snapshotstorage.go` gains `KeystoreComponent`.
- Test: `pkg/components/eck/{components_test.go,grace_test.go,labels_test.go,serviceaccounthash_test.go,metrics_test.go}`, goldens under `pkg/components/eck/testdata/golden/{minimal,minimal-es8,realistic,snapshot-credentials,snapshot-workload-identity,snapshot-gcs-credentials,snapshot-azure-credentials,snapshot-azure-workload-identity,suspended}`. Each holds `credentials.yaml`, `elasticsearch.yaml`, `keystore.yaml`, and `storage-contract.yaml`. `realistic` also holds `metrics.yaml`.

Produces:

```go
func CredentialsComponent(server *v1.SearchServer, password credentials.Password) (*component.Component, error)
func KeystoreComponent(server *v1.SearchServer, storage *SnapshotStorage) (*component.Component, error)
func ElasticsearchComponent(server *v1.SearchServer, values Resolved, requested RequestedStorage, storage *SnapshotStorage, gracePeriod time.Duration) (*component.Component, error)
func StorageContractComponent(server *v1.SearchServer, values Resolved, storage *SnapshotStorage, registered string) (*component.Component, error)
func MetricsComponent(server *v1.SearchServer, values Resolved, serviceMonitorSupported bool, gracePeriod time.Duration) (*component.Component, error)
func MonitoringEnabled(values Resolved) bool
```

The constants `ECKClusterNameLabel`, `DataVolumeClaimName`, `RequestedStorageSizeAnnotation`, `RequestedStorageClassAnnotation`, `CACertKey`, and `DefaultExporterImage` are copied with the values of today. The condition types are those of Task 2.

Behavior that the tests pin:
- The ServiceAccount is always rendered and always set on the pods. It carries `component.BlockOnForeignController()` and `component.DeleteOnlyIfOwned()`. Its annotations are the bucket identity, with `identity.serviceAccountAnnotations` written over them.
- `camunda.io/service-account-hash` set in `podAnnotations` does not reach the pods.
- Pods and data claims carry `camunda.io/search-server=<name>` and `camunda.io/component=elasticsearch`. The exporter carries `camunda.io/component=elasticsearch-exporter`.
- The SearchConfig carries `Engine: values.Engine` (no branch), `HTTPEndpoint`, the user Secret, the CA Secret, `NodeCount = Instances`, and the repository name only once registered.
- Metrics follow `serviceMonitor.enabled`. `whenDeleted: Retain` renders the retaining volume policy.
- The golden review is part of the gate. `diff -r` of each old golden directory against its new twin shows only the label key, the owner kind, the always-present ServiceAccount and `serviceAccountName`, and cpu/memory-only resources. The PR body lists these.

Commit: `feat(eck): render the ECK resources of a search server (#1312)`

Gates: `go test ./pkg/components/eck/` (goldens written once with `-update`, then without). Then `make lint`.

**Task 6: The ECK class controller**

Files:
- Create: `internal/controller/eckclass/{controller.go,watches.go,shipped.go}`
- Test: `internal/controller/eckclass/{suite_test.go,fixtures_test.go,controller_test.go,finalizer_test.go,shipped_test.go,schema_test.go}`
- Modify: `internal/reconcilers/reconcilers.go` (registration `{"SearchServerClass", ...}`, `mgr.Add(eckclass.NewShipped(c))` with the error `setting up the shipped search server class: %w`, and the Setup GoDoc), `config/crd/kustomization.yaml` (`bases/core.camunda.io_searchserverclasses.yaml`, `bases/providers.camunda.io_ecksettings.yaml`), `config/rbac/kustomization.yaml` (`searchserverclass_{admin,editor,viewer}_role.yaml`, `providers_ecksettings_{admin,editor,viewer}_role.yaml`), `config/samples/kustomization.yaml` (`core_v1_searchserverclass.yaml`, `providers_v1_ecksettings.yaml`), `PROJECT` (`controller: true` on `SearchServerClass`, by hand)
- Generated: `config/rbac/role.yaml`, `fleet-manager/e2e/scenarios/*/objects.yaml` (the shipped `eck` and `default` appear)

Produces:

```go
const controllerName = "eckclass"

type Reconciler struct {
	client.Client
	APIReader client.Reader
	Scheme    *runtime.Scheme
	Metrics   component.MetricsRecorder
}

func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error)
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error
func NewShipped(c client.Client) *serverclass.Shipped // name "eckclass-shipped"
```

The RBAC markers mirror `cloudnativepgclass`, on searchserverclasses (get, list, watch, update, patch), searchserverclasses/status, searchserverclasses/finalizers, searchservers (get, list, watch), and ecksettings (get, list, watch). `shipped.go` adds get and create on searchserverclasses and ecksettings.

Behavior that the tests pin:
- `Reconcile` is the skeleton of `cloudnativepgclass.Reconcile` with `eck.ClassOf`, `eck.AcceptClass`, `eck.Controller.Accepted`, `Finalize`, and `ownerstatus.Flush`. The watches are `For(SearchServerClass, ServedClasses())`, `Watches(ECKSettings, EnqueueClassesOfSettings)`, and `Watches(SearchServer, EnqueueClass())`.
- Specs: "accepts a class whose settings exist", "accepts a class without parametersRef", "does not accept a class whose settings are missing, and accepts it once they exist" (reason `InvalidParameters`, message `ECKSettings "<name>" not found`), "does not accept a class whose parametersRef names another kind", "does not accept a class with an offer that requests a negative amount" (`InvalidSizes`), "records the new generation after a spec change", "leaves a class of another controller without status and without an event", the four finalizer specs of `cloudnativepgclass`, and the four shipped specs (creates `eck` and `default`, keeps an edit of a person, keeps a deleted object deleted until the next start, needs leader election).
- The schema specs of `SearchServerClass` and `ECKSettings` are listed in the coverage check.

Commit: `feat(eckclass): accept the search server classes of the ECK controller (#1312)`

Gates: `go test ./internal/controller/eckclass/... ./internal/reconcilers/... ./internal/controller/conformance/...`, `make manifests generate` clean apart from `role.yaml`, `make fleet-scenarios` (commit its output), and `make lint`.

**Task 7: The ECK server controller: prechecks, components, watches**

Files:
- Create: `internal/controller/eckserver/{controller.go,precheck.go,watches.go}`
- Test: `internal/controller/eckserver/{suite_test.go,fixtures_test.go,class_test.go,precheck_test.go,controller_test.go,version_test.go,serviceaccount_test.go,userobjects_test.go,grace_test.go,schema_test.go}`, `internal/controller/eckserver/withouteck/suite_test.go`, `internal/controller/camundacluster/schema_test.go` (one entry)
- Modify: `internal/reconcilers/reconcilers.go` (`{"SearchServer", ...}`), `config/crd/kustomization.yaml` (`bases/core.camunda.io_searchservers.yaml`), `config/rbac/kustomization.yaml` (`searchserver_{admin,editor,viewer}_role.yaml`), `config/samples/kustomization.yaml` (`core_v1_searchserver.yaml`), `PROJECT` (`controller: true` on `SearchServer`, by hand)

Produces:

```go
const controllerName = "eckserver"
const searchServerReleaseRefField = "searchserver.spec.releaseRef"

type Reconciler struct {
	client.Client
	APIReader     client.Reader
	Scheme        *runtime.Scheme
	EventRecorder events.EventRecorder
	Metrics       component.MetricsRecorder
	EndpointFor   func(*v1.SearchServer) string
	RetryInterval time.Duration
	GracePeriods  grace.Periods
	// unexported: componentClient, restMapper, eckInstalled, registeredRepositories
}

type resolvedSpec struct {
	values  eck.Resolved
	storage *eck.SnapshotStorage // nil until Task 9
}

func (r *Reconciler) preCheck(ctx context.Context, server *v1.SearchServer, class serverclass.Class) (resolvedSpec, error)
```

The component client is `credentials.NewApplyClient(eckelasticsearch.NewApplyClient(client.New(...)))`. The RBAC markers are the rules of the old controller with searchservers (get, list, watch, update, patch), searchservers/status, searchservers/finalizers, searchserverclasses and ecksettings (get, list, watch), without the preset rule.

Behavior that the tests pin:
- Reconcile order:
  1. `eck.Controller.Served`. A server that the controller does not serve gets no write, no event, and no metrics series.
  2. `status.ignoredFields = eck.IgnoredFields(spec)`.
  3. `preCheck`.
  4. `status.version` after a successful resolve only.
  5. Build credentials, keystore, elasticsearch, storage contract, and metrics. Reconcile them. Ready is `conditions.Aggregate` over the first four.
  6. `ownerstatus.Flush` once, in a defer.
- `status.provider` stays nil.
- preCheck order and reasons:
  1. `ECKNotInstalled` with the message of today: `ECK Elasticsearch CRD not found when the operator started. Install ECK, then restart the operator`.
  2. `EngineNotServed` from `eck.CheckEngine`.
  3. `ClassNotAccepted`: `SearchServerClass "<class>" is not accepted: <message>`, from `eck.ResolveSettings`. A server never reads the size offers.
  4. `InvalidReference`: `CamundaRelease "<ref>" not found`.
  5. The failures of `eck.Resolve`.
  6. A suspended server stops the prechecks here.
- `precheck_test.go` (fake client): `TestPreCheckRefusesAnEngineTheClassDoesNotServe` gives `EngineNotServed` for a hand-built server with engine `opensearch`, also while its class lacks its settings.
- Watches: `For(SearchServer)`. `Owns(Elasticsearch)` only when ECK is served. `Owns` of Secret (metadata), SearchConfig, Deployment, and Service. `Watches(SearchServerClass, eck.Controller.EnqueueServers)`. `Watches(ECKSettings, eck.Controller.EnqueueServersOfSettings)`. `Watches(CamundaRelease)` by `searchServerReleaseRefField`.
- Envtest specs:
  - "leaves a server of another class alone"
  - "reports ClassNotAccepted while the settings of the class are missing, and keeps the ECK resource as it was"
  - "serves a server once its class exists"
  - "keeps serving the servers of a class that is being deleted"
  - "keeps serving a server whose class holds an invalid size offer"
  - "reports SizeFormMissing for a server with only size.instanceClass"
  - "reports StorageSizeMissing and builds nothing"
  - "lists the fields it ignores"
  - "runs the version of the release when the server sets none"
  - "runs its own version over the one the release names"
  - "names the release and the engine when neither gives a version"
  - "enforces the version floor on its own version and on the release version"
  - "reports InvalidReference for a dangling releaseRef, applies nothing, and leaves status.version empty"
  - "flows a release edit to its servers"
  - "publishes the ECK resource, the user Secret, and the SearchConfig"
  - "mirrors ECK health onto Ready"
  - "regenerates the password when the credentials Secret is deleted"
  - "runs the pods under <name>-es, or under identity.serviceAccountName"
  - "rolls the nodes when the account annotations change, and only then"
  - "writes no ECK resource under a ServiceAccount that another owner controls"
  - "deploys the exporter while serviceMonitor.enabled is true in the settings and removes it when false"
  - "carries a change of the settings to the pods at the next reconcile"
  - "renders the retaining volume policy when the settings say Retain"
  - "records the reconciled generation"
  - the grace spec
  - the user-object specs of the old suite that still apply
  - `withouteck`: "starts the manager and reports ECKNotInstalled on the server"

Commit: `feat(eckserver): run a search server of the class eck (#1312)`

Gates: `go test ./internal/controller/eckserver/... ./internal/reconcilers/... ./internal/controller/camundacluster/... ./internal/controller/conformance/...`, `make manifests generate`, `make fleet-scenarios`, and `make lint`.

**Task 8: The data volumes: size and class guards, volumes, suspension**

Files:
- Create: `internal/controller/eckserver/storage.go`
- Test: `internal/controller/eckserver/storage_test.go` (unit tests of `dataVolumes` copied from the old suite), plus specs in `controller_test.go`
- Modify: `internal/controller/eckserver/{controller.go,watches.go}` (PVC watch by `eck.ECKClusterNameLabel`)

Produces:

```go
const (
	eventReasonStorageShrinkIgnored      = "StorageShrinkIgnored"
	eventReasonStorageClassChangeIgnored = "StorageClassChangeIgnored"
)

type dataVolumes struct { /* volumes, applied, requested, requestedClass, foreign */ }

func (r *Reconciler) dataVolumes(ctx context.Context, server *v1.SearchServer) (dataVolumes, error)
func (r *Reconciler) keepAppliedStorageSize(server *v1.SearchServer, values *eck.Resolved, volumes dataVolumes) *resource.Quantity
func (r *Reconciler) keepAppliedStorageClass(server *v1.SearchServer, values *eck.Resolved, volumes dataVolumes) *string
```

Behavior that the tests pin:
- The class guard stays, because `ECKSettings.storageClassName` can change after the ECK resource exists. The CEL rule fixes only `storage.className`.
- The event messages name the new fields. The shrink message is `storage.size <q> is below the size <q> of the existing data volume. The volume keeps <q>, because an Elasticsearch data volume cannot become smaller`. The class message is `The StorageClass <c> is not applied. The data volume claim of the Elasticsearch resource keeps the StorageClass <c>, because ECK cannot change it`.
- `status.volumes` lists the bound data claims sorted by name.
- Specs:
  - "keeps a data volume that grew beyond storage.size and records StorageShrinkIgnored" (claim capacity set by the test)
  - "keeps the class of the data claim when the settings change it and records StorageClassChangeIgnored"
  - "gives a suspended server the new StorageClass on resume"
  - "suspends by deleting the ECK resource with retained volumes, and recreates it on resume"
  - "records a shrink during a suspension that is cancelled before the delete"
  - "reports every bound data volume with its capacity in status.volumes, sorted by name"

Commit: `feat(eckserver): keep the data volumes of a search server (#1312)`

Gates: `go test ./internal/controller/eckserver/...`, then `make lint`.

**Task 9: Backup storage and the snapshot repository, a duty of the class**

Files:
- Create: `internal/controller/eckserver/snapshotrepository.go`
- Test: `internal/controller/eckserver/{snapshotrepository_test.go,readywithrepository_test.go}`, plus specs in `controller_test.go`
- Modify: `internal/controller/eckserver/{precheck.go,controller.go,watches.go}`

Produces:

```go
func (r *Reconciler) resolveSnapshotStorage(ctx context.Context, namespace string, values eck.Resolved) (*eck.SnapshotStorage, error)
func (r *Reconciler) registerSnapshotRepository(ctx context.Context, server *v1.SearchServer, storage *eck.SnapshotStorage) metav1.Condition
func (r *Reconciler) forgetSnapshotRepository(server *v1.SearchServer)
func readyWithRepository(server *v1.SearchServer, repository metav1.Condition, core []*component.Component) metav1.Condition
func (r *Reconciler) enqueueForSnapshotStorage() handler.EventHandler
func (r *Reconciler) enqueueForSecret() handler.EventHandler // bucket Secrets here, settings Secrets in Task 10
```

Behavior that the tests pin. These are the messages and rules of the old controller, with `values.BackupStorageRef` in place of `snapshotStorageRef`:
- `InvalidReference`: `ObjectStorageConfig <ns>/<name> not found`, and the error of `snapshotrepository.Resolve`.
- `MissingSecret`: the message of `secretref.Get`.
- The repository name is `snapshotrepository.RepositoryName(server)`. The condition is `SnapshotRepositoryReady`, with `Healthy` and `snapshot repository "<name>" is registered`, or with `ConnectionFailed`.
- `status.snapshotRepository` records the name once a registration converges. The SearchConfig publishes it only then. A failed precheck removes the condition and forgets the fingerprint.
- A suspended server registers nothing and keeps the condition.
- The bucket and bucket-Secret watches match `spec.backupStorage.objectStorageRef` in the namespace of the event.
- Specs: the 13 repository and keystore specs of the old suite, from "publishes the repository name once registration converges, not before" to "drops the repository condition when the bucket contract is deleted". The preset variant goes.

Commit: `feat(eckserver): register the snapshot repository of a search server (#1312)`

Gates: `go test ./internal/controller/eckserver/...`, then `make lint`.

**Task 10: The Secrets and ConfigMaps that the settings name**

Files:
- Create: `pkg/components/eck/references.go`, `internal/controller/eckserver/references.go`
- Test: `pkg/components/eck/references_test.go`, `internal/controller/eckserver/references_test.go` (envtest)
- Modify: `internal/controller/eckserver/{precheck.go,watches.go}`, plus the RBAC marker for configmaps (get, list, watch)

Produces:

```go
// Reference is a Secret or a ConfigMap in the namespace of each server that
// the settings need, with the keys that must be in it.
type Reference struct {
	Kind string // "Secret" or "ConfigMap"
	Name string
	Keys []string
}

// RequiredReferences returns the references of settings that a pod cannot
// start without: each secureSettings Secret with its entry keys, and each
// extraEnv and extraEnvFrom source that is not optional.
func RequiredReferences(settings *providersv1.ECKSettingsSpec) []Reference

func (r *Reconciler) checkReferences(ctx context.Context, server *v1.SearchServer, settingsName string, refs []eck.Reference) error
func (r *Reconciler) enqueueForConfigMap() handler.EventHandler
```

Behavior that the tests pin:
- A missing Secret or key gives `MissingSecret` with `ECKSettings "<settings>": <secretref message>`. A missing ConfigMap gives `InvalidReference` with `ECKSettings "<settings>": ConfigMap <ns>/<name> not found`. A missing key gives `ECKSettings "<settings>": ConfigMap <ns>/<name> has no key "<key>"`.
- The reads go live through `APIReader`. A suspended server skips the check.
- A ref with `optional: true` is not checked and not watched.
- Specs:
  - "is not Ready while a keystore Secret of the settings is missing in its namespace, and only that server"
  - "turns Ready once the Secret appears, without a timer" (`RetryInterval` of one hour)
  - "starts with an optional extraEnvFrom Secret that is missing"
  - "is not Ready while a ConfigMap of extraEnv is missing"
  - "stays Suspended when a settings Secret disappears during suspension"

Commit: `feat(eckserver): check the Secrets and ConfigMaps that the settings of a class name (#1312)`

Gates: the tests of `./pkg/components/eck/` and `./internal/controller/eckserver/...`, `make manifests generate`, then `make lint`.

**Task 11: Docs and every gate**

Files:
- Modify: `docs/crds/camundarelease.md` near line 78. The Elasticsearch bullet names `SearchServer` as well: "An `ElasticsearchCluster` or a `SearchServer` on an earlier version reports `Ready: False` with reason `UnsupportedVersion`." Load `writing-operator-docs`.

Steps:
- Read `eckclass`, `eckserver`, and `pkg/components/eck` once more against `pkg/serverclass`. List in the report what is shared, what is copied from the old packages, and why.
- Run every gate of `CLAUDE.md`, the fleet gates included, because generated fleet files changed. Each generator leaves `git status --porcelain` empty. Run `hack/helmcrds` and `hack/helmschema` (through `make helm-generate`, not committed). Check that `kubectl apply -k config/samples/ --dry-run=server` against an envtest or kind cluster accepts the samples.

Commit: `docs(camundarelease): name the search server among the version refusals (#1312)`, plus `chore(eckserver): regenerate after the ECK controllers (#1312)` if a gate changed a file.

Wrap-up of S2: whole-branch review, one fix wave, sub-PR `feat(eck): serve SearchServer and SearchServerClass with the ECK controller` with `Towards #1312`. The PR body names the two `PROJECT` hand edits, the golden diff summary, and the copied code. Then the review loop and the merge into the feature branch.

---

### Decisions

1. **Derived names.** The ECK `Elasticsearch` resource is named `<server name>`. Every derived name of today stays:

   | Name | Value |
   | --- | --- |
   | ServiceAccount | `<name>-es` (or `identity.serviceAccountName`) |
   | User Secret | `<name>-es-user` |
   | Roles Secret | `<name>-es-roles` |
   | Keystore Secret | `<name>-es-snapshot-keystore` |
   | Exporter | `<name>-es-exporter` |
   | Metrics Service and ServiceMonitor | `<name>-es-metrics` |
   | ECK names | `<name>-es-http`, `<name>-es-http-certs-public`, `<name>-es-elastic-user` |
   | Published endpoint | `https://<name>-es-http.<ns>.svc:9200` |

   ECK derives its Service and Secret names from the resource name, so a suffix breaks the 36-character limit and changes the names that S4's e2e suites read. With the old names, S4 changes manifests only.

   An `ElasticsearchCluster` and a `SearchServer` of one name in one namespace collide on the ECK resource. The second apply is refused, because an object holds one controller reference, and `DeleteOnlyIfOwned` stops every delete. The loser reports `ElasticsearchReady` False. This does not matter: nobody runs the branch, S4 moves every manifest at once, and S6 removes the old kind. No guard code. Each envtest suite starts one controller in its own control plane, and the specs of the new suites use names that the old suite does not use.

2. **Shared and copied code, and the package layout.**

   Shared, one copy for both callers:
   - `SnapshotStorage` with its resolution, keystore entries, identity, and mutations, plus the Camunda role and the user keys. They move to `pkg/components/eck` in Task 3, and the old package calls them.
   - `serverclass.Controller.ReadSettings` and `serversize.Requirements`, for CloudNativePG and ECK (Task 1).

   Copied and adapted:
   - The component builders and the exporter. Each one reads the kind for its labels and names, and a parameter added only for the old package outlives S6.
   - The controller code: storage guards, registration, and watches. The messages name the new fields, and moving it means rewriting the old controller and its 1971-line suite for a package that S6 deletes.

   The PR body lists the copies.

   Layout of `pkg/components/eck`:
   - `doc.go`: package doc.
   - `settings.go`: the names of the class, `Controller`, `ClassOf`, `AcceptClass`, `ResolveSettings`, `CheckEngine`.
   - `resolve.go`: `Resolved` and `Resolve` (version, floor, size form, storage, defaults).
   - `ignored.go`: `IgnoredFields`.
   - `names.go`: each derived name, the owner and discovery labels.
   - `credentials.go`: the role and keys, `CredentialsComponent`.
   - `components.go`: `ElasticsearchComponent`, `StorageContractComponent`, `RequestedStorage`, the mutations.
   - `metrics.go`: `MetricsComponent`, `MonitoringEnabled`.
   - `snapshotstorage.go`: `SnapshotStorage`, `KeystoreComponent`.
   - `references.go`: `Reference`, `RequiredReferences`.

3. **Condition constants.** The six eck conditions and `ReasonECKNotInstalled` are declared in `api/v1/searchserver_types.go`. `tsconditions` then gives them to `SearchServer` by its file rule. `ReasonCNPGNotInstalled` and the CloudNativePG conditions in `databaseserver_types.go` are the precedent. The old constants in `api/providers/v1` stay untouched until S6 deletes that file. `ConditionAccepted` and its reasons move to `api/v1/serverclass_conditions.go`, in a block marked `+tsconditions:kinds=DatabaseServerClass,SearchServerClass`, which the generator learns in Task 2.

4. **Settings references.** Spec "The ECK controller" and the call in "The kinds": a Secret that `ECKSettings` names resolves in the namespace of each server.
   - Required refs: each `secureSettings` Secret with its entry keys, and each `extraEnv` and `extraEnvFrom` source without `optional: true`. They are checked live. A missing Secret or key gives `MissingSecret`. A missing ConfigMap or key gives `InvalidReference`.
   - An `optional: true` ref is neither checked nor watched, because Kubernetes starts the pod without it.
   - A suspended server skips the check, as the old controller skipped the bucket.
   - Watches: metadata-only watches on Secrets and ConfigMaps. Each event enqueues the servers in its namespace whose class points to settings that name the object. The Secret handler also maps bucket Secrets.

5. **Instances, ignored fields, provider.**
   - `instances` defaults to 1 in `Resolve`. The schema has no default.
   - `ignoredFields` holds `size.instanceClass` and `storage.encryption` when they are set. The spec writes `storage.encryption.keyRef`, but CloudNativePG lists `storage.encryption`, and the S1 inputs promise that text. The block has only `keyRef`, so one name covers both.
   - `status.provider` stays nil. The controller keeps no state beyond the neutral fields, and the registration fingerprint stays in memory by design.

6. **Prechecks and components.** As in `cloudnativepgserver`, `Reconcile` only orders the steps: served check, ignored fields, `preCheck`, storage guards, build, reconcile, registration, Ready, volumes, requeue. `precheck.go` returns `*conditions.PreCheckFailure` for every Ready reason, and `Resolve` holds the pure rules. The files are `controller.go`, `precheck.go`, `references.go`, `storage.go`, `snapshotrepository.go`, and `watches.go`. There is one component per condition: credentials, keystore, elasticsearch, storage-contract, and metrics. Metrics stays out of Ready. The snapshot repository is a controller condition that can turn a True Ready False, as today.

7. **Task order.** Shared code first, so each later task builds on code that is already reviewed: Task 1 (CloudNativePG refactor), Task 2 (API constants and generator), Task 3 (move from the old package, with old goldens unchanged as the proof). Then the pure package (Tasks 4 and 5), and then the controllers. Task 6 registers the class controller and the shipped objects in the same task as the package, because `internal/reconcilers/setup_test.go` expects each package to start a controller. Task 7 does the same for the server. Tasks 8 to 10 each add one duty behind its own specs. Task 11 runs the gates of the whole sub-PR.

### Coverage check

| Line of the S2 inputs | Task |
| --- | --- |
| SearchServer `metadata.name`: 37 refused, leading digit and dot refused, 36 accepted | 7 |
| `spec.class`: required, MinLength 1, pattern, "class is immutable" | 7 |
| `spec.engine`: required, `opensearch` refused, "engine is immutable" | 7 |
| `spec.version` pattern | 7 |
| `spec.size`: the three messages, limit below request for cpu and memory | 7 |
| `spec.instances` minimum 1 | 7 |
| `spec.storage`: size, className, encryption rules, add later, lengths, keyRef lengths | 7 |
| "storage cannot be removed once set", "identity.serviceAccountName is immutable" (add, change, remove) | 7 |
| backupStorage ref, identity name, searchConfig: required, pattern, lengths | 7 |
| status list keys (conditions, volumes, ignoredFields), provider is an object | 7 |
| SearchServerClass controller and parametersRef rules | 6 |
| SearchServerClass sizes rules, MaxItems 32, cluster scope | 6 |
| ECKSettings retention enum, MinLength of secretName, key, path, cluster scope | 6 |
| CamundaRelease versions entry without `version` key (unstructured) | 7 |
| Work 1: readers_test allow list | 3 |
| Work 2: CRDs, roles, samples join the kustomizations, sample names | 6 (class, settings), 7 (server) |
| Work 3: tsconditions marker, eck constants for SearchServer, generated sets checked | 2 |
| Work 4: `docs/crds/camundarelease.md` UnsupportedVersion bullet | 11 |
| Promise: only the class controller writes status, EngineNotServed | 4 (unit), 7 |
| Promise: version from the release entry, `spec.version` wins, message names release and engine | 4, 7 |
| Promise: refuses below 8.19, and 9.0 and 9.1, also from the release, `UnsupportedVersion` | 4, 7 |
| Promise: `instances` defaults to 1, `SizeFormMissing`, `StorageSizeMissing` | 4, 7 |
| Promise: `ignoredFields` lists `size.instanceClass`, `storage.encryption` | 4, 7 |
| Promise: backupStorage registers, publishes, sets status, copies keys to the keystore | 3, 9 |
| Promise: identity creates the ServiceAccount, runs the pods under it, annotation wins | 5, 7. The default name on the docs page is S4. |
| Promise: SearchConfig with endpoint and credentials, suspend keeps data, version empty until first resolve, volumes sorted | 5, 7, 8 |
| Promise: the eck conditions and the Ready reasons, ClassNotAccepted keeps the workloads | 2, 7 |
| Promise: class serves `camunda.io/eck`, other classes get no status, InvalidParameters, InvalidSizes with servers running | 6, 7 |
| Promise: shipped `eck` and `default` at start, never updated, finalizer while used | 6 |
| Promise: storageClassName order, StorageClassChangeIgnored, suspended server takes the new one on resume | 4, 8 |
| Promise: a settings change reaches the servers at the next reconcile | 7 |
| Promise: a missing Secret or ConfigMap makes that server not Ready, `optional: true` decided | 10 |
| Promise: hash annotation stripped, exporter follows `serviceMonitor.enabled`, retention on delete, suspension keeps volumes | 5, 7, 8 |
| Handoff S6: condition constants and the reason outlive the old kind | 2 (declared in `api/v1`). The types move in S6. |
| Plan handoff: derived names against 36 + suffix | 4 |
| Old → new: releaseRef and version | 4 |
| Old → new: replicas → instances | 4 |
| Old → new: resources → size.resources (cpu, memory) | 1, 4 |
| Old → new: storageSize → storage.size, storageClassName → storage.className or settings | 4, 8 |
| Old → new: serviceAccount → identity (create has no home) | 4, 5 |
| Old → new: extraEnv, extraEnvFrom, podLabels, podAnnotations, scheduling, secureSettings, monitoring, retention → ECKSettings | 4, 5, 10 |
| Old → new: snapshotStorageRef → backupStorage.objectStorageRef | 9 |
| Old → new: searchConfig, suspend | 5, 8 |
| Old → new: presetRef has no home | 4 (no field read) |

### Risks

1. Task 3 breaks the old controller. Guard: the old goldens and the old suites pass unchanged in Task 3.
2. The tsconditions marker gives a type to the wrong kind or drops Accepted from `DatabaseServerClass`. Guard: Task 2 asserts the exact generated sets.
3. A derived name exceeds a limit, or a 36-character name fails at ECK. Guard: the name schema test in Task 7 and the length test in Task 4.
4. A server waits on a settings Secret with no watch to wake it. Guard: Task 10 spec with a one-hour `RetryInterval`.
5. The shipped `eck` and `default` change every fleet scenario output, or a sample overwrites them. Guard: Task 6 sample names and `make fleet-scenarios`, and again in Task 11.
6. The server controller writes to a server of another class, or records a metric for it. Guard: Task 7 spec "leaves a server of another class alone".

### Open points

- **The SA name of a claim against the import ban.** The `eck-names` contract hands `eck.ServiceAccountName(server)` to S3. The 2b constraint forbids importing `pkg/components/eck` outside the ECK packages, and the Task 3 guard enforces that. Recommendation: S3 sets `spec.identity.serviceAccountName` on the server that a claim creates, so the claim knows the name without the ECK package. `eck.ServiceAccountName` stays exported for `eckserver` and its tests. If this is wrong, S3 either fails the guard or adds a lasting exception for `pkg/components/camundaclusterclaim`, against the anti-goal of the spec.

### Rulings on the S2 task list (2026-12-13)

- Ruling: the open point is decided as recommended. S3 sets `spec.identity.serviceAccountName` on the server that a claim creates, and no package outside the ECK packages imports `pkg/components/eck`. The `eck-names` contract changes to that. Cost if wrong: S3 adds an exception to the import guard.
- Ruling: the derived names of the old kind stay, with no collision guard between an `ElasticsearchCluster` and a `SearchServer` of one name. Cost if wrong: one confusing `ElasticsearchReady: False` on the feature branch only, because S6 removes the old kind before `main`.

---

### S3: claims consume the search server

Branch `feat/neutral-search-server--claims` off the feature branch at 5e5c396e4. Worktree `.claude/worktrees/neutral-search-server--claims`. Run the tasks in order with `superpowers:subagent-driven-development`. S3 runs next to S4. "Files S3 owns" draws the line. The global constraints of 2b (section "Global constraints of 2b") bind every task.

Before each task: load `how-we-write-go`, `feature-dev-workflow:testing-a-feature`, and `feature-dev-workflow:writing-code-comments`. Load `ocf:using-primitives` and `ocf:custom-resource-wrappers` for Task 1, `ocf:building-components` for Tasks 3 and 4, `ocf:structuring-operators` for Tasks 4 and 6, and `writing-operator-docs` for Task 6. Run each heavy command by the line of its gate in the rules file. Run `make setup-envtest` once per worktree.

#### Scope check

Walked against the table, the inventory, and the worktree at 5e5c396e4:

- Kept, against the table: the option `elasticsearch`, its handler, `adapter.KindElasticsearchCluster`, `Owns(ElasticsearchCluster)`, the choice list on `presets.elasticsearchCluster`, and the Environment reference check of that list stay until S6. Only the mode of `elasticsearch` changes, from `Default` to `Optional`. Two `Default` registrations in one section refuse each other (`pluginregistration/accepted.go` `defaultConflict`). Removing the option here breaks every hand-written fleet scenario that S5 owns. See Open decision 1.
- Added: `pkg/wrappers/searchserver`, the primitive of the backing object. No wrapper of `SearchServer` exists.
- Added: `adapter.LiveStorage` takes a `*v1.ServerStorage`, `adapter.KindSearchServer`, and `adapter.SearchServerItem`.
- Added: the RBAC markers and `Owns(&v1.SearchServer{})` of the built-in controller, so `config/rbac/role.yaml` changes here.
- Added: the claim name budget of the S2 inputs: a claim name over 29 characters is refused.
- Added: the fleet policy mirror (`fleet-manager/src/lib/policy/{allowed,builtins}.ts`), because `make fleet-test` runs the check-allowed fixtures. Also the regenerated page scenarios: every `objects.yaml` holds the built-in registrations.
- Added: `test/e2e/e2e_test.go` checks the registration `search-server` in place of `elasticsearch`.
- Done by S2: the allow list of `pkg/searchengine/readers_test.go` and the ECK import guard. S3 removes only the list `eckPackagesOfTheClaims` of `internal/controller/conformance/imports_test.go`.
- No change: `CamundaCluster`, `LogicalBackupElasticsearch`, `LogicalRestoreElasticsearch`, and `BackupSchedule` reach a server only through its `SearchConfig` and `pkg/clusterstorage`, so no code of theirs changes. The comments and API descriptions that name `ElasticsearchCluster` (`api/v1/searchconfig_types.go`, `api/v1/workload_types.go`, `pkg/components/camundacluster/{mutations,truststore}.go`, `internal/controller/camundacluster/backup.go`, `internal/controller/logicalrestoreelasticsearch/secondary.go`) stay true until S6, and S6 rewrites them. Part 3 (#1313) renames the backup kinds: nothing of it is here.
- Inventory fix: "`pluginstartup/handlers.go L43`" is `internal/controller/plugins/builtin/handlers.go`.
- Docs: S3 changes only `docs/crds/environment.md`. S4 writes the pages that describe the option, from "Facts of the option that S4 documents" below.

#### Decisions of S3

Registration (in `internal/pluginstartup`):

| Item | Value |
| --- | --- |
| Name, section, mode | `search-server`, `secondary-storage`, `Default`. `elasticsearch` becomes `Optional`. |
| Label, description | `New search server`, `Runs a search server of a search server class for the cluster.` |
| Claim-editable | `class`, `overrides` |
| Inputs, outputs | The `storageInputs` and `storageOutputs` of `database-server` |
| `class` | string, required, minLength 1, title `Class`, description `The name of the SearchServerClass of the server. The class cannot change once the server exists.` |
| `releaseRef` | string, required, minLength 1, title `Release`, description `The name of the CamundaRelease that gives the version of the search engine. The claim controller sets it to the release of the claim.` |
| `engine` | string, enum `[elasticsearch]` built from `v1.SearchEngineElasticsearch`, default `elasticsearch`, title `Engine`, description `The search engine of the server. It cannot change once the server exists.` |
| `size` | The size property of `database-server` with the description `The size of each node, as spec.size of a SearchServer. A class that runs pods reads resources, and a class of a managed service reads instanceClass.` |
| `instances` | integer, int32, minimum 1, title `Instances`, description `The number of search engine nodes.` |
| `storageSize` | string, title `Storage size`, description `The volume size of each node, for example 50Gi. A class that runs pods needs it. The size only grows, and it is not removed once the server has one.` |
| `overrides` | object, title `Overrides`, description `The values of the claim that replace the values of the registration.`, properties `size`, `instances`, `storageSize` |
| Refusals | The parameter schema check gives `InvalidParameters` with the message of the schema validator. A value that does not decode gives `spec.parameters.<key> does not decode: ...` (`adapter.DecodeFields`). A size that the server refuses gives the message of `adapter.CheckServerSize`. |

Handler (in `internal/controller/plugins/builtin/searchserver`):

| Item | Value |
| --- | --- |
| Backing object | `SearchServer <claim>-search` in the namespace of the request, labels `adapter.BackingLabels(request)` |
| `spec.class`, `spec.releaseRef` | The parameters. A live server keeps its class. |
| `spec.engine` | The parameter, else `v1.SearchEngineElasticsearch` |
| `spec.size`, `spec.instances` | The parameter, with the override over it when set |
| `spec.storage` | `size` from `storageSize`, `className` from the input `storageClassName`. Unset when both are absent. |
| `spec.backupStorage` | `{objectStorageRef: <input objectStorageConfig>}`, unset without the input |
| `spec.identity` | `serviceAccountName: <claim>-search-es` (`BackingSuffixSearchServer` + `SuffixSearchServerAccount`), `serviceAccountAnnotations` from the input `serviceAccountAnnotations` (`adapter.DecodeAnnotations`). Always set. |
| `spec.searchConfig` | `<claim>-search` |
| `spec.suspend` | Not set |
| Keep-live | Class: `adapter.KeepLiveClass`. Storage class: `adapter.KeepLiveStorageClass`. Storage size: `adapter.KeepLiveServerStorageSize`. Each one adds its summary item with the text of today, for example `class large is not used: the server keeps the class eck, which cannot change`. |
| Name budget | A claim name of more than 29 characters gives `InvalidParameters` with `the claim name "<name>" has <n> characters, and search-server allows at most 29, because the SearchServer "<name>-search" has a limit of 36 characters`. `Contracts` returns nil for it. |
| Output | `storage` = `{"search":"<claim>-search"}` (`clusterstorage.KindSearch`, `adapter.KindSearchConfig`) |
| Summary | First `adapter.SearchServerItem`: label `SearchServer`, value `<name>, waiting`, `<name>, updating`, `<name>, <DisplayName> <status.version>, Ready` (`<name>, Ready` without a version), `<name>, not Ready (<reason>)`, or `<name>, not Ready`. The display name comes from `searchengine.For(spec.engine)`. Then, with bound volumes, `{Label: "Disk", Value: "<largest capacity> per node", Severity: Info}`. Then the keep-live items. |
| Report | `Resources: [{Kind: SearchServer, Name: <claim>-search, OnOrphan: Kept}]`, `PodSelector: {camunda.io/search-server: <claim>-search}` (`labels.SearchServerKey`) |
| Cleanup | The server only: deleted with `Delete` when the request owns it, kept without the owner reference with `Orphan` |

Claim policy and accounts:

- `pkg/claimpolicy`: the choice list `searchServerClasses` (parameter `class`, kind `SearchServerClass`, field `spec.searchServerClasses`) for `search-server`. An empty or absent list allows no class. A class that the live request of the same section and registration carries stays allowed. Messages: `SearchServerClass "<class>" is not in spec.searchServerClasses of Environment "<env>"` when the claim sets the class, and `SearchServerClass "<class>" of spec.parameters.search-server.class is not in spec.searchServerClasses of Environment "<env>"` when the value comes from the snapshot. Without an Environment every class passes.
- `pkg/components/camundaclusterclaim.AdditionalServiceAccounts` adds `<claim>-search-es` for a `search-server` selection, between the Elasticsearch account and the PostgreSQL account. It builds the old account from suffixes, without `pkg/components/elasticsearchcluster`.

#### Facts of the option that S4 documents

S4 writes these and nothing else about the option: the registration row of the table above, `elasticsearch` is `Optional`, a new cluster claim without an Environment selects `search-server`, the backing `SearchServer <claim>-search` and its contract of the same name, the ServiceAccount `<claim>-search-es` (also in the claim's list of additional accounts), the inputs as in the handler table, the keep-live rule, the claim name limit of 29 with the refusal message, the summary items, and the two policy messages.

#### Files S3 owns

S3 creates or changes only these. S4 touches none of them.

- `pkg/wrappers/searchserver/**`
- `internal/pluginstartup/{names.go,schemas.go,registrations.go}` and their tests
- `internal/controller/plugins/builtin/**`: `searchserver/**`, `adapter/{handler.go,keeplive.go,outputs.go}`, `postgresql/postgresql.go`, `managementdatabase/managementdatabase.go` (the `LiveStorage` call only), `handlers.go`, `controller.go`, the new `searchserver_envtest_test.go`, `serversize_envtest_test.go`
- `pkg/claimpolicy/allowed.go`, `pkg/claimpolicy/allowed_test.go`, `test/fixtures/claimpolicy/check-allowed/*search-server*` (inputs by hand, results from `make claimpolicy-fixtures`)
- `internal/controller/fleet/environment/{references.go,controller.go}` and tests, `docs/crds/environment.md`
- `pkg/components/camundaclusterclaim/{input.go,names.go}` and tests, `internal/controller/fleet/camundaclusterclaim/controller.go`, `internal/controller/conformance/imports_test.go`
- `conformance/schema_test.go`
- `test/e2e/{builtinregistrations_test.go,clusterclaim_test.go,e2e_test.go}` and the shared file `test/e2e/searchserver_shared_test.go` (also created by S4, byte for byte, see below)
- Generated, committed by S3 only: `config/rbac/role.yaml` (`make manifests`), `fleet-manager/e2e/scenarios/*/*.yaml` except `scenario.yaml` and `observe.yaml` (`make fleet-scenarios`)
- `fleet-manager/src/lib/policy/{allowed.ts,builtins.ts,allowed.test.ts,builtins.test.ts}`. A hand-written fleet spec or `scenario.yaml` only where Task 9 allows it.

Generator rules:

- `make generate`, `make api-docs`, `make fleet-generate`, and `make merge-fixtures` must leave no diff in S3, because S3 changes no API type. If the check of the bubble-up item (Task 6) changes the description of `Environment.spec.searchServerClasses`, S3 commits the regenerated CRD, `docs/crds/api-reference.md`, and `fleet-manager/src/generated/fielddocs.ts` in that task.
- S3 commits `make fleet-scenarios`. S4 changes nothing that a reconciler reads, so its run of the same generator gives no diff.
- After the second of S3 and S4 merges, the orchestrator runs `make fleet-scenarios`, `mkdocs build --strict`, and the e2e vet line on the feature branch. A diff or a failure there is a defect of the boundary, fixed in a `chore` commit on the feature branch.

#### The shared e2e file

S3 and S4 each create `test/e2e/searchserver_shared_test.go` with exactly this content: the build tags and the license header of `test/e2e/clusterclaim_test.go`, then the code below. Git merges two identical additions without a conflict. If the two files differ at the second merge, the second PR takes the copy that is already on the feature branch.

```go
package e2e

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	providersv1 "github.com/konsole-is/camunda-operator/api/providers/v1"
	v1 "github.com/konsole-is/camunda-operator/api/v1"
)

// The kubectl resource names of the search server kinds.
const (
	searchServerResource      = "searchservers.core.camunda.io"
	searchServerClassResource = "searchserverclasses.core.camunda.io"
	eckSettingsResource       = "ecksettings.providers.camunda.io"
)

// eckClass returns a SearchServerClass of the ECK controller called name, and
// the ECKSettings of the same name that it reads. The settings pin the heap
// of each node with esHeapEnv.
func eckClass(name string) (*providersv1.ECKSettings, *v1.SearchServerClass) {
	settings := &providersv1.ECKSettings{
		TypeMeta:   metav1.TypeMeta{APIVersion: providersv1.GroupVersion.String(), Kind: "ECKSettings"},
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec:       providersv1.ECKSettingsSpec{ExtraEnv: esHeapEnv()},
	}
	class := &v1.SearchServerClass{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1.GroupVersion.String(), Kind: "SearchServerClass"},
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: v1.SearchServerClassSpec{
			Controller: "camunda.io/eck",
			ParametersRef: &v1.ClassParametersRef{
				Group: providersv1.GroupVersion.Group,
				Kind:  "ECKSettings",
				Name:  name,
			},
		},
	}

	return settings, class
}
```

S3 renames and deletes no package-level identifier of `test/e2e` that a file of S4 uses. It can delete `esPresetResource` and `builtinPreset`, which only its own files use, and it keeps `prepareRunNamespace`, which `classconformance_test.go` calls.

#### Task 1: The SearchServer primitive

Files:
- Create: `pkg/wrappers/searchserver/{builder.go,health.go,mutator.go,resource.go,suspension.go}`
- Test: `pkg/wrappers/searchserver/{builder_test.go,golden_test.go,health_test.go,lifecycle_test.go,suspension_test.go}`, goldens `testdata/searchserver.yaml`, `testdata/searchserver-suspended.yaml`

Produces: `searchserver.NewBuilder(obj *v1.SearchServer) *Builder`, `(*Builder).Build() (*Resource, error)`, `searchserver.ExtractInto[V any](b *Builder, cell *concepts.Data[V], fn func(v1.SearchServer) (V, error))`, and the `Default*` handlers, each with the signature of its twin in `pkg/wrappers/databaseserver`.

Steps:
- [ ] Write the tests as the twins of `pkg/wrappers/databaseserver`: `TestSearchServerGolden`, `TestSuspendedSearchServerGolden`, `TestDefaultConvergingStatusHandler`, `TestDefaultGraceStatusHandler`, `TestDefaultSuspendMutationHandlerSetsSuspend`, `TestDefaultSuspensionStatusHandler`, `TestDefaultDeleteOnSuspendHandlerKeepsTheServer`, `TestComponentReleasesTheSearchServer`, `TestBuilderBuildValidation`, `TestMutationAppliesThroughMutator`, `TestExtractIntoDeclaredExtraction`, `TestWithDataGuardAndOptionalDataDeclarations`. The identity is `core.camunda.io/v1/SearchServer/<ns>/<name>`. `DefaultDeleteOnSuspendHandler` returns false. The suspend mutation sets `spec.suspend: true`.
- [ ] Run the bounded test line for `./pkg/wrappers/searchserver/`: it fails to compile.
- [ ] Implement the package as the twin of `pkg/wrappers/databaseserver` with the type changed, scaffolded as `ocf:custom-resource-wrappers` says. Converging and grace map the `Ready` condition through `pkg/wrappers/internal/readycondition`. Write the goldens once with `-update-golden`.
- [ ] Run the same line without the flag: it passes. Then the bounded lint line.
- [ ] Commit `feat(wrappers): wrap SearchServer as a primitive (#1312)`.

#### Task 2: The registration search-server and its schema

Files:
- Modify: `internal/pluginstartup/{names.go,schemas.go,registrations.go}`
- Test: `internal/pluginstartup/{writer_test.go,objects_test.go}`, new `internal/pluginstartup/registrations_test.go`

Produces, in `internal/pluginstartup`:

```go
const RegistrationSearchServer = "search-server"
const BackingSuffixSearchServer = "-search"
// SuffixSearchServerAccount is the suffix that the built-in search-server adds
// to the name of its SearchServer to name the ServiceAccount of the server, in
// spec.identity.serviceAccountName.
const SuffixSearchServerAccount = "-es"
// SuffixElasticsearchAccount is the suffix of the ServiceAccount that an
// ElasticsearchCluster derives from its name.
const SuffixElasticsearchAccount = "-es"

func sizeProperty(description string) string // the size property, shared by both server options
```

Steps:
- [ ] Write the failing tests:
  - `TestRegistrationsHaveOneDefaultPerSection`: for each section of `Registrations("0.0.0", ...)`, at most one registration has `ModeDefault`. `secondary-storage` has exactly `search-server`.
  - `TestSearchServerEngineMatchesTheEnumOfTheServer`: the `engine.enum` of the schema of `search-server` equals `spec.versions[0].schema.openAPIV3Schema.properties.spec.properties.engine.enum` of `config/crd/bases/core.camunda.io_searchservers.yaml`, and its `default` is `elasticsearch`.
  - `TestTheDatabaseServerSchemaDoesNotChange`: the rendered parameters of `database-server` and `management-database-server` equal their JSON at 5e5c396e4, stored as a test constant.
  - `writer_test.go`: an `Entry("search-server", ...)` with section `secondary-storage`, mode `Default`, `ClaimEditable` `[class overrides]`, the three storage inputs, and the output `storage`. The entry of `elasticsearch` expects mode `Optional`. The list of names gains `search-server`.
  - `objects_test.go`: `secondary-storage` lists `search-server` too.
- [ ] Run the bounded test line for `./internal/pluginstartup/...`: the new tests fail.
- [ ] Implement the constants, `searchServerParameters`, the registration, and `sizeProperty`, as the table "Decisions of S3" says. `databaseServerSizeProperty` becomes `sizeProperty(<its description of today>)`.
- [ ] Run the same line: it passes. The page scenarios are stale until Task 9, which regenerates them. Then the bounded lint line.
- [ ] Commit `feat(pluginstartup): register the option search-server as the default of secondary storage (#1312)`.

#### Task 3: The handler of search-server

Files:
- Create: `internal/controller/plugins/builtin/searchserver/searchserver.go`
- Modify: `internal/controller/plugins/builtin/adapter/{handler.go,keeplive.go,outputs.go}`, `internal/controller/plugins/builtin/postgresql/postgresql.go` and `managementdatabase/managementdatabase.go` (the `LiveStorage` call only)
- Test: `internal/controller/plugins/builtin/searchserver/{searchserver_test.go,helpers_test.go}`, goldens `testdata/golden/searchserver-{class,inputs,overrides}.yaml`

Consumes: `searchserver` wrapper (Task 1), the constants of Task 2.

Produces:

```go
// adapter
const KindSearchServer = "SearchServer"
func LiveStorage(storage *v1.ServerStorage) v1.ServerStorage
func SearchServerItem(server string, cell *concepts.Data[v1.SearchServer]) pluginsv1alpha1.SummaryItem

// searchserver
type Handler struct{}
func (Handler) Build(request *pluginsv1alpha1.PluginRequest, live adapter.LiveObjects) (adapter.Served, error)
func (Handler) Cleanup(request *pluginsv1alpha1.PluginRequest, policy pluginsv1alpha1.DeletionPolicy, live adapter.LiveObjects) (adapter.Cleanup, error)
func (Handler) Contracts(request *pluginsv1alpha1.PluginRequest) []adapter.ContractRef
func (Handler) Backing(request *pluginsv1alpha1.PluginRequest) []adapter.BackingRef
```

Steps:
- [ ] Write the failing tests in `searchserver_test.go` (claim `orders`, namespace `team-a`, class `eck`, release `camunda-8-10`):
  - `TestSearchServerGolden`: cases `class` (parameters only), `inputs` (bucket `orders-backup`, class `encrypted`, annotations `{"eks.amazonaws.com/role-arn":"arn:aws:iam::1:role/x"}`), `overrides`.
  - `TestSearchServerWritesTheServerOfTheClaim`: name and `spec.searchConfig` `orders-search`, namespace `team-a`, the backing labels.
  - `TestSearchServerSetsTheEngine`: `elasticsearch` without the parameter, and with `"engine":"elasticsearch"`.
  - `TestSearchServerTakesOverridesOverTheTopLevelValues`: `instances` 3 over 1, `storageSize` 50Gi over 20Gi, the override size over the top size.
  - `TestSearchServerSetsTheServiceAccountName`: `spec.identity.serviceAccountName` is `orders-search-es` with and without inputs, and the annotations of the input reach `serviceAccountAnnotations`.
  - `TestSearchServerSetsTheBackupStorageOnlyWithABucket`: `objectStorageRef: orders-backup` with the input, nil `backupStorage` without it.
  - `TestSearchServerTreatsAnEmptyInputAsAbsent`.
  - `TestSearchServerKeepsTheLiveClass`: live `eck`, asked `large`: class `eck` and the item `class large is not used: the server keeps the class eck, which cannot change`.
  - `TestSearchServerKeepsTheLiveStorageClass`, `TestSearchServerKeepsTheLiveStorageSize`: asked 10Gi under live 20Gi gives 20Gi and `Storage size 10Gi is smaller than 20Gi, kept 20Gi`. No asked size under live 20Gi gives 20Gi and `the storage size is not removed: the server keeps the storage size 20Gi, which cannot be removed once set`.
  - `TestSearchServerRefusesALongClaimName`: a 30-character claim gives `InvalidParameters` with the exact message of the table. A 29-character claim builds `<claim>-search` of 36 characters.
  - `TestSearchServerRefusesParametersThatDoNotDecode`: fields `preset`, `overrides.replicas`, `overrides.storageSize` "ten gigs", `overrides.size` `{"cpu":"1"}`. Each gives `InvalidParameters` with a message that names the field.
  - `TestSearchServerRefusesASizeThatTheServerRefuses`, `TestSearchServerRefusesAnnotationsThatAreNotAnObject`.
  - `TestSearchServerPublishesTheSearchConfigOfTheServer`: output `storage` is `{"search":"orders-search"}`.
  - `TestSearchServerReportsTheResourcesAndThePods`: the report of the table.
  - `TestSearchServerSummary`: before the read `orders-search, waiting` (Warning). Generation behind: `orders-search, updating`. Ready with version 9.4.1 and two volumes of 50Gi and 40Gi: `orders-search, Elasticsearch 9.4.1, Ready` (Info) and `Disk`, `50Gi per node` (Info). Not Ready with reason `ClassNotAccepted`: `orders-search, not Ready (ClassNotAccepted)`.
  - `TestSearchServerCleanupWaitsForTheServer`.
- [ ] Run the bounded test line for `./internal/controller/plugins/builtin/...`: the new tests fail to compile.
- [ ] Implement the adapter changes and the handler as the tables say. `searchParameters` and `searchValues` mirror `postgresParameters` and `postgresValues` without `retentionDays` and `parameters`. The keep-live step mirrors `postgresql.keepLive`.
- [ ] Run the same line with `-update-golden` once, then without. The tests of `postgresql` and `managementdatabase` pass unchanged. Then the bounded lint line.
- [ ] Commit `feat(builtin): build the SearchServer of the option search-server (#1312)`.

#### Task 4: The built-in controller serves search-server

Files:
- Modify: `internal/controller/plugins/builtin/{handlers.go,controller.go}`
- Test: new `internal/controller/plugins/builtin/searchserver_envtest_test.go`, `serversize_envtest_test.go`, `rbac_test.go` (unchanged, must pass)
- Generated: `config/rbac/role.yaml`

Behavior:
- `handlers()` maps `RegistrationSearchServer` to `searchserver.Handler{}`.
- The serve marker lists `search-server` with the others. The `core.camunda.io` marker reads `databaseservers;databases;searchservers`. `SetupWithManager` adds `Owns(&v1.SearchServer{})`, and its GoDoc names the SearchServer.

Steps:
- [ ] Write the failing specs in `searchserver_envtest_test.go`, as the twins of `postgresql_envtest_test.go` and `elasticsearch_controller_test.go`. No server controller runs in this suite, so a spec writes the status of the server.
  - "goes to OutputsReady when the SearchConfig exists, then to Ready with the server"
  - "keeps a larger storage size and warns about the smaller one"
  - "deletes the server with the Delete policy"
  - "keeps the server without the owner reference with the Orphan policy"
  - "finishes the deletion when a server of that name has another controller"
- [ ] Add a `DescribeTable` "The size rules of the search server option" to `serversize_envtest_test.go`, with the size entries of the database table, `instances` 1 (accepted) and 0 (refused), and `engine` `elasticsearch` (accepted), absent (accepted), and `opensearch` (refused with `InvalidParameters`).
- [ ] Run the bounded test line for `./internal/controller/plugins/builtin/...`: the new specs fail.
- [ ] Wire the handler, the markers, and the watch. Run the bounded generator line: `git status --porcelain config` shows only `config/rbac/role.yaml`.
- [ ] Run the same test line: it passes, `TestManagerRoleGrantsServeOnEachServedRegistration` included. Then the bounded lint line.
- [ ] Commit `feat(builtin): reconcile the requests of search-server (#1312)`.

#### Task 5: The claim policy reads spec.searchServerClasses

Files:
- Modify: `pkg/claimpolicy/allowed.go`, `fleet-manager/src/lib/policy/allowed.ts`, `fleet-manager/src/lib/policy/builtins.ts`
- Test: `pkg/claimpolicy/allowed_test.go`, `fleet-manager/src/lib/policy/builtins.test.ts`, new cases under `test/fixtures/claimpolicy/check-allowed/`

Produces: in `pkg/claimpolicy`, `registrationSearchServer = "search-server"`, the `choiceList` `searchServerClasses`, and its entry in `storageChoiceLists`. In TypeScript, `StorageChoiceKind` gains `"SearchServerClass"`, `STORAGE_CHOICE_FIELDS.SearchServerClass` is `"spec.searchServerClasses"`, `BuiltinSource` gains `"SearchServerClass"`, `BuiltinObjects` gains `SearchServerClass?: readonly SearchServerClass[]` (type of `@/generated/crds/searchserverclass`), and `BUILTIN_OPTIONS["search-server"]` is `{lists: {class: "SearchServerClass"}, hidden: ["releaseRef"], bucket: {input: "objectStorageConfig", label: "Snapshots", none: "No snapshots"}, storageType: "elasticsearch"}`.

Steps:
- [ ] Write the fixture inputs (Environment `production`, the policy of `search-server` with `class` claim-editable unless the case says otherwise):
  - `search-server-class-listed-passes.json`
  - `search-server-class-not-listed.json`: the claim sets `large`, the list is `[eck]`.
  - `search-server-class-of-the-policy-not-listed.json`: the snapshot gives `eck`, the list is `[small]`.
  - `search-server-class-without-a-list.json`: no `searchServerClasses`.
  - `search-server-class-in-use-passes.json`: the live request of the section carries `large`, the list is `[eck]`.
  - `no-environment-allows-every-search-server-class.json`
- [ ] Run the bounded test line for `./pkg/claimpolicy/`: `TestEveryBuiltinChoiceParameterHasAList` fails on `search-server`.
- [ ] Implement the Go choice list. Update the GoDoc of `CheckAllowed`, rule 7, to name `search-server` and `spec.searchServerClasses`.
- [ ] Run the bounded claim policy fixtures line. Check the written results: the refusals are `SearchServerClass "large" is not in spec.searchServerClasses of Environment "production"` and, for the policy and no-list cases, `SearchServerClass "<class>" of spec.parameters.search-server.class is not in spec.searchServerClasses of Environment "production"`. The other cases pass.
- [ ] Implement the TypeScript mirror. The `elasticsearch` entry and the preset kind stay. Add the builtins test "search-server offers the classes of spec.searchServerClasses": with the list `[eck, large]` and no objects, the choices of `class` are `eck` and `large` in that order. No page loads `SearchServerClass` objects: that is S5.
- [ ] Run the bounded test line for `./pkg/claimpolicy/`, then the bounded fleet test, fleet lint, and lint lines.
- [ ] Commit `feat(claimpolicy): check the class of search-server against spec.searchServerClasses (#1312)`.

#### Task 6: The Environment checks its search server classes

Files:
- Modify: `internal/controller/fleet/environment/{references.go,controller.go}`, `docs/crds/environment.md`
- Test: `internal/controller/fleet/environment/{references_test.go,controller_test.go}`
- Generated: `config/rbac/role.yaml`

Behavior:
- `kindSearchServerClass = "SearchServerClass"` follows `kindDatabaseServerClass` in `kindOrder`. `references` adds each name of `spec.searchServerClasses`. The controller reads it as `&v1.SearchServerClass{}` and watches `SearchServerClass`. The `core.camunda.io` marker adds `searchserverclasses` (get, list, watch).
- Check the description of `Environment.spec.searchServerClasses` (bubble-up log item) against Task 5. It is true as written: keep it. Change it only if a sentence is false, and then regenerate as the generator rules say.

Steps:
- [ ] Write the failing tests: `TestReferencesNamesTheSearchServerClasses` (a spec with `databaseServerClasses: [pg]`, `searchServerClasses: [eck]`, and `releases.allowed: [r]` gives `DatabaseServerClass pg`, `SearchServerClass eck`, `CamundaRelease r` in that order). The spec "reports a missing SearchServerClass and turns Ready once it exists": `Ready` False with `InvalidReference` and `The spec names objects that do not exist: SearchServerClass eck`, then `Healthy` after the class is created, with no other change.
- [ ] Run the bounded test line for `./internal/controller/fleet/environment/...`: both fail.
- [ ] Implement. Run the bounded generator line: only `config/rbac/role.yaml` changes. Run the tests: they pass.
- [ ] Edit `docs/crds/environment.md`: the References table gets `spec.searchServerClasses` | `SearchServerClass`. The mermaid graph gets `ENV -.->|searchServerClasses| SSC[SearchServerClass]`. The `NotAllowed` paragraph says that an `Environment` that allows `search-server` needs `searchServerClasses`, with the message `SearchServerClass "eck" of spec.parameters.search-server.class is not in spec.searchServerClasses of Environment "production"`. The Related list names `SearchServerClass` without a link, because S4 writes that page and S6 adds the link. The `presets.elasticsearchCluster` sentences stay until S6.
- [ ] Run the bounded docs build and docs sentences lines, then the bounded lint line.
- [ ] Commit `feat(environment): check the search server classes that an Environment names (#1312)`.

#### Task 7: The claim trusts the account of the search server

Files:
- Modify: `pkg/components/camundaclusterclaim/{input.go,names.go}`, `internal/controller/fleet/camundaclusterclaim/controller.go`, `internal/controller/conformance/imports_test.go`
- Test: `pkg/components/camundaclusterclaim/{names_test.go,fixtures_test.go}`

Produces: `BuiltinStorage` gains `ElasticsearchAccountSuffix`, `SearchServerRegistration`, `SearchServerSuffix`, and `SearchServerAccountSuffix`. The controller fills them from `pluginstartup.SuffixElasticsearchAccount`, `RegistrationSearchServer`, `BackingSuffixSearchServer`, and `SuffixSearchServerAccount`. `names.go` imports neither `api/providers/v1` nor `pkg/components/elasticsearchcluster`.

Steps:
- [ ] Write the failing cases of `TestAdditionalServiceAccounts`: "a search server" gives `[orders-search-es]`. "Elasticsearch, a search server, and a database server" in one selection list (three sections in the test) gives `[orders-es-es orders-search-es orders-pg-postgres]`. The case "Elasticsearch" still gives `[orders-es-es]`.
- [ ] Run the bounded test line for `./pkg/components/camundaclusterclaim/`: the new cases fail.
- [ ] Implement. Remove `eckPackagesOfTheClaims` and its use from `imports_test.go`.
- [ ] Run the bounded test lines for `./pkg/components/camundaclusterclaim/`, `./internal/controller/fleet/camundaclusterclaim/...`, and `./internal/controller/conformance/`. Then the bounded lint line.
- [ ] Commit `refactor(camundaclusterclaim): trust the account of the search server without the ECK packages (#1312)`.

#### Task 8: The conformance copy and the claim e2e suites

Files:
- Modify: `conformance/schema_test.go`, `test/e2e/{builtinregistrations_test.go,clusterclaim_test.go,e2e_test.go}`
- Create: `test/e2e/searchserver_shared_test.go` (the shared file above)

Behavior:
- `builtinShapedSchema` becomes a copy of the rendered parameters of `search-server`, and its comment says so. Take the JSON from a throwaway print of `pluginstartup.Registrations` that you do not commit.
- `builtinregistrations_test.go`: `BeforeAll` creates the release with `SearchServer.Versions: [{elasticsearch, $ELASTICSEARCH_VERSION}]` and the class and settings of `eckClass("builtin-registrations-es")`. The case is `Name: "search"`, registration `search-server`, parameters `{"class":"builtin-registrations-es","releaseRef":"builtin-registrations-release","size":{"resources":{"requests":{"cpu":"500m","memory":"1Gi"},"limits":{"memory":"1Gi"}}},"instances":1,"storageSize":"1Gi"}`. The case name stays short: the conformance claim name is `<case>-<policy>-<run id>`, and `search-orphan-<10 hex>` keeps `<claim>-search` within 36 characters. `AfterAll` deletes the class after the servers, then the settings. The `It` title names `search-server`. `expectConformant` and every other assertion stay as they are.
- `clusterclaim_test.go`: the Environment lists `searchServerClasses: [cluster-claim-e2e-es]`, `secondary-storage` defaults to and allows `search-server`, and the parameters of `search-server` fix `class`, `size`, `instances`, and `storageSize` with the values of the old preset. The specs read `searchServerResource` and `orders-search`. The assertions stay.
- `e2e_test.go`: the two checks read the registration `search-server`.

Steps:
- [ ] Change the copy. Run the bounded conformance test line: `TestSchemaAcceptsABuiltinShapedSchema` passes.
- [ ] Change the suites. Check: every changed line that holds `Expect(`, `Should(`, `To(`, or `Eventually(` changes a name, a kind, or a resource only. List those lines in the report.
- [ ] Run the bounded e2e compile line: it passes. Do not run the suites. They run in CI on the integration PR.
- [ ] Commit `test(e2e): run the claim suites on the option search-server (#1312)`.

#### Task 9: Page scenarios and every gate

Files:
- Generated: `fleet-manager/e2e/scenarios/*/*.yaml` except `scenario.yaml` and `observe.yaml`
- Modify only where a fleet gate fails because of Task 2: a hand-written fleet spec that lists the built-in registrations or their modes gets `search-server`, or the mode `Optional` of `elasticsearch`. A `scenario.yaml` whose claim selected `elasticsearch` through the registration default gets `default: elasticsearch` in its Environment section, so its page stays as it is. S5 moves those scenarios to `search-server`.

Steps:
- [ ] Run the bounded fleet scenarios line and commit its output. The diff adds the registration `search-server` to each `objects.yaml` and changes the mode of `elasticsearch`. List any other change in the report.
- [ ] Run every gate of "Gates before the PR" below. Each generator leaves `git status --porcelain` empty after its commit.
- [ ] Commit `chore(fleet-manager): regenerate the page scenarios with the option search-server (#1312)`, plus `test(fleet-manager): ...` for each allowed hand edit.

Wrap-up of S3: whole-branch review, one fix wave, sub-PR `feat(builtin): serve claims with a SearchServer` with `Towards #1312`. Then the review loop and the merge into the feature branch.

#### Review Focus of S3

1. A claim name of 30 characters with `search-server`: refused at once with `InvalidParameters`, never a server that the API server refuses. Task 3, `TestSearchServerRefusesALongClaimName`.
2. An `Environment` with no `searchServerClasses`: a claim of `search-server` is refused with the policy message. Task 5, `search-server-class-without-a-list.json`.
3. A live server whose claim asks for a smaller storage size or another class: the live values stay and the summary warns. Task 3, the three keep-live tests, and Task 4, "keeps a larger storage size".
4. A claim with a bucket and a cloud identity: the account that the cloud trusts is the account that the pods run under. Task 3 and Task 7 both pin `orders-search-es`.
5. Two `Default` registrations in `secondary-storage` refuse each other, so no claim gets a default. Task 2, `TestRegistrationsHaveOneDefaultPerSection`.

#### Gates before the PR of S3

`make setup-envtest`, `go test ./...`, `go -C api test ./...`, `go -C conformance test ./...`, `make lint`, `make lint-renovate`, `make manifests generate` (then `git status --porcelain config api pkg/images` is empty), `make api-docs`, `make merge-fixtures`, `make claimpolicy-fixtures`, `make test-version-stamp`, `go vet -tags=e2e ./test/e2e/`, `mkdocs build --strict`, `make docs-sentences`, and, because S3 changes `fleet-manager/`: `make fleet-lint`, `make fleet-test`, `make fleet-build`, `make fleet-generate`, `make fleet-app-test`, `make fleet-stories-test`, `make fleet-scenarios`, `make fleet-scenarios-test`. Each one by its bounded line.

#### PR notes of S3

- The option `elasticsearch` stays, with mode `Optional`, until S6. Say why: the old kinds stay working until S6, two defaults refuse each other, and the fleet scenarios that S5 moves still use it.
- `config/rbac/role.yaml`: searchservers for the built-in controller, searchserverclasses for the Environment controller.
- Fixtures: six new check-allowed cases, results from `make claimpolicy-fixtures`.
- Page scenarios: one more registration in each `objects.yaml`, and the mode of `elasticsearch`. Name each hand edit of Task 9.
- No `PROJECT` edit, no API change.
- Left for S5: the create flow on classes and size offers, the loading of `SearchServerClass` objects in the pages, the builtin storage view, and the move of the hand-written scenarios to `search-server`.
- Left for S6: the option `elasticsearch` with its handler, `KindElasticsearchCluster`, `SuffixElasticsearchAccount`, the preset choice list and its fixtures, the Environment reference of `presets.elasticsearchCluster`, the fleet `elasticsearch` entry, `pkg/wrappers/elasticsearchcluster`, the list `eckPackagesOfTheOldKind`, the links from `docs/crds/environment.md` to `searchserverclass.md`, the API descriptions that name `ElasticsearchCluster`, and the two GoDoc proposals of the S2 inputs (`identity.serviceAccountName` on a taken ECK name, `serversize.Requirements` on a nil size).

#### Open decisions of S3

1. **Keep the option `elasticsearch` until S6.** The table removes it in S3. Options: (a) remove it here, and move every hand-written fleet scenario, its specs, and the builtin storage view into S3 too, or (b) keep it with mode `Optional` and remove it with the old kinds in S6. Recommendation (b): the global constraints keep the old kinds working until S6, and (a) moves most of S5 into S3. The tasks assume (b).
2. **The claim name limit.** Options: (a) the handler refuses a claim name over 29 characters, (b) a CEL rule on the claim that knows the registration `search-server`, (c) a lower limit for every claim. Recommendation (a): no API change, and a clear message on the request. The tasks assume (a).
3. **The account suffix.** Options: `-es` (the same name that the class `eck` derives for a server without `identity`), or a neutral `-engine`. Recommendation `-es`: it is data, not a Go name, and it keeps one account name on both paths. The tasks assume `-es`.
4. **The pages that describe the option.** The brief gives `pluginregistration.md`, `pluginrequest.md`, and `camundaclusterclaim.md` to S4, from the facts above. Writing them in S3 is safer, because the writer knows the code. Recommendation: keep them in S4 as the brief says, and check them against the code of S3 at the checkpoint before the integration PR. The tasks assume S4.

---

### S4: manifests, samples, and docs

Branch `feat/neutral-search-server--manifests` off the feature branch at 5e5c396e4. Worktree `.claude/worktrees/neutral-search-server--manifests`. Run the tasks in order with `superpowers:subagent-driven-development`. S4 runs next to S3. It changes no Go code outside `test/e2e`, `test/utils`, and `hack/exampleversions`, and no API type. The global constraints of 2b bind every task. The rule of no assertion change in an e2e suite applies to each task that touches `test/e2e`.

Before each task: load `feature-dev-workflow:testing-end-to-end` (Tasks 1 to 4), `how-we-write-go` (Go files), `writing-operator-docs` (any page under `docs/`, `README.md`, or a README under `config/example`), and `feature-dev-workflow:writing-code-comments`. Run each heavy command by the line of its gate in the rules file.

#### Scope check

Walked against the table, the inventory, and the worktree at 5e5c396e4:

- e2e: the inventory list without the two suites of S3. `test/e2e/e2e_test.go` also goes to S3, because it reads a registration.
- Samples: S2 added the samples of the three new kinds and their kustomization lines. S4 changes `core_v1_searchconfig.yaml` (the endpoint names `searchserver-sample`) and `fleet_v1alpha1_camundaclusterclaim.yaml` (`registration: search-server`). The samples of the old kinds and `spec.elasticsearch` of `core_v1_camundarelease.yaml` stay until S6.
- `config/example` and `hack/exampleversions`: as the inventory says. The example preset of Elasticsearch goes from the examples, although its kind stays until S6.
- Docs: of the 29 pages, `environment.md` is S3's, `docs/fleet-manager/**` is S5's (it describes pages and screenshots that S5 changes), `api-reference.md` is generated, and `elasticsearchcluster.md` and `elasticsearchclusterpreset.md` go with their kinds in S6. S2 already wrote the `UnsupportedVersion` bullet of `camundarelease.md`.
- Rule for a page: a sentence that walks a reader through the old kind as the way to run search moves to the new kinds. A sentence about the old kind or field that stays true until S6 stays, and S6 deletes it. Example: the upgrade note in `installation.md` about the restart of `ElasticsearchCluster` pods stays.
- New: `docs/crds/searchserver.md`, `docs/crds/searchserverclass.md`, `docs/crds/ecksettings.md`, the mirror of the three DatabaseServer pages, with their nav entries and `docs/crds/index.md` rows.
- New: the list of what a second engine must add on `docs/architecture.md`, from the spec section of that name. See Open decision 3.
- `mkdocs.yml`: S4 adds the three entries next to the old ones. S6 removes lines 127-128.
- `ELASTICSEARCH_VERSION` of the matrix and Renovate stay.

#### Files S4 owns

S4 creates or changes only these. S3 touches none of them.

- `test/e2e/**` except `builtinregistrations_test.go`, `clusterclaim_test.go`, and `e2e_test.go`. Both create `test/e2e/searchserver_shared_test.go` byte for byte (section "The shared e2e file" of S3).
- `test/utils/labels.go`, `.github/workflows/test-e2e.yml`
- `config/samples/{core_v1_searchconfig.yaml,fleet_v1alpha1_camundaclusterclaim.yaml}`, `config/example/**`, `hack/exampleversions/{main.go,main_test.go}`
- `docs/**` except `docs/crds/environment.md`, `docs/crds/api-reference.md`, `docs/fleet-manager/**`, `docs/crds/elasticsearchcluster.md`, and `docs/crds/elasticsearchclusterpreset.md`
- `mkdocs.yml`, `README.md`

S4 keeps every package-level identifier of `test/e2e` that `builtinregistrations_test.go` or `clusterclaim_test.go` use, with its signature: `esHeapEnv`, `esStorageSize`, `esReadyTimeout`, `capped`, `requests`, `basicPlatform`, `createBackupStorage`, `expectReady`, `expectGone`, `claimRequests`, `requestOutput`, `backupStorage`, `ccResource`, `ccPlatformResource`, `ccPresetResource`, `ccReleaseResource`, `ccReadyTimeout`, `oscResource`, `environmentResource`, `pluginRequestResource`. It can move one to another file.

Generator rules: S4 changes no input of a generator. Each generator gate must leave no diff in S4, `make fleet-scenarios` included. If one changes a file, S4 does not commit it and reports it, because the boundary is broken.

#### Task 1: The SearchServer e2e suite and the label

Files:
- Rename: `test/e2e/elasticsearchcluster_test.go` → `test/e2e/searchserver_test.go`
- Create: `test/e2e/searchserver_shared_test.go`
- Modify: `test/utils/labels.go`, `.github/workflows/test-e2e.yml`, `test/e2e/{helpers_test.go,e2e_suite_test.go}`

Produces: `utils.LabelSearchServer = "searchserver"` in place of `LabelElasticsearchCluster`, in the list of labels too. `cappedSize(cpu, memory, memoryLimit string) *v1.ServerSize` in `searchserver_test.go`, the `ServerSize` twin of `capped`.

Behavior:
- The suite creates `eckClass("search-server-e2e")`, a release with `SearchServer.Versions`, and the `SearchServer` `camunda-es` with `instances`, `size: cappedSize("500m", "1Gi", "1Gi")`, `storage.size: esStorageSize`, and `searchConfig: camunda-es-storage`. The name stays, so the ECK names and the SearchConfig that the specs read stay. `dataVolumeSelector` reads `labels.SearchServer(esName)`. Each `expectReady` and condition check reads `searchServerResource`. Every assertion stays.
- `helpers_test.go`: the diagnostics list `searchservers` next to `elasticsearchclusters`.
- `e2e_suite_test.go`: the comments name the SearchServer controller.
- `test-e2e.yml`: the label filters read `searchserver` in place of `elasticsearchcluster`.

Steps:
- [ ] Rename the label in `test/utils/labels.go`. Run the bounded e2e compile line: it fails on the old label.
- [ ] Move the suite to the new kinds. Check the changed assertion lines as in S3 Task 8, and list them in the report.
- [ ] Run the bounded e2e compile line: it passes. Then the bounded lint line.
- [ ] Commit `test(e2e): run the search engine suite on SearchServer (#1312)`.

#### Task 2: The suites that run a search engine for a cluster

Files:
- Modify: `test/e2e/{camundacluster_test.go,camundacluster_oidc_test.go,camundaoptimize_test.go,upgrade_test.go,secrets_test.go,management_test.go}`

Behavior: each `ElasticsearchCluster` becomes a `SearchServer` of a class of its suite (`eckClass("<suite>-es")`), with the fields of the old-to-new table of the S2 inputs. The server keeps the name of the old cluster and its `searchConfig`. A release with `spec.elasticsearch` gains `searchServer.versions`. The cleanup deletes the servers, then the class, then the settings. Each assertion stays.

Steps:
- [ ] Change the suites one file at a time. Run the bounded e2e compile line after each one.
- [ ] Check the changed assertion lines and list them in the report. Then the bounded lint line.
- [ ] Commit `test(e2e): run the cluster suites on a SearchServer (#1312)`.

#### Task 3: The suites that read a search engine

Files:
- Modify: `test/e2e/{backup_test.go,restore_test.go,storageclaim_test.go}`

Behavior: these suites read the cluster that another suite or helper creates, so they change names, resources, labels, and comments only (`itRestoresTheElasticsearchCluster` keeps its name until part 3 renames the restore kind). Each assertion stays.

Steps:
- [ ] Change the suites. Run the bounded e2e compile line. Check and list the changed assertion lines.
- [ ] Commit `test(e2e): read the SearchServer in the backup, restore, and storage claim suites (#1312)`.

#### Task 4: The examples, their version check, and the samples

Files:
- Modify: `hack/exampleversions/{main.go,main_test.go}`, `config/example/README.md`, `config/example/releases/{camunda-release.yaml,README.md}`, `config/example/camunda-cluster/elasticsearch/{04-camunda-cluster.yaml,kustomization.yaml,README.md}`, `config/example/camunda-management-cluster/keycloak/{kustomization.yaml,README.md}`, `config/example/camunda-management-cluster/oidc/README.md`, `config/example/presets/{kustomization.yaml,README.md}`, `config/samples/{core_v1_searchconfig.yaml,fleet_v1alpha1_camundaclusterclaim.yaml}`, `test/e2e/example_test.go`
- Rename: `camunda-cluster/elasticsearch/02-elasticsearch-cluster.yaml` → `02-search-server.yaml`, `camunda-management-cluster/keycloak/07-elasticsearch-cluster.yaml` → `07-search-server.yaml`
- Delete: `config/example/presets/elasticsearch-cluster-preset.yaml`
- Test: `hack/exampleversions/main_test.go` (`TestExampleInventories` on the real tree), `internal/controller/conformance/{example_schema_test.go,samples_schema_test.go}` (unchanged, must pass)

Behavior:
- The release examples carry `searchServer.versions` with one entry `{engine: elasticsearch, version: <matrix>}` and the Renovate marker above `version`. `spec.elasticsearch` goes from the examples. The pin path of the check is `spec.searchServer.versions.version`, the path that the tool gives a version inside a sequence.
- `02-search-server.yaml`: `SearchServer my-cluster-es`, `class: eck` (shipped), `engine: elasticsearch`, `version` with its marker, `instances: 1`, `size.resources.requests` cpu 500m memory 1Gi, `storage.size: 16Gi`, `searchConfig: my-storage-config`. `07-search-server.yaml`: the same with `releaseRef: camunda-8-10` and no `version`. No example creates an object named `eck` or `default`.
- `test/e2e/example_test.go` reads `searchServerResource`. Its assertions stay.

Steps:
- [ ] Change the pin table to the new path and file names. Run the bounded test line for `./hack/exampleversions/`: `TestExampleInventories` fails.
- [ ] Change the examples and their READMEs. Run the same line: it passes. Run the bounded test line for `./internal/controller/conformance/`: it passes.
- [ ] Change the two samples. Run the same conformance line again, then the bounded e2e compile line and the bounded lint line.
- [ ] Commit `docs(example): run the example inventories on SearchServer (#1312)`.

#### Task 5: The pages of the three kinds

Files:
- Create: `docs/crds/searchserver.md`, `docs/crds/searchserverclass.md`, `docs/crds/ecksettings.md`, each from `docs/crds/TEMPLATE.md` and the sections of its DatabaseServer twin that apply
- Modify: `mkdocs.yml` (three entries after `ElasticsearchClusterPreset`), `docs/crds/index.md` (storage rows and the relation diagram)

Content that each page must state, checked against the code of `internal/controller/eckserver`, `internal/controller/eckclass`, `pkg/components/eck`, and `api/v1`:

- `searchserver.md`:
  - The name is a DNS-1035 label of at most 36 characters. `class` and `engine` are fixed at creation. A server of a class that names another controller gets no status from the operator.
  - The version: `spec.version` wins over the entry of the engine in the release. With neither, `Ready` is False and the message names the release and the engine. The floor refuses versions below 8.19, and 9.0 and 9.1, with `UnsupportedVersion`.
  - The class `eck` reads `size.resources` (cpu and memory), `instances` (default 1), and `storage.size`. Without them: `SizeFormMissing`, `StorageSizeMissing`. `status.ignoredFields` lists `size.instanceClass` and `storage.encryption`.
  - Storage never shrinks: a smaller `storage.size` keeps the volume and records `StorageShrinkIgnored`. `storage.className` is fixed once set. The StorageClass comes from the server, then the settings, then the cluster default. A change in the settings after the ECK resource exists records `StorageClassChangeIgnored`, and a suspended server takes it on resume.
  - Endpoints and credentials: the SearchConfig named by `spec.searchConfig`, the endpoint `https://<name>-es-http.<ns>.svc:9200`, the user Secret `<name>-es-user`.
  - The snapshot repository: with `backupStorage.objectStorageRef` the class registers a repository in the bucket, copies the bucket keys into the keystore, sets `status.snapshotRepository`, and publishes the name in the SearchConfig once registered. `SnapshotRepositoryReady` reports it.
  - The ServiceAccount: `identity.serviceAccountName`, else `<name>-es`. The server creates it, runs each pod under it, and owns it: the account goes with the server, also one that existed before and that nothing controlled. So the name must not be a shared account. An annotation of `identity.serviceAccountAnnotations` wins over one that the class adds.
  - Name collisions: a `SearchConfig` of the name in `spec.searchConfig` that the server does not control, also one written by hand, gives `ContractTaken` on `StorageContractReady` and `Ready`. An ECK `Elasticsearch` of the server name that the server does not control gives `ClusterTaken` on `ElasticsearchReady`, `CredentialsReady`, `StorageContractReady` (`ContractTaken` when the SearchConfig is taken too), `KeystoreReady` while a bucket needs the keystore, `MetricsReady` while monitoring is on, and `Ready`. The server writes nothing that the other cluster reads, clears `status.snapshotRepository`, and shows `ClusterTaken` over `Suspended`. While the name is taken, the derived account `<name>-es` is deleted when the server owns it, and an account named by `identity.serviceAccountName` stays as it is.
  - A Secret or ConfigMap that the settings name and that is missing in the namespace of the server makes that server not Ready: `MissingSecret` or `InvalidReference`. A reference with `optional: true` is not checked.
  - Suspend keeps the volumes. `ECKNotInstalled` when ECK was not installed at the start. The status table with every condition and reason of `api/v1/searchserver_types.go` and `api/v1/server_conditions.go`. The validation rules, a production-shaped example, Related.
- `searchserverclass.md`: the controller `camunda.io/eck`; the operator creates the class `eck` and the settings `default` at its start when they do not exist, and never updates them; `Accepted` with `InvalidParameters` and `InvalidSizes`, and servers keep running on a class with invalid offers; the finalizer while a server uses the class; the size offers; a class that no controller serves gets no status. Say that an `Environment` lists the classes that claims can use, with a link to `environment.md#policy`.
- `ecksettings.md`: each field; a change reaches each server at its next reconcile; the namespace rule of referenced Secrets and ConfigMaps and `optional: true`; `camunda.io/service-account-hash` in `podAnnotations` does not reach the pods; the exporter and the ServiceMonitor follow `monitoring.serviceMonitor.enabled`; the retention policy applies on delete, and suspension keeps the volumes.

Steps:
- [ ] Add the three nav entries. Run the bounded docs build line: it fails on the missing pages.
- [ ] Write the pages. Run the bounded docs build and docs sentences lines: they pass.
- [ ] Review: a fresh reader who has not seen the drafts gets each page and the code paths above. The reader lists each sentence that states a fact, and marks it true or false with a `file:line` of the code. A false sentence is fixed before the commit.
- [ ] Commit `docs(crds): add the SearchServer, SearchServerClass, and ECKSettings pages (#1312)`.

#### Task 6: The guides, getting started, README, and installation

Files:
- Modify: `docs/guides/{secondary-storage.md,presets.md,operations.md,backup.md,claims.md,upgrade-8-9-to-8-10.md}`, `docs/{getting-started.md,getting-started-management-plane.md,installation.md,index.md,architecture.md}`, `README.md`

Behavior:
- The guides and getting started pages create a `SearchServer` of the shipped class `eck` where they created an `ElasticsearchCluster`, with the names of Task 4, and they match the example files byte for byte where they quote them. The presets guide drops the Elasticsearch preset layer, and points to `SearchServerClass` and `ECKSettings` for what is the same for each server.
- `installation.md`: ECK is needed for a `SearchServer` of the class `eck`; `ECKNotInstalled` is reported on the server; the grace period rows name the `SearchServer`. The upgrade note about the old kind stays.
- `README.md` lines 25 and 57: the storage row lists `SearchServer`, `SearchServerClass`, `DatabaseServer`, `DatabaseServerClass`, `Database`. The install paragraph names a `SearchServer` of the class `eck`.
- `architecture.md`: the list of what a second engine must add, from the spec section of that name.

Steps:
- [ ] Edit the pages. Run the bounded docs build and docs sentences lines.
- [ ] Review as in Task 5. The reader also runs each command of a getting started page against the example files.
- [ ] Commit `docs(guides): run search on a SearchServer in every guide (#1312)`.

#### Task 7: The pages that name the old kind

Files:
- Modify: `docs/crds/{searchconfig.md,objectstorageconfig.md,camundaoptimize.md,database.md,camundacluster.md,backupschedule.md,logicalbackupelasticsearch.md,logicalrestoreelasticsearch.md,pluginregistration.md,pluginrequest.md,camundaclusterclaim.md}`, `docs/go-api.md`

Behavior:
- The producer of a SearchConfig, the consumer of an ObjectStorageConfig through `backupStorage.objectStorageRef`, and the server that registers a snapshot repository become the `SearchServer`, with links to `searchserver.md`. Diagrams change the node `ElasticsearchCluster` to `SearchServer`.
- `pluginregistration.md`, `pluginrequest.md`, and `camundaclusterclaim.md` describe the option `search-server` from "Facts of the option that S4 documents" in S3, and nothing beyond it. The row of `elasticsearch` shows mode `Optional`, and its other text stays until S6.
- `go-api.md`: `providersv1.AddToScheme` registers `ECKSettings` too.

Steps:
- [ ] Edit the pages. Run the bounded docs build and docs sentences lines.
- [ ] Review as in Task 5. The reader checks each sentence about the option against the facts list of S3 and, once S3 merged, against its code.
- [ ] Commit `docs(crds): name the SearchServer where the pages named the old kind (#1312)`.

#### Task 8: Every gate

Steps:
- [ ] Run every gate of "Gates before the PR of S4". Each generator leaves `git status --porcelain` empty.
- [ ] `grep -rn -E 'ElasticsearchCluster|elasticsearchcluster' docs README.md config/example test/e2e` lists only the sentences that the scope check keeps until S6. Put the list in the report.
- [ ] Commit `chore(e2e): ...` only if a gate changed a file of S4.

Wrap-up of S4: whole-branch review, one fix wave, sub-PR `docs(searchserver): move the manifests, the examples, and the docs to SearchServer` with `Towards #1312`. Then the review loop and the merge into the feature branch.

#### Review Focus of S4

1. An e2e suite whose assertion changed beyond a name. Tasks 1 to 4, the listed assertion lines.
2. A suite or an example that runs Elasticsearch without the heap pin and fails on memory in CI. Tasks 1 and 2: each class comes from `eckClass`, which sets `esHeapEnv`.
3. A reader who names a shared ServiceAccount in `identity.serviceAccountName` and loses it with the server. Task 5, the ServiceAccount paragraph of `searchserver.md`.
4. An example version that drifts from the matrix. Task 4, `TestExampleInventories` on `spec.searchServer.versions.version`.
5. A docs sentence about a name collision that does not match the conditions in the code. Task 5, the fresh reader against `internal/controller/eckserver/collisions.go`.

#### Gates before the PR of S4

`make setup-envtest`, `go test ./...`, `go -C api test ./...`, `go -C conformance test ./...`, `make lint`, `make lint-renovate`, `make manifests generate` (then `git status --porcelain config api pkg/images` is empty), `make api-docs`, `make merge-fixtures`, `make claimpolicy-fixtures`, `make test-version-stamp`, `go vet -tags=e2e ./test/e2e/`, `mkdocs build --strict`, `make docs-sentences`, and `make fleet-scenarios` (every change runs it). S4 changes no file under `fleet-manager/` and no API type, so the other fleet gates do not apply. Each one by its bounded line.

#### PR notes of S4

- No generated file changed, and no `PROJECT` edit.
- The list of changed assertion lines of the e2e suites, each a name, a kind, or a resource.
- The renamed and deleted example files, and the new pin path of `hack/exampleversions`.
- The three new pages and their nav entries.
- Left for S6: the pages and nav entries of the old kinds, the upgrade note of `installation.md`, the `spec.elasticsearch` text of `camundarelease.md`, the row of `elasticsearch` on the plugin pages, the old samples, and the grep list of Task 8.
- Left for S5: `docs/fleet-manager/**` and its screenshots.

#### Open decisions of S4

1. **Size of the PR.** S4 touches about 60 files: 14 e2e files, 3 test and workflow files, 2 samples, 15 example files with the version check, and about 28 docs pages and `mkdocs.yml`. That is more than one review reads well. Proposal: two sub-PRs off 5e5c396e4 with no shared file. S4a `--manifests` is Tasks 1 to 4 and the gates. S4b `--docs` is Tasks 5 to 7 and the gates. S4b quotes the example files of S4a, so S4b merges second and its review compares the quotes. Recommendation: split. The list above runs as one sub-PR if the orchestrator keeps one.
2. **The claim name limit on the pages.** The limit of 29 follows from the contract (`<claim>-search`, a server name of 36), not from a line of the contract. The tasks document it, from the facts list of S3. If S3 picks another limit, Task 7 follows it.
3. **The list of what a second engine must add.** The spec puts it on the architecture page, and no part names its owner. Options: S4, or part 4 (#1314) with the guide. Recommendation: S4, because every line on it is true once 2b merges. The tasks assume S4.

---

### S5: the fleet manager on SearchServer

Branch `feat/neutral-search-server--fleet` off the feature branch at 21af1e6a8. Worktree `.claude/worktrees/neutral-search-server--fleet`. PR body `Towards #1312`. Run the tasks in order with `superpowers:subagent-driven-development`. The global constraints of 2b bind every task. S5 changes no file under `api/`, no Go code, and no generated file by hand. Paths below are under `fleet-manager/` unless they start with `docs/`.

Before each task: load `feature-dev-workflow:testing-a-feature` and `feature-dev-workflow:writing-code-comments`. Load `writing-operator-docs` for Task 10, and `simple-english:simple-english` for each user-visible text. Run each heavy command by the line of its gate in `docs/superpowers/plans/2026-12-13-part-2b-rules.md`. A fleet gate that the rules file has no line for (`make fleet-app-test`, `make fleet-stories-test`, `make fleet-scenarios-test`, `make fleet-docs-screenshots`) runs under the same wrapper with no `--memory` option, as the rules file says. Run `make setup-envtest` once per worktree.

#### Scope check

Walked against the table, the checkpoint (section "S5 inputs"), the inventory, and the worktree at 21af1e6a8:

- Already on the feature branch, no task: `src/lib/k8s/kinds.ts` knows the three kinds, the chart clusterrole grants read on them, `BUILTIN_OPTIONS["search-server"]`, the `SearchServerClass` choice list of the policy mirror, and the texts of `impact-line.tsx` and `option-settings.tsx`.
- The option `elasticsearch` stays `Optional` until S6, so every path that serves it stays working: its entry in `BUILTIN_OPTIONS`, the source `ElasticsearchClusterPreset`, `elasticsearchFacts`, the preset branch of `bucketNote`, the load of `ElasticsearchClusterPreset` in the create flow, the `ElasticsearchCluster` branch of the builtin storage view, and the Presets checklist of the Environment editor. S5 adds the new kinds next to them and moves every default path to `search-server`. S6 deletes the old paths.
- The table puts "the presets pages without the Elasticsearch preset" in S5. The pages edit a kind that S6 deletes, and no flow of S5 uses that preset. See Open decision 1: the tasks leave the presets pages, `presets.spec.ts`, `storage-presets.spec.ts`, `preset-create-elasticsearch.png`, and their part of `docs/fleet-manager/presets-and-releases.md` for S6.
- Checkpoint correction: of the scenarios that it lists "on the old option", only `cluster-create` selects the option `elasticsearch`. The others carry `spec.elasticsearch` on a seeded `CamundaRelease`, and three seed a `SearchConfig` with the endpoint `elasticsearchcluster-sample-es-http`. Task 9 moves both. `backups.spec.ts` reads only `logicalbackupelasticsearches`, which is part 3 (#1313): no change.
- Rule for a test or a story that names the option `elasticsearch`: one that stands for "the built-in search of a new cluster" moves to `search-server`. One that pins a behavior that only `elasticsearch` has (the preset choice, "From the preset", the preset pages, the preset refusal message) stays, and S6 deletes it with the behavior.

#### Decisions of S5

| Item | Value |
| --- | --- |
| Class choices | One behavior for `DatabaseServerClass` and `SearchServerClass`: `presetItems`. With an Environment, the listed names in list order, each only when its object is loaded. Without one, every loaded object by name. `listedItems` goes. An empty result disables the option with `No <kind> is offered`. |
| Facts of a class choice | `classFacts`: `Controller`, `State` (from `classState`). |
| Size offers | `serverSizeOf` takes the class parameter whose source is `DatabaseServerClass` or `SearchServerClass`, and the offers of the objects of that kind only. `covers` stays the filter of `SIZE_PARAMETERS` by the parameters of the option, so `search-server` covers `size`, `instances`, `storageSize`, and `retention` is false. |
| Neutral class module | `src/lib/serverclass/state.ts` holds `ClassState`, `classState`, `NOT_ACCEPTED_TEXT`, `MISSING_CLASS_TEXT`, and the type `ServerClass = DatabaseServerClass \| SearchServerClass`. No re-export from `@/lib/databaseservers/classes`. The helpers of the class pages (`serversOfClass`, `classesOfSettings`, `CLASSES_HREF`, `settingsHref`, `KNOWN_SETTINGS_*`) stay where they are for part 4. |
| Claim name limit | `src/lib/claims/names.ts`: `SEARCH_SERVER_NAME_LIMIT = 36`, `SEARCH_SERVER_SUFFIX = "-search"`, `searchServerNameErrors(claim, selections)`. For a selection with registration `search-server` and a claim name over 29 characters it returns one error: `The claim name "<claim>" has <n> characters, and search-server allows at most 29, because the SearchServer "<claim>-search" has a limit of 36 characters.` The storage step shows it and blocks Next, so the create flow never submits that claim. |
| Builtin storage of a SearchServer | Title `SearchServer`, note the server name. Rows: class with its state, version, snapshot repository, the fields that the class does not use (`status.ignoredFields`), volumes, conditions. While `SearchServerClass` is unread the state is `Not known`. |
| Environment editor | A part `Search server classes` after `Database server classes`. Checklist legend `Search server classes`, empty text `No search server class exists.`, none text `No class is allowed, so the built-in search server of a new claim can use none.`, notes of each class that is not accepted. `specOf` drops an empty list, as for `databaseServerClasses`. |
| Policy texts | `choiceKind` is set for `SearchServerClass` too, so the option note of `option-settings.tsx` renders. `choiceMessage("SearchServerClass", name)`: `The environment does not allow the class <name>. Check it under Search server classes, or pick another.` |
| Release editor | The field `Elasticsearch version` reads and writes the entry `{engine: elasticsearch, version}` of `spec.searchServer.versions`. The editor no longer shows `spec.elasticsearch` and keeps it as the release has it (Open decision 3). Error path `spec.searchServer.versions.elasticsearch`, message `The Elasticsearch version is a version such as 9.2.4.` The list column `Elasticsearch` reads the same entry. |
| Release users | `SearchServer` counts as a user of a release through `spec.releaseRef`, label `search server`. |
| Contract users | A `SearchServer` uses the `ObjectStorageConfig` of `spec.backupStorage.objectStorageRef`, field `spec.backupStorage.objectStorageRef`. |

#### Files S5 owns

- `src/lib/serverclass/**` (new), `src/lib/databaseservers/{classes,class-view}.ts` and their tests (the move only)
- `src/lib/policy/{builtins,allowed}.ts`, `builtins.test.ts`, `isomorphic.test.ts`
- `src/lib/claims/names.ts`, `src/lib/clusters/storage.ts`, `src/lib/drafts/checks.ts`, and their tests
- `src/app/fleet/clusters/new/load.ts`, `src/app/fleet/clusters/[namespace]/[name]/load.ts`, and their tests
- `src/components/create/cluster-create-flow.tsx` and its test
- `src/components/cluster/{requests.ts,builtin-storage.tsx,cluster-view.tsx}` and their tests and stories
- `src/components/setup/environments/{source-kinds.ts,sources.ts,references-section.tsx,draft.ts,settings.ts,fixtures.ts}` and their tests
- `src/components/setup/releases/{draft.ts,rows.ts,release-settings.tsx,sources.ts,source-kinds.ts,fixtures.ts}` and their tests and stories
- `src/components/setup/connections/{source-kinds.ts,sources.ts,impact.ts,fixtures.ts}` and their tests
- `src/lib/usage/{releases,delete-guard,contracts,environments}.ts` and their tests
- The stories and fixtures of Task 8
- `e2e/scenarios/*/scenario.yaml` of Task 9, `e2e/scenarios/{cluster-create,environments}.spec.ts`
- `docs/fleet-manager/{create-a-cluster,cluster-page,environments,presets-and-releases,platform-and-connections,install}.md`
- Generated, from their make targets only: `e2e/scenarios/*/*.yaml` except `scenario.yaml` and `observe.yaml` (`make fleet-scenarios`), `docs/fleet-manager/images/*.png` (`make fleet-docs-screenshots`). `make fleet-generate` must leave no diff.

#### Task 1: The neutral module of the class state

Files (10):
- Create: `src/lib/serverclass/state.ts`, `src/lib/serverclass/state.test.ts`
- Modify: `src/lib/databaseservers/classes.ts`, `classes.test.ts`, `class-view.ts`, `class-view.test.ts`, `src/lib/policy/builtins.ts`, `src/components/cluster/requests.ts`, `src/components/setup/environments/references-section.tsx`, `src/lib/policy/isomorphic.test.ts`

Produces, in `@/lib/serverclass/state`:

```ts
export type ServerClass = DatabaseServerClass | SearchServerClass;
export type ClassState = { accepted: boolean; text: string };
export const NOT_ACCEPTED_TEXT: string; // unchanged value
export const MISSING_CLASS_TEXT: string; // unchanged value
export function classState(cls: Pick<ServerClass, "status"> | undefined): ClassState;
```

Steps:
- [ ] Move the `classState` cases of `classes.test.ts` to `state.test.ts` with each case kept, and add `classState of a SearchServerClass reads its Accepted condition` (Accepted False with message `Size offer "x": ...` gives `{accepted: false, text: <message>}`, a typed `SearchServerClass` fixture). Add `"@/lib/serverclass/state"` to the list of `isomorphic.test.ts`.
- [ ] Run the bounded fleet test line for `src/lib/serverclass/`: it fails, the module does not exist.
- [ ] Create the module with the header comment `// This module runs in the browser and on the server.`, delete the moved exports from `classes.ts`, and change each import. The GoDoc-style comment of `ClassState` says "a server class", not "a DatabaseServerClass".
- [ ] Run the bounded fleet test line for `src/lib/`, then the bounded fleet lint line: pass.
- [ ] Commit `refactor(fleet-manager): share the state of a server class between both kinds (#1312)`.

#### Task 2: Class choices, size offers, and policy texts of both kinds

Files (3): Modify `src/lib/policy/builtins.ts`, `src/lib/policy/allowed.ts` (comment only). Test: `src/lib/policy/builtins.test.ts`.

Consumes: `classState`, `ServerClass` (Task 1).

Steps:
- [ ] Replace the S3 test "search-server offers the classes of spec.searchServerClasses" (the ruling changes its intent: a class with no loaded object is not offered) and add, each through `builtinOption` with the policy of `search-server` that has `class` and `overrides` claim-editable:
  - `search-server offers the loaded classes of spec.searchServerClasses in list order`: list `[large, eck]`, objects `eck` and `large` (each Accepted True) give choices `large`, `eck`, each with facts `Controller camunda.io/eck`, `State Accepted`.
  - `search-server leaves out a listed class with no loaded object`: list `[eck, gone]`, objects `eck` give only `eck`.
  - `search-server without an Environment offers every loaded class by name`: objects `large`, `eck` give `eck`, `large`.
  - `search-server is disabled when no listed class is loaded`: list `[gone]` gives `disabledReason` `No SearchServerClass is offered`.
  - `search-server gets the size offers of SearchServerClass`: class `eck` with offers `small` and `large` gives `serverSize.classParameter` `class`, `serverSize.offers` `{eck: [small, large]}` with their sizes, `covers` `["size", "instances", "storageSize"]`, `retention` false.
  - `database-server reads no size offer of a SearchServerClass`: a `SearchServerClass` and a `DatabaseServerClass` of the same name give the database offers only.
- [ ] Run the bounded fleet test line for `src/lib/policy/`: the new cases fail.
- [ ] Implement: `presetItems(..., classFacts)` for `SearchServerClass`, delete `listedItems`, and give `serverSizeOf` the class parameter and the objects of its kind. Rewrite the comment of `builtinOption` to the one rule for both class kinds, and each comment of `allowed.ts` that says otherwise. No text of a refusal changes.
- [ ] Run the same line: pass. The tests of the option `elasticsearch` pass unchanged. Then the bounded fleet lint line.
- [ ] Commit `feat(fleet-manager): offer search server classes and their sizes as database classes are (#1312)`.

#### Task 3: The create flow loads SearchServerClass and checks the claim name

Files (10):
- Modify: `src/app/fleet/clusters/new/load.ts`, `src/components/create/cluster-create-flow.tsx`, `src/lib/claims/names.ts`, `src/lib/clusters/storage.ts`, `src/lib/drafts/checks.ts`
- Test: `src/app/fleet/clusters/new/load.test.ts`, `src/components/create/cluster-create-flow.test.tsx`, `src/lib/claims/names.test.ts`, `src/lib/clusters/storage.test.ts`, `src/lib/drafts/flows.test.ts`

Produces:
- `ClusterCreateData.searchServerClasses: Resource<"SearchServerClass">[]`, the live source `SearchServerClass` (every namespace), and `objects.SearchServerClass` in `cluster-create-flow.tsx`. A failed read blocks the storage step as the other sources do.
- `searchServerNameErrors(claim: string, selections: readonly PluginSelection[]): string[]` and the two constants in `@/lib/claims/names` (table "Decisions of S5"). `storageErrors` appends its result for the claim name of the draft.
- `CLUSTER_KINDS` of `checks.ts` holds `SearchServerClass`, so a missing class is looked up cluster-wide.

Steps:
- [ ] Write the failing tests:
  - `names.test.ts`: `searchServerNameErrors refuses a name over 29 characters with search-server` (30 characters give the exact message with `<claim>-search` and 30), `searchServerNameErrors accepts 29 characters`, `searchServerNameErrors ignores other registrations` (30 characters with `database-server` give none).
  - `storage.test.ts`: `storageErrors refuses a long claim name with search-server`.
  - `flows.test.ts`: a request of `search-server` that names a class absent from the loaded objects gives the missing-object error of a cluster-scoped kind, not one of the claim namespace.
  - `load.test.ts`: the snapshot holds `searchServerClasses`, and a failed read gives `[]` and a `readErrors` entry of kind `SearchServerClass`.
  - `cluster-create-flow.test.tsx`: `offers every loaded SearchServerClass without an Environment` (two classes, no Environment: both radios), `the storage step blocks Next for a 30-character claim name with search-server` (the message is shown, Next does not leave the step).
- [ ] Run the bounded fleet test line for these files: they fail.
- [ ] Implement.
- [ ] Run the same line: pass. Then the bounded fleet lint line.
- [ ] Commit `feat(fleet-manager): create a cluster on a search server class (#1312)`.

#### Task 4: The cluster page shows the SearchServer of a request

Files (9):
- Modify: `src/app/fleet/clusters/[namespace]/[name]/load.ts`, `src/components/cluster/{cluster-view.tsx,requests.ts,builtin-storage.tsx,builtin-storage.stories.tsx}`
- Test: `load.test.ts` next to the load, `src/components/cluster/{cluster-view.test.tsx,requests.test.ts,builtin-storage.test.tsx}`

Consumes: `classState` (Task 1).

Produces:

```ts
export type BuiltinStorage =
  | { kind: "ElasticsearchCluster"; name: string; object?: Resource<"ElasticsearchCluster"> }
  | { kind: "SearchServer"; name: string; object?: Resource<"SearchServer">; serverClass?: Resource<"SearchServerClass"> }
  | { kind: "DatabaseServer"; name: string; object?: Resource<"DatabaseServer">; serverClass?: Resource<"DatabaseServerClass"> };

export type BuiltinStorageObjects = {
  elasticsearchClusters: readonly Resource<"ElasticsearchCluster">[];
  searchServers: readonly Resource<"SearchServer">[];
  searchServerClasses: readonly Resource<"SearchServerClass">[];
  databaseServers: readonly Resource<"DatabaseServer">[];
  databaseServerClasses: readonly Resource<"DatabaseServerClass">[];
};

export function builtinStorageOf(request: Resource<"PluginRequest">, objects: BuiltinStorageObjects): BuiltinStorage | undefined;
```

`ClusterPageData` gains `searchServers` (the namespace) and `searchServerClasses` (cluster-scoped). The view follows both live and passes them to `builtinStorageOf`. `storageFacts` of a `SearchServer` sets `serverClass`, `version`, `snapshotRepository`, `ignoredFields`, `volumes`, `conditions`, and never `reachableFrom`, `parameters`, or `recovery`.

Steps:
- [ ] Write the failing tests:
  - `requests.test.ts`: `builtinStorageOf finds the SearchServer of a request row` (row `SearchServer orders-search` gives the object and the class `eck`), `builtinStorageOf leaves out a SearchServer of another namespace`, `storageFacts of a SearchServer` (status with version `9.4.1`, `snapshotRepository` `orders-search`, one volume of 50Gi, `ignoredFields` `[size.instanceClass]` gives those facts and the class state `Accepted`).
  - `builtin-storage.test.tsx`: `shows the class, version, snapshot repository, and volumes of a SearchServer`, `shows Not known for the class state while SearchServerClass is unread`.
  - `load.test.ts` and `cluster-view.test.tsx`: the page reads `SearchServer` in the namespace and `SearchServerClass` cluster-wide, and the box of the section shows the server.
- [ ] Run the bounded fleet test line for these files: they fail.
- [ ] Implement. Add the stories `SearchServerReady`, `SearchServerClassNotAccepted`, and `SearchServerClassUnread` to `builtin-storage.stories.tsx`, from the same fixtures as the tests.
- [ ] Run the same line: pass. Then the bounded fleet lint line.
- [ ] Commit `feat(fleet-manager): show the SearchServer of built-in search on the cluster page (#1312)`.

#### Task 5: The Environment editor lists search server classes

Files (11):
- Modify: `src/components/setup/environments/{source-kinds.ts,sources.ts,references-section.tsx,draft.ts,settings.ts,fixtures.ts}`
- Test: `src/components/setup/environments/{references-section.test.tsx,draft.test.ts,settings.test.ts,option-settings.test.tsx}`, `src/app/setup/environments/page.test.tsx`

Consumes: `classState`, `ServerClass` (Task 1).

Produces: `EnvironmentSources.searchServerClasses: SearchServerClass[]` and `SOURCE_KINDS.searchServerClasses = "SearchServerClass"`. `classNotes(classes: readonly ServerClass[])`. The part, `specOf`, `choiceKind`, and `choiceMessage` as the table "Decisions of S5" says.

Steps:
- [ ] Write the failing tests:
  - `references-section.test.tsx`: `lists the search server classes and writes spec.searchServerClasses` (check `eck`, the spec gets `["eck"]`), `notes a search server class that is not accepted` (its state text beside it), `says that no search server class exists`.
  - `draft.test.ts`: `specOf drops an empty searchServerClasses and keeps a list`.
  - `settings.test.ts`: `the class of search-server gets choiceKind SearchServerClass`, `choiceMessage of a SearchServerClass names Search server classes` (exact text).
  - `option-settings.test.tsx`: `search-server shows its note while spec.searchServerClasses is empty`, with the exact text of `option-settings.tsx` for `SearchServerClass`.
  - `page.test.tsx`: the snapshot of the page reads `SearchServerClass`.
- [ ] Run the bounded fleet test line for these files: they fail.
- [ ] Implement. Add a `SearchServerClass` list to `fixtures.ts` for the stories that already read the fixtures.
- [ ] Run the same line: pass. Then the bounded fleet lint line.
- [ ] Commit `feat(fleet-manager): let an Environment allow search server classes (#1312)`.

#### Task 6: The release editor and the release users on SearchServer

Files (16):
- Modify: `src/components/setup/releases/{draft.ts,rows.ts,release-settings.tsx,sources.ts,source-kinds.ts,fixtures.ts,release-settings.stories.tsx}`, `src/lib/usage/{releases.ts,delete-guard.ts}`
- Test: `src/components/setup/releases/{draft.test.ts,rows.test.ts,release-settings.test.tsx,sources.test.tsx}`, `src/lib/usage/{releases.test.ts,delete-guard.test.ts}`, `src/app/setup/releases/page.test.tsx`

Produces, in `draft.ts`:

```ts
export function searchServerVersion(spec: CamundaReleaseSpec, engine: SearchEngine): string | undefined;
export function withSearchServerVersion(spec: CamundaReleaseSpec, engine: SearchEngine, version: string): CamundaReleaseSpec;
```

`SearchEngine` is the type of `engine` of the generated `CamundaReleaseSpec`. `specOf` drops an entry whose version is empty and `searchServer` when its list ends up empty. `ReleaseUsageSources`, `ReleaseUsage`, and `ReleasesData` gain `searchServers`, `RELEASE_SOURCE_KINDS.searchServers = "SearchServer"`. `RELEASE_DELETE_KINDS` gains `SearchServer`, the users list `SearchServer <ns>/<name>`. `RELEASE_IN_USE_TEXT`: `Delete is possible when no cluster, Elasticsearch cluster, search server, database server, or claim names this release and no environment allows it.` The `VERSIONS` row `Elasticsearch` reads `searchServerVersion(spec, "elasticsearch")` with users `searchServers` and user `search server`.

Steps:
- [ ] Write the failing tests:
  - `draft.test.ts`: `withSearchServerVersion adds, changes, and empties the entry of an engine`, `specOf drops an empty search server entry and an empty block`, `specOf keeps spec.elasticsearch as the draft has it`, `draftErrors refuses an Elasticsearch version that is no version` (path `spec.searchServer.versions.elasticsearch`), `saveEffects names the search servers whose version changes`.
  - `rows.test.ts`: the column `Elasticsearch` shows the version of the entry, and `usedByText` counts a search server.
  - `release-settings.test.tsx`: `the Elasticsearch version writes spec.searchServer.versions`.
  - `releases.test.ts`, `delete-guard.test.ts`: a `SearchServer` with `releaseRef` counts and blocks the delete with the new text.
- [ ] Run the bounded fleet test line for these files: they fail.
- [ ] Implement. `fixtures.ts` releases carry `searchServer.versions` in place of `spec.elasticsearch`, and the story shows it.
- [ ] Run the same line: pass. Then the bounded fleet lint line.
- [ ] Commit `feat(fleet-manager): edit the search server versions of a release (#1312)`.

#### Task 7: Contracts, connections, and the listed kinds know SearchServer

Files (10):
- Modify: `src/lib/usage/{contracts.ts,environments.ts}`, `src/components/setup/connections/{source-kinds.ts,sources.ts,impact.ts,fixtures.ts}`
- Test: `src/lib/usage/{contracts.test.ts,environments.test.ts}`, `src/components/setup/connections/{impact.test.ts,sources.test.tsx}`

Produces: `ContractUserSources.searchServers: readonly SearchServer[]`. `USER_KINDS.ObjectStorageConfig` gains `SearchServer`. `CONNECTION_SOURCE_KINDS.searchServers = "SearchServer"`. The impact text of `SearchServer` on an `ObjectStorageConfig`: start from the text of `ElasticsearchCluster`, and keep each clause only when `internal/controller/eckserver` and `pkg/components/eck` do it for a changed bucket or identity (read the watches and the keystore code). `EnvironmentListedKind` gains `SearchServerClass`, read from `spec.searchServerClasses`.

Steps:
- [ ] Write the failing tests: `contracts.test.ts` `a SearchServer uses the ObjectStorageConfig of spec.backupStorage.objectStorageRef` (field name in the row), `environments.test.ts` `allowedIn finds a SearchServerClass in spec.searchServerClasses`, `impact.test.ts` the line of a `SearchServer` user, `sources.test.tsx` the page follows `SearchServer`.
- [ ] Run the bounded fleet test line for these files: they fail.
- [ ] Implement.
- [ ] Run the same line: pass. Then the bounded fleet lint line.
- [ ] Commit `feat(fleet-manager): count a SearchServer as a user of its bucket (#1312)`.

#### Task 8: The stories and fixtures of built-in search

Files (about 18): `src/components/create/{cluster-storage-step,cluster-review-step,cluster-attachments-step,cluster-progress}.stories.tsx`, `src/components/fleet/section-cards.stories.tsx`, `src/components/cluster/{selection-settings-editor,delete-cluster-view,attachment-fields,cluster-header}.stories.tsx`, `src/components/cluster/edit/claim-editor.stories.tsx`, `src/components/cluster/request-fixtures.ts`, `src/components/setup/plugins/{about-tab,contract-tab,used-by-tab}.stories.tsx`, `src/components/setup/plugins/fixtures.ts`, `src/components/setup/connections/{users-table,connection-detail}.stories.tsx`, `src/components/fleet-view/fixtures.ts`, and the tests that read a changed fixture.

Behavior: by the rule of the scope check, the default built-in search of each story is `search-server` with a `SearchServer <claim>-search` and the class `eck`. `cluster-storage-step.stories.tsx` gets the story `SearchServerWithSizeOffers` (class with offers `small` and `large`) and `SearchServerLongClaimName` (the error of Task 3). A story that shows the preset choice of `elasticsearch` keeps it and is named for it.

Steps:
- [ ] Change the stories and fixtures. Run the bounded fleet test line: each test that reads a changed fixture passes with no assertion changed beyond a kind, a name, or a registration. List those lines in the report.
- [ ] `grep -rn 'registration: "elasticsearch"\|ElasticsearchCluster' src --include=*.stories.tsx --include=fixtures.ts --include=request-fixtures.ts` lists only the stories and fixtures that the rule keeps for S6. Put the list in the report.
- [ ] Run the bounded fleet lint line, then `make fleet-stories-test`: pass.
- [ ] Commit `test(fleet-manager): show built-in search as a search server in the stories (#1312)`.

#### Task 9: The page scenarios on search-server

Files (11): `e2e/scenarios/{cluster-create,claim-ready,claim-waiting,cluster-es-backups,cluster-one-broker-ready,cluster-rdbms-backups,cluster-ready,release-rollout}/scenario.yaml`, `plane-ready/scenario.yaml` only if it carries `spec.elasticsearch`, `e2e/scenarios/{cluster-create,environments}.spec.ts`. Generated: the other scenario YAML, by `make fleet-scenarios`.

Behavior:
- `cluster-create/scenario.yaml`: seed `SearchServerClass search-small` (controller `camunda.io/eck`, `parametersRef` to `ECKSettings default`, offers `small` = requests cpu 500m memory 1Gi, `large` = requests cpu 2 memory 4Gi). The Environment `apps` gets `searchServerClasses: [eck, search-small]`, `secondary-storage` allows `[search-server, database-server]` with default `search-server`, and the parameters of `search-server` make `class` and `overrides` claim-editable. The seed `ElasticsearchClusterPreset small-es` and `presets.elasticsearchCluster` stay, because `storage-presets.spec.ts` opens that preset until S6. The description names a new search server.
- Each seeded `CamundaRelease`: `spec.searchServer.versions: [{engine: elasticsearch, version: "9.2.4"}]` in place of `spec.elasticsearch`. Each seeded `SearchConfig` endpoint `https://searchserver-sample-es-http:9200`, as `config/samples/core_v1_searchconfig.yaml`.
- `cluster-create.spec.ts`: the test `creates a cluster with a new namespace and a new search server` checks that `New search server` is the default, picks the class `search-small` and the offer `small`, and expects the claim plugins `[{section: "secondary-storage", registration: "search-server", parameters: {class: "search-small", overrides: {size: {resources: {requests: {cpu: "500m", memory: "1Gi"}}}}}}]`. New test `refuses a claim name over 29 characters for a search server`: a 30-character name shows the message of Task 3 on the storage step, and no claim exists after the try. The docShots keep their names.
- `environments.spec.ts`: the test `an allowed built-in option warns at its required class` checks `New search server`, the needs-value text in the group `Class`, and the option note for `SearchServerClass`. Its `checkPage` name stays.

Steps:
- [ ] Change the scenario files and specs. Run the bounded fleet scenarios line and commit its output. The diff of the generated files follows from the seeds only. List any other change in the report.
- [ ] Run `make fleet-scenarios-test`: pass, with each changed spec.
- [ ] Commit `test(fleet-manager): run the page scenarios on the option search-server (#1312)`.

#### Task 10: The fleet manager guide

Files (6): `docs/fleet-manager/{create-a-cluster,cluster-page,environments,presets-and-releases,platform-and-connections,install}.md`

Content, each checked against the code of Tasks 2 to 9:
- `create-a-cluster.md`: the storage step offers `New search server` by default, its classes come from the Environment, and the size offers of the class show as choices. The claim name limit of 29 for a search server, with the message. The caption of `create-cluster-storage-and-access.png` names `New search server`.
- `cluster-page.md`: `New search server` and `New PostgreSQL server` show the class, the version, and the conditions of their server. A search server also shows its snapshot repository and volumes.
- `environments.md`: the part **Search server classes** and `spec.searchServerClasses` in the YAML and the list, with the rule that an empty list allows no class. The sentences about Elasticsearch presets stay until S6.
- `presets-and-releases.md`, release part only: the YAML shows `spec.searchServer.versions`, and search servers name a release. The preset part stays until S6.
- `platform-and-connections.md`: the owner example `SearchServer orders-search`, and search servers in **Used by**.
- `install.md`: the option example is **New search server**.

Steps:
- [ ] Edit the pages: short, for users, outcomes only, no migration text. Run the bounded docs build and docs sentences lines: pass.
- [ ] Review: a fresh reader who has not seen the drafts lists each sentence that states a fact and marks it true or false with a `file:line` of the code. A false sentence is fixed before the commit.
- [ ] Commit `docs(fleet-manager): describe built-in search as a search server (#1312)`.

#### Task 11: Screenshots, scenarios, and every gate

Steps:
- [ ] Run `make fleet-docs-screenshots`. Commit the images that changed. Expected: at least `create-cluster-storage-and-access.png`, `environment-storage-and-access-options.png`, and `release-settings.png` change. No image is added or removed.
- [ ] Run every gate of "Gates before the PR of S5". Each generator leaves `git status --porcelain` empty after its commit.
- [ ] `grep -rn -E 'ElasticsearchCluster|registration: "elasticsearch"|"elasticsearch",' fleet-manager/src fleet-manager/e2e/scenarios/*.ts fleet-manager/e2e/scenarios/*/scenario.yaml docs/fleet-manager` lists only what "Left for S6" names. Put the list in the report.
- [ ] Commit `chore(fleet-manager): regenerate the guide screenshots on search-server (#1312)`.

Wrap-up of S5: whole-branch review, one fix wave, sub-PR `feat(fleet-manager): run built-in search on SearchServer in the fleet manager` with `Towards #1312`. Then the review loop and the merge into the feature branch.

#### Review Focus of S5

1. An Environment that lists a class whose object is not loaded, or whose read failed: the class is not offered, and a failed read blocks the storage step. Task 2 `search-server leaves out a listed class with no loaded object`, Task 3 `load.test.ts`.
2. A claim name of 30 characters with `search-server`: the create flow stops at the storage step with the handler wording, never a claim that the handler refuses. Task 3 and the scenario test of Task 9.
3. A size offer of a `SearchServerClass` and a `DatabaseServerClass` of the same name: each option reads only the offers of its own kind. Task 2 `database-server reads no size offer of a SearchServerClass`.
4. A release saved in the editor that carries `spec.elasticsearch`: the save keeps it as it is, and only the search server entry changes. Task 6 `specOf keeps spec.elasticsearch as the draft has it`.
5. The option note of `search-server` in the Environment editor with an empty `searchServerClasses`: shown. Task 5 `option-settings.test.tsx` and the scenario test of Task 9.

#### Gates before the PR of S5

`make setup-envtest`, `go test ./...`, `go -C api test ./...`, `go -C conformance test ./...`, `make lint`, `make lint-renovate`, `make manifests generate` (then `git status --porcelain config api pkg/images` is empty), `make api-docs`, `make merge-fixtures`, `make claimpolicy-fixtures`, `make test-version-stamp`, `go vet -tags=e2e ./test/e2e/`, `mkdocs build --strict`, `make docs-sentences`, `make fleet-lint`, `make fleet-test`, `make fleet-build`, `make fleet-generate` (no diff), `make fleet-app-test`, `make fleet-stories-test`, `make fleet-scenarios`, `make fleet-scenarios-test`, and `make fleet-docs-screenshots` (Task 11). S5 changes no Go code, so the Go gates must pass unchanged. Each one by its bounded line.

#### PR notes of S5

- No file under `api/`, no Go code, no `PROJECT` edit. Generated files: the page scenario outputs and the guide screenshots, each from its make target.
- The option `elasticsearch` and the preset pages keep working until S6 removes them with the kinds.
- One behavior for class choices: the object list decides, for both kinds. Name the S3 test whose intent changed by that ruling.
- The changed assertion lines of Task 8 and the grep lists of Tasks 8 and 11.
- Left for S6: the option `elasticsearch` in `BUILTIN_OPTIONS` with the source `ElasticsearchClusterPreset`, `elasticsearchFacts`, the preset branch of `bucketNote` and `presetOf`, the load of `ElasticsearchClusterPreset` in the create flow, the `ElasticsearchCluster` branch of `BuiltinStorage` and its stories, `elasticsearchClusters` in the release, connection, and contract users and in `RELEASE_IN_USE_TEXT`, `ElasticsearchClusterPreset` in `CLUSTER_KINDS`, `EnvironmentListedKind`, and `PRESET_DELETE_KINDS`, the Presets checklist part of Elasticsearch in the Environment editor, `presets.elasticsearchCluster` and `small-es` of the `cluster-create` scenario, `spec.elasticsearch` in the `BLOCKS` of the release draft, the presets pages with `presets.spec.ts`, `storage-presets.spec.ts`, `preset-create-elasticsearch.png`, and the preset part of `presets-and-releases.md`, `src/lib/merge`, `test/merge`, `test/k8s/presets.test.ts`, the old entries of `kinds.ts` and the chart clusterrole, `plugins.spec.ts` "8 healthy" to 7, and the tests that pin the behavior of the option `elasticsearch` (`src/lib/session/cluster.test.ts`, `src/components/cluster/edit/cluster-edit.test.tsx`, `src/lib/claims/deletion.test.ts`, the `elasticsearch` cases of `builtins.test.ts`).
- Left for part 3 (#1313): the backup and restore kinds in `backups.spec.ts`, the Backups tab, and `docs/fleet-manager/backups.md`.
- Left for part 4 (#1314): the pages of `SearchServerClass` and the `ECKSettings` editor with their nav entries, and with them the class page helpers that stay in `@/lib/databaseservers/classes` (`serversOfClass`, `classesOfSettings`, `CLASSES_HREF`, `settingsHref`, `KNOWN_SETTINGS_*`).

#### Open decisions of S5

1. **The presets pages.** The table removes the Elasticsearch preset from the presets pages in S5. Options: (a) remove it here: `PRESET_KINDS`, the sources, rows, impact, inheriting, and merge-rule branches, two page specs, one screenshot, and a docs part, (b) leave the pages to S6, which deletes the kind. Recommendation (b): the kind and its controller work until S6, removing the UI deletes code that S6 owns, and no flow of S5 offers the preset by default. The tasks assume (b).
2. **The claim name check.** Options: (a) an error on the storage step that blocks Next, (b) a warning that lets the claim through, (c) both, error only on submit. Recommendation (a): the handler refuses the request at once, so a claim that passes is a cluster that never gets storage. The tasks assume (a). The claim editor of the cluster page shows the refusal of the request, as today, when a claim of a long name moves to `search-server`.
3. **`spec.elasticsearch` in the release editor.** Options: (a) hide it and keep it as the release has it, (b) show both fields until S6, (c) write the version to both. Recommendation (a): one field for one meaning, no migration code, and S6 removes the field with no editor change. The tasks assume (a).
4. **A page scenario of the builtin storage view.** Options: (a) a scenario with a `search-server` claim whose `SearchServer` reconciles on envtest (no ECK, so it reports `ECKNotInstalled`), (b) the stories and the component tests of Task 4 only. Recommendation (b): the database view has no page scenario either, and (a) changes many generated files for a view that the stories already show. The tasks assume (b).

---

### S6: remove ElasticsearchCluster and its preset

Branch `refactor/neutral-search-server--remove` off `feat/neutral-search-server` after the fleet sub-PR (S5) merged. Worktree `.claude/worktrees/neutral-search-server--remove`. PR body `Towards #1312`. PR title `refactor(searchserver): remove ElasticsearchCluster and ElasticsearchClusterPreset`. Type `refactor`, not `feat` or `chore`: S1 to S5 shipped the behavior that replaces the old kinds, and S6 deletes the old path that no default flow uses any more. `chore(api)` of #178 removed a kind with no replacement. See Open decision 1. Run the tasks in order with `superpowers:subagent-driven-development`. The global constraints of 2b bind every task.

Written from the worktree at 21af1e6a8, before S5 merged. S5 changes about 80 files under `fleet-manager/` and `docs/fleet-manager/`. Its "Left for S6" list (PR notes of S5) is the input of Tasks 3 and 4, and each of those tasks starts with a grep on the real base.

Before each task: load `how-we-write-go` (Go), `feature-dev-workflow:testing-a-feature` (a test changes or goes), and `feature-dev-workflow:writing-code-comments`. Load `writing-operator-docs` for a page under `docs/` or a field description, `ocf:structuring-operators` for Task 5, and `simple-english:simple-english` for the PR body. Run each heavy command by the line of its gate in `docs/superpowers/plans/2026-12-13-part-2b-rules.md`. A gate with no line there (`make fleet-app-test`, `make fleet-stories-test`, `make fleet-scenarios-test`, `make fleet-docs-screenshots`, `make helm-generate`, `make helm-verify`, `make lint-renovate`, `make test-version-stamp`) runs under the same wrapper with no `--memory` option. Run `make setup-envtest` once per worktree.

#### Scope check

Walked against the table, the checkpoint (sections "Align now" and "S6 inputs beyond its list"), the S2 inputs (section "Handoffs to S6" and the two GoDoc proposals), the "Left for S6" lists of S3, S4, and S5, and a grep of the worktree at 21af1e6a8 for `ElasticsearchCluster`, `elasticsearchcluster`, `elasticsearch-cluster`, `elasticsearchClusters`, `spec.elasticsearch`, `presets.elasticsearchCluster`, and the registration `elasticsearch`:

- Rulings: no migration, conversion, upgrade text, or deprecation step. The kinds are deleted outright. Generated files change only through their make targets. `kubectl apply -k config/samples/` still works. No organizing label in an identifier or a comment.
- Rule for a test: a test that uses an old object as a generic sample moves to a kind that stays, with the same assertions. A test that pins a behavior that only the old kind, the preset, or the option `elasticsearch` has goes, and the commit body names the behavior that goes with it. A test of the same behavior on the new kind already exists where the task says so.
- Correction of the brief: seven registrations remain, but `search-server` is not the only one of `secondary-storage` (`database-server`, `existing-search`, and `existing-database` are there too). It is the only `Default` of that section, which `TestRegistrationsHaveOneDefaultPerSection` already pins.
- Correction of the checkpoint: `docs/index.md` does not say "eight built-in registrations". Only `docs/crds/pluginregistration.md:33,56,58` does.
- Out of date in the table: the condition constants and `ReasonECKNotInstalled` already exist in `api/v1/searchserver_types.go` (S2), and the links from `environment.md` to `searchserverclass.md` exist (`environment.md:148,296`). The `searchengine` allow list still holds the two old directories.
- Already moved by S3 and S4: the conformance schema copy, the claim e2e suites, `test/e2e/e2e_test.go`, every e2e suite that created the old kind, `config/example`, `hack/exampleversions`, the e2e label.

Stays, each with its reason (beyond the engine name `elasticsearch` of `SearchEngine`, `pkg/searchengine`, ECK, `SearchConfig`, and the backup and restore kinds with their controllers):

- `itBacksUpTheElasticsearchCluster` and `itRestoresTheElasticsearchCluster` in `test/e2e/{backup,restore,camundacluster,upgrade}_test.go`: the checkpoint left them for part 3, which renames the backup kinds.
- `status.storageSizes.elasticsearch` of `LogicalBackupElasticsearch` and `pkg/logicalbackup/sizes.go`: part 3.
- The condition `ElasticsearchReady`, `pkg/wrappers/eckelasticsearch`, `pkg/esadmin`, `camundaversion.ESFloor` and `Facts.Elasticsearch`: they name the engine or the ECK resource, not the old kind.
- `ELASTICSEARCH_VERSION` of `test/e2e/matrix/*.env`, Renovate, `hack/imagestable`, and the marker of `hack/exampleversions`. `scenarioElasticsearchVersion` of `hack/fleetscenarios`. The job suffix ` elasticsearch` of `test-e2e.yml`. They are versions and jobs of the engine.
- The label value `camunda.io/component: elasticsearch` and `elasticsearch-exporter`: the components of a server of the class `eck`.
- `SuffixSearchServerAccount = "-es"`: the account of the search server (checkpoint: deliberate). Only `SuffixElasticsearchAccount` goes.
- `docs/crds/searchconfig.md:17`: the `spec.elasticsearch` of that sentence is a block of the old `SecondaryStorageConfig`, not of the release.
- The Backups tab and `backups.spec.ts` of the fleet manager: part 3.
- `docs/superpowers/**`: gitignored planning files.

#### Files S6 owns

The whole tree: S6 is the last sub-PR before the integration PR, and nothing runs next to it.

- Delete (Go, about 90 files with goldens): `internal/controller/elasticsearchcluster/**` (with `withouteck/`), `pkg/components/elasticsearchcluster/**`, `pkg/wrappers/elasticsearchcluster/**`, `internal/controller/plugins/builtin/elasticsearch/**`, `internal/controller/plugins/builtin/elasticsearch_controller_test.go`, `test/fixtures/merge/elasticsearchcluster/**`, `api/providers/v1/{elasticsearchcluster_types.go,elasticsearchclusterpreset_types.go,conditiontypes_test.go}`.
- Delete (manifests): `config/crd/bases/providers.camunda.io_{elasticsearchclusters,elasticsearchclusterpresets}.yaml` (by `make manifests`), `config/rbac/providers_elasticsearchcluster{,preset}_{admin,editor,viewer}_role.yaml` (6), `config/samples/providers_v1_elasticsearchcluster{,preset}.yaml`.
- Delete (docs): `docs/crds/elasticsearchcluster.md`, `docs/crds/elasticsearchclusterpreset.md`, `docs/fleet-manager/images/preset-create-elasticsearch.png` (by `make fleet-docs-screenshots`).
- Hand edit: `PROJECT` (the two `resource:` blocks at lines 237-252), `config/{crd,rbac,samples}/kustomization.yaml`, `mkdocs.yml:127-128`.
- Generated: `api/**/zz_generated.deepcopy.go`, `config/crd/bases/*`, `config/rbac/role.yaml`, `docs/crds/api-reference.md`, `fleet-manager/src/generated/**` (the two CRD type files go), `fleet-manager/e2e/scenarios/*/*.yaml` except `scenario.yaml` and `observe.yaml`, `test/fixtures/claimpolicy/**` results, `docs/fleet-manager/images/*.png`.

#### Task 1: The ECK settings types and the server reasons move to the files that stay

Files (9):
- Modify: `api/providers/v1/elasticsearchcluster_types.go` (cut `SecureSettingEntry`, `SecureSettingsSource`, `ExporterSpec`, `MonitoringSpec`), `api/providers/v1/ecksettings_types.go` (paste them after `ECKSettingsSpec`), `api/v1/databaseserver_types.go:143-164` and `api/v1/server_conditions.go` (move `ReasonClassNotAccepted`, `ReasonSizeFormMissing`, `ReasonStorageSizeMissing`, `ReasonEngineNotServed`; `ReasonBackupStorageMissing` stays), `test/e2e/searchserver_test.go:58-60` (delete the dead `esResource`, and the comment names only `eckResource`)
- Generated: `api/providers/v1/zz_generated.deepcopy.go` (order only), `docs/crds/api-reference.md` and `config/crd/bases/providers.camunda.io_ecksettings.yaml` if a type comment changes

Behavior: no Go name, JSON field, or constant value changes. The GoDoc of the moved types names a server, not "the ElasticsearchCluster": `SecretName` is "in the namespace of the SearchServer that loads it", `MonitoringSpec` groups the Prometheus scraping of "the servers of the settings". The block of moved reasons keeps its comment "The reasons of a DatabaseServer and a SearchServer that each class controller reports." The rename of the two Go types is Task 6 (Open decision 2), because the old packages still name them.

Steps:
- [ ] Move the code. Run the bounded api tests line: `TestComponentConditionTypesKeepTheirStoredStrings` of `api/v1` and the reason assertions pass unchanged.
- [ ] Run the bounded generators, api docs, and fleet generate lines. `git status --porcelain fleet-manager/src/generated` shows no change to `conditions.ts` (reasons are not condition types). List any description diff in the report.
- [ ] Run the bounded test line for `./pkg/components/eck/... ./internal/controller/eckclass/... ./internal/controller/eckserver/...`, the bounded e2e compile line, and the bounded lint line.
- [ ] Commit `refactor(api): keep the ECK settings types and the server reasons in the files that stay (#1312)`.

#### Task 2: The option elasticsearch, its policy, and its Environment list go

Files (about 45):
- Delete: `internal/controller/plugins/builtin/elasticsearch/**` (handler, 4 goldens), `internal/controller/plugins/builtin/elasticsearch_controller_test.go`, `test/fixtures/claimpolicy/check-allowed/{storage-preset-listed-passes,storage-preset-not-listed,storage-preset-in-use-passes,storage-preset-without-a-list,no-environment-allows-every-elasticsearch-preset}.json`
- Rename and edit: the seven generic preset cases become class cases of `search-server` (Open decision 3 for the name): `storage-preset-change-is-checked` → `search-server-class-change-is-checked`, `storage-preset-name-that-is-no-choice` → `search-server-class-name-that-is-no-choice`, `storage-preset-of-a-choice-not-listed` → `search-server-class-of-a-choice-not-listed`, `storage-preset-of-another-registration-is-not-in-use` → `search-server-class-of-another-registration-is-not-in-use`, `storage-preset-that-is-not-a-string-passes` → `search-server-class-that-is-not-a-string-passes`, `storage-selection-without-a-preset-passes` → `search-server-selection-without-a-class-passes`, `registration-not-allowed-before-storage-preset` → `registration-not-allowed-before-its-class`. Each keeps its `name` sentence with "preset" changed to "class", and its expected outcome.
- Modify: `internal/pluginstartup/{names.go,schemas.go,registrations.go}` and tests `{writer_test.go,writer_unit_test.go,objects_test.go}`, `internal/reconcilers/setup_test.go:53`, `internal/controller/plugins/builtin/{handlers.go,controller.go,adapter/handler.go}` and tests `{handlers_test.go,live_test.go,claim_test.go,fixtures_test.go,postgresql_envtest_test.go,searchserver_envtest_test.go}`, `pkg/claimpolicy/{allowed.go,allowed_test.go}`, `pkg/components/camundaclusterclaim/{input.go,names.go}` and tests `{fixtures_test.go,names_test.go}`, `internal/controller/fleet/camundaclusterclaim/controller.go` and tests `{fixtures_test.go,controller_test.go,changes_test.go,precheck_test.go}`, `internal/controller/fleet/environment/{references.go,controller.go}` and tests `{references_test.go,controller_test.go,fixtures_test.go}`, `internal/controller/conformance/imports_test.go` (drop `internal/controller/plugins/builtin/elasticsearch` from `eckPackagesOfTheOldKind`), `fleet-manager/e2e/scenarios/plugins.spec.ts:32`
- Generated: `config/rbac/role.yaml`, the claim policy results, `fleet-manager/e2e/scenarios/*/objects.yaml`

Symbols that go: `RegistrationElasticsearch`, `BackingSuffixElasticsearch`, `SuffixElasticsearchAccount`, `elasticsearchParameters` (schema), `elasticsearch.Handler`, `adapter.KindElasticsearchCluster`, the serve resource name `elasticsearch` and the marker `providers.camunda.io` `elasticsearchclusters` of the built-in controller, `Owns(&providersv1.ElasticsearchCluster{})`, `registrationElasticsearch` and `elasticsearchPresets` of `pkg/claimpolicy`, `BuiltinStorage.{ElasticsearchRegistration,ElasticsearchSuffix,ElasticsearchAccountSuffix}`, `kindElasticsearchPreset`, its lookup object, its watch, and its marker `elasticsearchclusterpresets` in the Environment controller. `spec.presets.elasticsearchCluster` stays in the API until Task 6 and nothing reads it.

Tests that move, assertions unchanged:
- `TestElasticsearchRefusesParameterNamesInAnotherCase` → `TestSearchServerRefusesParameterNamesInAnotherCase` with `{"class":"eck","releaseRef":"approved",...}`: one case for each of the five keys in another case, at the same depth (top level `releaseref`, top level `Overrides`, `overrides.Instances`, a key under `overrides.size`, a second key under `overrides.size`). Each refusal names the key.
- `TestElasticsearchOrphanReadsTheClusterWithoutTheCache` → `TestSearchServerOrphanReadsTheServerWithoutTheCache` with `searchserver.Handler{}` and a stored `SearchServer orders-search`.
- `live_test.go`: the live objects are `SearchServer` (`orders-search`, `gone-search`) and, for the cluster-scoped read, a `SearchServerClass small` whose stored `spec.sizes` holds one offer (the field that proves the stored copy was read). `storedCluster` becomes `storedServer` with `spec.storage.size`.
- `claim_test.go`: the spec "creates a cluster with spec.storage.search for a claim on elasticsearch" goes, because "... on search-server" exists next to it. The Environment of `createClaimFixtures` drops the preset list and lists the class.
- `internal/controller/fleet/camundaclusterclaim`: `elasticsearchEnvironment(listed...)` → `searchServerEnvironment(listed...)` (allows `search-server`, `searchServerClasses: listed`, `class` claim-editable), `elasticsearchSelection(preset)` → `searchServerSelection(class)`. The fake plugin of `fixtures_test.go:163` serves `search-server`. The spec "keeps an Elasticsearch preset that the Environment drops, and refuses a change to another one" → "keeps a search server class that the Environment drops, and refuses a change to another one", message `SearchServerClass "large" is not in spec.searchServerClasses`, and the request keeps `"class":"small"`. The precheck entry the same, with that message. `controller_test.go:87,273` read `RegistrationSearchServer`.
- `internal/controller/fleet/environment`: `references_test.go` lists `SearchServerClasses: [es-small]` in place of the preset, expected `{kindSearchServerClass, "es-small"}` after the database class. The DescribeTable entry "an Elasticsearch preset" goes (the entry "a search server class" pins the same behavior). `newElasticsearchPreset` goes.
- `internal/pluginstartup/writer_test.go`: the list of names loses `elasticsearch`. The entry `Entry("elasticsearch", ...)` goes. The two specs that read back the registration `elasticsearch` (lines 222, 232) read `search-server`. `writer_unit_test.go:71` and `objects_test.go:91` the same.
- `internal/reconcilers/setup_test.go:53` waits for `RegistrationSearchServer`.
- `pkg/components/camundaclusterclaim`: the cases of `TestAdditionalServiceAccounts` that name the old option go: "Elasticsearch" and the three-section case become "a search server and a database server" `[orders-search-es orders-pg-postgres]`.
- `plugins.spec.ts:32`: `7 healthy, 0 not healthy`.
- The three request helpers with a claim edit (`postgresql_envtest_test.go:231`, `searchserver_envtest_test.go:228`, and the deleted one) become one `newClaimRequest(registration, claim, params string, policy pluginsv1alpha1.DeletionPolicy, edits ...func(*pluginsv1alpha1.PluginRequest)) *pluginsv1alpha1.PluginRequest` in `fixtures_test.go` (checkpoint: helper copy).

Deleted with their behavior (one line each in the commit body): the handler of `elasticsearch` (preset merge of the request, the `-es-es` account), the preset choice list and its refusal message, the Environment reference check of `presets.elasticsearchCluster`, the account of the old option in the list of a claim.

Steps:
- [ ] Change the tests first: move the cases above, delete the ones that go, and apply Open decision 3 to the free registration names. Run the bounded test lines for `./internal/pluginstartup/... ./internal/controller/plugins/builtin/... ./pkg/claimpolicy/ ./pkg/components/camundaclusterclaim/ ./internal/controller/fleet/... ./internal/reconcilers/...`: the moved tests pass on the code that still has the option, which proves that they test the kind that stays.
- [ ] Delete and change the code. Run the bounded generators line: `git status --porcelain config` shows only `config/rbac/role.yaml`, without `elasticsearchclusters` for the built-in controller and without `elasticsearchclusterpresets` for the Environment controller (the old controller still holds its own rules).
- [ ] Run the bounded claim policy fixtures line. Check the results: each moved case has the outcome of its old file, and the refusals name `SearchServerClass` and `spec.searchServerClasses`.
- [ ] Run the same test lines: pass. `TestManagerRoleGrantsServeOnEachServedRegistration` and `TestEveryBuiltinChoiceParameterHasAList` pass.
- [ ] Run the bounded fleet scenarios line and commit its output: each `objects.yaml` loses the registration `elasticsearch`, nothing else. Change `plugins.spec.ts`. Run the bounded fleet test line (the shared check-allowed fixtures) and `make fleet-scenarios-test`.
- [ ] Run the bounded lint line and the bounded conformance tests line.
- [ ] Commit `refactor(builtin): remove the option elasticsearch and its preset list (#1312)`, and `chore(fleet-manager): regenerate the page scenarios without the option elasticsearch (#1312)`.

#### Task 3: The fleet manager stops offering and showing the old kind

Files (about 50, all under `fleet-manager/` unless named): each item of the "Left for S6" list of S5 that is not a presets page, the merge, or the field schema:
- `src/lib/policy/builtins.ts` (`BUILTIN_OPTIONS.elasticsearch`, the source `ElasticsearchClusterPreset`, `elasticsearchFacts`, the preset branch of `bucketNote` and `presetOf`), `src/lib/policy/allowed.ts` (the preset choice kind), and their tests
- `src/app/fleet/clusters/new/load.ts`, `src/components/create/cluster-create-flow.tsx` (the load of `ElasticsearchClusterPreset`), `src/app/fleet/clusters/[namespace]/[name]/load.ts`, `src/components/cluster/{requests.ts,builtin-storage.tsx,builtin-storage.stories.tsx,cluster-view.tsx}` (the `ElasticsearchCluster` member of `BuiltinStorage` and `BuiltinStorageObjects.elasticsearchClusters`), `src/lib/clusters/{storage,attachments}.ts`, `src/lib/drafts/checks.ts` (`CLUSTER_KINDS`)
- `src/components/setup/releases/{draft,rows,sources,source-kinds}.ts` (`spec.elasticsearch` in `BLOCKS`, `elasticsearchClusters`), `src/lib/usage/{releases,delete-guard,contracts,environments}.ts` (`elasticsearchClusters`, `RELEASE_IN_USE_TEXT`, `USER_KINDS`, `EnvironmentListedKind`), `src/components/setup/connections/{source-kinds,sources,impact,fixtures}.ts`
- `src/components/setup/environments/{source-kinds,sources,settings,draft}.ts`, `{option-settings,impact-line,references-section}.tsx` (the Elasticsearch part of the Presets checklist)
- The stories and fixtures that S5 kept for the old option, and the tests that pin its behavior: `src/lib/session/cluster.test.ts`, `src/components/cluster/edit/cluster-edit.test.tsx`, `src/lib/claims/deletion.test.ts`, the `elasticsearch` cases of `builtins.test.ts`
- `docs/fleet-manager/environments.md` (the sentences about Elasticsearch presets)

Behavior and texts:
- `RELEASE_IN_USE_TEXT`: `Delete is possible when no cluster, search server, database server, or claim names this release and no environment allows it.`
- The release editor drops `spec.elasticsearch` from `BLOCKS`. The S5 test `specOf keeps spec.elasticsearch as the draft has it` goes with that behavior: Task 6 removes the field from the API.
- A test that uses an `ElasticsearchCluster` as a generic user, owner, or row (for example a connection user, a used-by row, a contract user) moves to a `SearchServer` with the same assertions. A test that pins the preset choice, "From the preset", or the preset refusal goes.

Steps:
- [ ] `grep -rn -E 'ElasticsearchCluster|elasticsearchClusters|registration: "elasticsearch"|"elasticsearch",|spec\.elasticsearch' fleet-manager/src fleet-manager/e2e docs/fleet-manager` on the base. Sort each hit into this task, Task 4 (presets pages, merge, field schema, kinds, chart), or "Stays" (the engine value). Put the list in the report.
- [ ] Change the tests by the rule. Run the bounded fleet test line for the changed files: the moved ones pass on the old code, the deleted ones are gone. List each changed assertion line (a kind, a name, or a registration only).
- [ ] Remove the code. Run the bounded fleet test, fleet lint, and fleet build lines: pass.
- [ ] Edit `environments.md`. Run the bounded docs build and docs sentences lines.
- [ ] Run `make fleet-stories-test` and `make fleet-app-test`.
- [ ] Commit `refactor(fleet-manager): stop offering and showing ElasticsearchCluster (#1312)`.

#### Task 4: The Elasticsearch preset pages, its merge, its field schema, and its kinds go from the fleet manager

Files (about 50):
- `src/components/setup/presets/{kinds,source-kinds,sources,rows,impact,inheriting,merge-rules,fixtures}.ts`, `preset-editor.tsx`, and their tests and stories (`PRESET_KINDS` loses `elasticsearch`, so `/setup/presets/elasticsearch/...` is not a page), `src/app/setup/presets/{actions,load}.ts` and tests, `src/lib/usage/presets.ts` and test (`PresetKind`, `PRESET_DELETE_KINDS`, `elasticsearchClusters`)
- `src/lib/merge/{storage.ts,storage.test.ts}` (delete), `src/lib/merge/index.ts` (export of `mergeElasticsearch`), `src/lib/merge/engine.ts:2` (comment names `pkg/components/camundacluster` only), `src/lib/merge/managers.test.ts:664,674` (the manager string moves to `SearchServer/statefulset/<uid>`, generic sample), `test/merge/{fixtures.ts,fixtures.test.ts}` (`MergeKind` is `"camundacluster"`, the loader cases that used `elasticsearchcluster` as a sample move to `camundacluster`, the case "a elasticsearchcluster case must not have a release" goes with the rule), `test/k8s/presets.test.ts` (the Elasticsearch preset case goes)
- `src/lib/fields/{schema.ts,types.ts}` and tests (the root and group `elasticsearch`), `hack/tsfielddocs/{schema.go,schema_test.go,main.go}` (the schema root of the preset; the test fixture CRD of the preset moves to the claim CRD with the same error cases), `src/generated/fieldschema.ts` (by `make fleet-generate`)
- `src/lib/k8s/kinds.ts` (the two old entries and imports), `deploy/chart/clusterrole.yaml` (the write grant `elasticsearchclusterpresets` and the read of `elasticsearchclusters`), `hack/fleetchart/rules.go:40` and its tests
- `e2e/scenarios/presets.spec.ts` (the Elasticsearch parts, the docShot `preset-create-elasticsearch`), `e2e/scenarios/storage-presets.spec.ts` (delete), `e2e/scenarios/cluster-create/scenario.yaml` (the seed `ElasticsearchClusterPreset small-es` and `presets.elasticsearchCluster` go)
- `docs/fleet-manager/presets-and-releases.md` (the table row, the image, and the sentences of the Elasticsearch preset)

Deleted with their behavior: the editor, list, detail, impact, inheriting view, and merge rules of an Elasticsearch preset, the client-side merge of a preset and a cluster, and the check that an Elasticsearch merge case has no release.

Steps:
- [ ] Change the tests by the rule of Task 3. Run the bounded fleet test line for the changed files.
- [ ] Remove the code. Change `hack/tsfielddocs` and its test, then run the bounded test line for `./hack/tsfielddocs/ ./hack/fleetchart/` and the bounded fleet generate line: only `fieldschema.ts` (root `elasticsearch` gone) and nothing in `src/generated/crds` changes, because the CRDs still exist.
- [ ] Run the bounded fleet scenarios line: the `cluster-create` outputs lose the preset. Commit them.
- [ ] Run the bounded fleet lint, fleet test, and fleet build lines, `make fleet-app-test`, `make fleet-stories-test`, and `make fleet-scenarios-test`: pass.
- [ ] Run `make fleet-docs-screenshots`: `preset-create-elasticsearch.png` goes, no other image changes. Edit `presets-and-releases.md`. Run the bounded docs build and docs sentences lines and the bounded fleet test line (the guide pages and the images agree).
- [ ] Commit `refactor(fleet-manager): remove the Elasticsearch preset pages and its merge (#1312)`, and `chore(fleet-manager): regenerate the scenarios and the screenshots without the Elasticsearch preset (#1312)`.

#### Task 5: The controller, the component, the wrapper, and the merge fixtures go

Files (about 95, mostly deletions):
- Delete: `internal/controller/elasticsearchcluster/**`, `pkg/components/elasticsearchcluster/**`, `pkg/wrappers/elasticsearchcluster/**`, `test/fixtures/merge/elasticsearchcluster/**`
- Modify: `internal/reconcilers/reconcilers.go:47,128-129` (the setup entry and import), `test/fixtures/merge/{merge_test.go,helpers_unit_test.go,README.md}` (`TestElasticsearchClusterFixtures`, the rule-coverage pair `{"elasticsearchcluster", "elasticsearchclusterpreset.md"}`, the release case), `pkg/searchengine/readers_test.go` (`mayNameAnEngine` loses the two old directories; the case "a kind name" reads `esv1.Elasticsearch`), `internal/controller/conformance/imports_test.go` (`eckPackagesOfTheOldKind` and its use go, `eckImportPrefixes` loses `pkg/components/elasticsearchcluster`), `pkg/labels/{labels.go,labels_test.go}` (`ElasticsearchClusterKey` and `ElasticsearchCluster(name)` go, the package comment lists the keys that stay; the `Managed`, `Merge`, and `OwnerName` tests use `SearchServer(...)` with the same assertions; the key test of line 222 goes), `pkg/wrappers/internal/readycondition/{readycondition.go,readycondition_test.go,verbatim_test.go}` (the kind of the sample object and the example in the comment are `SearchServer`, the reasons change only in that word)
- Generated: `config/rbac/role.yaml` (the rules of the old controller go)

Deleted with their behavior: the reconcile of an `ElasticsearchCluster` (preset merge, storage guards, snapshot repository, exporter, the start without ECK) and the merge fixtures of the preset. The `eckserver` suites and `pkg/components/eck` goldens pin the same behavior on `SearchServer`.

Steps:
- [ ] Delete the packages and the fixture directory, change the files above.
- [ ] Run the bounded build line, then the bounded test line with no argument (the whole root module): pass. `internal/reconcilers` `setup_test.go` passes with one controller fewer. Run the bounded merge fixtures line: no diff.
- [ ] Run the bounded generators line: `git status --porcelain config` shows only `config/rbac/role.yaml`, with no `elasticsearchclusters` and no `elasticsearchclusterpresets` rule left.
- [ ] `grep -rn 'pkg/components/elasticsearchcluster\|internal/controller/elasticsearchcluster\|pkg/wrappers/elasticsearchcluster' --include=*.go .` prints nothing.
- [ ] Run the bounded lint, e2e compile, and fleet scenarios lines (no diff).
- [ ] Commit `refactor(searchserver): remove the ElasticsearchCluster controller and its component (#1312)`.

#### Task 6: The API types, the release field, the Environment list, and the manifests go

Files (about 45):
- Delete: `api/providers/v1/{elasticsearchcluster_types.go,elasticsearchclusterpreset_types.go,conditiontypes_test.go}` (the six strings stay pinned by `api/v1/conditiontypes_test.go` on `SearchServer`), the two samples, the six RBAC role files
- Hand edit: `PROJECT` (the blocks of `ElasticsearchCluster` and `ElasticsearchClusterPreset`, lines 237-252), `config/crd/kustomization.yaml:31-32`, `config/rbac/kustomization.yaml:46-51`, `config/samples/kustomization.yaml:29-30`
- Modify: `api/v1/camundarelease_types.go` (`Elasticsearch`, `ReleaseElasticsearchSpec`, the print column `Elasticsearch` at line 189, the kind GoDoc of lines 195-200 without the old kind and without "merge it over their preset" for a server), `api/fleet/v1alpha1/environment_types.go:118-124` (`EnvironmentPresets.ElasticsearchCluster`), `api/providers/v1/ecksettings_types.go` (Open decision 2: `MonitoringSpec` → `ECKMonitoring`, `ExporterSpec` → `ECKExporter`, Go only), `api/v1/{searchconfig_types.go:53,66,workload_types.go:38,85,91,127,134,139}` (the descriptions name a `SearchServer` of the class `eck` where they named the old kind), `api/v1/groupversion_info_test.go:38-44` (`TestCoreGroupServesNoElasticsearchKind` goes, Open decision 6), `internal/manager/manager_test.go:63-64`, `internal/controller/conformance/samples_schema_test.go:39-40`, `config/samples/core_v1_camundarelease.yaml` (`spec.elasticsearch`), `internal/controller/camundacluster/schema_test.go:804-818,878` (the two entries of `spec.elasticsearch.version` go, the twins of `spec.searchServer.versions` stay, the empty-blocks entry keeps only `SearchServer`), `internal/controller/fleet/schema/environment_test.go:167` (the empty preset name entry goes, the entries of the other lists pin the same rule), `internal/controller/camundaoptimize/harness_test.go:187`, `internal/controller/logicalrestoreelasticsearch/fixtures_test.go:107,167` (`snapshotrepository.RepositoryName(&v1.SearchServer{...})`, generic sample), `test/e2e/helpers_test.go:374,581` (the diagnostics lose `elasticsearchclusters`), the users of the two renamed types in `pkg/components/eck`, `internal/controller/{eckserver,eckclass}` tests, and `test/e2e/searchserver_test.go`
- Generated: deepcopy, every CRD whose description changes (`camundareleases`, `environments`, `searchconfigs`, `camundaclusters`, `camundaoptimizes`, `camundamanagementclusters`, `camundaclusterpresets`, `camundaclusterclaims`, `ecksettings`), the two old CRD bases go, `config/rbac/role.yaml`, `docs/crds/api-reference.md`, `fleet-manager/src/generated/{crds/elasticsearchcluster.ts,crds/elasticsearchclusterpreset.ts}` go, `crds/{camundarelease,environment,...}.ts`, `conditions.ts` (the two `providersElasticsearchCluster*` sets go), `fielddocs.ts`

Steps:
- [ ] Change the tests first (`manager_test.go`, `samples_schema_test.go`, the schema tests). Run the bounded api tests and the bounded test line for `./internal/manager/ ./internal/controller/conformance/`: they fail on the kinds that still exist.
- [ ] Delete the types, edit the release and the Environment, rename the two types, rewrite the descriptions. Run the bounded api tests line: pass.
- [ ] Hand-edit `PROJECT` and the three kustomizations, delete the samples and roles. Run the bounded generators line: the two CRD bases go, and `git status --porcelain config api pkg/images` shows only the expected files. Run the bounded api docs and fleet generate lines.
- [ ] Check the samples: `kubectl kustomize config/samples/ | grep -c '^kind:'` is two less than on the base, `kubectl kustomize config/crd/` and `kubectl kustomize config/rbac/` render. Run the bounded test line for `./internal/controller/conformance/` (the samples and examples match their CRDs).
- [ ] Run the bounded test line with no argument, the bounded conformance tests line, the bounded e2e compile line, and the bounded lint line. Then the bounded fleet lint, fleet test, and fleet build lines (the generated types that went have no importer left after Tasks 3 and 4), and the bounded fleet scenarios line (no diff).
- [ ] Commit `refactor(api): remove ElasticsearchCluster, ElasticsearchClusterPreset, and the Elasticsearch block of a release (#1312)`. The commit body says that `PROJECT` was hand-edited, because kubebuilder has no command that removes a kind.

#### Task 7: The docs name only the kinds that exist

Files (about 15):
- Delete: `docs/crds/elasticsearchcluster.md`, `docs/crds/elasticsearchclusterpreset.md`; `mkdocs.yml:127-128`
- Modify: `docs/crds/index.md:8,23-24,33,127,151-163` (rows, groups, the relation diagram), `docs/crds/camundarelease.md:5,25,32,44,78,143,176` (no `spec.elasticsearch`, the merge order is the preset of a `CamundaCluster` only), `docs/crds/environment.md:29,60,146,198-208,294` (the preset of the built-in Elasticsearch and its message go; the `NotAllowed` example uses the class message of `search-server`), `docs/crds/pluginregistration.md:33,38,50,54,56,58` (seven registrations, no row of `elasticsearch`), `docs/crds/pluginrequest.md:130,148,321-411` (the parameters row and the section of `elasticsearch` go, the label example reads `search-server`), `docs/crds/camundaclusterclaim.md:79` (the account row of `elasticsearch` goes) and any sentence of line 56 that names the preset list, `docs/architecture.md:35,45` (the label row and the component row of the old kind go), `docs/go-api.md:50`, `docs/installation.md:217` (the upgrade note of the old kind goes: no upgrade text), `.claude/skills/how-we-write-go/SKILL.md:322,597,673` (the examples name `camunda.io/search-server`, `api/v1/searchserver_types.go`, and `pkg/components/eck/` with `Resolve`)

Steps:
- [ ] `grep -rn -E 'ElasticsearchCluster|elasticsearchcluster|elasticsearch-cluster|spec\.elasticsearch|presets\.elasticsearchCluster|eight' docs README.md mkdocs.yml dist/chart/README.md .claude/skills --exclude=api-reference.md` on the branch. Each hit is in the list above or under "Stays". Put the list in the report.
- [ ] Edit the pages: short, for users, outcomes only, no history and no migration. Run the bounded docs build and docs sentences lines: pass, with no broken link to the two deleted pages.
- [ ] Review: a fresh reader who has not seen the edits checks each changed sentence against the code of the branch with a `file:line`. A false sentence is fixed before the commit.
- [ ] Commit `docs(searchserver): remove the pages and the mentions of the old kinds (#1312)`.

#### Task 8: Comments, GoDoc corrections, and two shared helpers

Files (about 20):
- Comments that name the old kind, rewritten to the present state with no history: `internal/controller/camundacluster/backup.go:220`, `internal/controller/cloudnativepgserver/controller.go:151`, `internal/controller/logicalbackupelasticsearch/controller_test.go:162`, `internal/controller/logicalrestoreelasticsearch/secondary.go:190`, `pkg/components/camundacluster/{mutations.go:36,truststore.go:159,truststore_test.go:69}`, `pkg/components/eck/{components_test.go:105,132,names_test.go:32}`, `internal/controller/eckserver/otherowner_test.go:66,311` (the occupant is "an ECK Elasticsearch of the same name that another owner controls"), `test/e2e/e2e_suite_test.go:97`
- GoDoc corrections of the S2 inputs: `pkg/serversize/serversize.go:124-126` (`Requirements` says that `size` is not nil, and names "the resources of a server size" in place of the spec path), `api/v1/serverfields_types.go:73-79` (`ServiceAccountName`: a server whose cluster name is taken creates and takes over no account) with its regenerated CRDs, `docs/crds/api-reference.md`, and `fielddocs.ts`
- `takenGuard`: one copy in `pkg/ownedchild` as `TakenGuard[T any](reason string) func(T) (concepts.GuardStatusWithReason, error)` (Open decision 4), with the GoDoc of both copies joined, and the unit test of its two results. `pkg/components/{eck,cloudnativepg}/components.go` and their callers (`eck/{credentials,snapshotstorage}.go`, `cloudnativepg/contract.go`) call it.
- The served check: `serviceMonitorSupported` of `internal/controller/camundacluster/controller.go:523-532` and `internal/controller/camundaoptimize/controller.go:381-392`, and `keycloakKindServed` of `internal/controller/camundamanagementcluster/controller.go:846-853` call `apikind.Served` and return its error (Open decision 5). A discovery error is a reconcile error, a no-match is "not served", as in `eckserver` and `cloudnativepgserver`.

Steps:
- [ ] Write the failing tests: `TestTakenGuardUnblocksWithNoReason` and `TestTakenGuardBlocksWithTheReason` in `pkg/ownedchild`. For each of the three controllers, a unit test with a fake mapper that returns a discovery error: the caller returns the error (`camundacluster` and `camundaoptimize`: no component set without a ServiceMonitor; `camundamanagementcluster`: no `KeycloakOperatorNotInstalled`). The no-match case keeps its result of today.
- [ ] Run the bounded test lines for those packages: the new tests fail.
- [ ] Implement. Rewrite the comments. Run the bounded generators, api docs, and fleet generate lines: only the description of `serviceAccountName` changes in the CRDs of `SearchServer` and `DatabaseServer`.
- [ ] Run the bounded test line with no argument, the bounded e2e compile line, and the bounded lint line.
- [ ] Commit `refactor(components): share the guard of a taken name and read discovery errors as errors (#1312)`, and `docs(api): correct the GoDoc of the server size and the service account name (#1312)`.

#### Task 9: No old name left, and every gate

Steps:
- [ ] `grep -rnI -E 'ElasticsearchCluster|elasticsearchcluster|elasticsearch-cluster|elasticsearchClusters|presets\.elasticsearchCluster|RegistrationElasticsearch|spec\.elasticsearch' --exclude-dir=node_modules --exclude-dir=.git --exclude-dir=docs/superpowers .` prints only the lines under "Stays" (the two e2e helper names of part 3 and the `SecondaryStorageConfig` sentence). Put the output in the report.
- [ ] `grep -rn '"elasticsearch"' --include=*.go --include=*.ts --include=*.tsx --include=*.json .` outside `node_modules`: each hit is the engine value, a component label value, or a fixture name kept by Open decision 3.
- [ ] Run every gate of CLAUDE.md's Commands list, each by its bounded line: `make setup-envtest`, `go test ./...`, `go -C api test ./...`, `go -C conformance test ./...`, `make lint`, `make lint-renovate`, `make manifests generate` (then `git status --porcelain config api pkg/images` is empty), `make api-docs` (then `git status --porcelain docs/crds` is empty), `make merge-fixtures` (then `git status --porcelain test/fixtures` is empty), `make claimpolicy-fixtures` (then `git status --porcelain test/fixtures/claimpolicy` is empty), `make test-version-stamp`, `go vet -tags=e2e ./test/e2e/`, `mkdocs build --strict`, `make docs-sentences`, `make fleet-lint`, `make fleet-test`, `make fleet-build`, `make fleet-generate` (then `git status --porcelain fleet-manager/src/generated` is empty), `make fleet-app-test`, `make fleet-stories-test`, `make fleet-scenarios` (then `git status --porcelain fleet-manager/e2e/scenarios` is empty), `make fleet-scenarios-test`. Also `make fleet-docs-screenshots` (no diff after Task 4), and `make helm-generate helm-verify` without committing `dist/`: `hack/helmcrds`, `hack/helmschema`, and `hack/fleetchart` run clean, and the release Secret check stays under 1 MiB.
- [ ] Commit only if a gate changed a file, with the type of the change.

Wrap-up of S6: whole-branch review by a fresh local reviewer first (a removal of this size), one fix wave, sub-PR with `Towards #1312`, then the Copilot loop and the merge into the feature branch. Then `feature-dev-workflow:reviewing-feature-progress` and the integration PR.

#### Review Focus of S6

1. RBAC drift: a rule for `elasticsearchclusters` or `elasticsearchclusterpresets` left in `config/rbac/role.yaml`, a role file left in `config/rbac/kustomization.yaml`, or a grant left in the fleet chart. Tasks 2, 5, 6 (generator diffs), Task 4 (`hack/fleetchart` tests), Task 9 (`make helm-verify`).
2. A watch or an `Owns` on a kind that is gone: the manager starts, then fails when the cache asks for a kind that the API server does not serve. Task 2 (`Owns` of the built-in controller, the Environment watch), Task 5 and Task 6 (`internal/reconcilers` `setup_test.go` starts every reconciler on envtest, after Task 6 without the two CRDs).
3. A scheme registration or a sample that names a removed kind: `kubectl apply -k config/samples/` fails on the first unknown kind. Task 6 (`samples_schema_test.go`, `manager_test.go`, the kustomize renders).
4. A broken link or nav entry to `elasticsearchcluster.md` or `elasticsearchclusterpreset.md`, also from the generated `api-reference.md` and the fleet guide. Task 7 (`mkdocs build --strict`), Task 4 (the guide pages and the images agree in `make fleet-test`).
5. A scenario or a count that changes with the registrations: the registration list in each `objects.yaml`, "7 healthy" on the plugins page, and the `cluster-create` seeds. Task 2 and Task 4 (`make fleet-scenarios` diff limited to the named change, `make fleet-scenarios-test`).
6. Chart values schema and Helm CRD size: the CRDs shrink, so the release Secret only gets smaller, and `values.schema.json` loses nothing that a value names. Task 9 (`make helm-generate helm-verify`).

#### Gates before the PR of S6

Every gate of Task 9, each by its bounded line. S6 changes Go, the API, `fleet-manager/`, and the docs, so every gate applies.

#### PR notes of S6

- `PROJECT` was hand-edited: the `resource:` blocks of `ElasticsearchCluster` and `ElasticsearchClusterPreset` are deleted, because kubebuilder has no command that removes a kind (rule of `AGENTS.md`). The CRD bases, RBAC role files, samples, and the three kustomization entries went with them.
- No migration, conversion, or upgrade text: nobody runs the project yet.
- Seven built-in registrations remain. `search-server` is the default of `secondary-storage`.
- The tests that moved to a kind that stays, and the tests that went with their behavior, one line each (from the commit bodies).
- The checkpoint items: the four server reasons moved to `server_conditions.go`, the dead `esResource` went, `takenGuard` is shared, three controllers read a discovery error as an error.
- The generated diffs: two CRDs and two fleet type files gone, descriptions in nine CRDs, the role, the registration list of each scenario, one screenshot gone.
- Left for part 3 (#1313): the backup and restore kinds, their e2e helpers `itBacksUpTheElasticsearchCluster` and `itRestoresTheElasticsearchCluster`, and the Backups tab.

#### Open decisions of S6

1. **The type of the branch and the PR.** Options: (a) `refactor`, (b) `chore`, as #178 for PVCAutoResize, (c) `feat`. Recommendation (a): the replacement shipped in S1 to S5, and S6 deletes the old path behind it. (b) fits a kind with no replacement. (c) adds nothing. The table row says `feat/neutral-search-server--remove`, and the tasks use `refactor/neutral-search-server--remove`.
2. **The Go names of the moved monitoring types.** Options: (a) keep `MonitoringSpec` and `ExporterSpec`, (b) `ECKMonitoring` and `ECKExporter`, the twins of `CloudNativePGMonitoring` (Go only, no JSON change). Recommendation (b), in Task 6 once the old packages are gone. `SecureSettingsSource` and `SecureSettingEntry` keep their names: only ECK has a keystore.
3. **The registration name `elasticsearch` in tests and fixtures that use it as a free name.** About 20 claim policy fixtures (`inputs/`, `order/`, `check-served/`, `check-deletion-policy/`, `slot-fields/`, two `check-allowed/` cases) and the Go tests of `claimrequests`, `camundaclusterclaim/cluster_test.go`, `fleet/schema`, `pluginregistration/accepted_test.go`, `applyprune`, and `pluginrequest/health_test.go` read it from the fixture, not from the built-ins. Options: (a) keep them, (b) change them to `search-server`, and the two "missing registration" cases to `not-registered`, so that the case says what it means. Recommendation (b), in Task 2, with `make claimpolicy-fixtures`: a reader does not meet an option that no longer exists, and the outcomes do not change.
4. **The home of the shared `takenGuard`.** Options: (a) `pkg/ownedchild`, which already handles "a child of that name that the parent does not control belongs to someone else", (b) `pkg/serverclass`, which both components import but which is about classes, (c) a new package. Recommendation (a).
5. **The old served reading in three controllers.** Options: (a) call `apikind.Served` and treat a discovery error as a reconcile error, (b) keep "any error means not served". Recommendation (a): with (b) a short discovery failure drops the ServiceMonitors of a cluster or reports `KeycloakOperatorNotInstalled` for one reconcile. The fourth controller of the S2 note is the old one and goes in Task 5.
6. **Tests that assert the absence of the old kinds.** Options: (a) delete `TestCoreGroupServesNoElasticsearchKind` and add nothing, (b) keep a test that the providers group does not know the two kinds. Recommendation (a): a test of a type that exists nowhere guards nothing, and `manager_test.go` lists each kind that the manager needs.
7. **One PR or two.** S6 touches about 330 files, most of them deletions and generated files. Options: (a) one PR, (b) S6a Tasks 1, 2, 5, 6 (Go and API) and S6b Tasks 3, 4, 7 (fleet and docs), with S6b first, because Task 6 deletes generated types that the fleet code imports. Recommendation (a): the order of the tasks keeps each commit green, the review reads the removal once, and a fresh local review runs before Copilot.
