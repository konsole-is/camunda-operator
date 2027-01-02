import { useContext, useState } from "react";
import {
  ArrowLeft,
  Box,
  ChevronRight,
  CircleAlert,
  Pin,
  PinOff,
  Plus,
  Search,
} from "lucide-react";
import { cn } from "@/lib/utils";
import {
  Attention,
  Notifications,
  notifications,
  type NoticeFields,
} from "./attention-preview";
import { Facts, summaryGrid } from "./dashboard-parts";
import { Dropdown } from "./dropdown";
import { busyFleet, clusters, issues, type Cluster } from "./fixtures";
import { NewCluster } from "./fleet-preview";
import { Navigation, WorkspaceLink } from "./workspace-navigation";
import type { Scenario } from "./workspace";
import styles from "./dashboard.module.css";

export type FleetRow = Omit<Cluster, "environment"> & {
  environment: string;
  mode?: "Not managed" | "Waiting for resources" | "Unknown";
};

export const identity = (row: FleetRow) => row.namespace + "/" + row.name;
export const clusterPath = (row: FleetRow) =>
  "/fleet/clusters/" + identity(row);

export function sampleFleet(scenario: Scenario): FleetRow[] {
  if (
    scenario === "Stale" ||
    scenario === "Unreadable" ||
    scenario === "Empty" ||
    scenario === "Loading"
  )
    return [];
  const fleet = (scenario === "Busy" ? busyFleet : clusters).map((row) =>
    row.name === "fulfillment"
      ? { ...row, namespace: "team-fulfillment" }
      : row,
  );
  if (scenario === "Quiet")
    return fleet.filter((row) => !row.issue).slice(0, 2);
  if (scenario === "Busy") return fleet;
  if (scenario === "Partial")
    return fleet.map((row) =>
      row.issue === "memory" ? { ...row, issue: undefined } : row,
    );
  const rows: FleetRow[] = [
    ...fleet,
    { ...fleet[0], namespace: "team-west", environment: "Staging" },
    {
      ...fleet[0],
      name: "warehouse",
      namespace: "team-east",
      environment: "No environment",
      mode: "Not managed",
    },
    {
      ...fleet[0],
      name: "claims",
      namespace: "team-intake",
      environment: "Development",
      mode: "Waiting for resources",
    },
    {
      ...fleet[0],
      name: "international-order-fulfillment-and-shipping",
      namespace: "team-logistics",
      environment: "Development",
      mode: "Unknown",
    },
  ];
  if (scenario === "No environments")
    return rows.map((row) => ({ ...row, environment: "No environment" }));
  return rows;
}

function readiness(row: FleetRow) {
  if (row.mode === "Unknown" || row.mode === "Waiting for resources")
    return "Unknown";
  return row.issue === "broker" ? "Not ready" : "Ready";
}
function health(row: FleetRow) {
  if (readiness(row) !== "Ready") return readiness(row);
  return row.issue ? "Ready with warnings" : "Ready without warnings";
}
const groups = [
  ["Ready without warnings", "text-ok"],
  ["Ready with warnings", "text-warn"],
  ["Not ready", "text-bad"],
  ["Unknown", "text-muted"],
];

function Health({
  rows,
  selected,
  choose,
}: {
  rows: FleetRow[];
  selected: string;
  choose: (selection: string) => void;
}) {
  const ready = rows.filter((row) => readiness(row) === "Ready").length;
  const counts = groups.map(
    ([label]) => rows.filter((row) => health(row) === label).length,
  );
  return (
    <section
      className={cn(styles.panel, "@container/health flex flex-col gap-3 p-5")}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2>Cluster health</h2>
        <span className="text-xs text-muted">
          {ready} of {rows.length} ready
        </span>
      </div>
      <div className="flex grow flex-col items-center justify-evenly gap-4 @min-[408px]/health:flex-row">
        <div
          aria-hidden
          className="relative my-2 grid w-[clamp(124px,28cqw,160px)] shrink-0 place-items-center"
        >
          <svg
            viewBox="0 0 120 120"
            className="col-start-1 row-start-1 size-full -rotate-90"
            fill="none"
            strokeWidth="10"
          >
            {groups.map(([label, color], i) => (
              <circle
                key={label}
                pathLength={100}
                cx="60"
                cy="60"
                r="52"
                stroke="currentColor"
                className={cn(
                  color,
                  groups.some(([g]) => g === selected) &&
                    selected !== label &&
                    "opacity-30",
                )}
                strokeDasharray={
                  Math.max(0, (100 * counts[i]) / rows.length - 1) + " 101"
                }
                strokeDashoffset={
                  (-100 * counts.slice(0, i).reduce((a, b) => a + b, 0)) /
                  rows.length
                }
              />
            ))}
          </svg>
          <div className="col-start-1 row-start-1 text-center">
            <div className="font-heading text-3xl font-semibold">
              {rows.length}
            </div>
            <span className="text-xs text-muted">Clusters</span>
          </div>
        </div>
        <div className="w-full max-w-[320px]">
          {groups.map(([label, color], i) => (
            <button
              key={label}
              className="flex min-h-10 w-full items-center gap-2 rounded-lg px-2 text-[13px] hover:bg-panel-2 aria-pressed:bg-panel-2"
              aria-pressed={selected === label}
              onClick={() =>
                choose(selected === label ? "All statuses" : label)
              }
            >
              <span className={cn("size-2 rounded-full bg-current", color)} />
              {label}
              <strong className="ml-auto">{counts[i]}</strong>
            </button>
          ))}
        </div>
      </div>
    </section>
  );
}

