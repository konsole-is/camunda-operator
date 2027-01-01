import { describe, expect, it } from "vitest";
import { LAST_APPLIED_ANNOTATION } from "@/lib/labels";
import type { ManagedFieldsEntry } from "@/lib/merge";
import {
  fieldValue,
  foreignFields,
  isPartialSave,
  keepEmpty,
  laidOver,
  MAX_KEEP_PATHS,
  offered,
  partialSaveMessage,
  prunedFields,
  removedFields,
  takenFields,
  withTakeOver,
  withKeptFields,
  withValuesOf,
  withoutFields,
} from "./ownership";
import type {
  Change,
  ForeignField,
  KubeObject,
  ObjectOwnership,
} from "./types";

const uid = "0b5c7a2e-1f0e-4f43-9d0a-6a0c2f1e9b11";
const ref = {
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "Environment",
  name: "staging",
};

const environment = (
  spec: object,
  managedFields: ManagedFieldsEntry[] = [],
  metadata: object = {},
): KubeObject & {
  spec: object;
  metadata: { managedFields: ManagedFieldsEntry[] };
} => ({
  apiVersion: ref.apiVersion,
  kind: ref.kind,
  metadata: { name: ref.name, managedFields, ...metadata },
  spec,
});

const entry = (
  manager: string,
  operation: string,
  fieldsV1: object,
): ManagedFieldsEntry => ({ manager, operation, fieldsV1 });

const displayName = { "f:spec": { "f:displayName": {} } };

describe("partialSaveMessage", () => {
  it("says that the next save records the fields, and isPartialSave accepts it", () => {
    const message = partialSaveMessage(ref, "The Environment changed.");
    expect(message).toBe(
      "The fleet manager saved the Environment staging, but did not record its fields. The next save of the Environment records them. The Environment changed.",
    );
    expect(isPartialSave({ code: "Stale", message, ref })).toBe(true);
    expect(isPartialSave({ code: "Stale", message: "Changed.", ref })).toBe(
      false,
    );
  });
});

