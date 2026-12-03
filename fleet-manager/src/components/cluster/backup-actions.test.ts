import { describe, expect, it } from "vitest";
import {
  type BackupContext,
  backUpNow,
  backupChange,
  backupKindOf,
  backupNameErrors,
  clusterVersionOf,
  deleteBackupChange,
  deleteBlock,
  deleteLines,
  freeName,
  manualBackupName,
  manualWindow,
  pointInTime,
  pointInTimeChange,
  pointInTimeConfirm,
  pointInTimeError,
  pointInTimeWindow,
  restoreBlock,
  restoreChange,
  restoreConfirm,
  restoreKindOf,
  restoreNameOf,
  retentionMs,
  type Suspension,
  suspensionOf,
  timestampOf,
  waitNote,
} from "./backup-actions";
import type {
  BackupRow,
  BackupStorage,
  RestoreInterval,
  ServerUse,
} from "./backups";

const es: BackupStorage = {
  kind: "elasticsearch",
  bucket: { name: "backups", location: "s3://acme-backups" },
  repository: "camunda-backups",
  schedules: [],
};
const rdbms: BackupStorage = {
  kind: "rdbms",
  bucket: { name: "backups", location: "s3://acme-backups" },
  schedules: [],
};

const context = (over: Partial<BackupContext> = {}): BackupContext => ({
  namespace: "team-a",
  cluster: "orders",
  storage: es,
  backupNames: [],
  readingRestores: [],
  restoreNames: [],
  now: "2026-11-10T14:30:05Z",
  ...over,
});

const row = (over: Partial<BackupRow> = {}): BackupRow => ({
  kind: "LogicalBackupElasticsearch",
  name: "orders-manual-1",
  origin: "Manual",
  started: "2026-11-10 14:30 UTC",
  finished: "2026-11-10 14:42 UTC",
  duration: "12m",
  phase: "Completed",
  tone: "ok",
  step: "-",
  version: "8.9.3",
  details: [],
  ...over,
});

