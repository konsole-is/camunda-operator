# CRD fields: validation and pointer decisions

When adding a new field to a CRD type, stop and ask the following questions before writing any code.

## What are the constraints?

Work out the full constraint set before choosing how to enforce it:

- Is the field required or optional?
- Does it have a minimum or maximum value / length / item count?
- Are there mutually exclusive fields (set A or B, not both)?
- Is one field conditionally required based on another?
- Is the value constrained to an enumerated set?

## Validation hierarchy — use the first option that fits

**1. Kubebuilder markers** — prefer these for single-field constraints. They are declarative, generate CRD schema automatically, and are validated by the API server before a request reaches the controller.

```go
// +kubebuilder:validation:Required
// +kubebuilder:validation:Minimum=1
// +kubebuilder:validation:Maximum=100
Replicas int32 `json:"replicas"`

// +kubebuilder:validation:Optional
// +kubebuilder:validation:MinItems=1
// +kubebuilder:validation:MaxItems=10
Zones []string `json:"zones,omitempty"`

// +kubebuilder:validation:Optional
// +kubebuilder:validation:Enum=Retain;Delete
ReclaimPolicy string `json:"reclaimPolicy,omitempty"`
```

**2. CEL validation (`+kubebuilder:validation:XValidation`)** — use for cross-field constraints that kubebuilder markers cannot express: mutual exclusivity, conditional requirements, relational checks. CEL runs in the API server, so it still requires no webhook.

```go
// Exactly one of StorageClass or VolumeClaimTemplate must be set, not both.
// +kubebuilder:validation:XValidation:rule="has(self.storageClass) != has(self.volumeClaimTemplate)",message="exactly one of storageClass or volumeClaimTemplate must be set"
type StorageSpec struct {
    // +optional
    StorageClass *string `json:"storageClass,omitempty"`
    // +optional
    VolumeClaimTemplate *corev1.PersistentVolumeClaimSpec `json:"volumeClaimTemplate,omitempty"`
}
```

CEL patterns to know:
- `has(self.field)` — field is present (for optional fields)
- `self.field.size() >= 1` — non-empty string or list
- `has(self.a) != has(self.b)` — mutual exclusivity
- `!has(self.a) || self.a == ''` — field absent or empty

**3. Webhook validation** — last resort, for constraints that require external state, complex logic, or error messages CEL cannot produce cleanly. Webhook code is harder to test and adds operational complexity. Exhaust kubebuilder markers and CEL first.

## Pointer vs non-pointer fields

The decision is about **whether the zero value is meaningful** and **whether you need to distinguish "not set" from "set to zero"**.

**`Enabled bool` on an optional feature struct is almost always wrong.** An `Enabled bool \`json:"enabled,omitempty"\`` field drops `false` under `omitempty`, making "explicitly disabled" indistinguishable from "field not set". Unless `false` is the unambiguous and permanent default — i.e., there is no scenario where an operator needs to distinguish "not configured" from "set to off" — use `*bool`.

Use a **pointer (`*T`)** when:
- The field is optional and the zero value of `T` is a valid, meaningful value that must be distinguishable from "not configured". The clearest case is `*bool`: a bare `bool` cannot represent three states (true / false / not set), and `false` is silently dropped by `omitempty`.
- You need to detect whether the user explicitly provided the field at all (e.g., to apply a default only when absent).

```go
// *bool is required — false and "not set" are different things
// +optional
Enabled *bool `json:"enabled,omitempty"`

// *int32 when 0 is a valid value distinct from "unset"
// +optional
TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty"`
```

Use a **non-pointer (`T`)** when:
- The field is required — a nil check adds nothing and the zero value is never legitimate.
- The zero value is a safe, unambiguous default (e.g., an empty string that the controller treats as "use the default", or a `bool` that only needs to represent on/off with no need to detect "not configured").
- The type is already a reference type (slices, maps, interfaces) — wrapping them in a pointer rarely adds clarity and adds a double-dereference burden.

```go
// Required — no pointer needed
// +kubebuilder:validation:Required
Name string `json:"name"`

// Slice is already a reference type; nil and empty are handled by omitempty
// +optional
Tags []string `json:"tags,omitempty"`
```
