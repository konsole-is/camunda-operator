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

// LONG has no place where a line can break, like a long pod name, URL, or
// condition reason.
const LONG =
  "ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z";

// expectInside fails when the container scrolls sideways, or when one of
// boxes leaves the box of the container.
async function expectInside(container: Element, boxes: Iterable<Element>) {
  await expect(container.scrollWidth).toBeLessThanOrEqual(
    container.clientWidth,
  );
  const outer = container.getBoundingClientRect();
  for (const box of boxes) {
    // A text for a screen reader sits 1 px outside its parent on purpose.
    if (box.closest(".sr-only")) continue;
    const { left, right } = box.getBoundingClientRect();
    await expect(left).toBeGreaterThanOrEqual(outer.left - 0.5);
    await expect(right).toBeLessThanOrEqual(outer.right + 0.5);
  }
}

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

export const LongUnbrokenValues: Story = {
  name: "Long unbroken values",
  decorators: [
    (Story) => (
      <div data-box className="w-48">
        <Story />
      </div>
    ),
  ],
  args: {
    warnings: [
      { kind: "request", severity: "Error", label: LONG, detail: LONG },
      { kind: "request", severity: "Warning", label: "Restarts", detail: LONG },
    ],
  },
  play: async ({ canvasElement }) => {
    const box = canvasElement.querySelector("[data-box]")!;
    await expectInside(box, box.querySelectorAll("*"));
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog");
    await expectInside(list, list.querySelectorAll("*"));
  },
};
