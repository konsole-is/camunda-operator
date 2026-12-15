# Part 3 inventory: rename LogicalBackupElasticsearch / LogicalRestoreElasticsearch to LogicalBackupSearch / LogicalRestoreSearch (issue #1313)

Worktree: `.claude/worktrees/neutral-search-server`, branch `feat/neutral-search-server`, head `a70720b8b`.
Read-only inventory. Nothing was built, run, or generated.

Working names used below (the planner can change them):

| Today | Proposed |
| --- | --- |
| kind `LogicalBackupElasticsearch` | `LogicalBackupSearch` |
| kind `LogicalRestoreElasticsearch` | `LogicalRestoreSearch` |
| plural `logicalbackupelasticsearches` | `logicalbackupsearches` |
| plural `logicalrestoreelasticsearches` | `logicalrestoresearches` |
| short name `lbes` | `lbsearch` (matches `lbrdbms`) or `lbs` |
| short name `lres` | `lrsearch` (matches `lrrdbms`) or `lrs` |
| CRD `logicalbackupelasticsearches.core.camunda.io` | `logicalbackupsearches.core.camunda.io` |
| package / controller name `logicalbackupelasticsearch` | `logicalbackupsearch` |
| package / controller name `logicalrestoreelasticsearch` | `logicalrestoresearch` |
| label `camunda.io/logical-backup-elasticsearch` | `camunda.io/logical-backup-search` |
| label `camunda.io/logical-restore-elasticsearch` | `camunda.io/logical-restore-search` |
| field manager `camunda-operator/logicalrestoreelasticsearch` | `camunda-operator/logicalrestoresearch` |
| JSON `status.storageSizes.elasticsearch` | `status.storageSizes.search` |

## 0. Headline counts and commands

```bash
# every file and line that names either kind (all spellings: CamelCase, lower, kebab label)
git grep -lI -i -E 'logical-?(backup|restore)-?elasticsearch' | wc -l          # 157 files
git grep -cI -i -E 'logical-?(backup|restore)-?elasticsearch' | awk -F: '{s+=$NF} END {print s}'   # 1005 lines
# plus the short names and the e2e resource constants
git grep -lI -w -E 'lbes|lres|lbesResource|lresResource'
# union of both, plus the paths that carry the name
#   -> 159 files
```

Lines that name the kind, by area (`git grep -cI -i -E 'logical-?(backup|restore)-?elasticsearch'`, bucketed by path):

| Area | Files | Lines |
| --- | ---: | ---: |
| `api/` (incl. `zz_generated.deepcopy.go`, 38 lines) | 4 | 84 |
| `config/` + `PROJECT` | 16 | 53 |
| the two controller packages | 34 | 379 |
| other `internal/` (controllers, reconcilers) | 13 | 38 |
| `pkg/` | 11 | 59 |
| `hack/` | 2 | 4 |
| `test/e2e`, `test/utils` (kind pattern; 6 with `lbesResource`/`lresResource`) | 4 | 28 |
| `fleet-manager/src/generated` | 5 | 81 |
| `fleet-manager` hand-written | 49 | 174 |
| `docs/crds/api-reference.md` (generated) | 1 | 40 |
| `docs/` hand-written + `mkdocs.yml` | 18 | 65 |
| **Total** | **157** | **1005** |

Files that do not name the kind but change with `storageSizes.elasticsearch` and its size helper: `api/v1/logicalbackup_shared.go`, `pkg/logicalbackup/sizes.go`, `pkg/logicalbackup/sizes_test.go`, `config/crd/bases/core.camunda.io_logicalbackuprdbmses.yaml` (generated), `fleet-manager/src/generated/crds/logicalbackuprdbms.ts` (generated), plus the fleet files listed in section 5.

Not touched: `README.md`, `dist/chart/README.md`, `.claude/skills/**`, `cmd/`, `internal/cli/**`, `conformance/**` (module), `config/example`, `config/prometheus`, `test/fixtures/**`, `renovate.json5`, `test/e2e/matrix/*.env`, `.github/workflows/*` (no kind names, no backup label).

## 1. API (`api/**`)

Group/version: `core.camunda.io/v1`, both kinds in `api/v1`, Go package `v1` of the `api` module.

### 1.1 Files

| File | Change |
| --- | --- |
| `api/v1/logicalbackupelasticsearch_types.go` | rename file to `logicalbackupsearch_types.go`; 26 kind lines |
| `api/v1/logicalrestoreelasticsearch_types.go` | rename file to `logicalrestoresearch_types.go`; 19 kind lines |
| `api/v1/zz_generated.deepcopy.go` | regenerated (`make generate`), 38 lines |
| `api/v1/backupschedule_types.go:28` | GoDoc: "LogicalBackupElasticsearch or LogicalBackupRDBMS" |
| `api/v1/logicalbackup_shared.go:21-31` | `LogicalBackupStorageSizes.Elasticsearch` field, JSON `elasticsearch`, GoDoc lines 24-26, 28-29 |
| `api/v1/restore_shared.go:43,73` | GoDoc "Only the Elasticsearch kind also compares the partition counts", "on the Elasticsearch kind, the partition count" |

### 1.2 Types and constants that carry the kind name

`api/v1/logicalbackupelasticsearch_types.go`:

| Line | Symbol | Note |
| --- | --- | --- |
| 23-27 | `ReasonResumeFailed` GoDoc | "Only LogicalBackupElasticsearch reports it, because only the Elasticsearch backup pauses exporting". Name stays, GoDoc changes. |
| 32-33 | `type LogicalBackupElasticsearchStep string` | `+kubebuilder:validation:Enum=PauseExporting;BackupHistory;SnapshotRecords;BackupRuntime;ResumeExporting` (values neutral, stay) |
| 35-45 | `StepPauseExporting` ... `StepResumeExporting` | names stay; their type changes to `LogicalBackupSearchStep`; GoDoc "The steps of the Elasticsearch backup procedure" |
| 48-57 | `BackupPartState`, `BackupPart*` | neutral, stay |
| 62-71 | `BackupPart` | neutral |
| 73-94 | `PinnedStorage` | name neutral; GoDoc "the Elasticsearch endpoint" (line 75), field `Endpoint` GoDoc "the Elasticsearch endpoint" (86). JSON names `searchConfig`, `endpoint`, `bucketRef`, `bucketLocation` neutral |
| 97 | `LogicalBackupElasticsearchSpec` | GoDoc line 101 "Its secondary storage must be Elasticsearch" |
| 106 | `LogicalBackupElasticsearchStatus` | fields: `historySnapshots` GoDoc "names the Elasticsearch snapshots", `storage` GoDoc "records the Elasticsearch destination", `workloadConfigHash` "the Elasticsearch endpoint", `version` "An Elasticsearch backup restores only to the same version" (179), `unreachableSince` "the management API or Elasticsearch". No JSON name of the status carries the engine except via `storageSizes` (shared type). |
| 285-291 | markers | `+kubebuilder:resource:path=logicalbackupelasticsearches,shortName=lbes`; print columns Phase (`.status.phase`), Step (`.status.step`), Backup ID (`.status.backupId`), Age. No `categories`, no `singular` marker (singular defaults to lower kind). |
| 293-306 | `LogicalBackupElasticsearch` GoDoc | "with Elasticsearch secondary storage" |
| 307 | `type LogicalBackupElasticsearch struct` | |
| 316 | XValidation message | "spec is immutable: a backup is one-shot..." neutral |
| 325-344 | methods `GetStatusConditions`, `GetKind` (returns `"LogicalBackupElasticsearch"`, line 333), `SetObservedGeneration`, `Terminal` | `GetKind` string feeds events, metrics, claim Lease holders and writer Lease identities |
| 348 | `LogicalBackupElasticsearchList` | |
| 355 | `SchemeBuilder.Register(&LogicalBackupElasticsearch{}, &LogicalBackupElasticsearchList{})` | |

