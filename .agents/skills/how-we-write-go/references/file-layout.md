# Where code goes

## Where to put code

File and package organization follows concern, not type. When a group of related functions grows beyond what fits naturally in one file, give it its own file named after the concern it serves — not after the type it operates on.

**When a concern earns its own file, split it out — and make the split complete.** If enqueue logic, a sub-reconciler, or any other coherent set of functions has grown distinct enough to justify a separate file, move it to that file and pull in any related code that already exists elsewhere in the package and belongs to the same concern. A partial split — some of the concern in the new file, the rest left behind — is worse than no split at all because it scatters the concern across files without making either file coherent.

Name the file after the concern it holds, not after the type it operates on. `backup_reconciler.go` is clearer than `zeebeclusterbackup_reconciler.go`. Enqueue and watch logic, for instance, naturally belongs in its own file rather than cluttering the main controller file, and any predicate or index registration that belongs to the same watch setup should live there too.

```
internal/controller/database/
  controller.go   ← Reconcile(), pre-checks and other I/O, watches, SetupWithManager
  suite_test.go   ← the envtest suite of this package, through test/envtest
```

**Controller packages hold I/O and wiring. Everything that maps a spec to resources belongs in `pkg/`.** A controller package under `internal/controller/<crd>/` contains `Reconcile`, the pre-checks and other calls against the API server or external systems, the watches, the indexes, and `SetupWithManager`. It does not contain builders.

Put the following in `pkg/components/<crd>/`:

- Resolution of the documented defaults (names, namespaces, derived identifiers)
- Naming rules that a user or another operator can observe
- ocf component assembly and resource builders
- Pure rules that the reconcile applies, for example a collision rule or a preset merge

```
pkg/components/database/             ← ResolveBindings, BackupUserName, BindingsComponent, collision rule
pkg/components/eck/                  ← Resolve, the names, the five components
pkg/pgbootstrap/                     ← SQL layer
pkg/credentials/, pkg/conditions/    ← shared primitives
```

The package is pure: spec in, resources out, no API calls. Its golden tests live next to it and run without envtest. The controller imports it with the alias `components`, so `components.ResolveBindings(&database)` reads the same in every controller.

A single consumer is not a reason to keep a builder in the controller. The next operator up the stack must be able to predict the names and shapes this operator publishes, and it cannot import `internal/`. Move a builder to `pkg/` when you write it, not when a second consumer appears.

Most `pkg/` code stays API-free: use it for construction, transformation, and evaluation, and keep `Get`/`Update`/`Create`/`Patch` calls in controller packages. If a `pkg/` package must touch the API, for example a small retrieval helper, keep it narrow and name it for what it does.

**Webhook logic stays in the webhook package.** Defaulting and validation logic belongs in `internal/webhook/`, not in the controller. The controller should not replicate webhook defaults, and the webhook should not perform reconcile-style API calls.

## Order within a file

A file is read top to bottom, once, by someone who has never seen it. Order it so every line is answerable by what came above it. A reader who meets a helper before the code that needs it carries it with no reason to; a reader who meets the caller first already knows what the helper is for by the time it arrives.

**A file has this order:**

1. Shared declarations: the `const`, `type` and `var` that another file reads, each with its doc comment. Declarations only — a function never belongs in this group, however many files call it.
2. The entry point: the exported function the file exists for. It is the first function in the file.
3. Every other function, in the order the entry point reaches them — its own calls first, then theirs. An exported function that other packages call is placed by this rule too. Being exported does not lift a function above the entry point.
4. A helper with one caller sits directly under that caller, never at the end of the file.

A method of a small value type, and the constructor of a type, stay directly under that type: they are part of what the type is, and a reader who meets `Options` wants `withDefaults` in the same view. Rule 3 orders the functions the entry point reaches, not these.

```go
const ComponentName = "optimize"              // 1. shared surface
type TrustStore struct{ ... }                 // 1. read by secrets.go and the controller

func BuildDeployment(...) *appsv1.Deployment  // 2. what the file is for
func ResolveTrustStore(...) *TrustStore       // 3. BuildDeployment calls it; exported, and still not lifted above it
func podSpec(...) corev1.PodSpec              // 3. called by BuildDeployment
func trustStoreVolume(...) corev1.Volume      // 4. podSpec is its only caller
func container(...) corev1.Container          // 3. called by podSpec
func containerEnv(...) []corev1.EnvVar        // 3. called by container
func readinessProbe() *corev1.Probe           // 3. called by container
```

**A type that another file reads is not a local helper.** Declare it at the top with the other shared declarations and give it a doc comment, whatever its visibility — an unexported type is still shared surface for the rest of the package. A type declared at line 300 because that is where the author needed it costs every later reader a search. A type used by one function in one file belongs next to that function.

**Place new code by the file's order, not where you were working and not at the end.** Appending to the bottom is how a file loses its order one change at a time.

**Reordering is part of the change.** If your new function belongs between two existing ones, move it there. Moving a function you already touched is free; a whole-file reshuffle is not, so leave that to its own commit.

When no order makes the file read straight through, the file holds more than one concern. Split it by concern, as above.

**Generated files keep the order their generator writes.** This section does not apply to `zz_generated*` files, or to the `builder.go`, `mutator.go` and `resource.go` files under `pkg/wrappers/`. `ocf scaffold wrapper --force` writes those three from a template, so the next run drops a hand reorder. Every other file in a wrapper package is hand-written and takes the order above.

**Red flags in your own diff:**

- The first function in the file is not the one the file exists for.
- You added a function at the end of the file and its caller is somewhere above it.
- A resolver sits above the code that consumes it because it is exported. A constructor is different: it stays under its type.
