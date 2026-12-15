# camunda-operator - AI Agent Guide

This file holds the Kubebuilder scaffold rules. Read `CLAUDE.md` too. It is the entry point for this
repository: architecture, project rules, and the skills to load before you write code or prose.

## Project Structure

**Single-group layout (default):**
```
cmd/main.go                    Manager entry (flags, manager, webhooks)
internal/reconcilers/*         Setup registers every reconciler; cmd/main.go and hack/fleetscenarios call it
api/go.mod                     The api module; consumers import it without the operator's dependencies
conformance/go.mod             The conformance module; plugin repositories import it without the operator's dependencies
api/<version>/*_types.go       CRD schemas (+kubebuilder markers)
api/<version>/zz_generated.*   Auto-generated (DO NOT EDIT)
internal/controller/*          Reconciliation logic
internal/webhook/*             Validation/defaulting (if present)
config/crd/bases/*             Generated CRDs (DO NOT EDIT)
config/rbac/role.yaml          Generated RBAC (DO NOT EDIT)
config/samples/*               Example CRs (edit these)
Makefile                       Build/test/deploy commands
PROJECT                        Kubebuilder metadata Auto-generated (DO NOT EDIT)
```

**Multi-group layout** (for projects with multiple API groups):
```
api/<group>/<version>/*_types.go       CRD schemas by group
internal/controller/<group>/*          Controllers by group
internal/webhook/<group>/<version>/*   Webhooks by group and version (if present)
```

Multi-group layout organizes APIs by group name (e.g., `batch`, `apps`). Check the `PROJECT` file for `multigroup: true`.

**To convert to multi-group layout:**
1. Run: `kubebuilder edit --multigroup=true`
2. Move APIs: `mkdir -p api/<group> && mv api/<version> api/<group>/`
3. Move controllers: `mkdir -p internal/controller/<group> && mv internal/controller/*.go internal/controller/<group>/`
4. Move webhooks (if present): `mkdir -p internal/webhook/<group> && mv internal/webhook/<version> internal/webhook/<group>/`
5. Update import paths in all files
6. Fix `path` in `PROJECT` file for each resource
7. Update test suite CRD paths (add one more `..` to relative paths)

**This repository is multigroup.** `PROJECT` has `multigroup: true`. The
core kinds stay at `api/v1`, with the paths that `PROJECT` records. New
groups live at `api/<group>/<version>`, for example `api/plugins/v1alpha1`,
and are scaffolded with
`kubebuilder create api --group <group> --version <version> --kind <Kind> --resource --controller=false`.

Fix four things by hand after each `kubebuilder create api`:

1. The scheme. The `api` module never imports controller-runtime. Each
   group's `groupversion_info.go` sets
   `SchemeBuilder = v1.NewBuilder(SchemeGroupVersion)` with the `Builder` of
   `api/v1/groupversion_info.go`, and `kubebuilder create api` keeps an
   existing file. In the new types file, change `init` to
   `SchemeBuilder.Register(&<Kind>{}, &<Kind>List{})`.
2. The line in `cmd/main.go`. Kubebuilder adds
   `utilruntime.Must(<group><version>.AddToScheme(scheme))` and an import
   at the `+kubebuilder:scaffold:*` markers. Remove both, and add the
   group to `internal/manager.AddToScheme` once. Keep the markers.
3. The install. Kubebuilder adds the CRD base to
   `config/crd/kustomization.yaml`, the roles to
   `config/rbac/kustomization.yaml`, and the sample to
   `config/samples/kustomization.yaml`. Remove those entries. A new CRD joins
   `config/crd/kustomization.yaml`, its roles join
   `config/rbac/kustomization.yaml`, and its sample joins
   `config/samples/kustomization.yaml`, with the first controller that acts
   on the kind. `kubectl apply -k config/samples/` fails on a kind whose CRD
   is not installed. The sample file stays in `config/samples/`, and the
   tests read it directly.
4. The path, for a core kind only. Kubebuilder scaffolds the types file and
   a new `groupversion_info.go` under `api/core/v1`, and writes
   `path: .../api/core/v1` into the new `PROJECT` block. The core kinds live
   at `api/v1`. Move the types file to `api/v1`, delete `api/core/`, and set
   the `path` of the block to `.../api/v1`.

In the multigroup layout, `kubebuilder create webhook --group core`
scaffolds under `api/core/v1`, not `api/v1`. No core webhook is planned.
If one is needed, move the scaffolded files to `api/v1` and fix the path.

## Critical Rules

### Never Edit These (Auto-Generated)
- `config/crd/bases/*.yaml` - from `make manifests`
- `config/rbac/role.yaml` - from `make manifests`
- `config/webhook/manifests.yaml` - from `make manifests`
- `**/zz_generated.*.go` - from `make generate`
- `PROJECT` - from `kubebuilder [OPTIONS]`
- `fleet-manager/src/generated/**` - from `make fleet-generate`
- `fleet-manager/e2e/scenarios/*/*.yaml` except the hand-written `scenario.yaml` and `observe.yaml` - from `make fleet-scenarios`

