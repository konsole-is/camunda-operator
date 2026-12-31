import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { type ComponentProps, useState } from "react";
import { fn } from "storybook/test";
import type { MetricChartData, Series } from "@/lib/observe/types";
import { DetailMetricsView } from "./detail-metrics";
import { brokers, pod, usage } from "./fixtures";

const start = Date.parse("2026-10-30T11:00:00Z");
const GiB = 1024 ** 3;

// sine gives one series for each broker, 30 points 2 minutes apart.
function sine(base: number, swing: number): Series[] {
  return brokers.map((p, n) => ({
    name: p.metadata.name,
    points: Array.from({ length: 30 }, (_, i): [number, number] => [
      start + i * 120_000,
      base * (1 + n * 0.15) + swing * Math.sin((i + n * 3) / 4),
    ]),
  }));
}

const brokerUsage = [
  usage("orders-zeebe-0", 0.8, 2.6),
  usage("orders-zeebe-1", 1.1, 3.1),
  usage("orders-zeebe-2", 0.4, 1.4),
].map((u) => ({
  ...u,
  cpu: { ...u.cpu, requestCores: 1 },
  memory: { ...u.memory, requestBytes: 2 * GiB },
}));

const brokerCharts: MetricChartData[] = [
  { label: "CPU", unit: "cores", source: "", series: sine(0.8, 0.2) },
  {
    label: "Memory",
    unit: "bytes",
    source: "",
    series: sine(2 * GiB, 0.4 * GiB),
  },
  {
    label: "Process instances activated",
    unit: "instances/s",
    source: "",
    series: sine(40, 12),
  },
];

const lagWindow = { start, end: start + 3_600_000, stepSeconds: 30 };
const lagSeries: Series[] = [1, 2, 3].map((partition) => ({
  name: `Partition ${partition}`,
  points: Array.from({ length: 121 }, (_, i) => [
    start + i * 30_000,
    partition * 2 +
      Math.sin(i / 5) +
      (partition === 2 ? Math.max(0, i - 100) * 2 : 0),
  ]),
}));
const throughput = {
  label: "Records processed",
  unit: "records/s",
  source: "",
  series: sine(360, 40),
};

// DetailMetricsViewHarness keeps the picked range, as the Metrics tab does.
// The charts stay the same, because the story has no Prometheus to ask.
function DetailMetricsViewHarness(
  props: ComponentProps<typeof DetailMetricsView>,
) {
  const [range, setRange] = useState(props.range);
  return (
    <DetailMetricsView
      {...props}
      range={range}
      onRange={(value) => {
        props.onRange?.(value);
        setRange(value);
      }}
    />
  );
}

const meta = {
  title: "cluster/DetailMetrics",
  component: DetailMetricsView,
  args: { pods: brokers, usage: brokerUsage, range: "1h", onRange: fn() },
  render: (args) => <DetailMetricsViewHarness key={args.range} {...args} />,
} satisfies Meta<typeof DetailMetricsView>;
export default meta;
type Story = StoryObj<typeof meta>;

export const ChartsOfTheBrokers: Story = {
  name: "Charts of the brokers",
  args: {
    charts: {
      prometheus: "answered",
      charts: [
        ...brokerCharts,
        throughput,
        {
          label: "Requests dropped by backpressure",
          unit: "requests/s",
          source: "",
          series: sine(2, 2),
        },
        {
          label: "Partition health",
          source: "",
          series: sine(1, 0).slice(0, 1),
        },
      ],
      errors: [],
      volumeCapacity: {
        backend: "Brokers",
        shared: false,
        window: lagWindow,
        volumes: brokers.map((broker, index) => {
          const used = [74, 95, 48][index];
          const points = (free: boolean): Series["points"] =>
            Array.from({ length: 121 }, (_, i): [number, number] => {
              const amount = used - (120 - i) / 80;
              return [start + i * 30_000, (free ? 100 - amount : amount) * GiB];
            }).filter((_, i) => index !== 1 || i < 53 || i > 71);
          return {
            name: "data-" + broker.metadata.name,
            capacity: 100 * GiB,
            used: points(false),
            free: points(true),
          };
        }),
      },
      exporterLag: { window: lagWindow, series: lagSeries },
    },
  },
};

export const GapsInExporterLag: Story = {
  name: "Gaps in exporter lag",
  args: {
    charts: {
      prometheus: "answered",
      charts: [throughput],
      errors: [],
      exporterLag: {
        window: lagWindow,
        series: lagSeries.map(({ name, points }, n) => ({
          name,
          points: points.filter(
            (_, i) => i < 40 || (i > 65 && (n !== 0 || i < 100)),
          ),
        })),
      },
    },
  },
};

export const NoLagSamples: Story = {
  name: "No lag samples",
  args: {
    charts: {
      prometheus: "answered",
      charts: brokerCharts.slice(0, 2),
      errors: [],
      hiddenForVersion: { version: "8.10.0" },
      exporterLag: { window: lagWindow, series: [] },
    },
  },
};

export const ExporterLagUnavailable: Story = {
  name: "Exporter lag unavailable",
  args: {
    charts: {
      prometheus: "answered",
      charts: [throughput],
      errors: [],
      exporterLag: { window: lagWindow, series: "unavailable" },
    },
  },
};

export const PrometheusNotConfigured: Story = {
  name: "Prometheus not configured",
  args: { charts: { prometheus: "notConfigured" } },
};

export const NoCamundaChartsForTheVersion: Story = {
  name: "No Camunda charts for the version",
  args: {
    charts: {
      prometheus: "answered",
      charts: brokerCharts.slice(0, 2),
      errors: [],
      hiddenForVersion: { version: "8.11.0" },
    },
  },
};

export const NoMetricsServer: Story = {
  name: "No metrics server",
  args: {
    usage: "unavailable",
    charts: {
      prometheus: "answered",
      charts: brokerCharts.slice(0, 1),
      errors: [],
    },
    range: "6h",
  },
};

export const ARequestQueryThatDoesNotRender: Story = {
  name: "A request query that does not render",
  args: {
    pods: [pod("rustfs-0", "pool-a-1")],
    usage: [usage("rustfs-0", 0.2, 0.6)],
    charts: {
      prometheus: "answered",
      charts: [
        {
          label: "Requests",
          unit: "req/s",
          source: "rustfs-bucket",
          declaredBy: "Bucket on RustFS",
          series: sine(120, 30)
            .slice(0, 1)
            .map((s) => ({ ...s, name: "rustfs-0" })),
        },
      ],
      errors: [
        {
          label: "Latency",
          declaredBy: "Bucket on RustFS",
          error: 'output "bucket" has no value',
        },
      ],
    },
  },
};
