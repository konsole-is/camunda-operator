# Controllers: layers, status, and requeues

## Function roles in a controller

Before you add, move, or remove logic in `Reconcile`, a sub-reconciler, or a helper that a controller calls, load `ocf:structuring-operators` and read its guideline "Give Each Controller Layer One Visible Responsibility". It says which layer owns a write, a requeue, and a branch of a decision, and that each layer is correct on its own inputs. The rules below add to it.

A controller reconciler is a layered system. Each layer has a defined responsibility; mixing them creates invisible coupling and makes bugs hard to trace. The rules are not rigid constraints but a structure to reason about — the key is that every function's role is clear and consistent.

**Layer responsibilities; do not conflate them.** A large controller will have sub-reconcilers, each owning a specific resource or concern — and each of those may write to the API server. That is fine. The convention is not "only one function ever writes" but "each layer has a clear, defined responsibility and does not silently do the work of another layer." A helper that mutates an in-memory object should not also persist it. A sub-reconciler that owns a Deployment writes that Deployment; it does not also patch the parent resource.

A function that does more than its name and signature suggest is impure: it produces side effects the caller cannot see, cannot control, and cannot test in isolation. A function named `applyLabels` that also calls `client.Update` does two things while advertising one.

```go
// BAD — helper persists changes the caller doesn't know about
func (r *Reconciler) applyLabels(ctx context.Context, obj *appsv1.Deployment) error {
    obj.Labels = buildLabels(obj)
    return r.client.Update(ctx, obj) // hidden write — caller has no control over this
}

// GOOD — helper mutates in-memory; the layer that owns the write decides when to persist
func applyLabels(obj *appsv1.Deployment) {
    obj.Labels = buildLabels(obj)
}

// In the owning layer:
applyLabels(deployment)
// ... other mutations ...
if err := r.client.Update(ctx, deployment); err != nil {
    return ctrl.Result{}, fmt.Errorf("updating deployment: %w", err)
}
```

**Signal mutation in the name or doc comment.** A function that modifies a passed object must make that obvious — either through a verb like `set`, `apply`, `mutate`, or an explicit doc comment. A reader should not have to trace into the body to discover that the object was changed.

```go
// clear from the name
func setOwnerReference(obj metav1.Object, owner metav1.Object) { ... }
func applyNetworkPolicy(deployment *appsv1.Deployment, policy NetworkPolicy) { ... }

// or clear from the doc comment when the name alone isn't enough
// configureProbes sets liveness and readiness probes on the container spec
// according to the component's health check settings.
func configureProbes(container *corev1.Container, cfg HealthConfig) { ... }
```

**Only the top level returns `ctrl.Result`.** Helpers and sub-functions return `error` or domain types. The reconciler is the single point that decides whether to requeue, after how long, and with what context. Spreading `ctrl.Result` returns across multiple layers produces conflicting requeue decisions and makes the control flow impossible to follow.

```go
// BAD — helper makes requeue decisions
func (r *Reconciler) ensureDeployment(ctx context.Context, obj *myv1.MyResource) (ctrl.Result, error) {
    if notReady {
        return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
    }
    return ctrl.Result{}, nil
}

// GOOD — helper returns an error or a sentinel; reconciler decides what to do
var ErrNotReady = errors.New("deployment not ready")

func ensureDeployment(ctx context.Context, obj *myv1.MyResource) error {
    if notReady {
        return ErrNotReady
    }
    return nil
}

// In the reconciler:
if err := ensureDeployment(ctx, resource); errors.Is(err, ErrNotReady) {
    return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
} else if err != nil {
    return ctrl.Result{}, err
}
```

**Each layer is correct on its own inputs.** A function must not depend on a check or a branch in its caller. It also must not depend on a side effect of a lower layer that the name and the signature of that layer do not show. When logic belongs to one branch of a decision, put it in the layer that makes the decision. As an alternative, give the decision to the lower layer as an explicit input, such as a parameter or a resolved field.

Two shapes break this rule:

- **A hidden dependency.** The lower layer is correct only because its caller filtered the input. A change to the guard in the upper layer breaks it, and no signature and no test shows the link. The example below shows this shape.
- **A duplicated decision.** The lower layer works out the decision of its caller again from the same fields. It is correct on its own, but the decision now has two copies. When one copy changes, the two layers disagree.

