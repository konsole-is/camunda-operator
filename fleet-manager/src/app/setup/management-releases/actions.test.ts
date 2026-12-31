import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { vi } from "vitest";
import { managementFixtures } from "@/components/setup/management-releases/fixtures";
import {
  moveRequest,
  planMove,
  rolloutRows,
} from "@/components/setup/management-releases/rollout";
import { deleteChangeOf } from "@/lib/write/delete";
import type { Change, KubeObject } from "@/lib/write/types";
import { ada } from "../../../../test/fakes/people";
import { captureWriteLog } from "../../../../test/fakes/write-log";
import { fakeWriter } from "../../../../test/fakes/writer";
import {
  applyManagementReleaseChange,
  previewManagementReleaseChange,
  previewManagementMove,
  applyManagementMove,
} from "./actions";

vi.mock("@/lib/auth/access", () => ({ requireAction: async () => ada }));
vi.mock("@/lib/write/writer", async () => {
  const fake = await import("../../../../test/fakes/writer");
  return {
    ...fake,
    listObjects: async (...args: Parameters<typeof fake.listObjects>) => {
      const items = await fake.listObjects(...args);
      return items.map((raw) => {
        const item = { ...raw };
        Reflect.deleteProperty(item, "kind");
        Reflect.deleteProperty(item, "apiVersion");
        return item;
      });
    },
  };
});

let data = managementFixtures();
let move: Change;
beforeEach(() => {
  fakeWriter.reset();
  data = managementFixtures(["east", "west"]);
  fakeWriter.objects = Object.values(data).flat() as unknown as KubeObject[];
  move = moveRequest(planMove(rolloutRows(data.releases[1], data), false)!);
});

it("refuses a pending claim that arrives after the delete review", async () => {
  data.environments[0].spec.managementReleases = { allowed: ["stable"] };
  const deletion = deleteChangeOf([data.releases[1]], "Delete next");
  expect((await previewManagementReleaseChange(deletion)).errors).toEqual([]);
  data.claims[0].spec.releaseRef = "next";
  expect(await applyManagementReleaseChange(deletion)).toMatchObject({
    ok: false,
    errors: [
      { code: "Forbidden", message: expect.stringContaining("prod/east") },
    ],
  });
  expect(fakeWriter.applied).toEqual([]);
});

it("never deletes when it cannot read usage", async () => {
  const deletion = deleteChangeOf([data.releases[1]], "Delete next");
  fakeWriter.readError = new Error("Forbidden");
  expect(await applyManagementReleaseChange(deletion)).toMatchObject({
    ok: false,
  });
  expect(fakeWriter.applied).toEqual([]);
});

it("refuses a direct plane write on both endpoints", async () => {
  const change = {
    intent: "edit",
    apply: [data.planes[0] as unknown as KubeObject],
    preconditions: { "CamundaManagementCluster/prod/east": "2" },
  };
  for (const apply of [applyManagementReleaseChange, applyManagementMove]) {
    expect(await apply(change)).toMatchObject({
      ok: false,
      errors: [{ code: "Invalid" }],
    });
  }
  expect(fakeWriter.applied).toEqual([]);
});

it("writes two claims as one Git change", async () => {
  fakeWriter.mode = "git";
  expect(await applyManagementMove(move)).toMatchObject({
    ok: true,
    mode: "git",
    revisions: {
      "CamundaManagementClusterClaim/prod/east": expect.any(String),
      "CamundaManagementClusterClaim/prod/west": expect.any(String),
    },
  });
  expect(fakeWriter.applied.length).toBe(1);
});

it("rebuilds one large Git batch from the reviewed selection and live claims", async () => {
  fakeWriter.mode = "git";
  data = managementFixtures(
    Array.from({ length: 130 }, (_, i) => "plane-" + i),
  );
  for (const claim of data.claims)
    claim.metadata.annotations = { history: "a".repeat(8192) };
  fakeWriter.objects = Object.values(data).flat() as unknown as KubeObject[];
  const batch = planMove(rolloutRows(data.releases[1], data), false)!;
  const request = moveRequest(batch);
  expect(JSON.stringify(request).length).toBeLessThan(1024 * 1024);
  expect((await previewManagementMove(request)).errors).toEqual([]);
  expect(await applyManagementMove(request)).toMatchObject({ ok: true });
  expect(fakeWriter.applied).toHaveLength(1);
  expect(fakeWriter.applied[0].apply).toEqual(batch.apply);
});

it("writes one direct move after preview", async () => {
  const change = moveRequest(
    planMove(rolloutRows(data.releases[1], data).slice(0, 1), false)!,
  );
  expect((await previewManagementMove(change)).errors).toEqual([]);
  expect(await applyManagementMove(change)).toMatchObject({
    ok: true,
    mode: "direct",
  });
  expect(fakeWriter.applied[0].apply[0].spec).toMatchObject({
    releaseRef: "next",
  });
});

