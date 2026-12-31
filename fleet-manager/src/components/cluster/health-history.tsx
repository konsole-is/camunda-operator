"use client";

import { ChevronRight } from "lucide-react";
import { memo, useId, useState } from "react";
import { dateTime, formatClock, secondText } from "@/components/fleet/units";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import type {
  HealthHistoryAnswer,
  HealthInterval,
  MetricsRange,
  Unavailable,
} from "@/lib/observe/types";
import { useHealthHistory } from "@/lib/observe/use-observe";
import { METRICS_RANGE_LABELS } from "./detail-metrics";

const colors = {
  Ready: "bg-ok/65",
  "Not ready": "bg-bad",
  Suspended: "bg-info/70",
  "No data":
    "bg-panel-2 bg-[repeating-linear-gradient(135deg,var(--faint)_0_1px,transparent_1px_4px)]",
} satisfies Record<HealthInterval["state"], string>;

type Answer = Extract<HealthHistoryAnswer, { prometheus: "answered" }>;

export const HealthHistory = memo(function HealthHistory({
  namespace,
  cluster,
  uid,
}: {
  namespace: string;
  cluster: string;
  uid: string | undefined;
}) {
  const [selected, setRange] = useState<MetricsRange>();
  const range = selected ?? "6h";
  const history = useHealthHistory(namespace, cluster, range, uid);
  if (!selected && !history) return null;
  return (
    <HealthHistoryView history={history} range={range} onRange={setRange} />
  );
});

