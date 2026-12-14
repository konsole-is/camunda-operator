import { describe, expect, it } from "vitest";
import type { Resource } from "@/lib/k8s/kinds";
import { DESCRIPTION_ANNOTATION, LAST_APPLIED_ANNOTATION } from "@/lib/labels";
import { foreignFields } from "@/lib/write/ownership";
import type { KubeObject } from "@/lib/write/types";
import { refKey } from "@/lib/write/refs";
import {
  createChange,
  createEffects,
  nameErrors,
  type PresetDraft,
  presetChangeCount,
  presetDraftOf,
  presetUpdateChange,
} from "./draft";
import { presetFixtures } from "./fixtures";

const sources = presetFixtures();
const medium = sources.clusterPresets[0];
const spare = sources.clusterPresets[1];

describe("presetDraftOf", () => {
  it("holds the body and the description of the preset", () => {
    expect(presetDraftOf(spare)).toEqual({
      body: spare.spec.cluster,
      description: "",
    });
    expect(presetDraftOf(medium).description).toBe(
      "For production workloads with three brokers and replication.",
    );
  });

  it("gives an empty draft without a preset", () => {
    expect(presetDraftOf(undefined)).toEqual({ body: {}, description: "" });
  });
});

describe("presetUpdateChange", () => {
  it("applies the edited body and description with the precondition and no force", () => {
    const body = { zeebe: { replicas: 5, storageSize: "8Gi" } };
    const draft = { body, description: "  Five brokers for labs  " };
    expect(presetUpdateChange(spare, draft)).toEqual({
      intent: "Change the preset spare",
      apply: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "CamundaClusterPreset",
          metadata: {
            name: "spare",
            annotations: {
              [DESCRIPTION_ANNOTATION]: "Five brokers for labs",
            },
          },
          spec: { cluster: body },
        },
      ],
      preconditions: {
        [refKey({ kind: "CamundaClusterPreset", name: "spare" })]: "11",
      },
    });
  });

  it("writes the body of a cluster preset under spec.cluster", () => {
    const draft = presetDraftOf(medium);
    expect(presetUpdateChange(medium, draft).apply[0].spec).toEqual(
      medium.spec,
    );
  });

  it("removes the description when it is blank", () => {
    const change = presetUpdateChange(medium, {
      ...presetDraftOf(medium),
      description: "   ",
    });
    expect(change.apply[0].metadata.annotations).toBeUndefined();
  });

  it("leaves out the last applied file of kubectl and keeps the labels and other annotations", () => {
    const applied = {
      ...medium,
      metadata: {
        ...medium.metadata,
        labels: { team: "platform" },
        annotations: {
          ...medium.metadata.annotations,
          [LAST_APPLIED_ANNOTATION]: "{}",
          "example.com/owner": "platform",
        },
      },
    } as Resource<"CamundaClusterPreset">;
    const { metadata } = presetUpdateChange(applied, presetDraftOf(applied))
      .apply[0];
    expect(metadata.labels).toEqual({ team: "platform" });
    expect(metadata.annotations).toEqual({
      [DESCRIPTION_ANNOTATION]:
        "For production workloads with three brokers and replication.",
      "example.com/owner": "platform",
    });
  });
});

describe("presetChangeCount", () => {
  it("counts no change for the live preset", () => {
    expect(presetChangeCount(medium, presetDraftOf(medium))).toBe(0);
  });

  it("counts each top-level field of the body and the description that change", () => {
    const draft = presetDraftOf(medium);
    expect(
      presetChangeCount(medium, {
        body: { ...draft.body, zeebe: { replicas: 5 }, externalUrl: "x" },
        description: "Other",
      }),
    ).toBe(3);
  });

  it("counts a description that differs only in spaces as no change", () => {
    const draft = presetDraftOf(medium);
    expect(
      presetChangeCount(medium, {
        ...draft,
        description: ` ${draft.description} `,
      }),
    ).toBe(0);
  });
});