`api/v1/logicalrestoreelasticsearch_types.go`:

| Line | Symbol | Note |
| --- | --- | --- |
| 26 | `LogicalRestoreElasticsearchSpec` | `backupRef` GoDoc "the completed LogicalBackupElasticsearch" (28); JSON `backupRef`, `targetClusterRef` neutral |
| 41 | `LogicalRestoreElasticsearchStatus` | GoDoc of `backend` "the Elasticsearch that the restore writes", `recoveryHeld` "because Elasticsearch can still recover", `recoveryUnknownSince` "from Elasticsearch", `repository` "the Elasticsearch snapshot repository ... on the Elasticsearch of the target", `restoredSnapshots` "asked Elasticsearch". JSON names neutral. |
| 90-96 | markers | `+kubebuilder:resource:path=logicalrestoreelasticsearches,shortName=lres`; print columns Phase, Backup (`.spec.backupRef.name`), Target (`.spec.targetClusterRef.name`), Age |
| 98-118 | `LogicalRestoreElasticsearch` GoDoc | "restores one completed LogicalBackupElasticsearch ... into its Elasticsearch" |
| 119 | `type LogicalRestoreElasticsearch struct` | |
| 133 | XValidation message | neutral |
| 141-157 | `GetStatusConditions`, `GetKind` (`"LogicalRestoreElasticsearch"`, line 149), `SetObservedGeneration`, `Terminal` | |
| 162 | `LogicalRestoreElasticsearchList` | |
| 169 | `SchemeBuilder.Register(...)` | |

### 1.3 JSON field names that change

- `status.storageSizes.elasticsearch` (`api/v1/logicalbackup_shared.go:31`, `Elasticsearch *resource.Quantity json:"elasticsearch,omitempty"`). The type `LogicalBackupStorageSizes` is shared with `LogicalBackupRDBMS`, so the RDBMS CRD schema (`config/crd/bases/core.camunda.io_logicalbackuprdbmses.yaml:1228-1233`) and its generated TS type change too, although the RDBMS kind never sets the field. Go field `Elasticsearch` -> `Search`.
- No other JSON name in the two kinds or in `BackupSchedule`, `CamundaCluster`, `PointInTimeRestore` names the engine or the kind.

### 1.4 Enums, labels, finalizers, Leases

- **No enum value names either kind.** `BackupSchedule` has no backup-kind field: `api/v1/backupschedule_types.go:26-31` picks the kind from the storage type of the cluster (GoDoc only). `CamundaCluster` backup spec (`camundacluster_backup_types.go`) has no kind enum; line 245 GoDoc "only on a cluster with Elasticsearch storage" is the engine. `LogicalBackupRef` (`restore_shared.go:51-57`) holds only a name. The only enum with `elasticsearch` is `SearchEngine` (`searchconfig_types.go:24-28`), which stays.
- Phases (`LogicalBackupPhase`, `LogicalRestorePhase`), step values, part states: neutral.
- Condition types and reasons: none carries the kind. `ConditionElasticsearchReady` (`searchserver_types.go:115`) stays.
- Finalizers: `logicalbackup.Finalizer` = `core.camunda.io/backup-artifacts`, restore hold finalizer `core.camunda.io/suspension-hold` (seen in `test/utils/customresources_test.go:134`). Neutral, stay.
- Annotations: `camunda.io/keep-claim` (`pkg/clusterclaim/claim.go:92`) neutral. Snapshot metadata key `camunda-operator/backup-uid` (`statemachine.go:43`) neutral.
- Label keys (in `pkg/labels`, root module, not `api/`): see section 2.
- Lease / claim keys: the cluster-claim Lease holder identity is `<Kind>/<name>/<uid>` from `GetKind()` (`pkg/clusterclaim/claim_test.go:198-199,350`); writer Leases name `<Kind> <ns>/<name>` (`internal/controller/logicalrestoreelasticsearch/fixtures_test.go:895`). Both change through `GetKind()`, no Lease name constant to edit. `pkg/clusterclaim/claim.go:374-380` keys the `holderKinds` map on the kind string (must change in the same commit as `GetKind`).

### 1.5 PROJECT entries

`PROJECT:76-84` (`kind: LogicalBackupElasticsearch`, group core, `path: github.com/konsole-is/camunda-operator/api/v1`, `controller: true`, `namespaced: true`, `crdVersion: v1`) and `PROJECT:138-146` (`kind: LogicalRestoreElasticsearch`, same shape). See section 8.

## 2. Go packages and files

### 2.1 Controller packages (package name changes)

| Package | Files | Lines | Imported by | `Named(...)` |
| --- | ---: | ---: | --- | --- |
| `internal/controller/logicalbackupelasticsearch` | 16 (11 `_test.go`) | 7562 | 1: `internal/reconcilers/reconcilers.go:50` | `controllerName = "logicalbackupelasticsearch"` (`controller.go:59`), `Named(controllerName)` (`controller.go:322`) |
| `internal/controller/logicalrestoreelasticsearch` | 18 (12 `_test.go`) | 5067 | 1: `internal/reconcilers/reconcilers.go:52` | `controllerName = "logicalrestoreelasticsearch"` (`controller.go:78`), `Named(controllerName)` (`controller.go:463`) |

Per package: `package` clause in every file (16 and 18 lines); kind name 184 and 143 lines; `lres`/`lbes` as words 2 and 186 lines (the restore package uses `lres` as the variable name of the restore object throughout; `restore` is taken by the import of `pkg/restore`, so a rename needs another name, such as `lrs`, or `lres` stays); other `elasticsearch` mentions 270 and 259 lines (mostly comments about the engine).

Exported symbols inside: `Options`, `Reconciler`, `New`, `SetupWithManager` - names neutral, package path changes.

Unexported names that carry the kind or the engine:

| Where | Name | Side | Decision |
| --- | --- | --- | --- |
| backup `controller.go:59` | `controllerName = "logicalbackupelasticsearch"` | kind | change to package name |
| backup `controller.go:61` | `consumer = "an Elasticsearch backup"` | kind (names the backup kind in a message) | change, see section 7 |
| backup `controller.go:66` | `clusterRefField = "logicalbackupelasticsearch.spec.clusterRef"` | kind (index names are global to the manager) | change |
| restore `controller.go:78` | `controllerName = "logicalrestoreelasticsearch"` | kind | change |
| restore `controller.go:80` | `consumer = "an Elasticsearch restore"` | kind | change |
| restore `controller.go:86,90` | `clusterRefField`, `backupRefField` = `"logicalrestoreelasticsearch.spec.*"` | kind | change |
| backup `admit.go:528` | `elasticsearchSize` method | backup side (feeds `storageSizes`) | rename with the field (`searchSize`) |
| backup `finalizer.go:324` | `finalizerElasticsearch` | borderline: builds the `esadmin` client for the deletion; client stays ES-named | rename to `finalizerSearch` for consistency, optional |
| restore `secondary.go:300` | `elasticsearchFailure` | borderline: wraps `esadmin` errors into a pre-check failure | optional rename (`searchFailure`) |
| restore `fixtures_test.go:76` | `elasticsearchSnapshots` | test data of snapshot names | optional |
| tests | `TestLogicalBackupElasticsearchController`, `TestLogicalRestoreElasticsearchController` (suite_test.go) | kind | change |
| backup `statemachine.go:664-697` | `pinnedStorageMatches` | already engine-neutral since #1315 (`storage.Engine.DisplayName`) | no change beyond the type |

