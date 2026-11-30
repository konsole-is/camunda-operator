import { createHash } from "node:crypto";
import { describe, expect, it } from "vitest";
import type { KindName, Resource } from "@/lib/k8s/kinds";
import { BACKUP_SCHEDULE_LABEL } from "@/lib/labels";
import {
  type BackupObject,
  type BackupStorageInput,
  type RestoreObject,
  backupRowsOf,
  newestBackupRowOf,
  archiveLocation,
  backupStorageOf,
  bucketLocation,
  duration,
  restoreRowsOf,
} from "./backups";

const now = "2026-10-18T12:00:00Z";
const cluster = { metadata: { namespace: "team-a", name: "orders" } };

type Over = {
  created?: string;
  labels?: Record<string, string>;
  cluster?: string;
  uid?: string;
};

function backupOf(
  kind: BackupObject["kind"],
  name: string,
  status: object,
  over: Over,
): BackupObject {
  return {
    kind,
    metadata: {
      namespace: "team-a",
      name,
      creationTimestamp: over.created,
      labels: over.labels,
      uid: over.uid,
    },
    spec: { clusterRef: { name: over.cluster ?? "orders" } },
    status,
  } as unknown as BackupObject;
}

function esBackup(name: string, status: object, over: Over = {}) {
  return backupOf("LogicalBackupElasticsearch", name, status, over);
}

function rdbmsBackup(name: string, status: object, over: Over = {}) {
  return backupOf("LogicalBackupRDBMS", name, status, over);
}

function restore(
  kind: RestoreObject["kind"],
  name: string,
  phase: string | undefined,
  over: Over & { backup?: string; timestamp?: string } = {},
): RestoreObject {
  const ref = { name: over.cluster ?? "orders" };
  return {
    kind,
    metadata: {
      namespace: "team-a",
      name,
      creationTimestamp: over.created,
    },
    spec:
      kind === "PointInTimeRestore"
        ? { clusterRef: ref, timestamp: over.timestamp }
        : { targetClusterRef: ref, backupRef: { name: over.backup ?? "b" } },
    status: phase === undefined ? {} : { phase },
  } as unknown as RestoreObject;
}

describe("duration", () => {
  it.each([
    ["2026-10-18T11:59:15Z", "2026-10-18T12:00:00Z", "45s"],
    ["2026-10-18T11:47:55Z", "2026-10-18T12:00:00Z", "12m 5s"],
    ["2026-10-18T08:40:00Z", "2026-10-18T12:00:00Z", "3h 20m"],
    ["2026-10-18T09:00:00Z", "2026-10-18T12:00:00Z", "3h"],
    ["2026-10-16T08:00:00Z", "2026-10-18T12:00:00Z", "2d 4h"],
    ["2026-10-18T12:00:10Z", "2026-10-18T12:00:00Z", "0s"],
    [undefined, "2026-10-18T12:00:00Z", "-"],
    ["2026-10-18T12:00:00Z", undefined, "-"],
    ["not a time", "2026-10-18T12:00:00Z", "-"],
  ])("duration(%s, %s) is %s", (from, to, want) => {
    expect(duration(from, to)).toBe(want);
  });
});

describe("newestBackupRowOf", () => {
  it("gives the first row of backupRowsOf", () => {
    const backups = [
      esBackup("old", { phase: "Failed" }, { created: "2026-10-17T02:00:00Z" }),
      esBackup(
        "new",
        { phase: "Completed" },
        { created: "2026-10-18T02:00:00Z" },
      ),
      esBackup(
        "other",
        { phase: "Completed" },
        { cluster: "billing", created: "2026-10-19T02:00:00Z" },
      ),
    ];
    expect(newestBackupRowOf(cluster, backups, now)).toEqual(
      backupRowsOf(cluster, backups, now)[0],
    );
    expect(newestBackupRowOf(cluster, backups, now)?.name).toBe("new");
  });

  it("gives undefined without a backup of the cluster", () => {
    expect(newestBackupRowOf(cluster, [], now)).toBeUndefined();
  });
});

