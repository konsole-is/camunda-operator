import { MetricChart, seriesColor } from "@/components/fleet/metric-chart";
import { formatAxis, formatClock } from "@/components/fleet/units";
import type { ExporterLagData } from "@/lib/observe/types";

/** ExporterLag shows the wait per partition. Only the last step supplies the legend values. */
export function ExporterLag({ data }: { data: ExporterLagData }) {
  const { series, window } = data;
  if (series === "unavailable") {
    return (
      <div className="rounded-lg border border-border bg-panel p-4">
        <h4 className="font-heading font-semibold">Exporter lag</h4>
        <p className="text-sm text-muted">
          Could not load exporter lag from Prometheus.
        </p>
      </div>
    );
  }

  const latest = series.map(({ name, points }) => {
    const last = points.at(-1);
    return { name, value: last?.[0] === window.end ? last[1] : undefined };
  });
  let highest: { name: string; value: number } | undefined;
  for (const { name, value } of latest) {
    if (value !== undefined && (!highest || value > highest.value)) {
      highest = { name, value };
    }
  }
  const time = `${formatClock(window.end)} UTC`;
  const measure =
    "Five-minute mean delay from record write to the start of an export attempt. Each retry counts separately.";
  const note = highest
    ? `${measure} ${highest.name} had the longest wait at ${time} (${formatAxis(highest.value)} s).`
    : series.length
      ? `${measure} No samples at ${time}.`
      : "Prometheus returned no lag samples. Idle partitions leave gaps.";

  return (
    <div className="flex min-w-0 flex-col gap-2 rounded-lg border border-border bg-panel p-4 [&_figure]:border-0 [&_figure]:p-0 [&_figcaption]:font-heading [&_figcaption]:text-base [&_figcaption]:font-semibold">
      <MetricChart
        title="Exporter lag"
        unit="seconds"
        note={note}
        series={series}
        window={window}
      />
      {latest.length > 0 && (
        <ul
          aria-label={`Exporter lag at ${time}`}
          className="flex flex-wrap justify-center gap-x-4 gap-y-1 text-xs text-text-2"
        >
          {latest.map(({ name, value }, i) => (
            <li key={name} className="flex min-w-0 items-center gap-1.5">
              <span
                className="h-0.5 w-4 shrink-0"
                style={{ backgroundColor: seriesColor(i) }}
              />
              <span className="wrap-anywhere">{name}</span>
              <span className="shrink-0 font-semibold">
                {value === undefined ? "No sample" : `${formatAxis(value)} s`}
              </span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
