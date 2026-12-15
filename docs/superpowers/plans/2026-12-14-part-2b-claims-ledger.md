# SDD ledger — plan: /home/aegir/Documents/personal/camunda-operator/docs/superpowers/plans/2026-12-13-neutral-search-server-part-2-plan.md

Scope: section `### S3` only, Tasks 1 to 9 (briefs written by hand, not by task-brief). Branch feat/neutral-search-server--claims off 5e5c396e4. Spec: docs/superpowers/specs/2026-12-09-neutral-search-server-design.md (reachable). Orchestration brief: docs/superpowers/plans/2026-12-14-part-2b-wave-s3-s4.md.
Shared context file: context.md in this workspace (global constraints, rulings, S3 frame lines 955-1094).

## Pre-flight scan

| Tasks | Shared file / interface | Finding |
| --- | --- | --- |
| 1 → 3 | `searchserver` wrapper (NewBuilder, ExtractInto, Default*) | consistent |
| 2 → 3, 7, 8 | constants RegistrationSearchServer, BackingSuffixSearchServer, SuffixSearchServerAccount, SuffixElasticsearchAccount; rendered schema | consistent |
| 2 → 9 | page scenarios stale after Task 2 until Task 9 | plan states it; implementers of 3-8 run focused tests, not fleet scenario gates |
| 3 → 4 | searchserver.Handler, adapter.KindSearchServer | consistent |
| 4, 6 | both regenerate config/rbac/role.yaml | sequential, fine |
| 5 → 9 | fleet policy TS, fixtures; fleet gates at 9 | consistent |
| 6 | docs/crds/environment.md | plan gives it to S3; brief ruling 5 says S4b owns every file under docs/. See Ruling 1 |
| 7 → 8 | none beyond constants | consistent |
| 8 | shared e2e file content fixed byte for byte | consistent with S4a |
| each task self-check | tests vs code vs files | Task 1-9 internally consistent; Task 3 test list matches the handler table; Task 4 envtest writes server status, allowed because no server controller runs in that suite |
| rules file | names the S1 worktree; lacks lines for lint-renovate, test-version-stamp, fleet-app-test, fleet-stories-test, fleet-scenarios-test | Ruling 2 |

Ruling 1: S3 edits docs/crds/environment.md as the plan says (Task 6) — the S4 section explicitly excludes environment.md from S4's files, and brief ruling 8 says "file ownership as the plan states"; ruling 5 is the general split — cost if wrong: a merge conflict with S4b on one page, resolved at the second merge.
Ruling 2: implementers use this worktree, not the S1 path of the rules file; heavy commands without a row use the wrapper with no --memory, as the rules file says — cost if wrong: none.

## Tasks
Ruling 3: Task 1 goldens sit in testdata/golden/ as the DatabaseServer twin does, not testdata/ as the plan names — twin convention wins — cost if wrong: a path move.
Task 1: complete (commits 5e5c396..3693fff, review clean)
Task 1: minor (deferred): five comments inherited from the twin carry a semicolon or "may" (health.go:27, resource.go:141, builder.go:55, builder.go:175, mutator.go:72) — fix in the final wave
Task 1: minor (deferred): builder_test.go:122,134 cell name db-port, rename to search-port
Note: after Task 2, pkg/claimpolicy TestEveryBuiltinChoiceParameterHasAList fails until Task 5 (expected by the plan).
Task 2: complete (commits 3693fff..e7dd215, review clean)
Task 2: minor (deferred): registrations_test.go:230 does not fail on a default in an unexpected section (old test did); add a check on the number of default sections
Task 2: minor (deferred): schemas.go:81 and searchServerSizeProperty comments repeat the code, drop them
Task 2: minor (deferred): names.go:51 pre-existing label "(CL4)" in the block of the new constant
Task 3: complete (commits e7dd215..a65349b, review clean)
Task 3: minor (deferred): searchserver_test.go:936 reads Spec.Storage.ClassName without require.NotNil(Spec.Storage)
Task 3: minor (deferred): serverNameLimit 36 duplicates the CEL marker of SearchServer (no test ties them)
Task 4: complete (commits a65349b..0499dba, review clean)
Task 4: minor (deferred): searchserver_envtest_test.go:401-409 Orphan spec checks the owner reference once after expectGone; twin wraps it in Eventually
Task 4: minor (deferred): newSearchServerRequest copies newElasticsearchRequest (old one goes in the removal sub-PR)
Ruling 4: S3 adds the SearchServerClass entries to fleet-manager/src/components/setup/environments/{option-settings.tsx,impact-line.tsx} that tsc needs after StorageChoiceKind gains SearchServerClass — S5 has not started and owns nothing yet, S4a/S4b do not own fleet-manager, every gate must pass before the PR; minimal entries only — cost if wrong: S5 reshapes two lines.
Bubble-up for S5: fleet-manager settings.ts:176 choiceKind and choiceMessage know only the two old kinds (preset text for any kind but DatabaseServerClass).
Task 5: complete (commits 0499dba..09b63d6, review clean)
Ruling 5: TypeScript listedItems offers every name of spec.searchServerClasses even with no loaded SearchServerClass object (database side drops such names) — the plan's builtins test requires it and no page loads the objects until the fleet sub-PR — cost if wrong: a deleted listed class shows as a card; the fleet sub-PR switches back to presetItems once objects load (bubble-up).
Task 5: minor (deferred): builtins.ts:319-320 doc comment of builtinOption badly reflowed; listedItems has no comment
Bubble-up for S5: without an Environment and with no loaded SearchServerClass objects the default option search-server is disabled ("No SearchServerClass is offered") in the create flow until pages load the objects.
Task 6: complete (commits 09b63d6..1feadcd, review clean). role.yaml unchanged: eck markers already grant get/list/watch on searchserverclasses.
Task 6: minor (deferred): environment.md:+113 states the size need per class name (cloudnative-pg or eck)
Task 7: complete (commits 1feadcd..c64a98d, review clean)
Task 8: complete (commits c64a98d..97484f6, review clean)
Task 8: minor (deferred): clusterclaim_test.go:407 AfterAll deletes the SearchServerClass with the default wait, blocks on the cascade if the first It fails; add --wait=false or delete the server first
Task 9: in flight; coordinator says continue to the PR (rulings 1-5 accepted).
Task 9: complete (commits 97484f6..67ec363; gates all pass per report; nolint:lll on the conformance schema copy and the Plugins page count 7->8 to be judged in the final review)
