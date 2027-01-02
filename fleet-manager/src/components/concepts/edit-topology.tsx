import {
  AppWindow,
  SlidersHorizontal,
  ArrowLeft,
  Boxes,
  Network,
  RotateCcw,
  Server,
  Workflow,
} from "lucide-react";
import { PROCESS_LABEL } from "@/components/cluster/topology";
import { cn } from "@/lib/utils";
import { Dropdown } from "./dropdown";
import {
  processes,
  workloads,
  type Config,
  type Edit,
  type Configure,
  mode,
  replicasOf,
  requests,
} from "./settings-data";
import styles from "./dashboard.module.css";
import map from "./topology.module.css";

function Layout({
  title,
  modes,
  configure,
  previous,
}: {
  title: string;
  modes: Config;
  configure?: Configure;
  previous?: Config;
}) {
  const boxes = workloads(modes);
  const old = previous && workloads(previous);
  return (
    <section className={cn(styles.panel, "flex flex-col")}>
      <div className="flex items-center justify-between gap-2 px-5 py-4">
        <h2>{title}</h2>
        <span className="text-[13px] text-muted">{boxes.length} workloads</span>
      </div>
      <div className={map.plan}>
        {boxes.map((box) => {
          const before = old?.find((w) => w.process === box.process);
          const changed =
            old &&
            before?.embedded.map((e) => e.process).join() !==
              box.embedded.map((e) => e.process).join();
          const Icon =
            box.process === "zeebe"
              ? Server
              : box.process === "gateway"
                ? Network
                : box.process === "connectors"
                  ? Boxes
                  : AppWindow;
          return (
            <div
              key={box.label}
              className={cn(map.workload, changed && map.changed)}
            >
              <div className="flex flex-wrap items-center gap-2">
                <Icon
                  size={16}
                  className={
                    box.process === "zeebe"
                      ? "text-[var(--violet)]"
                      : "text-info"
                  }
                />
                <span className="font-semibold">{box.label}</span>
                <span
                  className={cn(
                    "ml-auto text-xs",
                    changed ? "font-medium text-accent" : "text-muted",
                  )}
                >
                  {changed ? (before ? "Changed" : "New") : box.workload}
                </span>
              </div>
              <div className="mt-2 flex min-h-7 flex-wrap items-center justify-between gap-2 pl-6">
                <span className="text-xs text-muted">
                  {replicasOf(modes, box.process)} ×{" "}
                  {requests(modes, box.process).cpu} ·{" "}
                  {requests(modes, box.process).memory}
                </span>
                {configure && (
                  <button
                    aria-label={"Configure " + box.label}
                    className={cn(
                      "flex min-h-7 items-center gap-1.5 rounded-md px-2 text-xs font-medium text-accent hover:bg-accent/15",
                      !before && "bg-accent/10",
                    )}
                    onClick={() => configure(box.process)}
                  >
                    <SlidersHorizontal size={13} />
                    Configure
                  </button>
                )}
              </div>
              {box.embedded.length > 0 && (
                <div className="mt-2 flex flex-wrap items-center gap-1.5 pl-6">
                  <span className="text-xs text-muted">Hosts</span>
                  {box.embedded.map((e) =>
                    configure ? (
                      <button
                        key={e.label}
                        className="min-h-7 rounded-md bg-panel-2 px-2 text-xs text-text-2 hover:text-accent"
                        aria-label={"Configure " + e.label}
                        onClick={() => configure(e.process)}
                      >
                        {e.label}
                      </button>
                    ) : (
                      <span
                        key={e.label}
                        className="rounded-md bg-panel-2 px-2 py-1 text-xs text-text-2"
                      >
                        {e.label}
                      </span>
                    ),
                  )}
                </div>
              )}
            </div>
          );
        })}
      </div>
    </section>
  );
}

export function TopologyEditor({
  draft,
  update,
  current,
  back,
  configure,
}: { configure: Configure; current: Config; back: () => void } & Edit) {
  const changed = processes.filter((p) => mode(current, p) !== mode(draft, p));
  const host = mode(draft, "gateway") === "Embedded" ? "brokers" : "gateway";
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-3">
          <Workflow size={19} className="text-accent" />
          <h2>Change topology</h2>
        </div>
        <button className={styles.control} onClick={back}>
          <ArrowLeft size={14} /> Back to overview
        </button>
      </div>
      <div
        className={cn(
          styles.panel,
          "grid grid-cols-1 gap-4 p-5 @min-[335px]/content:grid-cols-2 @min-[790px]/content:grid-cols-4",
        )}
      >
        {processes.map((p) => {
          const hint = "Runs in the " + (p === "gateway" ? "brokers" : host);
          return (
            <div key={p} className="grid gap-2">
              <div className="flex min-h-6 items-center justify-between font-medium">
                {PROCESS_LABEL[p]}
                {mode(draft, p) !== mode(current, p) && (
                  <button
                    aria-label={"Reset " + PROCESS_LABEL[p]}
                    className="grid size-6 place-items-center text-accent"
                    onClick={() =>
                      update(
                        "cluster." + p + ".mode",
                        current.cluster?.[p]?.mode,
                      )
                    }
                  >
                    <RotateCcw size={14} />
                  </button>
                )}
              </div>
              <Dropdown
                label={PROCESS_LABEL[p] + " mode"}
                options={["Standalone", "Embedded"]}
                value={mode(draft, p)}
                hints={{ Standalone: "Own deployment", Embedded: hint }}
                onChange={(next) =>
                  update(
                    "cluster." + p + ".mode",
                    next === mode(current, p)
                      ? current.cluster?.[p]?.mode
                      : next,
                  )
                }
              />
              <p className="text-xs text-muted">
                {mode(draft, p) === "Standalone" ? "Own deployment" : hint}
              </p>
            </div>
          );
        })}
      </div>
      <div className="grid gap-4 @min-[680px]/content:grid-cols-2">
        <Layout title="Current topology" modes={current} />
        <Layout
          title="After changes"
          modes={draft}
          previous={current}
          configure={configure}
        />
      </div>
      {changed.length > 0 && (
        <section
          aria-live="polite"
          className={cn(styles.panel, "space-y-2 p-5")}
        >
          <h2>Workload changes</h2>
          {changed.map((p) => (
            <p key={p} className="text-text-2">
              {mode(draft, p) === "Standalone"
                ? "Creates a deployment and service for " +
                  PROCESS_LABEL[p] +
                  "."
                : "Moves " +
                  PROCESS_LABEL[p] +
                  " into the " +
                  (p === "gateway" ? "brokers" : host) +
                  " and removes its deployment and service."}
            </p>
          ))}
        </section>
      )}
    </>
  );
}