```go
// BAD — reconcileBrokers is correct only because Reconcile returns early on a
// suspended object. Call it from another path, or move the suspension check
// below it, and it starts the brokers of a suspended object
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    // ...
    if obj.Spec.Suspended {
        // stopBrokers applies the broker StatefulSet with zero replicas
        return ctrl.Result{}, r.stopBrokers(ctx, obj)
    }
    return ctrl.Result{}, r.reconcileBrokers(ctx, obj)
}

func (r *Reconciler) reconcileBrokers(ctx context.Context, obj *myv1.MyResource) error {
    sts := buildBrokerStatefulSet(obj)
    // the caller already handled a suspended object, so the spec count is safe
    sts.Spec.Replicas = ptr.To(obj.Spec.Replicas)
    return r.apply(ctx, sts)
}

// GOOD — Reconcile owns the suspension decision and gives its result to the
// layer below, which is correct for each count it gets
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    // ...
    replicas := obj.Spec.Replicas
    if obj.Spec.Suspended {
        replicas = 0
    }
    return ctrl.Result{}, r.reconcileBrokers(ctx, obj, replicas)
}

// reconcileBrokers applies the broker StatefulSet with the given replica count.
func (r *Reconciler) reconcileBrokers(ctx context.Context, obj *myv1.MyResource, replicas int32) error {
    sts := buildBrokerStatefulSet(obj)
    sts.Spec.Replicas = ptr.To(replicas)
    return r.apply(ctx, sts)
}
```

The test: can a different caller use this function and get the correct result? Can a reader follow it without opening its caller? If one answer is no, the logic is in the wrong layer.

**Red flags in your own diff:**

- A comment says what the caller already checked, or when the function runs: "the caller already checked X", "this only runs when suspended".
- A sub-reconciler reads a spec or status field again to find which branch its parent took.
- A lower layer returns early for a case that an upper layer owns.
- An upper layer relies on a side effect of a lower layer that its name and signature do not show.
- You put the logic in a function because the code fit there, not because that layer owns the decision.

## Status conditions

Use `meta.SetStatusCondition` to write conditions — never append or assign directly to the slice. It handles deduplication and sets `LastTransitionTime` only when the status changes.

**`meta.SetStatusCondition` only mutates the in-memory slice.** It does not persist anything on its own. Every controller persists status through `ownerstatus.Flush` (`internal/ownerstatus`), which calls the ocf `component.FlushStatus` once per reconcile, deferred at the top of the reconcile loop. That holds for a controller with no components too: stage the condition, set `observedGeneration`, and flush. There is no second write path — no SSA of the status subresource, no `Status().Update()` at early returns.

```go
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, err error) {
    var obj v1.Database
    if err := r.Get(ctx, req.NamespacedName, &obj); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }

    rec := component.ReconcileContext{
        Client:        r.componentClient,
        Scheme:        r.Scheme,
        EventRecorder: r.EventRecorder,
        APIReader:     r.APIReader,
        Owner:         &obj,
    }
    defer func() {
        result, err = ownerstatus.Flush(ctx, rec, result, err)
    }()

    // Stage conditions freely with meta.SetStatusCondition; the defer writes them.
    ...
}
```

The named returns let the deferred flush set the result and the error, even when the reconcile itself succeeded. `FlushStatus` writes the whole status subresource with the `resourceVersion` of the read at the top of the reconcile. On a 409 it writes nothing and returns the conflict, so it never rolls back a field or a condition that another writer set. `ownerstatus.Flush` turns that conflict into a requeue after a second with no error, because a conflict is expected when other writers share the object: the plugin controllers, and the spec and metadata writes of users. The fleet manager does not write status today. If it ever does, check the single-writer rule of `ownerstatus.Record` again. Any other failure of the write stays an error. A lost write loses everything that the pass staged, so a side effect whose result a later pass cannot rebuild, such as the id of a backup that the cluster generated, records that result at once with `ownerstatus.Record`, right after the call. Read the owner fresh at the top of each reconcile: a copy from the cache or from an earlier pass holds an old `resourceVersion`, so its write can only conflict. A write that must be durable before the reconcile acts on it, such as a finalizer step, calls `component.FlushStatus` directly and treats a conflict as an error.

