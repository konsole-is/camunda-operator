import { useState } from "react";
import { DatabaseBackup, History } from "lucide-react";
import {
  backUpNow,
  backupNameErrors,
  deleteBlock,
  deleteLines,
  DIRECT_NOTE,
  freeName,
  manualBackupName,
  pointInTime,
  pointInTimeConfirm,
  pointInTimeError,
  restoreBlock,
  restoreConfirm,
  restoreNameOf,
  timestampOf,
  waitNote,
  type BackupContext,
} from "../cluster/backup-actions";
import type { BackupRow } from "../cluster/backups";
import { TypedConfirm } from "../fleet/typed-confirm";
import { Facts } from "./dashboard-parts";
import { Schedule } from "./operations-cluster";
import { standardSchedule } from "./settings-data";
import {
  actions,
  Check,
  columns,
  Field,
  Heading,
  Notice,
  Panel,
} from "./operations-parts";
import styles from "./dashboard.module.css";

export const recoveryStarts = [
  "Schedule",
  "Claim conflict",
  "Backups",
  "No storage",
  "Restore backup",
  "Restore dump",
  "Point in time",
  "External recovery",
  "Shared server",
  "Failed restore",
] as const;
type Example = (typeof recoveryStarts)[number];
type Screen = "history" | "restore" | "time" | "delete" | "backup" | "schedule";
const now = "2026-11-10T12:00:00Z";
const bucket = { name: "acme-backups", location: "s3://acme-backups/orders" };
const nightly: BackupRow = {
  name: "orders-nightly",
  kind: "LogicalBackupSearch",
  origin: "Scheduled",
  phase: "Completed",
  tone: "ok",
  version: "8.9.22",
  started: "Nov 10 · 02:00 UTC",
  finished: "02:09 UTC",
  duration: "9m",
  step: "-",
  details: [],
};

function contextFor(
  start: Example,
  schedule: typeof standardSchedule,
  deleted: boolean,
): BackupContext {
  const external = start === "External recovery";
  const postgres =
    external ||
    start === "Restore dump" ||
    start === "Shared server" ||
    start === "Point in time";
  const schedules = [
    { name: "nightly", cron: schedule.schedule, ...schedule.retained },
  ];
  return {
    cluster: "orders",
    namespace: "team-orders",
    now,
    clusterVersion: "8.9.23",
    backupNames: deleted ? ["orders-manual"] : [nightly.name, "orders-manual"],
    restoreNames: [],
    readingRestores: [],
    suspension: external
      ? "requested"
      : start === "Failed restore"
        ? "held"
        : undefined,
    storage:
      start === "No storage"
        ? { kind: "none", schedules: [] }
        : postgres
          ? {
              kind: "rdbms",
              bucket,
              schedules,
              database: {
                serverConfig: "orders-pg",
                serverUse:
                  start === "Shared server"
                    ? { state: "shared", other: "team-b/payments-db" }
                    : { state: "dedicated" },
                ...(external
                  ? {
                      pitr: {
                        enabled: true,
                        recovery: "external",
                        retentionDays: 3,
                      },
                    }
                  : {
                      archive: {
                        server: "orders-pg",
                        window: [
                          {
                            from: "2026-11-05T00:00:00Z",
                            to: "2026-11-10T11:00:00Z",
                          },
                        ],
                      },
                    }),
              },
            }
          : {
              kind: "search",
              repository: "orders-snapshots",
              bucket,
              schedules,
            },
  };
}