describe("foreignFields", () => {
  it("names a field that kubectl set and the apply changes", () => {
    const live = environment({ displayName: "Stage" }, [
      entry("kubectl-client-side-apply", "Update", displayName),
    ]);
    expect(foreignFields(live, environment({ displayName: "Prod" }))).toEqual({
      changed: [
        {
          path: "spec.displayName",
          steps: [{ field: "spec" }, { field: "displayName" }],
          managers: [
            {
              name: "kubectl-client-side-apply",
              operation: "Update",
              kind: "other",
              known: true,
            },
          ],
        },
      ],
      cleared: [],
    });
  });

  it("a field that the apply sends with the same value is not changed", () => {
    const live = environment({ displayName: "Stage" }, [
      entry("kubectl-client-side-apply", "Update", displayName),
    ]);
    expect(foreignFields(live, environment({ displayName: "Stage" }))).toEqual({
      changed: [],
      cleared: [],
    });
  });

  it("a field that the fleet manager shares with kubectl is changed", () => {
    const live = environment({ displayName: "Stage" }, [
      entry("fleet-manager", "Apply", displayName),
      entry("kubectl", "Apply", displayName),
    ]);
    const { changed } = foreignFields(
      live,
      environment({ displayName: "Prod" }),
    );
    expect(changed).toEqual([
      expect.objectContaining({
        path: "spec.displayName",
        managers: [
          { name: "kubectl", operation: "Apply", kind: "other", known: true },
        ],
      }),
    ]);
  });

  it("names a cleared field, a map entry, and a set member once each", () => {
    const live = environment(
      {
        displayName: "Stage",
        sections: { gone: { required: true }, kept: { required: false } },
        presets: { camundaCluster: ["a", "b"] },
      },
      [
        entry("kubectl", "Apply", {
          "f:spec": {
            "f:displayName": {},
            "f:sections": { "f:gone": { ".": {}, "f:required": {} } },
            "f:presets": { "f:camundaCluster": { 'v:"b"': {} } },
          },
        }),
        entry("fleet-manager", "Apply", {
          "f:spec": {
            "f:sections": { "f:kept": { ".": {}, "f:required": {} } },
            "f:presets": { "f:camundaCluster": { 'v:"a"': {} } },
          },
        }),
      ],
    );
    const applied = environment({
      sections: { kept: { required: false } },
      presets: { camundaCluster: ["a"] },
    });
    const kubectl = [
      { name: "kubectl", operation: "Apply", kind: "other", known: true },
    ];
    expect(foreignFields(live, applied)).toEqual({
      changed: [],
      cleared: [
        {
          path: "spec.displayName",
          steps: [{ field: "spec" }, { field: "displayName" }],
          managers: kubectl,
        },
        {
          path: 'spec.presets.camundaCluster[="b"]',
          steps: [
            { field: "spec" },
            { field: "presets" },
            { field: "camundaCluster" },
            { value: "b" },
          ],
          managers: kubectl,
        },
        {
          path: "spec.sections.gone",
          steps: [{ field: "spec" }, { field: "sections" }, { field: "gone" }],
          managers: kubectl,
        },
      ],
    });
  });

  it("names a leaf under a kept keyed item", () => {
    const allowed = (item: object) => ({
      parameters: { "aws-s3": { tier: { allowed: [item] } } },
    });
    const live = environment(allowed({ name: "x", label: "X" }), [
      entry("kubectl", "Apply", {
        "f:spec": {
          "f:parameters": {
            "f:aws-s3": {
              "f:tier": {
                "f:allowed": {
                  'k:{"name":"x"}': { ".": {}, "f:name": {}, "f:label": {} },
                },
              },
            },
          },
        },
      }),
    ]);
    const { cleared } = foreignFields(
      live,
      environment(allowed({ name: "x" })),
    );
    expect(cleared).toEqual([
      {
        path: "spec.parameters.aws-s3.tier.allowed[name=x].label",
        steps: [
          { field: "spec" },
          { field: "parameters" },
          { field: "aws-s3" },
          { field: "tier" },
          { field: "allowed" },
          { item: { name: "x" } },
          { field: "label" },
        ],
        managers: [
          { name: "kubectl", operation: "Apply", kind: "other", known: true },
        ],
      },
    ]);
  });

  it("leaves out a cleared field at or under a kept path", () => {
    const live = environment(
      {
        recovery: { time: "2026-11-01T00:00:00Z" },
        pitr: { enabled: true, lastRecovery: { at: "now" } },
      },
      [
        entry("kubectl", "Apply", {
          "f:spec": {
            "f:recovery": { "f:time": {} },
            "f:pitr": { "f:enabled": {}, "f:lastRecovery": { "f:at": {} } },
          },
        }),
      ],
    );
    expect(
      foreignFields(live, environment({ pitr: { enabled: true } }), [
        "spec.recovery",
        "spec.pitr.lastRecovery",
      ]),
    ).toEqual({ changed: [], cleared: [] });
  });

  it("names the other fields of a cleared field that holds a kept path", () => {
    const live = environment({ pitr: { enabled: true, lastRecovery: {} } }, [
      entry("kubectl", "Apply", {
        "f:spec": {
          "f:pitr": { ".": {}, "f:enabled": {}, "f:lastRecovery": {} },
        },
      }),
    ]);
    const { cleared } = foreignFields(live, environment({}), [
      "spec.pitr.lastRecovery",
    ]);
    expect(cleared.map((f) => f.path)).toEqual(["spec.pitr.enabled"]);
  });

  it("leaves out a changed field at a kept path and one that holds a kept path", () => {
    const live = environment(
      { displayName: "Stage", pitr: { enabled: true, lastRecovery: {} } },
      [
        entry("kubectl", "Apply", {
          "f:spec": { "f:displayName": {}, "f:pitr": {} },
        }),
      ],
    );
    const { changed } = foreignFields(
      live,
      environment({ displayName: "Prod", pitr: { enabled: false } }),
      ["spec.displayName", "spec.pitr.lastRecovery"],
    );
    expect(changed).toEqual([]);
  });

  it("leaves out every field of a kept root", () => {
    const live = environment({ displayName: "Stage" }, [
      entry("kubectl", "Apply", displayName),
    ]);
    expect(foreignFields(live, environment({}), ["spec"])).toEqual({
      changed: [],
      cleared: [],
    });
  });

  it("a kept annotation does not hide a sibling whose key starts with its key", () => {
    const live = environment(
      {},
      [
        entry("kubectl", "Apply", {
          "f:metadata": {
            "f:annotations": { "f:example": {}, "f:example.com/team": {} },
          },
        }),
      ],
      { annotations: { example: "a", "example.com/team": "b" } },
    );
    const { cleared } = foreignFields(live, environment({}), [
      "metadata.annotations.example",
    ]);
    expect(cleared.map((f) => f.path)).toEqual([
      "metadata.annotations.example.com/team",
    ]);
  });

  it("a cleared field that only the fleet manager owns is not named", () => {
    const live = environment({ displayName: "Stage" }, [
      entry("fleet-manager", "Apply", displayName),
    ]);
    expect(foreignFields(live, environment({}))).toEqual({
      changed: [],
      cleared: [],
    });
  });

  it("an Update entry of the fleet manager is not another manager", () => {
    const live = environment({ displayName: "Stage" }, [
      entry("fleet-manager", "Update", displayName),
    ]);
    expect(foreignFields(live, environment({}))).toEqual({
      changed: [],
      cleared: [],
    });
  });

  it("a leaf of another manager owns nothing below it when an entry holds a child of it", () => {
    const live = environment({ auth: { method: "basic" } }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { ".": {}, "f:auth": {} },
      }),
      entry("fleet-manager", "Apply", {
        "f:spec": { "f:auth": { "f:method": {} } },
      }),
    ]);
    expect(
      foreignFields(
        live,
        environment({ auth: { method: "oidc", oidc: { issuerUrl: "x" } } }),
      ),
    ).toEqual({ changed: [], cleared: [] });
  });

  it("a leaf of another manager owns the whole value when no entry holds a child of it", () => {
    const live = environment({ auth: { method: "basic" } }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { ".": {}, "f:auth": {} },
      }),
    ]);
    expect(
      foreignFields(live, environment({ auth: { method: "oidc" } })),
    ).toEqual({
      changed: [
        {
          path: "spec.auth",
          steps: [{ field: "spec" }, { field: "auth" }],
          managers: [kubectl],
        },
      ],
      cleared: [],
    });
  });

  it("an item of a keyed list keeps its owners when another entry holds fields of it", () => {
    const item = 'k:{"name":"x"}';
    const live = environment({ allowed: [{ name: "x", label: "X" }] }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { "f:allowed": { [item]: { ".": {}, "f:label": {} } } },
      }),
      entry("fleet-manager", "Apply", {
        "f:spec": { "f:allowed": { [item]: { ".": {}, "f:name": {} } } },
      }),
    ]);
    expect(
      foreignFields(live, environment({ allowed: [{ name: "x", label: "Y" }] }))
        .changed,
    ).toEqual([
      {
        path: "spec.allowed[name=x].label",
        steps: [
          { field: "spec" },
          { field: "allowed" },
          { item: { name: "x" } },
          { field: "label" },
        ],
        managers: [kubectl],
      },
    ]);
  });

  it("a leaf of an operator controller with no child in any entry is changed as a whole and not offered", () => {
    const live = environment({ selector: { team: "a" } }, [
      entry(`CamundaClusterClaim/cluster/${uid}`, "Apply", {
        "f:spec": { "f:selector": {} },
      }),
    ]);
    const { changed } = foreignFields(
      live,
      environment({ selector: { team: "b" } }),
    );
    expect(changed.map((f) => f.path)).toEqual(["spec.selector"]);
    expect(changed.map(offered)).toEqual([false]);
  });

  it("skips the last applied annotation and status", () => {
    const live = {
      ...environment(
        {},
        [
          entry("kubectl-client-side-apply", "Update", {
            "f:metadata": {
              "f:annotations": {
                ".": {},
                [`f:${LAST_APPLIED_ANNOTATION}`]: {},
              },
            },
            "f:status": { "f:phase": {} },
          }),
          {
            ...entry("camunda-operator/environment", "Update", {
              "f:status": { "f:ready": {} },
            }),
            subresource: "status",
          },
        ],
        { annotations: { [LAST_APPLIED_ANNOTATION]: "{}" } },
      ),
      status: { phase: "Ready", ready: true },
    };
    expect(foreignFields(live, environment({}))).toEqual({
      changed: [],
      cleared: [],
    });
  });

  it("names a label and an annotation that kubectl set", () => {
    const live = environment(
      {},
      [
        entry("kubectl", "Apply", {
          "f:metadata": {
            "f:labels": { "f:team": {} },
            "f:annotations": { "f:note": {} },
          },
        }),
      ],
      { labels: { team: "a" }, annotations: { note: "n" } },
    );
    const applied = environment({}, [], { labels: { team: "b" } });
    const { changed, cleared } = foreignFields(live, applied);
    expect(changed.map((f) => f.path)).toEqual(["metadata.labels.team"]);
    expect(cleared.map((f) => f.path)).toEqual(["metadata.annotations.note"]);
  });

  it("marks an operator owner", () => {
    const live = environment({ displayName: "Stage" }, [
      entry(`CamundaClusterClaim/cluster/${uid}`, "Apply", displayName),
    ]);
    const { changed } = foreignFields(
      live,
      environment({ displayName: "Prod" }),
    );
    expect(changed[0].managers[0].kind).toBe("operator");
    expect(offered(changed[0])).toBe(false);
  });

  it("marks every manager of an object that Argo CD tracks as a GitOps tool", () => {
    const live = environment(
      { displayName: "Stage" },
      [entry("kubectl-client-side-apply", "Update", displayName)],
      { annotations: { "argocd.argoproj.io/tracking-id": "a:b/c" } },
    );
    const { changed } = foreignFields(
      live,
      environment({ displayName: "Prod" }, [], {
        annotations: { "argocd.argoproj.io/tracking-id": "a:b/c" },
      }),
    );
    expect(changed[0].managers[0].kind).toBe("gitops");
    expect(offered(changed[0])).toBe(true);
  });

  it("marks a tool that the fleet manager does not know", () => {
    const live = environment({ displayName: "Stage", color: "red" }, [
      entry("my-script", "Apply", displayName),
      entry("kubectl-edit", "Update", { "f:spec": { "f:color": {} } }),
    ]);
    const { changed } = foreignFields(
      live,
      environment({ displayName: "Prod", color: "blue" }),
    );
    expect(changed.flatMap((f) => f.managers)).toEqual([
      { name: "kubectl-edit", operation: "Update", kind: "other", known: true },
      { name: "my-script", operation: "Apply", kind: "other", known: false },
    ]);
    expect(changed.every(offered)).toBe(true);
  });

  it("leaves out the fields of a subresource entry", () => {
    const live = environment({ displayName: "Stage" }, [
      { ...entry("kubectl", "Update", displayName), subresource: "scale" },
    ]);
    expect(foreignFields(live, environment({ displayName: "Prod" }))).toEqual({
      changed: [],
      cleared: [],
    });
  });
});

