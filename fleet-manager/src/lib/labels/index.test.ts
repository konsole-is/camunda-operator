import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import {
  ACCESS_SECTION,
  BACKUP_SCHEDULE_LABEL,
  BUILTIN_CONTROLLER,
  CLAIM_LABEL,
  CLUSTER_LABEL,
  COMPONENT_LABEL,
  ENVIRONMENT_LABEL,
  MANAGEMENT_CLUSTER_ANNOTATION,
  MANAGEMENT_CLUSTER_LABEL,
  MANAGEMENT_CLUSTER_NAMESPACE_LABEL,
  OPTIMIZE_COMPONENTS,
  OPTIMIZE_UID_LABEL,
  PLANE_COMPONENTS,
  PLUGIN_CLUSTER_LABEL,
  REGISTRATION_LABEL,
  REQUEST_LABEL,
  REQUEST_NAMESPACE_LABEL,
  REVISION_ANNOTATION,
  SECTION_LABEL,
  isDNSLabel,
  isDNSSubdomain,
  isLabelKey,
  isLabelValue,
  isManaged,
  type LabelSelector,
  labelSelectorString,
  matchesSelector,
  presetDescription,
  referenceNameError,
} from ".";
import { parseSelector } from "@/lib/k8s/selector";

// goConstant reads the value of a Go string constant from a file of the
// repository. \b keeps ClusterKey from matching ManagementClusterKey.
function goConstant(file: string, name: string): string | undefined {
  const source = readFileSync(
    new URL(`../../../../${file}`, import.meta.url),
    "utf8",
  );
  return new RegExp(`\\b${name}\\s*=\\s*"([^"]*)"`).exec(source)?.[1];
}

describe("isLabelKey", () => {
  it.each(["team", "app.kubernetes.io/name", "a", "a_b.c-d"])(
    "accepts %j",
    (key) => {
      expect(isLabelKey(key)).toBe(true);
    },
  );
  it.each([
    "",
    "-team",
    "team-",
    "a/b/c",
    "UPPER.example.com/x",
    "x".repeat(64),
    "/name",
  ])("refuses %j", (key) => {
    expect(isLabelKey(key)).toBe(false);
  });
});

describe("isLabelValue", () => {
  it.each(["", "payments", "a.b_c-d", "x".repeat(63)])(
    "accepts %j",
    (value) => {
      expect(isLabelValue(value)).toBe(true);
    },
  );
  it.each(["-x", "x-", "a b", "x".repeat(64)])("refuses %j", (value) => {
    expect(isLabelValue(value)).toBe(false);
  });
});

describe("ENVIRONMENT_LABEL", () => {
  // The Go constant is the source. A change on one side alone fails here.
  it("matches LabelEnvironment of api/fleet/v1alpha1", () => {
    const goSource = readFileSync(
      new URL(
        "../../../../api/fleet/v1alpha1/shared_types.go",
        import.meta.url,
      ),
      "utf8",
    );
    expect(ENVIRONMENT_LABEL).toBe(
      /LabelEnvironment\s*=\s*"([^"]*)"/.exec(goSource)?.[1],
    );
  });
});

// The Go constants are the source. A change on one side alone fails here.
it.each([
  [CLAIM_LABEL, "api/fleet/v1alpha1/shared_types.go", "LabelClaim"],
  [
    REVISION_ANNOTATION,
    "api/fleet/v1alpha1/shared_types.go",
    "AnnotationRevision",
  ],
  [SECTION_LABEL, "api/plugins/v1alpha1/shared_types.go", "LabelSection"],
  [ACCESS_SECTION, "internal/pluginstartup/names.go", "SectionAccess"],
  [BUILTIN_CONTROLLER, "internal/pluginstartup/names.go", "ControllerName"],
  [CLUSTER_LABEL, "pkg/labels/labels.go", "ClusterKey"],
  [COMPONENT_LABEL, "pkg/labels/labels.go", "ComponentKey"],
  [BACKUP_SCHEDULE_LABEL, "pkg/labels/labels.go", "BackupScheduleKey"],
  [OPTIMIZE_UID_LABEL, "pkg/labels/labels.go", "OptimizeUIDKey"],
  [
    MANAGEMENT_CLUSTER_ANNOTATION,
    "pkg/labels/labels.go",
    "ManagementClusterKey",
  ],
  [
    REGISTRATION_LABEL,
    "api/plugins/v1alpha1/shared_types.go",
    "LabelRegistration",
  ],
  [REQUEST_LABEL, "api/plugins/v1alpha1/shared_types.go", "LabelRequest"],
  [
    REQUEST_NAMESPACE_LABEL,
    "api/plugins/v1alpha1/shared_types.go",
    "LabelRequestNamespace",
  ],
  [
    PLUGIN_CLUSTER_LABEL,
    "api/plugins/v1alpha1/shared_types.go",
    "LabelCluster",
  ],
  [MANAGEMENT_CLUSTER_LABEL, "pkg/labels/labels.go", "ManagementClusterKey"],
  [
    MANAGEMENT_CLUSTER_NAMESPACE_LABEL,
    "pkg/labels/labels.go",
    "ManagementClusterNamespaceKey",
  ],
])("%s matches %s %s", (value, file, name) => {
  expect(value).toBe(goConstant(file, name));
});