it("refuses a changed release and stale claims before any write", async () => {
  data.releases[1].metadata.resourceVersion = "22";
  expect(await applyManagementMove(move)).toMatchObject({
    ok: false,
    errors: [{ code: "Stale" }],
  });
  data.releases[1].metadata.resourceVersion = "1";
  data.claims[1].metadata.resourceVersion = "33";
  expect(await applyManagementMove(move)).toMatchObject({
    ok: false,
    errors: [{ code: "Stale" }],
  });
  expect(fakeWriter.applied).toEqual([]);
});

it("refuses another claim field or a forged downgrade", async () => {
  for (const patch of [
    { suspend: true },
    {
      allowVersionDowngrade: {
        sequence: 1,
        planeUID: "other",
        versions: { identity: "8.10.8" },
      },
    },
  ]) {
    const changed = structuredClone(move);
    Object.assign(changed.apply[0].spec as object, patch);
    expect(await applyManagementMove(changed)).toMatchObject({
      ok: false,
      errors: [{ code: "Invalid" }],
    });
  }
  expect(fakeWriter.applied).toEqual([]);
});

it("rechecks policy, database major and Hub migration at write time", async () => {
  data.environments[0].spec.managementReleases = { allowed: ["stable"] };
  expect(await applyManagementMove(move)).toMatchObject({ ok: false });
  data.environments[0].spec.managementReleases = {
    allowed: ["stable", "next"],
  };
  data.databaseServers[1].status!.version = "16";
  expect(await applyManagementMove(move)).toMatchObject({ ok: false });
  data.databaseServers[1].status!.version = "17";
  data.planes[0].status!.hub!.migration = "Migrating";
  expect(await applyManagementMove(move)).toMatchObject({ ok: false });
  expect(fakeWriter.applied).toEqual([]);
});

it("allows only obsolete app versions to be removed during a confirmed downgrade", async () => {
  data.releases[1].spec.hub = { version: "8.10.8" };
  data.claims[0].spec.allowVersionDowngrade = {
    planeUID: "previous",
    sequence: 1,
    versions: { identity: "8.9.14", console: "8.9.133" },
  };
  const rows = rolloutRows(data.releases[1], data);
  const approved = moveRequest(planMove(rows.slice(0, 1), true)!);
  const key = "CamundaManagementClusterClaim/prod/east";
  for (const field of [
    "spec.management",
    "spec.allowVersionDowngrade.versions.identity",
  ]) {
    expect(
      await applyManagementMove({ ...approved, remove: { [key]: [field] } }),
    ).toMatchObject({
      ok: false,
      errors: [{ code: "Invalid" }],
    });
  }
  const change = {
    ...approved,
    remove: { [key]: ["spec.allowVersionDowngrade.versions.console"] },
  };
  expect((await previewManagementMove(change)).errors).toEqual([]);
  expect(await applyManagementMove(change)).toMatchObject({ ok: true });
});

it("accepts a single downgrade only with its current sequence and full target", async () => {
  data.releases[1].spec.hub = { version: "8.10.8" };
  const rows = rolloutRows(data.releases[1], data);
  const approved = moveRequest(planMove(rows.slice(0, 1), true)!);
  const forged = structuredClone(approved);
  const spec = forged.apply[0].spec as {
    allowVersionDowngrade: { sequence: number };
  };
  spec.allowVersionDowngrade.sequence = 3;
  expect(await applyManagementMove(forged)).toMatchObject({
    ok: false,
    errors: [{ code: "Invalid" }],
  });
  expect(await applyManagementMove(approved)).toMatchObject({ ok: true });
  expect(fakeWriter.applied).toHaveLength(1);
});

describe("the server log of a save", () => {
  afterEach(() => vi.restoreAllMocks());
  const person = { id: ada.id, name: ada.name, email: ada.email };

  it("a refused delete of a release in use gives one line with the person and the result", async () => {
    data.claims[0].spec.releaseRef = "next";
    const writes = captureWriteLog();
    const deletion = deleteChangeOf([data.releases[1]], "Delete next");
    expect(await applyManagementReleaseChange(deletion)).toMatchObject({
      ok: false,
    });
    expect(writes()).toEqual([
      expect.objectContaining({
        person,
        intent: "Delete next",
        objects: [{ key: "CamundaManagementRelease//next", action: "delete" }],
        result: ["Forbidden"],
      }),
    ]);
  });

  it("a refused rollout gives one line with the person and the result", async () => {
    data.claims[1].metadata.resourceVersion = "33";
    const writes = captureWriteLog();
    expect(await applyManagementMove(move)).toMatchObject({ ok: false });
    expect(writes()).toEqual([
      expect.objectContaining({
        person,
        intent: move.intent,
        objects: [
          { key: "CamundaManagementClusterClaim/prod/east", action: "apply" },
          { key: "CamundaManagementClusterClaim/prod/west", action: "apply" },
        ],
        result: ["Stale"],
      }),
    ]);
  });

  it("a rollout that runs gives one line", async () => {
    const writes = captureWriteLog();
    expect(await applyManagementMove(move)).toMatchObject({ ok: true });
    expect(writes()).toEqual([
      expect.objectContaining({ person, mode: "direct", result: "ok" }),
    ]);
  });
});