/** Keep the selector mounted while a new range loads so it retains focus. */
export function HealthHistoryView({
  history,
  range,
  onRange,
}: {
  history: HealthHistoryAnswer | Unavailable | undefined;
  range: MetricsRange;
  onRange?: (range: MetricsRange) => void;
}) {
  if (history !== "unavailable" && history?.prometheus === "notConfigured")
    return null;
  const answer =
    history !== "unavailable" && history?.prometheus === "answered"
      ? history
      : undefined;
  return (
    <section
      aria-label="Health history"
      className="min-w-0 rounded-lg border border-border bg-panel p-4"
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap items-baseline gap-x-3">
          <h2 className="font-heading text-base font-semibold">
            Health history
          </h2>
          {answer && (
            <span className="text-xs text-muted">
              As of {dateTime(new Date(answer.range.end).toISOString())}
            </span>
          )}
        </div>
        <label className="flex items-center gap-2 text-sm text-muted">
          Range
          <NativeSelect
            className="w-40 text-text"
            value={range}
            onChange={(e) => onRange?.(e.target.value as MetricsRange)}
          >
            {Object.entries(METRICS_RANGE_LABELS).map(([v, label]) => (
              <NativeSelectOption key={v} value={v}>
                {label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </label>
      </div>
      {answer?.rows.length ? (
        <Timeline {...answer} />
      ) : (
        <p className="mt-3 text-sm text-muted">
          {!history
            ? "Loading health history…"
            : history === "unavailable"
              ? "Could not read the health history."
              : answer
                ? "No health data for this range."
                : "Prometheus did not answer. History is unavailable."}
        </p>
      )}
    </section>
  );
}

function Timeline({ rows, range: { start, end, stepSeconds } }: Answer) {
  const span = end - start;
  return (
    <>
      <div className="my-3 flex flex-wrap gap-3 text-xs text-muted">
        {Object.entries(colors).map(([label, color]) => (
          <span key={label} className="flex items-center gap-1.5">
            <span className={`h-2.5 w-4 rounded-sm ${color}`} />
            {label}
          </span>
        ))}
      </div>
      {rows.map((row, index) => (
        <HistoryRow
          key={`${index}-${row.label}`}
          row={row}
          cluster={index === 0}
          span={span}
        />
      ))}
      <div
        aria-hidden
        className="mt-1 flex justify-between pl-[7.75rem] text-xs text-muted tabular-nums sm:pl-[9.75rem]"
      >
        {[0, 1, 2, 3, 4].map((i) => (
          <span key={i} className="even:hidden sm:even:inline">
            {formatClock(start + (span * i) / 4)}
          </span>
        ))}
      </div>
      <Summary rows={rows} />
      <p className="mt-2 text-xs text-muted">
        This panel samples readiness every {stepSeconds} seconds. It can miss
        short outages between Prometheus scrapes or between samples.
      </p>
    </>
  );
}

function HistoryRow({
  row: { label, intervals },
  cluster,
  span,
}: {
  row: Answer["rows"][number];
  cluster: boolean;
  span: number;
}) {
  const [open, setOpen] = useState(false);
  const id = useId();
  const name = `${label} health intervals`;
  const details = intervals.map((i) => `${i.state} ${when(i)}`);
  const description = details.join(". ");
  return (
    <div className="grid grid-cols-[7rem_minmax(0,1fr)] items-center gap-x-3 text-xs sm:grid-cols-[9rem_minmax(0,1fr)] sm:text-sm">
      <button
        type="button"
        aria-label={name}
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        onClick={() => setOpen(!open)}
        className={`flex min-h-11 cursor-pointer items-center gap-1 rounded text-left wrap-anywhere outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 sm:pointer-fine:min-h-8 ${cluster ? "font-semibold" : "text-text-2"}`}
      >
        <ChevronRight
          aria-hidden
          className={`size-3.5 shrink-0 text-muted ${open ? "rotate-90" : ""}`}
        />
        {label}
      </button>
      <div
        role="img"
        aria-label={`${label}. ${description}`}
        title={description}
        className={`flex overflow-hidden rounded-sm ${cluster ? "h-4" : "h-3"}`}
      >
        {intervals.map((i) => (
          <span
            key={i.start}
            className={colors[i.state]}
            style={{ width: `${(100 * (i.end - i.start)) / span}%` }}
          />
        ))}
      </div>
      {open && (
        <ul
          id={id}
          aria-label={name}
          className="col-span-2 mb-2 space-y-1 rounded bg-panel-2 p-2 text-xs text-text-2 tabular-nums"
        >
          {details.map((text, index) => (
            <li key={intervals[index].start}>{text}</li>
          ))}
        </ul>
      )}
    </div>
  );
}

function when({ start, end }: HealthInterval): string {
  const from = secondText(new Date(start).toISOString());
  const to = secondText(new Date(end).toISOString());
  return `from ${from.slice(0, -4)} to ${to.slice(0, 10) === from.slice(0, 10) ? to.slice(11) : to}`;
}

function duration(ms: number): string {
  const seconds = Math.round(ms / 1000);
  const minutes = Math.floor(seconds / 60);
  if (!minutes) return seconds ? `${seconds} s` : "less than 1 s";
  return seconds % 60 ? `${minutes} min ${seconds % 60} s` : `${minutes} min`;
}

function Summary({ rows }: Pick<Answer, "rows">) {
  const cluster = rows[0].intervals;
  const outages = cluster.filter((i) => i.state === "Not ready");
  const latest = cluster.findLast(
    (i) => i.state === "Suspended" || i.state === "Not ready",
  );
  const affected =
    latest?.state === "Not ready"
      ? rows
          .slice(1)
          .filter((row) =>
            row.intervals.some(
              (i) =>
                i.state === "Not ready" &&
                i.start <= latest.start &&
                i.end >= latest.end,
            ),
          )
          .map((row) => row.label)
      : [];
  const gaps = rows.filter((row) =>
    row.intervals.some((i) => i.state === "No data"),
  );
  const state = latest?.state ?? (gaps.length ? "No data" : "Ready");
  return (
    <div className="mt-3 flex items-start gap-2 border-t border-divider pt-3 text-sm text-text-2">
      <span
        className={`mt-1.5 size-2 shrink-0 rounded-full ${colors[state]}`}
      />
      <div className="min-w-0 wrap-anywhere">
        {latest && (
          <p>
            {new Intl.ListFormat("en").format(["The cluster", ...affected])}{" "}
            {affected.length ? "were" : "was"} {latest.state.toLowerCase()}{" "}
            {when(latest)} ({duration(latest.end - latest.start)}).
          </p>
        )}
        {outages.length > 1 ||
        (outages.length && latest?.state === "Suspended") ? (
          <p>
            Total time not ready for the cluster was{" "}
            {duration(outages.reduce((sum, i) => sum + i.end - i.start, 0))}.
          </p>
        ) : null}
        {!latest && !gaps.includes(rows[0]) && (
          <p>The cluster was ready at every sample.</p>
        )}
        {gaps.length > 0 && (
          <p>
            Some readings are missing for{" "}
            {gaps.map((row) => row.label).join(", ")}.
          </p>
        )}
      </div>
    </div>
  );
}