describe("withTakeOver", () => {
  const field = (path: string, name: string) => ({
    path,
    steps: [],
    managers: [
      { name, operation: "Apply", kind: "other" as const, known: true },
    ],
  });
  const operatorField = (path: string) => ({
    path,
    steps: [],
    managers: [
      {
        name: `CamundaClusterClaim/cluster/${uid}`,
        operation: "Apply",
        kind: "operator" as const,
        known: true,
      },
    ],
  });
  const change: Change = {
    intent: "Rename",
    apply: [environment({ displayName: "Prod" })],
    preconditions: { "Environment//staging": "7" },
  };

  it("lists offered fields only", () => {
    const ownership: ObjectOwnership[] = [
      {
        ref,
        changed: [field("spec.a", "kubectl"), operatorField("spec.b")],
        cleared: [field("spec.c", "kubectl")],
      },
      {
        ref: { ...ref, name: "other" },
        changed: [field("spec.a", "kubectl")],
        cleared: [],
      },
    ];
    expect(withTakeOver(change, ownership)).toEqual({
      ...change,
      takeOver: { "Environment//staging": ["spec.a"] },
      remove: { "Environment//staging": ["spec.c"] },
    });
  });

  it("lists a path once when two fields have it", () => {
    const live = environment({ parameters: { "a.b": 1, a: { b: 2 } } }, [
      entry("kubectl", "Apply", {
        "f:spec": { "f:parameters": { "f:a.b": {}, "f:a": { "f:b": {} } } },
      }),
    ]);
    const fields = foreignFields(
      live,
      environment({ parameters: { "a.b": 3, a: { b: 4 } } }),
    );
    expect(fields.changed.map((f) => f.path)).toEqual([
      "spec.parameters.a.b",
      "spec.parameters.a.b",
    ]);
    expect(withTakeOver(change, [{ ref, ...fields }]).takeOver).toEqual({
      "Environment//staging": ["spec.parameters.a.b"],
    });
  });

  it("returns the same change when nothing is offered", () => {
    expect(
      withTakeOver(change, [
        { ref, changed: [operatorField("spec.b")], cleared: [] },
      ]),
    ).toBe(change);
    expect(withTakeOver(change, [])).toBe(change);
  });
});