**Two exceptions.** These are the two cases in which `PROJECT` is edited by hand. Say in the
pull request body that `PROJECT` was hand-edited, and why.

1. The path of a new core kind. Fix 4 above sets the `path` of a new core kind in `PROJECT` by hand.
2. Removing a kind. Kubebuilder v4 scaffolds an API but never removes one. There is no
   `kubebuilder delete api`. To remove a kind, delete its `resource:` block from `PROJECT` by
   hand, together with the types file, the controller, the CRD base, the RBAC role files, the
   sample, and the three `config/{crd,rbac,samples}/kustomization.yaml` entries. Adding a kind
   still goes through `kubebuilder create api`.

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

## CLI Commands Cheat Sheet

### Create API (your own types)
```bash
kubebuilder create api --group <group> --version <version> --kind <Kind>
```

### Deploy Image Plugin (scaffold to deploy/manage ANY container image)

Generate a controller that deploys and manages a container image (nginx, redis, memcached, your app, etc.):

```bash
# Example: deploying memcached
kubebuilder create api --group example.com --version v1alpha1 --kind Memcached \
  --image=memcached:alpine \
  --plugins=deploy-image.go.kubebuilder.io/v1-alpha
```

Scaffolds good-practice code: reconciliation logic, status conditions, finalizers, RBAC. Use as a reference implementation.


### Create Webhooks
```bash
# Validation + defaulting
kubebuilder create webhook --group <group> --version <version> --kind <Kind> \
  --defaulting --programmatic-validation

# Conversion webhook (for multi-version APIs)
kubebuilder create webhook --group <group> --version v1 --kind <Kind> \
  --conversion --spoke v2
```

### Controller for Core Kubernetes Types
```bash
# Watch Pods
kubebuilder create api --group core --version v1 --kind Pod \
  --controller=true --resource=false

# Watch Deployments
kubebuilder create api --group apps --version v1 --kind Deployment \
  --controller=true --resource=false
```

### Controller for External Types (e.g., from other operators)

Watch resources from external APIs (cert-manager, Argo CD, Istio, etc.):

```bash
# Example: watching cert-manager Certificate resources
kubebuilder create api \
  --group cert-manager --version v1 --kind Certificate \
  --controller=true --resource=false \
  --external-api-path=github.com/cert-manager/cert-manager/pkg/apis/certmanager/v1 \
  --external-api-domain=io \
  --external-api-module=github.com/cert-manager/cert-manager
```

**Note:** Use `--external-api-module=<module>@<version>` only if you need a specific version. Otherwise, omit `@<version>` to use what's in go.mod.

### Webhook for External Types

