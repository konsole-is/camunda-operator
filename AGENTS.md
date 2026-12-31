# camunda-operator

Core Kubernetes operator for the Camunda platform. It manages the orchestration cluster lifecycle,
storage backends, backup and restore, Optimize, and the management plane.

Module: `github.com/konsole-is/camunda-operator`

This file is the entry point for every coding agent. Codex and Antigravity read it directly. Claude
Code reads it through `CLAUDE.md`. It tells you which skill to load for each kind of work. The skills
hold the detail. Do not work from memory when a skill covers the task.

Antigravity cuts off this file and each `SKILL.md` after 24,000 bytes, with no error. Move detail
into a skill, or into the `references/` folder of a skill, before a file reaches that size.
`hack/agentfiles` tests the limit.

## Skills: load before you act

| Before you ... | Load this skill |
| --- | --- |
| Write, change, or review any Go code | `how-we-write-go` |
| Write, edit, or delete a comment in code, or review a diff that changes comments. In Go, `how-we-write-go` adds rules to it | `feature-dev-workflow:writing-code-comments` |
| Add or remove a CRD kind, a controller, or a webhook, run a `kubebuilder` command, edit `PROJECT`, write a kubebuilder marker, change what the Helm chart, `install.yaml`, or an image holds, or build, publish, or deploy one of them | `scaffolding-with-kubebuilder` |
| Write or edit the user docs: `docs/`, `README.md`, `dist/chart/README.md`, CRD field descriptions | `writing-operator-docs` |
| Write or edit other prose: error and condition messages, commit bodies | `simple-english:simple-english` |
| Write or change Camunda application config (env vars, Spring properties) | `verifying-camunda-app-config` |
| Design or review how a controller or component is structured | `ocf:structuring-operators` |
| Add, move, or remove logic in `Reconcile`, a sub-reconciler, or a helper that a controller calls, including a check, a status write, or a requeue | `ocf:structuring-operators`, guideline "Give Each Controller Layer One Visible Responsibility" |
| Create or change an ocf component: builder, lifecycle, conditions, status, `FlushStatus` | `ocf:building-components` |
| Record an event or write a log line in a controller, or choose between a condition, an event, a log, and a metric | `ocf:building-components`, section "Signals from your own controller" |
| Create or edit resource primitives, mutations, feature gates | `ocf:using-primitives` |
| Wrap a custom resource as an ocf primitive with `pkg/generic` | `ocf:custom-resource-wrappers` |
| Write or change a test and decide what it asserts | `feature-dev-workflow:testing-a-feature` |
| Write or update tests for a component: mutation tests, golden snapshots, version matrix | `ocf:testing-operators` |
| Decide if a change needs an e2e test under `test/e2e`, and what it asserts | `feature-dev-workflow:testing-end-to-end` |
| Run a test suite, the linter, a build, a generator, or envtest (each gate in [Commands](#commands)) | `feature-dev-workflow:bounding-heavy-commands` |
| Scope a rough product idea into an epic | `feature-dev-workflow:product-epic` |
| Start a feature, plan it, or split it into PRs | `feature-dev-workflow:planning-a-feature`, then `feature-dev-workflow:developing-a-feature` |
| Continue feature work from a state file in `docs/superpowers/states/` | `feature-dev-workflow:resuming-a-feature` |
| Dispatch parallel agents into worktrees for the PRs of one feature | `feature-dev-workflow:fanning-out-with-worktrees` and `feature-dev-workflow:maintaining-architectural-coherence` |
| Stop at a checkpoint: between fan-out waves, before an integration PR, before you mark it ready | `feature-dev-workflow:reviewing-feature-progress` |
| Base a PR on the branch of another open PR | `feature-dev-workflow:stacking-dependent-prs` |
| Create, edit, or comment on a GitHub issue | `feature-dev-workflow:writing-github-issues` |
| Open or edit a pull request | `feature-dev-workflow:opening-a-pull-request` |
| Act on review feedback: Copilot, a person, or a local review | `feature-dev-workflow:addressing-review-feedback` |
| Run a review loop on a PR until it is clean | `feature-dev-workflow:copilot-review-loop` |
| Draft or publish a release | `feature-dev-workflow:drafting-a-release`, then the steps in `RELEASING.md` |
| Say that work is complete | `superpowers:verification-before-completion` |

The skills without a prefix are in `.agents/skills/`. Codex and Antigravity read that folder. Claude
Code reads it through the symlink `.claude/skills`. Add a new project skill to `.agents/skills/`.

The skills with a prefix come from plugins, and the prefix is the name of the plugin. Antigravity
lists these skills without the prefix. For example, `ocf:building-components` is
`building-components` there. Some plugin skills are longer than the limit of Antigravity, so open the
`SKILL.md` of a plugin skill there and read it to the end. If your list of skills does not have a skill of the table, its plugin is
not installed. Tell the user, and give them the commands in [Plugins](#plugins).

The operator uses the operator component framework (ocf):
https://github.com/sourcehawk/operator-component-framework. The `ocf:*` skills come from that
repository.

Use the `camunda-docs` MCP server for every question about Camunda behavior. Do not answer from memory.

## Plugins

Claude Code reads the plugins from `.claude/settings.json` and offers to install them. A hook reports
a plugin that is not installed. Superpowers is not in that file. Install it with
`claude plugin install superpowers@claude-plugins-official`.

Codex and Antigravity need these commands one time for each user. The ocf plugin must have the ocf
version of `go.mod`, so that its skills describe the API that this repository compiles against. Run
the commands from the root of this repository:

```bash
OCF=$(go list -m -f '{{.Version}}' github.com/sourcehawk/operator-component-framework)

# Codex. Install Superpowers from /plugins in Codex.
codex plugin marketplace add sourcehawk/operator-component-framework --ref "$OCF"
codex plugin marketplace add sourcehawk/feature-dev-workflow
codex plugin marketplace add AminBlg/SimpleEnglish
codex plugin add ocf@operator-component-framework
codex plugin add feature-dev-workflow@feature-dev-workflow
codex plugin add simple-english@simple-english

# Antigravity
agy plugin install "https://github.com/sourcehawk/operator-component-framework/tree/$OCF/plugin"
agy plugin install https://github.com/sourcehawk/feature-dev-workflow
agy plugin install https://github.com/AminBlg/SimpleEnglish
agy plugin install https://github.com/obra/superpowers
```

When you change the ocf version in `go.mod`, set `ref` in `.claude/settings.json` to the same version
in the same change. After that change, each user installs the ocf plugin again. In Codex, run
`codex plugin marketplace remove operator-component-framework` first, or Codex keeps the old skills.

## Read before you write

Get context from the code and the docs before you propose or make a change. Do not reason from
assumptions.

- `README.md`: architecture overview and quick start
- `docs/architecture.md`: operator design, CRD ownership, extension model
- `docs/crds/`: design docs for each CRD
- `api/v1/`: CRD types and their GoDoc
- `internal/controller/`: reconcilers
- `pkg/`: shared utilities and clients

If a prompt is not clear in scope or intent, ask before you write code.

If a proposed design conflicts with the goals in `docs/architecture.md`, say so. Ask questions and
explain why the design does not fit. The design docs are guidelines. If the code finds a better shape,
change the doc in the same change.

## Rules that are not in a skill

### Resources and status

- Apply every managed resource with server-side apply (SSA).
- Write the status of a CR once per reconcile through the ocf `FlushStatus`. Never write status with SSA.

### Tests

- Write top-level controller tests with Ginkgo and Gomega. They cover the reconciliation and the
  high-level behavior of the operator.
- Write low-level tests next to the file that holds the feature. Cover each edge case and each expected
  result. Prefer pure Go unit tests with testify.
- Do not use `t.Fatal`. Use `assert` and `require`.
- Tests encode intent, not implementation. Never change a test only to make it pass.
- A spec must not write the status of an object that a running controller reconciles unless it
  proves that the controller read the write: wait for a status, event, or condition that only a
  reconcile that read it can produce, and write it again while an older copy is back.

### GoDoc and docs

- Each exported symbol has a GoDoc comment. Update it when you change the behavior, the signature, or
  the meaning.
- Update the docs in the same change as the code. A doc that your change made false is part of
  your change:

| Code area changed | Docs to update |
| --- | --- |
| CRD types, spec fields, status model | `api/v1/` GoDoc and `docs/crds/` |
| Operator setup, deployment, quick start | `README.md` |
| Behavior described in a comment | The comment, wherever it is |

### Commits and pull requests

- Commit subjects and PR titles use `<type>(<area>): <imperative summary>`. The types are `feat`,
  `fix`, `refactor`, `test`, `chore`, and `docs`. The area is the package or subsystem, as in
  `git log`: `camundacluster`, `e2e`, `makefile`, `fleet-manager`.
- Branches use `<type>/<slug>`, with the same type as the PR title.
- `docs/superpowers/` is gitignored. The planning skills write the spec, the plan, and the state
  file there, but they stay local: do not commit them, and skip the teardown commit that deletes
  them. Put a decision that must last into `docs/architecture.md`, `docs/crds/`, or the tracking
  issue.

## Commands

Run every gate below before you open a pull request. Each one catches something the
others do not. Each gate is a heavy command: run it through `feature-dev-workflow:bounding-heavy-commands`.

```bash
make setup-envtest          # writes KUBEBUILDER_ASSETS; every envtest suite fails without it
go test ./...               # the root module only
go -C api test ./...        # ./... never crosses a module boundary
go -C conformance test -timeout 30m ./...  # the conformance module, for the same reason; needs make setup-envtest; runs for about 12 minutes
make lint                   # every module, expect 0 issues
make lint-renovate          # renovate.json5 against the validator of RENOVATE_VERSION; needs npx
make manifests generate     # then `git status --porcelain config api pkg/images` prints nothing
make api-docs               # then `git status --porcelain docs/crds` prints nothing
make merge-fixtures         # then `git status --porcelain test/fixtures` prints nothing
make claimpolicy-fixtures   # then `git status --porcelain test/fixtures/claimpolicy` prints nothing
make test-version-stamp     # a stamped build reports its version, and the image builds pass it on
go vet -tags=e2e ./test/e2e/  # go test ./... never compiles this package
mkdocs build --strict       # catches a broken link or a missing nav entry
make docs-sentences         # a sentence under docs/ that is too long, has a semicolon, or uses would, could, or may
make fleet-lint             # fleet-manager/ only: eslint, prettier --check, tsc --noEmit
make fleet-test             # fleet-manager/ only: vitest; needs make setup-envtest; keeps the log and a JUnit report in fleet-manager/test-reports
make fleet-build            # fleet-manager/ only: next build
make fleet-generate         # then `git status --porcelain fleet-manager/src/generated` prints nothing
make fleet-app-test         # fleet-manager/ only: no test page or test reader in the production build, shared watch check, sign-in with a stub OIDC provider; needs make setup-envtest and openssl
make fleet-stories-test     # fleet-manager/ only: each Storybook story and one Docs page under a sub-path, screenshots into fleet-manager/ui-stories, axe, load, render, play, target size, and request checks
make fleet-scenarios        # then `git status --porcelain fleet-manager/e2e/scenarios` prints nothing; needs make setup-envtest
make fleet-scenarios-test   # fleet-manager/ only: the pages in Playwright on the page scenarios, screenshots into fleet-manager/ui-pages, axe check; needs make setup-envtest
```

Run the `fleet-*` gates when a change touches `fleet-manager/`. Run `make fleet-generate` also
when a change touches a CRD or a condition type of `api/`, or a floor of `pkg/camundaversion`.
They need the Node.js of `fleet-manager/.node-version`, which `.tool-versions` pins too. pnpm
refuses any other version.
`make fleet-test`, `make fleet-app-test`, and `make fleet-scenarios-test` also need Go, because they
run `make setup-envtest`.

Run `make fleet-scenarios` for every change, not only a change under `fleet-manager/`. A change
to any reconciler can change a scenario. It needs Go and envtest, not Node.js.

Run `make fleet-docs-screenshots` before a release, and in a change that adds, renames, or
removes a screenshot of a page under `docs/fleet-manager/`. It replaces
`docs/fleet-manager/images` and needs make setup-envtest. `make fleet-test` fails while the
images, their tests, and the guide pages disagree. CI never compares the pixels.

Two traps that cost time before:

- `make all` builds. It does not lint. Run `make lint` yourself.
- `test/e2e` sits behind the `e2e` build tag, so `go test ./...` never compiles it. A moved
  or renamed symbol breaks CI while every other gate stays green. `go vet -tags=e2e` is the
  cheap check.

## Project Structure

This repository is multigroup. The core kinds are at `api/v1`. Every other group is at
`api/<group>/<version>`, for example `api/plugins/v1alpha1`.

```
cmd/main.go                    Manager entry (flags, manager, webhooks)
internal/reconcilers/*         Setup registers every reconciler; cmd/main.go and hack/fleetscenarios call it
api/go.mod                     The api module; consumers import it without the operator's dependencies
conformance/go.mod             The conformance module; plugin repositories import it without the operator's dependencies
api/v1/*_types.go              CRD schemas of the core kinds (+kubebuilder markers)
api/<group>/<version>/*        CRD schemas of the other groups
api/**/zz_generated.*          Auto-generated (DO NOT EDIT)
internal/controller/*          Reconciliation logic
internal/webhook/*             Validation/defaulting (if present)
config/crd/bases/*             Generated CRDs (DO NOT EDIT)
config/rbac/role.yaml          Generated RBAC (DO NOT EDIT)
config/samples/*               Example CRs (edit these)
Makefile                       Build/test/deploy commands
PROJECT                        Kubebuilder metadata Auto-generated (DO NOT EDIT)
```

## Go modules

**Three Go modules:** the root module, `api/`, and `conformance/`. A `./...`
pattern never crosses a module boundary, so the Makefile runs each Go tool once
per module. `tidy`, `fmt`, `vet`, `lint`, `lint-fix`, and `vulncheck` loop over
the `MODULES` variable, and `test` has one line for each module. The root
`go.mod` requires the api module and replaces it with `./api`. It also requires
the conformance module and replaces it with `./conformance`. `conformance/go.mod`
requires the api module and replaces it with `../api`. So local builds always use
the on-disk copy.

## Critical Rules

### Never Edit These (Auto-Generated)
- `config/crd/bases/*.yaml` - from `make manifests`
- `config/rbac/role.yaml` - from `make manifests`
- `config/webhook/manifests.yaml` - from `make manifests`
- `**/zz_generated.*.go` - from `make generate`
- `PROJECT` - from `kubebuilder [OPTIONS]`. `scaffolding-with-kubebuilder` names the two exceptions
- `dist/chart/values.yaml` and `dist/chart/templates/` - from `make helm-generate`
- `fleet-manager/src/generated/**` - from `make fleet-generate`
- `fleet-manager/e2e/scenarios/*/*.yaml` except the hand-written `scenario.yaml` and `observe.yaml` - from `make fleet-scenarios`

### Never Remove Scaffold Markers
Do NOT delete `// +kubebuilder:scaffold:*` comments. CLI injects code at these markers.

### Keep Project Structure
Do not move files around. The CLI expects files in specific locations.

### Register a Reconciler in internal/reconcilers
`internal/reconcilers.Setup` registers every reconciler. `cmd/main.go` and
`hack/fleetscenarios` call it, so the page scenarios of the fleet manager run
every reconciler that the manager runs. `kubebuilder create api --controller=true`
writes the setup of a new controller at the `+kubebuilder:scaffold:builder`
marker of `cmd/main.go`. Move that block into `Setup` and keep the marker. The
controller name (the argument of `Named`) is the name of the package directory.

### Always Use CLI Commands
Always use `kubebuilder create api` and `kubebuilder create webhook` to scaffold. Do NOT create files manually.

### E2E Tests Require an Isolated Kind Cluster
The e2e tests are designed to validate the solution in an isolated environment (similar to GitHub Actions CI).
Ensure you run them against a dedicated [Kind](https://kind.sigs.k8s.io/) cluster (not your “real” dev/prod cluster).

## After Making Changes

**After editing `*_types.go` or markers:**
```
make manifests  # Regenerate CRDs/RBAC from markers
make generate   # Regenerate DeepCopy methods
```

**After editing `*.go` files:**
```
make lint-fix   # Auto-fix code style
make test       # Run unit tests
```

## Testing & Development

```bash
make test              # Run unit tests (uses envtest: real K8s API + etcd)
make run               # Run locally (uses current kubeconfig context)
```

Tests use **Ginkgo + Gomega** (BDD style). Check `suite_test.go` for setup.

## Deployment Workflow

```bash
# 1. Regenerate manifests
make manifests generate

# 2. Build & deploy
export IMG=<registry>/<project>:tag
make docker-build docker-push IMG=$IMG  # Or: kind load docker-image $IMG --name <cluster>
make deploy IMG=$IMG

# 3. Test
kubectl apply -k config/samples/

# 4. Debug
kubectl logs -n <project>-system deployment/<project>-controller-manager -c manager -f
```

## Controllers

### Controller Design

**RBAC markers in** `internal/controller/*_controller.go`:

```go
// +kubebuilder:rbac:groups=mygroup.example.com,resources=mykinds,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=mygroup.example.com,resources=mykinds/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=mygroup.example.com,resources=mykinds/finalizers,verbs=update
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
```

**Implementation rules:**
- **Idempotent reconciliation**: Safe to run multiple times
- **Re-fetch before updates**: `r.Get(ctx, req.NamespacedName, obj)` before `r.Update` to avoid conflicts
- **Structured logging**: `log := log.FromContext(ctx); log.Info("msg", "key", val)`
- **Owner references**: Enable automatic garbage collection (`SetControllerReference`)
- **Watch secondary resources**: Use `.Owns()` or `.Watches()`, not just `RequeueAfter`
- **Finalizers**: Clean up external resources (buckets, VMs, DNS entries)

### Logging

**Follow Kubernetes logging message style guidelines:**

- Start from a capital letter
- Do not end the message with a period
- Active voice: subject present (`"Deployment could not create Pod"`) or omitted (`"Could not create Pod"`)
- Past tense: `"Could not delete Pod"` not `"Cannot delete Pod"`
- Specify object type: `"Deleted Pod"` not `"Deleted"`
- Balanced key-value pairs

```go
log.Info("Starting reconciliation")
log.Info("Created Deployment", "name", deploy.Name)
log.Error(err, "Failed to create Pod", "name", name)
```

**Reference:** https://github.com/kubernetes/community/blob/master/contributors/devel/sig-instrumentation/logging.md#message-style-guidelines