Event reasons (`controller.go:94-102` backup: `BackupStarted`, `BackupCompleted`, `BackupStepFailed`, `ResumeFailed`, `ArtifactsUnreachable`, `DeletionWaiting`; restore `recovery.go:38-48`: `RecoveryHeld`, `RecoveryEnded`, `RecoveryUnknown`; `restore.EventReasonCompleted/Failed`): all neutral, stay. Event recorder and metrics recorder are named `controllerName` (`controller.go:301-306` backup), so **the `controller` label of every ocf metric series and the event source change**. No dashboard or alert in `config/prometheus` filters on these names (checked: `config/prometheus/observability/dashboards/ocf_operator.json` has no kind-specific names).

### 2.2 Other packages that reference the kinds (package names stay)

| Package / file | Lines | What |
| --- | --- | --- |
| `internal/reconcilers/reconcilers.go:50,52,201-203,240-242` | 8 | imports, setup entries `{"LogicalBackupElasticsearch", ...}` |
| `internal/controller/backupschedule/controller.go:117,460,462,549,573,640` | 6 | RBAC marker, creates `v1.LogicalBackupElasticsearch{}`, type switches, `Owns`/watch |
| `internal/controller/backupschedule/retention.go:102,104` | 2 | list type, error text "listing the LogicalBackupElasticsearch backups of the schedule" |
| `internal/controller/backupschedule/controller_test.go:247,332,354,526`, `retention_test.go:138` | 5 | |
| `internal/controller/logicalbackuprdbms/controller.go:171` | 1 | RBAC marker (get restores) |
| `internal/controller/logicalrestorerdbms/controller.go:190` | 1 | RBAC marker |
| `internal/controller/pointintimerestore/controller.go:225` | 1 | RBAC marker |
| `internal/controller/camundacluster/secondarystorage_test.go:456,457,470,473,1478,1799,1828,1854` | 8 | writer kind strings |
| `internal/controller/camundaoptimize/harness_test.go:324`, `precheck_test.go:126,172` | 3 | writer kind strings |
| `internal/controller/conformance/printcolumns_test.go:35,37` | 2 | `phaseFirstKinds` map |
| `internal/controller/conformance/samples_schema_test.go:52` | 1 | sample file name `core_v1_logicalrestoreelasticsearch.yaml` |
| `pkg/labels/labels.go:86-93,162-177` | 14 | `LogicalBackupElasticsearchKey`, `LogicalRestoreElasticsearchKey`, `LogicalBackupElasticsearch(name)`, `LogicalRestoreElasticsearch(name)` |
| `pkg/labels/labels_test.go:142,144,235` | 3 | |
| `pkg/clusterclaim/claim.go:99,375,377,446,454,472` (+ comments 389-390, 542) | 6 | `holderKinds` map, `keepsClusterPaused`, `recoveryHeld` type assertions |
| `pkg/clusterclaim/claim_test.go` | 16 | |
| `pkg/logicalbackup/keys.go:18` | 1 | package GoDoc |
| `pkg/logicalbackup/sizes.go:52-61,76-77` | - | `ElasticsearchSize` (exported), `RecordStorageSizes` reads `.Elasticsearch` |
| `pkg/logicalbackup/sizes_test.go`, `precheck_test.go:101,236,289` | - | size tests; consumer text "an Elasticsearch backup" |
| `pkg/restore/apply.go:28-30` | 3 | `FieldManagerLogicalRestoreElasticsearch` = `"camunda-operator/logicalrestoreelasticsearch"` |
| `pkg/restore/apply_test.go:42-43` | 2 | |
| `pkg/restore/job.go:156` | 1 | `jobKindInfixes[labels.LogicalRestoreElasticsearchKey] = "lres"` (Job name infix = CRD short name) |
| `pkg/restore/job_test.go:453,463,645-664` | 6 | golden test `TestJobGoldenLogicalRestoreElasticsearch`, golden path `testdata/golden/lres-broker-0.yaml` |
| `pkg/restore/claims_test.go:396-415,580-612` | 4+ | Job names `camunda-es-restore-lres-1`, messages "Delete that LogicalRestoreElasticsearch" |
| `pkg/restore/testdata/golden/lres-broker-0.yaml:8,9,21,80` | 3 | label key and Job name `my-cluster-lres-lres-0`; file name |

Import counts of the shared packages are irrelevant for the rename (their paths stay). `pkg/snapshotrepository`, `pkg/esadmin`, `pkg/searchengine`, `pkg/clusterstorage`: no kind names; stay.

### 2.3 Exported symbols with Elasticsearch, by side

Backup/restore side (rename):

| Symbol | Module | New |
| --- | --- | --- |
| `v1.LogicalBackupElasticsearch`, `...Spec`, `...Status`, `...List`, `...Step` | api | `LogicalBackupSearch*` |
| `v1.LogicalRestoreElasticsearch`, `...Spec`, `...Status`, `...List` | api | `LogicalRestoreSearch*` |
| `v1.LogicalBackupStorageSizes.Elasticsearch` | api | `.Search` (JSON `search`) |
| `labels.LogicalBackupElasticsearchKey`, `labels.LogicalRestoreElasticsearchKey` | root | `LogicalBackupSearchKey`, `LogicalRestoreSearchKey` |
| `labels.LogicalBackupElasticsearch(name)`, `labels.LogicalRestoreElasticsearch(name)` | root | `LogicalBackupSearch`, `LogicalRestoreSearch` |
| `restore.FieldManagerLogicalRestoreElasticsearch` | root | `FieldManagerLogicalRestoreSearch` |
| `logicalbackup.ElasticsearchSize` | root | borderline, see below |

Borderline:

- `logicalbackup.ElasticsearchSize` (`pkg/logicalbackup/sizes.go:61`): computes the restore size of "one Elasticsearch data volume" from node disk stats. Only the backup calls it, and only to fill `storageSizes.elasticsearch`. Backup side. Rename with the field (`SearchSize`). The headroom comment (85% / 95% watermarks) is Elasticsearch behavior and also true for OpenSearch.
- `v1.ReasonResumeFailed`: neutral name; GoDoc names the kind. Keep the name, change the GoDoc.
- `v1.PinnedStorage`: neutral name; GoDoc says "Elasticsearch endpoint". Keep name, neutral GoDoc.