describe("keepEmpty", () => {
  const key = "Environment//staging";
  const kubectl = (fieldsV1: object) =>
    entry("kubectl-client-side-apply", "Update", fieldsV1);
  // live holds displayName and the given empty fields, all of kubectl.
  const liveWith = (
    spec: Record<string, unknown>,
    metadata: Record<string, unknown> = {},
  ) =>
    environment(
      { displayName: "Stage", ...spec },
      [
        kubectl({
          "f:spec": Object.fromEntries(
            ["displayName", ...Object.keys(spec)].map((k) => [`f:${k}`, {}]),
          ),
          ...(metadata.annotations !== undefined && {
            "f:metadata": {
              "f:annotations": Object.fromEntries(
                Object.keys(metadata.annotations as object).map((k) => [
                  `f:${k}`,
                  {},
                ]),
              ),
            },
          }),
        }),
      ],
      { resourceVersion: "7", ...metadata },
    );
  const save = (applied: KubeObject): Change => ({
    intent: "Rename",
    apply: [applied],
    preconditions: { [key]: "7" },
  });
  const clearedAfter = (live: KubeObject, change: Change) =>
    foreignFields(live, change.apply[0], change.keep?.[key]).cleared.map(
      (f) => f.path,
    );

  it.each([
    ["an empty map", { images: {} }],
    ["an empty list", { allowed: [] }],
    ["an empty string", { color: "" }],
    ["a map of only empty values", { creation: { labels: {}, keys: [] } }],
  ])("keeps %s that the page leaves out", (_, empty) => {
    const live = liveWith(empty);
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod", ...empty }),
    );
    expect(clearedAfter(live, change)).toEqual([]);
    expect(change.keep).toEqual({
      [key]: Object.keys(empty).map((k) => `spec.${k}`),
    });
  });

  it("keeps an empty annotation that the page leaves out", () => {
    const live = liveWith({}, { annotations: { description: "" } });
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod" }, [], {
        annotations: { description: "" },
      }),
    );
    expect(clearedAfter(live, change)).toEqual([]);
  });

  it("keeps an empty string that the edit left out", () => {
    const live = liveWith({ color: "" });
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod" }),
    );
    expect(clearedAfter(live, change)).toEqual([]);
  });

  it.each([
    ["itself", "podAntiAffinity", {}],
    ["in a map", "scheduling", { podAntiAffinity: {} }],
    ["with an empty list", "podAntiAffinity", { required: [] }],
  ])(
    "offers to clear an empty podAntiAffinity %s, which turns a default off",
    (_, field, value) => {
      const live = liveWith({ [field]: value });
      const change = save(environment({ displayName: "Prod" }));
      const edited = environment({ displayName: "Prod" });
      expect(keepEmpty(change, live, edited)).toBe(change);
      expect(clearedAfter(live, change)).toEqual([`spec.${field}`]);
    },
  );

  it("keeps an empty map that the edit removed", () => {
    const live = liveWith({ images: {} });
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod" }),
    );
    expect(clearedAfter(live, change)).toEqual([]);
  });

  it("keeps an empty map that the edit holds with undefined values in it", () => {
    const live = liveWith({ management: { clients: {} } });
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({
        displayName: "Prod",
        management: {
          clients: { identity: { clientSecretRef: undefined, audience: "" } },
        },
      }),
    );
    expect(clearedAfter(live, change)).toEqual([]);
  });

  it("does not keep an empty map that the edit holds with a value in it", () => {
    const live = liveWith({ images: {} });
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod", images: { keycloak: "x" } }),
    );
    expect(clearedAfter(live, change)).toEqual(["spec.images"]);
  });

  it("does not keep a value that the edit cleared", () => {
    const live = liveWith({ color: "red" });
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod", color: "" }),
    );
    expect(clearedAfter(live, change)).toEqual(["spec.color"]);
  });

  it("keeps an empty map that the edit holds with an empty value in it", () => {
    const live = liveWith({ images: {} });
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod", images: { keycloak: "" } }),
    );
    expect(clearedAfter(live, change)).toEqual([]);
  });

  it.each([
    ["false", { enabled: false }],
    ["0", { replicas: 0 }],
    ["null", { note: null }],
    [
      "a map with a value that is not empty",
      { creation: { labels: {}, allowed: true } },
    ],
  ])("does not keep %s", (_, value) => {
    const live = liveWith(value);
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod", ...value }),
    );
    expect(change.keep).toBeUndefined();
    expect(clearedAfter(live, change)).toEqual(
      Object.keys(value).map((k) => `spec.${k}`),
    );
  });

  it("does not keep an empty value inside a field that the page leaves out", () => {
    const live = liveWith({ oidc: { issuer: "https://a", audience: "" } });
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({
        displayName: "Prod",
        oidc: { issuer: "", audience: "" },
      }),
    );
    expect(clearedAfter(live, change)).toEqual(["spec.oidc"]);
  });

  it("does not keep an empty value that only the fleet manager applied", () => {
    const live = environment(
      { displayName: "Stage", color: "" },
      [
        kubectl({ "f:spec": { "f:displayName": {} } }),
        entry("fleet-manager", "Apply", { "f:spec": { "f:color": {} } }),
      ],
      { resourceVersion: "7" },
    );
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod", color: "" }),
    );
    expect(change.keep).toBeUndefined();
  });

  it("does not keep an empty value inside a list item", () => {
    const live = environment(
      { extraEnv: [{ name: "TZ", value: "" }] },
      [
        kubectl({
          "f:spec": {
            "f:extraEnv": {
              'k:{"name":"TZ"}': { ".": {}, "f:name": {}, "f:value": {} },
            },
          },
        }),
      ],
      { resourceVersion: "7" },
    );
    const change = keepEmpty(
      save(environment({ extraEnv: [{ name: "TZ" }] })),
      live,
      environment({ extraEnv: [{ name: "TZ", value: "" }] }),
    );
    expect(change.keep).toBeUndefined();
  });

  it("adds to the keep list of the change", () => {
    const live = liveWith({ images: {}, sections: { a: 1 } });
    const change = keepEmpty(
      {
        ...save(environment({ displayName: "Prod" })),
        keep: { [key]: ["spec.sections"] },
      },
      live,
      environment({ displayName: "Prod", images: {}, sections: { a: 1 } }),
    );
    expect(change.keep).toEqual({ [key]: ["spec.sections", "spec.images"] });
  });

  it("does not keep an empty value whose path covers another field that the change sets", () => {
    // The map key "a.b" and the steps a, b give one path string.
    const live = environment(
      { parameters: { "a.b": {}, a: { b: { value: 1 } } } },
      [
        kubectl({
          "f:spec": {
            "f:parameters": {
              "f:a.b": {},
              "f:a": { "f:b": { "f:value": {} } },
            },
          },
        }),
      ],
      { resourceVersion: "7" },
    );
    const change = keepEmpty(
      save(environment({ parameters: { a: { b: { value: 2 } } } })),
      live,
      environment({ parameters: { a: { b: { value: 2 } } } }),
    );
    const { changed, cleared } = foreignFields(
      live,
      change.apply[0],
      change.keep?.[key],
    );
    expect(changed.map((f) => f.path)).toEqual(["spec.parameters.a.b.value"]);
    expect(cleared.map((f) => f.path)).toEqual(["spec.parameters.a.b"]);
  });

  it("keeps at most MAX_KEEP_PATHS paths, and the others stay offered", () => {
    const empty = Object.fromEntries(
      Array.from({ length: MAX_KEEP_PATHS + 1 }, (_, i) => [`e${i}`, ""]),
    );
    const live = liveWith(empty);
    const change = keepEmpty(
      save(environment({ displayName: "Prod" })),
      live,
      environment({ displayName: "Prod", ...empty }),
    );
    expect(change.keep?.[key]).toHaveLength(MAX_KEEP_PATHS);
    expect(clearedAfter(live, change)).toHaveLength(1);
  });

  it("returns the same change without a precondition for live", () => {
    const live = liveWith({ images: {} });
    const change: Change = {
      intent: "Rename",
      apply: [environment({ displayName: "Prod" })],
    };
    expect(
      keepEmpty(change, live, environment({ displayName: "Prod", images: {} })),
    ).toBe(change);
  });

  it("returns the same change when no empty value is cleared", () => {
    const live = liveWith({});
    const change = save(environment({ displayName: "Prod" }));
    expect(keepEmpty(change, live, environment({ displayName: "Prod" }))).toBe(
      change,
    );
  });
});

