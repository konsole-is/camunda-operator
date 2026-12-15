# Inventory for part 2b (the swap), from main at 91f786539

Condensed from a read-only exploration on 2026-12-13. Verify line numbers again when the 2b plan is written.

## What goes away whole (about 37 Go files plus goldens)

- `internal/controller/elasticsearchcluster` (with `withouteck/`), `pkg/components/elasticsearchcluster` (37 golden YAML under `testdata/golden`), `pkg/wrappers/elasticsearchcluster` (primitive for our own CR, used only by the plugin adapter), `internal/controller/plugins/builtin/elasticsearch` (4 goldens).
- `api/providers/v1/elasticsearchcluster_types.go`, `elasticsearchclusterpreset_types.go`, their CRDs, 6 RBAC role files, 2 samples, `PROJECT` blocks (L237-252, hand edit, say so in the PR).
- `pkg/wrappers/eckelasticsearch` (the ECK CR primitive) stays.

## Old spec to new home

| ElasticsearchCluster | SearchServer / ECKSettings |
| --- | --- |
| `presetRef` | `class` |
| `resources` (corev1) | `size.resources` (`ServerSize`) |
| `replicas` | `instances` |
| `storageSize`, `storageClassName` | `storage.size`, `storage.className` (settings default) |
| `serviceAccount` | `identity` |
| `snapshotStorageRef` | `backupStorage.objectStorageRef` |
| `searchConfig`, `suspend`, `releaseRef`, `version` | same |
| `extraEnv`, `extraEnvFrom`, `podLabels`, `podAnnotations`, `scheduling`, `secureSettings`, `monitoring`, `persistentVolumeClaimRetentionPolicy` | `ECKSettings` |

Status today: `observedGeneration`, `version`, `volumes` (`camundav1.VolumeStatus`), `snapshotRepository`, `conditions`. Conditions: `CredentialsReady`, `ElasticsearchReady`, `StorageContractReady`, `KeystoreReady`, `SnapshotRepositoryReady`, `MetricsReady`; reason `ECKNotInstalled`. Events `StorageShrinkIgnored`, `StorageClassChangeIgnored`. Storage guards in the controller clamp the size and keep the class; with the `DatabaseServer` CEL rules (className fixed once set) the class guard may go.

## Controller facts to keep