export function Recovery({ start }: { start: Example }) {
  const [conflict, setConflict] = useState(start === "Claim conflict");
  const [schedule, setSchedule] = useState(
    conflict
      ? {
          ...standardSchedule,
          retained: { ...standardSchedule.retained, completed: 9 },
        }
      : standardSchedule,
  );
  const [proposed, setProposed] = useState<typeof standardSchedule>();
  const [screen, show] = useState<Screen>(
    conflict || start === "Schedule"
      ? "schedule"
      : start === "Point in time" || start === "External recovery"
        ? "time"
        : start === "Restore backup" || start === "Restore dump"
          ? "restore"
          : "history",
  );
  const [queue, setQueue] = useState<{ name: string; source?: string }[]>([]);
  const [deleted, setDeleted] = useState(false);
  const [name, setName] = useState(manualBackupName("orders", now));
  const context = contextFor(start, schedule, deleted);
  const { storage } = context;
  const row: BackupRow = {
    ...nightly,
    kind:
      storage.kind === "rdbms" ? "LogicalBackupRDBMS" : "LogicalBackupSearch",
  };
  for (const pending of queue) {
    context.running ??= {
      what: pending.source ? "Restore" : "Backup",
      name: pending.name,
    };
    if (pending.source) {
      context.restoring = pending.name;
      if (pending.source === row.name)
        context.readingRestores = [
          { kind: row.kind, backup: row.name, name: pending.name },
        ];
    } else {
      context.backupNames.push(pending.name);
    }
  }
  const backup = backUpNow(context);
  const recovery = pointInTime(context);
  const restoreReason = restoreBlock(context, row);
  const deleteReason = deleteBlock(context, row);
  const back = () => show("history");
  const enqueue = (name: string, source?: string) => {
    setQueue([...queue, { name, source }]);
    back();
  };
  const wait = waitNote(context.running, "restore");
  const heading = (title: string) => (
    <Heading back="Back to backups" onBack={back}>
      {title}
    </Heading>
  );
  const target = storage.kind === "rdbms" ? "PostgreSQL" : "Elasticsearch";
  if (screen === "schedule")
    return (
      <Schedule
        postgres={storage.kind === "rdbms"}
        conflict={conflict}
        schedule={schedule}
        onSave={(next, git) => (git ? setProposed(next) : setSchedule(next))}
        onBack={() => {
          setConflict(false);
          back();
        }}
      />
    );
  if (screen === "time" && recovery)
    return (
      <>
        {heading("Restore to a point in time")}
        {"disabled" in recovery ? (
          <Panel title="Recovery blocked">
            <Notice error>{recovery.disabled}</Notice>
            <button className={styles.primary} disabled>
              Restore
            </button>
          </Panel>
        ) : (
          <TimeRecovery
            context={context}
            state={recovery}
            onRestore={(at) => {
              enqueue(restoreNameOf(context, "pitr"), at);
            }}
          />
        )}
      </>
    );
  if (screen === "restore") {
    const confirm = restoreConfirm(context, row);
    return (
      <>
        {heading("Restore orders")}
        <Notice error>{confirm.lead}</Notice>
        {wait && <Notice>{wait}</Notice>}
        <div className={columns}>
          <Panel title={"Restore from " + target}>
            <Impact lines={confirm.lines} />
          </Panel>
          <Panel title="Confirm restore">
            <Facts
              facts={[
                ["Target", "team-orders / orders"],
                ["Backup", row.name],
                ["Taken", row.started],
              ]}
            />
            <TypedConfirm
              name="orders"
              confirmLabel="Restore"
              pending={!!restoreReason}
              onConfirm={() =>
                enqueue(restoreNameOf(context, "restore"), row.name)
              }
            />
          </Panel>
        </div>
      </>
    );
  }
  if (screen === "backup") {
    const errors = backupNameErrors(name, context.backupNames);
    return (
      <>
        {heading("Back up orders")}
        <Panel title={target + " · manual backup"}>
          <Field label="Name" value={name} onChange={setName} />
          {backup.waits && <Notice>{backup.waits}</Notice>}
          {errors.length > 0 && <Notice error>{errors.join(" ")}</Notice>}
          <p>{DIRECT_NOTE}</p>
          <button
            className={styles.primary}
            disabled={!!errors.length || !!backup.disabled}
            onClick={() => enqueue(name)}
          >
            Start backup
          </button>
        </Panel>
      </>
    );
  }
  if (screen === "delete") {
    const { goes, stays } = deleteLines(row);
    return (
      <>
        {heading("Delete " + row.name)}
        <Panel title="Deleted">
          <Impact lines={goes} />
        </Panel>
        {stays.length > 0 && (
          <Panel title="Kept">
            <Impact lines={stays} />
          </Panel>
        )}
        <div className={actions}>
          <button className={styles.control} onClick={back}>
            Cancel
          </button>
          <button
            className="min-h-10 rounded-lg bg-bad/10 px-4 font-medium text-bad"
            disabled={!!deleteReason}
            onClick={() => {
              setDeleted(true);
              back();
            }}
          >
            Delete backup
          </button>
        </div>
      </>
    );
  }
  return (
    <>
      <Heading
        tools={
          <button
            className={styles.primary}
            disabled={!!backup.disabled}
            onClick={() => {
              setName(
                freeName(manualBackupName("orders", now), context.backupNames),
              );
              show("backup");
            }}
          >
            <DatabaseBackup size={16} />
            Back up now
          </button>
        }
      >
        orders
      </Heading>
      <p className="text-muted">team-orders · Production · 8.9.23 · Backups</p>
      {queue.length > 0 ? (
        <div
          role="status"
          className="space-y-2 rounded-lg bg-info/10 p-4 text-info"
        >
          {queue.map(({ name, source }, i) => (
            <p key={name}>
              {i ? "Queued" : "Pending"} · {name}
              {source && " from " + source} · Waiting for the operator
            </p>
          ))}
        </div>
      ) : start === "Failed restore" ? (
        <Notice error>
          Restore orders-restore failed. The snapshot is unreadable. The cluster
          stays suspended. Do not resume it. Correct the cause and restore
          again.
        </Notice>
      ) : (
        backup.disabled && <Notice>{backup.disabled}</Notice>
      )}
      {storage.kind !== "none" ? (
        <>
          <div className="grid gap-5 @min-[760px]/content:grid-cols-2">
            <Panel title="Backup storage">
              <Facts
                facts={[
                  ["Secondary storage", target],
                  ["Bucket", bucket.location],
                ]}
              />
              {recovery && (
                <button className={styles.control} onClick={() => show("time")}>
                  <History size={16} />
                  {"disabled" in recovery
                    ? "Check recovery"
                    : "Restore to a point in time"}
                </button>
              )}
            </Panel>
            <Panel
              title="Nightly schedule"
              tools={
                <button
                  className={styles.control}
                  onClick={() => show("schedule")}
                  disabled={!!proposed}
                >
                  Change schedule
                </button>
              }
            >
              <Facts
                facts={[
                  ["Schedule", schedule.schedule + " · UTC"],
                  [
                    "Keep",
                    schedule.retained.completed +
                      " completed · " +
                      schedule.retained.failed +
                      " failed",
                  ],
                ]}
              />
              {proposed && (
                <Notice>
                  Waiting for GitOps · {proposed.schedule} UTC · Keep{" "}
                  {proposed.retained.completed} completed
                </Notice>
              )}
            </Panel>
          </div>
          <Panel
            title="Backup history"
            tools={<span className="text-muted">Nov 10 · UTC</span>}
          >
            {deleted ? (
              <p role="status">Deleted {row.name} from the preview.</p>
            ) : (
              <>
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div>
                    <p className="font-medium">
                      {row.name} <span className="ml-1 text-ok">Completed</span>
                    </p>
                    <p className="mt-1 text-[13px] text-muted">
                      {row.started} · {row.duration} · {row.origin} ·{" "}
                      {row.version}
                    </p>
                  </div>
                  <div className={actions}>
                    <button
                      className={styles.control}
                      disabled={!!restoreReason}
                      onClick={() => show("restore")}
                    >
                      Restore
                    </button>
                    <button
                      className={styles.control}
                      disabled={!!deleteReason}
                      onClick={() => show("delete")}
                    >
                      Delete backup
                    </button>
                  </div>
                </div>
                {restoreReason && <p className="text-warn">{restoreReason}</p>}
                {deleteReason && <p className="text-warn">{deleteReason}</p>}
              </>
            )}
            <details className="border-t border-divider pt-2">
              <summary className="flex min-h-10 flex-wrap items-center gap-2 font-medium">
                orders-manual <span className="text-bad">Failed</span>
                <span className="ml-auto text-[13px] text-muted">
                  01:00 UTC · Details
                </span>
              </summary>
              <p className="text-text-2">
                The bucket refused the upload. Check the write grant before
                retrying.
              </p>
            </details>
          </Panel>
        </>
      ) : (
        <Panel title="Backup history">
          No backups. Choose backup storage when you create the cluster.
        </Panel>
      )}
      <p className="text-[13px] text-muted">{DIRECT_NOTE}</p>
    </>
  );
}

