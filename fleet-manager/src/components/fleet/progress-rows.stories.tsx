import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import Link from "next/link";
import { expect, within } from "storybook/test";
import { ProgressRows } from "./progress-rows";

const meta = {
  title: "fleet/ProgressRows",
  component: ProgressRows,
} satisfies Meta<typeof ProgressRows>;
export default meta;
type Story = StoryObj<typeof meta>;

export const WaitingForOutputs: Story = {
  name: "Waiting for outputs",
  args: {
    ready: {
      status: "False",
      reason: "WaitingForOutputs",
      message: "Waiting for Backup storage and Secondary storage",
    },
    rows: [
      {
        id: "backup",
        label: "Backup storage",
        detail: "New S3 bucket",
        summary: "Creating the bucket orders-backups",
        checks: [
          {
            label: "Outputs",
            condition: { status: "False", reason: "Provisioning" },
          },
          {
            label: "Ready",
            condition: { status: "False", reason: "Provisioning" },
          },
        ],
      },
      {
        id: "storage",
        label: "Secondary storage",
        detail: "New Elasticsearch",
        checks: [
          { label: "Outputs", condition: { status: "True" } },
          {
            label: "Ready",
            condition: { status: "Unknown", reason: "Converging" },
          },
        ],
      },
      {
        id: "cluster",
        label: "Cluster",
        checks: [
          {
            label: "RequestsReady",
            condition: { status: "False", reason: "Waiting" },
          },
          { label: "ClusterReady" },
        ],
      },
    ],
  },
};

export const Ready: Story = {
  name: "Ready",
  args: {
    ready: { status: "True", reason: "Healthy" },
    rows: [
      {
        id: "cluster",
        label: "Cluster",
        checks: [
          { label: "RequestsReady", condition: { status: "True" } },
          { label: "ClusterReady", condition: { status: "True" } },
        ],
      },
    ],
    done: (
      <Link
        href="/fleet/clusters/team-a/orders"
        className="relative text-sm text-info hit-area"
      >
        Open the cluster orders
      </Link>
    ),
  },
};

export const RowsWithDifferentChecks: Story = {
  name: "Rows with different checks",
  args: {
    rows: [
      {
        id: "backup",
        label: "Backup storage",
        detail: "New S3 bucket",
        checks: [
          { label: "Outputs", condition: { status: "True" } },
          { label: "Ready", condition: { status: "True" } },
        ],
      },
      {
        id: "request",
        label: "Cloud identity",
        checks: [{ label: "Ready", condition: { status: "False" } }],
      },
      {
        id: "plane",
        label: "Management identity",
        checks: [
          { label: "Policy", condition: { status: "Unknown" } },
          { label: "Ready", condition: { status: "Unknown" } },
        ],
      },
    ],
  },
  // From sm, the dots of one check stand in one column, whatever the other
  // checks of the row, and the checks of a row stay on one line.
  play: async ({ canvasElement }) => {
    if (window.innerWidth < 640) return;
    const ready = within(canvasElement)
      .getAllByRole("img", { name: /^Ready: / })
      .map((dot) => dot.getBoundingClientRect().left);
    await expect(ready).toHaveLength(3);
    for (const left of ready) await expect(left).toBe(ready[0]);
    for (const row of within(canvasElement).getAllByRole("listitem")) {
      const tops = within(row)
        .getAllByRole("img")
        .map((dot) => dot.getBoundingClientRect().top);
      for (const top of tops) await expect(top).toBe(tops[0]);
    }
  },
};
