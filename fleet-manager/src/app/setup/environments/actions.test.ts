import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Change } from "@/lib/write/types";
import { fakeWriter } from "../../../../test/fakes/writer";
import { captureWriteLog } from "../../../../test/fakes/write-log";
import {
  applyEnvironmentChange,
  applyNamespaceLabel,
  previewEnvironmentChange,
  previewNamespaceLabel,
} from "./actions";

vi.mock("@/lib/write/writer", () => import("../../../../test/fakes/writer"));

const cache = vi.hoisted(() => ({
  namespaces: [] as unknown[],
  failing: [] as string[],
}));
vi.mock("@/lib/k8s/read", () => ({
  list: async (kind: string) => {
    if (cache.failing.includes(kind)) throw new Error(`${kind} is forbidden`);
    return kind === "Namespace" ? cache.namespaces : [];
  },
}));

const namespace = (name: string, environment?: string) => ({
  apiVersion: "v1",
  kind: "Namespace",
  metadata: {
    name,
    ...(environment && {
      labels: { "fleet.camunda.io/environment": environment },
    }),
  },
});

// remove deletes the environments named, with a precondition and a UID for
// each.
function remove(...names: string[]): Change {
  return {
    intent: "Delete environments",
    apply: [],
    delete: names.map((name) => ({
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "Environment",
      name,
    })),
    preconditions: Object.fromEntries(
      names.map((name) => [`Environment//${name}`, "3"]),
    ),
    uids: Object.fromEntries(
      names.map((name) => [`Environment//${name}`, `uid-${name}`]),
    ),
  };
}

const IN_USE =
  "Delete is possible when no namespace carries the label of this environment.";

const environmentChange = (kind = "Environment") => ({
  intent: "Change the environment staging",
  apply: [
    {
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind,
      metadata: { name: "staging" },
      spec: { displayName: "Staging" },
    },
  ],
  preconditions: { [`${kind}//staging` as const]: "3" },
});

const labelChange = (directOnly = true) => ({
  intent: "Add the namespace team-a to the environment staging",
  apply: [
    {
      apiVersion: "v1",
      kind: "Namespace",
      metadata: {
        name: "team-a",
        labels: { "fleet.camunda.io/environment": "staging" },
      },
    },
  ],
  preconditions: { "Namespace//team-a": "7" as const },
  ...(directOnly && { directOnly }),
});

const refused = {
  objects: [],
  errors: [{ code: "Invalid" as const, message: "CEL", path: "spec" }],
};

beforeEach(() => {
  fakeWriter.reset();
  cache.failing = [];
  cache.namespaces = [
    namespace("team-b", "staging"),
    namespace("team-a", "staging"),
    namespace("tools"),
  ];
});

describe("the delete guard of applyEnvironmentChange", () => {
  it("deletes an environment that no namespace carries", async () => {
    const change = remove("production");
    expect(await applyEnvironmentChange(change)).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([change]);
  });

  it("refuses the delete of an environment that a namespace carries, names the namespaces, and writes nothing", async () => {
    const result = await applyEnvironmentChange(remove("staging"));
    expect(!result.ok && result.errors).toMatchObject([
      {
        code: "Forbidden",
        message: `${IN_USE} Used by Namespace team-a, Namespace team-b.`,
        ref: { kind: "Environment", name: "staging" },
      },
    ]);
    expect(fakeWriter.applied).toEqual([]);
  });

  it("refuses the delete while the namespaces cannot be read", async () => {
    cache.failing = ["Namespace"];
    const result = await applyEnvironmentChange(remove("production"));
    expect(!result.ok && result.errors.map((e) => e.message)).toEqual([
      "Delete is possible when the fleet manager can read Namespace.",
    ]);
    expect(fakeWriter.applied).toEqual([]);
  });

  it("refuses the delete in the dry run as the write does, and previews nothing", async () => {
    const preview = await previewEnvironmentChange(remove("staging"));
    expect(preview.objects).toEqual([]);
    expect(preview.errors.map((e) => [e.code, e.message])).toEqual([
      ["Forbidden", `${IN_USE} Used by Namespace team-a, Namespace team-b.`],
    ]);
  });

  it("gives a refused delete one log line, and its preview none", async () => {
    const change = remove("staging");
    const lines = captureWriteLog();
    await previewEnvironmentChange(change);
    expect(lines()).toEqual([]);
    await applyEnvironmentChange(change);
    expect(lines()).toEqual([
      expect.objectContaining({
        intent: change.intent,
        result: ["Forbidden"],
      }),
    ]);
  });
});

describe("applyEnvironmentChange", () => {
  it("applyEnvironmentChange writes an Environment change through the writer", async () => {
    expect(await applyEnvironmentChange(environmentChange())).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([environmentChange()]);
  });

  it("applyEnvironmentChange refuses a change of another kind and writes nothing", async () => {
    const result = await applyEnvironmentChange(
      environmentChange("CamundaRelease"),
    );
    expect(!result.ok && result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("previewEnvironmentChange", () => {
  it("previewEnvironmentChange previews an Environment change through the writer", async () => {
    fakeWriter.previews = [refused];
    expect(await previewEnvironmentChange(environmentChange())).toEqual(
      refused,
    );
    expect(fakeWriter.previewed).toEqual([environmentChange()]);
  });

  it("previewEnvironmentChange refuses a change of another kind and previews nothing", async () => {
    const result = await previewEnvironmentChange(
      environmentChange("CamundaRelease"),
    );
    expect(result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.previewed).toEqual([]);
  });
});

describe("applyNamespaceLabel", () => {
  it("applyNamespaceLabel writes the label change through the writer", async () => {
    fakeWriter.reset("git");
    expect(await applyNamespaceLabel(labelChange())).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([labelChange()]);
  });

  it("applyNamespaceLabel refuses a change without directOnly", async () => {
    const result = await applyNamespaceLabel(labelChange(false));
    expect(!result.ok && result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("previewNamespaceLabel", () => {
  it("previewNamespaceLabel previews the label change through the writer", async () => {
    fakeWriter.previews = [refused];
    expect(await previewNamespaceLabel(labelChange())).toEqual(refused);
    expect(fakeWriter.previewed).toEqual([labelChange()]);
  });

  it("previewNamespaceLabel refuses a change without directOnly", async () => {
    const result = await previewNamespaceLabel(labelChange(false));
    expect(result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.previewed).toEqual([]);
  });
});
