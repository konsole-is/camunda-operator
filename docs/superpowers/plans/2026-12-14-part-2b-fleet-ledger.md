# SDD ledger — plan: /home/aegir/Documents/personal/camunda-operator/docs/superpowers/plans/2026-12-13-neutral-search-server-part-2-plan.md

Scope: section `### S5` (lines 1527-1826), Tasks 1-10 only. Task 11, final review, PR, review loop belong to the orchestrator.
Worktree: /home/aegir/Documents/personal/camunda-operator/.claude/worktrees/neutral-search-server--fleet, branch feat/neutral-search-server--fleet, start 21af1e6a8.
Spec: /home/aegir/Documents/personal/camunda-operator/docs/superpowers/specs/2026-12-09-neutral-search-server-design.md (reachable).
Rulings source: docs/superpowers/plans/2026-12-14-part-2b-wave-s3-s4.md section "S5 (fleet) rulings" (Open decisions 1-4 as recommended).
Workspace files: implementer-rules.md (rules file with corrected worktree + fleet lines), shared-context.md, task-N-brief.md (verbatim task text, written by hand: the task-brief script would pick S1's Task N).
Helper scripts (scratch): /home/aegir/.claude-tmp/claude-1000/s/822848618240/scratchpad/fleet/{fleet-vitest.sh,fleet-scenario-specs.sh}

## Pre-flight scan

| Pair / task | Shared file or interface | Finding |
| --- | --- | --- |
| T1 -> T2 | `builtins.ts` imports, `classState`/`ServerClass` | T1 changes imports only, T2 consumes. OK sequential. |
| T1 -> T4 | `components/cluster/requests.ts` | T1 import change, T4 adds SearchServer branch. OK. |
| T1 -> T5 | `references-section.tsx` | T1 import change, T5 adds part. OK. |
| T2 -> T3 | `builtinOption` choices, `SearchServerClass` objects | T3 must feed `objects.SearchServerClass` that T2 reads. OK. |
| T3 -> T8 | `searchServerNameErrors` message | T8 story `SearchServerLongClaimName` shows it. OK. |
| T3 -> T9 | storage step error | T9 scenario test asserts it. OK. |
| T4 -> T8 | `request-fixtures.ts`, builtin-storage stories | T4 adds three stories, T8 changes defaults. OK. |
| T5 -> T9 | option note for SearchServerClass | T9 environments.spec asserts it. OK. |
| T6 -> T9 | `spec.searchServer.versions` in seeded releases | consistent value 9.2.4. OK. |
| T2-T9 -> T10 | docs check against code | OK. |
| T1 | self | consistent. |
| T2 | self | consistent. Replaces one S3 test whose intent the ruling changed (plan says so). |
| T3 | self | consistent. |
| T4 | self | consistent. |
| T5 | self | consistent. |
| T6 | self | `RELEASE_IN_USE_TEXT` keeps "Elasticsearch cluster" (old kind lives until S6). OK. |
| T7 | self | needs reading Go code read-only. OK. |
| T8 | self | step runs `make fleet-stories-test`: conflicts with orchestrator instruction (long gates are Task 11). |
| T9 | self | step runs `make fleet-scenarios-test` (all specs): orchestrator narrows to changed specs. |
| T10 | self | step asks for a "fresh reader" review: implementers dispatch no subagents. |

Ruling: Task 8 skips `make fleet-stories-test` — the orchestrator runs every long gate in Task 11 — a broken story surfaces one step later, at Task 11.
Ruling: Task 9 runs `make fleet-scenarios` and only the changed specs (`cluster-create.spec.ts`, `environments.spec.ts`) through fleet-scenario-specs.sh — orchestrator instruction — another spec broken by the seed change surfaces at Task 11.
Ruling: Task 10's fresh-reader fact check is done by the Task 10 task reviewer (sentence list, true/false with file:line) — implementers may not dispatch subagents — none.
Ruling: narrow vitest runs use fleet-vitest.sh under the fleet test memory budget (4352M) — the rules file has only the full-suite line and allows a narrower argument — none.

## Tasks
Task 1: dispatched implementer a8f99ef3d54f08acc (sonnet), BASE 21af1e6a8
Task 1: complete (commits 21af1e6..60452ec, review clean). Extra files forced: cloudnativepg-settings-editor.tsx import, databaseservers/isomorphic.test.ts list. Minor deferred: ServerClass doc comment wordy (state.ts), no own isomorphic test in serverclass/.
Task 2: dispatched, BASE 60452ecac
Task 2: implementer a2ccf89676010480b (opus) -> 99299caff. Extra file: policy/types.ts comments (made false by the change). Trailer names Opus 5.5.
Ruling: commit trailers carry `Claude Fable 5.2` as the orchestrator gave — its dispatch is explicit and the rules file's "model you run on" line is overridden (fixed in implementer-rules.md) — a wrong trailer is reworded before the PR. 99299caff gets its trailer fixed in its fix round or by an amend before Task 3.
Task 2: reviewer a920fb9d7a4b7f6d6 (opus) dispatched
Task 2: review approved, 0 Critical/Important. Polish round 1 (reviewer Minors: fold the two class branches into one via CLASS_LISTS, comment wording, trailer) amended -> f85f56391, scoped re-review a2d685d033de18588 approved (it ran a plain tsc, outside the wrapper: process slip, noted).
Task 2: complete (commits 60452ec..f85f563, review clean). Replaced S3 test: "search-server offers the classes of spec.searchServerClasses" (intent changed by the one-behavior ruling). Extra file: policy/types.ts comments. Deferred minor: test names repeat "search-server" inside their describe (brief gives exact names).
Task 3: dispatched, BASE f85f56391
Task 3: implementer a23bca433f97bffc7 (opus) -> fe88d93d5; reviewer a1951f3b40bc6378d (opus) dispatched
Task 3: review approved, 0 Critical/Important. Cannot-verify 1 (name made longer after going back): resolved by reading use-create-flow.ts:60-84, next() re-runs the checks of every step up to the current one, so the storage error blocks again. Cannot-verify 2 (failed SearchServerClass read blocks): through the unchanged `sources` -> storageFailures path shared with DatabaseServerClass, load-level read error tested; accepted.
Task 3: polish round 1 sent to implementer (Next assertion form, comment wrap). Deferred minor: bare "search-server" literal in names.ts (one call site, matches the decisions table).
Task 3: polish round 1 amended -> 231dfa0d7; controller re-read the 2-hunk diff (assert Next disabled, comment wrap): correct.
Task 3: complete (commits f85f563..231dfa0, review clean).
Task 4: dispatched, BASE 231dfa0d7
Task 4: implementer ac7b9a4a19a74cede (opus) -> 1e697fa5e
Task 4: review aff02731dee10353b approved, 0 Critical/Important. Extra file: cluster-page.test.tsx fixture gets the two required empty arrays (type-check). Changed call shape (no expectation) in 5 builtinStorageOf calls of requests.test.ts.
Task 4: complete (commits 231dfa0..1e697fa, review clean). Deferred minors: cluster-view.tsx:105 doc line 104 chars, requests.test.ts:916 helper could use BuiltinStorageObjects, DatabaseServer storageFacts error order changed (ignored fields before restore point, no dependent).
Task 5: dispatched, BASE 1e697fa5e
Task 5: implementer a236adfb9d9c55caa (opus) -> 5aa6cfb20 (Opus trailer again). Extra files: impact.test.ts, rows.test.ts sources() helpers get searchServerClasses: [] (tsc). Changed assertion: page.test.tsx read kinds list gains SearchServerClass (intended by the brief).
Ruling: the SearchServerClass note of option-settings.tsx becomes "No search server class is allowed. A new claim that picks this option is refused until you check one under Search server classes." — the editor now has that part, and the DatabaseServerClass note has this form (twin rule) — one text and its test, Task 9 spec and Task 10 docs follow it.
Task 5: review a1199698768bb0ac5 approved, 0 Critical/Important (minors: trailer, note text = my ruling). Polish round 1 sent (note text, trailer). Task 10 must add the part and spec.searchServerClasses to environments.md (noted).
Task 5: polish round 1 amended -> 49127d1ea (note text + its test; no other "names one." hit). Trailer refused by the implementer: Fable 5.2 names a model that did not write the commit.
Ruling: trailers name the model that wrote the commit (the original rules-file line), not Fable 5.2 — the Fable line is false attribution for opus/sonnet work, and a subagent rightly refused it — the orchestrator rewords the trailers before the push if it wants another line. Branch now mixed: 60452ec (sonnet), f85f563, 231dfa0, 1e697fa (opus) carry the Fable line, 49127d1 carries Opus 5.5. Rules files changed back.
Task 5: complete (commits 1e697fa..49127d1, review clean).
Task 6: dispatched, BASE 49127d1ea
Task 6: implementer a321a5915d2f68bcd (opus) -> 0afd1dcbf. Extra files: actions.test.ts (delete message = new RELEASE_IN_USE_TEXT), release-detail.test.tsx (sources gains searchServers: []).
Ruling: the release editor no longer checks the hidden `spec.elasticsearch` version — a hidden field must not block a save with nothing to correct, and ruling 3 keeps its value untouched — a malformed old value reaches the API server, which still validates it.
Task 6: review aa1237cce02a77fb7 approved, 0 Critical/Important. Story file untouched: it reads releaseFixtures(), so it shows the new entry (confirmed by reviewer).
Changed existing tests (ruling 3): draft.test.ts drops the `spec.elasticsearch.version` error case and the Elasticsearch-cluster version-change line, replaced by search server cases. actions.test.ts:43 expects the new RELEASE_IN_USE_TEXT.
Task 6: complete (commits 49127d1..0afd1dc, review clean). Deferred minor: new import cycle rows.ts <-> draft.ts (searchServerVersion in draft.ts as the plan places it, usedByText in rows.ts), call-time only, safe today.
Task 10 note: presets-and-releases.md may quote the old RELEASE_IN_USE_TEXT.
Task 7: dispatched, BASE 0afd1dcbf
Task 7: implementer abaeaf31e4a50952b (opus) -> b1c96bccb (impact text kept both clauses; implementer notes first clause overstates: re-registration only on repository settings change)
Task 7: review aabfe932890f8b1f7 approved, 0 Critical/Important; Go citations verified.
Ruling: the SearchServer impact line says "registers its snapshot repository again when the bucket, base path, region, or endpoint changes." — eckserver re-registers only on a repository settings change (snapshotrepository.go:96-104, snapshotrepository/settings.go:83-84), and a partly true clause is a false sentence — the line differs in form from the ElasticsearchCluster line until that kind goes. Polish round 1 sent.
Task 7: polish round 1 amended -> 953d7c5c2; controller re-read the diff (one text and its test): correct.
Task 7: complete (commits 0afd1dc..953d7c5, review clean). Changed existing test: contracts.test.ts "knows every kind..." gets a SearchServer source (as its comment asks).
Task 8: dispatched, BASE 953d7c5c2
HANDBACK (forced) while Task 8 implementer a82a0057ca896af36 runs its own background test/lint run; Task 8 not reviewed, Tasks 9-10 not started.
RESUMED by coordinator: wait for Task 8 implementer a82a0057ca896af36 (uncommitted edits present, no report yet), then Tasks 9-10. Trailers left as they are (squash merge). Rulings accepted. Task 10 review checks: impact line and guide pages say only what eckserver does, release pages do not describe hidden spec.elasticsearch. Before hand-back, small commits with reviewers: names.ts bare "search-server" literal (T3), rows.ts<->draft.ts cycle (T6).
HANDBACK (forced again) while Task 8 implementer a82a0057ca896af36 still runs (uncommitted story/fixture edits in the tree, waiting on its own bounded test/lint run).
Task 8: implementer a82a0057ca896af36 (opus) -> aab5d0fd8 (DONE_WITH_CONCERNS).
Coordinator ruling (Task 8 concern 1): registrationSources() holds 8 built-ins, search-server Default and elasticsearch Optional; groups.test.ts count becomes healthy: 8 (follows the real number of built-ins); searchServerRegistration() stays only if a story needs it; registration-detail.stories.tsx shows search-server. Concern 2 (connections fixtures -> orders-search, 4 assertion lines) accepted, reviewer checks them. Concern 3 accepted.
Task 8: fix round 1 (coordinator ruling) sent before the review, so one review covers the whole task.
Task 8: fix round 1 -> 642f9b945 (registrationSources 8 built-ins, groups.test.ts healthy 7 -> 8 per coordinator ruling, searchServerRegistration deleted). Review of 953d7c5..642f9b9 dispatched: a7860505b97174e89 (opus).
Small fixes: dispatched one implementer (sonnet) for names.ts literal + rows/draft cycle, files disjoint from Task 8, BASE 642f9b945.
Task 8: review a7860505b97174e89 approved, 0 Critical/Important; 4 connections assertion lines checked (kind/name only); grep list verified; registration fixture matches registrations.go. Minors queued for a polish round after the small fixes land (one writer at a time): plugins/fixtures.ts:1129 comment misstates the cut schema; used-by-tab story lists a SearchConfig and a role that the handler does not report.
Small fixes: a1ed24604ae77d653 (sonnet) -> 03882a50e (SEARCH_SERVER_REGISTRATION in builtins.ts, used by names.ts), d674be8c4 (search-server-versions.ts, tests moved unchanged). Reviews: Task 3 reviewer a1951f3b40bc6378d and Task 6 reviewer aa1237cce02a77fb7 resumed. Task 8 polish round sent to a82a0057ca896af36.
Small fix 2 (d674be8c4): Task 6 reviewer approved, no findings. Note for the final review: the Task 6 brief names draft.ts as the home of the search server version helpers, now search-server-versions.ts.
Small fix 1 (03882a50e): Task 3 reviewer approved, no cycle. Both coordinator small fixes done.
Task 8: polish round 2 -> b4e52c0c1 (comment names every cut field incl. storageSize; used-by story shows only SearchServer, no role); controller re-read the diff: correct.
Task 8: complete (commits 953d7c5..b4e52c0 excluding the two refactor commits 03882a5, d674be8; review clean). Changed assertions: 4 connections lines (kind/name), groups.test.ts healthy 7 -> 8 (coordinator ruling).
Task 9: dispatched, BASE b4e52c0c1
Task 9: implementer ad5c4b31af50e0649 (opus) -> e144668da; fleet-scenarios exit 0, 2 specs 7 passed. Concern: only the 3 SearchConfigs naming elasticsearchcluster-sample moved; orders-es-http endpoints left.
Task 9: review ada654effec3b730f approved, 0 Critical/Important; every generated change follows from a seed.
Ruling: the four `orders-es-http` SearchConfig endpoints (claim-ready, claim-waiting, release-rollout, plane-ready) stay — they stand for a user-brought search engine (registration existing-search / existing-database-configs), not a sample, and the name already has the ECK SearchServer service form (eck/names.go:84) — none.
Task 9: complete (commits b4e52c0..e144668, review clean). Deferred minors: `.first()` on the refusal text in cluster-create.spec.ts, the three new endpoints lack `.default.svc` unlike the sample (brief's literal value).
Task 10: dispatched, BASE e144668da
Task 10: implementer a20e58c4dc3086581 (opus) -> fd1e479f6; mkdocs strict and docs-sentences exit 0.
Task 10: review af175093f916b88d0 Needs fixes: 30/31 fact sentences true; Important: presets-and-releases.md:127 says an Elasticsearch cluster takes a release edit and its pods roll, false after ruling 3 (presetmerge.go:58-59 reads only spec.elasticsearch.version, which the editor keeps). Coordinator checks 1 and 2 pass. Same false claim in the UI: releases/draft.ts saveEffects counts elasticsearchClusters in "... use this release. Their pods roll."
Ruling: saveEffects leaves Elasticsearch clusters out of the "Their pods roll" line, and the guide sentence drops them — no save of the editor changes what an ElasticsearchCluster reads — the release users list (line 82, delete guard) still names them because they still reference the release.
Fix round: Task 6 implementer a321a5915d2f68bcd (saveEffects, new commit), then Task 10 implementer a20e58c4dc3086581 (doc line, new commit).
saveEffects fix -> 37bfc7b44 (4 expectation changes listed in task-6-report.md). Docs fix sent to a20e58c4dc3086581.
Docs fix -> b9ec728d1: one sentence, exactly the reviewer's suggested text; controller verified the diff. Waiting on Task 6 reviewer for 37bfc7b44.
saveEffects fix 37bfc7b44: Task 6 reviewer approved. Deferred minor: release-settings.tsx:314 RELEASE_CHANGE_NOTICE still shows when saveEffects returns [] (release used only by Elasticsearch clusters).
Task 10: complete (commits e144668..b9ec728 incl. 37bfc7b fix, review clean after fix round 1).
ALL TASKS 1-10 COMPLETE. Handed back to the orchestrator.