describe("takenFields", () => {
  it("names a field that lost its foreign owner and still exists", () => {
    const before = environment({ displayName: "Stage", color: "red" }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { "f:displayName": {}, "f:color": {}, "f:gone": {} },
      }),
    ]);
    const after = environment({ displayName: "Prod", color: "red" }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { "f:color": {} },
      }),
      entry("fleet-manager", "Apply", displayName),
    ]);
    expect(takenFields(before, after)).toEqual([
      {
        path: "spec.displayName",
        steps: [{ field: "spec" }, { field: "displayName" }],
        managers: [
          {
            name: "kubectl-client-side-apply",
            operation: "Update",
            kind: "other",
            known: true,
          },
        ],
      },
    ]);
  });

  it("an entry of the same manager with another operation does not keep the field", () => {
    const before = environment({ displayName: "Stage" }, [
      entry("kubectl", "Apply", displayName),
    ]);
    const after = environment({ displayName: "Stage" }, [
      entry("kubectl", "Update", displayName),
    ]);
    expect(takenFields(before, after).map((f) => f.path)).toEqual([
      "spec.displayName",
    ]);
    expect(takenFields(before, before)).toEqual([]);
  });
});

describe("takenFields of the fleet manager", () => {
  it("a field that the Update entry of the fleet manager loses is not taken", () => {
    const before = environment({ a: 1 }, [
      entry("fleet-manager", "Update", { "f:spec": { "f:a": {} } }),
    ]);
    const after = environment({ a: 1 }, [
      entry("fleet-manager", "Apply", { "f:spec": { "f:a": {} } }),
    ]);
    expect(takenFields(before, after)).toEqual([]);
  });
});

describe("takenFields of a subresource entry", () => {
  it("names a field that a subresource entry lost", () => {
    const replicas = { "f:spec": { "f:replicas": {} } };
    const before = environment({ replicas: 3 }, [
      { ...entry("kubectl", "Update", replicas), subresource: "scale" },
    ]);
    const after = environment({ replicas: 5 }, [
      entry("fleet-manager", "Apply", replicas),
    ]);
    expect(takenFields(before, after)).toEqual([
      expect.objectContaining({
        path: "spec.replicas",
        managers: [expect.objectContaining({ name: "kubectl" })],
      }),
    ]);
  });
});

const fleetManager = {
  name: "fleet-manager",
  operation: "Apply",
  kind: "other",
  known: true,
} as const;
const kubectl = {
  name: "kubectl-client-side-apply",
  operation: "Update",
  kind: "other",
  known: true,
} as const;

describe("prunedFields", () => {
  it("names a field that only the fleet manager applied and the change drops", () => {
    const live = environment({ color: "red", displayName: "Stage" }, [
      entry("fleet-manager", "Apply", { "f:spec": { "f:color": {} } }),
      entry("kubectl-client-side-apply", "Update", displayName),
    ]);
    expect(prunedFields(live, environment({ displayName: "Stage" }))).toEqual([
      {
        path: "spec.color",
        steps: [{ field: "spec" }, { field: "color" }],
        managers: [fleetManager],
      },
    ]);
  });

  it("does not name a field that kubectl also owns", () => {
    const live = environment({ color: "red" }, [
      entry("fleet-manager", "Apply", { "f:spec": { "f:color": {} } }),
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { "f:color": {} },
      }),
    ]);
    expect(prunedFields(live, environment({}))).toEqual([]);
    expect(foreignFields(live, environment({})).cleared).toEqual([
      expect.objectContaining({ path: "spec.color" }),
    ]);
  });

  it("names a field that only the Update entry of the fleet manager owns", () => {
    const live = environment({ color: "red" }, [
      entry("fleet-manager", "Update", { "f:spec": { "f:color": {} } }),
    ]);
    expect(prunedFields(live, environment({}))).toEqual([
      {
        path: "spec.color",
        steps: [{ field: "spec" }, { field: "color" }],
        managers: [{ ...fleetManager, operation: "Update" }],
      },
    ]);
  });

  it("names a set member that only the fleet manager owns, by its step", () => {
    const live = environment({ presets: { camundaCluster: ["a", "b"] } }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { "f:presets": { "f:camundaCluster": { 'v:"a"': {} } } },
      }),
      entry("fleet-manager", "Apply", {
        "f:spec": { "f:presets": { "f:camundaCluster": { 'v:"b"': {} } } },
      }),
    ]);
    expect(
      prunedFields(live, environment({ presets: { camundaCluster: ["a"] } })),
    ).toEqual([
      {
        path: 'spec.presets.camundaCluster[="b"]',
        steps: [
          { field: "spec" },
          { field: "presets" },
          { field: "camundaCluster" },
          { value: "b" },
        ],
        managers: [fleetManager],
      },
    ]);
  });

  it("names a field that only the fleet manager owns under a left-out map that kubectl also owns", () => {
    const live = environment(
      { images: { identity: "mirror/identity", keycloak: "mirror/keycloak" } },
      [
        entry("kubectl-client-side-apply", "Update", {
          "f:spec": { "f:images": { ".": {}, "f:identity": {} } },
        }),
        entry("fleet-manager", "Apply", {
          "f:spec": { "f:images": { "f:keycloak": {} } },
        }),
      ],
    );
    expect(prunedFields(live, environment({}))).toEqual([
      {
        path: "spec.images.keycloak",
        steps: [{ field: "spec" }, { field: "images" }, { field: "keycloak" }],
        managers: [fleetManager],
      },
    ]);
  });

  it("does not go into a left-out value that another manager owns whole", () => {
    const live = environment({ selector: { team: "a" } }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { "f:selector": {} },
      }),
    ]);
    expect(prunedFields(live, environment({}))).toEqual([]);
  });

  it("does not name a field at a kept path", () => {
    const live = environment({ color: "", displayName: "Stage" }, [
      entry("fleet-manager", "Apply", {
        "f:spec": { "f:color": {}, "f:displayName": {} },
      }),
    ]);
    expect(prunedFields(live, environment({}), ["spec.color"])).toEqual([
      {
        path: "spec.displayName",
        steps: [{ field: "spec" }, { field: "displayName" }],
        managers: [fleetManager],
      },
    ]);
  });
});

