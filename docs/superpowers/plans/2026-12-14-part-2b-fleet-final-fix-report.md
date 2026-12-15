# Final fix wave report (#1312, fleet manager)

Branch `feat/neutral-search-server--fleet`, base of the wave b9ec728d1. Not pushed.

## Commits

- 694829712 fix(fleet-manager): count a server on a release save only when its engine version changes (#1312)
- 384ab229b fix(fleet-manager): offer no Secret namespace of a search or database server (#1312)
- 20b228aa2 docs(fleet-manager): name a built-in server in the size comments, and wrap a long doc line (#1312)
- 631675417 test(fleet-manager): keep the server class module isomorphic, and tidy two tests (#1312)
- 7f90902b6 docs(fleet-manager): regenerate the guide screenshots on SearchServer (#1312)

## Part A

1. Release save review (`src/components/setup/releases/draft.ts`, `release-settings.tsx`).
   - `saveEffects` counts a search server or a database server in "Their pods roll" only when the save changes the version of its engine. Clusters always count. Elasticsearch clusters never count. With only non-reached users it returns `[]`.
   - New `saveReview(base, draft, usage)`: the lines of `saveEffects`, then `RELEASE_CHANGE_NOTICE` only for an existing release and only when there is at least one effect line. `release-settings.tsx` uses it.
   - Database servers: `internal/controller/cloudnativepgserver/precheck.go:95-110` passes the release spec to `cloudnativepg.Resolve`, and `pkg/components/cloudnativepg/resolve.go:159-160` reads only `release.DatabaseServer.Version`. Same rule applied. SearchServer: `pkg/components/eck/resolve.go:164-172` reads only `release.SearchServerVersion(engine)`.
   - Tests (draft.test.ts): `names no search server when only the Camunda version changes`, `says no pods roll when no server version changes for the servers that use the release`, `names no database server when only the Camunda version changes`, `saveReview > adds the change notice after the effect lines of a save`, `shows no notice when the save has no effect line`, `shows no notice for a new release`. The existing `saveEffects names the search servers whose version changes` covers the engine change case.
   - Changed existing test: `names no version change for a kind of user that the release does not have` expected `["1 database server uses this release. Their pods roll."]` for a Camunda-only change with a database server user. The contract changed by the ruling, so it is replaced by the database server case above (now `[]` when only servers use the release, and no server line with a cluster).
   - Guide `docs/fleet-manager/presets-and-releases.md`: "A change rolls the pods of each cluster that uses the release, and of each search server or database server whose engine version changes."
2. `releaseSecretNamespaces` (`src/lib/usage/releases.ts`) no longer counts search server or database server namespaces. Database servers: no `ExtraEnv` reader under `internal/controller/cloudnativepgserver` or `pkg/components/cloudnativepg` (grep `ExtraEnv` lists no file there, nor under `eck`), and the resolve reads only the version, so both were removed. The test `gives the namespace of a SearchServer user as a Secret namespace` is replaced by `gives no Secret namespace of a search server or a database server` (both users present, the namespaces of the allowing Environments come back). Doc comment updated.
3. `server-size-fields.tsx` and `section-cards.tsx`: "a built-in server".
4. `src/lib/policy/isomorphic.test.ts`: removed `@/lib/databaseservers/classes`.
5. New `src/lib/serverclass/isomorphic.test.ts` (no package allowed: `state.ts` has only type imports).
6. `cluster-view.tsx` doc line wrapped. `requests.test.ts` helper `objects` uses `BuiltinStorageObjects`.

Narrow runs: vitest on `src/components/setup/releases/ src/lib/usage/` 389 passed, on `src/lib/serverclass/ src/lib/policy/ src/components/cluster/requests.test.ts src/components/fleet/` 1089 passed. A prettier fix of draft.test.ts was folded into 694829712 (fixup, not pushed).

## Part B: screenshots

`make fleet-docs-screenshots` exit 0. Changed images (none added or removed):

- `create-cluster-storage-and-access.png`: New search server is the default, with the classes `eck` and `search-small` and the size offers.
- `create-cluster-review.png`: the claim YAML has `registration: search-server` with `class` and `overrides`, and the storage row says New search server.
- `create-cluster-progress.png`: the secondary storage row says New search server.
- `environment-storage-and-access-options.png`: New search server is in the allowed options.
- `plugins-options-by-section.png`: the row New search server, Default, and New Elasticsearch cluster is Optional.
- `cluster-page-overview.png`: only the pod hash suffixes (gateway, connectors). The hash `fb32b453d1` already was in the scenario YAML at the branch base 21af1e6a8, so the image was older than the base (last regenerated in #1303). Not caused by this branch.
- `plane-overview.png`: the condition `HubReady` appears. It came with #1306 (27553b129) on main, after the image was last made in #1303. Not caused by this branch.

`release-settings.png` did not change, against the plan's expectation. The shot shows no Elasticsearch-version content that differs (the field value 9.2.4 is the same in the old `spec.elasticsearch` and the new entry).

Findings seen in the new storage screenshot (not fixed, need a decision):
- The class choice cards of `New search server` overflow: the `Controller camunda.io/eck` value runs past the narrow card into the next card.
- The size note under the fields says "An empty storage size, number of instances, or retention takes the value of the environment", but search-server has no retention field.

`make fleet-scenarios`: exit 0, no diff. `make fleet-generate`: exit 0, no diff.

## Gates

All on HEAD 7f90902b6, each under its bounded line, one at a time. Logs in /home/aegir/.claude-tmp/claude-1000/s/822848618240/scratchpad/gate-*.log.

| Gate | Exit | Last line |
| --- | --- | --- |
| make setup-envtest | 0 | bin/k8s/1.37.0-linux-amd64 |
| make fleet-docs-screenshots | 0 | 7 images changed (above) |
| make fleet-scenarios | 0 | no diff |
| make fleet-generate | 0 | no diff |
| make fleet-lint | 0 | Types generated successfully |
| make fleet-test | 0 | 537 files, 9718 tests passed |
| make fleet-build | 0 | (Dynamic) server-rendered on demand |
| make fleet-app-test | 0 | 3 passed (9.6s) |
| make fleet-stories-test | 0 | 19 passed (25.8m) |
| make fleet-scenarios-test | 0 | 70 passed (6.0m) |
| mkdocs build --strict | 0 | Documentation built in 3.33 seconds |
| make docs-sentences | 0 | 0 total |
| make manifests generate | 0 | git status --porcelain config api pkg/images empty |
| go vet -tags=e2e ./test/e2e/ | 0 | (no output) |

Final `git status --porcelain` is empty. The prettier write waited about 2 minutes in the queue for memory (another worktree's `make test` held 10 GiB). No other long wait.

`git diff --stat 21af1e6a8 HEAD -- '*.go'` is empty, so the Go tests did not run.

## Concerns

- `RELEASE_CHANGE_NOTICE` still says "A change reaches every resource that uses this release. Their pods roll." It also shows as the note above the form at all times (release-settings.tsx, not part of the ruling). For a release that only servers use, that note overstates as the review did. Not changed: the ruling covered only the review.
- The fresh-reader pass of `writing-operator-docs` did not run: the brief forbids subagents. The one changed sentence was checked against the Go code above.

# Second fix wave (coordinator ruling on the storage screenshot)

## Commits

- 9e770454f fix(fleet-manager): keep a long class controller inside its card (#1312)
- 6a54c4f1f fix(fleet-manager): name only the shown size fields in the note under them (#1312)
- 9031a2fb1 fix(fleet-manager): show the schema default of a locked parameter without a value (#1312)
- 7c582d685 fix(fleet-manager): say that a release change rolls only the resources that read it (#1312)
- 7d8c856d3 docs(fleet-manager): show the class cards and the engine of a search server in the storage screenshot (#1312)

## Items

1. Class cards (`section-cards.tsx`). The class grid uses the auto-fill pattern of `component-card.tsx` and `topology-view.tsx`: `sm:grid-cols-[repeat(auto-fill,minmax(18rem,1fr))]`. In a narrow option, each class card takes the full width of the option. In a wide option, cards share a row when each card gets 18rem. As a fallback, the card has `min-w-0`, the fact grid is `auto_minmax(0,1fr)`, and the value is `break-words`, so a value that is too long wraps inside the card. A first try with only the wrap broke words in the middle ("camund a.io/eck", "Accept ed"), so I replaced it with the auto-fill grid. Two new stories, `Search server classes in a column` (`camunda.io/eck`) and `Database server classes in a column` (`camunda.io/cloudnative-pg`), render the option at the width of a create flow column. Their play checks that the right edge of each `dd` is not past the right edge of its card. The vitest/jsdom tests cannot measure layout, so the stories test is the only check. It ran only after the fix, so I did not see it fail first.
2. Size note (`server-size-fields.tsx`). With `serverSize.retention` the note keeps "An empty storage size, number of instances, or retention takes the value of the environment." Without it, the note says "An empty storage size or number of instances takes the value of the environment." Tests first in `section-cards.test.tsx`. The test of the case without retention failed before the fix. `docs/fleet-manager/create-a-cluster.md` now says "An empty field takes the value of the environment."
3. Engine. No convention existed: `lockedSummary` showed "Not set" for every locked parameter without a value. `claimEditable` (`src/lib/policy/options.ts`) now gives a locked parameter without a policy value the summary of its schema `default`. The lock line "Set by your admin" stays. Tests first in `options.test.ts`: `shows the schema default of a locked parameter that has no value` (failed before the fix) and `shows the value of a locked parameter over its schema default`. The doc comment of `claimEditable` says it.
4. `RELEASE_CHANGE_NOTICE` is now "A change rolls the pods of each resource that reads a changed field. A version change moves each user that does not set its own version. The Rollout tab moves clusters one by one." The review keeps the effect lines of `saveEffects`. Changed tests: the exact text in `draft.test.ts`, the test name in `release-settings.test.tsx`, and the `toContainText` in `e2e/scenarios/releases.spec.ts`. No guide sentence quoted the notice.

Prettier was run on `options.test.ts` and `section-cards.tsx`. The layout change was folded into 9e770454f with a fixup and autosquash (not pushed).

## Changed images

- `create-cluster-storage-and-access.png`: the class cards take the width of the option and stay one above the other, the Engine shows `elasticsearch`, and the size note names only the storage size and the instances. No other image changed. `release-settings.png` does not show the notice.

## Gates of the second wave

All on HEAD 7d8c856d3, one at a time. Logs in /home/aegir/.claude-tmp/claude-1000/s/822848618240/scratchpad/w2-gate-*.log.

| Gate | Exit | Last line |
| --- | --- | --- |
| make fleet-docs-screenshots | 0 | 1 image changed |
| make fleet-scenarios | 0 | no diff |
| make fleet-lint | 0 | Types generated successfully |
| make fleet-test | 0 | 537 files, 9722 tests passed |
| make fleet-build | 0 | (Dynamic) server-rendered on demand |
| make fleet-stories-test | 0 | 19 passed (25.6m), with the two new play checks |
| make fleet-scenarios-test | 0 | 70 passed (6.0m) |
| mkdocs build --strict | 0 | Documentation built in 3.20 seconds |
| make docs-sentences | 0 | 0 total |

Final `git status --porcelain` is empty. No background shell still runs.