Engine / ECK / Camunda side (stay): `v1.SearchEngineElasticsearch`, `v1.ConditionElasticsearchReady`, `camundaconfig.KeyExporterElasticsearch*` and `KeyElasticsearch*` (Camunda property names), `camundaversion` `Elasticsearch ESFloor` (`pkg/camundaversion/facts.go:98`), everything in `pkg/esadmin`, `pkg/components/eck`, `pkg/wrappers/eck`, `api/providers/v1/ecksettings_types.go`, `internal/controller/eckserver`.

### 2.4 cmd/, hack/, CLI

- `cmd/`, `internal/cli/**` (the CLI image): no kind names. No change.
- `hack/fleetchart/rules.go:48,50`: `{"core.camunda.io", "logicalbackupelasticsearches", writeVerbs}`, `{"core.camunda.io", "logicalrestoreelasticsearches", writeVerbs}`. `make helm-verify` (Chart CI job) compares the rendered fleet ClusterRole against this list and the CRDs.
- `hack/fleetscenarios/settle_test.go:257-258`: uses `"logicalbackupelasticsearch error"` as sample controller-name input. Cosmetic, optional.
- `hack/helmcrds`, `hack/helmcli`, `hack/helmfleet`, `hack/helmschema`, `hack/apireference`, `hack/tsconditions`, `hack/tsfielddocs`: no kind names; they regenerate from the new inputs.

## 3. Controller names, RBAC, CRDs, samples, chart

- Controller names: `logicalbackupelasticsearch`, `logicalrestoreelasticsearch` -> package names (AGENTS.md: "The controller name (the argument of `Named`) is the name of the package directory"). No test enforces it; keep by hand.
- Field indexer names: section 2.1.
- RBAC markers naming the plurals: 13 lines in 7 files.
  - `internal/controller/logicalbackupelasticsearch/controller.go:148,149,150` (resource, status, finalizers), `:159` (get restores).
  - `internal/controller/logicalrestoreelasticsearch/controller.go:158,159,160` (resource, status, finalizers), `:166` (`...;logicalbackupelasticsearches,verbs=get;list;watch`), `:178` (get every backup/restore kind).
  - `internal/controller/backupschedule/controller.go:117`, `logicalbackuprdbms/controller.go:171`, `logicalrestorerdbms/controller.go:190`, `pointintimerestore/controller.go:225`.
- Generated `config/rbac/role.yaml:123,125,154,156,190,192` (6 lines; `make manifests`). The rules sort by name, so the new plurals move after `logicalbackuprdbmses` / `logicalrestorerdbmses`.
- RBAC helper roles (rename files; 3 lines each): `config/rbac/logicalbackupelasticsearch_{admin,editor,viewer}_role.yaml`, `config/rbac/logicalrestoreelasticsearch_{admin,editor,viewer}_role.yaml`. Each names the plural, `/status`, and the role name.
- `config/rbac/kustomization.yaml:76-78,91-93` (6 lines).
- CRD bases (generated; delete the old files, `controller-gen` does not remove them): `config/crd/bases/core.camunda.io_logicalbackupelasticsearches.yaml` (6 lines), `core.camunda.io_logicalrestoreelasticsearches.yaml` (8 lines). Also regenerated: `core.camunda.io_backupschedules.yaml:86` (GoDoc), `core.camunda.io_logicalbackuprdbmses.yaml:1228-1233` (`storageSizes.elasticsearch`).
- `config/crd/kustomization.yaml:15,20`.
- Samples (rename files): `config/samples/core_v1_logicalbackupelasticsearch.yaml` (kind line; name `camundacluster-sample-backup`), `config/samples/core_v1_logicalrestoreelasticsearch.yaml` (kind line; name `camundacluster-sample-lres`). `config/samples/kustomization.yaml:13,18`.
- `config/example`: no reference.
- Fleet manager chart: `fleet-manager/deploy/chart/clusterrole.yaml:23,25` (plurals). Must match `hack/fleetchart/rules.go` and `fleet-manager/src/lib/k8s/kinds.test.ts` (reads the ClusterRole and the CRDs).
- Operator Helm chart: `dist/chart/templates/**` is generated and not committed; `make helm-generate` picks up the new role files. `dist/chart/README.md`: no reference.

## 4. Tests and fixtures

Unit and envtest (root module): everything in the two controller packages (23 `_test.go` files), plus the test files in section 2.2: `backupschedule/controller_test.go`, `retention_test.go`, `camundacluster/secondarystorage_test.go`, `camundaoptimize/harness_test.go`, `precheck_test.go`, `conformance/printcolumns_test.go`, `samples_schema_test.go`, `pkg/clusterclaim/claim_test.go`, `pkg/labels/labels_test.go`, `pkg/restore/apply_test.go`, `claims_test.go`, `job_test.go`, `pkg/logicalbackup/sizes_test.go`, `precheck_test.go`, `hack/fleetscenarios/settle_test.go`, `test/utils/customresources_test.go:132,143`.

Golden files: only `pkg/restore/testdata/golden/lres-broker-0.yaml` (label key, Job name infix). Update with `go test ./pkg/restore/ -run Golden -update-golden`, and rename the file with the short name. Other goldens (`pkg/components/**`, `pkg/wrappers/**`) do not name the kinds.

`test/fixtures/**` (merge, claimpolicy, labels): no reference. `make merge-fixtures`, `make claimpolicy-fixtures` unaffected.

Conformance module (`conformance/**`, including `testdata/`): no reference.

e2e (`test/e2e`, build tag `e2e`, 5 files):

| File | Lines | What |
| --- | --- | --- |
| `backup_test.go:62` | `lbesResource = "logicalbackupelasticsearches.core.camunda.io"` | |
| `backup_test.go:135-229` | `itBacksUpTheElasticsearchCluster(cluster, elasticsearch, storageConfig)`; `v1.LogicalBackupElasticsearch{...}`, `Kind: "LogicalBackupElasticsearch"`, `It("completes a LogicalBackupElasticsearch ...")`, `By(...)` | |
| `restore_test.go:70` | `lresResource = "logicalrestoreelasticsearches.core.camunda.io"` | |
| `restore_test.go:161-313` | `itRestoresTheElasticsearchCluster(...)`; both kinds; `labels.LogicalRestoreElasticsearch(esRestore)` (272, 313) | |
| `camundacluster_test.go:255,258,276,277` | cleanup with `lresResource`/`lbesResource`; calls of the two helpers | |
| `upgrade_test.go:130,195` | `lbesResource`; `itBacksUpTheElasticsearchCluster` | |
| `helpers_test.go:377-378` | failure dump `kubectl get ...logicalbackupelasticsearches,...logicalrestoreelasticsearches...` | |
| `helpers_test.go:589,592` | `customResourceKinds` list | |

Object names `camunda-es-backup`, `camunda-es-restore-source`, `camunda-es-restore` and `esBackupName`, `esRestoreBackup`, `esRestore` name the flow on an ECK Elasticsearch server: borderline, can stay. The helper names `itBacksUpTheElasticsearchCluster` / `itRestoresTheElasticsearchCluster` take an `elasticsearch` argument (the ECK server name): they name the engine of the flow, but the issue lists them; rename to `itBacksUpTheSearchCluster` / `itRestoresTheSearchCluster` if the planner wants kind-aligned names.

CI: `.github/workflows/test-e2e.yml:63-128` label filters are `manager || camundacluster || ...`. The backup and restore specs run inside `Describe("CamundaCluster", Label(utils.LabelCamundaCluster))` (`camundacluster_test.go:206`) and `upgrade_test.go:57`. **No label, job name, or filter names the kinds.** `test/utils/workflow_test.go` (`TestWorkflowJobsClaimEveryLabel`) unaffected.