describe("laidOver", () => {
  it("lays a map over the map of live key by key and keeps a key that applied leaves out", () => {
    const live = environment({ a: { x: 1, y: 2 }, b: 1 });
    expect(laidOver(live, environment({ a: { x: 3 } }), []).spec).toEqual({
      a: { x: 3, y: 2 },
      b: 1,
    });
  });

  it("replaces a list and a scalar", () => {
    const live = environment({ l: [1, 2], s: "a" });
    expect(laidOver(live, environment({ l: [2], s: "b" }), []).spec).toEqual({
      l: [2],
      s: "b",
    });
  });

  it("replaces a value that a managedFields entry owns whole", () => {
    const live = environment({ auth: { method: "basic", extra: 1 } }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { "f:auth": {} },
      }),
    ]);
    expect(
      laidOver(live, environment({ auth: { method: "oidc", oidc: {} } }), [])
        .spec,
    ).toEqual({ auth: { method: "oidc", oidc: {} } });
  });

  it("lays a map over key by key when an entry holds a child of the leaf of another manager", () => {
    const live = environment({ auth: { method: "basic", extra: 1 } }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": { "f:auth": {} },
      }),
      entry("fleet-manager", "Apply", {
        "f:spec": { "f:auth": { "f:method": {} } },
      }),
    ]);
    expect(
      laidOver(live, environment({ auth: { method: "oidc" } }), []).spec,
    ).toEqual({ auth: { method: "oidc", extra: 1 } });
  });

  it("lays spec over key by key also when an entry holds spec with no field below it", () => {
    const live = environment({ a: 1, b: 2 }, [
      entry("kubectl-client-side-apply", "Update", { "f:spec": {} }),
    ]);
    expect(laidOver(live, environment({ a: 3 }), []).spec).toEqual({
      a: 3,
      b: 2,
    });
  });

  it("leaves out each removed field, also under a list item", () => {
    const live = environment({
      displayName: "Stage",
      allowed: [
        { name: "x", label: "X" },
        { name: "y", label: "Y" },
      ],
    });
    const removed: ForeignField[] = [
      {
        path: "spec.displayName",
        steps: [{ field: "spec" }, { field: "displayName" }],
        managers: [kubectl],
      },
      {
        path: "spec.allowed[name=x].label",
        steps: [
          { field: "spec" },
          { field: "allowed" },
          { item: { name: "x" } },
          { field: "label" },
        ],
        managers: [kubectl],
      },
    ];
    expect(laidOver(live, environment({ color: "red" }), removed).spec).toEqual(
      {
        color: "red",
        allowed: [{ name: "x" }, { name: "y", label: "Y" }],
      },
    );
  });

  it("lays labels and annotations over and keeps the last applied annotation", () => {
    const live = environment({}, [], {
      labels: { team: "a" },
      annotations: { [LAST_APPLIED_ANNOTATION]: "{}", note: "old" },
    });
    const applied = environment({}, [], {
      labels: { tier: "gold" },
      annotations: { note: "new" },
    });
    const result = laidOver(live, applied, []);
    expect(result.metadata.labels).toEqual({ team: "a", tier: "gold" });
    expect(result.metadata.annotations).toEqual({
      [LAST_APPLIED_ANNOTATION]: "{}",
      note: "new",
    });
  });

  it("keeps a null inside a value of applied", () => {
    const live = environment({ a: { b: 1, c: 2 } });
    expect(laidOver(live, environment({ a: { b: null } }), []).spec).toEqual({
      a: { b: null, c: 2 },
    });
  });

  it("changes neither input and keeps __proto__ as a key", () => {
    const live = environment(
      JSON.parse('{"__proto__":{"a":1},"keep":true}') as object,
    );
    const applied = environment(JSON.parse('{"__proto__":{"b":2}}') as object);
    const liveCopy = structuredClone(live);
    const appliedCopy = structuredClone(applied);
    const result = laidOver(live, applied, []);
    const spec = result.spec as Record<string, unknown>;
    expect(Object.keys(spec)).toEqual(["__proto__", "keep"]);
    expect(Object.getPrototypeOf(spec)).toBe(Object.prototype);
    expect(Object.getOwnPropertyDescriptor(spec, "__proto__")?.value).toEqual({
      a: 1,
      b: 2,
    });
    expect(live).toEqual(liveCopy);
    expect(applied).toEqual(appliedCopy);
  });
});

describe("removedFields", () => {
  it("names the topmost field that kubectl owns and after leaves out, with kubectl", () => {
    const before = environment({ auth: { method: "oidc", oidc: { a: 1 } } }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": {
          "f:auth": { ".": {}, "f:method": {}, "f:oidc": { "f:a": {} } },
        },
      }),
    ]);
    const after = environment({ auth: { method: "basic" } });
    expect(removedFields(before, after)).toEqual([
      {
        path: "spec.auth.oidc",
        steps: [{ field: "spec" }, { field: "auth" }, { field: "oidc" }],
        managers: [kubectl],
      },
    ]);
  });

  it("does not name a field of the fleet manager or of a subresource entry", () => {
    const before = environment({ color: "red", replicas: 3 }, [
      entry("fleet-manager", "Apply", { "f:spec": { "f:color": {} } }),
      entry("fleet-manager", "Update", { "f:spec": { "f:color": {} } }),
      {
        ...entry("kubectl", "Update", { "f:spec": { "f:replicas": {} } }),
        subresource: "scale",
      },
    ]);
    expect(removedFields(before, environment({}))).toEqual([]);
  });

  it("does not name a field that after still holds", () => {
    const before = environment({ displayName: "Stage" }, [
      entry("kubectl-client-side-apply", "Update", displayName),
    ]);
    expect(removedFields(before, environment({ displayName: "Prod" }))).toEqual(
      [],
    );
  });

  it("names a list item that kubectl owns and after leaves out", () => {
    const before = environment({ allowed: [{ name: "x" }, { name: "y" }] }, [
      entry("kubectl-client-side-apply", "Update", {
        "f:spec": {
          "f:allowed": {
            'k:{"name":"x"}': { ".": {}, "f:name": {} },
            'k:{"name":"y"}': { ".": {}, "f:name": {} },
          },
        },
      }),
    ]);
    expect(
      removedFields(before, environment({ allowed: [{ name: "y" }] })),
    ).toEqual([
      {
        path: "spec.allowed[name=x]",
        steps: [
          { field: "spec" },
          { field: "allowed" },
          { item: { name: "x" } },
        ],
        managers: [kubectl],
      },
    ]);
  });
});

