# Checkpoint after S1-S4 (feat/neutral-search-server at 21af1e6a8, 2026-12-14)

Verdict of the fresh reviewer: the five sub-PRs read as one author, no plan gap blocks S5. Post-wave gates pass (fleet-scenarios no diff, mkdocs strict, docs-sentences, e2e vet); merged tree equals the CI-green head 732a87ff4.

## Align now (ruling: both go into S6, which edits these files anyway)
1. Move `ReasonClassNotAccepted`, `SizeFormMissing`, `StorageSizeMissing`, `EngineNotServed` from `api/v1/databaseserver_types.go:143-164` into `api/v1/server_conditions.go` (not `ReasonBackupStorageMissing`). Constants only.
2. Delete the dead `esResource` constant in `test/e2e/searchserver_test.go:58-60` and reword its comment to name only `eckResource`.

## Deliberate, leave
Engine print column only on SearchServer; handler package named after the kind (`builtin/searchserver`); "Environments" section only in `searchserverclass.md` (optional one line for the database page); `eckserver/collisions.go`; `itBacksUpTheElasticsearchCluster`/`itRestoresTheElasticsearchCluster` until part 3; both account suffixes `-es`.

## Plan items now out of date
- S1 Task 4: the version floor is in `searchengine.Engine` methods (`AllowsLowestVersion`, `LowestFloorText`).
- S6 list item "links from environment.md to searchserverclass.md" is done (`environment.md:148,296`).

## S5 inputs (fleet manager)
- Already merged: `kinds.ts` knows the three kinds; chart clusterrole grants read on them; policy mirror has `BUILTIN_OPTIONS["search-server"]`, the SearchServerClass choice list, `impact-line.tsx`/`option-settings.tsx` texts.
- Class choices: `listedItems` (`builtins.ts:255-265`) vs `presetItems` for DatabaseServerClass. No page loads SearchServerClass objects (`cluster-create-flow.tsx:228-291`). Pick one behavior for both kinds.
- Size offers: `serverSizeOf` (`builtins.ts:303,344`) finds only DatabaseServerClass; must read `SearchServerClass.spec.sizes`.
- `classState`/`classFacts` in `@/lib/databaseservers/classes` serve both kinds: move to a neutral place.
- Class loading: `clusters/new/load.ts`, `clusters/[ns]/[name]/load.ts`, `cluster-view.tsx` read `databaseServerClasses` only.
- `settings.ts` ~176: `choiceKind`/`choiceMessage` know only the old kinds, so the search-server note never renders; no Environment editor section for search server classes (`references-section.tsx`).
- Create flow: default option disabled without an Environment ("No SearchServerClass is offered"); no warning for a claim name of 30-40 chars; `builtinStorageOf` (`components/cluster/requests.ts:280`) does not know SearchServer.
- Scenarios on the old option: claim-ready, claim-waiting, cluster-create (`default: elasticsearch`), cluster-es-backups, cluster-one-broker-ready, cluster-ready, plane-ready, release-rollout; specs backups, cluster-create, presets, storage-presets.
- Docs: `docs/fleet-manager/{environments,presets-and-releases,platform-and-connections}.md` name the old kind. `plugins.spec.ts` "8 healthy" becomes 7 in S6.

## S6 inputs beyond its list
- Move first: `SecureSettingEntry`, `SecureSettingsSource`, `ExporterSpec`, `MonitoringSpec` out of `api/providers/v1/elasticsearchcluster_types.go:29-68` (used by `ECKSettingsSpec`, `eck.Resolved`, tests); duplicate `ReasonECKNotInstalled` and condition constants go with the file.
- Code using the old kind outside the old packages: `logicalrestoreelasticsearch/fixtures_test.go:167`; `plugins/builtin/{claim_test,handlers_test,live_test}.go` (generic live object); `fleet/environment/controller.go:57,173`, `fixtures_test.go:69`; `fleet/camundaclusterclaim/{changes_test.go:110,fixtures_test.go:260}`; `fleet/schema/environment_test.go:167`; `camundacluster/schema_test.go:804-878`; `camundaoptimize/harness_test.go:187`; `internal/manager/manager_test.go:63-64`; `api/v1/groupversion_info_test.go:42-43`; `internal/reconcilers/reconcilers.go:47,128`; `internal/pluginstartup/writer_unit_test.go`.
- Comments and test strings: `pkg/wrappers/internal/readycondition` tests; `pkg/components/eck/{components_test.go:105,132,names_test.go:32}`; `eckserver/otherowner_test.go:66,311`; `cloudnativepgserver/controller.go:151`; `logicalbackupelasticsearch/controller_test.go:162`; `test/e2e/e2e_suite_test.go:97`; `.claude/skills/how-we-write-go/SKILL.md:597,673`.
- e2e: `elasticsearchclusters` in `test/e2e/helpers_test.go:374,581`.
- Merge fixtures: `test/fixtures/merge/{merge_test.go,helpers_unit_test.go,README.md}`, `fleet-manager/src/lib/merge`, `fleet-manager/test/merge`, `fleet-manager/test/k8s/presets.test.ts`.
- Docs: `docs/architecture.md:35,45`; `docs/crds/index.md:8,23-24,33,127,149-163`; `docs/go-api.md:50`; "eight built-in registrations" in `docs/index.md`, `docs/crds/pluginregistration.md:33,56,58` becomes seven.
- Fleet chart: `elasticsearchclusters` in `fleet-manager/deploy/chart/clusterrole.yaml`; old entries in `kinds.ts`.
- From S2/S3: `takenGuard` duplicate, four controllers with the old served reading, GoDoc notes in `2026-12-13-part-2b-s2-inputs.md`, `newSearchServerRequest` helper copy.
- S6/part 4 note (2026-12-14, fleet round 2): `fleet-manager/.../releases/rollout.ts` has `databaseServerRefusals` and no twin for search servers; check whether a SearchServer can refuse a release version (ECK floor) and whether the rollout view needs it.
- User decision (2026-12-14, fleet round 5, older than #1325, generic since #912): an Environment default that is a raw value equal to a choice NAME of a different class (default `fast`, choice fast->eck, class `fast` exists): Go (`pkg/claimpolicy/resolve.go:254-307`) puts the raw default `fast` in the request, the form (`namesOf` options.ts:320, `startValue` section-cards.tsx:574) preselects the choice `fast` = eck. Which side is right is open. Report to the user at the checkpoint.

- For the user (from #1325 round 7): the create form accepts an empty storage size when neither the Environment nor the claim gives one, for search-server and database-server alike; the server then stays not ready with StorageSizeMissing. Blocking or warning in the form is new behavior for both kinds: left out, user decides.
- S6 input (from #1325 round 7): `cluster-create/scenario.yaml` still seeds `ElasticsearchClusterPreset small-es` and `presets.elasticsearchCluster`; remove with the kind.
