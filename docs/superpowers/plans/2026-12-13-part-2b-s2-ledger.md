# SDD ledger — plan: /home/aegir/Documents/personal/camunda-operator/docs/superpowers/plans/2026-12-13-neutral-search-server-part-2-plan.md

Scope: sub-PR S2 (`### S2: the ECK class and server`), 11 tasks. Branch feat/neutral-search-server--eck, base bda0c24b0. Spec: docs/superpowers/specs/2026-12-09-neutral-search-server-design.md (main checkout). Briefs: s2-task-N-brief.md. Decisions and coverage: s2-decisions.md. Rules for subagents: rules.md.

## Pre-flight scan

| Tasks | Produces against consumes | Found |
| --- | --- | --- |
| 1 → 4, 6 | `Controller.ReadSettings`, `serversize.Requirements` | agree |
| 2 → 5, 7 | eck condition constants and `ReasonECKNotInstalled` in api/v1 | agree; old constants in api/providers/v1 stay, same strings |
| 3 → 4, 5, 9 | `eck.SnapshotStorage`, role and key constants | agree; Task 3 guard lists packages that Tasks 6 and 7 create later, a list entry for a missing directory must not fail the guard |
| 4 → 5, 7 | `Resolved`, names, `Controller` | agree |
| 5 → 7, 8, 9 | component builders | `storage` is nil until Task 9 and `requested` is zero until Task 8: the builders must take both |
| 6, 7 | `internal/reconcilers`, kustomizations, `PROJECT` | share files, each adds its own lines |
| 7 → 8, 9, 10 | `preCheck`, `resolvedSpec`, watches | agree; `enqueueForSecret` of Task 9 grows in Task 10 |
| each task | own text | agrees with itself |

Ruling: Task 5 builders accept a nil `*SnapshotStorage` and a zero `RequestedStorage` — Tasks 7 to 9 add them in steps — a later task changes a signature if wrong.
Ruling: S3 sets spec.identity.serviceAccountName on claim servers, no import of pkg/components/eck outside the ECK packages — plan open point — S3 adds a guard exception if wrong.
Ruling: derived names of the old kind stay, no collision guard — feature branch only — one confusing condition if wrong.

