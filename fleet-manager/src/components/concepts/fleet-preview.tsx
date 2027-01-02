import {
  Box,
  ArrowLeft,
  ChevronRight,
  CircleAlert,
  CircleCheck,
  Search,
} from "lucide-react";
import { useState } from "react";
import { cn } from "@/lib/utils";
import styles from "./dashboard.module.css";

import {
  ClusterReadiness,
  EnvironmentName,
  summaryGrid,
} from "./dashboard-parts";
import {
  environments,
  issues,
  isReady,
  type Cluster,
  type Environment,
  type OpenCluster,
} from "./fixtures";

import { Attention, type AttentionProps } from "./attention-preview";
import { Dropdown } from "./dropdown";
import { partsOf, podsOf } from "./topology-data";

function PodReadiness({ cluster }: { cluster: Cluster }) {
  const pods = podsOf(partsOf(cluster));
  return (
    <span className="hidden items-center gap-2 whitespace-nowrap @min-[800px]/content:flex">
      <span className="sr-only">Pods ready </span>
      <span className="flex w-11 shrink-0 gap-0.5" aria-hidden>
        {pods.map((p) => (
          <span
            key={p.name}
            className={cn(
              "h-3 flex-1 rounded-[2px]",
              p.ready ? "bg-ok/75" : "bg-bad",
            )}
          />
        ))}
      </span>
      {pods.filter((p) => p.ready).length} / {pods.length}
    </span>
  );
}

export function ClusterList({
  fleet,
  open,
  attention,
}: {
  attention: AttentionProps;
  open: OpenCluster;
  fleet: Cluster[];
}) {
  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState("All statuses");
  const matches = fleet.filter(
    (c) =>
      [c.name, c.namespace, c.environment].some((field) =>
        field.toLowerCase().includes(search.trim().toLowerCase()),
      ) &&
      (filter === "All statuses" ||
        (filter === "Needs attention"
          ? c.issue
          : filter === "Ready"
            ? isReady(c)
            : category(c) === filter)),
  );
  return (
    <>
      <div className={summaryGrid}>
        <FleetHealth
          clusters={fleet}
          filter={filter}
          choose={(name) => {
            setSearch("");
            setFilter(name === filter ? "All statuses" : name);
          }}
        />
        <Attention {...attention} />
      </div>
      <section className={styles.panel}>
        <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-4">
          <h2>
            Clusters{" "}
            <span className="ml-1 font-sans text-sm font-medium text-muted">
              {matches.length}
            </span>
          </h2>
          <div className="flex w-full min-w-0 flex-wrap gap-2 @min-[540px]/content:w-auto">
            <label className={cn(styles.control, "min-w-36 flex-1")}>
              <Search size={16} className="shrink-0 text-muted" />
              <input
                type="search"
                className="placeholder:text-muted"
                placeholder="Search clusters"
                aria-label="Search clusters"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
              />
            </label>
            <Dropdown
              label="Status"
              value={filter}
              onChange={setFilter}
              className="w-52"
              options={[
                "All statuses",
                "Ready",
                ...healthGroups.map((g) => g.name),
                "Needs attention",
              ]}
              dots={{
                Ready: "text-ok",
                "Ready without warnings": "text-ok",
                "Ready with warnings": "text-warn",
                "Not ready": "text-bad",
                "Needs attention": "text-warn",
              }}
            />
          </div>
        </div>
        <div
          className={cn(styles.row, styles.clusters, styles.labels)}
          aria-hidden
        >
          <span>Cluster</span>
          <span className="hidden @min-[540px]/content:block">Environment</span>
          <span>Status</span>
          <span className="hidden @min-[800px]/content:block">Version</span>
          <span className="hidden @min-[800px]/content:block">Pods ready</span>
          <span className="hidden @min-[540px]/content:block">Last backup</span>
          <span />
        </div>
        {matches.map((c) => (
          <button
            className={cn(styles.row, styles.clusters)}
            key={c.name}
            onClick={() => open(c)}
          >
            <span className="flex items-center gap-3 py-1">
              <Box size={17} className="shrink-0 text-muted" />
              <span>
                <span className="block text-sm font-semibold text-text">
                  {c.name}
                </span>
                <span className="text-xs text-muted">{c.namespace}</span>
                {c.issue && c.issue !== "broker" && (
                  <span
                    className={cn(
                      "block text-xs",
                      issues[c.issue].color,
                      c.issue === "backup" ? "@min-[540px]/content:hidden" : "",
                    )}
                  >
                    {issues[c.issue].title}
                  </span>
                )}
              </span>
            </span>
            <span className="hidden @min-[540px]/content:block">
              <EnvironmentName name={c.environment} />
            </span>
            <ClusterReadiness cluster={c} />
            <span className="hidden @min-[800px]/content:block">
              <span className="sr-only">Version </span>
              {c.version}
            </span>
            <PodReadiness cluster={c} />
            <span
              className={cn(
                "hidden items-center gap-1.5 @min-[540px]/content:flex",
                c.issue === "backup" && "text-bad",
              )}
            >
              <span className="sr-only">Last backup </span>
              {c.issue === "backup" ? (
                <>
                  <CircleAlert size={14} />
                  Failed
                </>
              ) : (
                <>
                  <CircleCheck size={14} className="text-muted" />
                  10 hr ago
                </>
              )}
            </span>
            <ChevronRight size={15} className="text-muted" />
          </button>
        ))}
        {!matches.length && (
          <div className="space-y-2 p-8 text-center text-muted">
            <p>No clusters match these filters.</p>
            <button
              className={styles.control}
              onClick={() => {
                setFilter("All statuses");
                setSearch("");
              }}
            >
              Clear filters
            </button>
          </div>
        )}
      </section>
    </>
  );
}

