import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { managementFixtures } from "@/components/setup/management-releases/fixtures";
import type { Change, KubeObject } from "@/lib/write/types";
import { carl } from "../../../../../../test/fakes/people";
import { captureWriteLog } from "../../../../../../test/fakes/write-log";
import { fakeWriter } from "../../../../../../test/fakes/writer";
import {
  applyPlaneClaimChange,
  applyPlaneClaimDelete,
  previewPlaneClaimChange,
  previewPlaneClaimDelete,
} from "./actions";

vi.mock("@/lib/auth/access", () => ({ requireAction: async () => carl }));
vi.mock(
  "@/lib/write/writer",
  () => import("../../../../../../test/fakes/writer"),
);

const change = (kind = "CamundaManagementClusterClaim") => ({
  intent: "Suspend the management plane plane-a",
  apply: [
    {
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind,
      metadata: { name: "plane-a", namespace: "platform" },
      spec: { suspend: true },
    },
  ],
  preconditions: { [`${kind}/platform/plane-a` as const]: "7" },
});

const remove = (kind = "CamundaManagementClusterClaim") => ({
  intent: "Delete the management plane plane-a",
  apply: [],
  delete: [
    {
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind,
      namespace: "platform",
      name: "plane-a",
    },
  ],
  uids: { [`${kind}/platform/plane-a` as const]: "uid-1" },
  generations: { [`${kind}/platform/plane-a` as const]: 3 },
});

const CLEANUP = "fleet.camunda.io/cleanup";
// liveClaim is the plane claim as the API server holds it: the operator
// recorded the deletion policy Orphan for generation 3.
const liveClaim = (finalizers: string[] = [CLEANUP]) => ({
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaManagementClusterClaim",
  metadata: {
    name: "plane-a",
    namespace: "platform",
    uid: "uid-1",
    generation: 3,
    resourceVersion: "45",
    finalizers,
  },
  spec: { deletionPolicy: "Orphan" },
  status: {
    observedGeneration: 3,
    resolvedPolicy: { deletionPolicy: "Orphan" },
  },
});
// lagging is a request of the plane claim that still has the policy Delete.
const lagging = {
  apiVersion: "plugins.camunda.io/v1alpha1",
  kind: "PluginRequest",
  metadata: {
    name: "plane-a-management-database",
    namespace: "platform",
    ownerReferences: [
      {
        apiVersion: "fleet.camunda.io/v1alpha1",
        kind: "CamundaManagementClusterClaim",
        name: "plane-a",
        uid: "uid-1",
        controller: true,
      },
    ],
  },
  spec: { section: "management-database", deletionPolicy: "Delete" },
};

beforeEach(() => {
  fakeWriter.reset();
  vi.stubEnv("FLEET_NAMESPACE", "camunda-system");
});
afterEach(() => vi.unstubAllEnvs());

