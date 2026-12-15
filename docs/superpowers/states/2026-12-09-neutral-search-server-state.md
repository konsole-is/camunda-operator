---
feature: neutral-search-server
spec: /home/aegir/Documents/personal/camunda-operator/docs/superpowers/specs/2026-12-09-neutral-search-server-design.md
plan: /home/aegir/Documents/personal/camunda-operator/docs/superpowers/plans/2026-12-09-neutral-search-server-plan.md
tracking_issue: #1260
sub_pr_approval: autonomous
sub_pr_review_loop: on
sub_pr_target: main            # each part is its own PR to main, merged by the user; parts 2b and 4 use a feature branch with sub-PRs, set when their plan is written
status: review
---

# Neutral search server — orchestration state

The spec, the plan, and this file are local to the main checkout (`docs/superpowers/` is gitignored). Never copy them into a worktree, and never commit them.

Order set by the user on 2026-12-09: this epic, then the 8.10 leftovers (#826-#830, #1004), then new features (#1257, #1189).

## Phases

- **Phase 1 (foundational)** — `#1311` the engine package, one PR to `main`
- **Phase 2** — `#1312` in two steps: 2a shared class plumbing (one PR to `main`), 2b the swap (feature branch `feat/neutral-search-server` with sub-PRs, then one PR to `main`)
- **Phase 3** — `#1313` neutral names of the backup kinds, one PR to `main`
- **Phase 4** — `#1314` conformance, guide, fleet manager pages (feature branch `feat/search-class-conformance` with sub-PRs, then one PR to `main`)

The phases run in sequence. Each later phase gets its own plan file when it starts, written from the merged code.

## PRs / worktrees

| Issue | Branch | Worktree path | PR (→ base) | Status |
| --- | --- | --- | --- | --- |
| #1311 | `refactor/resolve-search-engine-once` | removed | #1315 → `main` | merged 2026-12-13 (91f786539), worktree and branch removed |
| #1312 (2a) | `refactor/share-class-plumbing` | removed | #1317 → `main` | merged 2026-12-13 (5df9f5c23) |
| #1312 (2b) | `feat/neutral-search-server` | `.claude/worktrees/neutral-search-server` | #1338 → `main` | integration PR open 2026-12-15 at a70720b8b (`Closes #1312`), READY for the user's merge: Copilot auto-review 'approval recommended' with no findings, 27 checks pass incl. all e2e jobs, 2 skipped by design; holds the merge of main 8aea25b19; checkpoint review clean (8 criteria met); Copilot auto-review per push, never re-request; the user merges. After the merge: remove the worktree and branch, start #1313 |
| #1312 (2b S1) | `feat/neutral-search-server--api` | `.claude/worktrees/neutral-search-server--api` | #1320 → `feat/neutral-search-server` | merged 2026-12-13 into the feature branch as bda0c24b0, worktree and branch removed |
| #1312 (2b S2) | `feat/neutral-search-server--eck` | removed | #1321 → `feat/neutral-search-server` | merged 2026-12-14 into the feature branch as 5e5c396e4, worktree and branch removed; ledger `plans/2026-12-13-part-2b-s2-ledger.md` |
| #1312 (2b S3) | `feat/neutral-search-server--claims` | `.claude/worktrees/neutral-search-server--claims` | #1324 → `feat/neutral-search-server` | self-merged 2026-12-14 as b86fc8872 (27 checks green incl. the new claim e2e suites), worktree removed; ledger `plans/2026-12-14-part-2b-claims-ledger.md`, fix wave report `plans/2026-12-14-part-2b-claims-final-fix-report.md` |
| #1312 (2b S4a) | `test/neutral-search-server--manifests` | `.claude/worktrees/neutral-search-server--manifests` | #1323 → `feat/neutral-search-server` | self-merged 2026-12-14 as e20ec628e (27 checks green incl. e2e), worktree removed; was open at 6c413823b, all local gates pass, Copilot round 1 requested; merge before the docs PR (ledger `plans/2026-12-14-part-2b-manifests-ledger.md`) |
| #1312 (2b S4b) | `docs/neutral-search-server--docs` | `.claude/worktrees/neutral-search-server--docs` | #1322 → `feat/neutral-search-server` | self-merged 2026-12-14 as 21af1e6a8 (Copilot round 2 clean on 732a87ff4, Lint/Tests/Chart/Fleet green), worktree removed |
| #1313 | `refactor/neutral-backup-kind-names` | — | — → `main` | not-started |
| #1314 | `feat/search-class-conformance` | — | — → `main` | not-started |
| #1312 (2b S5) | `feat/neutral-search-server--fleet` (deleted) | removed | #1325 → `feat/neutral-search-server` | self-merged 2026-12-14 as da804ba0e after 8 Copilot rounds (round 8 clean on ccdcaf807; Lint, Tests, Chart, Fleet manager, journeys green). Ledger `plans/2026-12-14-part-2b-fleet-ledger.md`. Next: re-check S6 Tasks 3-4 against da804ba0e, then S6 in two sub-PRs (`refactor/neutral-search-server--drop-option`, then `refactor/neutral-search-server--remove`) |
| #1312 (2b S6a) | `refactor/neutral-search-server--drop-option` (deleted) | removed | #1327 → feat/neutral-search-server | self-merged 2026-12-15 as bc79c74a3 (Copilot clean in one round, non-e2e checks pass) |
| #1312 (2b S6b) | `refactor/neutral-search-server--remove` (deleted) | removed | #1332 → feat/neutral-search-server | self-merged 2026-12-15 as 7e84a6846 (Copilot clean in one round on 72a23b6b1; all checks green incl. the 14 e2e jobs). Next: checkpoint review, then the integration PR to `main` |
| #1312 (2b align) | `refactor/neutral-search-server--align` (deleted) | removed | #1337 → feat/neutral-search-server | self-merged 2026-12-15 as a70720b8b (Copilot: approval recommended, non-e2e checks pass) |

## Contracts

| Name | Realization | Realized in | Status |
| --- | --- | --- | --- |
| `search-engine-value` | merged to `main` before the consumers start | #1315 | locked |

## Bubble-up log

- 2026-12-13, #1320 Copilot round 1 (balanced, head fc4233777): one low finding declined: `Environment.spec.searchServerClasses` is described as enforced and nothing reads it until S3. Checkpoint before the integration PR: verify the description and `docs/crds/environment.md` against the claim policy of S3.

- 2026-12-09, planning: the claim key prefix change moved from #1311 to #1312. In #1311 it would rename the Lease of each live cluster with no kind change around it, and the upgrade e2e suite could break. Both issue bodies and the spec say so.
- 2026-12-09, planning: the snapshot requests of today hold no engine-only field, so the engine value has no snapshot entry. The spec says so.

## Decisions of the user (2026-12-09)

- The backup and restore kinds get neutral names in this epic.
- The release holds one version for each engine (`spec.searchServer.versions`). The database side does not change, and #564 owns its engine question.
- Seam first, then swap. Shared class plumbing, not a copy. A short set of conformance checks for a search class.
- The snapshot repository is a duty of each class (option A), with a guide entry and a conformance check.

## Pending snapshot

CURRENT (2026-12-15), read this block first; the text below it is older history.

RESUME ON ANOTHER COMPUTER: the planning files of this epic are on the branch `chore/neutral-search-server-planning` of origin (never merge it, never open a PR from it; delete it when the epic is done). `docs/superpowers/` is gitignored, so after a fetch copy the files into the main checkout: `git fetch origin && git archive origin/chore/neutral-search-server-planning docs/superpowers | tar -x -C <main checkout>`. The frontmatter paths and the paths in this file are absolute for `/home/aegir/Documents/personal/camunda-operator`: read them relative to the main checkout there. What does not travel: the session scratchpad (the one report that later parts need is copied to `plans/2026-12-15-integration-checkpoint-review.md`), the project memory of Claude, the bounded-command record (`plans/2026-12-13-part-2b-rules.md` holds lines measured on this machine: measure again there with `feature-dev-workflow:bounding-heavy-commands`), and the integration worktree (create it with `git worktree add .claude/worktrees/neutral-search-server feat/neutral-search-server` only if #1338 is still open). Standing rules that live in memory and matter most: the user merges every PR into `main`; sub-PRs into a feature branch are mine to merge; implementation subagents run on Opus at most; no migration work; decide obvious scope myself; never `gh run watch`.

1. **#1338** (`feat/neutral-search-server` → `main`, `Closes #1312`) is READY and waits for the user's merge. Never merge it myself. Check `gh pr view 1338 --json state` before any report. A push to it triggers an automatic Copilot review: triage each, never re-request.
2. After the user merged #1338: remove the integration worktree `.claude/worktrees/neutral-search-server` (`chmod -R u+w bin` first) and the local branch; confirm #1312 closed; set its rows to merged.
3. Then part 3, **#1313** (`LogicalBackupElasticsearch` → `LogicalBackupSearch`, `LogicalRestoreElasticsearch` → `LogicalRestoreSearch`; one PR to `main`, branch `refactor/neutral-backup-kind-names`). Plan it from the merged code with `feature-dev-workflow:planning-a-feature` / `superpowers:writing-plans`. The inventory is done: `docs/superpowers/plans/2026-12-15-part-3-inventory.md` (159 files name the kinds, about 172 touched, about 51 renames; proposed order: neutral texts, one atomic rename commit with API + packages + manifests + `PROJECT` + generated TS + chart grants, then a fleet naming pass and the docs; trap: `holderKinds` in `pkg/clusterclaim/claim.go` must change in the same commit or a claim is never released; `storageSizes.elasticsearch` sits on the shared sizes type, so the RDBMS CRD schema changes too; the fleet storage kind label `"elasticsearch"` is the app's own label and a separate change). Other inputs: the e2e helpers `itBacksUpTheElasticsearchCluster` and `itRestoresTheElasticsearchCluster`; `status.storageSizes.elasticsearch` and `pkg/logicalbackup/sizes.go`; the Backups tab and `backups.spec.ts` of the fleet manager; item 2 of the older notes below (texts that still name Elasticsearch, the `pinnedStorageMatches` message).
4. After #1313 merges: the single plugins-repository PR (pins and tests), as the user agreed on 2026-12-13.
5. Then part 4, **#1314** (conformance, guide, class pages, `ECKSettings` editor). Extra input from the checkpoint of 2026-12-15: the rollout view has no search twin of `databaseServerRefusals` (a release with an Elasticsearch version below the floor shows no warning).
6. Rulings of 2026-12-15 (the user: decide obvious scope myself, "why is that even a question, obviously"). Part 3 (#1313) includes: the fleet manager's storage kind label `"elasticsearch"` becomes `"search"` everywhere (user confirmed); the upgrade notes in `docs/installation.md` (~178-215) are removed (no-migration rule); the create form WARNS on an empty storage size for both server kinds and does not block (user 2026-12-15: required only if always needed; `ServerStorage.size` is needed only by a class that runs the server in pods, so the API keeps it optional); the form resolves an Environment default the way the Go code (`pkg/claimpolicy`) does. Update the body of #1313 for this added scope when planning (`feature-dev-workflow:writing-github-issues`). The rollout refusals twin stays in part 4 and is confirmed by the user ("definitely warn at least"): warn in the rollout view, and check whether the release editor can refuse a version below the lowest floor. Upgrade notes removal confirmed by the user. Environment default: the user agreed 2026-12-15 that the form follows Go (match the default `value` against choice values, never names; no API rule). All four points are now settled by the user. Older wording of the questions: (a) an Environment default equal to the name of a choice of another class resolves differently in Go and in the form; (b) the create form accepts an empty storage size, and the server then reports `StorageSizeMissing`; (c) `docs/installation.md` lines ~178-215 hold upgrade notes that the no-migration rule forbids.

Wave S3/S4a/S4b DONE 2026-12-14: feature branch at 21af1e6a8 (#1323 e20ec628e, #1324 b86fc8872, #1322 21af1e6a8); its tree equals the CI-green head 732a87ff4; post-wave `make fleet-scenarios` (no diff), `mkdocs build --strict`, `make docs-sentences`, e2e vet all pass. Checkpoint (`reviewing-feature-progress`) coherence sweep dispatched. Checkpoint clean (`plans/2026-12-14-part-2b-checkpoint-s1-s4.md`). S5 dispatched (see its row). S6 is planned (part 2 plan lines 1830-2063) and split in two sequential sub-PRs, rulings in `plans/2026-12-14-part-2b-wave-s3-s4.md` (S6 section). NEXT (older wording): act on the sweep, then plan and run S5 (`--fleet`) with these inputs: the search-server note never renders (`settings.ts` ~176 gives SearchServerClass no choiceKind), default option disabled in the create flow without an Environment until pages load SearchServerClass objects, no warning for a claim name of 30-40 chars, `builtinStorageOf` (`components/cluster/requests.ts` ~280) does not know SearchServer, `listedItems` vs `presetItems`, minimal entries in `option-settings.tsx` and `impact-line.tsx`, no Environment editor section for search server classes. Then S6 (`--remove`; GoDoc notes in `plans/2026-12-13-part-2b-s2-inputs.md`, plus `newSearchServerRequest` helper copy, `takenGuard` duplicate), checkpoint, integration PR `Closes #1312` (user merges; body names the `PROJECT` hand edits). Report wave rulings to the user at the integration PR. Earlier text of this entry: Wave S3 ∥ S4a ∥ S4b running (2026-12-14): three sub-orchestrators, brief and rulings in `plans/2026-12-14-part-2b-wave-s3-s4.md`; each ends with an open sub-PR, then I run the local review, the Copilot loop (manual request), the CI gate, and the merge, S3 first; after the last merge run `make fleet-scenarios`, `mkdocs build --strict`, and the e2e vet line on the feature branch. Earlier text of this entry: S2 merged into `feat/neutral-search-server` as #1321 (5e5c396e4), worktree and branch removed, ledger with all rulings in `plans/2026-12-13-part-2b-s2-ledger.md`. Next: load `feature-dev-workflow:fanning-out-with-worktrees` and `feature-dev-workflow:maintaining-architectural-coherence`, write the task lists of S3 (`--claims`: claims, CamundaCluster, backups consume SearchServer) and S4 (`--manifests`: samples, docs, chart) from the part 2 plan, `plans/2026-12-13-part-2b-s2-inputs.md` (handoff sections for S3, S4, S6 and the notes from the S2 reviews), and the inventory. Run them in parallel worktrees off 5e5c396e4, each with subagent-driven development, sub-PR `Towards #1312`, local review before Copilot, manual Copilot request per round, merge when clean and Lint/Tests/Chart pass. S3 must set `spec.identity.serviceAccountName` on claim servers. S4 writes `docs/crds/searchserver.md` with `ContractTaken`, `ClusterTaken`, and the ServiceAccount rules. Then S5 (`--fleet`), S6 (`--remove`), `reviewing-feature-progress`, the integration PR with `Closes #1312` (the user merges; body names the `PROJECT` hand edits). Report to the user at the integration PR: the S2 rulings were reported on 2026-12-14. Earlier snapshot text follows.


1. Part 2a merged 2026-12-13 as #1317 (5df9f5c23); worktree and branch removed; its ledger is `docs/superpowers/plans/2026-12-13-part-2a-ledger.md`. Part 2b is planned in `docs/superpowers/plans/2026-12-13-neutral-search-server-part-2-plan.md` (section "Part 2b"): feature branch `feat/neutral-search-server`, integration worktree `.claude/worktrees/neutral-search-server`, sub-PRs S1-S6 into it (autonomous approval, review loop on, I merge sub-PRs; the user merges the integration PR). Next action: create the feature branch and worktree, then S1 (the API) in `.claude/worktrees/neutral-search-server--api` with `superpowers:subagent-driven-development`; S2-S6 get their task lists when they start.
   After part 3 merges: one PR in the plugins repository that moves its pins and follows in its tests (user agreed 2026-12-13; details at the end of the part 2 plan file).
   S1 (2026-12-13): PR #1320 open into the feature branch at fc4233777, all tasks reviewed, final review and one fix wave done, local gates green. Next: Copilot loop on #1320 (manual request per round, `feature-dev-workflow:copilot-review-loop`), merge it into `feat/neutral-search-server` when clean and Lint/Tests/Chart pass, remove the S1 worktree, then write the S2 task list from `docs/superpowers/plans/2026-12-13-part-2b-s2-inputs.md`, the plan's S2 notes, and the inventory. Rulings of S1 are in `<S1 worktree>/.superpowers/sdd/2026-12-13-neutral-search-server-part-2-plan/progress.md`: copy it to `docs/superpowers/plans/2026-12-13-part-2b-s1-ledger.md` before the worktree goes.
2. Notes of the final review for later parts: set the version floor as an `Engine` field in `For` (no switch in `AllowsVersion`/`FloorText`); claim prefix `elasticsearch|` becomes the storage kind in part 2; texts with no resolved engine still name Elasticsearch (`camundaoptimize/finalizer.go`, `logicalrestoreelasticsearch/recovery.go`, `compatibility.go`, the `consumer` consts, the `snapshotrepository` error); `pkg/snapshotrepository` is typed on `pkg/esadmin` and imports `pkg/logicalbackup` (never the reverse); an unknown engine releases a backup finalizer without cleanup, decide when the enum has a second value; the guard allow list in `pkg/searchengine/readers_test.go` moves with the ECK packages in 2b; the `pinnedStorageMatches` same-name message reads `changed from "x" to "x"`, name the kind when #1313 renames the backup kinds; the immutability spec must assert "engine is immutable" once a second engine exists.

## Resume checklist

For a fresh Claude session resuming this work: invoke `feature-dev-workflow:resuming-a-feature`. Fallback:

1. Read this state file in full.
2. Read the plan and the spec at the absolute paths in the frontmatter.
3. Verify each open PR with `gh pr view <num>`. The user merges PRs to `main` without a note, so check the state before any report.
4. For each `in-progress` or `draft` row, check `git -C <worktree> status -sb`.
5. Work the Pending snapshot.
