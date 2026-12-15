# Inputs for S2 (and S3, S6) from the final review of S1 (2026-12-13)

## Schema tests that S2 must add (no rule of the new kinds has one yet; only the samples apply in envtest)

SearchServer
- metadata.name: 37 characters refused, not DNS-1035 refused (leading digit, dot), exactly 36 accepted.
- spec.class: required, MinLength 1, pattern, "class is immutable".
- spec.engine: required, `opensearch` refused, "engine is immutable".
- spec.version: pattern x.y.z.
- spec.size: "size needs resources, instanceClass, or both", "size.resources amounts must not be negative", limit below request for cpu and for memory.
- spec.instances: minimum 1.
- spec.storage: "storage.size cannot decrease or be removed" (can be added later), "storage.className cannot change once set" (can be added later, MinLength, MaxLength), "storage.encryption cannot change once set", keyRef lengths.
- spec: "storage cannot be removed once set", "identity.serviceAccountName is immutable" (add, change, remove).
- backupStorage.objectStorageRef: required in the block, pattern, MaxLength. identity.serviceAccountName: pattern, MaxLength. searchConfig: required, lengths, pattern.
- status: list keys (conditions by type, volumes by name, ignoredFields set), provider is an object.

SearchServerClass
- controller: required, pattern, MaxLength, "controller is immutable". parametersRef: group, kind, name required, name pattern.
- sizes: duplicate name refused, MaxItems 32, name pattern and MaxLength 63, description MaxLength 256, "size needs resources, instanceClass, or both". Cluster scope.

ECKSettings
- enum of persistentVolumeClaimRetentionPolicy, MinLength 1 on secureSettings[].secretName, entries[].key, entries[].path, cluster scope.

CamundaRelease
- a `searchServer.versions` entry with no `version` key is refused (today only "" is tested, needs an unstructured object).

## Work that S2 must add

1. `pkg/searchengine/readers_test.go` allow list: add `pkg/components/eck/`, `internal/controller/eckserver/`, `internal/controller/eckclass/` (S6 drops the elasticsearchcluster entries).
2. The three CRDs, roles, and samples join the kustomizations. Samples are named `searchserverclass-sample` and `ecksettings-sample`, so applying them does not overwrite the shipped `eck` and `default`.
3. `hack/tsconditions` gives a `Condition*` constant only to the kind whose file declares it. So `fleet-manager/src/generated/conditions.ts` has no `Accepted` for SearchServerClass and no eck condition for SearchServer. S2: let a constant block belong to more than one kind (a marker that names the kinds), declare the eck condition constants and `ReasonECKNotInstalled` where the generator gives them to SearchServer, and check the generated sets.
4. `docs/crds/camundarelease.md` near :78: the SearchServer bullet for `UnsupportedVersion`.

## Promises of the descriptions that S2 must make true

SearchServer
- Only the controller of the class writes status. A class that does not serve the engine: Ready False, `EngineNotServed`.
- Version: release entry of the engine, `spec.version` wins. No version from either: not Ready, the message names the release and the engine.
- Refuses below 8.19, and 9.0 and 9.1, also from the release, with `UnsupportedVersion`. Use `Engine.AllowsLowestVersion` and `LowestFloorText`.
- `instances` defaults to 1 in the controller (no schema default). eck reads `size.resources`: without it `SizeFormMissing`. No `storage.size`: `StorageSizeMissing`.
- `ignoredFields` lists `size.instanceClass` and `storage.encryption`.
- backupStorage: the class registers a snapshot repository in the bucket, publishes its name in the SearchConfig, sets `status.snapshotRepository`, copies the bucket credentials into the keystore.
- identity: the class creates the ServiceAccount and runs each pod under it. The default name goes on the docs page (old default `<name>-es`). An annotation set on the server wins over one the class adds.
- Publishes a SearchConfig with the endpoint and the generated credentials. `suspend` keeps the data. `status.version` empty until the first resolve. `status.volumes` sorted by name.
- Conditions of eck: CredentialsReady, ElasticsearchReady, StorageContractReady, KeystoreReady, SnapshotRepositoryReady, MetricsReady. Ready reasons: ClassNotAccepted, SizeFormMissing, StorageSizeMissing, EngineNotServed, InvalidReference, UnsupportedVersion, MissingSecret. With ClassNotAccepted the running workloads do not change.