describe("withoutFields", () => {
  it("removes a set member and a keyed leaf and leaves the input unchanged", () => {
    const object = {
      spec: {
        presets: { camundaCluster: ["a", "b"] },
        allowed: [
          { name: "x", label: "X", value: 1 },
          { name: "y", label: "Y" },
        ],
      },
    };
    const copy = structuredClone(object);
    const result = withoutFields(object, [
      {
        path: 'spec.presets.camundaCluster[="b"]',
        steps: [
          { field: "spec" },
          { field: "presets" },
          { field: "camundaCluster" },
          { value: "b" },
        ],
        managers: [],
      },
      {
        path: "spec.allowed[name=x].label",
        steps: [
          { field: "spec" },
          { field: "allowed" },
          { item: { name: "x" } },
          { field: "label" },
        ],
        managers: [],
      },
    ]);
    expect(result).toEqual({
      spec: {
        presets: { camundaCluster: ["a"] },
        allowed: [
          { name: "x", value: 1 },
          { name: "y", label: "Y" },
        ],
      },
    });
    expect(object).toEqual(copy);
  });

  it("keeps __proto__ as a key", () => {
    const object = JSON.parse('{"spec":{"__proto__":{"a":1},"gone":true}}') as {
      spec: object;
    };
    const result = withoutFields(object, [
      {
        path: "spec.gone",
        steps: [{ field: "spec" }, { field: "gone" }],
        managers: [],
      },
    ]);
    expect(Object.keys(result.spec)).toEqual(["__proto__"]);
    expect(Object.getPrototypeOf(result.spec)).toBe(Object.prototype);
  });

  it("removes a whole list item and leaves a missing field alone", () => {
    const object = { spec: { allowed: [{ name: "x" }, { name: "y" }] } };
    expect(
      withoutFields(object, [
        {
          path: "spec.allowed[name=x]",
          steps: [
            { field: "spec" },
            { field: "allowed" },
            { item: { name: "x" } },
          ],
          managers: [],
        },
        {
          path: "spec.missing.leaf",
          steps: [{ field: "spec" }, { field: "missing" }, { field: "leaf" }],
          managers: [],
        },
      ]),
    ).toEqual({ spec: { allowed: [{ name: "y" }] } });
  });

  it("removes two items by index from the list as it was", () => {
    const at = (index: number) => ({
      path: `spec.items[${index}]`,
      steps: [{ field: "spec" }, { field: "items" }, { index }],
      managers: [],
    });
    expect(
      withoutFields({ spec: { items: ["a", "b", "c", "d", "e"] } }, [
        at(1),
        at(3),
      ]),
    ).toEqual({ spec: { items: ["a", "c", "e"] } });
  });
});

// fieldAt gives a field with steps, as the review names it.
const fieldAt = (...steps: ForeignField["steps"]): ForeignField => ({
  path: "",
  steps,
  managers: [],
});

describe("fieldValue", () => {
  const object = JSON.parse(
    `{"spec":{"replicas":3,"images":{"zeebe":"8.9"},"zones":["a","b"],
      "allowed":[{"name":"x","label":"X"}],"labels":{"app.kubernetes.io/name":"c"},
      "__proto__":{"own":true}}}`,
  ) as object;

  it("gives a scalar, an object, and a list", () => {
    expect(
      fieldValue(object, fieldAt({ field: "spec" }, { field: "replicas" })),
    ).toBe(3);
    expect(
      fieldValue(object, fieldAt({ field: "spec" }, { field: "images" })),
    ).toEqual({ zeebe: "8.9" });
    expect(
      fieldValue(object, fieldAt({ field: "spec" }, { field: "zones" })),
    ).toEqual(["a", "b"]);
  });

  it("gives a list item and a field under it", () => {
    const allowed = [{ field: "spec" }, { field: "allowed" }] as const;
    expect(
      fieldValue(object, fieldAt(...allowed, { item: { name: "x" } })),
    ).toEqual({ name: "x", label: "X" });
    expect(
      fieldValue(
        object,
        fieldAt(...allowed, { item: { name: "x" } }, { field: "label" }),
      ),
    ).toBe("X");
    expect(
      fieldValue(
        object,
        fieldAt({ field: "spec" }, { field: "zones" }, { value: "b" }),
      ),
    ).toBe("b");
    expect(
      fieldValue(
        object,
        fieldAt({ field: "spec" }, { field: "zones" }, { index: 0 }),
      ),
    ).toBe("a");
  });

  it("gives undefined for a missing field, a missing parent, and a missing item", () => {
    expect(
      fieldValue(object, fieldAt({ field: "spec" }, { field: "gone" })),
    ).toBeUndefined();
    expect(
      fieldValue(
        object,
        fieldAt({ field: "spec" }, { field: "gone" }, { field: "leaf" }),
      ),
    ).toBeUndefined();
    expect(
      fieldValue(
        object,
        fieldAt({ field: "spec" }, { field: "zones" }, { index: 2 }),
      ),
    ).toBeUndefined();
    expect(
      fieldValue(
        object,
        fieldAt({ field: "spec" }, { field: "replicas" }, { field: "leaf" }),
      ),
    ).toBeUndefined();
  });

  it("reads __proto__ as a key, and never the prototype", () => {
    expect(
      fieldValue(object, fieldAt({ field: "spec" }, { field: "__proto__" })),
    ).toEqual({ own: true });
    expect(
      fieldValue(
        { spec: {} },
        fieldAt({ field: "spec" }, { field: "__proto__" }),
      ),
    ).toBeUndefined();
    expect(
      fieldValue(
        { spec: {} },
        fieldAt({ field: "spec" }, { field: "toString" }),
      ),
    ).toBeUndefined();
  });

  it("reads a map key with dots as one key", () => {
    expect(
      fieldValue(
        object,
        fieldAt(
          { field: "spec" },
          { field: "labels" },
          { field: "app.kubernetes.io/name" },
        ),
      ),
    ).toBe("c");
  });
});