```bash
# Example: validating external resources
kubebuilder create webhook \
  --group cert-manager --version v1 --kind Issuer \
  --defaulting \
  --external-api-path=github.com/cert-manager/cert-manager/pkg/apis/certmanager/v1 \
  --external-api-domain=io \
  --external-api-module=github.com/cert-manager/cert-manager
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

### API Design

**Key markers for** `api/<version>/*_types.go`:

```go
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:printcolumn:name="Status",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// On fields:
// +kubebuilder:validation:Required
// +kubebuilder:validation:Minimum=1
// +kubebuilder:validation:MaxLength=100
// +kubebuilder:validation:Pattern="^[a-z]+$"
// +kubebuilder:default="value"
```

- **Use** `metav1.Condition` for status (not custom string fields)
- **Use predefined types**: `metav1.Time` instead of `string` for dates
- **Follow K8s API conventions**: Standard field names (`spec`, `status`, `metadata`)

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

### Webhooks
- **Create all types together**: `--defaulting --programmatic-validation --conversion`
- **When`--force`is used**: Backup custom logic first, then restore after scaffolding
- **For multi-version APIs**: Use hub-and-spoke pattern (`--conversion --spoke v2`)
  - Hub version: Usually oldest stable version (v1)
  - Spoke versions: Newer versions that convert to/from hub (v2, v3)
  - Example: `--group crew --version v1 --kind Captain --conversion --spoke v2` (v1 is hub, v2 is spoke)

### Learning from Examples

The **deploy-image plugin** scaffolds a complete controller following good practices. Use it as a reference implementation:

```bash
kubebuilder create api --group example --version v1alpha1 --kind MyApp \
  --image=<your-image> --plugins=deploy-image.go.kubebuilder.io/v1-alpha
```

Generated code includes: status conditions (`metav1.Condition`), finalizers, owner references, events, idempotent reconciliation.

## Distribution Options

### Option 1: YAML Bundle (Kustomize)

```bash
# Generate dist/install.yaml from Kustomize manifests
make build-installer IMG=<registry>/<project>:tag
```

**Key points:**
- The `dist/install.yaml` is generated from Kustomize manifests (CRDs, RBAC, Deployment)
- In this repository `dist/**/*` is gitignored (except `dist/chart/Chart.yaml`
  and `dist/chart/README.md`) — `install.yaml` is **not** committed. It is
  attached as a release asset by `.github/workflows/release.yml` instead.
- Users only need `kubectl` to install (no additional tools required)

**Example:** Users install with a single command, using the release asset URL
(see `docs/installation.md`):
```bash
kubectl apply -f https://github.com/<org>/<repo>/releases/download/<tag>/install.yaml
```

### Option 2: Helm Chart

```bash
kubebuilder edit --plugins=helm/v2-alpha                      # Generates dist/chart/ (default)
kubebuilder edit --plugins=helm/v2-alpha --output-dir=charts  # Generates charts/chart/
```

**For development:**
```bash
make helm-deploy IMG=<registry>/<project>:<tag>          # Deploy manager via Helm
make helm-deploy IMG=$IMG HELM_EXTRA_ARGS="--set ..."    # Deploy with custom values
make helm-status                                         # Show release status
make helm-uninstall                                      # Remove release
make helm-history                                        # View release history
make helm-rollback                                       # Rollback to previous version
```

**For end users/production:**
```bash
helm install my-release ./<output-dir>/chart/ --namespace <ns> --create-namespace
```

**Important:** `dist/chart/values.yaml` and `dist/chart/templates/` are
regenerated by `kubebuilder edit --plugins=helm/v2-alpha --force` and must never
be hand-edited. Shipped defaults come from `config/`. `make helm-generate` runs
four post-processing steps after the plugin. `hack/helmcrds` removes the field
descriptions from the CRD templates, so that the Helm release Secret stays
under its 1 MiB limit. `make helm-verify` measures that Secret.
`config/crd/bases` and `dist/install.yaml` keep the descriptions.
`hack/helmcli` turns the manager's
`CAMUNDA_OPERATOR_CLI_IMAGE` environment variable into the
`manager.cliImage.{repository,tag}` values. `hack/helmfleet` copies the fleet
manager templates from `fleet-manager/deploy/chart/` into
`dist/chart/templates/fleet-manager/` and adds the `fleetManager` values, with
the image of `FLEET_IMG`. Change the fleet manager templates there, never in
`dist/`. `hack/helmschema` then writes `dist/chart/values.schema.json` from the
generated `values.yaml` and templates. All four are part of generation, not
hand edits. `dist/chart/Chart.yaml` and
`dist/chart/README.md` are preserved by `--force` and *are* hand-maintained —
these two are the only `dist/` files checked into this repository
(`.gitignore` excludes the rest of `dist/**/*`).

**Three Go modules:** the root module, `api/`, and `conformance/`. A `./...`
pattern never crosses a module boundary, so the Makefile runs each Go tool once
per module. `tidy`, `fmt`, `vet`, `lint`, `lint-fix`, and `vulncheck` loop over
the `MODULES` variable, and `test` has one line for each module. The root
`go.mod` requires the api module and replaces it with `./api`. It also requires
the conformance module and replaces it with `./conformance`. `conformance/go.mod`
requires the api module and replaces it with `../api`. So local builds always use
the on-disk copy.

**Releasing:** follow [`RELEASING.md`](RELEASING.md). Run the **Prepare release**
workflow first. It pins the api and conformance modules in the root `go.mod`
and the api module in `conformance/go.mod`, and the release workflow fails if
a pin does not match the tag.

### Publish Container Images

```bash
export IMG=<registry>/<project>:<version>
make docker-build docker-push IMG=$IMG
export CLI_IMG=<registry>/<project>-cli:<version>
make docker-build-cli docker-push-cli CLI_IMG=$CLI_IMG
export FLEET_IMG=<registry>/<project>-fleet-manager:<version>
make docker-build-fleet docker-push-fleet FLEET_IMG=$FLEET_IMG
export CONFORMANCE_IMG=<registry>/<project>-plugin-conformance:<version>
make docker-build-conformance docker-push-conformance CONFORMANCE_IMG=$CONFORMANCE_IMG
```

The manager needs `--camunda-operator-cli-image` (env `CAMUNDA_OPERATOR_CLI_IMAGE`)
and refuses to start without it; `make deploy`, `make build-installer`, and
`make helm-deploy` stamp `CLI_IMG` into it the same way `IMG` stamps the manager
image.

## References

### Essential Reading
- **Kubebuilder Book**: https://book.kubebuilder.io (comprehensive guide)
- **controller-runtime FAQ**: https://github.com/kubernetes-sigs/controller-runtime/blob/main/FAQ.md (common patterns and questions)
- **Good Practices**: https://book.kubebuilder.io/reference/good-practices.html (why reconciliation is idempotent, status conditions, etc.)
- **Logging Conventions**: https://github.com/kubernetes/community/blob/master/contributors/devel/sig-instrumentation/logging.md#message-style-guidelines (message style, verbosity levels)

### API Design & Implementation
- **API Conventions**: https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md
- **Operator Pattern**: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
- **Markers Reference**: https://book.kubebuilder.io/reference/markers.html

### Tools & Libraries
- **controller-runtime**: https://github.com/kubernetes-sigs/controller-runtime
- **controller-tools**: https://github.com/kubernetes-sigs/controller-tools
- **Kubebuilder Repo**: https://github.com/kubernetes-sigs/kubebuilder
