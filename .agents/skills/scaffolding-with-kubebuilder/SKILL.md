---
name: scaffolding-with-kubebuilder
description: Use when you add or remove a CRD kind, an API group or version, a controller, or a webhook in this repository, run any kubebuilder command, edit PROJECT, write kubebuilder markers on an API type, change what the Helm chart, install.yaml, or an image holds, or build, publish, or deploy one of them.
---

# Scaffolding with Kubebuilder

`AGENTS.md` holds the rules that apply to every change, such as the files that you never edit. This skill holds the steps for scaffold work.

Before you change what the Helm chart, `install.yaml`, or an image holds, and before you build, publish, or deploy one of them, read [`references/distribution.md`](references/distribution.md).

## The layout of this repository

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

## Edit PROJECT by hand

**Two exceptions.** These are the two cases in which `PROJECT` is edited by hand. Say in the
pull request body that `PROJECT` was hand-edited, and why.

1. The path of a new core kind. Fix 4 above sets the `path` of a new core kind in `PROJECT` by hand.
2. Removing a kind. Kubebuilder v4 scaffolds an API but never removes one. There is no
   `kubebuilder delete api`. To remove a kind, delete its `resource:` block from `PROJECT` by
   hand, together with the types file, the controller, the CRD base, the RBAC role files, the
   sample, and the three `config/{crd,rbac,samples}/kustomization.yaml` entries. Adding a kind
   still goes through `kubebuilder create api`.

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

## Design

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

## The layouts of Kubebuilder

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