describe("withValuesOf", () => {
  const from = JSON.parse(
    `{"spec":{"replicas":3,"images":{"zeebe":"8.9"},"zones":["a","b"],
      "allowed":[{"name":"x","label":"X"}],"labels":{"app.kubernetes.io/name":"c"},
      "__proto__":{"own":true}}}`,
  ) as object;

  it("sets a scalar, an object, and a list from from, and changes neither input", () => {
    const object = { spec: { replicas: 1 } };
    const fromCopy = structuredClone(from);
    const result = withValuesOf(
      object,
      [
        fieldAt({ field: "spec" }, { field: "replicas" }),
        fieldAt({ field: "spec" }, { field: "images" }),
        fieldAt({ field: "spec" }, { field: "zones" }),
      ],
      from,
    );
    expect(result).toEqual({
      spec: { replicas: 3, images: { zeebe: "8.9" }, zones: ["a", "b"] },
    });
    expect(object).toEqual({ spec: { replicas: 1 } });
    (result.spec as unknown as { zones: string[] }).zones.push("c");
    expect(from).toEqual(fromCopy);
  });

  it("does not set a field whose last step is a list item", () => {
    const object = { spec: { allowed: [] as unknown[], zones: ["a"] } };
    expect(
      withValuesOf(
        object,
        [
          fieldAt(
            { field: "spec" },
            { field: "allowed" },
            { item: { name: "x" } },
          ),
          fieldAt({ field: "spec" }, { field: "zones" }, { value: "b" }),
          fieldAt({ field: "spec" }, { field: "zones" }, { index: 1 }),
        ],
        from,
      ),
    ).toEqual(object);
  });

  it("sets a field under a list item that object holds", () => {
    const object = { spec: { allowed: [{ name: "x" }] } };
    expect(
      withValuesOf(
        object,
        [
          fieldAt(
            { field: "spec" },
            { field: "allowed" },
            { item: { name: "x" } },
            { field: "label" },
          ),
        ],
        from,
      ),
    ).toEqual({ spec: { allowed: [{ name: "x", label: "X" }] } });
  });

  it("does not set a field whose parent object does not hold, or that from does not hold", () => {
    const object = { spec: {} };
    expect(
      withValuesOf(
        object,
        [
          fieldAt({ field: "spec" }, { field: "images" }, { field: "zeebe" }),
          fieldAt({ field: "spec" }, { field: "gone" }),
        ],
        from,
      ),
    ).toEqual({ spec: {} });
  });

  it("sets __proto__ as a key and leaves the prototype alone", () => {
    const result = withValuesOf(
      { spec: {} },
      [fieldAt({ field: "spec" }, { field: "__proto__" })],
      from,
    ) as { spec: object };
    expect(Object.keys(result.spec)).toEqual(["__proto__"]);
    expect(Object.getPrototypeOf(result.spec)).toBe(Object.prototype);
    expect(
      Object.getOwnPropertyDescriptor(result.spec, "__proto__")?.value,
    ).toEqual({ own: true });
  });

  it("sets a map key with dots as one key", () => {
    expect(
      withValuesOf(
        { spec: { labels: {} } },
        [
          fieldAt(
            { field: "spec" },
            { field: "labels" },
            { field: "app.kubernetes.io/name" },
          ),
        ],
        from,
      ),
    ).toEqual({ spec: { labels: { "app.kubernetes.io/name": "c" } } });
  });
});

describe("withKeptFields", () => {
  const from = {
    spec: {
      replicas: 3,
      allowed: [{ name: "x" }, { name: "y", label: "Y" }, { name: "z" }],
      zones: ["a", "b"],
    },
  };

  it("adds a keyed item and a set item that object lacks at their index in from, and changes neither input", () => {
    const object = {
      spec: { allowed: [{ name: "x" }, { name: "z" }], zones: ["a"] },
    };
    const fromCopy = structuredClone(from);
    const result = withKeptFields(
      object,
      [
        fieldAt(
          { field: "spec" },
          { field: "allowed" },
          { item: { name: "y" } },
        ),
        fieldAt({ field: "spec" }, { field: "zones" }, { value: "b" }),
      ],
      from,
    );
    expect(result).toEqual({
      spec: {
        allowed: [{ name: "x" }, { name: "y", label: "Y" }, { name: "z" }],
        zones: ["a", "b"],
      },
    });
    expect(object).toEqual({
      spec: { allowed: [{ name: "x" }, { name: "z" }], zones: ["a"] },
    });
    expect(from).toEqual(fromCopy);
  });

  it("keeps the order of from for several items that object lacks, whatever the order of fields", () => {
    const listed = {
      spec: { allowed: [{ name: "c" }, { name: "b" }, { name: "a" }] },
    };
    const item = (name: string) =>
      fieldAt({ field: "spec" }, { field: "allowed" }, { item: { name } });
    expect(
      withKeptFields(
        { spec: { allowed: [] as unknown[] } },
        [item("a"), item("b"), item("c")],
        listed,
      ),
    ).toEqual(listed);
  });

  it("adds an item at the end when object holds fewer items than its index in from", () => {
    expect(
      withKeptFields(
        { spec: { allowed: [] as unknown[] } },
        [
          fieldAt(
            { field: "spec" },
            { field: "allowed" },
            { item: { name: "z" } },
          ),
        ],
        from,
      ),
    ).toEqual({ spec: { allowed: [{ name: "z" }] } });
  });

  it("sets a map key and a field under an item as withValuesOf does", () => {
    expect(
      withKeptFields(
        { spec: { allowed: [{ name: "y" }] } },
        [
          fieldAt({ field: "spec" }, { field: "replicas" }),
          fieldAt(
            { field: "spec" },
            { field: "allowed" },
            { item: { name: "y" } },
            { field: "label" },
          ),
        ],
        from,
      ),
    ).toEqual({ spec: { replicas: 3, allowed: [{ name: "y", label: "Y" }] } });
  });

  it("keeps an item that object holds, and skips an index, an item that from does not hold, and a list that object does not hold", () => {
    const object = {
      spec: { allowed: [{ name: "y", label: "Other" }], zones: ["a"] },
    };
    expect(
      withKeptFields(
        object,
        [
          fieldAt(
            { field: "spec" },
            { field: "allowed" },
            { item: { name: "y" } },
          ),
          fieldAt(
            { field: "spec" },
            { field: "allowed" },
            { item: { name: "q" } },
          ),
          fieldAt({ field: "spec" }, { field: "zones" }, { index: 1 }),
          fieldAt({ field: "spec" }, { field: "gone" }, { value: "a" }),
        ],
        from,
      ),
    ).toEqual(object);
  });
});
