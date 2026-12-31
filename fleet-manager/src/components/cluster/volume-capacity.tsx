"use client";

import { ChevronDown } from "lucide-react";
import { useState } from "react";
import { MetricChart } from "@/components/fleet/metric-chart";
import { formatBytes } from "@/components/fleet/units";
import type {
  MetricsRange,
  VolumeCapacityAnswer,
  VolumeCapacityData,
} from "@/lib/observe/types";

type Volume = VolumeCapacityData["volumes"][number];

const measurement = {
  used: "used space",
  available: "free space",
  capacity: "capacity",
};

function reading(volume: Volume, { start, end }: VolumeCapacityData["window"]) {
  const used = volume.used.find(([t]) => t === end)?.[1];
  const free = volume.free.find(([t]) => t === end)?.[1];
  const first = volume.used.find(([t]) => t === start)?.[1];
  const change =
    used !== undefined && first !== undefined ? used - first : undefined;
  const percent =
    used !== undefined && volume.capacity !== undefined && volume.capacity > 0
      ? (used / volume.capacity) * 100
      : undefined;
  return { volume, used, free, percent, change };
}

/** VolumeCapacity shows the fullest mounted claims first, with history on expansion. */
export function VolumeCapacity({
  data,
  range,
}: {
  data: VolumeCapacityAnswer;
  range: MetricsRange;
}) {
  return (
    <section
      className="min-w-0 rounded-lg border border-border bg-panel p-4 text-sm"
      aria-label="Volume capacity"
    >
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h4 className="font-heading text-base font-semibold">
          Volume capacity
        </h4>
        {typeof data !== "string" && (
          <span className="text-xs text-muted">Fullest first</span>
        )}
      </div>
      {data === "unread" ? (
        <p className="text-muted">Could not read the storage resources.</p>
      ) : data === "unavailable" ? (
        <p className="text-muted">
          Prometheus did not answer the used and free space queries.
        </p>
      ) : (
        <>
          {data.shared && (
            <p className="mt-1 text-xs text-muted">
              Usage includes all users of the shared server.
            </p>
          )}
          {data.failed?.length ? (
            <p className="mt-1 text-xs text-warn">
              Could not read{" "}
              {data.failed.map((stat) => measurement[stat]).join(" and ")} from
              Prometheus.
            </p>
          ) : null}
          <ul className="divide-y divide-divider">
            {data.volumes
              .map((v) => reading(v, data.window))
              .sort((a, b) => (b.percent ?? -1) - (a.percent ?? -1))
              .map((row) => (
                <VolumeRow
                  key={row.volume.name}
                  row={row}
                  data={data}
                  range={range}
                />
              ))}
          </ul>
        </>
      )}
    </section>
  );
}

function VolumeRow({
  row,
  data,
  range,
}: {
  row: ReturnType<typeof reading>;
  data: VolumeCapacityData;
  range: MetricsRange;
}) {
  const [open, setOpen] = useState(false);
  const { volume, used, free, percent, change } = row;
  const empty = !volume.used.length && !volume.free.length;
  return (
    <li>
      <details
        className="group"
        onToggle={(event) => setOpen(event.currentTarget.open)}
      >
        <summary className="grid cursor-pointer list-none grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 rounded py-3 hover:bg-panel-2 focus-visible:outline-info sm:grid-cols-[minmax(8rem,1fr)_minmax(12rem,1.3fr)_5rem_1rem]">
          <span className="flex flex-col">
            <span className="font-medium">
              {data.backend}
              {data.shared && " · Shared"}
            </span>
            <span className="font-mono text-xs wrap-anywhere text-muted">
              {volume.name}
            </span>
          </span>
          <span className="col-span-2 row-start-2 sm:col-span-1 sm:row-auto">
            {empty ? (
              <span className="text-muted">
                {data.failed?.length
                  ? "No readings available"
                  : "No data for this range"}
              </span>
            ) : (
              <>
                <span className="flex flex-wrap items-center justify-between gap-2 tabular-nums">
                  <span className="font-semibold">
                    {percent !== undefined ? Math.round(percent) + "%" : "–"}
                  </span>
                  <span className="text-xs text-text-2">
                    {used !== undefined ? formatBytes(used) : "–"} used ·{" "}
                    {free !== undefined ? formatBytes(free) : "–"} free
                  </span>
                </span>
                {percent !== undefined && (
                  <span className="mt-1 block h-1.5 overflow-hidden rounded-full bg-divider">
                    <span
                      className={`block h-full rounded-full ${percent >= 90 ? "bg-warn" : "bg-info"}`}
                      style={{ width: percent + "%" }}
                    />
                  </span>
                )}
              </>
            )}
          </span>
          <span className="col-start-1 row-start-3 text-xs text-muted tabular-nums sm:col-auto sm:row-auto sm:text-right">
            {change !== undefined && (
              <>
                <span className="text-text-2 sm:block">
                  {change > 0 ? "+" : change < 0 ? "−" : ""}
                  {formatBytes(Math.abs(change))}
                </span>{" "}
                in {range}
              </>
            )}
          </span>
          <ChevronDown
            aria-hidden
            className="col-start-2 row-start-1 size-4 text-muted group-open:rotate-180 sm:col-auto sm:row-auto"
          />
        </summary>
        {open && (
          <div className="pb-3 wrap-anywhere">
            <MetricChart
              title={volume.name}
              unit="bytes"
              window={data.window}
              note="Blue shows used space. Orange shows free space. Gaps indicate missing readings."
              series={[
                { name: "Used", points: volume.used },
                { name: "Free", points: volume.free },
              ]}
            />
          </div>
        )}
      </details>
    </li>
  );
}
