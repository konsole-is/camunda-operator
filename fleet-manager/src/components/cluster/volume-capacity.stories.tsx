import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { useState } from "react";
import { expect, userEvent } from "storybook/test";
import type {
  MetricsRange,
  Series,
  VolumeCapacityData,
} from "@/lib/observe/types";
import { ComponentDetailView, type DetailTab } from "./component-detail";
import { DetailMetricsView } from "./detail-metrics";
import { now, pod, usage } from "./fixtures";

const GiB = 1024 ** 3;
const end = Date.parse(now);

function StorageMetrics({
  backend,
}: {
  backend: VolumeCapacityData["backend"];
}) {
  const [range, setRange] = useState<MetricsRange>("6h");
  const [tab, setTab] = useState<DetailTab>("metrics");
  const hours = parseInt(range);
  const start = end - hours * 3600000;
  const stepSeconds = { "1h": 30, "6h": 120, "24h": 300 }[range];
  const shared = backend === "PostgreSQL";
  const broker = backend === "Brokers";
  const name = broker
    ? "orders-zeebe-0"
    : shared
      ? "shared-pg-1"
      : "orders-es-default-0";
  const pods = [pod(name, "pool-a-1")];
  const readings = [usage(name, 0.7, 1.5)];
  const ready = {
    type: "Ready",
    status: "True",
    reason: "Healthy",
    message: "",
    lastTransitionTime: now,
  } as const;
  function volume(name: string, size: number, used: number, partial = false) {
    const points = (free: boolean): Series["points"] => {
      const result: Series["points"] = [];
      for (let time = start; time <= end; time += stepSeconds * 1000) {
        const elapsed = (time - start) / (end - start);
        if (partial && elapsed > 0.42 && elapsed < 0.58) continue;
        const value = used - ((end - time) / 3600000) * 0.25;
        result.push([time, (free ? size - value : value) * GiB]);
      }
      return result;
    };
    return {
      name,
      capacity: size * GiB,
      used: points(false),
      free: points(true),
    };
  }
  const volumes = shared
    ? [
        volume(name, 100, 47),
        volume(name + "-wal", 16, 15, true),
        { name: name + "-tablespace", used: [], free: [] },
      ]
    : [volume((broker ? "data-" : "elasticsearch-data-") + name, 128, 95)];
  return (
    <ComponentDetailView
      title={broker ? "Brokers" : "Secondary storage"}
      subtitle={broker ? undefined : backend}
      now={now}
      ready={ready}
      conditions={[ready]}
      pods={pods}
      usage={readings}
      tab={tab}
      onTab={setTab}
      metricsTab={
        <DetailMetricsView
          pods={pods}
          usage={readings}
          range={range}
          onRange={setRange}
          charts={{
            prometheus: "answered",
            charts: [],
            errors: [],
            volumeCapacity: {
              backend,
              shared,
              window: { start, end, stepSeconds },
              volumes,
            },
          }}
        />
      }
    />
  );
}

const meta = {
  title: "cluster/VolumeCapacity",
  component: StorageMetrics,
  args: { backend: "Brokers" },
} satisfies Meta<typeof StorageMetrics>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Brokers: Story = {};
export const Elasticsearch: Story = { args: { backend: "Elasticsearch" } };
export const SharedPostgreSQL: Story = {
  args: { backend: "PostgreSQL" },
  play: async ({ canvas }) => {
    await userEvent.selectOptions(
      canvas.getByRole("combobox", { name: "Range" }),
      "24h",
    );
    await userEvent.click(canvas.getByText("shared-pg-1-wal"));
    await expect(
      await canvas.findByRole("img", { name: "shared-pg-1-wal, Used, Free" }),
    ).toBeVisible();
    await expect(canvas.getAllByText("+6 GiB")).toHaveLength(2);
  },
};