describe("release edits", () => {
  function edit() {
    const data = managementFixtures();
    fakeWriter.objects = Object.values(data).flat() as unknown as KubeObject[];
    const claim = data.claims[0];
    const spec = { ...claim.spec, releaseRef: "next" };
    const proposed: Change = {
      intent: "Move east",
      apply: [
        {
          kind: claim.kind,
          apiVersion: claim.apiVersion,
          metadata: { name: "east", namespace: "prod" },
          spec,
        },
      ],
      preconditions: {
        "CamundaManagementClusterClaim/prod/east": "2",
        "CamundaManagementRelease//next": "1",
      },
    };
    return { data, spec, proposed };
  }

  it("lets a claim keep the release on its own plane after the environment default moves", async () => {
    const { data, proposed } = edit();
    delete data.claims[0].spec.releaseRef;
    data.environments[0].spec.managementReleases = {
      allowed: ["next"],
      default: "next",
    };
    proposed.apply[0].spec = { ...data.claims[0].spec, releaseRef: "stable" };
    proposed.preconditions = {
      "CamundaManagementClusterClaim/prod/east": "2",
      "CamundaManagementRelease//stable": "1",
    };
    expect((await previewPlaneClaimChange(proposed)).errors).toEqual([]);
    data.planes[0].metadata.ownerReferences![0].uid = "someone-else";
    expect(await applyPlaneClaimChange(proposed)).toMatchObject({
      ok: false,
      errors: [{ message: expect.stringMatching(/allow/i) }],
    });
    expect(fakeWriter.applied).toEqual([]);
  });

  it("refuses a compatible release edited after preview", async () => {
    const { data, proposed } = edit();
    expect((await previewPlaneClaimChange(proposed)).errors).toEqual([]);
    data.releases[1].metadata.resourceVersion = "22";
    data.releases[1].spec.identity.version = "8.10.11";
    expect(await applyPlaneClaimChange(proposed)).toMatchObject({
      ok: false,
      errors: [{ code: "Stale" }],
    });
    expect(fakeWriter.applied).toEqual([]);
  });

  it("rechecks the selected database slot before saving a release change", async () => {
    const { data, proposed } = edit();
    const selection = data.claims[0].spec.plugins![0];
    selection.section = "plane-storage";
    selection.registration = "custom-database";
    Object.assign(data.requests[0].spec, selection);
    data.sections[0].metadata.name = selection.section;
    delete data.requests[0].status!.observedGeneration;
    expect((await previewPlaneClaimChange(proposed)).errors).toEqual([]);

    data.sections[0].spec.slot = "externalAccess";
    expect(await applyPlaneClaimChange(proposed)).toMatchObject({
      ok: false,
      errors: [{ message: expect.stringMatching(/database selection/) }],
    });
    expect(fakeWriter.applied).toEqual([]);
  });

  it("rechecks the database after preview and before writing a release change", async () => {
    const { data, proposed } = edit();
    expect((await previewPlaneClaimChange(proposed)).errors).toEqual([]);
    data.releases[1].spec.databaseServer = { version: "18" };
    expect(await applyPlaneClaimChange(proposed)).toMatchObject({
      ok: false,
      errors: [{ message: expect.stringMatching(/PostgreSQL/) }],
    });
    expect(fakeWriter.applied).toEqual([]);
  });
  it("refuses a release removed from the namespace policy", async () => {
    const { data, proposed } = edit();
    data.environments[0].spec.managementReleases = { allowed: ["stable"] };
    expect(
      (await previewPlaneClaimChange(proposed)).errors[0]?.message,
    ).toMatch(/allow/i);
    expect(fakeWriter.previewed).toEqual([]);
  });
  it("requires the rollout action to confirm a downgrade", async () => {
    const { spec, proposed } = edit();
    spec.allowVersionDowngrade = {
      planeUID: "plane-east",
      sequence: 1,
      versions: { identity: "8.10.1" },
    };
    expect(await applyPlaneClaimChange(proposed)).toMatchObject({
      ok: false,
      errors: [{ message: expect.stringMatching(/rollout/i) }],
    });
    expect(fakeWriter.applied).toEqual([]);
  });

  it("a refused edit gives one line in the server log with the person and the result", async () => {
    const { data, spec, proposed } = edit();
    const writes = captureWriteLog();
    data.releases[1].metadata.resourceVersion = "22";
    await applyPlaneClaimChange(proposed);
    spec.allowVersionDowngrade = {
      planeUID: "plane-east",
      sequence: 1,
      versions: { identity: "8.10.1" },
    };
    await applyPlaneClaimChange(proposed);
    const line = {
      person: { id: carl.id, name: carl.name, email: carl.email },
      intent: "Move east",
      objects: [
        { key: "CamundaManagementClusterClaim/prod/east", action: "apply" },
      ],
    };
    expect(writes()).toEqual([
      expect.objectContaining({ ...line, result: ["Stale"] }),
      expect.objectContaining({ ...line, result: ["Forbidden"] }),
    ]);
    vi.restoreAllMocks();
  });
});