describe("backup rules", () => {
  it("the backup kind follows the secondary storage, and none or unknown storage has no kind", () => {
    expect(backupKindOf(es)).toBe("LogicalBackupElasticsearch");
    expect(backupKindOf(rdbms)).toBe("LogicalBackupRDBMS");
    expect(backupKindOf({ kind: "none", schedules: [] })).toBeUndefined();
    expect(
      backupKindOf({
        kind: "unknown",
        bucket: { name: "backups" },
        schedules: [],
      }),
    ).toBeUndefined();
  });

  it("back up now is disabled when the SearchConfig of the cluster does not exist", () => {
    expect(
      backUpNow(
        context({
          storage: {
            kind: "elasticsearch",
            missing: "SearchConfig orders-es",
            bucket: { name: "backups" },
            schedules: [],
          },
        }),
      ),
    ).toEqual({
      disabled:
        "The SearchConfig orders-es does not exist. An Elasticsearch backup needs it.",
    });
  });

  it("back up now is disabled when the DatabaseConfig of the cluster does not exist", () => {
    expect(
      backUpNow(
        context({
          storage: {
            kind: "rdbms",
            missing: "DatabaseConfig orders-db",
            bucket: { name: "backups" },
            schedules: [],
          },
        }),
      ),
    ).toEqual({
      disabled:
        "The DatabaseConfig orders-db does not exist. A PostgreSQL backup needs it.",
    });
  });

  it("the manual name is the cluster, manual, and the UTC date and time", () => {
    expect(manualBackupName("orders", "2026-11-10T14:30:05Z")).toBe(
      "orders-manual-20261110-143005",
    );
    expect(manualBackupName("orders", "2026-11-10T23:59:59.999+02:00")).toBe(
      "orders-manual-20261110-215959",
    );
  });

  it("a name must be set, a DNS subdomain, and not taken in the namespace", () => {
    expect(backupNameErrors("", [])).toEqual(["Enter a name"]);
    expect(backupNameErrors("Orders_1", [])).toEqual([
      "Use only lowercase letters, digits, '-', and '.'. Start and end with a letter or a digit.",
    ]);
    expect(backupNameErrors("orders-1", ["orders-1"])).toEqual([
      "A backup named orders-1 exists. Choose another name.",
    ]);
    expect(backupNameErrors("orders-1", ["orders-2"])).toEqual([]);
  });

  it("a cluster is suspended by spec.suspend or by a suspension hold annotation, and a hold comes first", () => {
    const hold = { "suspension-hold.camunda.io/restore": "r1" };
    expect(suspensionOf({ spec: { suspend: true } })).toBe("requested");
    expect(
      suspensionOf({
        spec: { suspend: false },
        metadata: { annotations: hold },
      }),
    ).toBe("held");
    expect(
      suspensionOf({
        spec: { suspend: true },
        metadata: { annotations: hold },
      }),
    ).toBe("held");
    expect(
      suspensionOf({
        spec: {},
        metadata: { annotations: { "camunda.io/other": "x" } },
      }),
    ).toBeUndefined();
    expect(suspensionOf({})).toBeUndefined();
  });

  it("a cluster is suspended, as CamundaCluster.Suspended of api/v1 says, while Ready reports StorageAlreadyAttached or WaitingForHandover", () => {
    const ready = (type: string, reason: string) => ({
      status: { conditions: [{ type, reason }] },
    });
    expect(suspensionOf(ready("Ready", "StorageAlreadyAttached"))).toBe(
      "StorageAlreadyAttached",
    );
    expect(suspensionOf(ready("Ready", "WaitingForHandover"))).toBe(
      "WaitingForHandover",
    );
    expect(
      suspensionOf(ready("Ready", "VersionDowngradeRefused")),
    ).toBeUndefined();
    expect(
      suspensionOf(ready("Progressing", "StorageAlreadyAttached")),
    ).toBeUndefined();
  });

  it.each([
    [
      "requested",
      "The cluster is suspended. A backup waits until it runs again, so resume the cluster first.",
    ],
    [
      "held",
      "A suspension hold keeps the cluster suspended, and a backup waits until the cluster runs again. A failed restore keeps its hold until you delete that restore.",
    ],
    [
      "StorageAlreadyAttached",
      "Another cluster holds the secondary storage of this cluster, so the operator keeps this cluster suspended, and a backup waits until it runs again. Give this cluster storage of its own, or delete the cluster that holds the storage.",
    ],
    [
      "WaitingForHandover",
      "Something else still writes the secondary storage of this cluster, so the operator keeps this cluster suspended, and a backup waits until it runs again. Wait, or remove what the Ready condition of the cluster names.",
    ],
  ] as const)(
    "back up now on a cluster suspended as %s gives the remedy of that case",
    (suspension, reason) => {
      expect(backUpNow(context({ suspension }))).toEqual({ disabled: reason });
    },
  );

  it("back up now is disabled without backup storage, without a storage contract, and on a suspended cluster", () => {
    expect(
      backUpNow(context({ storage: { kind: "none", schedules: [] } })),
    ).toEqual({ disabled: "This cluster has no backup storage." });
    expect(
      backUpNow(
        context({
          storage: {
            kind: "unknown",
            bucket: { name: "backups" },
            schedules: [],
          },
        }),
      ),
    ).toEqual({
      disabled:
        "The cluster names no storage contract in spec.storage, so the kind of backup is not known.",
    });
    const suspended = {
      disabled:
        "The cluster is suspended. A backup waits until it runs again, so resume the cluster first.",
    };
    expect(backUpNow(context({ suspension: "requested" }))).toEqual(suspended);
    expect(
      backUpNow(
        context({
          suspension: "requested",
          running: { what: "Backup", name: "nightly-1" },
        }),
      ),
    ).toEqual(suspended);
  });

  it("back up now stays enabled with a wait note while a backup or a restore runs", () => {
    expect(backUpNow(context())).toEqual({
      kind: "LogicalBackupElasticsearch",
    });
    expect(
      backUpNow(context({ running: { what: "Backup", name: "nightly-1" } })),
    ).toEqual({
      kind: "LogicalBackupElasticsearch",
      waits: "Backup nightly-1 is running. The new backup waits until it ends.",
    });
    expect(
      backUpNow(
        context({
          storage: rdbms,
          suspension: "held",
          running: { what: "Restore", name: "r1" },
        }),
      ),
    ).toEqual({
      kind: "LogicalBackupRDBMS",
      waits: "Restore r1 is running. The new backup waits until it ends.",
    });
  });

  it("the wait note names the running operation, and nothing runs without one", () => {
    expect(waitNote({ what: "Restore", name: "r1" }, "backup")).toBe(
      "Restore r1 is running. The new backup waits until it ends.",
    );
    expect(waitNote({ what: "Backup", name: "b1" }, "restore")).toBe(
      "Backup b1 is running. The new restore waits until it ends.",
    );
    expect(waitNote(undefined, "backup")).toBeUndefined();
  });

  it("back up now writes one new backup of the kind of the storage, with the cluster reference, straight to the cluster", () => {
    expect(
      backupChange(
        context(),
        "LogicalBackupElasticsearch",
        "orders-manual-20261110-143005",
      ),
    ).toEqual({
      intent: "Back up orders",
      apply: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "LogicalBackupElasticsearch",
          metadata: {
            name: "orders-manual-20261110-143005",
            namespace: "team-a",
          },
          spec: { clusterRef: { name: "orders" } },
        },
      ],
      create: [
        "LogicalBackupElasticsearch/team-a/orders-manual-20261110-143005",
      ],
      directOnly: true,
    });
    expect(
      backupChange(context({ storage: rdbms }), "LogicalBackupRDBMS", "b1"),
    ).toEqual({
      intent: "Back up orders",
      apply: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "LogicalBackupRDBMS",
          metadata: { name: "b1", namespace: "team-a" },
          spec: { clusterRef: { name: "orders" } },
        },
      ],
      create: ["LogicalBackupRDBMS/team-a/b1"],
      directOnly: true,
    });
  });

  it("delete writes one delete of the backup, straight to the cluster", () => {
    expect(
      deleteBackupChange("team-a", row({ kind: "LogicalBackupRDBMS" })),
    ).toEqual({
      intent: "Delete backup orders-manual-1",
      apply: [],
      delete: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "LogicalBackupRDBMS",
          namespace: "team-a",
          name: "orders-manual-1",
        },
      ],
      directOnly: true,
    });
  });

  it("delete carries the UID of the row, so it deletes only the backup that the page showed", () => {
    expect(deleteBackupChange("team-a", row({ uid: "u-1" }))).toMatchObject({
      delete: [{ kind: "LogicalBackupElasticsearch", name: "orders-manual-1" }],
      uids: { "LogicalBackupElasticsearch/team-a/orders-manual-1": "u-1" },
    });
  });

  it("the delete confirm names the artifacts of each kind, and a scheduled backup says what its schedule keeps", () => {
    expect(deleteLines(row())).toEqual({
      goes: [
        "Backup orders-manual-1, with its Elasticsearch snapshots and its Zeebe partition backup in the bucket.",
      ],
      stays: [],
    });
    expect(deleteLines(row({ kind: "LogicalBackupRDBMS" }))).toEqual({
      goes: ["Backup orders-manual-1, with its database dump in the bucket."],
      stays: [
        "The Zeebe backups. Zeebe removes them after the retention window of the cluster.",
      ],
    });
    expect(
      deleteLines(row({ kind: "LogicalBackupRDBMS", origin: "Scheduled" })),
    ).toEqual({
      goes: ["Backup orders-manual-1, with its database dump in the bucket."],
      stays: [
        "The Zeebe backups. Zeebe removes them after the retention window of the cluster.",
        "The other backups of the schedule. The schedule deletes the oldest of them beyond the counts it keeps.",
      ],
    });
  });
  const OFF = "Changes are off: the fleet manager could not read its settings.";

  it("back up now and delete are off with the reason of the page when the page cannot write", () => {
    expect(backUpNow(context({ changesOff: OFF }))).toEqual({ disabled: OFF });
    expect(deleteBlock(context({ changesOff: OFF }), row())).toBe(OFF);
  });

  it("delete is off while a restore that is not final reads the backup", () => {
    const reading = context({
      readingRestores: [
        {
          name: "r1",
          kind: "LogicalBackupElasticsearch",
          backup: "orders-manual-1",
        },
      ],
    });
    expect(deleteBlock(reading, row())).toBe(
      "Restore r1 reads this backup. Delete the backup after the restore ends.",
    );
    expect(deleteBlock(reading, row({ name: "orders-manual-2" }))).toBe(
      undefined,
    );
    expect(deleteBlock(reading, row({ kind: "LogicalBackupRDBMS" }))).toBe(
      undefined,
    );
    expect(deleteBlock(context(), row())).toBeUndefined();
  });

  it("the wait note names a backup that ended as ResumeFailed and holds the cluster", () => {
    const held = {
      what: "Backup" as const,
      name: "b1",
      resumeFailed: true as const,
    };
    expect(waitNote(held, "backup")).toBe(
      "Backup b1 ended as ResumeFailed and still holds the cluster. The new backup waits until you delete that backup.",
    );
    expect(backUpNow(context({ running: held })).waits).toBe(
      waitNote(held, "backup"),
    );
  });

  it("the delete confirm of a backup that runs says that the run stops", () => {
    expect(deleteLines(row({ phase: "Pending" })).goes).toEqual([
      "Backup orders-manual-1, with its Elasticsearch snapshots and its Zeebe partition backup in the bucket.",
      "The run of the backup. If it paused exporting on the cluster, exporting resumes.",
    ]);
    expect(
      deleteLines(row({ kind: "LogicalBackupRDBMS", phase: "Running" })).goes,
    ).toEqual([
      "Backup orders-manual-1, with its database dump in the bucket.",
      "The run of the backup, with its dump Job.",
    ]);
    expect(deleteLines(row({ phase: "Failed" })).goes).toHaveLength(1);
  });
});