describe("backupRowsOf", () => {
  it("a completed Elasticsearch backup of a schedule gives its row and details", () => {
    const [row] = backupRowsOf(
      cluster,
      [
        esBackup(
          "nightly-1",
          {
            phase: "Completed",
            step: "ResumeExporting",
            backupId: 1760781600,
            repository: "camunda-backups",
            partitionsCount: 3,
            version: "8.9.23",
            storageSizes: { zeebe: "10Gi", elasticsearch: 21474836480 },
            completionTime: "2026-10-18T02:14:00Z",
          },
          {
            created: "2026-10-18T02:00:00Z",
            labels: { [BACKUP_SCHEDULE_LABEL]: "nightly" },
          },
        ),
      ],
      now,
    );
    expect(row).toMatchObject({
      kind: "LogicalBackupElasticsearch",
      name: "nightly-1",
      origin: "Scheduled",
      phase: "Completed",
      tone: "ok",
      started: "2026-10-18 02:00 UTC",
      finished: "2026-10-18 02:14 UTC",
      duration: "14m",
      step: "ResumeExporting",
      version: "8.9.23",
    });
    expect(row.details).toEqual([
      { label: "Backup ID", value: "1760781600" },
      { label: "Repository", value: "camunda-backups" },
      { label: "Partitions", value: "3" },
      { label: "Restore sizes", value: "Zeebe 10Gi, Elasticsearch 20 GiB" },
    ]);
  });

  it("a failed RDBMS backup by hand shows its object key, Zeebe backup ID, and failure", () => {
    const [row] = backupRowsOf(
      cluster,
      [
        rdbmsBackup(
          "manual-1",
          {
            phase: "Failed",
            step: "ZeebeBackup",
            backupId: 7,
            objectKey: "b/team-a/orders/7/uid/camunda.dump",
            zeebeBackupId: 0,
            failureMessage: "Zeebe refused the backup",
          },
          { created: "2026-10-18T10:00:00Z" },
        ),
      ],
      now,
    );
    expect(row).toMatchObject({
      origin: "Manual",
      phase: "Failed",
      tone: "bad",
      duration: "-",
    });
    expect(row.details).toEqual([
      { label: "Backup ID", value: "7" },
      { label: "Object key", value: "b/team-a/orders/7/uid/camunda.dump" },
      { label: "Zeebe backup ID", value: "0" },
      { label: "Failure", value: "Zeebe refused the backup" },
    ]);
  });

  it("a failed Elasticsearch backup that could not resume exporting shows both failures", () => {
    const [row] = backupRowsOf(
      cluster,
      [
        esBackup("b", {
          phase: "Failed",
          failureMessage: "The snapshot failed",
          resumeFailureMessage: "Zeebe refused to resume exporting",
        }),
      ],
      now,
    );
    expect(row.details).toEqual([
      { label: "Failure", value: "The snapshot failed" },
      { label: "Resume failure", value: "Zeebe refused to resume exporting" },
    ]);
  });

  it("does not show a backup ID or partitions of 0", () => {
    const [row] = backupRowsOf(
      cluster,
      [esBackup("b", { backupId: 0, partitionsCount: 0 })],
      now,
    );
    expect(row.details).toEqual([]);
  });

  it("a row carries the UID of its backup", () => {
    const [row] = backupRowsOf(
      cluster,
      [esBackup("b", {}, { uid: "u-1" })],
      now,
    );
    expect(row.uid).toBe("u-1");
  });

  it("an empty schedule label is a backup by hand", () => {
    const [row] = backupRowsOf(
      cluster,
      [esBackup("b", {}, { labels: { [BACKUP_SCHEDULE_LABEL]: "" } })],
      now,
    );
    expect(row.origin).toBe("Manual");
  });

  it("a running backup counts its duration to now", () => {
    const [row] = backupRowsOf(
      cluster,
      [
        esBackup(
          "b",
          { phase: "Running" },
          { created: "2026-10-18T11:30:00Z" },
        ),
      ],
      now,
    );
    expect(row).toMatchObject({ duration: "30m", finished: "-", tone: "warn" });
  });

  it("a backup without times shows -", () => {
    const [row] = backupRowsOf(cluster, [esBackup("b", {})], now);
    expect(row).toMatchObject({
      phase: "Pending",
      tone: "warn",
      started: "-",
      finished: "-",
      duration: "-",
      step: "-",
      version: "-",
    });
  });

  it("sorts the backups newest first, then by name, and drops another cluster", () => {
    const rows = backupRowsOf(
      cluster,
      [
        esBackup("old", {}, { created: "2026-10-16T02:00:00Z" }),
        rdbmsBackup("b-new", {}, { created: "2026-10-18T02:00:00Z" }),
        esBackup("a-new", {}, { created: "2026-10-18T02:00:00Z" }),
        esBackup(
          "other",
          {},
          {
            created: "2026-10-18T03:00:00Z",
            cluster: "payments",
          },
        ),
      ],
      now,
    );
    expect(rows.map((r) => r.name)).toEqual(["a-new", "b-new", "old"]);
  });
});

