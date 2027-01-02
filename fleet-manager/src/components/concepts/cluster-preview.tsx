import {
  ChevronRight,
  CircleCheck,
  Pencil,
  Settings2,
  X,
  CircleAlert,
  Clock3,
  HardDrive,
  History,
  Pin,
} from "lucide-react";
import { useState, useCallback } from "react";
import { cn } from "@/lib/utils";
import styles from "./dashboard.module.css";

import {
  Badge,
  EnvironmentName,
  ClusterReadiness,
  Facts,
  summaryGrid,
} from "./dashboard-parts";
import {
  issues,
  issueOf,
  isReady,
  type Cluster,
  type ClusterPageName,
  clusterTabs,
  type OpenCluster,
} from "./fixtures";

import { Health, Topology } from "./topology-preview";
import {
  partsOf,
  ready,
  warning,
  type Part,
  type Pod,
  type Inspect,
} from "./topology-data";
import { ClaimPanel } from "./claim-preview";
import {
  ComponentSettings,
  reviewErrors,
  type Invalid,
} from "./component-settings";
import { claimAfter } from "@/lib/session";
import type { SchemaGroup } from "@/lib/fields";
import { EndpointsPanel } from "./cluster-panels";
import { ComponentInspector } from "./component-inspector";

import {
  configOf,
  changesOf,
  scheduleLabel,
  versionOf,
  pluginValues,
  writeClaim,
  sessionFor,
  stepsOf,
  type Configure,
  type Write,
} from "./settings-data";
import { SettingsPage, type Section } from "./settings-preview";
import { TopologyEditor } from "./edit-topology";
import { PendingChanges, ReviewPage } from "./review-preview";

const medium = "hidden @min-[540px]/content:block";
const wide = "hidden @min-[800px]/content:block";

function BackupsPanel({
  cluster,
  edit,
}: {
  cluster: Cluster;
  edit: () => void;
}) {
  const config = configOf(cluster);
  const retained = config.attachments?.backupSchedule?.retained;
  const failed = cluster.issue === "backup";
  const runs = [
    ...(failed
      ? [
          {
            name: "before-upgrade",
            origin: "Manual",
            when: "Today, 10:00",
            duration: "2m 11s",
            failed: true,
          },
        ]
      : []),
    ...["Today", "Yesterday", "Nov 8", "Nov 7"].map((day, i) => ({
      name: "nightly-202611" + String(10 - i).padStart(2, "0"),
      origin: "Nightly",
      when: day + ", 02:00",
      duration: ["14m 22s", "11m 07s", "12m 54s", "13m 26s"][i],
      failed: false,
    })),
  ];
  return (
    <>
      <div className="order-last grid gap-4 @min-[650px]/content:order-none @min-[650px]/content:grid-cols-3">
        {[
          {
            title: "Last successful backup",
            value: "Today, 02:00 UTC",
            hint: "nightly-20261110",
            Icon: History,
          },
          {
            title: "Schedule",
            value: scheduleLabel(config),
            hint: retained
              ? "Keep " +
                (retained.completed ?? "default") +
                " completed and " +
                (retained.failed ?? "default") +
                " failed"
              : "No custom retention",
            Icon: Clock3,
          },
          {
            title: "Backup storage",
            value: "s3://" + pluginValues(config)[2] + "/" + cluster.name,
            hint: "eu-west-1 · camunda-backups",
            Icon: HardDrive,
          },
        ].map(({ title, value, hint, Icon }) => (
          <div key={title} className={cn(styles.panel, "p-5")}>
            <div className="flex items-center gap-2 text-[13px] text-muted">
              <Icon size={15} />
              {title}
            </div>
            <p className="mt-3 text-base font-semibold wrap-anywhere">
              {value}
            </p>
            <p className="mt-1 text-[13px] text-muted">{hint}</p>
          </div>
        ))}
      </div>
      <section className={styles.panel}>
        <div className="flex flex-wrap items-center justify-between gap-2 px-5 py-4">
          <h2>Backup history</h2>
          <button className={styles.control} onClick={edit}>
            <Pencil size={14} />
            Edit schedule
          </button>
        </div>
        <div
          className={cn(styles.row, styles.labels, styles.backups)}
          aria-hidden
        >
          <span>Backup</span>
          <span>Phase</span>
          <span className={wide}>Origin</span>
          <span className={medium}>Started (UTC)</span>
          <span className={medium}>Duration</span>
          <span />
        </div>
        {runs.map((run) => (
          <details key={run.name} open={run.failed}>
            <summary className={cn(styles.row, styles.backups)}>
              <span className="text-sm font-medium wrap-anywhere text-text">
                {run.name}
              </span>
              <Badge ok={!run.failed}>
                {run.failed ? "Failed" : "Completed"}
              </Badge>
              <span className={wide}>{run.origin}</span>
              <span className={medium}>{run.when}</span>
              <span className={medium}>{run.duration}</span>
              <ChevronRight size={15} className="text-muted" />
            </summary>
            <div className="space-y-2 border-t border-divider bg-bg/50 p-5 text-[13px]">
              {run.failed && (
                <p className="flex items-center gap-2 text-bad">
                  <CircleAlert size={16} /> {issues.backup.detail}
                </p>
              )}
              <p className="text-muted">
                <span className="@min-[800px]/content:hidden">
                  {run.origin} ·{" "}
                </span>
                <span className="@min-[540px]/content:hidden">
                  {run.when} UTC · {run.duration} ·{" "}
                </span>
                Camunda {cluster.version}
              </p>
              <p>
                {run.failed
                  ? "Failed at SnapshotRecords"
                  : "3 partitions · 30 GiB"}{" "}
                · camunda-backups
              </p>
            </div>
          </details>
        ))}
      </section>
    </>
  );
}