function notices(rows: FleetRow[], scenario: Scenario, scope: string) {
  if (scenario === "Quiet" || scenario === "Empty") return [];
  const alerts = notifications(
    scenario === "Busy" ? busyFleet : clusters,
    undefined,
  ).flatMap<NoticeFields & { path: string }>((item) => {
    if ("plane" in item) {
      if (
        scope &&
        !rows.some(
          (row) =>
            !row.mode &&
            row.environment !== "No environment" &&
            (row.environment === "Production") === item.plane.production,
        )
      )
        return [];
      return [
        {
          ...item,
          subject: "platform/" + item.plane.name,
          path: "/fleet/planes/platform/" + item.plane.name,
        },
      ];
    }
    const row = rows.find((row) => identity(row) === identity(item.cluster));
    if (!row?.issue) return [];
    return [
      {
        ...item,
        subject: identity(row),
        scope: row.environment,
        path: clusterPath(row) + (row.issue === "backup" ? "?tab=backups" : ""),
      },
    ];
  });
  if (scenario !== "Busy")
    alerts.push({
      subject: "archive-store",
      scope: "Global · Storage option",
      title: "Backup storage unavailable",
      detail: "The storage provider rejected the connection.",
      age: "5 min",
      priority: 0,
      color: "text-bad",
      icon: CircleAlert,
      path: "/fleet/option",
    });
  return alerts.sort(
    (a, b) => a.priority - b.priority || a.subject.localeCompare(b.subject),
  );
}

type Props = {
  rows: FleetRow[];
  choices: string[];
  colors: ReadonlyMap<string, string>;
  scenario: Scenario;
  path: string;
  tab: string | null;
  scope: string;
  pins: string[];
  togglePin: (id: string) => void;
  retry: () => void;
};

function RowFacts({ row }: { row: FleetRow }) {
  const warning =
    row.issue && row.issue !== "broker" ? issues[row.issue] : undefined;
  if (row.mode === "Waiting for resources")
    return (
      <p>Claim accepted. Waiting for the operator to create the cluster.</p>
    );
  return (
    <Facts
      facts={[
        ["Environment", row.environment],
        [
          "Status",
          row.mode === "Unknown"
            ? "No readiness report"
            : row.issue === "broker"
              ? "One broker is unavailable"
              : row.issue
                ? issues[row.issue].detail
                : "All components ready",
        ],
        ["Version", row.version],
        ["Preset", row.mode === "Not managed" ? "None" : "standard"],
        [
          "Components",
          row.mode === "Unknown"
            ? "Unavailable"
            : row.issue === "broker"
              ? "Brokers 2/3 · Gateway 1/1"
              : "Brokers 3/3 · Gateway 1/1",
        ],
        [
          "Last backup",
          row.issue === "backup"
            ? "Failed · 2 hr ago"
            : row.mode
              ? "No backups"
              : "10 hr ago",
        ],
        ["Warnings", warning?.title ?? "None reported"],
      ]}
    />
  );
}

function PinButton({
  id,
  pins,
  togglePin,
}: Pick<Props, "pins" | "togglePin"> & { id: string }) {
  const pinned = pins.includes(id);
  const Icon = pinned ? PinOff : Pin;
  return (
    <button
      aria-label={(pinned ? "Unpin " : "Pin ") + id}
      onClick={() => togglePin(id)}
      className={styles.icon}
    >
      <Icon size={16} />
    </button>
  );
}

const grid =
  "grid-cols-[minmax(0,1fr)_auto_36px] @min-[740px]/content:grid-cols-[minmax(0,1.4fr)_1fr_1fr_1fr_1fr_36px]";

