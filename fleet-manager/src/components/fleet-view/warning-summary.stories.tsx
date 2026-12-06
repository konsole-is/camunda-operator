import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, screen, userEvent, within } from "storybook/test";
import type { Warning } from "@/lib/warnings";
import { WarningSummary } from "./warning-summary";

const NOW = "2026-11-10T12:00:00Z";

const warnings: Warning[] = [
  {
    kind: "restarts",
    severity: "Warning",
    label: "Restarts",
    detail: "Container zeebe of pod orders-zeebe-1 restarted 5 times",
    since: "2026-11-10T11:55:00Z",
  },
  {
    kind: "memory",
    severity: "Error",
    label: "Near memory limit",
    detail: "Pod orders-zeebe-0 uses 93 % of its memory limit",
  },
  {
    kind: "backpressure",
    severity: "Warning",
    label: "Backpressure",
    detail: "The brokers dropped 4 % of the requests in the last 5 minutes",
  },
];

const meta = {
  title: "fleet-view/WarningSummary",
  component: WarningSummary,
  args: { warnings, name: "orders", now: NOW },
} satisfies Meta<typeof WarningSummary>;
export default meta;
type Story = StoryObj<typeof meta>;

export const OneWarning: Story = {
  name: "One warning",
  args: { warnings: warnings.slice(0, 1) },
  play: async ({ canvasElement }) => {
    const button = within(canvasElement).getByRole("button", {
      name: "1 warning: Warning: Restarts",
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  },
};

export const OneWarningOpen: Story = {
  name: "One warning, open",
  args: { warnings: warnings.slice(0, 1) },
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    await screen.findByRole("dialog", { name: "Warnings of orders" });
  },
};

export const SeveralWarnings: Story = {
  name: "Several warnings",
  play: async ({ canvasElement }) => {
    const button = within(canvasElement).getByRole("button", {
      name: "3 warnings, most severe: Error: Near memory limit",
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  },
};

export const SeveralWarningsOpen: Story = {
  name: "Several warnings, open",
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog", {
      name: "Warnings of orders",
    });
    await expect(within(list).getAllByRole("listitem")).toHaveLength(3);
  },
};
