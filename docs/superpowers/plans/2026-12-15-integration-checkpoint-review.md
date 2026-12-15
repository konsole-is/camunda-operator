# Checkpoint review: feat/neutral-search-server before the integration PR

Range: `5df9f5c23..7e84a6846`, eight commits (#1320, #1321, #1323, #1324, #1322, #1325, #1327, #1332). Read only through git. No gate was run.

**Verdict: ready for the integration PR.** No Critical or Important finding. Seven Minor findings: six are "align now" items, and each is a small edit. The items that the S1-S4 checkpoint marked for later are done at the head (see "Earlier checkpoint items").

## Acceptance criteria

| # | Criterion | Status | Code at 7e84a6846 | Test that pins it |
| --- | --- | --- | --- | --- |
| 1 | A server of class `eck` publishes a `SearchConfig` with the fields of today | MET | `pkg/components/eck/components.go:409` (StorageContractComponent). The `SearchConfigSpec` JSON is unchanged (only GoDoc changed in `api/v1/searchconfig_types.go`). The goldens `pkg/components/eck/testdata/golden/*/storage-contract.yaml` differ from base only in the owner label | envtest `internal/controller/eckserver/controller_test.go:84` (engine, endpoint, credentials ref, CA ref, controller ref). Unit `pkg/components/eck/components_test.go:603,627,641,653` (nodeCount, engine, repository only once registered) plus goldens. e2e `test/e2e/searchserver_test.go:194` |
| 2 | API server refuses a change of `class` or `engine` | MET | `api/v1/searchserver_types.go:32` (class), `:38` (engine), both `self == oldSelf` | envtest `internal/controller/eckserver/schema_test.go:411` (class), `:419` (engine refused by the one-value enum) and `:429` (reads the served CRD and asserts the `engine is immutable` rule, because no update can reach it while the enum has one value) |
| 3 | Operator does not reconcile a server of a class it does not serve | MET | `internal/controller/eckserver/controller.go:196` (`eck.Controller.Served`, returns before any write), `internal/controller/eckclass/controller.go:84` | envtest `internal/controller/eckserver/class_test.go:75`: no status, no event, no metrics series, no ECK resource, no SearchConfig. Class side: `internal/controller/eckclass/controller_test.go:115` |
| 4 | Server whose engine its class does not serve is not Ready, reason `EngineNotServed` | MET | `internal/controller/eckserver/precheck.go:65` calls `pkg/components/eck/settings.go:129` (CheckEngine) before the settings. Reconcile stages the failure on Ready | Unit `internal/controller/eckserver/precheck_test.go:52` (with and without settings), `pkg/components/eck/settings_test.go:192`, `pkg/components/eck/resolve_test.go:119`. No envtest: the enum refuses every other engine, which the test comment says |
| 5 | A class that a server uses keeps its finalizer on delete | MET | `internal/controller/eckclass/controller.go:94` calls the shared `pkg/serverclass/finalizer.go:38` | envtest `internal/controller/eckclass/finalizer_test.go:204,209,226,237`. Unit `finalizer_test.go:82` (a live read finds a server), `:103` (requeue on conflict) |
| 6 | e2e suites for a cluster on Elasticsearch, backup, restore, claims, Optimize exist with changed manifests and unchanged assertions | MET | `test/e2e/searchserver_test.go`, `camundacluster_test.go`, `backup_test.go`, `restore_test.go` (no diff), `clusterclaim_test.go`, `storageclaim_test.go`, `camundaoptimize_test.go`, plus oidc, secrets, upgrade, management, example, builtin-registrations | `git diff 5df9f5c23..7e84a6846 -- test/e2e`: every removed `Expect`/`expectReady`/`expectGone` comes back with only the resource name changed (`esResource` to `searchServerResource`, `providersv1.ConditionSnapshotRepositoryReady` to `v1.ConditionSnapshotRepositoryReady`). No assertion is dropped or weakened. The heap pin (`esHeapEnv`) moved from each server into the ECKSettings of `eckClass` (`test/e2e/searchserver_shared_test.go:39-43`). The management flow now deletes its search server also when a Keycloak Operator from before the flow stays. The CI label is `searchserver` (`.github/workflows/test-e2e.yml`) |
| 7 | No Go package outside the ECK packages imports an ECK type | MET (allow list not minimal, see M6) | No non-test file outside `pkg/components/eck`, `pkg/wrappers/eckelasticsearch`, `internal/controller/eck{server,class}`, `internal/manager/manager.go`, `test/utils/eck.go` imports cloud-on-k8s, the ECK wrapper or `pkg/components/eck` | `internal/controller/conformance/imports_test.go:98` (TestOnlyTheECKPackagesImportItsTypes), allow list at `:75-83` |
| 8 | Each Approach bullet is true at the head | MET | See below | See below |

Criterion 8, bullet by bullet:

- `SearchServer` core.camunda.io/v1, namespaced: `api/v1/searchserver_types.go:179-210`. `SearchServerClass` cluster-scoped with `controller`, `parametersRef`, `sizes`: `api/v1/searchserverclass_types.go:24-62`. `ECKSettings` providers.camunda.io/v1, cluster-scoped: `api/providers/v1/ecksettings_types.go:136-160`. The old kinds are gone (only the two e2e helpers named in the brief still say ElasticsearchCluster).
- ECK controller serves only `camunda.io/eck`: `pkg/components/eck/settings.go:35` and `serverclass.Controller.Serves`. It is the one writer of status (criterion 3). The operator creates class `eck` and settings `default` when missing: `internal/controller/eckclass/shipped.go`, envtest `internal/controller/eckclass/shipped_test.go:39,60,86`.
- Size type, offer and class plumbing are shared: `ServerSize` (`api/v1/serversize_types.go:28`), `ServerStorage`/`ServerBackupStorage`/`ServerIdentity` (`api/v1/serverfields_types.go`), `ServerSizeOffer` and `ClassParametersRef` (one type each, see M2 for the file). The database CRD JSON does not change: the diff of `config/crd/bases/core.camunda.io_databaseservers.yaml` is description text only, and `databaseserverclasses`/`cloudnativepgsettings` CRDs have no diff.
- `spec.searchServer.versions`: `api/v1/camundarelease_types.go:40-44,113-139`, `SearchServerVersion` helper `:196-211`, unit tests in `api/v1/camundarelease_types_test.go`.
- Option `search-server` with `class`, `releaseRef`, `engine`, and `size`/`instances`/`storageSize` overrides: `internal/pluginstartup/schemas.go` (searchServerParameters), `internal/pluginstartup/registrations.go:51-60` (claim-editable `class`, `overrides`), handler `internal/controller/plugins/builtin/searchserver/searchserver.go`.
- `Environment.spec.searchServerClasses`, no `presets.elasticsearchCluster`: `api/fleet/v1alpha1/environment_types.go:63-73`, enforced at `pkg/claimpolicy/allowed.go:75-95` (rule 7).
- Claim key and contract-string prefix is the storage kind: `pkg/clusterstorage/storage.go:38` (`search`), pinned by `pkg/clusterstorage/claimkey_test.go:61` (`search|https://...`). No `elasticsearch|` remains anywhere.
- Server status keeps `volumes` and `snapshotRepository`: `api/v1/searchserver_types.go:142-155`.
- Fleet manager, scenarios, docs, samples follow (see "Docs and surfaces").

## Findings, most severe first

No Critical. No Important.

### M1. `keepLive` is a 30-line copy across the two server handlers (Minor, align now)

`internal/controller/plugins/builtin/searchserver/searchserver.go:260-290` and `internal/controller/plugins/builtin/postgresql/postgresql.go:251-281` are the same function except for the server type: keep the live class, then build the storage from `LiveStorage`, `KeepLiveStorageClass` and `KeepLiveServerStorageSize`. The adapter already holds the three pieces.

Fix: add `adapter.KeepLiveServer(class *string, storage **v1.ServerStorage, liveClass string, liveStorage *v1.ServerStorage) []SummaryItem` in `internal/controller/plugins/builtin/adapter/keeplive.go`, and call it from both handlers.

### M2. Shared class types live in the database class file (Minor, align now)

`ClassParametersRef` (`api/v1/databaseserverclass_types.go:63`) and `ServerSizeOffer` (`:84`) are used by both `DatabaseServerClassSpec` and `SearchServerClassSpec`. The other shared server types live in neutral files: `serversize_types.go`, `serverfields_types.go`, `serverclass_conditions.go`.

Fix: move `ServerSizeOffer` to `api/v1/serversize_types.go` and `ClassParametersRef` to a neutral file, for example a new `api/v1/serverclass_types.go`. This is a Go move only, so the JSON does not change. Then run `make generate`.

### M3. `adapter.ServerItem` keeps a database-only name next to `SearchServerItem` (Minor, align now)

`internal/controller/plugins/builtin/adapter/outputs.go:133` `ServerItem` takes a `DatabaseServer`, and `:155` `SearchServerItem` takes a `SearchServer`. The first 12 lines of the two functions are the same.

Fix: rename `ServerItem` to `DatabaseServerItem`. You can also put the shared "updating or ready" prefix into one generic helper that takes the generation, the observed generation and the conditions.

### M4. Shared size helpers of the fleet manager say "database server" and sit under `lib/databaseservers` (Minor, align now)

The create flow uses `withOffer`, `sizeProblems` and `overridesProblems` for the search-server option too. `serverSizeOf` handles both class kinds (`fleet-manager/src/lib/policy/builtins.ts:245-300`), and `fleet-manager/src/components/fleet/server-size-fields.tsx:6,20` and `section-cards.tsx:21-22` import them. Their GoDoc still says database server: `fleet-manager/src/lib/databaseservers/size.ts:4,7`, `check.ts:24,106`. The S5 checkpoint moved `classState`/`classFacts` to `lib/serverclass`, and these are the same kind of code.

Fix, smallest form: reword the four doc comments to "server". Full form: move `size.ts`, `check.ts` and `quantity.ts` to `fleet-manager/src/lib/serverclass/` (or `lib/serversize/`) and update the imports.

### M5. The Environment field doc of the search classes is shorter than its database twin (Minor, align now)

`api/fleet/v1alpha1/environment_types.go:51-53` says "the parameter class of the registrations database-server and management-database-server". `:63-65` (`SearchServerClasses`) leaves out "the parameter class of the registration search-server". `docs/crds/environment.md:144-145` states it for both.

Fix: add ": the parameter class of the registration search-server" after "the built-in search server of a claim can use". Then run `make manifests generate api-docs fleet-generate`.

### M6. The ECK import allow list is not minimal (Minor, align now)

`internal/controller/conformance/imports_test.go:81` allows `test/e2e`. The test skips `_test.go` files, and every Go file of `test/e2e` is a test file except `test/e2e/fakeplugin/*` and `test/e2e/gitserver/*`. Neither of those imports ECK. So the entry protects nothing and also lets those two binaries import ECK without a test failure. `:45` has the same entry for CloudNativePG.

Fix: remove `"test/e2e"` from both lists, and remove "and the e2e suites" from their comments at `:33-35` and `:72-74`. `test/utils` (`test/utils/eck.go`) and `internal/manager` (`manager.go`) stay.

### M7. `keepLive` of search-server does not keep the live engine (Minor, latent)

The GoDoc of `Handler` (`internal/controller/plugins/builtin/searchserver/searchserver.go:48-51`) says that it never changes a value of the live server that cannot change. `keepLive` (`:260`) keeps the class and the storage, but not `spec.engine`, which is also immutable. Today the enum has one value, so no request can differ from the live engine. With a second engine, a changed `engine` parameter would make every apply fail with "engine is immutable", and no summary item would say why.

Fix: keep `current.Spec.Engine` the way the class is kept, through an `adapter.KeepLiveEngine` helper or inline, with a summary item. Or narrow the GoDoc. Low priority.

## Coherence sweep

### (a) Naming: asymmetries and marks

| Database side | Search side | Mark | Reason |
| --- | --- | --- | --- |
| `DatabaseServer` / `DatabaseServerClass` / `CloudNativePGSettings` | `SearchServer` / `SearchServerClass` / `ECKSettings` | symmetric | |
| `pkg/components/cloudnativepg`, `internal/controller/cloudnativepg{server,class}` | `pkg/components/eck`, `internal/controller/eck{server,class}` | symmetric | Controller names `cloudnativepgserver`/`eckserver`, shipped tasks `cloudnativepgclass-shipped`/`eckclass-shipped` |
| `camunda.io/cloudnative-pg`, class `cloudnative-pg`, settings `default` | `camunda.io/eck`, class `eck`, settings `default` | symmetric | |
| `ReasonCNPGNotInstalled` | `ReasonECKNotInstalled` | symmetric | |
| Component conditions `ClusterReady`, `ContractReady`, `MonitoringReady` | `ElasticsearchReady`, `StorageContractReady`, `MetricsReady` | deliberate | These are the conditions of the components of each class, documented as class-specific (`api/v1/searchserver_types.go:167-172`). The search names are the ones that the old kind used, and the backup/restore e2e asserts `SnapshotRepositoryReady` |
| Registration `database-server`, label "New PostgreSQL server" | `search-server`, label "New search server" | deliberate | The search option is engine-neutral, and the database side has one engine |
| Backing suffix `-pg` / `-db` | `-search` | deliberate | Neutral to the engine, like the claim key prefix `search`. The account suffix `-es` was closed at S1-S4 |
| Name limit 46 (`DatabaseServer`) | 36 (`SearchServer`) | deliberate | The ECK names derived from the server need the room (`api/v1/searchserver_types.go:179`) |
| `adapter.ServerItem` | `adapter.SearchServerItem` | **align now** | M3 |
| `ClassParametersRef`, `ServerSizeOffer` in `databaseserverclass_types.go` | (shared) | **align now** | M2 |
| `lib/databaseservers/{size,check}.ts` | (shared) | **align now** | M4 |
| `pkg/wrappers/databaseserver` | `pkg/wrappers/searchserver` | deliberate | ocf wrappers are scaffolded per kind. The two packages differ only in the type (about 10-35 changed lines per file) |
| e2e `dbServerResource` | `searchServerResource` | deliberate | The database name is older than the branch |
| Engine print column, `Environments` section only on the search pages, `eckserver/collisions.go` | | deliberate | Closed at S1-S4 |
| `SEARCH_SERVER_REGISTRATION` constant, no database twin (`fleet-manager/src/lib/policy/builtins.ts:43`) | | deliberate | The claim-name limit check (`lib/claims/names.ts:57`) needs it. The database option has no such limit |

### (b) Structure and layering

- The two class controllers have one shape. `eckclass` and `cloudnativepgclass` differ only in types, RBAC markers and names (`controller.go`, `shipped.go`, `watches.go`). Each is a thin 35-line `Reconcile` over `pkg/serverclass` (Accepted, Finalize, Shipped, watches). Clean.
- The two server controllers have one shape: `Served` lookup, deferred `ownerstatus.Flush`, `preCheck` returning a `PreCheckFailure`, ignored fields, components, then Ready from the components, then `takenFailure` over the aggregate. Served-kind checks use `pkg/apikind` in all six places. The four older custom readings are gone. Taken guards use `pkg/ownedchild.TakenGuard` on both sides (the S2/S3 `takenGuard` copy is gone).
- Real duplicates of more than a few lines: M1 (`keepLive`, 30 lines) and M3 (summary items, about 12 lines). `contractTaken`/`stageTakenNames`/`takenFailure` are similar on both sides but read different kinds and component sets. They are small and controller-specific, so they are not reported.

### (c) Vocabulary in docs and field descriptions

`docs/crds/searchserver.md`, `searchserverclass.md` and `ecksettings.md` mirror their database twins section by section. A line diff of the two class pages differs only in kind names, examples, and one extra `Environments` section. "search server", "class", "settings" and "size"/"offer" are used the same way in the CRD pages, `docs/fleet-manager/{environments,create-a-cluster,cluster-page,presets-and-releases,platform-and-connections}.md`, and the field descriptions. No "preset" remains for a search server. The only hits are `fleet-manager/src/components/setup/presets/kinds.test.ts:10` and `src/app/setup/presets/[kind]/[name]/page.test.tsx:114`. They assert that the route `elasticsearch` has no preset page. They follow the PostgreSQL precedent in the same test, so they are deliberate. If you want no trace of the removed kind, drop the `elasticsearch` cases.

### (d) Organizing labels

There is no S1-S7, "part 2b", "task N", "phase", "wave" or "CL4" in any added identifier, comment, test name, fixture or doc. The branch also removed one old label, `(CL4)`, from `internal/pluginstartup/names.go`.

### (e) History and migration wording

The added lines contain no "no longer", "replaces", "previously", "was renamed", "formerly" or "legacy" in the history sense. The hits are behavior text, for example "a release extraEnv entry replaces a preset entry", "If you no longer need them" about snapshots, and test names about an Environment that no longer lists a class. `pkg/clusterstorage/storage.go:37` ("It names the storage kind, not the Camunda type") describes the value as it is now. It does not tell history.

### (f) `Environment.spec.searchServerClasses` is described as enforced

The description (`api/fleet/v1alpha1/environment_types.go:63-68`) and `docs/crds/environment.md:141-205` match the code. `pkg/claimpolicy/allowed.go:75-95` maps the registration `search-server` to the parameter `class`, the kind `SearchServerClass` and the field `spec.searchServerClasses`. Rule 7 (`:114-121`) checks a new claim and a class change against the current list. An empty list allows nothing, a value that the live request already carries passes, and without an Environment everything passes. The environment controller also watches the listed classes (`internal/controller/fleet/environment/references.go:73`). The only gap is the wording asymmetry in M5.

## Docs and surfaces

The following describe the feature as it is at the head:

- `README.md`: storage row with `SearchServer`/`SearchServerClass`, ECK requirement on the class `eck`.
- `docs/architecture.md`: discovery label `camunda.io/search-server`, providers group text, "A class names who provides a server", cluster-scoped list.
- `docs/crds/index.md`: three rows, diagram.
- `docs/index.md` and `docs/go-api.md`.
- `mkdocs.yml:127-129`: SearchServer, SearchServerClass, ECKSettings.
- `config/samples`: `core_v1_searchserver.yaml`, `core_v1_searchserverclass.yaml`, `providers_v1_ecksettings.yaml`, the release with `searchServer.versions`, all three in `kustomization.yaml`.
- `config/example`: `02-search-server.yaml`, `07-search-server.yaml`, presets and releases READMEs. The Renovate regex for `config/example` still matches the indented `version:` under `versions:`.
- `dist/chart/README.md`: only a neutral grace-period line, nothing stale.
- `docs/installation.md`, `docs/crds/pluginregistration.md` ("seven built-in registrations"), and the fleet manager `plugins.spec.ts` ("7 healthy").

Missing pages within scope: none. The spec puts the "what a second engine must add" list on the architecture page, the guide for a search class controller, and the fleet class pages and settings editor in the later part. They are absent, as expected.

## Earlier checkpoint items (verified at the head)

- Align now 1: `ReasonClassNotAccepted`, `SizeFormMissing`, `StorageSizeMissing` and `EngineNotServed` are in `api/v1/server_conditions.go:47-67`. `ReasonBackupStorageMissing` stays in `databaseserver_types.go:145`. Done.
- Align now 2: `esResource` is gone from `test/e2e/searchserver_test.go`, and the comment at `:57` names only `eckResource`. Done.
- S6 inputs: `SecureSettingEntry`/`SecureSettingsSource` are in `ecksettings_types.go:81,94`, and monitoring is `ECKMonitoring`/`ECKExporter`. `ReasonECKNotInstalled` is defined once (`api/v1/searchserver_types.go:106`). The `elasticsearchcluster_types.go` file is deleted. No Go, YAML, TS or doc file names the old kinds except the two e2e helpers that the brief keeps. Merge fixtures, the fleet chart (`fleet-manager/deploy/chart/clusterrole.yaml:51-58`), `kinds.ts`, and `cluster-create/scenario.yaml` (`small-es` is gone) are clean. The `takenGuard` copy and the `newSearchServerRequest` copy are gone, and the four served readings use `pkg/apikind`. Docs counts say "seven". Done.

## Checked and clean

Status writes only from the class controller. RBAC markers on both ECK controllers. Shipped objects and their envtest. Wiring in `internal/reconcilers/reconcilers.go:165-173,317`. Restore code moved off `pkg/components/eck` (enforced by the import test). The `apikind` refactor of the ServiceMonitor check in `camundacluster` (new `servicemonitor_test.go`). DatabaseServer CRD JSON unchanged. The `searchServerParameters` schema and registration. `docs/crds/pluginregistration.md` table row. Claim-name limit text in `docs/fleet-manager/create-a-cluster.md` against `checkClaimName` (29 = 36 - len("-search")). Samples and example inventories. Renovate regex.

## Could not verify without running code

- The gates: envtest suites, e2e (CI), lint, `make manifests generate api-docs fleet-generate` drift, `mkdocs build --strict`, `make docs-sentences`, fleet scenarios and stories.
- Whether every behavior of the deleted `internal/controller/elasticsearchcluster` tests (1971 lines plus siblings) has an equivalent among the new `eckserver`, `eckclass` and `pkg/components/eck` tests. Spot checks matched: publish, owner, repository after convergence, service account, user objects, grace, storage clamp. A full one-to-one map was not done.
- Rollout view (`fleet-manager/src/components/setup/releases/rollout.ts:350,459`): it has `databaseServerRefusals` and no search twin. A release edit to an Elasticsearch version below the floor leaves its servers at `UnsupportedVersion`, and the review does not warn. The release editor may block such a value. This was not checked, and the earlier checkpoint left it for part 4.
- Still open for the user from the earlier checkpoint: (1) an Environment default raw value equal to a choice name of another class (Go `pkg/claimpolicy/resolve.go` against the form preselect); (2) the create form accepts an empty storage size for both server kinds, so the server then reports `StorageSizeMissing`.