**Condition vocabulary is API surface and lives in `api/v1`.** Users match it with `kubectl wait`, and the operators above import `api/v1` to gate on it. `api/v1/conditions.go` holds the vocabulary that more than one CRD reports (`ConditionReady`, `ReasonHealthy`, `ReasonInvalidReference`, `ReasonMissingSecret`, `ReasonConnectionFailed`). A reason or condition type that one CRD reports is declared in that CRD's types file, next to its spec. The CRD doc under `docs/crds` is the contract for both. `pkg/conditions` builds the aggregate `Ready`; it declares no vocabulary.

**Do not reimplement the ocf status model.** ocf already classifies every component: alive, operational, completable, suspendable, graceful (`Degraded`, `Down`), and it ranks them with `component.Status.Priority()`. A controller that runs components sets `Ready` in two steps only. A failed pre-check (a dangling reference, a missing Secret, an unreachable server) becomes `conditions.Failed(owner, failure)`. Otherwise `conditions.Aggregate(owner, comps...)` derives `Ready` from the component conditions: `True` only when every one of them is `True`, with the reason of the governing component and a message that names it. Either way the condition goes through `conditions.Stage(owner, cond)`, which also records the observed generation. Never set `status.observedGeneration` or call `meta.SetStatusCondition` for `Ready` by hand; every CRD implements `conditions.Owner` for this. `Suspended` is a `Ready=True` per ocf: the resource is in its desired state. Never map component statuses onto a second vocabulary such as `Progressing`.

```go
// api/v1/searchserver_types.go
// ConditionSnapshotRepositoryReady reports whether the snapshot
// repository of the server is registered in Elasticsearch.
const ConditionSnapshotRepositoryReady = "SnapshotRepositoryReady"
```

Always set `ObservedGeneration` to `obj.Generation` — it lets consumers know whether the condition reflects the current spec revision.

**Keep the condition count low.** Do not add a new condition type for every failure mode or sub-state. Instead, use `Reason` to distinguish states within an existing condition. A `Ready` condition with reasons `Reconciled`, `ProvisionFailed`, and `DependencyNotReady` is cleaner and easier to consume than three separate conditions that all represent aspects of the same concern.

A new condition type is warranted only when a genuinely distinct component or concern needs independent external exposure — for example, a backup subsystem that consumers need to observe separately from overall readiness. When in doubt, use a reason within an existing condition rather than introducing a new one.

**Conditions vs events:** a condition represents the current state of the object (it is idempotent, overwritten each reconcile). An event represents something that happened at a point in time. Use a condition when you want `kubectl get` to show the state; use an event when you want `kubectl describe` to show history.

## Reconcile requeue patterns

The choice between returning an error and returning a requeue result is not just about timing — it is about whether the situation is genuinely unexpected.

**Return an error** when something failed in a way that should be surfaced. Controller-runtime will log the error, increment error metrics, and requeue with exponential backoff. This is the right signal for real failures.

**Return a requeue result with `nil` error** when the situation is expected — a dependency not yet ready, an external resource still provisioning, a condition being waited on. Returning an error here produces noise in logs and false-positive error metrics that obscure real problems.

| Return | When to use |
|--------|-------------|
| `ctrl.Result{}, nil` | Reconcile complete; no further action needed until the next watch event. |
| `ctrl.Result{}, err` | Genuine failure; controller-runtime logs it, increments error metrics, and requeues with exponential backoff. |
| `ctrl.Result{RequeueAfter: d}, nil` | Expected intermediate state — waiting on something. No error logged, no backoff, retries after `d`. Record an event so the user can see why the object is waiting. |
| `ctrl.Result{Requeue: true}, nil` | Immediate retry without error. Prefer `RequeueAfter` with a short duration to avoid spinning. |

Do not return both a non-zero `Result` and a non-nil `error` — the error takes precedence and the `Result` is ignored by controller-runtime.

Do not use `RequeueAfter` as a workaround for missing watch events. If you own the resource being waited on, add a watch instead. `RequeueAfter` is for external systems you cannot watch.
