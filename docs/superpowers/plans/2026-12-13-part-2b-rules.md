# Rules for every task of S1 (part 2b, #1312)

Worktree: /home/aegir/Documents/personal/camunda-operator/.claude/worktrees/neutral-search-server--api (branch `feat/neutral-search-server--api`). Work only there. Use `git -C <worktree>` or run from inside it. Never touch the main checkout, and never commit a file under `docs/superpowers/` or `.superpowers/`.

## Skills to load before the work they cover
- `how-we-write-go` before any Go code.
- `feature-dev-workflow:writing-code-comments` before you write, edit, or delete a comment.
- `feature-dev-workflow:testing-a-feature` before you write or change a test.
- `writing-operator-docs` before you edit a page under `docs/`, `README.md`, or a field description in `api/`. Field descriptions are user docs: they say what the field does for the user.
- `simple-english:simple-english` for commit bodies and messages.
- `ocf:building-components` or `ocf:structuring-operators` when a task touches a controller or component.

## Constraints
- Read the code before you write. Where the brief names a template (`DatabaseServer`, `DatabaseServerClass`, `CloudNativePGSettings`), read it first and follow its shape, markers, and wording.
- Generated files come from the generators, never from a hand edit: `zz_generated.*.go`, `config/crd/bases/*`, `config/rbac/role.yaml`, `docs/crds/api-reference.md`, `fleet-manager/src/generated/**`, the generated scenario YAML under `fleet-manager/e2e/scenarios`.
- Never remove a `+kubebuilder:scaffold:*` marker. Scaffold a kind with `kubebuilder create api`, then apply the three hand fixes of `AGENTS.md`.
- Tests: testify assert/require in unit tests, never t.Fatal. Helpers stay in `_test.go` files. Never change a test only to make it pass.
- Comments: short plain English, no semicolons, none of "may", "would", "could", "should", no narration, no history.
- You do not dispatch subagents.
- Commit subject: `<type>(<area>): <imperative summary> (#1312)`. End the message with a `Co-Authored-By:` line that names the model you run on.

## Heavy commands
W = /home/aegir/Documents/personal/feature-dev-workflow/skills/bounding-heavy-commands/scripts/bounded_run.py

- envtest assets: `python3 W --memory 512M --cpus 8 -- env -u GOROOT make setup-envtest`
- root tests: `python3 W --memory 7424M --cpus 8 -- env -u GOROOT sh -c 'if [ $# -eq 0 ]; then set -- ./...; fi; go test -p "$BOUNDED_RUN_CPUS" "$@"' sh` (rows: 8 cpus 7424M default; 4 cpus 3328M. Check line: `python3 W --check --memory 7424M --memory 3328M`)
- api tests: `python3 W --memory 512M --cpus 8 -- env -u GOROOT sh -c 'if [ $# -eq 0 ]; then set -- ./...; fi; go -C api test -p "$BOUNDED_RUN_CPUS" "$@"' sh`
- conformance tests: `python3 W --memory 1280M --cpus 8 -- env -u GOROOT sh -c 'if [ $# -eq 0 ]; then set -- ./...; fi; go -C conformance test -p "$BOUNDED_RUN_CPUS" "$@"' sh`
- build: `python3 W --memory 2560M --cpus 8 -- env -u GOROOT sh -c 'if [ $# -eq 0 ]; then set -- ./...; fi; GOMAXPROCS="$BOUNDED_RUN_CPUS" GOFLAGS="-p=$BOUNDED_RUN_CPUS" go build "$@"' sh`
- e2e compile: `python3 W --memory 2048M --cpus 8 -- env -u GOROOT sh -c 'GOMAXPROCS="$BOUNDED_RUN_CPUS" GOFLAGS="-p=$BOUNDED_RUN_CPUS" go vet -tags=e2e ./test/e2e/'`
- lint: `python3 W --memory 8192M --cpus 8 -- env -u GOROOT sh -c 'GOMAXPROCS="$BOUNDED_RUN_CPUS" GOFLAGS="-p=$BOUNDED_RUN_CPUS" make lint'`
- generators: `python3 W --memory 1024M --cpus 8 -- env -u GOROOT make manifests generate`
- api docs: `python3 W --memory 1024M --cpus 8 -- env -u GOROOT make api-docs`
- merge fixtures: `python3 W --memory 2048M --cpus 8 -- env -u GOROOT make merge-fixtures`
- claim policy fixtures: `python3 W --memory 2048M --cpus 8 -- env -u GOROOT make claimpolicy-fixtures`
- docs build: `python3 W --memory 256M --cpus 8 -- mkdocs build --strict`
- docs sentences: `python3 W --memory 256M --cpus 8 -- env -u GOROOT make docs-sentences`
- fleet generate: `python3 W --memory 1024M -- env -u GOROOT make fleet-generate`
- fleet scenarios: `python3 W --memory 2048M -- env -u GOROOT make fleet-scenarios`
- fleet lint: `python3 W --memory 3584M -- env -u GOROOT make fleet-lint`
- fleet test: `python3 W --memory 4352M -- env -u GOROOT make fleet-test`
- fleet build: `python3 W --memory 3584M -- env -u GOROOT make fleet-build`
- `kubebuilder create api` is light and runs without the wrapper.

Run the bounded commands as written. You can make three changes: the `--cpus` and the `--memory` of a row that this prompt gives for the command, a narrower argument at the end of the line, such as one test file, and one more `--exclusive <name>` option after a collision on a port or a lock, which you name in your report. When this prompt gives a command more than one row, run its check line before each run. When `cpus-free` is `-`, use the largest row with `starts=yes`. Otherwise, use the largest row with `starts=yes` whose `--cpus` is not more than `cpus-free`, and when no such row fits, use the smallest row with `starts=yes`. When no row has `starts=yes`, use the default row. Do not run the plain form of a bounded command or of a part of it. For a heavy command that is not in this prompt, use the same wrapper with no `--memory` option. If the file of the wrapper does not exist, stop and report that. Set no environment variable whose name starts with `BOUNDED_RUN_`. A command can wait in the queue for minutes before it starts, so run it in the background and do not put a short timeout around it. A long wait means that the machine is full; it is not a fault to repair. Exit code 75 with a `bounded-run: no-memory` line means that the command did not start, and that the same budget gives 75 again: run the largest row of this prompt whose budget is not more than `fits`, or, when no row fits, report the line. Say in your report how long you waited. After a long wait, run the same wrapper with `--check`, and name in your report each command of its `held` and `waiting` lines, with its directory and its age. A `waiting` line is a command that holds its slots and waits for memory, because the programs outside the queue hold most of it: say in your report that the machine is short of memory, not of slots. Before you report back, no background shell you started may still run: wait for each run whose result your report needs, and stop each other one by the task id that its launch returned.

If the disk is full or a command reports "No space left on device", stop, do not commit, and report it. Check `df -h /home` before the first heavy command.

## Report contract
Write the full report to the report file named in your dispatch: what you built, test evidence (command, exit code, last output line), files changed, self-review, concerns. Reply with only: Status (DONE | DONE_WITH_CONCERNS | NEEDS_CONTEXT | BLOCKED), the commits (short SHA and subject), one line of test summary, concerns, the report path.
