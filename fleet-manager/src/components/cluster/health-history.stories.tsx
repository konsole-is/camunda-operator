import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { useState } from "react";
import type { CamundaClusterSpec } from "@/generated/crds/camundacluster";
import type { Resource } from "@/lib/k8s/kinds";
import { COMPONENT_LABEL } from "@/lib/labels";
import type {
  HealthHistoryAnswer,
  HealthInterval,
  MetricsRange,
} from "@/lib/observe/types";
import { componentCards, overviewHref, sectionCards } from "./cards";
import { ComponentCards } from "./component-card";
import { now } from "./fixtures";
import { HealthHistoryView } from "./health-history";
import { OverviewConditions } from "./overview-conditions";

const end = Date.parse(now);
const ready = {
  status: "True",
  reason: "Healthy",
  message: "",
  lastTransitionTime: now,
} as const;
const pods = [
  "zeebe",
  "zeebe",
  "zeebe",
  "gateway",
  "gateway",
  "connectors",
].map(
  (component, i) =>
    ({
      kind: "Pod",
      metadata: {
        name: `orders-${component}-${i}`,
        labels: { [COMPONENT_LABEL]: component },
      },
      status: {
        phase: "Running",
        conditions: [{ type: "Ready", status: "True" }],
      },
    }) as Resource<"Pod">,
);
const cards = [
  ...componentCards({
    spec: { connectors: { enabled: true } } as CamundaClusterSpec,
    pods,
    conditions: ["ZeebeReady", "GatewayReady", "ConnectorsReady"].map(
      (type) => ({ type, ...ready }),
    ),
    usage: pods.map((p) => ({
      pod: p.metadata!.name!,
      cpu: { usedCores: 0.4, limitCores: 1 },
      memory: { usedBytes: 1024 },
    })),
    partitions: [1, 2, 3].map((partition) => ({
      partition,
      leader: "orders-zeebe-0",
      followers: [],
      health: "healthy",
    })),
  }),
  ...sectionCards([
    {
      id: "section:secondary-storage",
      section: "secondary-storage",
      label: "Secondary storage",
      order: 1,
      selection: {
        section: "secondary-storage",
        registration: "search-server",
      },
      request: {
        kind: "PluginRequest",
        metadata: { name: "orders-storage" },
        status: { summary: [{ label: "Backend", value: "Elasticsearch" }] },
      } as Resource<"PluginRequest">,
      condition: ready,
    },
  ]),
];

function history(
  range: MetricsRange,
  example: "outage" | "suspended" | "partial",
): HealthHistoryAnswer {
  const start = end - Number.parseInt(range) * 3600000;
  const from = end - 36 * 60000;
  const to = end - 18 * 60000;
  const rows = [
    "Cluster",
    ...cards.filter((c) => c.used).map((c) => c.label),
  ].map((label, index) => {
    const intervals: HealthInterval[] = [{ start, end, state: "Ready" }];
    if (example === "suspended") {
      intervals[0].end = from;
      intervals.push({ start: from, end, state: "Suspended" });
    } else if (index < 2 || (example === "partial" && label === "Connectors")) {
      intervals[0].end = from;
      intervals.push(
        { start: from, end: to, state: index < 2 ? "Not ready" : "No data" },
        { start: to, end, state: "Ready" },
      );
    }
    return { label, intervals };
  });
  return {
    prometheus: "answered",
    range: { start, end, stepSeconds: 120 },
    rows,
  };
}

const meta = {
  title: "cluster/HealthHistory",
  component: HealthHistoryView,
  args: { range: "6h", history: history("6h", "outage") },
} satisfies Meta<typeof HealthHistoryView>;
export default meta;
type Story = StoryObj<typeof meta>;

function OverviewStory() {
  const [range, setRange] = useState<MetricsRange>("6h");
  return (
    <div className="mx-auto flex max-w-[1216px] flex-col gap-4">
      <ComponentCards cards={cards} hrefOf={overviewHref} onOpen={() => {}} />
      <HealthHistoryView
        range={range}
        history={history(range, "outage")}
        onRange={setRange}
      />
      <OverviewConditions
        now={now}
        cluster={[{ type: "AdminSecretReady", ...ready }]}
      />
    </div>
  );
}

export const Overview: Story = { render: () => <OverviewStory /> };
export const Suspended: Story = {
  args: { history: history("6h", "suspended") },
};
export const Partial: Story = { args: { history: history("6h", "partial") } };
export const Empty: Story = {
  args: {
    history: {
      prometheus: "answered",
      range: { start: end - 21600000, end, stepSeconds: 120 },
      rows: [],
    },
  },
};
export const Unavailable: Story = {
  args: { history: { prometheus: "unavailable" } },
};
