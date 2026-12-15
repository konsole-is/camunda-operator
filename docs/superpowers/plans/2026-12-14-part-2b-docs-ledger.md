# SDD ledger — plan: /home/aegir/Documents/personal/camunda-operator/docs/superpowers/plans/2026-12-13-neutral-search-server-part-2-plan.md

Scope: section S4, Tasks 5 to 7 (docs sub-PR, branch docs/neutral-search-server--docs off 5e5c396e4), then the docs gates of Task 8.
Orchestration brief: docs/superpowers/plans/2026-12-14-part-2b-wave-s3-s4.md (rulings 4-7 bind). Spec: docs/superpowers/specs/2026-12-09-neutral-search-server-design.md.

## Pre-flight scan

| Pair / task | Produces vs consumes | Finding |
| --- | --- | --- |
| T5 alone | 3 pages + nav + index rows | consistent |
| T6 alone | guides, README, installation, architecture | architecture "second engine" list removed by ruling 6 |
| T7 alone | crds pages naming the old kind, option pages | option facts only from plan contract (S3 code absent) |
| T5 -> T6/T7 | T6/T7 link searchserver.md etc. made by T5 | order T5 first, fine |
| T6 vs S4a T4 | T6 quotes example files that S4a renames/creates | files absent on this branch: see ruling A |
| T7 vs S3 | option pages from contract; S3 owns environment.md | do not touch environment.md |
| Gates T8 | fleet-test reads only api-reference.md and docs/fleet-manager | not docs-breakable here: ruling C |

Ruling A: guides quote the example YAML exactly as plan Task 4 specifies, prose names the new file names, links only point to directories that exist — the files do not exist on this branch and S4b merges second — cost if wrong: quote drift, caught at the orchestrator's checkpoint (Bubble-up).
Ruling B: per-task review = two parallel reviewers: the user-mandated fresh reader (page + code, not the task text) and a spec-compliance reviewer (brief + diff) — the reader cannot check coverage of the required content without the brief — cost if wrong: one extra review seat per task.
Ruling C: make fleet-test is not run — it reads docs/crds/api-reference.md and docs/fleet-manager only, neither changes here — cost if wrong: a fleet docs test fails in CI on the PR.
Task 5: dispatched implementer ab85ff631ac06fb19 (opus), BASE 5e5c396e4
Task 5: implementer DONE_WITH_CONCERNS fb657cabe; carry to T6: installation.md requirements+grace table; to T7: camundarelease.md SearchServer link
Task 5: review: spec ✅ approved (minors: version msg, contract wording); reader: 9 fact errors + 10 reader problems -> fix round 1 (findings task-5-findings-r1.md)
Bubble-up: api/v1/searchserver_types.go:135-139 status.version GoDoc says 'runs' but controller writes the desired version (eckserver/controller.go:229)
Task 5: fix round 1/5 (19 addressed, 0 open; commits fb657ca..8b2c4ee)
Task 5: minor (deferred): searchserver.md:242 version intro sentence vs the release-not-found row
Task 5: minor (deferred): searchserver.md:196 "the server does not start" less exact than before
Task 5: minor (deferred): searchserver.md:287 deleting derived account reads as contradiction without its reason
Task 5: minor (deferred): verify searchserver.md:285 KeystoreReady ClusterTaken "while the bucket needs keystore entries" against takenGuard
Task 5: complete (commits 5e5c396..8b2c4ee, review clean)
Task 6: dispatched (BASE 8b2c4ee2b)
Task 6: implementer DONE_WITH_CONCERNS c43452a3a (no renovate markers in quotes; claims.md and upgrade page unchanged, no old kind); reviewers dispatched
Task 6: review: spec ✅ approved; reader: 9 findings -> fix round 1 (task-6-findings-r1.md)
Ruling: quoted example YAML in the guides omits the `# renovate:` comment lines — existing guides already quote example files without them and the marker is tooling for Renovate, not for readers — cost if wrong: the quotes differ from the files by comment lines only; a later edit adds them.
Ruling: installation.md upgrade note about ElasticsearchCluster stays although the reader calls it migration text — orchestration brief and plan keep it until the kind is removed — cost if wrong: none, S6 deletes it.
Task 6: fix round 1/5 (9 addressed, 0 open; commits c43452a..c372d0a)
Task 6: complete (commits 8b2c4ee..c372d0a, review clean)
Task 7: dispatched (BASE c372d0a48)
Task 7: implementer DONE_WITH_CONCERNS b6ae2cac0 (option details beyond facts: NotAllowed, InvalidParameters size, Warning severity)
Task 7: review: spec "Needs fixes" (2 Important: structure), reader: 3 completeness findings on the old kind + reader problems -> fix round 1 (task-7-findings-r1.md)
Ruling: searchconfig.md, objectstorageconfig.md, logicalbackupelasticsearch.md name only the SearchServer, not also the old kind that still exists on the feature branch — plan Task 7 says these roles "become the SearchServer" and the integration diff to main shows only the swap; the old kind's own page still documents it until its removal — cost if wrong: on the feature branch only, these pages omit the old kind until the removal change.
Bubble-up: api/v1/searchconfig_types.go GoDoc of snapshotRepository and nodeCount (and api-reference.md:3915-3916) says only "An ElasticsearchCluster sets it" — the removal change rewrites it (plan scope check of the claims change lists searchconfig_types.go).
Task 7: fix round 1/5 (8 addressed, 0 open; commits b6ae2ca..6e853ea)
Task 7: minor (deferred): objectstorageconfig.md:60 "cannot use EKS Pod Identity yet" reads as contradiction after "Use it for ... EKS Pod Identity"
Task 7: minor (deferred): camundaclusterclaim.md:56 paragraph still about 15 sentences
Task 7: complete (commits c372d0a..6e853ea, review clean)
Final review: dispatched (range 5e5c396e4..6e853ea)
Final review: Ready, 6 minors -> one fix wave (final-findings.md); deferred minors triaged: 242 fix (in wave), others leave
Final review: fix wave 6/6 addressed (commit 3a4f90a), re-review clean. Gates: mkdocs --strict 0, docs-sentences 0 total, git status clean.
PR: https://github.com/konsole-is/camunda-operator/pull/1322 at 3a4f90a84