describe("restore rules", () => {
  const NOW = "2026-11-10T14:30:05Z";
  const ago = (days: number) =>
    new Date(Date.parse(NOW) - days * 86_400_000).toISOString();
  const OFF = "Changes are off: the fleet manager could not read its settings.";

  it("the restore kind follows the backup kind", () => {
    expect(restoreKindOf("LogicalBackupElasticsearch")).toBe(
      "LogicalRestoreElasticsearch",
    );
    expect(restoreKindOf("LogicalBackupRDBMS")).toBe("LogicalRestoreRDBMS");
  });

  it("the cluster version is the reported one, else the version of the merged spec", () => {
    expect(
      clusterVersionOf(
        { status: { management: { version: "8.9.2" } } },
        { version: "8.9.4" },
      ),
    ).toBe("8.9.2");
    expect(clusterVersionOf({ status: {} }, { version: "8.9.4" })).toBe(
      "8.9.4",
    );
    expect(
      clusterVersionOf({ status: { management: { version: "" } } }, {}),
    ).toBeUndefined();
  });

  it("a backup of either kind restores when it recorded an x.y.z version, whatever version the cluster has", () => {
    for (const [kind, storage] of [
      ["LogicalBackupElasticsearch", es],
      ["LogicalBackupRDBMS", rdbms],
    ] as const) {
      for (const clusterVersion of [
        "8.8.9",
        "8.9.0",
        "8.10.2",
        "8.11.0",
        "9.9.4",
        "latest",
        undefined,
      ]) {
        const c = context({ storage, clusterVersion });
        expect(
          restoreBlock(c, row({ kind, version: "8.9.4" })),
        ).toBeUndefined();
        for (const version of ["-", "8.9"]) {
          expect(restoreBlock(c, row({ kind, version }))).toBe(
            "Backup orders-manual-1 recorded no Camunda version, so it cannot be restored.",
          );
        }
      }
    }
  });

  it("restore is off when the page cannot write and while a restore of the cluster has not ended", () => {
    expect(restoreBlock(context({ changesOff: OFF }), row())).toBe(OFF);
    expect(restoreBlock(context({ restoring: "r1" }), row())).toBe(
      "Restore r1 of this cluster has not ended. Start a new restore after it ends.",
    );
  });

  it("a restore name skips the names that are taken", () => {
    const base = "orders-restore-20261110-143005";
    expect(freeName(base, [])).toBe(base);
    expect(freeName(base, [base])).toBe(`${base}-2`);
    expect(freeName(base, [base, `${base}-2`, `${base}-4`])).toBe(`${base}-3`);
    expect(restoreNameOf(context({ restoreNames: [base] }), "restore")).toBe(
      `${base}-2`,
    );
    expect(restoreNameOf(context(), "pitr")).toBe(
      "orders-pitr-20261110-143005",
    );
  });

  it("a restore writes the exact logical restore of the backup kind, straight to the cluster", () => {
    expect(restoreChange(context(), row(), "r1")).toEqual({
      intent: "Restore orders from backup orders-manual-1",
      apply: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "LogicalRestoreElasticsearch",
          metadata: { name: "r1", namespace: "team-a" },
          spec: {
            backupRef: { name: "orders-manual-1" },
            targetClusterRef: { name: "orders" },
          },
        },
      ],
      create: ["LogicalRestoreElasticsearch/team-a/r1"],
      directOnly: true,
    });
    expect(
      restoreChange(context(), row({ kind: "LogicalBackupRDBMS" }), "r2"),
    ).toEqual({
      intent: "Restore orders from backup orders-manual-1",
      apply: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "LogicalRestoreRDBMS",
          metadata: { name: "r2", namespace: "team-a" },
          spec: {
            backupRef: { name: "orders-manual-1" },
            targetClusterRef: { name: "orders" },
          },
        },
      ],
      create: ["LogicalRestoreRDBMS/team-a/r2"],
      directOnly: true,
    });
  });

  it("the retention window reads days and time and refuses weeks", () => {
    expect(retentionMs("P7D")).toBe(604_800_000);
    expect(retentionMs("PT12H")).toBe(43_200_000);
    expect(retentionMs("P1DT1H30M15.5S")).toBe(
      86_400_000 + 3_600_000 + 1_800_000 + 15_500,
    );
    for (const window of ["P1W", "P1M", "P", "PT", "7d", ""]) {
      expect(retentionMs(window)).toBeUndefined();
    }
  });

  it("the point-in-time window is the archive cut to the Zeebe window and to now", () => {
    const archive: RestoreInterval[] = [
      { from: ago(10), to: ago(8) },
      { from: ago(9), to: ago(6) },
      { from: ago(5), to: ago(2) },
      { from: ago(1) },
    ];
    expect(pointInTimeWindow(archive, "P7D", NOW)).toEqual({
      intervals: [
        { from: ago(7), to: ago(6) },
        { from: ago(5), to: ago(2) },
        { from: ago(1) },
      ],
    });
    expect(pointInTimeWindow(archive, undefined, NOW)).toEqual(
      pointInTimeWindow(archive, "P7D", NOW),
    );
    expect(pointInTimeWindow([{ from: ago(1) }], "PT12H", NOW)).toEqual({
      intervals: [{ from: ago(0.5) }],
    });
  });

  it("an interval that ends at now keeps its end, which no point reaches", () => {
    const window = pointInTimeWindow([{ from: ago(1), to: NOW }], "P7D", NOW);
    expect(window).toEqual({
      intervals: [{ from: ago(1), to: NOW }],
    });
    const intervals = "intervals" in window ? window.intervals : [];
    expect(pointInTimeError(NOW, intervals, NOW)).toBe(
      "Choose a point inside the restore window.",
    );
  });

  it("the point-in-time window is unavailable without a restore point, outside the Zeebe window, and with a window the fleet manager cannot read", () => {
    expect(pointInTimeWindow([], "P7D", NOW)).toEqual({
      unavailable: "The archive has no restore point yet.",
    });
    expect(
      pointInTimeWindow([{ from: ago(10), to: ago(8) }], "P7D", NOW),
    ).toEqual({
      unavailable:
        "No point is inside both the archive window and the P7D in which Zeebe keeps its backups.",
    });
    expect(pointInTimeWindow([{ from: ago(1) }], "P1W", NOW)).toEqual({
      unavailable:
        "The cluster keeps its Zeebe backups for P1W, which the fleet manager cannot read, so it cannot offer a point.",
    });
  });

  it("a point must be a time, in the past, and inside an interval", () => {
    const intervals: RestoreInterval[] = [
      { from: ago(5), to: ago(2) },
      { from: ago(1) },
    ];
    const error = (at: string | undefined) =>
      pointInTimeError(at, intervals, NOW);
    expect(error(undefined)).toBe("Enter a date and time.");
    expect(error(ago(5))).toBeUndefined();
    expect(error(ago(3))).toBeUndefined();
    expect(error(NOW)).toBeUndefined();
    const outside = "Choose a point inside the restore window.";
    expect(error(ago(2))).toBe(outside);
    expect(error(ago(1.5))).toBe(outside);
    expect(error(ago(6))).toBe(outside);
    expect(error("2026-11-10T14:30:06Z")).toBe("Choose a point in the past.");
  });

  it("the time of the field is read as UTC to the second", () => {
    expect(timestampOf("2026-11-10T09:30")).toBe("2026-11-10T09:30:00Z");
    expect(timestampOf("2026-11-10T09:30:15")).toBe("2026-11-10T09:30:15Z");
    expect(timestampOf("")).toBeUndefined();
    expect(timestampOf("tomorrow")).toBeUndefined();
  });

  it("a point-in-time restore writes the exact PointInTimeRestore, straight to the cluster", () => {
    expect(pointInTimeChange(context(), "p1", "2026-11-10T09:30:00Z")).toEqual({
      intent: "Restore orders to 2026-11-10T09:30:00Z",
      apply: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "PointInTimeRestore",
          metadata: { name: "p1", namespace: "team-a" },
          spec: {
            clusterRef: { name: "orders" },
            timestamp: "2026-11-10T09:30:00Z",
          },
        },
      ],
      create: ["PointInTimeRestore/team-a/p1"],
      directOnly: true,
    });
  });

  const archived = (
    window?: RestoreInterval[],
    serverUse: ServerUse = { state: "dedicated" },
  ): BackupStorage => ({
    ...rdbms,
    database: {
      serverConfig: "orders-pg",
      serverUse,
      archive: {
        server: "orders-db",
        state: { tone: "ok", label: "Archiving" },
        ...(window ? { window } : {}),
      },
    },
  });

  it("with recovery by the operator, point in time is offered with the archive window", () => {
    expect(pointInTime(context())).toBeUndefined();
    expect(pointInTime(context({ storage: rdbms }))).toBeUndefined();
    expect(pointInTime(context({ storage: archived() }))).toBeUndefined();
    expect(
      pointInTime(context({ storage: archived([{ from: ago(1) }]) })),
    ).toEqual({ intervals: [{ from: ago(1) }] });
  });

  it("an archive window that ends before now refuses a point at or after its end", () => {
    const state = pointInTime(
      context({ storage: archived([{ from: ago(3), to: ago(1) }]) }),
    );
    expect(state).toEqual({ intervals: [{ from: ago(3), to: ago(1) }] });
    const intervals = state && "intervals" in state ? state.intervals : [];
    const outside = "Choose a point inside the restore window.";
    expect(pointInTimeError(ago(2), intervals, NOW)).toBeUndefined();
    expect(pointInTimeError(ago(1), intervals, NOW)).toBe(outside);
    expect(pointInTimeError(ago(0.5), intervals, NOW)).toBe(outside);
  });

  it("point in time is off when the page cannot write, while a restore has not ended, and without a point", () => {
    const storage = archived([{ from: ago(1) }]);
    expect(pointInTime(context({ storage, changesOff: OFF }))).toEqual({
      disabled: OFF,
    });
    expect(pointInTime(context({ storage, restoring: "r1" }))).toEqual({
      disabled:
        "Restore r1 of this cluster has not ended. Start a new restore after it ends.",
    });
    expect(
      pointInTime(context({ storage: archived([]), retentionWindow: "P7D" })),
    ).toEqual({ disabled: "The archive has no restore point yet." });
  });
  const manual = (
    pitr: {
      enabled: boolean;
      recovery?: string;
      retentionDays?: number;
    },
    serverUse: ServerUse = { state: "dedicated" },
  ): BackupStorage => ({
    ...rdbms,
    database: {
      serverConfig: "orders-pg",
      endpoint: "orders-pg.example.com:5432",
      pitr,
      serverUse,
    },
  });
  const ROLLED = { serverConfig: "orders-pg" };
  const NO_PITR =
    "DatabaseServerConfig orders-pg does not declare point-in-time recovery, so the operator cannot restore the cluster to a point. When the database server archives its write-ahead log, set spec.pitr.enabled to true.";

  it("after a manual rollback the window reaches back to the later of the retention period and the Zeebe window", () => {
    expect(manualWindow(3, "P7D", NOW)).toEqual({
      intervals: [{ from: ago(3) }],
    });
    expect(manualWindow(30, undefined, NOW)).toEqual({
      intervals: [{ from: ago(7) }],
    });
    expect(manualWindow(30, "PT12H", NOW)).toEqual({
      intervals: [{ from: ago(0.5) }],
    });
  });

  it("the window after a manual rollback is unavailable with a window the fleet manager cannot read and with no retention days", () => {
    expect(manualWindow(3, "P1W", NOW)).toEqual({
      unavailable:
        "The cluster keeps its Zeebe backups for P1W, which the fleet manager cannot read, so it cannot offer a point.",
    });
    expect(manualWindow(0, "P7D", NOW)).toEqual({
      unavailable:
        "spec.pitr.retentionPeriodDays of the DatabaseServerConfig is 0, so no point can be offered.",
    });
  });

  it("after a manual rollback a point must be in the past and inside both bounds", () => {
    const window = manualWindow(3, "P7D", NOW);
    const intervals = "intervals" in window ? window.intervals : [];
    expect(pointInTimeError(ago(1), intervals, NOW)).toBeUndefined();
    expect(pointInTimeError(ago(4), intervals, NOW)).toBe(
      "Choose a point inside the restore window.",
    );
    expect(pointInTimeError(ago(8), intervals, NOW)).toBe(
      "Choose a point inside the restore window.",
    );
    expect(pointInTimeError("2026-11-10T14:30:06Z", intervals, NOW)).toBe(
      "Choose a point in the past.",
    );
  });

  it("point in time is offered when the admin rolls the server back, and names the DatabaseServerConfig", () => {
    expect(
      pointInTime(
        context({
          storage: manual({
            enabled: true,
            recovery: "external",
            retentionDays: 3,
          }),
        }),
      ),
    ).toEqual({ intervals: [{ from: ago(3) }], manual: ROLLED });
  });

  it("a recovery that is not set is a manual rollback", () => {
    expect(
      pointInTime(
        context({ storage: manual({ enabled: true, retentionDays: 3 }) }),
      ),
    ).toEqual({ intervals: [{ from: ago(3) }], manual: ROLLED });
  });

  it("point in time is off when the DatabaseServerConfig does not enable point-in-time recovery, with or without a pitr block", () => {
    expect(
      pointInTime(
        context({ storage: manual({ enabled: false, recovery: "external" }) }),
      ),
    ).toEqual({ disabled: NO_PITR });
    expect(
      pointInTime(context({ storage: manual({ enabled: false }) })),
    ).toEqual({ disabled: NO_PITR });
  });

  it("point in time is not offered with recovery by the operator but no archive window, nor without a DatabaseServerConfig", () => {
    expect(
      pointInTime(
        context({
          storage: manual({
            enabled: true,
            recovery: "operator",
            retentionDays: 3,
          }),
        }),
      ),
    ).toBeUndefined();
    expect(
      pointInTime(
        context({
          storage: {
            ...rdbms,
            database: { missing: "DatabaseServerConfig orders-pg" },
          },
        }),
      ),
    ).toBeUndefined();
  });

  it("point in time after a manual rollback is off when the page cannot write, while a restore has not ended, and without a point", () => {
    const storage = manual({
      enabled: true,
      recovery: "external",
      retentionDays: 3,
    });
    expect(pointInTime(context({ storage, changesOff: OFF }))).toEqual({
      disabled: OFF,
    });
    expect(pointInTime(context({ storage, restoring: "r1" }))).toEqual({
      disabled:
        "Restore r1 of this cluster has not ended. Start a new restore after it ends.",
    });
    expect(pointInTime(context({ storage, retentionWindow: "P1W" }))).toEqual({
      disabled:
        "The cluster keeps its Zeebe backups for P1W, which the fleet manager cannot read, so it cannot offer a point.",
    });
    expect(
      pointInTime(
        context({ storage: manual({ enabled: true, recovery: "external" }) }),
      ),
    ).toEqual({
      disabled:
        "spec.pitr.retentionPeriodDays of the DatabaseServerConfig is 0, so no point can be offered.",
    });
  });

  const UNHELD =
    "No Database resource holds the database orders-db of this cluster on its server. The operator restores to a point in time only a database that a Database resource holds.";
  const SHARED_SERVER =
    "Database team-b/payments-db also uses the server of this cluster. A rollback of the server rolls that database back too.";
  const UNPROBED =
    "DatabaseServerConfig orders-pg has not published the identity of its server for its current spec yet, so the fleet manager cannot tell which databases the server holds.";
  const UNPLACED =
    "Database team-b/payments-db does not report Ready, so the fleet manager cannot tell which server it uses.";
  const UNREAD =
    "The fleet manager has no current read of the Database, DatabaseConfig, or DatabaseServerConfig resources, so it cannot tell which databases the server holds.";

  it.each<[string, (use: ServerUse) => BackupStorage]>([
    ["recovery by the operator", (use) => archived([{ from: ago(1) }], use)],
    [
      "a manual rollback",
      (use) =>
        manual({ enabled: true, recovery: "external", retentionDays: 3 }, use),
    ],
  ])(
    "with %s, point in time is off unless one Database resource on the server holds the database of the cluster",
    (_, storage) => {
      const off = (use: ServerUse) =>
        pointInTime(context({ storage: storage(use) }));
      expect(off({ state: "dedicated" })).toEqual(
        expect.objectContaining({ intervals: expect.any(Array) }),
      );
      expect(off({ state: "unheld", database: "orders-db" })).toEqual({
        disabled: UNHELD,
      });
      expect(off({ state: "shared", other: "team-b/payments-db" })).toEqual({
        disabled: SHARED_SERVER,
      });
      expect(off({ state: "unprobed" })).toEqual({ disabled: UNPROBED });
      expect(
        off({ state: "unplaced", database: "team-b/payments-db" }),
      ).toEqual({ disabled: UNPLACED });
      expect(off({ state: "unread" })).toEqual({ disabled: UNREAD });
    },
  );
});

