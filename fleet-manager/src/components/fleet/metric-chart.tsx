"use client";

import { useId, useState, useSyncExternalStore } from "react";
import {
  CartesianGrid,
  type DotItemDotProps,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import type { Series, TimeRange, Unavailable } from "@/lib/observe/types";
import { dateTime, formatAxis, formatClock } from "./units";

const COLORS = ["var(--info)", "var(--accent)", "var(--ok)", "var(--warn)"];

/** seriesColor gives a legend the same color as the line at index in MetricChart. */
export function seriesColor(index: number) {
  return COLORS[index % COLORS.length];
}

// Recharts keeps the width of each axis label for the life of the page, and
// the label style names no font, so a label measured in the fallback font
// keeps that width.
const CHART_FONT = '400 11px "IBM Plex Sans"';

/**
 * FONT_WAIT_MS is how long a chart waits for its font before it draws in the
 * fallback font.
 */
export const FONT_WAIT_MS = 3000;

/**
 * MetricChart renders nothing for "unavailable". An empty range says "No data for
 * this range". The note appears below the title. With a query window,
 * lines break at missing steps and dots mark isolated readings.
 * To size axis labels, the chart waits up to FONT_WAIT_MS for the app font.
 */
export function MetricChart({
  title,
  unit,
  note,
  series,
  window,
}: {
  title: string;
  unit?: string;
  note?: string;
  series: Series[] | Unavailable;
  window?: TimeRange;
}) {
  const captionId = useId();
  const fontReady = useChartFont();
  if (series === "unavailable") return null;
  const empty = series.every((s) => s.points.length === 0);
  const rows = toRows(series, window);
  return (
    <figure
      aria-labelledby={captionId}
      className="flex min-w-0 flex-col gap-2 rounded-md border border-border bg-panel p-3"
    >
      <figcaption id={captionId} className="text-sm font-medium text-text">
        {title}
        {unit && (
          <span className="ml-1 font-normal text-muted">{`(${unit})`}</span>
        )}
      </figcaption>
      {note && <p className="-mt-1 text-xs text-muted">{note}</p>}
      {empty ? (
        <p className="py-8 text-center text-sm text-muted">
          No data for this range
        </p>
      ) : (
        <div
          role="img"
          aria-label={`${title}, ${series.map((s) => s.name).join(", ")}`}
          className="h-48 w-full"
        >
          {fontReady && (
            <ResponsiveContainer width="100%" height="100%">
              <LineChart
                data={rows}
                margin={{ top: 4, right: 8, bottom: 0, left: 0 }}
              >
                <CartesianGrid stroke="var(--divider)" vertical={false} />
                <XAxis
                  dataKey="time"
                  type="number"
                  scale="time"
                  domain={["dataMin", "dataMax"]}
                  tickFormatter={(t: number) => formatClock(t)}
                  stroke="var(--muted)"
                  fontSize={11}
                />
                <YAxis
                  stroke="var(--muted)"
                  fontSize={11}
                  width={unit === "bytes" ? 72 : 56}
                  tickFormatter={(v: number) => formatAxis(v, unit)}
                />
                <Tooltip
                  contentStyle={{
                    background: "var(--panel-2)",
                    border: "1px solid var(--border)",
                    color: "var(--text)",
                  }}
                  labelFormatter={(t) =>
                    dateTime(new Date(Number(t)).toISOString())
                  }
                  formatter={(value) => formatAxis(Number(value), unit)}
                />
                {series.map((s, i) => (
                  <Line
                    key={s.name}
                    dataKey={seriesKey(i)}
                    name={s.name}
                    stroke={seriesColor(i)}
                    dot={window ? isolatedPoint : false}
                    strokeWidth={1.5}
                    isAnimationActive={false}
                  />
                ))}
              </LineChart>
            </ResponsiveContainer>
          )}
        </div>
      )}
      {!empty && (
        <p className="-mt-1 text-right text-xs text-muted">Time (UTC)</p>
      )}
    </figure>
  );
}

function isolatedPoint({ cx, cy, points, index, stroke }: DotItemDotProps) {
  if (
    cx === undefined ||
    cy === undefined ||
    typeof points[index - 1]?.y === "number" ||
    typeof points[index + 1]?.y === "number"
  )
    return null;
  return <circle cx={cx} cy={cy} r={2.5} fill={stroke} />;
}

function useChartFont(): boolean {
  const [wait] = useState(fontWait);
  return useSyncExternalStore(wait.subscribe, wait.ready, () => false);
}

function fontWait() {
  let over = false;
  return {
    ready: () => over || !document.fonts || document.fonts.check(CHART_FONT),
    subscribe: (changed: () => void) => {
      if (!document.fonts) return () => {};
      let live = true;
      const done = () => {
        if (!live) return;
        over = true;
        changed();
      };
      const timer = setTimeout(done, FONT_WAIT_MS);
      // load, not ready: ready resolves at once when no font load is pending.
      document.fonts.load(CHART_FONT).then(done, done);
      return () => {
        live = false;
        clearTimeout(timer);
      };
    },
  };
}

function toRows(
  series: Series[],
  window?: TimeRange,
): Record<string, number>[] {
  const byTime = new Map<number, Record<string, number>>();
  if (window && window.stepSeconds > 0) {
    for (
      let time = window.start;
      time <= window.end;
      time += window.stepSeconds * 1000
    ) {
      byTime.set(time, { time });
    }
  }
  series.forEach((s, i) => {
    for (const [time, value] of s.points) {
      byTime.set(time, {
        ...(byTime.get(time) ?? { time }),
        [seriesKey(i)]: value,
      });
    }
  });
  return [...byTime.values()].sort((a, b) => a.time - b.time);
}

// A row key, not the series name: a name such as "time" would replace the time.
function seriesKey(index: number): string {
  return `series-${index}`;
}
