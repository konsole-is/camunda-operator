---
name: how-we-write-go
description: Use when about to write, review, or modify any Go code in this repository — functions, types, controllers, builders, webhooks, or tests.
---

# How We Write Go

## Rules in a file of their own

These rules are part of this skill. Read the file before you do the work in the left column, and before you review a diff that does it.

| Before you ... | Read |
| --- | --- |
| Add, move, or remove logic in `Reconcile`, a sub-reconciler, or a helper that a controller calls. Write a status condition. Return an error or a requeue from a reconcile. | [`references/controllers.md`](references/controllers.md) |
| Add or change a field of a CRD type | [`references/crd-fields.md`](references/crd-fields.md) |
| Create a file or a package, or add, move, or reorder a function or a type | [`references/file-layout.md`](references/file-layout.md) |

## Comments

`feature-dev-workflow:writing-code-comments` is the comment standard for this repository. Load it before you write, edit, or delete a comment, and before you review a diff that changes comments. Follow it. The rules below add to it for Go and for this repository. They do not replace it.

**Each exported identifier has a doc comment, and the comment starts with the identifier name.** The table in [Exported vs internal](#exported-vs-internal-how-much-context-to-give) gives the detail level for each kind of identifier. If the contract has no fact beyond the name, write the shortest comment that starts with the name.

**An interface doc comment states what the implementor promises.** Do not name the types that typically implement it, as in `// Typically this will be a *v1.CamundaCluster`. That text is false the first time a new type implements the interface. If the interface must accept only some types, use a constraint type.

**Unfinished code gets `// TODO(#NNN)` with an issue number.** Do not write `// In production this would...`. Write the real code, or file the issue and reference it.

**When you touch code that has a false or unclear comment, correct it in the same change.** This applies also when your change did not make it false. First decide which one is wrong, the comment or the code, and correct that one.

**A statement about the code lives in more places than the godoc.** When your change makes a statement false, search for it in these places:

- The godoc and the inline comments.
- The CRD field descriptions in `api/v1/`.
- The pages under `docs/` and the design docs under `docs/crds/`.

A CRD field description is text that users read, so the rules of `writing-code-comments` that shorten text do not apply to it. Load `writing-operator-docs` before you edit one.

## Whitespace rhythm

Each logical step gets its own block, separated by a blank line. The only exception: a call and its immediate error handler stay together — the error check is the direct continuation of the call, not a new step.

```go
// Each guard checks a different input — separate concerns, separate blocks
if deploymentName == "" {
    return errors.New("analytics: deployment name must not be empty")
}

if obj == nil {
    return errors.New("analytics: object must not be nil")
}

// Fetching: call and error handler are one unit
deployment, err := fetchDeployment(ctx, deploymentName)
if err != nil {
    return fmt.Errorf("fetching deployment %q: %w", deploymentName, err)
}

// Building labels is a separate step from fetching
labels := map[string]string{
    "app.kubernetes.io/component": ComponentName,
    "app.kubernetes.io/name":      deployment.Name,
}

// Applying is a separate step from building
if err := applyLabels(ctx, labels); err != nil {
    return fmt.Errorf("applying labels: %w", err)
}
```

The anti-pattern to avoid is inserting blank lines *within* a logical unit — e.g., between a call and its error handler, or between two lines that together produce one value.

## Line breaking long calls

Two tools enforce this section. `golines` (through `make fmt`) breaks any line over 120 characters. `hack/callsplit` (through `make fmt` to fix, `make lint` to check) rejects the mixed form: a call whose first argument sits on the paren line while a later argument starts on another line. Write the shapes below and both tools stay quiet.

When a function call does not fit on one line, use judgment. If the function name alone is what makes the line long and the arguments are few or short, breaking after the opening parenthesis and keeping the arguments together is sufficient:

```go
// GOOD — name was the problem, args fit together
someVeryLongReconcilerHelperFunction(
    ctx, deploymentName,
)
```

When arguments are many or individually long, put each on its own line with a trailing comma and close on its own line:

```go
// BAD — crammed onto one line
recorder.Eventf(obj, nil, corev1.EventTypeWarning, EventReasonBackupFailed, EventActionBackup, "backup %q failed", name)

// BAD — inconsistent split (some args together, some not)
recorder.Eventf(obj, nil, corev1.EventTypeWarning,
    EventReasonBackupFailed, EventActionBackup, "backup %q failed", name)

// GOOD — one argument per line
recorder.Eventf(
    obj,
    nil,
    corev1.EventTypeWarning,
    EventReasonBackupFailed,
    EventActionBackup,
    "backup %q failed",
    name,
)
```

The same rule applies to function signatures and struct literals:

```go
// BAD
func ReconcileDeployment(ctx context.Context, deploymentName string, recorder events.EventRecorder, logger logr.Logger) error {

// GOOD
func ReconcileDeployment(
    ctx context.Context,
    deploymentName string,
    recorder events.EventRecorder,
    logger logr.Logger,
) error {

// BAD
return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, Labels: labels}}

// GOOD
return &corev1.ConfigMap{
    ObjectMeta: metav1.ObjectMeta{
        Name:      name,
        Namespace: namespace,
        Labels:    labels,
    },
}
```

## Code bloat

Every line of code is a liability: it has to be read, understood, tested, and maintained. Before writing anything, ask whether it needs to exist at all.

**Use builtins and standard library functions.** Don't reimplement what already exists.

```go
// BAD — manual join
result := ""
for i, s := range items {
    if i > 0 {
        result += ", "
    }
    result += s
}

// GOOD
result := strings.Join(items, ", ")
```

**Grep before you write.** If you are about to write a helper, check whether one already exists in the repo. Writing a second `formatResourceName` two packages away from the first is pure bloat.

**Prefer fewer, simpler constructs.** This applies at every level — conditions, functions, entire code blocks.

Multiple conditions with the same outcome belong in one guard:

```go
// BAD
if a == nil {
    return ErrInvalidInput
}
if b == nil {
    return ErrInvalidInput
}

// GOOD
if a == nil || b == nil {
    return ErrInvalidInput
}
```

A function that wraps a single call and adds nothing is not a function — it is noise:

```go
// BAD — this is just obj.Name with extra steps
func getDeploymentName(obj *appsv1.Deployment) string {
    return obj.Name
}

// GOOD — use obj.Name directly at the call site
```

Code blocks left behind after a refactor often do nothing anymore. When you change code, scan the surrounding context: does any adjacent code now duplicate what you just added, or call something that no longer exists in meaningful form?

```go
// BAD — appendCommonLabels was folded into buildLabels last refactor; this call is now a no-op
labels := buildLabels(name, component)
labels = appendCommonLabels(labels)
applyLabels(obj, labels)

// GOOD
labels := buildLabels(name, component)
applyLabels(obj, labels)
```


## Labels

Every rendered resource gets its labels from `pkg/labels`, never from a literal in a component. `labels.Managed(owner, component)` for objects the operator applies; `labels.Discovery(owner, component)` for pod templates and volume claims that another operator runs from our template, and for selectors; `labels.Merge(user, operator)` when a spec field lets users add labels, so an operator label always wins.

Two kinds of key: a standard `app.kubernetes.io/*` key for a generic fact that nothing selects on (`managed-by`), and a `camunda.io/*` key for anything an extension selects on — the owner (one key per owning kind: `camunda.io/cluster`, `camunda.io/search-server`, `camunda.io/database`) and `camunda.io/component`. Do not use `app.kubernetes.io/component` or `instance` for selection: other tools write those keys with their own values on adjacent objects, and one owner key for every kind would let two owners of different kinds with the same name collide.

## Typed string constants

Event reasons, event actions, condition types, label keys, annotation keys, and any string that crosses a package boundary must be declared as constants, not written inline.

Events go through the client-go `events.EventRecorder` that `mgr.GetEventRecorder(name)` returns. Its `Eventf` takes the object the event is about, a related object or `nil`, the event type, the reason, the action verb, and a format string. For the event type argument, always use the framework constants `corev1.EventTypeNormal` and `corev1.EventTypeWarning` — never the raw strings `"Normal"` or `"Warning"`.

```go
// BAD
recorder.Eventf(obj, nil, "Normal", "SuccessfulReconcile", "Reconcile", "...")

// GOOD
const eventReasonBackupFailed = "BackupFailed"
const eventActionBackup = "Backup"

recorder.Eventf(obj, nil, corev1.EventTypeWarning, eventReasonBackupFailed, eventActionBackup, "backup failed")
```

Prefer a custom `type Reason string` in packages that own many event reasons, so the compiler catches misuse.

## Controller: events vs logs

Before a controller records an event or writes a log line, load `ocf:building-components` and read its section "Signals from your own controller" in `references/observability.md`. That section is the rule for this repository. It says which of a condition, an event, a log, and a metric reports a fact, and that an event marks a transition, never a reconcile. It also lists the events that ocf records itself, and says when to log an error.

## Error wrapping

Always wrap with `%w` to preserve the chain. Include enough context to identify the call site without a stack trace:

```go
// BAD
return err
return fmt.Errorf("failed: %v", err)

// GOOD
return fmt.Errorf("reconciling analytics deployment %q: %w", name, err)
```

The prefix should read as a stack of calls: `"outer: inner: leaf error"`.

## Exported vs internal: how much context to give

| Identity | Exported? | Doc comment? | Detail level |
|----------|-----------|--------------|--------------|
| Package-level const/var | yes | required | name-first; as long as the contract needs |
| Exported type | yes | required | what it represents, not its fields |
| Exported method/func | yes | required | what it does, not how; length matches complexity |
| Interface | yes | required | what the implementor promises (not typical implementors) |
| Internal func/method | no | only if surprising | WHY, not WHAT |
| Internal type/const | no | almost never | |

## Naming

**Use the shortest name that is unambiguous in its scope.** A name should say what a thing is, not repeat where it came from or what type it is. Type information is already in the declaration; suffixing it into the name is noise.

```go
// BAD — suffixes add no information
backupCR        // it's a Backup; CR is obvious from context
deploymentObj   // it's a *appsv1.Deployment; Obj adds nothing
reconcileReq    // it's a ctrl.Request; Req is already obvious

// GOOD
backup
deployment
req
```

**No stuttering.** If the package is `backup`, the primary type does not need `Backup` in its name at the call site — `backup.Resource` reads fine, `backup.BackupResource` repeats itself.

**Acronyms are all-caps.** `HTTPClient`, `userID`, `parseURL` — not `HttpClient`, `userId`, `parseUrl`.

**Short names are appropriate in short scopes.** `i`, `v`, `k`, `err` are idiomatic in loops and brief blocks. Use more descriptive names at package scope or in functions where the variable lives far from its declaration.

**Receiver names** are one or two letters, consistent across all methods of a type, and never `self` or `this`.

```go
// BAD
func (self *Analytics) Validate() error { ... }
func (a *Analytics) ComponentName() string { ... } // inconsistent with above

// GOOD — pick one and use it everywhere on the type
func (a *Analytics) Validate() error { ... }
func (a *Analytics) ComponentName() string { ... }
```

## Context propagation

`context.Context` is always the first parameter of any function that does I/O or calls into the Kubernetes API. It is always named `ctx`. It is never stored in a struct — a stored context outlives the request it belongs to, bypasses cancellation, and makes the function's dependencies invisible.

```go
// BAD — context stored in struct
type Reconciler struct {
    ctx    context.Context
    client client.Client
}

// GOOD — context flows through the call chain as an explicit parameter
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    obj, err := r.fetchObject(ctx, req.NamespacedName)
    if err != nil {
        return ctrl.Result{}, fmt.Errorf("fetching object: %w", err)
    }
    return r.reconcileDeployment(ctx, obj)
}
```

Pass `ctx` to every function that touches the API server, writes a log entry, or calls an external service. Do not create a new `context.Background()` mid-call — that discards the caller's deadline and cancellation signal.

## Interface design

Define interfaces in the package that consumes them, not the package that implements them. Go's implicit satisfaction means implementations do not need to know about the interface; the consumer declares exactly the contract it needs.

Keep interfaces as small as feasible — declare only the methods the consumer actually needs. An interface that requires more than the consumer uses forces implementors to satisfy a broader contract than necessary, and usually signals that the abstraction is wrong.

Accept interfaces, return concrete structs. Callers can always widen a concrete return to an interface; narrowing in the other direction requires a type assertion.

Do not create an interface speculatively. Create one when you have two real implementations or a genuine need to test against a substitute. An interface with one implementation that never changes is indirection for its own sake.

```go
// BAD — defined next to the implementation, large, speculative
// in pkg/apps/analytics/analytics.go:
type AnalyticsInterface interface {
    Reconcile(ctx context.Context) error
    Validate() error
    ComponentName() string
    SetLabels(labels map[string]string)
    GetOwner() Owner
}

// GOOD — defined at the consumer, declares only what the consumer needs
// in internal/controller/cloud/zeebecluster_controller.go:
type componentReconciler interface {
    Reconcile(ctx context.Context) error
}
```

**Do not wrap existing controller-runtime interfaces.** This guideline is about creating new interfaces where none exists. When controller-runtime or client-go already provides an interface that covers what you need — `client.Object`, `client.Client`, `events.EventRecorder` — use it directly. Do not re-declare methods from it into a new interface. Re-declaring `GetName() string` and `GetNamespace() string` manually produces an interface that satisfies your contract but not the framework's, causing type errors when the value is passed to any controller-runtime API (`recorder.Eventf`, `client.Get`, etc.) that takes `client.Object` or `runtime.Object`.

```go
// BAD — re-declares methods already on client.Object; won't satisfy recorder.Eventf
type Owner interface {
    GetName() string
    GetNamespace() string
}

// GOOD — use client.Object directly when the value will be passed to framework APIs
func NewBackupReconciler(owner client.Object, ...) *BackupReconciler
```

## Panic vs error

Never call `panic` in a reconcile loop or any function reachable from it. A panic in a controller goroutine crashes the manager process and takes every other controller down with it. All runtime errors must be returned as `error`.

`panic` (via `Must`-prefixed constructors) is appropriate only for programmer errors caught at init time — configuration that is structurally impossible to get right at runtime:

```go
// OK — panics at startup if the constraint string is malformed; caught immediately
var FeatureX = feats.MustRegister("Feature X", ">= 8.8.0")

// NEVER — panics during a live reconcile
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    cfg := mustLoadConfig() // if this panics, the entire manager dies
    ...
}
```

If you find yourself wanting to panic at runtime because "this should never happen", return an error with enough context to diagnose it instead.

## Common mistakes

| Mistake | Fix |
|---------|-----|
| Inline `const reason = "..."` in a function | Promote to package-level typed constant |
| `logger.Info` for every reconcile step | Trim to the one line that matters; use events for state changes |
| Event recorded on every reconcile | Record it only when something changed, such as when `meta.SetStatusCondition` returns `true` |
| `fmt.Sprintf("%s-%s", a, b)` | `a + "-" + b` |
| Sub-reconciler handles a branch that its caller decides | Move the logic to the layer that decides, or pass the decision down as a parameter |
| Resolver or helper placed above the entry point of the file | Move it below its caller |
| Shared type declared where the author first needed it | Move it to the top of the file with a doc comment |
| New code appended to the bottom of the file | Place it by the file's order, under its caller |