describe("applyPlaneClaimChange", () => {
  it("applyPlaneClaimChange writes a change of a plane claim through the writer", async () => {
    fakeWriter.objects = [liveClaim()];
    expect(await applyPlaneClaimChange(change())).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([change()]);
  });

  it("applyPlaneClaimChange refuses a change of another kind and writes nothing", async () => {
    const result = await applyPlaneClaimChange(change("Environment"));
    expect(result.ok).toBe(false);
    expect(!result.ok && result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("previewPlaneClaimChange", () => {
  it("previewPlaneClaimChange previews through the writer", async () => {
    const refused = {
      objects: [],
      errors: [{ code: "Invalid" as const, message: "CEL", path: "spec" }],
    };
    fakeWriter.objects = [liveClaim()];
    fakeWriter.previews = [refused];
    expect(await previewPlaneClaimChange(change())).toEqual(refused);
    expect(fakeWriter.previewed).toEqual([change()]);
  });

  it("previewPlaneClaimChange refuses a change of another kind and previews nothing", async () => {
    const result = await previewPlaneClaimChange(change("Environment"));
    expect(result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.previewed).toEqual([]);
  });
});

describe("applyPlaneClaimDelete", () => {
  it("applyPlaneClaimDelete deletes the plane claim through the writer at the resourceVersion that it reads", async () => {
    fakeWriter.objects = [liveClaim()];
    expect(await applyPlaneClaimDelete(remove())).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([
      {
        ...remove(),
        preconditions: {
          "CamundaManagementClusterClaim/platform/plane-a": "45",
        },
      },
    ]);
  });

  it("in direct mode deletes a plane claim with the cleanup finalizer while a request still has the old policy", async () => {
    fakeWriter.objects = [liveClaim(), lagging];
    expect(await applyPlaneClaimDelete(remove())).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toHaveLength(1);
  });

  it("in Git mode refuses with Stale, names the request, and writes nothing while a request lacks the policy", async () => {
    fakeWriter.reset("git");
    fakeWriter.objects = [liveClaim(), lagging];
    const result = await applyPlaneClaimDelete(remove());
    expect(result).toMatchObject({
      ok: false,
      errors: [
        {
          code: "Stale",
          message: expect.stringContaining("plane-a-management-database"),
        },
      ],
    });
    expect(fakeWriter.applied).toEqual([]);
  });

  it("in Git mode sends the delete once each request has the policy", async () => {
    fakeWriter.reset("git");
    fakeWriter.objects = [
      liveClaim(),
      { ...lagging, spec: { ...lagging.spec, deletionPolicy: "Orphan" } },
    ];
    expect(await applyPlaneClaimDelete(remove())).toMatchObject({
      ok: true,
      mode: "git",
    });
    expect(fakeWriter.applied).toEqual([remove()]);
  });

  it("refuses with Invalid a plane claim that lost its cleanup finalizer after the operator recorded its policy", async () => {
    fakeWriter.objects = [liveClaim([])];
    expect(await applyPlaneClaimDelete(remove())).toMatchObject({
      ok: false,
      errors: [{ code: "Invalid", message: expect.stringContaining(CLEANUP) }],
    });
    expect(fakeWriter.applied).toEqual([]);
  });

  it("refuses with Stale and writes nothing when the spec of the plane claim changed since the review", async () => {
    fakeWriter.objects = [
      { ...liveClaim(), metadata: { ...liveClaim().metadata, generation: 4 } },
    ];
    expect(await applyPlaneClaimDelete(remove())).toMatchObject({
      ok: false,
      errors: [{ code: "Stale" }],
    });
    expect(fakeWriter.applied).toEqual([]);
  });

  it("applyPlaneClaimDelete refuses a delete of another kind and writes nothing", async () => {
    const result = await applyPlaneClaimDelete(remove("Environment"));
    expect(!result.ok && result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
  });

  it("applyPlaneClaimDelete refuses a change that applies an object and writes nothing", async () => {
    const result = await applyPlaneClaimDelete({
      ...remove(),
      apply: change().apply,
    });
    expect(!result.ok && result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("previewPlaneClaimDelete", () => {
  it("previewPlaneClaimDelete previews the delete through the writer", async () => {
    fakeWriter.objects = [liveClaim()];
    expect(await previewPlaneClaimDelete(remove())).toEqual({
      objects: [],
      errors: [],
    });
    expect(fakeWriter.previewed).toEqual([remove()]);
  });

  it("previewPlaneClaimDelete refuses a delete of another kind and previews nothing", async () => {
    const result = await previewPlaneClaimDelete(remove("Environment"));
    expect(result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.previewed).toEqual([]);
  });
});

describe("the plane actions refuse a cluster claim", () => {
  it("each plane action refuses a cluster claim as Invalid and writes nothing", async () => {
    const cluster = "CamundaClusterClaim";
    const changed = await applyPlaneClaimChange(change(cluster));
    expect(!changed.ok && changed.errors[0].code).toBe("Invalid");
    expect(
      (await previewPlaneClaimChange(change(cluster))).errors[0].code,
    ).toBe("Invalid");
    const removed = await applyPlaneClaimDelete(remove(cluster));
    expect(!removed.ok && removed.errors[0].code).toBe("Invalid");
    expect(
      (await previewPlaneClaimDelete(remove(cluster))).errors[0].code,
    ).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
    expect(fakeWriter.previewed).toEqual([]);
  });
});
