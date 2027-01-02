import {
  Activity,
  SlidersHorizontal,
  ChevronRight,
  CircleAlert,
  CircleCheck,
  List,
  Workflow,
} from "lucide-react";
import { useState } from "react";
import { cn } from "@/lib/utils";
import { Readiness } from "./dashboard-parts";
import styles from "./dashboard.module.css";
import map from "./topology.module.css";
import {
  podsOf,
  podCount,
  ready,
  warning,
  type Inspect,
  type Part,
  type Parts,
} from "./topology-data";

function podSummary(part: Part) {
  return part.pods.length === 1 && ready(part)
    ? "1 pod ready"
    : podCount(part) + " pods ready";
}

function Node({ part, inspect }: { part: Part; inspect: Inspect }) {
  const Icon = part.icon;
  const healthy = ready(part);
  const attention = warning(part);
  return (
    <div
      className={cn(map.node, !healthy && map.failed, attention && map.warning)}
    >
      <button
        className="group flex grow flex-col justify-center gap-3 p-3 text-left"
        onClick={() => inspect(part)}
      >
        <span className="flex items-center gap-2.5">
          <span
            className={cn(
              "grid size-8 shrink-0 place-items-center rounded-lg bg-current/10",
              part.color,
            )}
          >
            <Icon size={17} />
          </span>
          <span className="min-w-0 grow">
            <span className="block leading-5 font-semibold group-hover:underline">
              {part.name}
            </span>
            <span className="text-xs text-muted">{part.kind}</span>
          </span>
          <ChevronRight className="shrink-0 text-muted" size={14} />
        </span>
        <span
          className={cn(
            "flex items-center gap-1.5 text-xs font-medium",
            !healthy ? "text-bad" : attention ? "text-warn" : "text-ok",
          )}
        >
          {healthy && !attention ? (
            <CircleCheck size={14} />
          ) : (
            <CircleAlert size={14} />
          )}
          {part.pods.length ? podSummary(part) : "Ready"}
        </span>
      </button>
      {part.pods.length > 0 && (
        <div className="border-t border-divider py-1.5">
          {part.pods.map((pod) => (
            <button
              key={pod.name}
              title={pod.name}
              className={cn(
                "flex w-full items-center gap-2 px-3 py-1.5 text-left font-mono text-[11px] wrap-anywhere hover:bg-panel-2",
                !pod.ready
                  ? "text-bad"
                  : pod.memory >= 75
                    ? "text-warn"
                    : "text-text-2",
              )}
              onClick={() => inspect(part, pod)}
            >
              <span
                className={cn(
                  "size-1.5 shrink-0 rounded-full",
                  !pod.ready
                    ? "bg-bad"
                    : pod.memory >= 75
                      ? "bg-warn"
                      : "bg-ok",
                )}
              />
              <span className={map.podLabel}>
                <span>{pod.name.slice(0, -pod.id.length)}</span>
                {pod.id}
              </span>
              <span className="sr-only">
                {!pod.ready
                  ? "Not ready"
                  : pod.memory >= 75
                    ? "High memory usage"
                    : "Ready"}
              </span>
              {(!pod.ready || pod.memory >= 75) && (
                <CircleAlert size={13} className="ml-auto shrink-0" />
              )}
            </button>
          ))}
        </div>
      )}
      {!!part.apps?.length && (
        <div className="border-t border-divider px-3 py-2 text-xs">
          <div className="mb-1 text-muted">Embedded apps</div>
          <div className="flex flex-wrap gap-x-2">
            {part.apps.map((app) => (
              <button
                key={app}
                className="min-h-6 font-medium text-info hover:underline"
                onClick={() => inspect(part, undefined, app)}
              >
                {app}
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function Wires({
  branch = false,
  reverse = false,
}: {
  branch?: boolean;
  reverse?: boolean;
}) {
  return (
    <svg
      className={cn(map.wires, reverse && "rotate-180")}
      aria-hidden
      viewBox="0 0 100 100"
      preserveAspectRatio="none"
    >
      <path
        vectorEffect="non-scaling-stroke"
        stroke="currentColor"
        strokeWidth="1.5"
        fill="none"
        d={
          branch
            ? "M0 50 H30 Q50 50 50 44 V29 Q50 23 70 23 H100 M30 50 Q50 50 50 56 V71 Q50 77 70 77 H100"
            : "M0 50 H100"
        }
      />
    </svg>
  );
}

function ComponentList({ parts, inspect }: { parts: Parts; inspect: Inspect }) {
  return (
    <div>
      {parts.all.map((part) => (
        <button
          key={part.name}
          className="flex min-h-15 w-full items-center gap-3 border-t border-divider px-4 py-2 text-left hover:bg-panel-2"
          onClick={() => inspect(part)}
        >
          <part.icon size={16} className={part.color} />
          <span className="grow">
            <span className="block font-medium">{part.name}</span>
            <span className="block text-xs text-muted">
              {part.kind}
              {!!part.apps?.length && " · " + part.apps.join(", ")}
            </span>
          </span>
          <span className="hidden text-[13px] text-muted @min-[540px]/content:block">
            {part.pods.length > 0 && podSummary(part)}
          </span>
          {warning(part) && (
            <CircleAlert
              size={15}
              aria-label="High memory usage"
              className="text-warn"
            />
          )}
          <Readiness ready={ready(part)} />
          <ChevronRight size={14} className="text-muted" />
        </button>
      ))}
      <p className="px-5 py-3 text-[13px] text-muted">
        Optimize · {parts.optimize}
      </p>
    </div>
  );
}

export function Topology({
  edit,
  parts,
  inspect,
}: {
  parts: Parts;
  edit: () => void;
  inspect: Inspect;
}) {
  const [list, setList] = useState(false);
  const pods = podsOf(parts);
  return (
    <section className={styles.panel} aria-label="Topology">
      <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-3.5">
        <div className="flex items-center gap-3">
          <h2>Topology</h2>
          <span className="text-[13px] text-muted">
            {pods.filter((p) => p.ready).length} / {pods.length} pods ready
          </span>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          <div
            role="group"
            aria-label="Topology view"
            className="flex rounded-lg border border-border bg-bg p-0.5"
          >
            {[
              { label: "Map", Icon: Workflow },
              { label: "List", Icon: List },
            ].map(({ label, Icon }) => (
              <button
                key={label}
                aria-pressed={list === (label === "List")}
                onClick={() => setList(label === "List")}
                className="flex min-h-7 items-center gap-1.5 rounded-md px-2.5 text-xs font-medium text-muted hover:text-text aria-pressed:bg-panel-2 aria-pressed:text-text"
              >
                <Icon size={14} />
                {label}
              </button>
            ))}
          </div>
          <button className={styles.control} onClick={edit}>
            <SlidersHorizontal size={14} />
            Change topology
          </button>
        </div>
      </div>
      {list ? (
        <ComponentList parts={parts} inspect={inspect} />
      ) : (
        <div className={cn(map.canvas, !parts.services.length && map.embedded)}>
          <div className={map.stack}>
            <Node part={parts.access} inspect={inspect} />
            {parts.connectors && (
              <Node part={parts.connectors} inspect={inspect} />
            )}
          </div>
          <Wires branch={!!parts.connectors} reverse />
          {parts.services.length > 0 && (
            <>
              <div className={map.services}>
                {parts.services.map((part) => (
                  <Node key={part.name} part={part} inspect={inspect} />
                ))}
              </div>
              <Wires />
            </>
          )}
          <Node part={parts.brokers} inspect={inspect} />
          <Wires branch />
          <div className={map.stack}>
            <Node part={parts.storage} inspect={inspect} />
            <Node part={parts.backup} inspect={inspect} />
          </div>
        </div>
      )}
    </section>
  );
}

export function Health({ parts, inspect }: { parts: Parts; inspect: Inspect }) {
  const [hours, setHours] = useState(6);
  return (
    <section className={cn(styles.panel, "flex flex-col p-5")}>
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
        <h2>Health history</h2>
        <div
          className="flex rounded-lg border border-border bg-bg p-0.5"
          role="group"
          aria-label="History range"
        >
          {[1, 6, 24].map((h) => (
            <button
              key={h}
              className="min-h-6 rounded-md px-2.5 text-xs font-medium text-muted hover:text-text aria-pressed:bg-panel-2 aria-pressed:text-text"
              onClick={() => setHours(h)}
              aria-pressed={hours === h}
            >
              {h}h
            </button>
          ))}
        </div>
      </div>
      {parts.all.map((part) => {
        const down = !ready(part);
        const description = down
          ? "Not ready for the last 12 minutes"
          : "Ready throughout";
        return (
          <button
            key={part.name}
            className="flex min-h-8 items-center gap-2 rounded text-left text-[13px] text-text-2 hover:bg-panel-2"
            onClick={() => inspect(part)}
          >
            <span className="w-[38%] max-w-36">{part.name}</span>
            <span
              className={map.history}
              title={description}
              role="img"
              aria-label={description}
            >
              {down && (
                <span style={{ width: (12 / (hours * 60)) * 100 + "%" }} />
              )}
            </span>
            <span
              className={cn(
                "w-16 shrink-0 text-right text-xs",
                down ? "text-bad" : "text-ok",
              )}
            >
              {down ? "Not ready" : "Ready"}
            </span>
          </button>
        );
      })}
      <div className="mt-3 flex flex-wrap items-center gap-2 text-xs text-muted">
        <Activity size={14} /> Last {hours === 1 ? "hour" : hours + " hours"} ·
        ends at 12:00 UTC
      </div>
    </section>
  );
}