function ClusterLine({
  row,
  scopeQuery,
  pins,
  togglePin,
}: Pick<Props, "pins" | "togglePin"> & { row: FleetRow; scopeQuery: string }) {
  const [expanded, setExpanded] = useState(false);
  const waiting = row.mode === "Waiting for resources";
  return (
    <div className={cn(styles.row, grid, "py-2")}>
      <div>
        {waiting ? (
          <span className="font-semibold text-text">{row.name}</span>
        ) : (
          <WorkspaceLink
            href={clusterPath(row) + scopeQuery}
            aria-label={identity(row)}
            className="inline-flex min-h-6 items-center gap-2 font-semibold text-text hover:underline"
          >
            <Box size={15} className="shrink-0 text-muted" />
            {row.name}
          </WorkspaceLink>
        )}
        <p className="text-xs text-muted">{row.namespace}</p>
        {row.mode && <p className="text-xs text-muted">{row.mode}</p>}
        {row.issue && (
          <p
            className={cn(
              "text-xs",
              row.issue === "memory" ? "text-warn" : "text-bad",
            )}
          >
            {issues[row.issue].title}
          </p>
        )}
      </div>
      <button
        aria-label={"Status for " + identity(row) + ", " + readiness(row)}
        aria-expanded={expanded}
        onClick={() => setExpanded(!expanded)}
        className={cn(
          "flex min-h-8 items-center gap-1 font-medium",
          groups.find(([name]) => name === health(row))?.[1],
        )}
      >
        {readiness(row)}
        <ChevronRight
          className={expanded ? "rotate-90" : undefined}
          size={14}
        />
      </button>
      <span className="hidden @min-[740px]/content:block">
        {row.environment}
      </span>
      <span className="hidden @min-[740px]/content:block">
        {waiting ? (
          "Pending"
        ) : (
          <>
            {row.version} · {row.mode === "Not managed" ? "None" : "standard"}
          </>
        )}
      </span>
      <span className="hidden @min-[740px]/content:block">
        {waiting
          ? "Pending"
          : row.issue === "backup"
            ? "Failed"
            : row.mode
              ? "No backups"
              : "10 hr ago"}
      </span>
      {!waiting && (
        <PinButton id={identity(row)} pins={pins} togglePin={togglePin} />
      )}
      {expanded && (
        <div className="col-span-full py-2">
          <RowFacts row={row} />
        </div>
      )}
    </div>
  );
}