## 5. Fleet manager (`fleet-manager/**`)

61 files touched (`kind` pattern 54 files / 255 lines, plus `storageSizes`, `elasticsearchBackups`, `backupsES`/`restoresES`): 6 generated, 22 source, 24 tests, 4 fixtures, 3 stories, 1 page-scenario spec, 1 chart.

### 5.1 Generated (`make fleet-generate`; the TS generator deletes `src/generated/crds` first, `scripts/generate-crd-types.mts:157`)

- `src/generated/crds/logicalbackupelasticsearch.ts` -> `logicalbackupsearch.ts` (exports `LogicalBackupElasticsearch` type; 8 lines).
- `src/generated/crds/logicalrestoreelasticsearch.ts` -> `logicalrestoresearch.ts` (10 lines).
- `src/generated/crds/backupschedule.ts:37` (GoDoc), `src/generated/crds/logicalbackuprdbms.ts:965` (`storageSizes`).
- `src/generated/conditions.ts:122-138`: `coreLogicalBackupElasticsearchConditionTypes`, `CoreLogicalBackupElasticsearchConditionType`, `coreLogicalRestoreElasticsearchConditionTypes`, `CoreLogicalRestoreElasticsearchConditionType` (not imported by hand-written code).
- `src/generated/fielddocs.ts`: 58 lines, including `status.storageSizes.elasticsearch` at 3961, 4119.
- Hand-written imports of the generated files (5): `src/lib/k8s/kinds.ts:29,31`, `src/components/setup/releases/rollout-sources.ts:4`, `src/lib/usage/contracts.ts:13`.

### 5.2 Hand-written source (22 files)

| File | Lines with the kind |
| --- | --- |
| `src/lib/k8s/kinds.ts:29,31,78,80,242-257` | type imports, `KindMap` entries with plurals |
| `src/lib/policy/backups.ts:1,3,32,36,102,129` | `BackupKind`, restore kind union, lists |
| `src/lib/write/run-change.ts:578,671,676,681` | kind lists, backup<->restore map |
| `src/lib/usage/contracts.ts:13,202,389,788,796` | `elasticsearchBackups` source field |
| `src/components/cluster/backup-actions.ts:53,168,169,266,268,292,296-297,401,412` | kind switch; user texts "An Elasticsearch backup", "with its Elasticsearch snapshots", "deletes the Camunda indices in Elasticsearch" |
| `src/components/cluster/backups.ts:16,18,536,541` | `Resource<...>` unions; `["Elasticsearch", status.storageSizes?.elasticsearch]` |
| `src/components/cluster/backups-tab.tsx:96,213,217` | `BACKUP_KINDS`, `RESTORE_KINDS` |
| `src/components/cluster/backup-slots.tsx:62,79` | |
| `src/components/cluster/backup-warning.ts:71` | |
| `src/components/cluster/cluster-view.tsx:122,126,249,259,357,359,435,437` | `backups.elasticsearch`, `restores.elasticsearch` page data keys, `backupsES`, `restoresES` |
| `src/components/cluster/delete-cluster-model.ts:45,265`, `delete-cluster.tsx:96-133` | `backups.elasticsearch` |
| `src/components/fleet-view/fleet-view.tsx:88,485-545` | |
| `src/components/setup/connections/impact.ts:16,28`, `source-kinds.ts:17`, `sources.ts:74-155` | `elasticsearchBackups` |
| `src/components/setup/releases/rollout-sources.ts:4,28,50-72`, `rollout.ts:164,328`, `source-kinds.ts:22` | `elasticsearchBackups` |
| `src/app/fleet/load.ts:35,52,70`, `src/app/fleet/clusters/[namespace]/[name]/load.ts:59-170`, `.../delete/load.ts:40-68` | server loads, `backupsES` |

Property names derived from the kind (rename for coherence, not required by any gate): `elasticsearchBackups` (14 files, 25 lines), `backups.elasticsearch` / `restores.elasticsearch` page-data keys (7 files, 8 lines plus readers), `backupsES` (6 files, 17 lines), `restoresES` (2 files, 5 lines).

### 5.3 The string `"elasticsearch"` as a backup storage kind

`backup-actions.ts:53`: `if (storage.kind === "elasticsearch") return "LogicalBackupElasticsearch";`. `storage.kind` is `BackupStorage.kind` (`components/cluster/backups.ts:257-266`), set by `backupStorageOf` (`backups.ts:342-351`) when `storageContractOf` finds `spec.storage.search` (a `SearchConfig`). The same value comes from `lib/clusters/storage-contract.ts:8-16,48` (`type: "elasticsearch"` for a SearchConfig, `storageTypeOf`).

**Decision: it is neither the engine nor derived from the kind or from `storageSizes`.** It does not read `SearchConfig.spec.engine` (the engine enum), and it does not come from the kind name or the status field. It is the fleet manager's own label for "search storage" (Go equivalent `clusterstorage.KindSearch = "search"`, `pkg/clusterstorage/storage.go:55`), kept from the time when Elasticsearch was the only search engine. Only the right-hand side of line 53 changes in #1313. The label itself has the same smell (it says "elasticsearch" for any search engine) and is used outside backups: `cluster-header.tsx:20,27`, `lib/clusters/storage.ts:209`, `lib/policy/builtins.ts:39,55,70`, `lib/clusters/attachments.ts:39`, `backups-tab.tsx:96`, create-flow stories. Renaming it to `"search"` is a separate, fleet-only change (or a deliberate extension of this one).

`backups.ts:541` displays the size row label `"Elasticsearch"`: it reads `storageSizes.elasticsearch`, which changes. The label can show the engine of the cluster's `SearchConfig` or a neutral "Search".

### 5.4 Tests, stories, fixtures, scenarios

- Tests (24): `src/app/fleet/clusters/[namespace]/[name]/actions.test.ts` (9), `src/app/fleet/load.test.ts` (2), `src/app/setup/releases/actions.test.ts`, `load.test.ts`, `components/cluster/backup-actions.test.ts` (15), `backup-actions-view.test.tsx` (4), `backup-slots.test.tsx` (14), `backups.test.ts` (5, incl. `storageSizes: { ..., elasticsearch: ... }` at 132), `backup-warning.test.ts`, `cluster-view.test.tsx`, `delete-cluster-model.test.ts`, `delete-cluster.test.tsx`, `fleet-view/attention.test.ts`, `fleet-view.test.tsx`, `model.test.ts`, `setup/releases/rollout-sources.test.tsx`, `rollout.test.ts`, `lib/policy/backups.test.ts` (7), `lib/usage/contracts.test.ts` (9), `lib/write/run-change.test.ts` (12), `test/k8s/no-secret-values.test.ts:426`, `test/k8s/writer.test.ts:1246,1253` (envtest; needs the new CRD installed). `src/lib/k8s/kinds.test.ts` names no kind but asserts `KindMap` equals the CRDs in `config/crd/bases` and that the chart ClusterRole grants them.
- Stories (3): `backups-tab.stories.tsx:73,83,92,106,116` (`storageSizes.elasticsearch` at 83), `delete-cluster-view.stories.tsx:25,193`. Story names `BackUpNowOnElasticsearch` (`backup-actions.stories.tsx:155`) and `ElasticsearchWithBackupsAndARunningRestore` (`backups-tab.stories.tsx:223`) describe a cluster on Elasticsearch: engine, stay.
- Fixtures (4): `components/fleet-view/fixtures.ts:92`, `setup/releases/rollout-fixtures.ts:222-229`, `setup/connections/fixtures.ts:283`, `setup/releases/fixtures.ts:145` (`elasticsearchBackups: []`).
- Page scenarios: `e2e/scenarios/backups.spec.ts:30` GETs `/apis/core.camunda.io/v1/namespaces/team-a/logicalbackupelasticsearches/${name}`. The scenario `cluster-es-backups` (`scenario.yaml`, `objects.yaml`) holds no backup object (envtest reaches no bucket) and its name names the engine: stays. `make fleet-scenarios` still runs per CLAUDE.md, expect no diff.
- Docs screenshot `docs/fleet-manager/images/cluster-backups-tab.png`: neutral name; the tab shows no kind name (`backups-tab.tsx` uses the kind only in React keys). No re-shot needed unless the size label changes in a shot.