export function ClusterPage({
  cluster: c,
  updateCluster,
  view,
  open,
  pinned,
  onPin,
}: {
  cluster: Cluster;
  view: ClusterPageName;
  updateCluster: (patch: (current: Cluster) => Partial<Cluster>) => void;
  open: OpenCluster;
  pinned: boolean;
  onPin: () => void;
}) {
  const parts = partsOf(c);
  const [section, setSection] = useState<Section>("Release and preset");
  const [returnView, setReturnView] = useState<ClusterPageName>("Settings");
  const [saved, setSaved] = useState(false);
  const current = configOf(c);
  const session = sessionFor(c);
  const draft = claimAfter(session).spec;
  const changes = changesOf(session, draft);
  const [component, setComponent] = useState<SchemaGroup>("operate");
  const [from, setFrom] = useState<ClusterPageName>(
    view === "Component settings" ? "Topology" : "Settings",
  );
  const [generation, reset] = useState(0);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const invalid = useCallback<Invalid>((steps, message) => {
    setErrors((previous) => {
      const key = JSON.stringify(steps);
      if (previous[key] === message) return previous;
      const next = { ...previous };
      if (message) next[key] = message;
      else delete next[key];
      return next;
    });
  }, []);
  const write: Write = (steps, value) => {
    setSaved(false);
    updateCluster((prev) => ({
      draft: writeClaim(sessionFor(prev), steps, value),
    }));
  };
  const update = (path: string, value?: unknown) =>
    write(stepsOf("spec." + path), value);
  const configure: Configure = (next) => {
    setFrom(view);
    setComponent(next);
    open(c, "Component settings");
  };
  const claim = () => open(c, "Claim");
  const settings = (name: Section) => {
    setSection(name);
    open(c, "Settings");
  };
  const topology = () => open(c, "Topology");
  const overview = () => open(c, "Overview");
  const save = () => {
    const { brokers } = partsOf({ ...c, config: draft });
    const nextIssue =
      c.issue === "backup" || !ready(brokers)
        ? c.issue
        : warning(brokers)
          ? "memory"
          : undefined;
    updateCluster(() => ({
      config: draft,
      issue: nextIssue,
      version: versionOf(draft),
      draft: undefined,
    }));
    setSaved(true);
    overview();
  };
  const activeTab =
    view === "Claim diff"
      ? "Claim"
      : view === "Component"
        ? "Overview"
        : view === "Topology" ||
            view === "Review changes" ||
            view === "Component settings"
          ? "Settings"
          : view;
  const [selected, setSelected] = useState<{
    part: Part;
    pod?: Pod;
    app?: string;
  }>();
  const inspect: Inspect = (part, pod, app) => {
    setSelected({ part, pod, app });
    open(c, "Component");
  };
  const affected = parts.brokers.pods.find((p) => !p.ready || p.memory >= 75);
  const issue = issueOf(c);
  return (
    <>
      <div className="flex flex-wrap items-center gap-3">
        <h1>{c.name}</h1>
        <ClusterReadiness cluster={c} />
        <button
          className={cn(styles.control, "ml-auto")}
          aria-pressed={pinned}
          onClick={onPin}
        >
          <Pin size={14} className={pinned ? "fill-accent text-accent" : ""} />
          {pinned ? "Pinned" : "Pin cluster"}
        </button>
      </div>
      <div className="-mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-[13px] text-muted">
        <EnvironmentName name={c.environment} />
        <span>{c.namespace}</span>
        <span>Camunda {c.version}</span>
      </div>
      <nav
        aria-label="Cluster"
        className="flex flex-wrap justify-between gap-2 border-b border-border text-[12px] @min-[420px]/content:justify-start @min-[420px]/content:gap-4 @min-[540px]/content:gap-6 @min-[540px]/content:text-sm"
      >
        {clusterTabs.map((tab) => (
          <button
            key={tab}
            aria-current={tab === activeTab ? "page" : undefined}
            className="flex items-center gap-2 border-b-2 border-transparent pb-3 font-medium text-muted hover:text-text aria-[current]:border-accent aria-[current]:text-text"
            onClick={() => open(c, tab)}
          >
            {tab === "Settings" && (
              <Settings2
                size={15}
                className="hidden @min-[540px]/content:block"
              />
            )}
            {tab}
            {tab === "Claim" && changes.length > 0 && (
              <span className="size-1.5 rounded-full bg-accent" aria-hidden />
            )}
            {tab === "Backups" && c.issue === "backup" && (
              <CircleAlert
                aria-label="Backup failed"
                className="text-bad"
                size={14}
              />
            )}
          </button>
        ))}
      </nav>
      {saved && view === "Overview" && (
        <div
          role="status"
          className="flex items-center gap-2 rounded-lg border border-ok/25 bg-ok/5 px-4 py-2 text-[13px] text-ok"
        >
          <CircleCheck size={16} />
          Saved in this preview. Reload to restore the sample data.
          <button
            aria-label="Dismiss"
            className={cn(styles.icon, "ml-auto")}
            onClick={() => setSaved(false)}
          >
            <X size={14} />
          </button>
        </div>
      )}
      {view === "Component" && (
        <ComponentInspector
          {...(selected ?? { part: parts.brokers })}
          cluster={c}
          close={overview}
          edit={configure}
          claim={claim}
        />
      )}
      {view === "Component settings" && (
        <ComponentSettings
          key={generation}
          cluster={c}
          draft={draft}
          current={current}
          component={component}
          changes={changes}
          write={write}
          invalid={invalid}
          back={{ label: from.toLowerCase(), go: () => open(c, from) }}
          claim={claim}
          topology={topology}
        />
      )}
      {view === "Settings" && (
        <SettingsPage
          section={section}
          select={setSection}
          current={current}
          draft={draft}
          update={update}
          topology={topology}
          configure={configure}
          claim={claim}
        />
      )}
      {view === "Topology" && (
        <TopologyEditor
          current={current}
          draft={draft}
          update={update}
          back={overview}
          configure={configure}
        />
      )}
      {view === "Review changes" && (
        <ReviewPage
          cluster={c}
          draft={draft}
          current={current}
          errors={reviewErrors(c, draft)}
          claim={claim}
          changes={changes}
          back={() => open(c, returnView)}
          save={save}
        />
      )}
      {view === "Backups" && (
        <BackupsPanel cluster={c} edit={() => settings("Backup schedule")} />
      )}
      {view === "Endpoints" && <EndpointsPanel cluster={c} />}
      {(view === "Claim" || view === "Claim diff") && (
        <ClaimPanel
          key={view + generation}
          startDiff={view === "Claim diff" && changes.length > 0}
          cluster={c}
          current={current}
          changes={changes}
          draft={draft}
          update={update}
          write={write}
          invalid={invalid}
          configure={configure}
          topology={topology}
        />
      )}
      {view === "Overview" && current.suspend && (
        <section
          className={cn(
            styles.panel,
            "flex flex-wrap items-center justify-between gap-3 p-5",
          )}
        >
          <p>Workloads are stopped. Resume the cluster on the Claim tab.</p>
          <button className={styles.control} onClick={claim}>
            Edit claim
          </button>
        </section>
      )}
      {view === "Overview" && !current.suspend && (
        <>
          {issue && (
            <div
              className={cn(
                "flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border border-current/20 bg-current/5 px-4 py-2.5",
                issue.color,
              )}
            >
              <issue.icon size={16} />
              <span className="font-semibold">{issue.title}</span>
              <span className="text-[13px] text-text-2">
                {affected && (
                  <span className="font-mono text-xs">{affected.name} · </span>
                )}
                {issue.detail}
              </span>
              <button
                className="ml-auto flex min-h-7 items-center gap-1 text-[13px] font-medium hover:underline"
                onClick={() =>
                  affected
                    ? inspect(parts.brokers, affected)
                    : open(c, "Backups")
                }
              >
                {affected ? "Inspect pod" : "View backups"}{" "}
                <ChevronRight size={14} />
              </button>
            </div>
          )}
          <Topology parts={parts} inspect={inspect} edit={topology} />
          <div className={summaryGrid}>
            <Health parts={parts} inspect={inspect} />
            <section className={cn(styles.panel, "p-5")}>
              <div className="mb-4 flex items-center justify-between">
                <h2>Cluster details</h2>
                <button
                  aria-label="Edit cluster settings"
                  className={styles.icon}
                  onClick={() => settings("Release and preset")}
                >
                  <Pencil size={15} />
                </button>
              </div>
              <Facts
                facts={[
                  [
                    "Claim",
                    <button
                      key="claim"
                      className="flex min-h-6 items-center gap-1 text-accent hover:underline"
                      onClick={claim}
                    >
                      {c.name}
                      <ChevronRight size={14} />
                    </button>,
                  ],
                  ["Preset", current.presetRef],
                  ["Secondary storage", "Elasticsearch"],
                  [
                    "Partitions with a leader",
                    [
                      current.cluster?.zeebe?.partitions ?? 3,
                      current.cluster?.zeebe?.partitions ?? 3,
                    ].join(" / "),
                  ],
                  [
                    "Replication factor",
                    current.cluster?.zeebe?.replicationFactor ?? 3,
                  ],
                  ["Optimize", parts.optimize],
                  [
                    "Last backup",
                    <button
                      key="backup"
                      className={cn(
                        "flex min-h-6 items-center gap-1 hover:underline",
                        c.issue === "backup" && "text-bad",
                      )}
                      onClick={() => open(c, "Backups")}
                    >
                      {c.issue === "backup" ? "Failed" : "10 hr ago"}
                      <ChevronRight size={14} />
                    </button>,
                  ],
                ]}
              />
            </section>
          </div>
          <details className={styles.panel}>
            <summary className="flex items-center justify-between px-5 py-4 font-medium">
              Cluster conditions
              <ChevronRight size={16} className="text-muted" />
            </summary>
            {["Ready", "ZeebeReady", "GatewayReady", "ConnectorsReady"].map(
              (name) => {
                const ok =
                  isReady(c) || (name !== "Ready" && name !== "ZeebeReady");
                return (
                  <div
                    key={name}
                    className="flex flex-wrap items-center gap-x-3 gap-y-1 border-t border-divider px-5 py-3 text-[13px]"
                  >
                    <span className="w-36">{name}</span>
                    <Badge ok={ok}>{ok ? "True" : "False"}</Badge>
                    {!ok && <span className="text-muted">{issue?.detail}</span>}
                  </div>
                );
              },
            )}
          </details>
        </>
      )}
      {changes.length > 0 && view !== "Review changes" && (
        <PendingChanges
          changes={changes}
          invalid={Object.keys(errors).length > 0}
          claim={
            activeTab === "Claim" || view === "Component settings"
              ? undefined
              : claim
          }
          discard={() => {
            updateCluster(() => ({ draft: undefined }));
            reset((n) => n + 1);
            if (
              view === "Component settings" &&
              component === "optimize" &&
              !current.attachments?.optimize
            )
              claim();
          }}
          review={() => {
            setReturnView(view);
            open(c, "Review changes");
          }}
        />
      )}
    </>
  );
}