describe("restoreRowsOf", () => {
  it("keeps every running restore and the five newest finished ones", () => {
    const finished = [1, 2, 3, 4, 5, 6, 7].map((day) =>
      restore(
        "LogicalRestoreRDBMS",
        `done-${day}`,
        day % 2 ? "Completed" : "Failed",
        {
          created: `2026-10-0${day}T00:00:00Z`,
        },
      ),
    );
    const rows = restoreRowsOf(
      cluster,
      [
        ...finished,
        restore("LogicalRestoreRDBMS", "running", "RestoringPrimaryStorage", {
          created: "2026-10-01T00:00:00Z",
        }),
        restore("LogicalRestoreRDBMS", "other", "Pending", {
          created: "2026-10-09T00:00:00Z",
          cluster: "payments",
        }),
      ],
      now,
    );
    expect(rows.map((r) => r.name)).toEqual([
      "running",
      "done-7",
      "done-6",
      "done-5",
      "done-4",
      "done-3",
    ]);
    expect(rows[0]).toMatchObject({ running: true, tone: "warn" });
    expect(rows[1]).toMatchObject({ running: false, tone: "ok" });
    expect(rows[2]).toMatchObject({ running: false, tone: "bad" });
  });

  it("a PointInTimeRestore names its point, a logical restore its backup", () => {
    const rows = restoreRowsOf(
      cluster,
      [
        restore("PointInTimeRestore", "pitr", "RestoringDatabase", {
          created: "2026-10-18T10:00:00Z",
          timestamp: "2026-10-18T09:30:00Z",
        }),
        restore("LogicalRestoreElasticsearch", "logical", "Pending", {
          created: "2026-10-18T09:00:00Z",
          backup: "nightly-1",
        }),
      ],
      now,
    );
    expect(rows).toMatchObject([
      {
        kind: "PointInTimeRestore",
        name: "pitr",
        label: "Point-in-time restore",
        source: "To 2026-10-18 09:30 UTC",
        started: "2026-10-18 10:00 UTC",
        phase: "RestoringDatabase",
      },
      {
        kind: "LogicalRestoreElasticsearch",
        name: "logical",
        label: "Restore",
        source: "Backup nightly-1",
        phase: "Pending",
      },
    ]);
  });

  it("a restore without a phase is Pending, and a failed one carries its message", () => {
    const failed = restore("LogicalRestoreRDBMS", "f", "Failed");
    (failed.status as { failureMessage?: string }).failureMessage =
      "The backup is gone";
    const rows = restoreRowsOf(
      cluster,
      [restore("LogicalRestoreRDBMS", "p", undefined), failed],
      now,
    );
    expect(rows).toMatchObject([
      { name: "p", phase: "Pending", running: true },
      { name: "f", failureMessage: "The backup is gone" },
    ]);
  });

  it("a finished restore took the time to its completion, and a running one counts to now", () => {
    const ended = (
      kind: RestoreObject["kind"],
      name: string,
      phase: string,
      completionTime?: string,
    ) => {
      const r = restore(kind, name, phase, { created: "2026-10-18T10:00:00Z" });
      Object.assign(r.status!, { completionTime });
      return r;
    };
    const rows = restoreRowsOf(
      cluster,
      [
        ended("LogicalRestoreRDBMS", "running", "Pending"),
        ended("PointInTimeRestore", "a", "Completed", "2026-10-18T10:21:00Z"),
        ended(
          "LogicalRestoreElasticsearch",
          "b",
          "Failed",
          "2026-10-18T10:00:45Z",
        ),
        ended("LogicalRestoreRDBMS", "c", "Failed"),
      ],
      "2026-10-18T11:05:00Z",
    );
    expect(rows.map((r) => [r.name, r.duration])).toEqual([
      ["running", "1h 5m"],
      ["a", "21m"],
      ["b", "45s"],
      ["c", "-"],
    ]);
  });
});

function obj<K extends KindName>(
  kind: K,
  name: string,
  spec: object,
  status?: object,
  meta: object = {},
): Resource<K> {
  return {
    kind,
    metadata: { namespace: "team-a", name, ...meta },
    spec,
    status,
  } as unknown as Resource<K>;
}

function osc(name: string, spec: object) {
  return obj("ObjectStorageConfig", name, spec);
}

function schedule(name: string, clusterName: string, status?: object) {
  return obj(
    "BackupSchedule",
    name,
    {
      clusterRef: { name: clusterName },
      schedule: "0 2 * * *",
      retained: { completed: 7, failed: 3 },
    },
    status,
  );
}

function input(
  over: Partial<Omit<BackupStorageInput, "cluster">> & {
    backupRepository?: string;
  } = {},
): BackupStorageInput {
  const { backupRepository, ...rest } = over;
  return {
    cluster: obj(
      "CamundaCluster",
      "orders",
      {},
      backupRepository ? { management: { backupRepository } } : {},
    ),
    spec: {},
    searchConfigs: [],
    objectStorage: [],
    databaseConfigs: [],
    databaseServerConfigs: [],
    databaseServers: [],
    databaseServerPresets: [],
    databases: [],
    schedules: [],
    now,
    ...rest,
  };
}

const esStorage = obj("SearchConfig", "orders-es", {
  engine: "elasticsearch",
  endpoint: "http://es:9200",
  snapshotRepository: "from-config",
});

const s3Backups = osc("backups", {
  type: "S3",
  s3: { bucketName: "acme-backups", basePath: "orders", region: "eu-west-1" },
});

const ADMIN = {
  name: "pg-admin",
  usernameKey: "username",
  passwordKey: "password",
};

// probed is the status of a DatabaseServerConfig whose last probe reached
// endpoint with ADMIN and read identity.
const probed = (identity: string, endpoint: string) => ({
  systemIdentifier: identity,
  probedAt: "2026-09-22T06:00:00Z",
  probedEndpoint: endpoint,
  probedSecretName: ADMIN.name,
  probedSecretKeys: "username/password",
});

