import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { ClusterTable } from "./cluster-table";
import { NOW, fleet } from "./fixtures";
import { clusterRows } from "./model";
import { expect, within } from "storybook/test";

const meta = {
  title: "fleet-view/ClusterTable",
  component: ClusterTable,
} satisfies Meta<typeof ClusterTable>;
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

export const MixedStates: Story = {
  name: "Mixed states",
  args: {
    label: "Production",
    rows: clusterRows(fleet, NOW),
    warnings: new Map(),
    now: NOW,
  },
};

export const LongUnbrokenValues: Story = {
  name: "Long unbroken values",
  args: {
    label: "Production",
    rows: clusterRows(fleet, NOW)
      .slice(0, 1)
      .map((row) => ({
        ...row,
        ready: { status: "False", reason: LONG, message: LONG },
      })),
    warnings: new Map(
      clusterRows(fleet, NOW)
        .slice(0, 1)
        .map((row) => [
          row.id,
          [
            { kind: "request", severity: "Error", label: LONG, detail: LONG },
            {
              kind: "backup",
              severity: "Warning",
              label: "Backup failed",
              detail: LONG,
            },
          ],
        ]),
    ),
    now: NOW,
  },
  // Each cell holds its content, the chip and the button of the warnings
  // too.
  play: async ({ canvasElement }) => {
    for (const cell of within(canvasElement).getAllByRole("cell"))
      await expectInside(cell, cell.querySelectorAll("*"));
  },
};