describe("presetUpdateChange over the empty values of another tool", () => {
  // presetWith is the preset spare with a description and a broker count
  // that kubectl set.
  const presetWith = (description: string) => ({
    ...spare,
    metadata: {
      ...spare.metadata,
      annotations: { [DESCRIPTION_ANNOTATION]: description },
      managedFields: [
        {
          manager: "kubectl-client-side-apply",
          operation: "Update",
          fieldsV1: {
            "f:metadata": {
              "f:annotations": { [`f:${DESCRIPTION_ANNOTATION}`]: {} },
            },
            "f:spec": { "f:cluster": { "f:zeebe": { "f:replicas": {} } } },
          },
        },
      ],
    },
  });
  const rows = (live: typeof spare, draft: PresetDraft) => {
    const change = presetUpdateChange(live, draft);
    const { changed, cleared } = foreignFields(
      live as unknown as KubeObject,
      change.apply[0],
      change.keep?.[refKey({ kind: "CamundaClusterPreset", name: "spare" })],
    );
    return {
      changed: changed.map((f) => f.path),
      cleared: cleared.map((f) => f.path),
    };
  };
  const moreBrokers = (live: typeof spare): PresetDraft => {
    const draft = presetDraftOf(live);
    return {
      ...draft,
      body: { ...draft.body, zeebe: { replicas: 5, storageSize: "8Gi" } },
    };
  };

  it("shows only the changed field", () => {
    const live = presetWith("");
    expect(rows(live, moreBrokers(live))).toEqual({
      changed: ["spec.cluster.zeebe.replicas"],
      cleared: [],
    });
  });

  it("still shows a description that the edit cleared", () => {
    const live = presetWith("Two replicas");
    expect(
      rows(live, { ...moreBrokers(live), description: "" }).cleared,
    ).toEqual([`metadata.annotations.${DESCRIPTION_ANNOTATION}`]);
  });
});

const NAME_RULE =
  "The name has only lowercase letters, digits, and hyphens. It starts and ends with a letter or a digit, and has at most 253 characters.";

describe("nameErrors", () => {
  it.each([
    ["", "Give the preset a name."],
    ["team.a", NAME_RULE],
    ["standard", "A preset of this kind with this name exists."],
  ])("refuses the name %j", (name, message) => {
    expect(nameErrors(name, ["standard"])).toEqual([{ path: "name", message }]);
  });

  it("accepts a name that a claim can name", () => {
    expect(nameErrors("standard-two", ["standard"])).toEqual([]);
  });
});

describe("createChange", () => {
  it.each([
    [
      "CamundaClusterPreset",
      "core.camunda.io/v1",
      "cluster",
      { zeebe: { replicas: 1 } },
    ],
  ] as const)(
    "creates a %s in %s with its body under spec.%s",
    (kind, apiVersion, field, body) => {
      expect(createChange(kind, "lab", { body, description: "" })).toEqual({
        intent: "Create the preset lab",
        apply: [
          {
            apiVersion,
            kind,
            metadata: { name: "lab" },
            spec: { [field]: body },
          },
        ],
        create: [refKey({ kind, name: "lab" })],
      });
    },
  );

  it("creates with the name and the body only, without a precondition", () => {
    const change = createChange("CamundaClusterPreset", "large", {
      body: presetDraftOf(medium).body,
      description: "",
    });
    expect(change.apply[0].metadata).toEqual({ name: "large" });
    expect(change.apply[0].spec).toEqual(medium.spec);
    expect(change.preconditions).toBeUndefined();
  });

  it("writes the trimmed description as the annotation", () => {
    const change = createChange("CamundaClusterPreset", "lab", {
      body: {},
      description: "  For labs. ",
    });
    expect(change.apply[0].metadata.annotations).toEqual({
      [DESCRIPTION_ANNOTATION]: "For labs.",
    });
  });

  it("writes an empty body as an empty map, since the CRD requires it", () => {
    expect(
      createChange("CamundaClusterPreset", "lab", presetDraftOf(undefined))
        .apply[0].spec,
    ).toEqual({ cluster: {} });
  });
});

describe("createEffects", () => {
  const uses = "A resource that names this preset uses it from now on.";

  it.each([
    [[], "No environment allows it yet."],
    [
      ["staging"],
      "The environment staging lists its name and allows it at once.",
    ],
    [
      ["production", "staging"],
      "The environments production, staging list its name and allow it at once.",
    ],
    [
      undefined,
      "The environments that allow it are not known while the fleet manager cannot read them.",
    ],
  ])("says who can use a preset that %j allow", (allowed, line) => {
    expect(createEffects(allowed)).toEqual([uses, line]);
  });
});