type ClusterEnvironment = Environment | "No environment";

export function NewCluster({
  environment,
  choices = environments,
  back,
}: {
  environment?: ClusterEnvironment;
  choices?: readonly ClusterEnvironment[];
  back: () => void;
}) {
  const [selected, setSelected] = useState<ClusterEnvironment>(
    environment ?? choices[0],
  );
  return (
    <>
      <button
        className="flex min-h-7 w-fit items-center gap-2 text-[13px] text-muted hover:text-text"
        onClick={back}
      >
        <ArrowLeft size={15} /> Back to fleet overview
      </button>
      <h1>New cluster</h1>
      <section className={cn(styles.panel, "grid max-w-2xl gap-5 p-6")}>
        <h2>Cluster identity</h2>
        {choices.length > 0 ? (
          <div className="grid gap-2">
            Environment
            <Dropdown
              label="Environment"
              value={selected}
              options={choices}
              onChange={setSelected}
              dots={{
                Production: "text-info",
                Staging: "text-[var(--violet)]",
                Development: "text-warn",
              }}
            />
          </div>
        ) : (
          <p className="text-muted">No environments configured.</p>
        )}
        <label className="grid gap-2">
          Cluster name
          <input className={styles.control} placeholder="orders" />
        </label>
        <p className="text-[13px] text-muted">
          This preview stops at the first step. It creates no resources.
        </p>
      </section>
    </>
  );
}

const category = (c: Cluster) =>
  !isReady(c)
    ? "Not ready"
    : c.issue
      ? "Ready with warnings"
      : "Ready without warnings";

const healthGroups = [
  { name: "Ready without warnings", color: "text-ok" },
  { name: "Ready with warnings", color: "text-warn" },
  { name: "Not ready", color: "text-bad" },
];
function FleetHealth({
  clusters,
  filter,
  choose,
}: {
  clusters: Cluster[];
  filter: string;
  choose: (name: string) => void;
}) {
  const groups = healthGroups.map((group) => ({
    ...group,
    count: clusters.filter((c) => category(c) === group.name).length,
  }));
  const selection = groups.find((g) => g.name === filter);
  return (
    <section
      className={cn(styles.panel, "@container/health flex flex-col p-5")}
    >
      <div className="flex items-center justify-between gap-2">
        <h2>Cluster health</h2>
        <span className="text-xs text-muted">
          {clusters.filter(isReady).length} of {clusters.length} ready
        </span>
      </div>
      <div className="mt-2 flex grow flex-col items-center justify-evenly gap-2 @min-[385px]/health:flex-row @min-[435px]/health:gap-6">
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
            {groups.map((g, i) => {
              const length = (100 * g.count) / clusters.length;
              const start =
                (100 *
                  groups.slice(0, i).reduce((sum, v) => sum + v.count, 0)) /
                clusters.length;
              return (
                <circle
                  key={g.name}
                  pathLength={100}
                  cx="60"
                  cy="60"
                  r="52"
                  stroke="currentColor"
                  className={cn(
                    g.color,
                    selection && selection !== g && "opacity-20",
                  )}
                  strokeDasharray={`${Math.max(0, length - 1)} ${101 - length}`}
                  strokeDashoffset={-start - 0.5}
                />
              );
            })}
          </svg>
          <div className="col-start-1 row-start-1 text-center">
            <div className="font-heading text-3xl font-semibold">
              {selection?.count ?? clusters.length}
            </div>
            <div className="text-xs text-muted">
              {selection ? "Selected" : "Clusters"}
            </div>
          </div>
        </div>
        <div
          className="w-full max-w-85"
          role="group"
          aria-label="Filter clusters by health"
        >
          {groups.map((g) => (
            <button
              key={g.name}
              onClick={() => choose(g.name)}
              aria-pressed={selection === g}
              className="flex min-h-12 w-full items-center gap-2.5 rounded-lg px-2 text-left text-[13px] text-text-2 hover:bg-panel-2 aria-pressed:bg-panel-2"
            >
              <span
                className={cn(
                  "size-2 shrink-0 rounded-full bg-current",
                  g.color,
                )}
              />
              {g.name}
              <strong className="ml-auto text-base font-semibold text-text">
                {g.count}
              </strong>
              <ChevronRight className="shrink-0 text-muted" size={14} />
            </button>
          ))}
        </div>
      </div>
    </section>
  );
}