## Tasks
Task 1: implemented 46558efe3 (base bda0c24b0). Review: spec gap, 1 Important (tests of pkg/serverclass import api/providers/v1 and name CloudNativePGSettings).
Task 1: minor (deferred): ReadSettings GoDoc does not say that the object is filled on true.
Task 1: minor (deferred): ReadSettings does not check that the Go type of settings matches k.Settings.
Task 1: minor (deferred): serversize.Requirements panics on a nil size, GoDoc does not say so.
Task 1: fix round 1/5 (1 addressed, 0 open — provider import in serverclass tests; commits 46558ef..b3f9ba1)
Task 1: complete (commits bda0c24..b3f9ba1, review clean)
Task 2: dispatched, base b3f9ba1ff
Task 2: minor (deferred): tsconditions marker regex drops a kind after a space before a comma, and gives a confusing error for a space after one (hack/tsconditions/main.go:92).
Task 2: minor (deferred): a marker not on a const block doc is ignored without a message.
Task 2: minor (deferred): no test pins the de-duplication of a constant given by both a marked block and the file rule.
Task 2: minor (deferred): no test asserts the ElasticsearchCluster set of the real API.
Task 2: complete (commits b3f9ba1..27e0d87, review clean)
Task 3: dispatched, base 27e0d8795
Task 3: minor (deferred): new comments in internal/controller/conformance/imports_test.go:72,111 use "may".
Task 3: minor (deferred): the ECK import guard matches eckelasticsearch and elasticsearchcluster by prefix with no trailing slash, and pkg/components/eck exactly, so a sub-package of eck is unguarded.
Task 3: minor (deferred): nothing enforces that pkg/components/eck does not import the old package (review and grep only).
Task 3: minor (deferred): the resolve error text changed to "no bucket is referenced" (unseen, repositoryOrNil drops it).
Task 3: note: eck.NodeSetName exported beyond the brief, justified by Mutations().
Task 3: complete (commits 27e0d87..78ee0c7, review clean)
Task 4: dispatched, base 78ee0c7be
Task 4: minor (deferred): names_test.go comment claims -es-http-certs-public is ECK's longest suffix; -es-transport-certs-public is longer (still fits).
Task 4: minor (deferred): the no-version message of Resolve names spec.ReleaseRef, not release.Name.
Task 4: minor (deferred): no test pins a version that does not parse strictly (leading zero).
Task 4: minor (deferred): CheckEngine GoDoc says "The class eck"; it covers every class of the ECK controller.
Ruling: CheckEngine compares the engine with the one engine the ECK controller declares (unexported servedEngine in pkg/components/eck) — the spec requires the refusal, the guard allows the package, and it decides no per-engine behavior — if wrong, the question moves to pkg/searchengine in one small change.
Task 4: complete (commits 78ee0c7..216e444, review clean)
Task 5: dispatched, base 216e4447d. Carried: owner and discovery labels go in names.go; docs/architecture.md component table gets a SearchServer row.
Task 5: minor (deferred): components.go:95-96 GoDoc claims a deletion removes only an owned account; no deletion path exists and garbage collection removes a taken-over account.
Task 5: minor (deferred): grace_test.go:117-118 comment claims more than the test asserts (no Elasticsearch applied).
Task 5: minor (deferred): PublishedRepositoryName GoDoc says "server owner", the owner is generic.
Ruling: a ServiceAccount named by identity.serviceAccountName is owned by the server and deleted with it, also when a user created it first — same as the DatabaseServer path and the old create:true path — the final fix wave adds one sentence to the ServerIdentity.ServiceAccountName description, and S4 says it on the docs page — if wrong, a guard against unowned accounts is new behavior for both classes.
Note: the golden flag of this repo is -update-golden (the plan says -update).
Task 5: complete (commits 216e444..309cea6, review clean)
Task 6: dispatched, base 309cea638
Task 6: minor (deferred): eckclass controller_test "leaves a class of another controller" has no positive anchor (same as the CloudNativePG template).
Task 6: minor (deferred): some schema refusals match only a field path, not the rule message.
Task 6: note: SearchServer CRD joined config/crd/kustomization.yaml here (class controller watches servers); hack/fleetscenarios creates the shipped ECK objects before the seed. Task 11 must run make helm-verify (three more CRDs against the 1 MiB release Secret).
Task 6: complete (commits 309cea6..821d942, review clean)
Task 7: dispatched, base 821d94217
Task 7: implemented 891488680 (base 821d94217). Review: 1 Important (no watch wakes a server blocked on a foreign ServiceAccount; the old controller requeued, the CNPG template has a ServiceAccount watch).
Task 7: minor (deferred): served counts any RESTMapping error as not installed (both server controllers; fix in shared code if at all).
Task 7: minor (deferred): class_test.go:153-157 Consistently on empty status has no anchor.
Task 7: minor (deferred): schema_test.go:541-578 writes SearchServer status on servers of a class that does not exist (never reconciled; same as the CNPG schema suite).
Task 7: handoff: Task 9 adds EndpointFor, the registered repositories, and resolvedSpec.storage; the first task that needs a timed requeue adds RetryInterval (Task 9, read by the Task 10 spec).
Task 7: fix round 1/5 (1 addressed, 0 open — ServiceAccount watch for a blocked server; commits 8914886..23922bf)
Task 7: complete (commits 821d942..23922bf, review clean)
Task 8: dispatched, base 23922bf84
Task 8: minor (deferred): storage.go:240-246 event text for no StorageClass is clumsy and not exact in the "keeps" half; write each half on its own and assert the message in the spec step that removes the class.
Task 8: minor (deferred): storage.go:149-150 GoDoc leaves out the second path to StorageShrinkIgnored (a new server of the same name over retained claims).
Task 8: minor (deferred): storage.go:195 comment "storage.className cannot change" is not exact (it can be set once).
Task 8: minor (deferred): suspend spec proves nothing this task added; assert status.volumes still lists the claim while suspended.
Task 8: minor (deferred): "reports every bound data volume" first expectVolumes passes on empty status; no spec has a claim without capacity.
Task 8: minor (deferred): volumes_test.go TestAppliedDataClaim third assertion cannot tell the logs claim from the data claim.
Task 8: note: eck.DataVolumes and eck.AppliedDataClaim are shared with the old controller (pkg/components/eck/volumes.go).
Task 8: complete (commits 23922bf..d614865, review clean)
Task 9: dispatched, base d6148654b
Task 9: implemented 0d02459b7 (base d6148654b). Review: 1 Important (two Consistently absence checks during suspension are not anchored: controller_test.go:972 and :929).
Task 9: minor (deferred): watches.go:155 log names an ObjectStorageConfig event but also serves Secret events; add the namespace.
Task 9: minor (deferred): controller.go:169 NotFound branch does not delete the registeredRepositories entry (leak, correctness holds through the UID in the fingerprint).
Task 9: minor (deferred): internal/controller/elasticsearchcluster/readywithrepository_test.go duplicates pkg/components/eck/ready_test.go; delete the old file, optionally add one case with an ElasticsearchCluster owner.
Task 9: minor (deferred): elasticsearchAdmin and eckSecretValue are copied in both controllers (about 50 lines; a shared ECKAdmin beside clusterstorage.SearchAdmin is possible; Decision 2 allows the copy until the old kind goes).
Task 9: note: shared with the old controller: eck.ReadyWithRepository (pkg/components/eck/ready.go), snapshotrepository.Fingerprint.
Task 9: handoff to Task 10: a spec that needs another RetryInterval builds a second reconciler; it never changes the field of the running one.
Task 9: fix round 1/5 (1 addressed, 1 open — Secret spec anchored; bucket-change spec still open: the bucket is read from the cache, so the anchored reconcile can see the old bucket; commits 0d02459..f2d0bbc)
Task 9: minor (deferred): the two suspension specs assert at one point after the anchor, a later flap is not seen (the old Consistently saw it only by chance).
Task 9: fix round 2/5 (1 addressed, 0 open — bucket-change spec waits for the cached bucket; commits f2d0bbc..b1f495b)
Task 9: complete (commits d614865..b1f495b, review clean)
Task 9: note: suite_test.go has cachedClient (mgr.GetClient()); a spec that changes an object the controller reads from its cache waits on it before a generation bump.
Task 10: dispatched, base b1f495b94
Task 10: implemented 127e7ee45 (base b1f495b94). Review: 1 Important (ecksettings_types.go:55-56, :60-61, :84-85 descriptions say each source must exist; false for optional references).
Task 10: minor (deferred): references_test.go has no case of one object named once optional and once required.
Task 10: note: the manager holds two ConfigMap informers (typed for the management cluster controller, metadata-only for eckserver); cost only, kept per Decision 4.
Task 10: fix round 1/5 (1 addressed, 0 open — ECKSettings descriptions say an optional reference can be missing; commits 127e7ee..62cfce8)
Task 10: minor (deferred): ECKSettings descriptions mix "source" and "reference" and say the optional rule three ways; extraEnv and secureSettings do not say that a missing key also stops the server.
Task 10: minor (deferred): the merge test covers required-then-optional only, not optional-first.
Task 10: complete (commits b1f495b..62cfce8, review clean)
Task 11: dispatched, base 62cfce897
Task 11: implemented a2bbc16e1 (base 62cfce897): one docs sentence; 24 gates passed, 0 failed; Helm release Secret 351620 bytes (357076 with every option), limit 1048576; no generator drift.
Ruling: Task 11 gets no task review of its own; its diff is one docs sentence that the final whole-branch review reads — a separate reviewer costs more than the sentence — if wrong, a false sentence reaches the final review, which checks it against eck.resolveVersion.
Task 11: note for the final review: eckclass is a copy of cloudnativepgclass with the types changed; dataVolumes helpers and eckSecretValue are identical in eckserver and the old controller; eck.CheckEngine compares a SearchEngine value outside pkg/searchengine (ruled acceptable in the task list rulings).
Task 11: complete (commits 62cfce8..a2bbc16, folded into the final review)
Final review: three reviewers on a2bbc16e1 (pkg/api/docs, controllers/config, ocf audit). 0 Critical. Important: F1 ServiceAccount take-over undocumented, F2 served reads any error as absent, F3 no BlockOnForeignController on the ECK resource and the SearchConfig, F4 suspension strips the bucket from the keystore and the ServiceAccount. Fix wave list: s2-final-findings.md (F1-F4, M1-M17).
Ruling: the final review ran as two area reviewers plus the ocf audit, not one reviewer — the branch diff is 16000 lines, more than one reviewer reads well — if wrong, a defect that crosses pkg and internal is seen by neither; the controllers reviewer traced every Reconcile path into the builders to cover that.
Ruling: served (F2) is fixed for both server controllers in one shared function, although the CloudNativePG controller is outside S2 — the logic must exist once and the framework forbids the pattern — if wrong, a transient discovery error at start now crashes the manager (it restarts) where it used to report "not installed".
Ruling: F4 is fixed although the old controller behaves the same — suspending must not rewrite the keystore and the account of an intact bucket — if wrong, the fix adds a best-effort bucket resolve while suspended that hides a precheck failure for that pass.
Ruling: parked — storage events recorded before the apply can repeat while an apply fails (ocf audit Important 4) — real, same in the CloudNativePG sibling and the old controller, the fix needs a status field for the ignored request — cost: repeated Warning events during a failing apply.
Ruling: parked — eckclass stays a copy of cloudnativepgclass (about 45 lines of logic and 480 test lines) — the shared form needs a new internal package and rewrites a merged controller — cost: a class-controller fix must be made twice until a third class controller forces the extraction.
Ruling: parked — ocf audit minors 5-9 (reference check as a controller precheck, mutation order of ExtraEnvironment, NodeResources as a mutation, registration before Elasticsearch is Ready, Finalize returns a result) and controllers-review minors 2, 3, 5 (stale status.volumes on a failed precheck, dataVolumes twice, two client spellings) — each matches the old controller or the sibling — cost: none seen by a user except a stale status.volumes during a precheck failure.
Final fix wave: 9 commits a2bbc16..1023749; re-review: 21/21 addressed, no new Critical or Important breakage. Residual Important (not in the wave's list, raised by the fixer): a hand-written SearchConfig with no controller owner is taken over and overwritten by a server that names it; the CloudNativePG sibling refuses that case (collisions.go contractTaken + takenGuard).
Ruling: the residual gets one targeted fix and one scoped re-review, although the skill allows one fix wave — it is a real defect on a bring-your-own API (docs/crds/searchconfig.md says users create a SearchConfig by hand), the sibling has the pattern to copy, and the user wants real problems fixed now — if wrong, one more fix round of cost; the PR review loops follow anyway.
Final review: minor (deferred to the same fix): precheck.go:113-115 comment names the ServiceAccount identity, which suspension does not touch; storage.go:150-153 GoDoc is wrapped badly.
Final review: note (out of scope, left): -es-user, -es-roles, and the keystore Secret share names with an old ElasticsearchCluster of the same name and have no BlockOnForeignController; a server blocked on the ECK resource still publishes a SearchConfig that points at the holder's endpoint. Both go away with the old kind.
Residual fix: c9a6079, 7ab6a9a; re-review: R1-R3 addressed, no new Critical or Important breakage. Open: a taken SearchConfig name shows reason Blocked on StorageContractReady, the sibling shows ContractTaken for the same situation (documented in docs/crds/databaseserver.md).
Ruling: align now — a taken name reports the existing reason ContractTaken on a SearchServer too, staged as the sibling stages it; the PR's local review reads it — one situation gets one reason name across the server kinds, and Blocked on that condition also means "user Secret not there yet" — if wrong, about 30 lines and a generalized GoDoc to revert.
Final review: minor (folded into the same fix): searchserver_types.go:88-91 "does not own" vs control, "another name" is ambiguous; components_test.go:771-775 comment says more than the test checks.
Final review: note (left): takenGuard exists in pkg/components/eck and pkg/components/cloudnativepg; no unit case for "same kind and name, other UID"; there is no docs/crds/searchserver.md yet (S4 writes the kind page and must list ContractTaken).
review base: 8b263de1d0ef6fd04810b992a859754eac99a3b4
PR #1321 opened (review base 8b263de1d). Round 1: Copilot C1-C4 (2 high, 2 medium), local L1-L2. Fix commits 0388b52..e60ccfd: all six fixed. Changed expectations: occupant ECK spec ClusterTaken (was GuardBlocked); suspended+taken shows ClusterTaken (was Suspended); two storage_test cases (ownerless counts as taken).
Ruling: a taken ECK resource reports ClusterTaken over Suspended and clears status.snapshotRepository — as the sibling orders its refusals, and nothing of the holder's cluster is claimed — if wrong, a suspended server shows the less useful reason until the name is free.
Ruling: the old ElasticsearchCluster controller keeps its repository fingerprint without the ECK UID — the fix there is more than two lines and the controller is deleted in S6 — if wrong, the old kind keeps the stale-registration bug until S6.
Round 1 second and third wave (e0b637d..903d8aa): N1-N5 and P1 fixed; comment verdicts applied. Copilot round 2 on 903d8aaef: approval recommended, no open issues, no suppressed comments. Final gate vs target: nothing false; two proposals on pre-review text recorded in the S4 inputs.
Ruling: while the ECK name is taken the derived ServiceAccount <name>-es is deleted when the server owns it, and a user-named account is left as it is — the server's bucket identity must not stay on an account the other cluster's pods can run under, and a user's account must not go because of a name collision — if wrong, a holder that names the derived account with create:false loses its token until it writes its own account.
Ruling: the exporter annotation holds an unsalted 64-bit SHA-256 digest of user and password (secretref.DataDigest, used for config hashes elsewhere) — existing helper, safe for the generated password — if wrong, a weak hand-written password is guessable by whoever reads Deployments.
Ruling: third wave got no separate review (one registration option, a unit test, comments); Copilot round 2 read it.
