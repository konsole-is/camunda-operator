import { describe, expect, it } from "vitest";
import { presetFixtures } from "./fixtures";
import { changedLabel, presetFacts, presetRows, usedByLabel } from "./rows";

const rowOf = (id: string, sources = presetFixtures()) =>
  presetRows(sources, []).find((r) => r.id === id);

describe("presetRows", () => {
  it("gives each preset its kind, facts, Allowed in, users, description, and last change", () => {
    expect(rowOf("cluster/medium")).toMatchObject({
      kind: "CamundaClusterPreset",
      name: "medium",
      description:
        "For production workloads with three brokers and replication.",
      facts: [
        { label: "Brokers", value: "3" },
        { label: "Partitions", value: "3" },
        { label: "CPU", value: "1" },
        { label: "Memory", value: "2Gi" },
        { label: "Storage", value: "32Gi" },
      ],
      allowedIn: ["production"],
      users: [
        { kind: "CamundaCluster", namespace: "team-orders", name: "orders" },
        {
          kind: "CamundaClusterClaim",
          namespace: "team-orders",
          name: "orders",
        },
      ],
      lastChanged: "2026-11-14T09:30:00.000Z",
      deletable: false,
      blockedBy: "Delete is possible when no cluster or claim uses the preset.",
    });
  });

  it("offers delete for an unused preset that no environment allows", () => {
    expect(rowOf("cluster/spare")).toMatchObject({
      deletable: true,
      allowedIn: [],
      users: [],
    });
    expect(rowOf("cluster/spare")?.blockedBy).toBeUndefined();
  });

  it("refuses delete for an allowed preset without users", () => {
    const sources = presetFixtures();
    sources.environments[0].spec.presets = {
      camundaCluster: ["medium", "spare"],
    };
    expect(rowOf("cluster/spare", sources)).toMatchObject({
      allowedIn: ["production"],
      users: [],
      deletable: false,
      blockedBy: "Delete is possible when no environment allows the preset.",
    });
  });

  it("offers no delete while a list of users cannot be read", () => {
    const rows = presetRows(presetFixtures(), [
      { kind: "CamundaCluster", message: "forbidden" },
    ]);
    expect(rows.find((r) => r.id === "cluster/spare")).toMatchObject({
      deletable: false,
      blockedBy:
        "Delete is possible when the fleet manager can read CamundaCluster.",
    });
    const other = presetRows(presetFixtures(), [
      { kind: "PluginRequest", message: "forbidden" },
    ]);
    expect(other.find((r) => r.id === "cluster/spare")?.deletable).toBe(true);
  });

  it("names every list that cannot be read", () => {
    const rows = presetRows(presetFixtures(), [
      { kind: "Environment", message: "forbidden" },
      { kind: "CamundaClusterClaim", message: "forbidden" },
    ]);
    expect(rows.find((r) => r.id === "cluster/spare")?.blockedBy).toBe(
      "Delete is possible when the fleet manager can read Environment, CamundaClusterClaim.",
    );
  });

  const ALL = ["cluster/medium", "cluster/spare"];
  it.each([
    ["Environment", ALL],
    ["CamundaCluster", ALL],
    ["CamundaClusterClaim", ALL],
    ["CamundaManagementClusterClaim", []],
    ["PluginRequest", []],
    ["Namespace", []],
    ["PluginSection", []],
    ["PluginRegistration", []],
  ])(
    "blocks the delete of the presets whose users %s holds while it cannot be read",
    (kind, blocked) => {
      const rows = presetRows(presetFixtures(), [
        { kind, message: "forbidden" },
      ]);
      expect(
        rows.filter((r) => r.blockedBy?.includes(kind)).map((r) => r.id),
      ).toEqual(blocked);
      expect(rows.filter((r) => r.deletable).map((r) => r.id)).toEqual(
        ["cluster/spare"].filter((id) => !blocked.includes(id)),
      );
    },
  );

  it("marks the users unknown while a list of users cannot be read, and Allowed in while the environments cannot", () => {
    const users = presetRows(presetFixtures(), [
      { kind: "CamundaClusterClaim", message: "forbidden" },
    ]);
    expect(users.find((r) => r.id === "cluster/spare")).toMatchObject({
      usersUnknown: true,
      allowedUnknown: false,
    });
    const other = presetRows(presetFixtures(), [
      { kind: "PluginRequest", message: "forbidden" },
    ]);
    expect(other.find((r) => r.id === "cluster/spare")).toMatchObject({
      usersUnknown: false,
      allowedUnknown: false,
    });
    const environments = presetRows(presetFixtures(), [
      { kind: "Environment", message: "forbidden" },
    ]);
    expect(environments.find((r) => r.id === "cluster/spare")).toMatchObject({
      usersUnknown: false,
      allowedUnknown: true,
    });
  });

  it("offers no delete while a list of users is not current, and keeps the users known", () => {
    const rows = presetRows(presetFixtures(), [], ["CamundaCluster"]);
    expect(rows.find((r) => r.id === "cluster/spare")).toMatchObject({
      deletable: false,
      usersUnknown: false,
      blockedBy:
        "Delete is possible when the fleet manager has the current lists.",
    });
    const other = presetRows(presetFixtures(), [], ["PluginRequest"]);
    expect(other.find((r) => r.id === "cluster/spare")?.deletable).toBe(true);
  });

  it("sorts by kind, then by name", () => {
    expect(presetRows(presetFixtures(), []).map((r) => r.id)).toEqual([
      "cluster/medium",
      "cluster/spare",
    ]);
  });

  it("has no last change for a preset without a timed managedFields entry", () => {
    expect(rowOf("cluster/spare")?.lastChanged).toBeUndefined();
  });
});

describe("presetFacts", () => {
  it("gives the facts of each kind in order, and only the set ones", () => {
    expect(
      presetFacts("CamundaClusterPreset", {
        zeebe: { replicas: 3, storageSize: "64Gi" },
      }),
    ).toEqual([
      { label: "Brokers", value: "3" },
      { label: "Storage", value: "64Gi" },
    ]);
    expect(presetFacts("CamundaClusterPreset", undefined)).toEqual([]);
  });
});

describe("usedByLabel", () => {
  it("says Unused, or the users by kind", () => {
    expect(usedByLabel([])).toBe("Unused");
    expect(
      usedByLabel([
        { kind: "CamundaCluster", namespace: "a", name: "x" },
        { kind: "CamundaCluster", namespace: "b", name: "y" },
        { kind: "CamundaClusterClaim", namespace: "c", name: "z" },
      ]),
    ).toBe("2 clusters, 1 claim");
  });
});

describe("changedLabel", () => {
  it("shows a change time in UTC to the minute", () => {
    expect(changedLabel("2026-11-14T09:30:59.000Z")).toBe(
      "2026-11-14 09:30 UTC",
    );
  });
});