- Component client: uncached, `credentials.NewApplyClient(eckelasticsearch.NewApplyClient(...))`.
- Watches: preset (goes), release by index `elasticsearchcluster.spec.releaseRef`, `ObjectStorageConfig` and bucket Secrets (the mappers resolve the preset's `snapshotStorageRef` today), PVCs by the ECK label, `Owns(Elasticsearch)` only when ECK is served (`eckSupported`).
- Snapshot repository: `registerSnapshotRepository` after the components, not when suspended; in-memory fingerprint cache; `status.snapshotRepository`; the contract publishes the name only when it matches.
- Preset merge: `presetmerge.go` (`MergeSpec`, `ValidateMerged`), fixtures `test/fixtures/merge/elasticsearchcluster/` (6 cases), `merge_test.go` L43-47 and its rule-coverage test against the "Merge rules" table of `docs/crds/elasticsearchclusterpreset.md`, `fleet-manager/test/merge/fixtures.test.ts`. All of this goes with the preset.
- Version floor: `camundaversion.LowestElasticsearchFloor()`; part 1 note: set the floor as an `Engine` field.

## Other consumers

- Claim option `elasticsearch`: `internal/pluginstartup/{schemas.go L33-54, registrations.go L51-56, names.go L40,L52, handlers.go L43}`, copied schema in `conformance/schema_test.go` L31-45, `adapter.KindElasticsearchCluster`, `builtin/controller.go` L104-105,L453. Template: `builtin/postgresql/postgresql.go` (`class`, `size`, `instances`, `storageSize`, `keepLive`).
- `pkg/components/camundaclusterclaim/{names.go L30,L61-83, input.go L33-38}` builds a throwaway `ElasticsearchCluster` for the ServiceAccount name.
- `pkg/claimpolicy/allowed.go` L75-94 (`elasticsearchPresets` choice list; template `databaseServerClasses` L81-86), fixtures `test/fixtures/claimpolicy/check-allowed/*storage-preset*` (11 files).
- `internal/controller/fleet/environment/{references.go L31-73, controller.go L57,L76,L172}`; `api/fleet/v1alpha1/environment_types.go` L50,L62,L113.
- `CamundaRelease.spec.elasticsearch` (`api/v1/camundarelease_types.go` L43, L112-122, print column L156); only production reader `presetmerge.go` L58-59; tooling `hack/exampleversions/main.go` L101-140, `config/example/releases`, `test/e2e/matrix/*.env` `ELASTICSEARCH_VERSION`.
- `pkg/labels/labels.go`: `ElasticsearchClusterKey = "camunda.io/elasticsearch-cluster"` and the owner helper.
- `hack/fleetchart/rules.go` L40, `hack/tsfielddocs/{schema.go L64-93, main.go, schema_test.go}`.
- `internal/manager/manager_test.go` L61-62, `api/v1/groupversion_info_test.go` L38-43 (asserts the core group does not know the kinds; flips).
- `test/utils/labels.go` `LabelElasticsearchCluster`, `.github/workflows/test-e2e.yml` L63,L98.
- e2e suites that create the kind: `elasticsearchcluster_test.go`, `camundacluster_test.go`, `camundacluster_oidc_test.go`, `camundaoptimize_test.go`, `upgrade_test.go`, `secrets_test.go`, `management_test.go`; readers: `backup_test.go`, `restore_test.go`, `example_test.go`, `storageclaim_test.go`; claims and presets: `builtinregistrations_test.go`, `clusterclaim_test.go`; `e2e_suite_test.go`, `helpers_test.go` L374,L581.
- `config/example/**` (11 files), `README.md` L25,L57, `mkdocs.yml` nav L127-128, 29 docs pages (list in the exploration; the main ones: `crds/elasticsearchcluster.md`, `crds/elasticsearchclusterpreset.md`, `guides/presets.md`, `guides/secondary-storage.md`, `crds/camundarelease.md`, `crds/environment.md`, `getting-started*.md`).
- Fleet manager: about 115 hand-written files (presets, cluster create flow, builtin storage, usage, policy, merge), 13 generated, 19 generated scenario YAML. Only `cluster-create/` holds a real preset object.

## Claim key

`pkg/clusterstorage/storage.go` L36-38 `searchClaimPrefix = "elasticsearch"`; `claimkey.go` L70 (`ClaimKey`), L165 (`Contract`). The literal is asserted in: `pkg/clusterstorage/claimkey_test.go`, `pkg/restore/backend_test.go`, `pkg/components/camundaoptimize/fixtures_test.go`, `pkg/components/camundacluster/storageclaim_test.go` and its golden, `internal/controller/{camundaoptimize/precheck_test.go, camundacluster/secondarystorage_test.go, logicalrestoreelasticsearch/contract_test.go}`, `docs/crds/{logicalrestoreelasticsearch.md L91, camundacluster.md L261,L287}`, and the fleet scenario outputs.

## Guard allow list

`pkg/searchengine/readers_test.go` L44-50: `pkg/searchengine/`, `pkg/camundaconfig/`, `pkg/components/elasticsearchcluster/`, `pkg/wrappers/eckelasticsearch/`, `internal/controller/elasticsearchcluster/`. Moves to `pkg/components/eck/`, `internal/controller/eckserver/`, `internal/controller/eckclass/`.

## Traps

- `internal/reconcilers/setup_test.go` expects each package under `internal/controller/` to start a controller named after the package.
- The conformance module imports only the `api` module.
- `dist/` is not tracked except `Chart.yaml` and `README.md`.