## 6. Docs

Hand-written (18 files, 65 lines naming the kinds), plus `docs/crds/api-reference.md` (generated by `make api-docs`, 40 lines, 21 anchors).

| File | Kind lines | Notes |
| --- | ---: | --- |
| `docs/crds/logicalbackupelasticsearch.md` | 8 | rename page to `logicalbackupsearch.md`; title; `kubectl get lbes` (7, 123); `status.storageSizes` (93); link `api-reference.md#logicalbackupelasticsearch` (99); 17 Elasticsearch mentions |
| `docs/crds/logicalrestoreelasticsearch.md` | 7 | rename page; `kubectl get lres` (5); sample name `my-cluster-lres` (15); label key (165); link `api-reference.md#logicalrestoreelasticsearch` (210); 25 Elasticsearch mentions |
| `docs/crds/index.md` | 5 | table rows, "Restore one Elasticsearch backup" (70) |
| `docs/crds/camundacluster.md` | 8 | 5 links |
| `docs/crds/backupschedule.md` | 5 | 2 links; "For an Elasticsearch backup" (137) |
| `docs/crds/objectstorageconfig.md` | 3 | 2 links |
| `docs/crds/camundaoptimize.md`, `pointintimerestore.md`, `searchconfig.md`, `logicalbackuprdbms.md`, `logicalrestorerdbms.md` | 2,2,2,2,1 | links |
| `docs/guides/backup.md` | 6 | 4 links; `kubectl get lbes` (205); YAML `kind:` (193); "An Elasticsearch backup that runs" etc. (229, 238, 282) |
| `docs/guides/operations.md` | 5 | table row with short name `lres` (251); `kubectl get pitr,lres,lrrdbms` (289); label key (341); links (251, 347) |
| `docs/guides/secondary-storage.md:14`, `upgrade-8-9-to-8-10.md:162` | 1, 1 | links |
| `docs/fleet-manager/backups.md` | 3 | links (16, 69), YAML `kind:` (20); fleet text "An Elasticsearch backup needs it." (37) |
| `docs/architecture.md:9,83` | 2 | example kind; label key table |
| `mkdocs.yml:145,150` | 2 | nav entries |

Links to the two CRD pages: 33 in 16 files (`git grep -nI -o -E '\(([./]*crds/)?logical(backup|restore)elasticsearch\.md(#[a-z0-9-]+)?\)' -- docs`), 4 of them inside the two pages themselves. Anchors used into those pages: `#deletion` (2), `#status` (1), `#a-backup-more-than-one-minor-newer-than-the-brokers` (1), `#after-a-failure-or-a-delete` (2), `#the-backend` (1), `#why-the-downgrade-is-safe-here` (1). They survive if the headings stay. `mkdocs.yml` sets no `validation:` block, so `mkdocs build --strict` catches a missing page, not a missing anchor.

`README.md`, `dist/chart/README.md`, `.claude/skills/**`: no reference.

## 7. Texts that name Elasticsearch where no engine is resolved

