import { beforeEach, describe, expect, it, vi } from "vitest";
import { managedCluster } from "../../../../../../test/fakes/managed-cluster";
import { fakeWriter } from "../../../../../../test/fakes/writer";
import {
  applyBackupChange,
  applyClaimChange,
  applyClaimDelete,
  previewClaimChange,
  previewClaimDelete,
} from "./actions";

vi.mock(
  "@/lib/write/writer",
  () => import("../../../../../../test/fakes/writer"),
);

const change = (kind = "CamundaClusterClaim") => ({
  intent: "Scale the brokers of orders",
  apply: [
    {
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind,
      metadata: { name: "orders", namespace: "team-a" },
      spec: { cluster: { zeebe: { replicas: 5 } } },
    },
  ],
  preconditions: { [`${kind}/team-a/orders` as const]: "41" },
});

beforeEach(() => fakeWriter.reset());

describe("applyClaimChange", () => {
  it("applyClaimChange writes the change through the writer", async () => {
    expect(await applyClaimChange(change())).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([change()]);
  });

  it("applyClaimChange refuses a change of another kind and writes nothing", async () => {
    const result = await applyClaimChange(change("Environment"));
    expect(result.ok).toBe(false);
    expect(!result.ok && result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("previewClaimChange", () => {
  it("previewClaimChange previews through the writer", async () => {
    const refused = {
      objects: [],
      errors: [{ code: "Invalid" as const, message: "CEL", path: "spec" }],
    };
    fakeWriter.previews = [refused];
    expect(await previewClaimChange(change())).toEqual(refused);
    expect(fakeWriter.previewed).toEqual([change()]);
  });

  it("previewClaimChange refuses a change of another kind and previews nothing", async () => {
    const result = await previewClaimChange(change("Environment"));
    expect(result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.previewed).toEqual([]);
  });
});

const remove = (kind = "CamundaClusterClaim") => ({
  intent: "Delete the cluster orders",
  apply: [],
  delete: [
    {
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind,
      namespace: "team-a",
      name: "orders",
    },
  ],
  uids: { [`${kind}/team-a/orders` as const]: "uid-1" },
  generations: { [`${kind}/team-a/orders` as const]: 3 },
});
const liveClaim = {
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaClusterClaim",
  metadata: {
    name: "orders",
    namespace: "team-a",
    uid: "uid-1",
    generation: 3,
    resourceVersion: "45",
  },
};

describe("applyClaimDelete", () => {
  it("applyClaimDelete deletes the claim through the writer at the resourceVersion that it reads", async () => {
    fakeWriter.objects = [liveClaim];
    expect(await applyClaimDelete(remove())).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([
      {
        ...remove(),
        preconditions: { "CamundaClusterClaim/team-a/orders": "45" },
      },
    ]);
  });

  it("applyClaimDelete refuses a delete of another kind and writes nothing", async () => {
    const result = await applyClaimDelete(remove("Environment"));
    expect(!result.ok && result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("previewClaimDelete", () => {
  it("previewClaimDelete previews the delete through the writer", async () => {
    fakeWriter.objects = [liveClaim];
    expect(await previewClaimDelete(remove())).toEqual({
      objects: [],
      errors: [],
    });
    expect(fakeWriter.previewed).toEqual([remove()]);
  });

  it("previewClaimDelete refuses a delete of another kind and previews nothing", async () => {
    const result = await previewClaimDelete(remove("Environment"));
    expect(result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.previewed).toEqual([]);
  });
});

describe("the cluster actions refuse a plane claim", () => {
  it("each cluster claim action refuses a plane claim as Invalid and writes nothing", async () => {
    const plane = "CamundaManagementClusterClaim";
    const changed = await applyClaimChange(change(plane));
    expect(!changed.ok && changed.errors[0].code).toBe("Invalid");
    expect((await previewClaimChange(change(plane))).errors[0].code).toBe(
      "Invalid",
    );
    const removed = await applyClaimDelete(remove(plane));
    expect(!removed.ok && removed.errors[0].code).toBe("Invalid");
    expect((await previewClaimDelete(remove(plane))).errors[0].code).toBe(
      "Invalid",
    );
    expect(fakeWriter.applied).toEqual([]);
    expect(fakeWriter.previewed).toEqual([]);
  });
});

const ordersCluster = {
  apiVersion: "core.camunda.io/v1",
  kind: "CamundaCluster",
  metadata: { name: "orders", namespace: "team-a" },
};
const managedOrders = managedCluster("team-a", "orders");

describe("applyBackupChange", () => {
  const orders = { namespace: "team-a", name: "orders" };
  beforeEach(() => {
    fakeWriter.objects = [managedOrders];
  });
  const object = (kind: string, name: string, namespace = "team-a") => ({
    apiVersion: "core.camunda.io/v1",
    kind,
    metadata: { name, namespace },
  });
  const backup = (cluster = "orders") => ({
    intent: "Back up orders",
    apply: [
      {
        apiVersion: "core.camunda.io/v1",
        kind: "LogicalBackupSearch",
        metadata: { name: "orders-manual-1", namespace: "team-a" },
        spec: { clusterRef: { name: cluster } },
      },
    ],
    create: ["LogicalBackupSearch/team-a/orders-manual-1" as const],
    directOnly: true,
  });

  it("applyBackupChange writes a backup of the cluster straight to the cluster, also in Git mode", async () => {
    fakeWriter.reset("git");
    fakeWriter.objects = [managedOrders];
    expect(await applyBackupChange(orders, backup())).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([backup()]);
  });

  it.each(["LogicalBackupSearch", "LogicalBackupRDBMS"])(
    "applyBackupChange refuses a name that a %s of the namespace has, and writes nothing",
    async (kind) => {
      fakeWriter.objects = [managedOrders, object(kind, "orders-manual-1")];
      expect(await applyBackupChange(orders, backup())).toEqual({
        ok: false,
        errors: [
          {
            code: "Stale",
            message: `The ${kind} orders-manual-1 exists already. Pick another name.`,
            ref: {
              apiVersion: "core.camunda.io/v1",
              kind,
              namespace: "team-a",
              name: "orders-manual-1",
            },
          },
        ],
      });
      expect(fakeWriter.applied).toEqual([]);
    },
  );

  const remove = (kind = "LogicalBackupRDBMS") => ({
    intent: "Delete backup orders-manual-1",
    apply: [],
    delete: [
      {
        apiVersion: "core.camunda.io/v1",
        kind,
        namespace: "team-a",
        name: "orders-manual-1",
      },
    ],
    directOnly: true,
  });
  const restore = (
    kind: string,
    name: string,
    phase: string,
    backup = "orders-manual-1",
    namespace = "team-a",
  ) => ({
    ...object(kind, name, namespace),
    spec: { backupRef: { name: backup }, targetClusterRef: { name: "orders" } },
    status: { phase },
  });

  it("applyBackupChange deletes a backup that no restore reads", async () => {
    fakeWriter.objects = [
      managedOrders,
      {
        ...object("LogicalBackupRDBMS", "orders-manual-1"),
        spec: { clusterRef: { name: "orders" } },
      },
      restore("LogicalRestoreRDBMS", "done", "Completed"),
      restore("LogicalRestoreRDBMS", "failed", "Failed"),
      restore("LogicalRestoreRDBMS", "other", "Pending", "orders-manual-2"),
      restore("LogicalRestoreSearch", "es", "Pending"),
      restore(
        "LogicalRestoreRDBMS",
        "elsewhere",
        "Pending",
        undefined,
        "team-b",
      ),
    ];
    expect(await applyBackupChange(orders, remove())).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([remove()]);
  });

  it.each([
    ["LogicalBackupSearch", "LogicalRestoreSearch"],
    ["LogicalBackupRDBMS", "LogicalRestoreRDBMS"],
  ])(
    "applyBackupChange refuses to delete a %s that a restore reads until the restore ends, and writes nothing",
    async (kind, restoreKind) => {
      fakeWriter.objects = [
        managedOrders,
        restore(restoreKind, "r1", "Pending"),
      ];
      expect(await applyBackupChange(orders, remove(kind))).toEqual({
        ok: false,
        errors: [
          {
            code: "Stale",
            message:
              "Restore r1 reads the backup orders-manual-1. Delete the backup after the restore ends.",
            ref: remove(kind).delete[0],
          },
        ],
      });
      expect(fakeWriter.applied).toEqual([]);
    },
  );

  it("applyBackupChange writes nothing when it cannot read the backups and restores", async () => {
    fakeWriter.readError = new Error("connect ECONNREFUSED");
    for (const change of [backup(), remove()]) {
      expect(await applyBackupChange(orders, change)).toEqual({
        ok: false,
        errors: [{ code: "Unavailable", message: "connect ECONNREFUSED" }],
      });
    }
    expect(fakeWriter.applied).toEqual([]);
  });

  it("applyBackupChange refuses a backup of another cluster and writes nothing", async () => {
    const result = await applyBackupChange(orders, backup("billing"));
    expect(!result.ok && result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
  });

  it("applyBackupChange refuses a claim change and writes nothing", async () => {
    const result = await applyBackupChange(orders, change());
    expect(!result.ok && result.errors[0].code).toBe("Invalid");
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("applyBackupChange, restores", () => {
  const orders = { namespace: "team-a", name: "orders" };
  beforeEach(() => {
    fakeWriter.objects = [managedOrders];
  });
  const core = "core.camunda.io/v1";
  const restore = (
    kind = "LogicalRestoreRDBMS",
    name = "orders-restore-1",
    backup = "orders-manual-1",
  ) => ({
    intent: "Restore orders",
    apply: [
      {
        apiVersion: core,
        kind,
        metadata: { name, namespace: "team-a" },
        spec:
          kind === "PointInTimeRestore"
            ? {
                clusterRef: { name: "orders" },
                timestamp: "2026-11-10T09:30:00Z",
              }
            : {
                backupRef: { name: backup },
                targetClusterRef: { name: "orders" },
              },
      },
    ],
    create: [`${kind}/team-a/${name}` as const],
    directOnly: true,
  });
  const backupOf = (
    kind: string,
    name: string,
    phase: string | undefined,
    cluster = "orders",
  ) => ({
    apiVersion: core,
    kind,
    metadata: { name, namespace: "team-a" },
    spec: { clusterRef: { name: cluster } },
    status: phase === undefined ? {} : { phase },
  });
  const restoreOf = (
    kind: string,
    name: string,
    phase: string,
    cluster = "orders",
    namespace = "team-a",
  ) => ({
    apiVersion: core,
    kind,
    metadata: { name, namespace },
    spec:
      kind === "PointInTimeRestore"
        ? { clusterRef: { name: cluster } }
        : { backupRef: { name: "b" }, targetClusterRef: { name: cluster } },
    status: { phase },
  });
  const refOf = (change: ReturnType<typeof restore>) => ({
    apiVersion: core,
    kind: change.apply[0].kind,
    namespace: "team-a",
    name: change.apply[0].metadata.name,
  });

  it.each([
    ["LogicalRestoreRDBMS", "LogicalBackupRDBMS"],
    ["LogicalRestoreSearch", "LogicalBackupSearch"],
  ])(
    "applyBackupChange writes a %s of a Completed backup of the cluster straight to the cluster, also in Git mode",
    async (kind, backupKind) => {
      fakeWriter.reset("git");
      fakeWriter.objects = [
        managedOrders,
        backupOf(backupKind, "orders-manual-1", "Completed"),
        restoreOf(kind, "done-1", "Completed"),
        restoreOf("PointInTimeRestore", "failed-1", "Failed"),
        restoreOf(kind, "billing-1", "Pending", "billing"),
        restoreOf(kind, "elsewhere-1", "Pending", "orders", "team-b"),
      ];
      expect(await applyBackupChange(orders, restore(kind))).toEqual({
        ok: true,
        mode: "direct",
      });
      expect(fakeWriter.applied).toEqual([restore(kind)]);
    },
  );

  it("applyBackupChange writes a point-in-time restore of the cluster", async () => {
    const change = restore("PointInTimeRestore", "orders-pitr-1");
    expect(await applyBackupChange(orders, change)).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(fakeWriter.applied).toEqual([change]);
  });

  it.each([
    "LogicalRestoreSearch",
    "LogicalRestoreRDBMS",
    "PointInTimeRestore",
  ])(
    "applyBackupChange refuses a restore name that a %s of the namespace has, and writes nothing",
    async (kind) => {
      fakeWriter.objects = [
        managedOrders,
        backupOf("LogicalBackupRDBMS", "orders-manual-1", "Completed"),
        restoreOf(kind, "orders-restore-1", "Completed", "billing"),
      ];
      expect(await applyBackupChange(orders, restore())).toEqual({
        ok: false,
        errors: [
          {
            code: "Stale",
            message: `The ${kind} orders-restore-1 exists already. Pick another name.`,
            ref: {
              apiVersion: core,
              kind,
              namespace: "team-a",
              name: "orders-restore-1",
            },
          },
        ],
      });
      expect(fakeWriter.applied).toEqual([]);
    },
  );

  it.each([
    "LogicalRestoreSearch",
    "LogicalRestoreRDBMS",
    "PointInTimeRestore",
  ])(
    "applyBackupChange refuses a restore while a %s of the cluster has not ended, and writes nothing",
    async (kind) => {
      fakeWriter.objects = [
        managedOrders,
        backupOf("LogicalBackupRDBMS", "orders-manual-1", "Completed"),
        restoreOf(kind, "r0", "Pending"),
      ];
      for (const change of [
        restore(),
        restore("PointInTimeRestore", "orders-pitr-1"),
      ]) {
        expect(await applyBackupChange(orders, change)).toEqual({
          ok: false,
          errors: [
            {
              code: "Stale",
              message:
                "Restore r0 of this cluster has not ended. Start a new restore after it ends.",
              ref: refOf(change),
            },
          ],
        });
      }
      expect(fakeWriter.applied).toEqual([]);
    },
  );

  it.each([
    [[], "Backup orders-manual-1 does not exist."],
    [
      [backupOf("LogicalBackupSearch", "orders-manual-1", "Completed")],
      "Backup orders-manual-1 does not exist.",
    ],
    [
      [backupOf("LogicalBackupRDBMS", "orders-manual-1", "Running")],
      "Backup orders-manual-1 is Running, and a restore reads only a Completed backup.",
    ],
    [
      [backupOf("LogicalBackupRDBMS", "orders-manual-1", undefined)],
      "Backup orders-manual-1 is Pending, and a restore reads only a Completed backup.",
    ],
    [
      [
        {
          ...backupOf("LogicalBackupRDBMS", "orders-manual-1", "Completed"),
          metadata: {
            name: "orders-manual-1",
            namespace: "team-a",
            deletionTimestamp: "2026-11-12T00:00:00Z",
          },
        },
      ],
      "Backup orders-manual-1 is being deleted, so a restore cannot read it.",
    ],
    [
      [
        backupOf(
          "LogicalBackupRDBMS",
          "orders-manual-1",
          "Completed",
          "billing",
        ),
      ],
      "Backup orders-manual-1 is a backup of the cluster billing. A restore writes only into the cluster of its backup.",
    ],
  ])(
    "applyBackupChange refuses a logical restore of a backup that is missing, not Completed, being deleted, or of another cluster: %#",
    async (objects, message) => {
      fakeWriter.objects = [managedOrders, ...objects];
      expect(await applyBackupChange(orders, restore())).toEqual({
        ok: false,
        errors: [{ code: "Stale", message, ref: refOf(restore()) }],
      });
      expect(fakeWriter.applied).toEqual([]);
    },
  );

  it("applyBackupChange writes no restore when it cannot read the backups and restores", async () => {
    fakeWriter.readError = new Error("connect ECONNREFUSED");
    for (const change of [
      restore(),
      restore("PointInTimeRestore", "orders-pitr-1"),
    ]) {
      expect(await applyBackupChange(orders, change)).toEqual({
        ok: false,
        errors: [{ code: "Unavailable", message: "connect ECONNREFUSED" }],
      });
    }
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("applyBackupChange, clusters that the fleet manager does not manage", () => {
  const core = "core.camunda.io/v1";
  const orders = { namespace: "team-a", name: "orders" };
  const backup = {
    apiVersion: core,
    kind: "LogicalBackupRDBMS",
    metadata: { name: "legacy-1", namespace: "team-a" },
    spec: { clusterRef: { name: "orders" } },
    status: { phase: "Completed" },
  };
  const create = (kind: string, spec: object) => ({
    intent: "Write to orders",
    apply: [
      {
        apiVersion: core,
        kind,
        metadata: { name: "new-1", namespace: "team-a" },
        spec,
      },
    ],
    create: [`${kind}/team-a/new-1` as const],
    directOnly: true,
  });
  const clusterRef = { name: "orders" };
  const logical = {
    backupRef: { name: "legacy-1" },
    targetClusterRef: clusterRef,
  };
  const remove = {
    intent: "Delete backup legacy-1",
    apply: [],
    delete: [
      {
        apiVersion: core,
        kind: "LogicalBackupRDBMS",
        namespace: "team-a",
        name: "legacy-1",
      },
    ],
    directOnly: true,
  };
  const writes: [string, Parameters<typeof applyBackupChange>[1]][] = [
    ["a backup", create("LogicalBackupRDBMS", { clusterRef })],
    ["a logical restore", create("LogicalRestoreRDBMS", logical)],
    [
      "a point-in-time restore",
      create("PointInTimeRestore", {
        clusterRef,
        timestamp: "2026-11-10T09:30:00Z",
      }),
    ],
    ["a delete of a backup", remove],
  ];

  it.each(writes)(
    "applyBackupChange refuses %s of a cluster without a claim, and writes nothing",
    async (_, change) => {
      fakeWriter.objects = [ordersCluster, backup];
      expect(await applyBackupChange(orders, change)).toMatchObject({
        ok: false,
        errors: [
          {
            code: "Forbidden",
            message:
              "The fleet manager does not manage the cluster orders. You can read this cluster but not change it here.",
          },
        ],
      });
      expect(fakeWriter.applied).toEqual([]);
    },
  );

  it.each(writes)(
    "applyBackupChange refuses %s of a cluster that does not exist, and writes nothing",
    async (_, change) => {
      fakeWriter.objects = [backup];
      expect(await applyBackupChange(orders, change)).toMatchObject({
        ok: false,
        errors: [
          { code: "Stale", message: "The cluster orders does not exist." },
        ],
      });
      expect(fakeWriter.applied).toEqual([]);
    },
  );

  it("applyBackupChange refuses to delete a backup of another cluster, and writes nothing", async () => {
    fakeWriter.objects = [
      managedOrders,
      { ...backup, spec: { clusterRef: { name: "legacy" } } },
    ];
    expect(await applyBackupChange(orders, remove)).toEqual({
      ok: false,
      errors: [
        {
          code: "Stale",
          message:
            "Backup legacy-1 is a backup of the cluster legacy, not of orders.",
          ref: remove.delete[0],
        },
      ],
    });
    expect(fakeWriter.applied).toEqual([]);
  });
});
