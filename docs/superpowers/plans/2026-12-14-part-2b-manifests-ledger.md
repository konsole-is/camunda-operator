# SDD ledger — plan: /home/aegir/Documents/personal/camunda-operator/docs/superpowers/plans/2026-12-13-neutral-search-server-part-2-plan.md

Scope: section `### S4`, Tasks 1 to 4, then the gates of Task 8 (sub-PR S4a manifests). Orchestration brief: docs/superpowers/plans/2026-12-14-part-2b-wave-s3-s4.md. Spec: docs/superpowers/specs/2026-12-09-neutral-search-server-design.md (reachable). Briefs written by hand (task-brief script not used, per the orchestration brief).

## Pre-flight scan

| Rows | Produces / consumes | Finding |
| --- | --- | --- |
| T1 -> T2 | T1 produces `cappedSize`, `searchServerResource`, `eckClass` (shared file), label `LabelSearchServer`. T2 consumes `eckClass`, `cappedSize`. | consistent |
| T1 -> T3 | T3 reads servers that T2 suites or helpers create, by unchanged names; resource from T1. | consistent |
| T1 -> T4 | T4 `example_test.go` reads `searchServerResource` from T1. | consistent |
| T1 vs S3 | T1 renames the file that defines `esHeapEnv`, `esStorageSize`, `esReadyTimeout` that S3's files use. | names kept, file moves: allowed by the plan |
| T1 self | "every assertion stays" vs "each expectReady reads searchServerResource" | a resource-name change is a name change, allowed |
| T2 self | each suite gets `eckClass("<suite>-es")`, cleanup servers -> class -> settings | consistent |
| T3 self | names, resources, labels, comments only | consistent |
| T4 self | pin path `spec.searchServer.versions.version`; `test/e2e/testdata/broken-example/kustomization.yaml` names the old kind in a comment, not in the plan file list | Ruling below |
| T4 vs docs sub-PR | renamed example files: no docs page names the two file names or the preset file (grep docs, README) | no page to report; directory links unchanged |

Ruling: Task 4 also updates the comment of `test/e2e/testdata/broken-example/kustomization.yaml` — it is under test/e2e, which this sub-PR owns, and it names the old kind as the publisher — cost if wrong: one comment line.
Ruling: lint-renovate and test-version-stamp, which the rules file has no line for, run through the wrapper with no `--memory` option, as the rules file says for a heavy command it does not list — cost if wrong: none.

## Tasks
Task 1: dispatched (base 5e5c396e4, implementer opus aa48328092e2456b5)
Task 1: review 1 -> 1 Important (AfterAll class delete hangs on finalizer), 1 Minor (e2e_suite comment false) both sent to round 1
Task 1: fix round 1/5 (2 addressed, 0 open — AfterAll order, suite comment; commits 4317970..3eacbb9)
Task 1: complete (commits 5e5c396..3eacbb9, review clean)
Note for bubble-up: the shared eckClass does not enable monitoring. searchserver_test.go sets settings.Spec.Monitoring in BeforeAll. If the cluster-claim suite (S3's) checks the exporter, it needs the same.
Task 2: dispatched (base 3eacbb97e, implementer opus a5737e9705b740a20)
Task 2: complete (commits 3eacbb9..6c98146, review clean)
Task 2: minor (deferred): management_test.go:268 By text "search server class" vs "class" in the other suites
Task 2: minor (deferred): management_test.go:325-335 class/settings deleted before the namespace, other suites after (safe)
Task 3: dispatched (base 6c98146a8, implementer opus a5c6a3f1ad10e447f)
Bubble-up: internal/controller/logicalrestoreelasticsearch/secondary.go:189-191 comment names the ElasticsearchCluster controller (outside this sub-PR; part 3 renames the restore kind).
Task 3: complete (commits 6c98146..c7ec2b2, review clean)
Task 3: minor (deferred): storageclaim_test.go:215-216, 225-226 doc comments wrap oddly
Task 3: minor (deferred): storageclaim_test.go:~97 comment dropped the cause ("neither outlives this one")
Task 3: minor (deferred): storageclaim_test.go:70 spec title says "Elasticsearch backend" (allowed by vocabulary)
Ruling: the brief's claim that the old kind had no per-server bucket prefix was wrong (both use ClusterPrefix, verified by the reviewer at 91f786539~1) — no action — cost if wrong: none, restore specs unchanged.
Task 4: dispatched (base c7ec2b292)
Task 4: implementer aa6cbf0f924e5a755 DONE_WITH_CONCERNS at 6c413823b (claim sample needs the search-server registration of the claims sub-PR; docs pages out of date for the docs sub-PR)
Task 4: complete (commits c7ec2b2..6c41382, review clean)
Task 4: minor (deferred): READMEs and kustomization comments under config/example still say "the shared presets" (one preset left)
Task 4: minor (deferred): hack/exampleversions/main.go:821-823 "entry" used for a table row and a sequence entry
Task 4: minor (deferred): the sequence pin does not check the engine (only elasticsearch in the enum today)
Bubble-up (docs sub-PR): docs/guides/presets.md:160, getting-started-management-plane.md:14,147,172,198,377, getting-started.md:4,8, guides/secondary-storage.md:13,30, guides/management-plane.md:28, crds/camundarelease.md:174 describe the old example contents; the example READMEs link crds/searchserver/ and crds/searchserverclass/ which the docs sub-PR adds.
Final review (opus): Ready to merge Yes, no Critical/Important. All deferred minors triaged "leave". New minor: config/example/releases/README.md:107-108 "sizing in a preset" half true (DatabaseServer part predates the branch) — leave.
Ruling: no fix wave — the final review found nothing above Minor and triaged every minor as leave — cost if wrong: a few wording nits reach the PR review.
Gates: dispatched
Gates: interrupted — gate runner stopped during root tests because the run had to report; envtest assets passed; PR not opened
Gates: all 15 PASS at 6c413823b, no generator diff. PR #1323 opened (base feat/neutral-search-server).