function rdbmsChain(
  over: {
    databaseConfig?: boolean;
    serverConfig?: boolean;
    server?: object | false;
    serverStatus?: object;
    owned?: boolean;
    pitr?: object;
    databases?: BackupStorageInput["databases"];
    identity?: string | null;
    probedEndpoint?: string;
    otherServerConfigs?: Resource<"DatabaseServerConfig">[];
  } = {},
): BackupStorageInput {
  return input({
    spec: { storage: { database: "orders-db" }, backupStorageRef: "backups" },
    objectStorage: [
      s3Backups,
      osc("wal", { type: "GCS", gcs: { bucketName: "acme-wal" } }),
    ],
    databaseConfigs:
      over.databaseConfig === false
        ? []
        : [
            obj("DatabaseConfig", "orders-db", {
              serverRef: "orders-pg",
              databaseName: "orders-db",
            }),
          ],
    ...("databases" in over ? { databases: over.databases } : {}),
    databaseServerConfigs:
      over.serverConfig === false
        ? []
        : [
            obj(
              "DatabaseServerConfig",
              "orders-pg",
              {
                host: "orders-pg-rw.team-a.svc",
                port: 5432,
                adminCredentialsSecretRef: ADMIN,
                pitr: over.pitr ?? {
                  enabled: true,
                  recovery: "operator",
                  retentionPeriodDays: 30,
                },
              },
              over.identity === null
                ? undefined
                : probed(
                    over.identity ?? "7300",
                    over.probedEndpoint ?? "orders-pg-rw.team-a.svc:5432",
                  ),
              over.owned === false ? {} : { ownerReferences: [publisher] },
            ),
            ...(over.otherServerConfigs ?? []),
          ],
    databaseServers:
      over.server === false
        ? []
        : [
            obj(
              "DatabaseServer",
              "orders-pg",
              over.server ?? {
                databaseServerConfig: "orders-pg",
                archive: { objectStorageRef: "wal", retentionPeriodDays: 30 },
              },
              over.serverStatus ?? {
                conditions: [
                  { type: "ArchiveReady", status: "True", reason: "Archiving" },
                ],
                archive: {
                  history: [
                    {
                      serverName: "orders-pg",
                      from: "2026-09-01T00:00:00Z",
                      to: "2026-09-20T15:20:40Z",
                    },
                    {
                      serverName: "orders-pg-r2",
                      from: "2026-09-22T06:00:00Z",
                    },
                  ],
                },
              },
              { uid: "uid-orders-pg" },
            ),
          ],
  });
}

// The retention period of 30 days cuts the closed record at 2026-09-18 12:00.
const chainWindow = [
  { from: "2026-09-18T12:00:00.000Z", to: "2026-09-20T15:20:40Z" },
  { from: "2026-09-22T06:00:00Z" },
];

const publisher = {
  apiVersion: "core.camunda.io/v1",
  kind: "DatabaseServer",
  name: "orders-pg",
  uid: "uid-orders-pg",
  controller: true,
};