it("OPTIMIZE_COMPONENTS match ComponentWebapp and ComponentImporter of pkg/components/camundaoptimize", () => {
  const names = "pkg/components/camundaoptimize/names.go";
  expect(OPTIMIZE_COMPONENTS).toEqual([
    goConstant(names, "ComponentWebapp"),
    goConstant(names, "ComponentImporter"),
  ]);
});

it("PLANE_COMPONENTS match the component constants of pkg/components/camundamanagementcluster", () => {
  const names = "pkg/components/camundamanagementcluster/names.go";
  expect(PLANE_COMPONENTS).toEqual({
    keycloak: goConstant(names, "ComponentKeycloak"),
    identity: goConstant(names, "ComponentIdentity"),
    console: goConstant(names, "ComponentConsole"),
    hubRestapi: goConstant(names, "ComponentHubRestapi"),
    hubWebsockets: goConstant(names, "ComponentHubWebsockets"),
    webModelerRestapi: goConstant(names, "ComponentWebModelerRestapi"),
    webModelerWebsockets: goConstant(names, "ComponentWebModelerWebsockets"),
  });
});

describe("isManaged", () => {
  it("is true for an object with the claim label", () => {
    expect(
      isManaged({ metadata: { labels: { [CLAIM_LABEL]: "orders" } } }),
    ).toBe(true);
  });

  it.each([
    ["no metadata", {}],
    ["no labels", { metadata: {} }],
    ["other labels", { metadata: { labels: { team: "a" } } }],
    ["an empty claim label", { metadata: { labels: { [CLAIM_LABEL]: "" } } }],
  ])("is false with %s", (_, object) => {
    expect(isManaged(object)).toBe(false);
  });
});

describe("presetDescription", () => {
  const withAnnotations = (annotations?: Record<string, string>) => ({
    metadata: { name: "small", annotations },
  });

  it("gives the text of the kubernetes.io/description annotation", () => {
    expect(
      presetDescription(
        withAnnotations({
          "kubernetes.io/description": "For tests and demos. One broker.",
        }),
      ),
    ).toBe("For tests and demos. One broker.");
  });

  it("trims the text", () => {
    expect(
      presetDescription(
        withAnnotations({ "kubernetes.io/description": "  Production.\n" }),
      ),
    ).toBe("Production.");
  });

  it.each(["", "   ", "\n"])(
    "gives nothing for a blank annotation %j",
    (value) => {
      expect(
        presetDescription(
          withAnnotations({ "kubernetes.io/description": value }),
        ),
      ).toBeUndefined();
    },
  );

  it("gives nothing without the annotation", () => {
    expect(presetDescription({})).toBeUndefined();
    expect(presetDescription(withAnnotations())).toBeUndefined();
    expect(
      presetDescription(withAnnotations({ description: "not the key" })),
    ).toBeUndefined();
  });
});