| Location | Text | Names |
| --- | --- | --- |
| `internal/controller/camundaoptimize/finalizer.go:65` | `"Removed the Elasticsearch exporter settings from CamundaCluster %q"` | the product/exporter (Camunda's Elasticsearch exporter). Engine side, not part of #1313. |
| `internal/controller/logicalrestoreelasticsearch/recovery.go:94` | `"The restore keeps its backend until Elasticsearch finishes the recovery of the restored indices"` | the engine (product). The recovery hold runs after a failure or a delete, without a resolved `storage.Engine`. |
| `recovery.go:131-132` | `"The restore gives its backend back, but Elasticsearch can still recover the restored indices. It did not read the recovery for %s: %s"` | engine |
| `recovery.go:147-148` | `"Elasticsearch recovers no more of the restored indices, and the restore gives its backend back. A restored primary shard gets no node, so its index stays red"` | engine |
| `recovery.go:157` | `"Elasticsearch finished the recovery of the restored indices, and the restore gives its backend back"` | engine |
| `recovery.go:225` | `elasticsearchFailure("reading the recovery of the restored indices", err)` | helper name only (engine client) |
| `internal/controller/logicalrestoreelasticsearch/compatibility.go:169-171` | `"the backup was taken with Camunda %s and the target cluster runs %s. An Elasticsearch backup restores only with the exact version it was taken with, because that version is part of every snapshot name"` | the **kind** ("An Elasticsearch backup" = a `LogicalBackupElasticsearch`) |
| `internal/controller/logicalbackupelasticsearch/controller.go:61` | `const consumer = "an Elasticsearch backup"` | the **kind**. Used in `logicalbackup.PreCheck` (`admit.go:78`) and `clusterstorage.Require` (`admit.go:511`) -> "CamundaCluster ns/name names the DatabaseConfig x in spec.storage.database, and an Elasticsearch backup needs a search engine" (`pkg/clusterstorage/storage.go:117`). Tests: `pkg/logicalbackup/precheck_test.go:101,236`. Fleet copy: "An Elasticsearch backup needs it." (`backup-actions.ts:169`, docs `fleet-manager/backups.md:37`). |
| `internal/controller/logicalrestoreelasticsearch/controller.go:80` | `const consumer = "an Elasticsearch restore"` | the **kind**. Used at `compatibility.go:79`; test `compatibility_test.go:73`. |
| `pkg/snapshotrepository/settings.go:131-135` | `"the endpoint of ObjectStorageConfig %q is one that Elasticsearch cannot address: an azure repository takes an endpoint suffix of the form https://<account>.blob.<suffix>, with no port, path, query, fragment, or credentials"` | the engine (product). Not part of the kind rename; it changes when the repository settings become engine-aware. |
| `internal/controller/logicalbackupelasticsearch/statemachine.go:664-697` `pinnedStorageMatches` | today: `"the storage contract of the cluster changed from SearchConfig %q to %s %q mid-run; the set must stay on one cluster"` (kind check first), `"the storage contract of the cluster changed from %q to %q mid-run; ..."` (only when the names differ), `"the %s endpoint of %q changed from %q mid-run; ..."` with `storage.Engine.DisplayName` | **Already fixed at head** by 91f786539 (#1315): the kind check comes first, so the same-name case now reads `changed from SearchConfig "storage" to DatabaseConfig "storage"` (test `statemachine_test.go:595-612`). The endpoint message names the resolved engine. Nothing left to do. |

Other kind-naming texts (error wraps and messages): `logicalbackupelasticsearch/admit.go:303`, `serialization.go:57` ("listing LogicalBackupElasticsearch"), `controller.go:317`; `logicalrestoreelasticsearch/admit.go:345,349,358,422`, `controller.go:418,431`; `backupschedule/retention.go:104`. They change with the kind name.

## 8. How the repo renames a kind

- Kubebuilder v4 has no rename and no delete. AGENTS.md: remove a kind by deleting its `resource:` block from `PROJECT` by hand, with the types file, controller, CRD base, RBAC role files, sample, and the three `config/{crd,rbac,samples}/kustomization.yaml` entries, and say in the PR body that `PROJECT` was hand-edited and why. Add a kind with `kubebuilder create api`.
- Precedents (no commit subject says "rename"; these are renames in effect):
  - `1f86f4bcd feat(api): replace SecondaryStorageConfig with spec.storage and SearchConfig (#1234)`: `PROJECT` diff removes the `SecondaryStorageConfig` block (line 81) and appends a `SearchConfig` block at the end. Body: "Kubebuilder has no command that removes a kind, so the PROJECT block is removed by hand."
  - `8fc6a77b1 feat(api): make DatabaseServer neutral and serve it by class (#1250)`: removes `DatabaseServerPreset`, appends `DatabaseServerClass` (core) and `CloudNativePGSettings` (providers). Body: "PROJECT is edited by hand. Kubebuilder scaffolds a core kind under api/core/v1, so the class block now points at api/v1".
  - `0f76ddc17 refactor(api): move the Elasticsearch kinds to providers.camunda.io (#1239)`: group move, both blocks removed by hand and added under providers.
- In practice for #1313:
  1. `PROJECT`: remove the blocks at lines 76-84 and 138-146 by hand; append two blocks with `kind: LogicalBackupSearch` / `LogicalRestoreSearch`, `group: core`, `controller: true`, `namespaced: true`, `crdVersion: v1`, `domain: camunda.io`, `path: github.com/konsole-is/camunda-operator/api/v1`, `version: v1`. `kubebuilder create api --group core --version v1 --kind LogicalBackupSearch --resource --controller=false` would write the block with `path: .../api/core/v1` and no `controller: true`, so both fields need a hand fix either way (as in #1250).
  2. Files kubebuilder would scaffold, and how they differ from the moved files: `api/core/v1/logicalbackupsearch_types.go` (empty spec/status, `init` with a scheme call; here it must live at `api/v1` and register with `SchemeBuilder.Register`); a new `groupversion_info.go` for `api/core/v1` (not wanted); `config/samples/core_v1_logicalbackupsearch.yaml` (TODO spec); `config/rbac/logicalbackupsearch_{admin,editor,viewer}_role.yaml` (identical shape to today's files); entries in the three kustomizations; `cmd/main.go` scheme import and `AddToScheme` lines at the scaffold markers (must be removed; the core group is already in `internal/manager.AddToScheme`); with `--controller=true`, a controller under `internal/controller/core/` and a setup block in `cmd/main.go` (must move into `internal/reconcilers.Setup`). The realistic path is `git mv` of the existing files (keeps history and content), with the `PROJECT` blocks edited by hand, and the PR body saying so, as #1234 and #1250 did.

## 9. Risks, ordering, size

### 9.1 What breaks on a partial rename

- **Go compile across modules.** The `api` types are used by the root module and by `test/e2e` (tag `e2e`, not compiled by `go test ./...`). Rename the types, the deepcopy, every user, and `go vet -tags=e2e ./test/e2e/` in one commit.
- **`GetKind()` and string maps.** `pkg/clusterclaim/claim.go:374-380` `holderKinds` keys on the kind string; a kind missing there makes a holder keep its claim forever (no compile error). `internal/controller/conformance/printcolumns_test.go:35,37` `phaseFirstKinds`, `samples_schema_test.go:52` sample file name, `internal/reconcilers/reconcilers.go` setup names.
- **Stale CRD bases.** `make manifests` writes the new bases but does not delete `core.camunda.io_logical*elasticsearches.yaml`. A stale base keeps a CRD in envtest, in `kinds.test.ts` (requires a `KindMap` entry for every CRD), in `hack/fleetchart -crds`, and in `tsfielddocs`. Delete them in the same commit, and the CRD kustomization entries.
- **`config/rbac/role.yaml`** is generated from 13 markers in 7 files; any missed marker leaves the old plural or drops a grant (the restore controller reads backups at `logicalrestoreelasticsearch/controller.go:166`, PITR and the RDBMS controllers read both kinds for claims).
- **Fleet manager**: `make fleet-generate` renames `src/generated/crds/*.ts`; 5 hand-written files import them, so `tsc --noEmit` (`make fleet-lint`) fails until `kinds.ts`, `rollout-sources.ts`, `contracts.ts` follow. `kinds.test.ts` fails until `KindMap` and `deploy/chart/clusterrole.yaml` match the CRDs. `make helm-verify` (Chart workflow, not in the CLAUDE.md gate list) fails until `hack/fleetchart/rules.go` matches the chart and the CRDs. `make fleet-generate` drift check (`git status --porcelain fleet-manager/src/generated`) fails if the generator is not rerun after the API change.
- **`make api-docs`** drift check fails until `docs/crds/api-reference.md` is regenerated; two hand pages link anchors `#logicalbackupelasticsearch` / `#logicalrestoreelasticsearch` there.
- **mkdocs** `--strict` fails on the renamed pages until `mkdocs.yml` nav and the 33 relative links change.
- **Golden** `pkg/restore/testdata/golden/lres-broker-0.yaml` fails when the label key or the Job infix changes; regenerate with `-update-golden` and rename the file if the short name changes.
- **e2e**: `helpers_test.go` failure dump and `customResourceKinds` call `kubectl get` with the plurals; an old plural makes kubectl fail. CI label filters do not name the kinds, so no workflow change.
- **Renovate regex managers**: none matches the kinds (`renovate.json5` matches images and `ELASTICSEARCH_VERSION`). No risk.
- **`storageSizes` field rename** also changes the RDBMS CRD schema and its generated TS type, because `LogicalBackupStorageSizes` is shared. It is in scope per the issue, but the change reaches into an out-of-scope kind's generated files.
- **Metrics/events**: the `controller` label value of ocf metrics changes with the controller name; no shipped dashboard or alert filters on it.
- **`make docs-sentences`**: rewritten prose in docs must still pass the sentence rules.

### 9.2 Proposed task order (each commit green)

1. **Shared constants and texts that do not depend on the kind name** (optional pre-step, root module only): neutral `consumer` texts ("a search backup", "a search restore"), the compatibility message, GoDoc of `ReasonResumeFailed`, `PinnedStorage`, `restore_shared.go`. Tests that assert those texts change in the same commit. Gates: `go test ./...`, lint.
2. **API + Go + generated config in one commit** (cannot be split: types, deepcopy, CRDs, RBAC, and every Go user compile together):
   - `git mv` the two types files; rename types, list, step type, `GetKind` strings, markers (`path=`, `shortName=`), `storageSizes` field and JSON; `make manifests generate`; delete the old CRD bases.
   - `git mv` the two controller packages; package clauses; `controllerName`; index field names; `internal/reconcilers` imports and setup names.
   - `pkg/labels` keys and constructors; `pkg/restore` field manager and `jobKindInfixes` (+ golden regen and rename); `pkg/clusterclaim` map and assertions; `pkg/logicalbackup` (`SearchSize`, `RecordStorageSizes`, package GoDoc).
   - RBAC markers in the 7 files; `config/rbac` role files (`git mv`) and kustomization; `config/crd/kustomization.yaml`; samples (`git mv`) and kustomization; `PROJECT` hand edit.
   - Every Go test and `test/e2e` + `test/utils` reference; `hack/fleetscenarios/settle_test.go` (optional).
   - `make api-docs` (regenerated reference) - must land here because the drift check runs on every PR.
   - Fleet manager in the same commit or immediately next within the same PR: `make fleet-generate` is a drift gate on any `api/` change (CLAUDE.md), so the generated TS, `kinds.ts`, the 5 importers, `deploy/chart/clusterrole.yaml`, and `hack/fleetchart/rules.go` must change together for `fleet-lint`, `fleet-test`, and `helm-verify` to pass.
   - Gates: `go test ./...`, `go -C api test ./...`, `go -C conformance test ./...`, `make lint`, `make manifests generate` + porcelain, `make api-docs` + porcelain, `go vet -tags=e2e ./test/e2e/`, `make fleet-generate` + porcelain, `make fleet-lint`, `make fleet-test`, `make fleet-scenarios` (expect no diff), `make helm-verify`.
3. **Fleet manager naming pass** (no gate forces it): `elasticsearchBackups`, `backups.elasticsearch`/`restores.elasticsearch` keys, `backupsES`/`restoresES`, user texts in `backup-actions.ts`, size label in `backups.ts:541`, tests, stories, fixtures, `backups.spec.ts:30`. Gates: `fleet-lint`, `fleet-test`, `fleet-build`, `fleet-stories-test`, `fleet-scenarios-test`.
4. **Docs**: `git mv` the two CRD pages, `mkdocs.yml` nav, 33 links, short names in `kubectl get` lines, label keys, YAML examples, `docs/architecture.md`, `docs/fleet-manager/backups.md`, CRD index; prose that says "Elasticsearch backup" for the kind. Gates: `mkdocs build --strict`, `make docs-sentences`. Steps 3 and 4 can run in parallel after step 2. If one PR, docs can also go into step 2 (CLAUDE.md: docs change with the code), which avoids a commit where the docs name a kind that no longer exists.
5. **e2e helper names** (optional): `itBacksUpTheElasticsearchCluster` / `itRestoresTheElasticsearchCluster`, `lbesResource`/`lresResource` (the constants must change in step 2 if their values change; the identifiers can change here). Gate: `go vet -tags=e2e ./test/e2e/`; the e2e run itself is in CI (CamundaCluster job).

### 9.3 Size by category (files touched)

| Category | Files | Of which renamed (`git mv`) |
| --- | ---: | ---: |
| API types + deepcopy + shared GoDoc (`api/v1`) | 6 | 2 |
| Controller packages | 34 | 34 (2 directories) |
| Other controllers + reconcilers | 13 | 0 |
| `pkg/` (labels, clusterclaim, restore, logicalbackup incl. sizes, golden) | 14 | 1 (golden) |
| `hack/` | 2 | 0 |
| `config/` + `PROJECT` (incl. RDBMS CRD regen) | 17 | 10 (2 CRD bases replaced, 6 roles, 2 samples) |
| `test/e2e` + `test/utils` | 6 | 0 |
| Fleet manager generated | 6 | 2 |
| Fleet manager hand-written (src 22, tests 24, fixtures 4, stories 3, scenario spec 1, chart 1) | 55 | 0 |
| Docs generated (`api-reference.md`) | 1 | 0 |
| Docs hand-written + `mkdocs.yml` | 18 | 2 |
| **Total** | **~172** | **~51** |

## 10. What an external consumer of `api` and `conformance` sees change

`api` module (`github.com/konsole-is/camunda-operator/api/v1`):

- Kinds and GVKs: `core.camunda.io/v1, Kind=LogicalBackupElasticsearch` and `...LogicalRestoreElasticsearch` disappear; `LogicalBackupSearch`, `LogicalRestoreSearch` appear. Resources `logicalbackupelasticsearches`, `logicalrestoreelasticsearches` -> new plurals; short names `lbes`, `lres` -> new.
- Types removed/renamed: `LogicalBackupElasticsearch`, `LogicalBackupElasticsearchSpec`, `LogicalBackupElasticsearchStatus`, `LogicalBackupElasticsearchList`, `LogicalBackupElasticsearchStep`, `LogicalRestoreElasticsearch`, `LogicalRestoreElasticsearchSpec`, `LogicalRestoreElasticsearchStatus`, `LogicalRestoreElasticsearchList`, and their generated `DeepCopy`, `DeepCopyInto`, `DeepCopyObject` methods and `GetStatusConditions`, `GetKind`, `SetObservedGeneration`, `Terminal`.
- Constants whose type changes: `StepPauseExporting`, `StepBackupHistory`, `StepSnapshotRecords`, `StepBackupRuntime`, `StepResumeExporting` (values stay).
- Field: `LogicalBackupStorageSizes.Elasticsearch` -> `.Search`; JSON `status.storageSizes.elasticsearch` -> `status.storageSizes.search` on both backup kinds (also on `LogicalBackupRDBMS`, which never sets it).
- Unchanged: `PinnedStorage`, `BackupPart`, `BackupPartState`, `LogicalBackupPhase`, `LogicalRestorePhase`, `LogicalBackupRef`, `ClusterRef`, `RestoreProgress`, all condition types and reasons (incl. `ReasonResumeFailed`, `ConditionElasticsearchReady`), `SearchEngineElasticsearch`, every JSON name other than `storageSizes.elasticsearch`.

`conformance` module: no exported symbol, check ID, or test data names either kind or `storageSizes` (`git grep -i 'logical\|storageSizes' -- conformance` finds only class backup storage terms). No change visible to plugin repositories.

Root module (only if the plugins repository imports it, which `conformance/go.mod` does not): `labels.LogicalBackupElasticsearchKey`, `labels.LogicalRestoreElasticsearchKey`, `labels.LogicalBackupElasticsearch()`, `labels.LogicalRestoreElasticsearch()`, `restore.FieldManagerLogicalRestoreElasticsearch`, `logicalbackup.ElasticsearchSize`, and the controller package import paths `internal/controller/logical*elasticsearch` (internal, not importable from outside).

Wire-level values an external tool can see: label keys `camunda.io/logical-backup-elasticsearch`, `camunda.io/logical-restore-elasticsearch` on restore Jobs and pods; restore Job names `<restore>-lres-<ordinal>`; SSA field manager `camunda-operator/logicalrestoreelasticsearch`; claim Lease holder identity prefix `LogicalBackupElasticsearch/` and `LogicalRestoreElasticsearch/`; writer Lease identity `LogicalRestoreElasticsearch <ns>/<name>`; event source and metric `controller` label values.