function Impact({ lines }: { lines: string[] }) {
  return (
    <ul className="list-disc space-y-3 pl-5 leading-6 text-text-2 marker:text-muted">
      {lines.map((line) => (
        <li key={line}>{line}</li>
      ))}
    </ul>
  );
}

function TimeRecovery({
  context,
  state,
  onRestore,
}: {
  context: BackupContext;
  state: Extract<ReturnType<typeof pointInTime>, { intervals: unknown }>;
  onRestore: (at: string) => void;
}) {
  const [time, setTime] = useState("2026-11-09T09:30");
  const [rolled, setRolled] = useState(false);
  const at = timestampOf(time);
  const error = pointInTimeError(at, state.intervals, now);
  const confirm = at && pointInTimeConfirm(context, at, state.manual);
  const wait = waitNote(context.running, "restore");
  return (
    <div className={columns}>
      <Panel title="orders · PostgreSQL">
        <p className="text-muted">Recovery window · UTC</p>
        {state.intervals.map(({ from, to }) => (
          <p key={from} className="font-mono text-[13px]">
            {from} → {to ?? now}
          </p>
        ))}
        <Field
          label="Time (UTC)"
          type="datetime-local"
          value={time}
          onChange={(value) => {
            setTime(value);
            setRolled(false);
          }}
        />
        {error ? (
          <Notice error>{error}</Notice>
        ) : (
          confirm && (
            <>
              <Notice error>{confirm.lead}</Notice>
              <Impact lines={confirm.lines} />
            </>
          )
        )}
      </Panel>
      <Panel title={state.manual ? "External rollback" : "Operator recovery"}>
        {wait && <Notice>{wait}</Notice>}
        <p>
          Choose a time that a Zeebe backup covers. A missing backup can leave
          broker volumes empty.
        </p>
        {state.manual && (
          <Check checked={rolled} onChange={setRolled} disabled={!!error}>
            I rolled the database server back to this time
          </Check>
        )}
        <TypedConfirm
          key={time}
          name="orders"
          confirmLabel="Restore"
          pending={!!error || (!!state.manual && !rolled)}
          onConfirm={() => at && onRestore(at)}
        />
      </Panel>
    </div>
  );
}