describe("labelSelectorString", () => {
  it("writes the labels sorted, then each expression", () => {
    expect(
      labelSelectorString({
        matchLabels: { b: "2", a: "1" },
        matchExpressions: [
          { key: "t", operator: "In", values: ["x", "y"] },
          { key: "o", operator: "NotIn", values: ["z"] },
          { key: "e", operator: "Exists" },
          { key: "d", operator: "DoesNotExist" },
        ],
      }),
    ).toBe("a=1,b=2,t in (x,y),o notin (z),e,!d");
  });

  it.each([
    ["no selector", undefined],
    ["an empty selector", {}],
  ])("is empty for %s", (_, selector) => {
    expect(labelSelectorString(selector)).toBe("");
  });

  it.each<[Record<string, string>, boolean]>([
    [{ a: "x" }, true],
    [{ a: "" }, true],
    [{}, false],
  ])(
    "gives a selector that parseSelector reads, for labels %j",
    (labels, want) => {
      const text = labelSelectorString({
        matchExpressions: [{ key: "a", operator: "In", values: [""] }],
      });
      const not = labelSelectorString({
        matchExpressions: [{ key: "a", operator: "NotIn", values: [""] }],
      });
      expect(parseSelector(text)(labels)).toBe(labels.a === "");
      expect(parseSelector(not)(labels)).toBe(labels.a !== "");
      const any = labelSelectorString({
        matchExpressions: [{ key: "a", operator: "In", values: ["", "x"] }],
      });
      expect(parseSelector(any)(labels)).toBe(want);
    },
  );

  it("names an operator that it does not know", () => {
    expect(() =>
      labelSelectorString({
        matchExpressions: [{ key: "a", operator: "Gt", values: ["1"] }],
      }),
    ).toThrow(/Gt/);
  });

  it.each<[string, LabelSelector]>([
    ["a label key", { matchLabels: { "a,b": "x" } }],
    ["a label value", { matchLabels: { app: "web,env!=prod" } }],
    [
      "the key of an expression",
      { matchExpressions: [{ key: "a,b", operator: "Exists" }] },
    ],
    [
      "one value of a set",
      { matchExpressions: [{ key: "a", operator: "In", values: ["x", "y)"] }] },
    ],
    ["In without values", { matchExpressions: [{ key: "a", operator: "In" }] }],
    [
      "NotIn without values",
      { matchExpressions: [{ key: "a", operator: "NotIn", values: [] }] },
    ],
    [
      "Exists with a value",
      { matchExpressions: [{ key: "a", operator: "Exists", values: ["x"] }] },
    ],
    [
      "DoesNotExist with a value",
      {
        matchExpressions: [
          { key: "a", operator: "DoesNotExist", values: [""] },
        ],
      },
    ],
  ])("refuses a selector that Kubernetes refuses: %s", (_, selector) => {
    expect(() => labelSelectorString(selector)).toThrow("is not valid");
  });
});

describe("matchesSelector", () => {
  it.each([
    [undefined, {}, true],
    [{}, { a: "1" }, true],
    [{ matchLabels: { a: "1" } }, { a: "1", b: "2" }, true],
    [{ matchLabels: { a: "1" } }, { a: "2" }, false],
    [
      { matchExpressions: [{ key: "a", operator: "In", values: ["1", "2"] }] },
      { a: "2" },
      true,
    ],
    [
      { matchExpressions: [{ key: "a", operator: "In", values: ["1"] }] },
      {},
      false,
    ],
    [
      { matchExpressions: [{ key: "a", operator: "NotIn", values: ["1"] }] },
      {},
      true,
    ],
    [
      { matchExpressions: [{ key: "a", operator: "NotIn", values: ["1"] }] },
      { a: "1" },
      false,
    ],
    [{ matchExpressions: [{ key: "a", operator: "Exists" }] }, {}, false],
    [{ matchExpressions: [{ key: "a", operator: "Exists" }] }, { a: "" }, true],
    [{ matchExpressions: [{ key: "a", operator: "DoesNotExist" }] }, {}, true],
    [
      { matchExpressions: [{ key: "a", operator: "DoesNotExist" }] },
      { a: "1" },
      false,
    ],
    [
      { matchExpressions: [{ key: "a", operator: "Gt", values: ["1"] }] },
      { a: "2" },
      false,
    ],
  ])("selector %j on labels %j is %s", (selector, labels, expected) => {
    expect(matchesSelector(selector, labels)).toBe(expected);
  });

  it("treats unset labels as no labels", () => {
    expect(matchesSelector({ matchLabels: { a: "1" } }, undefined)).toBe(false);
    expect(matchesSelector(undefined, undefined)).toBe(true);
  });
});

describe("isDNSLabel", () => {
  it.each(["a", "team-a", "a1", "x".repeat(63)])("accepts %j", (v) =>
    expect(isDNSLabel(v)).toBe(true),
  );
  it.each(["", "  ", "..", ".", "a.b", "A", "-a", "a-", "a/b", "x".repeat(64)])(
    "refuses %j",
    (v) => expect(isDNSLabel(v)).toBe(false),
  );
});

describe("isDNSSubdomain", () => {
  it.each(["orders", "orders.v2", "a-b.c-d", "x".repeat(253)])(
    "accepts %j",
    (v) => expect(isDNSSubdomain(v)).toBe(true),
  );
  it.each(["", " ", "..", ".", "a..b", "Orders", "a/b", "x".repeat(254)])(
    "refuses %j",
    (v) => expect(isDNSSubdomain(v)).toBe(false),
  );
});

describe("referenceNameError", () => {
  it.each(["7", "standard", "team-a2", "a".repeat(253)])("accepts %j", (v) =>
    expect(referenceNameError(v)).toBeUndefined(),
  );
  it.each(["", "team.a", "Small", "-small", "small-", "a_b", "a".repeat(254)])(
    "refuses %j",
    (v) =>
      expect(referenceNameError(v)).toBe(
        "The name has only lowercase letters, digits, and hyphens. It starts and ends with a letter or a digit, and has at most 253 characters.",
      ),
  );
});