describe("backupStorageOf", () => {
  it("is none without backupStorageRef, and still lists the schedules of the cluster", () => {
    expect(
      backupStorageOf(input({ schedules: [schedule("nightly", "orders")] })),
    ).toEqual({
      kind: "none",
      schedules: [
        { name: "nightly", cron: "0 2 * * *", completed: 7, failed: 3 },
      ],
    });
  });

  it("an Elasticsearch cluster shows the repository of the cluster status and the S3 bucket", () => {
    expect(
      backupStorageOf(
        input({
          spec: {
            storage: { search: "orders-es" },
            backupStorageRef: "backups",
          },
          backupRepository: "camunda-backups",
          searchConfigs: [esStorage],
          objectStorage: [s3Backups],
        }),
      ),
    ).toEqual({
      kind: "elasticsearch",
      repository: "camunda-backups",
      bucket: {
        name: "backups",
        location: "s3://acme-backups/orders (region eu-west-1)",
      },
      schedules: [],
    });
  });

  it("falls back to the snapshotRepository of the SearchConfig", () => {
    expect(
      backupStorageOf(
        input({
          spec: {
            storage: { search: "orders-es" },
            backupStorageRef: "backups",
          },
          searchConfigs: [esStorage],
          objectStorage: [s3Backups],
        }),
      ),
    ).toMatchObject({ kind: "elasticsearch", repository: "from-config" });
  });

  it("names a missing bucket", () => {
    const storage = backupStorageOf(
      input({
        spec: { storage: { search: "orders-es" }, backupStorageRef: "gone" },
        searchConfigs: [esStorage],
        objectStorage: [s3Backups],
      }),
    );
    expect(storage.kind !== "none" && storage.bucket).toEqual({ name: "gone" });
  });

  it("keeps the kind elasticsearch and names the SearchConfig when it is missing", () => {
    expect(
      backupStorageOf(
        input({
          spec: { storage: { search: "gone" }, backupStorageRef: "backups" },
          objectStorage: [s3Backups],
        }),
      ),
    ).toEqual({
      kind: "elasticsearch",
      missing: "SearchConfig gone",
      bucket: {
        name: "backups",
        location: "s3://acme-backups/orders (region eu-west-1)",
      },
      schedules: [],
    });
  });

  it("a PostgreSQL cluster follows the chain to its server, archive, bucket, and window", () => {
    expect(backupStorageOf(rdbmsChain())).toMatchObject({
      kind: "rdbms",
      database: {
        serverConfig: "orders-pg",
        endpoint: "orders-pg-rw.team-a.svc:5432",
        pitr: { enabled: true, recovery: "operator", retentionDays: 30 },
        archive: {
          server: "orders-pg",
          state: { tone: "ok", label: "Archiving" },
          bucket: { name: "wal", location: "gs://acme-wal" },
          window: chainWindow,
        },
      },
    });
  });

  it("starts the window at the open record when it is later than reachableFrom", () => {
    const storage = backupStorageOf(
      rdbmsChain({
        serverStatus: {
          archive: {
            history: [
              { serverName: "orders-pg", from: "2026-10-01T00:00:00Z" },
            ],
            reachableFrom: "2026-09-25T09:58:00Z",
          },
        },
      }),
    );
    expect(
      storage.kind === "rdbms" && storage.database?.archive?.window,
    ).toEqual([{ from: "2026-10-01T00:00:00Z" }]);
  });

  it("ends the window at unverifiedFrom while uploads fail", () => {
    const storage = backupStorageOf(
      rdbmsChain({
        serverStatus: {
          conditions: [
            {
              type: "ArchiveReady",
              status: "False",
              reason: "ArchiveFailing",
              message: "The upload of WAL failed",
            },
          ],
          archive: {
            history: [
              {
                serverName: "orders-pg",
                from: "2026-09-20T15:20:40Z",
                unverifiedFrom: "2026-10-18T10:00:00Z",
              },
            ],
            reachableFrom: "2026-09-25T09:58:00Z",
          },
        },
      }),
    );
    expect(storage.kind === "rdbms" && storage.database?.archive).toMatchObject(
      {
        state: {
          tone: "bad",
          label: "ArchiveFailing",
          message: "The upload of WAL failed",
        },
        window: [
          {
            from: "2026-09-25T09:58:00Z",
            to: "2026-10-18T10:00:00Z",
            failing: true,
          },
        ],
      },
    );
  });

  it("offers a closed record inside the retention period", () => {
    const storage = backupStorageOf(
      rdbmsChain({
        serverStatus: {
          archive: {
            history: [
              {
                serverName: "orders-pg",
                from: "2026-09-01T00:00:00Z",
                to: "2026-09-20T00:00:00Z",
              },
            ],
          },
        },
      }),
    );
    expect(
      storage.kind === "rdbms" && storage.database?.archive?.window,
    ).toEqual([
      { from: "2026-09-18T12:00:00.000Z", to: "2026-09-20T00:00:00Z" },
    ]);
  });

  it("starts the window at the retention cutoff when the open record is older", () => {
    const storage = backupStorageOf(
      rdbmsChain({
        server: {
          databaseServerConfig: "orders-pg",
          archive: { objectStorageRef: "wal", retentionPeriodDays: 7 },
        },
        serverStatus: {
          archive: {
            history: [
              { serverName: "orders-pg", from: "2026-01-01T00:00:00Z" },
            ],
          },
        },
      }),
    );
    expect(
      storage.kind === "rdbms" && storage.database?.archive?.window,
    ).toEqual([{ from: "2026-10-11T12:00:00.000Z" }]);
  });

  it("takes the archive of the DatabaseServerPreset when the server sets none", () => {
    const data = rdbmsChain({
      server: { databaseServerConfig: "orders-pg", presetRef: "pg" },
    });
    data.databaseServerPresets = [
      {
        kind: "DatabaseServerPreset",
        metadata: { name: "pg" },
        spec: {
          server: {
            archive: { objectStorageRef: "wal", retentionPeriodDays: 30 },
          },
        },
      } as unknown as Resource<"DatabaseServerPreset">,
    ];
    const storage = backupStorageOf(data);
    expect(storage.kind === "rdbms" && storage.database?.archive).toMatchObject(
      {
        state: { tone: "ok", label: "Archiving" },
        bucket: { name: "wal", location: "gs://acme-wal" },
        window: chainWindow,
      },
    );
  });

  it("an archive without ArchiveReady is Waiting", () => {
    const storage = backupStorageOf(rdbmsChain({ serverStatus: {} }));
    expect(
      storage.kind === "rdbms" && storage.database?.archive?.state,
    ).toEqual({ tone: "warn", label: "Waiting" });
  });

  it("a server without spec.archive shows the archive as Off and no window", () => {
    const storage = backupStorageOf(
      rdbmsChain({
        server: { databaseServerConfig: "orders-pg" },
        serverStatus: {},
      }),
    );
    expect(storage.kind === "rdbms" && storage.database?.archive).toEqual({
      server: "orders-pg",
      state: { tone: "muted", label: "Off" },
    });
  });

  it("ignores a DatabaseServer that requests the config but does not control it", () => {
    const data = rdbmsChain();
    data.databaseServers = [
      obj(
        "DatabaseServer",
        "intruder",
        {
          databaseServerConfig: "orders-pg",
          archive: { objectStorageRef: "backups" },
        },
        {},
        { uid: "uid-intruder" },
      ),
      ...data.databaseServers,
    ];
    const storage = backupStorageOf(data);
    expect(storage.kind === "rdbms" && storage.database?.archive).toMatchObject(
      {
        server: "orders-pg",
        bucket: { name: "wal" },
      },
    );
  });

  it("names a missing DatabaseServerPreset in place of the archive state", () => {
    const storage = backupStorageOf(
      rdbmsChain({
        server: { databaseServerConfig: "orders-pg", presetRef: "pg" },
      }),
    );
    expect(storage.kind === "rdbms" && storage.database?.archive).toEqual({
      server: "orders-pg",
      state: { tone: "bad", label: 'DatabaseServerPreset "pg" not found' },
    });
  });

  it("has an empty window when the retention cutoff is after unverifiedFrom", () => {
    const storage = backupStorageOf(
      rdbmsChain({
        server: {
          databaseServerConfig: "orders-pg",
          archive: { objectStorageRef: "wal", retentionPeriodDays: 7 },
        },
        serverStatus: {
          archive: {
            history: [
              {
                serverName: "orders-pg",
                from: "2026-09-01T00:00:00Z",
                unverifiedFrom: "2026-10-01T00:00:00Z",
              },
            ],
          },
        },
      }),
    );
    expect(
      storage.kind === "rdbms" && storage.database?.archive?.window,
    ).toEqual([]);
  });

  it("drops a closed record that reachableFrom pruned", () => {
    const data = rdbmsChain();
    data.databaseServers[0].status!.archive!.reachableFrom =
      "2026-09-25T09:58:00Z";
    const storage = backupStorageOf(data);
    expect(
      storage.kind === "rdbms" && storage.database?.archive?.window,
    ).toEqual([{ from: "2026-09-25T09:58:00Z" }]);
  });

  it.each([
    ["off", { enabled: false, recovery: "external" }],
    ["recovered outside the operator", { enabled: true, recovery: "external" }],
  ])(
    "shows the archive but no window when the pitr of the config is %s",
    (_, pitr) => {
      const archive = (() => {
        const storage = backupStorageOf(rdbmsChain({ pitr }));
        return storage.kind === "rdbms" ? storage.database?.archive : undefined;
      })();
      expect(archive).toMatchObject({ state: { label: "Archiving" } });
      expect(archive?.window).toBeUndefined();
    },
  );

  it("offers only the records at the current location of the archive", () => {
    const current = "gs://acme-wal/databaseserver/team-a/orders-pg-bb8f6134";
    const storage = backupStorageOf(
      rdbmsChain({
        serverStatus: {
          archive: {
            history: [
              {
                serverName: "orders-pg",
                location:
                  "s3://old/databaseserver/team-a/orders-pg-bb8f6134 (region r)",
                from: "2026-09-19T00:00:00Z",
                to: "2026-09-20T00:00:00Z",
              },
              {
                serverName: "orders-pg-r1",
                objectStorageRef: "backups",
                from: "2026-09-21T00:00:00Z",
                to: "2026-09-22T00:00:00Z",
              },
              {
                serverName: "orders-pg-r2",
                objectStorageRef: "wal",
                from: "2026-09-23T00:00:00Z",
                to: "2026-09-24T00:00:00Z",
              },
              {
                serverName: "orders-pg-r3",
                location: current,
                from: "2026-09-25T00:00:00Z",
              },
            ],
          },
        },
      }),
    );
    expect(
      storage.kind === "rdbms" && storage.database?.archive?.window,
    ).toEqual([
      { from: "2026-09-23T00:00:00Z", to: "2026-09-24T00:00:00Z" },
      { from: "2026-09-25T00:00:00Z" },
    ]);
  });

  it("offers no record while the archive bucket is not found", () => {
    const data = rdbmsChain();
    data.objectStorage = [s3Backups];
    const storage = backupStorageOf(data);
    expect(
      storage.kind === "rdbms" && storage.database?.archive?.window,
    ).toEqual([]);
  });

  describe("while a rollback is unfinished", () => {
    const recovery = (archive: object, over: object = {}) => ({
      requestID: "r1",
      contract: "orders-pg",
      requestedBy: "PointInTimeRestore/undo",
      targetTime: "2026-10-17T15:30:00Z",
      archive: { serverName: "orders-pg", ...archive },
      ...over,
    });
    const status = (rec: object) => ({
      conditions: [
        { type: "ArchiveReady", status: "True", reason: "Archiving" },
      ],
      archive: {
        history: [{ serverName: "orders-pg", from: "2026-10-01T00:00:00Z" }],
      },
      recovery: rec,
    });
    const archiveOf = (data: BackupStorageInput) => {
      const storage = backupStorageOf(data);
      return storage.kind === "rdbms" ? storage.database?.archive : undefined;
    };

    it("keeps the recorded archive when the spec removes it", () => {
      expect(
        archiveOf(
          rdbmsChain({
            server: { databaseServerConfig: "orders-pg" },
            serverStatus: status(
              recovery({ objectStorageRef: "wal", retentionPeriodDays: 7 }),
            ),
          }),
        ),
      ).toMatchObject({
        state: { label: "Archiving" },
        bucket: { name: "wal" },
        window: [{ from: "2026-10-11T12:00:00.000Z" }],
      });
    });

    it("keeps the recorded bucket and retention when the spec changes them", () => {
      expect(
        archiveOf(
          rdbmsChain({
            server: {
              databaseServerConfig: "orders-pg",
              archive: { objectStorageRef: "backups", retentionPeriodDays: 30 },
            },
            serverStatus: status(
              recovery({ objectStorageRef: "wal", retentionPeriodDays: 7 }),
            ),
          }),
        ),
      ).toMatchObject({
        bucket: { name: "wal" },
        window: [{ from: "2026-10-11T12:00:00.000Z" }],
      });
    });

    it("takes the retention of the spec for a record without one", () => {
      expect(
        archiveOf(
          rdbmsChain({
            serverStatus: status(recovery({ objectStorageRef: "wal" })),
          }),
        )?.window,
      ).toEqual([{ from: "2026-10-01T00:00:00Z" }]);
    });

    it("lets the spec remove the archive against a record without a retention", () => {
      expect(
        archiveOf(
          rdbmsChain({
            server: { databaseServerConfig: "orders-pg" },
            serverStatus: status(recovery({ objectStorageRef: "wal" })),
          }),
        ),
      ).toEqual({
        server: "orders-pg",
        state: { tone: "muted", label: "Off" },
      });
    });

    it("keeps the recorded location when the bucket moved in place", () => {
      const held = "gs://acme-wal-old/databaseserver/team-a/orders-pg-bb8f6134";
      const data = rdbmsChain({
        serverStatus: {
          ...status(
            recovery({
              objectStorageRef: "wal",
              retentionPeriodDays: 30,
              location: held,
            }),
          ),
          archive: {
            history: [
              {
                serverName: "orders-pg",
                location: held,
                from: "2026-10-01T00:00:00Z",
              },
            ],
          },
        },
      });
      expect(archiveOf(data)).toMatchObject({
        bucket: { name: "wal", location: held },
        window: [{ from: "2026-10-01T00:00:00Z" }],
      });
    });

    it("uses the live location for a record without a location", () => {
      expect(
        archiveOf(
          rdbmsChain({
            serverStatus: status(
              recovery({ objectStorageRef: "wal", retentionPeriodDays: 30 }),
            ),
          }),
        ),
      ).toMatchObject({
        bucket: { name: "wal", location: "gs://acme-wal" },
        window: [{ from: "2026-10-01T00:00:00Z" }],
      });
    });

    it("follows the spec once the rollback completed", () => {
      expect(
        archiveOf(
          rdbmsChain({
            server: { databaseServerConfig: "orders-pg" },
            serverStatus: status(
              recovery(
                { objectStorageRef: "wal", retentionPeriodDays: 7 },
                { completedAt: "2026-10-17T15:41:00Z" },
              ),
            ),
          }),
        ),
      ).toEqual({
        server: "orders-pg",
        state: { tone: "muted", label: "Off" },
      });
    });
  });

  it("an external server shows the pitr of its DatabaseServerConfig and no archive", () => {
    const storage = backupStorageOf(rdbmsChain({ owned: false }));
    expect(storage.kind === "rdbms" && storage.database).toEqual({
      serverConfig: "orders-pg",
      endpoint: "orders-pg-rw.team-a.svc:5432",
      pitr: { enabled: true, recovery: "operator", retentionDays: 30 },
      serverUse: { state: "unheld", database: "orders-db" },
    });
  });

  // database is a Database resource of namespace that holds databaseName.
  // It reports Ready and the collision key of the server identity by
  // default.
  const database = (
    name: string,
    over: {
      identity?: string;
      ready?: boolean;
      namespace?: string;
      databaseName?: string;
    } = {},
  ) => {
    const databaseName = over.databaseName ?? name;
    const identity = over.identity ?? "7300";
    return {
      kind: "Database",
      metadata: { namespace: over.namespace ?? "team-a", name },
      spec: { serverRef: "orders-pg", databaseName },
      status: {
        ...(identity ? { collisionKey: `${identity}/${databaseName}` } : {}),
        conditions: [
          {
            type: "Ready",
            status: over.ready === false ? "False" : "True",
            reason: over.ready === false ? "ConnectionFailed" : "Healthy",
          },
        ],
      },
    } as unknown as Resource<"Database">;
  };
  const serverUseOf = (data: BackupStorageInput) => {
    const storage = backupStorageOf(data);
    return storage.kind === "rdbms" ? storage.database?.serverUse : undefined;
  };

  it("the server is dedicated when one Database resource on it holds the database that the DatabaseConfig names", () => {
    expect(
      serverUseOf(rdbmsChain({ databases: [database("orders-db")] })),
    ).toEqual({ state: "dedicated" });
  });

  it("a hand-written DatabaseConfig is dedicated when the one Database resource on the server holds its database", () => {
    expect(
      serverUseOf(
        rdbmsChain({
          databases: [database("orders", { databaseName: "orders-db" })],
        }),
      ),
    ).toEqual({ state: "dedicated" });
  });

  it("a Database resource on another server instance does not count, also when its DatabaseServerConfig changed host since its last probe", () => {
    expect(
      serverUseOf(
        rdbmsChain({
          databases: [
            database("orders-db"),
            database("payments-db", { identity: "9100" }),
          ],
          otherServerConfigs: [
            obj(
              "DatabaseServerConfig",
              "payments-pg",
              {
                host: "payments-new.team-a.svc",
                port: 5432,
                adminCredentialsSecretRef: ADMIN,
              },
              probed("9100", "payments-old.team-a.svc:5432"),
            ),
          ],
        }),
      ),
    ).toEqual({ state: "dedicated" });
  });

  it("the server use is unheld while the collision key of the one Database resource names another database, as after a rename", () => {
    const renamed = database("orders-db");
    (renamed.status as { collisionKey: string }).collisionKey =
      "7300/orders-old";
    expect(serverUseOf(rdbmsChain({ databases: [renamed] }))).toEqual({
      state: "unheld",
      database: "orders-db",
    });
  });

  it("the server use is unheld when no Database resource on the server holds the database of the DatabaseConfig", () => {
    expect(serverUseOf(rdbmsChain({ databases: [] }))).toEqual({
      state: "unheld",
      database: "orders-db",
    });
    expect(
      serverUseOf(rdbmsChain({ databases: [database("payments-db")] })),
    ).toEqual({ state: "unheld", database: "orders-db" });
  });

  it("the server is shared when more than one Database resource of any namespace is on it, and names the other one", () => {
    expect(
      serverUseOf(
        rdbmsChain({
          databases: [
            database("orders-db"),
            database("billing-db", { identity: "9100" }),
            database("payments-db", { namespace: "team-b" }),
          ],
        }),
      ),
    ).toEqual({ state: "shared", other: "team-b/payments-db" });
  });

  it("the server use is unprobed while the DatabaseServerConfig of the cluster has no identity from a probe of its current spec", () => {
    expect(
      serverUseOf(
        rdbmsChain({ identity: null, databases: [database("orders-db")] }),
      ),
    ).toEqual({ state: "unprobed" });
    expect(
      serverUseOf(
        rdbmsChain({
          probedEndpoint: "orders-pg-old.team-a.svc:5432",
          databases: [database("orders-db")],
        }),
      ),
    ).toEqual({ state: "unprobed" });
  });

  it("the server use is unplaced while a Database resource reports no Ready or no collision key, and names it", () => {
    expect(
      serverUseOf(
        rdbmsChain({
          databases: [
            database("orders-db"),
            database("payments-db", { namespace: "team-b", ready: false }),
          ],
        }),
      ),
    ).toEqual({ state: "unplaced", database: "team-b/payments-db" });
    expect(
      serverUseOf(
        rdbmsChain({
          databases: [
            database("orders-db"),
            database("billing-db", { identity: "" }),
          ],
        }),
      ),
    ).toEqual({ state: "unplaced", database: "team-a/billing-db" });
  });

  it("the server use is unread when the page could not read the Database resources", () => {
    expect(serverUseOf(rdbmsChain({ databases: undefined }))).toEqual({
      state: "unread",
    });
  });

  it("keeps the kind rdbms and names the DatabaseConfig when it is missing", () => {
    expect(backupStorageOf(rdbmsChain({ databaseConfig: false }))).toEqual({
      kind: "rdbms",
      missing: "DatabaseConfig orders-db",
      bucket: {
        name: "backups",
        location: "s3://acme-backups/orders (region eu-west-1)",
      },
      schedules: [],
    });
  });

  it("names the missing DatabaseServerConfig of the DatabaseConfig", () => {
    const storage = backupStorageOf(rdbmsChain({ serverConfig: false }));
    expect(storage.kind === "rdbms" && storage.database).toEqual({
      missing: "DatabaseServerConfig orders-pg",
    });
  });

  it("is unknown without a contract in spec.storage", () => {
    expect(
      backupStorageOf(
        input({
          spec: { backupStorageRef: "backups" },
          objectStorage: [s3Backups],
        }),
      ),
    ).toEqual({
      kind: "unknown",
      bucket: {
        name: "backups",
        location: "s3://acme-backups/orders (region eu-west-1)",
      },
      schedules: [],
    });
  });

  it("lists only the schedules of the cluster, by name", () => {
    expect(
      backupStorageOf(
        input({
          schedules: [
            schedule("weekly", "orders", { lastBackupName: "weekly-1" }),
            schedule("payments-nightly", "payments"),
            schedule("nightly", "orders"),
          ],
        }),
      ).schedules.map((s) => [s.name, s.lastBackup]),
    ).toEqual([
      ["nightly", undefined],
      ["weekly", "weekly-1"],
    ]);
  });
});