SearchServerClass
- The operator serves `camunda.io/eck`. A class that no controller serves gets no status. Wrong or missing settings: Accepted False `InvalidParameters`. Bad size offers: `InvalidSizes`, servers keep running.
- At start the operator creates the class `eck` and the settings `default` when absent, and never updates them. The class keeps a finalizer while a server uses it.

ECKSettings
- storageClassName: the server's own StorageClass first, then the settings, then the cluster default. After the ECK resource exists, a change gives a `StorageClassChangeIgnored` event. A suspended server takes the new one on resume.
- A change reaches the servers at their next reconcile.
- A missing Secret or ConfigMap in a server's namespace makes that server not Ready. This is new behavior (the old controller checked only the bucket Secret). Decide what `optional: true` refs do.
- A `camunda.io/service-account-hash` pod annotation does not reach the pods. Exporter and ServiceMonitor follow `serviceMonitor.enabled`. The retention policy applies on delete, suspension always keeps the volumes.

## Handoffs to S3

- `environment.md`: References table, mermaid graph, `NotAllowed` paragraph, Related list name `searchServerClasses`.
- The claim controller checks `searchServerClasses`: an empty list allows no class, a class in use stays allowed.
- Claim name budget: a claim name can have 40 characters, a SearchServer name 36. With the suffix `-search` a claim name over 29 characters gives a server name that the API server refuses. Lower the claim name limit for the option, or derive the server name another way, with a clear refusal. (Today a claim of 34-40 characters already fails late at ECK.)

## Handoffs to S6

- `api/providers/v1/elasticsearchcluster_types.go` holds types that outlive the old kind: `SecureSettingsSource`, `SecureSettingEntry`, `MonitoringSpec`, `ExporterSpec`, the six eck `Condition*` constants, `ReasonECKNotInstalled`. Move them (to `ecksettings_types.go` and next to SearchServer). Consider the Go name `ECKMonitoring` as the twin of `CloudNativePGMonitoring` (Go only, no JSON change).

## Old → new field table of ElasticsearchClusterSpec

presetRef: no home (presets go). releaseRef → spec.releaseRef (reads searchServer.versions[engine]). version → spec.version. replicas → spec.instances. resources → spec.size.resources (cpu and memory only). storageSize → spec.storage.size (cannot be removed). storageClassName → spec.storage.className or ECKSettings.storageClassName. serviceAccount.name/.annotations → spec.identity. serviceAccount.create: no home, by design. extraEnv, extraEnvFrom, podLabels, podAnnotations, scheduling, secureSettings, monitoring, persistentVolumeClaimRetentionPolicy → ECKSettings (per class). snapshotStorageRef → spec.backupStorage.objectStorageRef. searchConfig → spec.searchConfig (required). suspend → spec.suspend.

## From S2 Task 5 (2026-12-13)

- S4 docs: the page of `SearchServer` says that the server owns the ServiceAccount named by `identity.serviceAccountName` and deletes it with the server, so the name must not be an existing shared account. Same for `DatabaseServer` if its page does not say it.

## From the S2 final review (2026-12-14)

- S4 writes `docs/crds/searchserver.md`. It must list the name collision of `spec.searchConfig`: a `SearchConfig` of that name that the server does not control blocks the storage contract with reason `ContractTaken`, also one a user wrote by hand. The DatabaseServer page has the model (`docs/crds/databaseserver.md`, the `ContractTaken` rows).
- S4 docs say that the server takes over an existing ServiceAccount named by `identity.serviceAccountName` that nothing controls, and deletes it with the server.
- S6: `takenGuard` exists in `pkg/components/eck` and `pkg/components/cloudnativepg`. Four controllers still read any RESTMapping error as "kind not served" (camundacluster, camundaoptimize, camundamanagementcluster, elasticsearchcluster); `pkg/apikind.Served` is the shared check.
- From the final comment pass of #1321 (proposals on text from before the review, not applied): `pkg/serversize.Requirements` GoDoc does not say that `size` must not be nil, and "size.resources" reads as a spec path. The `identity.serviceAccountName` description does not say that a SearchServer whose ECK name is taken takes over no account. S4 writes the user page: say it there, and fix the GoDoc in a sub-PR that touches the file.