export function WorkspaceFleet({
  rows,
  choices,
  colors,
  scenario,
  path,
  tab,
  scope,
  pins,
  togglePin,
  retry,
}: Props) {
  const navigate = useContext(Navigation);
  const [search, setSearch] = useState("");
  const [namespace, setNamespace] = useState("All namespaces");
  const [status, setStatus] = useState("All statuses");
  const filtered = rows.filter((row) => !scope || row.environment === scope);
  const matches = filtered.filter(
    (row) =>
      (namespace === "All namespaces" || row.namespace === namespace) &&
      (status === "All statuses" ||
        status === health(row) ||
        status === readiness(row) ||
        (status === "With warnings" &&
          !!row.issue &&
          row.issue !== "broker")) &&
      [row.name, row.namespace, row.environment].some((field) =>
        field.toLowerCase().includes(search.trim().toLowerCase()),
      ),
  );
  function reset(next = "All statuses") {
    setSearch("");
    setNamespace("All namespaces");
    setStatus(next);
  }
  const scopeQuery = scope ? "?environment=" + encodeURIComponent(scope) : "";
  const back = "/fleet" + scopeQuery;
  const backLink = (
    <WorkspaceLink
      className="flex min-h-8 w-fit items-center gap-2 text-muted hover:text-text"
      href={back}
    >
      <ArrowLeft size={15} />
      Back to fleet overview
    </WorkspaceLink>
  );
  if (
    scenario === "Unreadable" ||
    scenario === "Loading" ||
    scenario === "Stale"
  ) {
    const loading = scenario === "Loading";
    return (
      <>
        <h1>
          {path.startsWith("/fleet/planes")
            ? "Management planes"
            : scope || "Fleet overview"}
        </h1>
        <section
          className={cn(styles.panel, "grid justify-items-start gap-3 p-5")}
          role={loading ? "status" : "alert"}
        >
          <h2>
            {loading
              ? "Loading clusters"
              : scenario === "Stale"
                ? "Watch disconnected"
                : "Cannot read clusters"}
          </h2>
          <p className="text-muted">
            {loading
              ? "Waiting for a first report."
              : scenario === "Stale"
                ? "Last update at 10:14 UTC. Current health and alerts are unknown."
                : "The API server denied access. Ask an administrator to check list permissions."}
          </p>
          {!loading && (
            <button className={styles.control} onClick={retry}>
              Retry
            </button>
          )}
        </section>
      </>
    );
  }
  if (path === "/fleet/clusters/new")
    return (
      <NewCluster
        choices={choices}
        colors={colors}
        environment={choices.find((name) => name === scope)}
        back={() => navigate(back)}
      />
    );
  if (path === "/fleet/option")
    return (
      <>
        {backLink}
        <h1>Backup storage · archive-store</h1>
        <p role="alert">
          The storage provider rejected the connection. Ask an administrator to
          check the connection.
        </p>
      </>
    );
  if (path.startsWith("/fleet/clusters/")) {
    const row = rows.find(
      (r) => r.mode !== "Waiting for resources" && clusterPath(r) === path,
    );
    if (!row)
      return (
        <>
          {backLink}
          <h1>Cluster unavailable</h1>
          <p>This cluster no longer exists or you lost access.</p>
        </>
      );
    return (
      <>
        {backLink}
        <div className="flex items-center gap-2">
          <h1>{identity(row)}</h1>
          <PinButton id={identity(row)} pins={pins} togglePin={togglePin} />
        </div>
        <section className={cn(styles.panel, "grid max-w-2xl gap-4 p-5")}>
          <h2>{tab === "backups" ? "Backups" : "Overview"}</h2>
          <RowFacts row={row} />
        </section>
      </>
    );
  }
  const alerts = notices(filtered, scenario, scope);
  const show = (item: { path: string }) =>
    navigate(
      item.path +
        (scope
          ? (item.path.includes("?") ? "&" : "?") +
            "environment=" +
            encodeURIComponent(scope)
          : ""),
    );
  if (path === "/fleet/attention")
    return (
      <Notifications
        key={scope}
        items={alerts}
        show={show}
        back={() => navigate(back)}
      />
    );
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1>{scope || "Fleet overview"}</h1>
          <p className="mt-1 text-muted">
            {filtered.length} clusters · {scope || "All environments"}
          </p>
        </div>
        <WorkspaceLink
          href={"/fleet/clusters/new" + scopeQuery}
          className={styles.primary}
        >
          <Plus size={16} />
          New cluster
        </WorkspaceLink>
      </div>
      {scenario === "Git" && (
        <section className={cn(styles.panel, "grid gap-3 p-5")}>
          <h2>Waiting for GitOps</h2>
          <p>
            <code>team-a/orders</code> · Waiting for the first claim · 2 min ago
          </p>
        </section>
      )}
      {scenario === "Partial" && (
        <p role="alert" className="text-warn">
          Metrics unavailable. CPU and memory warnings are incomplete.
        </p>
      )}
      {scenario === "No environments" && !choices.length && (
        <p className="text-muted">
          No environments configured. This list includes every namespace.
        </p>
      )}
      {(filtered.length > 0 || alerts.length > 0) && (
        <div className={filtered.length ? summaryGrid : undefined}>
          {filtered.length > 0 && (
            <Health rows={filtered} selected={status} choose={reset} />
          )}
          <Attention
            items={alerts}
            show={show}
            viewAll={() => navigate("/fleet/attention" + scopeQuery)}
          />
        </div>
      )}
      {!filtered.length ? (
        <div className={cn(styles.panel, "p-8 text-center")}>
          <h2>No clusters yet</h2>
          <p className="mt-2 text-muted">Create a cluster to get started.</p>
        </div>
      ) : (
        <section aria-label="Clusters" className={styles.panel}>
          <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-4">
            <h2>
              Clusters{" "}
              <span className="ml-1 font-sans text-sm font-medium text-muted">
                {matches.length} of {filtered.length}
              </span>
            </h2>
            <div className="flex w-full flex-wrap gap-2 @min-[800px]/content:w-auto">
              <label className={cn(styles.control, "min-w-36 flex-1")}>
                <Search size={16} />
                <input
                  aria-label="Search clusters"
                  type="search"
                  placeholder="Search clusters"
                  value={search}
                  onChange={(event) => setSearch(event.target.value)}
                />
              </label>
              <Dropdown
                label="Namespace"
                value={namespace}
                options={[
                  "All namespaces",
                  ...new Set(filtered.map((r) => r.namespace)),
                ]}
                onChange={setNamespace}
              />
              <Dropdown
                label="Status"
                value={status}
                options={[
                  "All statuses",
                  "Ready",
                  ...groups.map(([name]) => name),
                  "With warnings",
                ]}
                onChange={setStatus}
              />
            </div>
          </div>
          <div aria-hidden className={cn(styles.row, styles.labels, grid)}>
            <span>Cluster</span>
            <span>Status</span>
            {["Environment", "Version · Preset", "Last backup"].map((label) => (
              <span className="hidden @min-[740px]/content:block" key={label}>
                {label}
              </span>
            ))}
          </div>
          {matches.map((row) => (
            <ClusterLine
              key={identity(row)}
              row={row}
              scopeQuery={scopeQuery}
              pins={pins}
              togglePin={togglePin}
            />
          ))}
          {!matches.length && (
            <div className="grid justify-items-center gap-3 p-6">
              <p>No clusters match these filters.</p>
              <button className={styles.control} onClick={() => reset()}>
                Clear filters
              </button>
            </div>
          )}
        </section>
      )}
    </>
  );
}