describe("restore confirm", () => {
  const dump = row({ kind: "LogicalBackupRDBMS", name: "nightly-1" });
  const snapshot = row({ name: "nightly-1" });
  const text = (confirm: { lead: string; lines: string[] }) =>
    [confirm.lead, ...confirm.lines].join("\n");

  it.each([
    ["Elasticsearch", snapshot],
    ["PostgreSQL", dump],
  ])(
    "a restore of a %s backup says that everything after the backup is lost",
    (_, backup) => {
      expect(restoreConfirm(context(), backup).lead).toBe(
        "The cluster goes back to backup nightly-1. Everything that it wrote after that backup is lost.",
      );
    },
  );

  it("an Elasticsearch restore says that it deletes the indices and the broker volumes", () => {
    expect(text(restoreConfirm(context(), snapshot))).toContain(
      "The restore deletes the Camunda indices in Elasticsearch and restores the snapshots of the backup. It also deletes the broker volumes and creates them again from the Zeebe data of the backup.",
    );
  });

  it("a PostgreSQL restore says that it writes over the database and deletes the broker volumes", () => {
    expect(text(restoreConfirm(context(), dump))).toContain(
      "The restore drops the tables in the database of the cluster and restores the tables of the backup with pg_restore. It also deletes the broker volumes and creates them again from the Zeebe data of the backup.",
    );
  });

  it.each([
    ["Elasticsearch", snapshot, "the Camunda indices and the broker volumes"],
    ["PostgreSQL", dump, "the database and the broker volumes"],
  ])(
    "a %s restore says that a failure can leave no usable data, and names the remedy",
    (_, backup, what) => {
      expect(restoreConfirm(context(), backup).lines).toContain(
        `If the restore fails, ${what} can be empty or half written. Then the cluster has no usable data, and it stays suspended. Do not resume it. Correct the cause and restore again, as "When the cluster starts again" in the Operations guide shows.`,
      );
    },
  );

  it("the restore confirm names both versions and the version that the restore sets", () => {
    expect(
      restoreConfirm(context({ clusterVersion: "8.10.1" }), dump).lines[0],
    ).toBe(
      "Backup nightly-1 has Camunda 8.9.3. The cluster has 8.10.1. The restore sets the cluster to 8.9.3.",
    );
    expect(restoreConfirm(context(), dump).lines[0]).toBe(
      "Backup nightly-1 has Camunda 8.9.3. The cluster reports no Camunda version yet. The restore sets the cluster to 8.9.3.",
    );
  });

  it("a point-in-time restore says that everything after the point is lost", () => {
    expect(pointInTimeConfirm(context(), "2026-11-09 09:30:15 UTC").lead).toBe(
      "The cluster goes back to 2026-11-09 09:30:15 UTC. Everything that it wrote after that time is lost.",
    );
  });

  it("a point-in-time restore says that it rolls the database back and deletes the broker volumes", () => {
    expect(
      pointInTimeConfirm(context(), "2026-11-09 09:30:15 UTC").lines,
    ).toContain(
      "The database server rolls back to that time. The restore also deletes the broker volumes and creates them again from the Zeebe backup that covers the point.",
    );
  });

  it("a point-in-time restore says that a failure can leave no usable data, and names the remedy", () => {
    const { lines } = pointInTimeConfirm(context(), "2026-11-09 09:30:15 UTC");
    expect(lines).toContain(
      "If no Zeebe backup covers the point, the restore fails after it erased the broker volumes.",
    );
    expect(lines).toContain(
      'If the restore fails, the broker volumes can be empty or half written. Then the cluster has no usable data, and it stays suspended. Do not resume it. Correct the cause and restore again, as "When the cluster starts again" in the Operations guide shows.',
    );
  });

  const STARTS =
    "The restore suspends the cluster while it runs, and starts it again when it completes.";
  const OWNER =
    "The cluster is suspended now. If its owner suspended it, it stays suspended after the restore, and the owner resumes it.";
  const OTHER =
    "Something else keeps the cluster suspended now. It stays suspended after the restore until that suspension ends.";

  const AT = "2026-11-09 09:30:15 UTC";
  const ROLL =
    "The operator does not roll the database server back. Suspend the cluster, so that it writes nothing more to the database. Then roll the server back to this time before you confirm.";
  const OTHERS =
    "A rollback also undoes a database on the server that no Database resource describes. Roll back only a server that holds no such database.";
  const STAYS =
    "A cluster that you suspend for the rollback stays suspended after the restore. Resume it when the restore is Completed.";
  const HOST =
    "If the provider creates a new instance for the rollback, for example Amazon RDS, set host on DatabaseServerConfig orders-pg to the new instance first.";
  const READS =
    "The restore reads the database as it stands. It deletes the broker volumes and creates them again from the Zeebe backup that covers the point.";
  const NO_ZEEBE =
    "If no Zeebe backup covers the point, the restore fails after it erased the broker volumes.";
  const BROKEN =
    'If the restore fails, the broker volumes can be empty or half written. Then the cluster has no usable data, and it stays suspended. Do not resume it. Correct the cause and restore again, as "When the cluster starts again" in the Operations guide shows.';

  it("after a manual rollback the confirm says to roll the server back first and names the host of a new instance", () => {
    const confirm = pointInTimeConfirm(context(), AT, {
      serverConfig: "orders-pg",
    });
    expect(confirm.lead).toBe(
      "The cluster goes back to 2026-11-09 09:30:15 UTC. Everything that it wrote after that time is lost.",
    );
    expect(confirm.lines).toEqual([
      ROLL,
      OTHERS,
      HOST,
      READS,
      STAYS,
      NO_ZEEBE,
      BROKEN,
    ]);
  });

  it("after a manual rollback on a suspended cluster the confirm does not ask to suspend it", () => {
    const { lines } = pointInTimeConfirm(
      context({ suspension: "requested" }),
      AT,
      { serverConfig: "orders-pg" },
    );
    expect(lines[0]).toBe(
      "The operator does not roll the database server back. Roll it back to this time before you confirm.",
    );
  });

  it("with recovery by the operator the confirm names no manual rollback", () => {
    const { lines } = pointInTimeConfirm(context(), AT);
    for (const line of [ROLL, OTHERS, HOST, READS, STAYS])
      expect(lines).not.toContain(line);
  });

  it.each<[string, Suspension | undefined, string]>([
    ["a running cluster", undefined, STARTS],
    ["a cluster that its owner suspended", "requested", OWNER],
    ["a cluster under a suspension hold", "held", OTHER],
    [
      "a cluster whose storage another cluster holds",
      "StorageAlreadyAttached",
      OTHER,
    ],
    ["a cluster that waits for a handover", "WaitingForHandover", OTHER],
  ])("each confirm says whether %s starts again", (_, suspension, line) => {
    const c = context(suspension ? { suspension } : {});
    for (const confirm of [
      restoreConfirm(c, snapshot),
      restoreConfirm(c, dump),
      pointInTimeConfirm(c, "2026-11-09 09:30:15 UTC"),
      // On a running cluster, the admin suspends it for a manual rollback.
      ...(suspension
        ? [
            pointInTimeConfirm(c, "2026-11-09 09:30:15 UTC", {
              serverConfig: "orders-pg",
            }),
          ]
        : []),
    ]) {
      expect(confirm.lines).toContain(line);
      for (const other of [STARTS, OWNER, OTHER].filter((l) => l !== line)) {
        expect(confirm.lines).not.toContain(other);
      }
    }
  });
});