describe("archiveLocation", () => {
  const server = obj("DatabaseServer", "orders-pg", {}, undefined, {
    uid: "uid-orders-pg",
  });
  const tree = "databaseserver/team-a/orders-pg-bb8f6134";
  it.each([
    [
      { type: "S3", s3: { bucketName: "b", basePath: "/p/", region: "r" } },
      `s3://b/p/${tree} (region r)`,
    ],
    [
      {
        type: "S3",
        s3: { bucketName: "b", region: "r", endpoint: "http://minio:9000/" },
      },
      `s3://b/${tree} (endpoint http://minio:9000)`,
    ],
    [{ type: "GCS", gcs: { bucketName: "b" } }, `gs://b/${tree}`],
    [
      { type: "AzureBlob", azureBlob: { accountName: "acct", container: "c" } },
      `azblob://acct/c/${tree} (endpoint https://acct.blob.core.windows.net)`,
    ],
    [
      {
        type: "AzureBlob",
        azureBlob: {
          accountName: "acct",
          container: "c",
          basePath: "p",
          endpoint: "http://azurite:10000/acct/",
        },
      },
      `azblob://acct/c/p/${tree} (endpoint http://azurite:10000/acct)`,
    ],
  ])("archiveLocation in %j is %s", (spec, want) => {
    expect(archiveLocation(osc("x", spec), server)).toBe(want);
  });

  it.each(["uid-orders-pg", "8f7c1e2a-4b3d-4e5f-9a6b-7c8d9e0f1a2b", ""])(
    "names the server directory with the SHA-256 of the UID %j, as node:crypto computes it",
    (uid) => {
      const hash = createHash("sha256").update(uid).digest("hex");
      const named = obj("DatabaseServer", "orders-pg", {}, undefined, { uid });
      expect(
        archiveLocation(
          osc("x", { type: "GCS", gcs: { bucketName: "b" } }),
          named,
        ),
      ).toBe(`gs://b/databaseserver/team-a/orders-pg-${hash.slice(0, 8)}`);
    },
  );
});

describe("bucketLocation", () => {
  it.each([
    [{ type: "S3", s3: { bucketName: "b" } }, "s3://b"],
    [
      { type: "S3", s3: { bucketName: "b", basePath: "p", region: "r" } },
      "s3://b/p (region r)",
    ],
    [{ type: "GCS", gcs: { bucketName: "b", basePath: "p" } }, "gs://b/p"],
    [
      { type: "AzureBlob", azureBlob: { accountName: "acct", container: "c" } },
      "azure://acct/c",
    ],
    [
      {
        type: "AzureBlob",
        azureBlob: { accountName: "acct", container: "c", basePath: "p" },
      },
      "azure://acct/c/p",
    ],
  ])("bucketLocation of %j is %s", (spec, want) => {
    expect(bucketLocation(osc("x", spec))).toBe(want);
  });
});
