import { useId, useState, type ReactNode } from "react";
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import { cn } from "@/lib/utils";
import styles from "./dashboard.module.css";

import { isReady, type Cluster, type Environment } from "./fixtures";
const envColor = {
  Production: "bg-info",
  Staging: "bg-[var(--violet)]",
  Development: "bg-warn",
};

export const summaryGrid =
  "grid gap-4 @min-[720px]/content:grid-cols-[minmax(0,1.55fr)_minmax(334px,1fr)]";

export function Badge({ children, ok }: { children: ReactNode; ok: boolean }) {
  return (
    <span
      className={cn(
        "inline-flex w-fit items-center gap-1.5 rounded-full px-2 py-1 text-xs leading-none font-medium whitespace-nowrap",
        ok ? "bg-ok/10 text-ok" : "bg-bad/10 text-bad",
      )}
    >
      <span className="size-1.5 rounded-full bg-current" />
      {children}
    </span>
  );
}

export function EnvironmentName({
  name,
  color,
}: {
  name: Environment;
  color?: string;
}) {
  return (
    <span className="flex items-center gap-2">
      <span
        style={{ backgroundColor: color }}
        className={cn(
          "size-2 rounded-[2px]",
          color === "" ? "bg-muted" : envColor[name],
        )}
      />
      {name}
    </span>
  );
}

export function Readiness({ ready }: { ready: boolean }) {
  return <Badge ok={ready}>{ready ? "Ready" : "Not ready"}</Badge>;
}

export function ClusterReadiness({ cluster }: { cluster: Cluster }) {
  return cluster.config?.suspend ? (
    <Badge ok={false}>Suspended</Badge>
  ) : (
    <Readiness ready={isReady(cluster)} />
  );
}

export function Usage({ cpu, memory }: { cpu: number; memory: number }) {
  const [hours, setHours] = useState(24);
  const id = useId();
  const points = Array.from({ length: 73 }, (_, i) => {
    const ago = ((72 - i) * hours) / 72;
    const t = ago * 2 + cpu / 5;
    const pulse =
      Math.sin(t * 0.41) + 0.55 * Math.sin(t + 0.4) + 0.32 * Math.sin(t * 2.4);
    const minutes = (2160 - Math.round(ago * 60)) % 1440;
    return {
      time: [Math.floor(minutes / 60), minutes % 60]
        .map((n) => String(n).padStart(2, "0"))
        .join(":"),
      CPU:
        i === 72
          ? cpu
          : Math.max(3, Math.round(cpu + pulse * 9 + 4 * Math.sin(i * 2.7))),
      Memory:
        i === 72
          ? memory
          : Math.round(
              memory +
                5 * Math.sin(t * 0.36) +
                pulse * 4 +
                2 * Math.sin(i * 1.6),
            ),
    };
  });
  const series = [
    { key: "CPU", value: cpu, color: "var(--info)" },
    { key: "Memory", value: memory, color: "var(--violet)" },
  ];
  return (
    <section className={cn(styles.panel, "flex flex-col gap-3 p-5")}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2>Pod limits in use</h2>
        <div
          className="flex rounded-lg border border-border bg-bg p-0.5"
          role="group"
          aria-label="Time range"
        >
          {[1, 6, 24].map((h) => (
            <button
              key={h}
              className="min-h-6 rounded-md px-2.5 text-xs font-medium text-muted hover:text-text aria-pressed:bg-panel-2 aria-pressed:text-text"
              aria-pressed={hours === h}
              onClick={() => setHours(h)}
            >
              {h}h
            </button>
          ))}
        </div>
      </div>
      <div className="flex gap-5 text-[13px] text-muted">
        {series.map((s) => (
          <span key={s.key} className="flex items-center gap-1.5">
            <span
              className="h-[3px] w-3 rounded-full"
              style={{ background: s.color }}
            />
            {s.key}{" "}
            <strong className="font-semibold text-text">{s.value}%</strong>
          </span>
        ))}
      </div>
      <div
        className="h-44 text-xs"
        aria-label={`Usage as a percentage of pod limits over ${hours} ${hours === 1 ? "hour" : "hours"} in UTC`}
        role="group"
      >
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart
            data={points}
            margin={{ top: 6, right: 21, bottom: 0, left: 0 }}
          >
            <defs>
              {series.map((s) => (
                <linearGradient
                  key={s.key}
                  id={id + s.key}
                  x1="0"
                  x2="0"
                  y1="0"
                  y2="1"
                >
                  <stop offset="0%" stopColor={s.color} stopOpacity={0.24} />
                  <stop offset="100%" stopColor={s.color} stopOpacity={0.01} />
                </linearGradient>
              ))}
            </defs>
            <CartesianGrid
              vertical={false}
              stroke="var(--border)"
              strokeDasharray="3 4"
            />
            <XAxis
              dataKey="time"
              tickLine={false}
              axisLine={false}
              interval={17}
              height={24}
              tickMargin={9}
              stroke="var(--muted)"
              fontSize={11}
            />
            <YAxis
              width={38}
              tickLine={false}
              axisLine={false}
              stroke="var(--muted)"
              fontSize={11}
              ticks={[0, 25, 50, 75, 100]}
              domain={[0, 100]}
              unit="%"
            />
            <Tooltip
              contentStyle={{
                background: "var(--panel)",
                border: "1px solid var(--border)",
                borderRadius: 8,
              }}
              labelFormatter={(value) => value + " UTC"}
              formatter={(value) => value + "%"}
              cursor={{ stroke: "var(--muted)" }}
            />
            {series.map((s) => (
              <Area
                key={s.key}
                type="monotone"
                dataKey={s.key}
                strokeWidth={2}
                dot={false}
                stroke={s.color}
                fill={`url(#${id + s.key})`}
                isAnimationActive={false}
              />
            ))}
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </section>
  );
}

export function Facts({ facts }: { facts: [string, ReactNode][] }) {
  return (
    <dl className="space-y-3">
      {facts.map(([name, value]) => (
        <div
          key={name}
          className="flex flex-wrap justify-between gap-x-2 gap-y-1"
        >
          <dt className="text-muted">{name}</dt>
          <dd className="font-medium wrap-anywhere text-text-2">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
