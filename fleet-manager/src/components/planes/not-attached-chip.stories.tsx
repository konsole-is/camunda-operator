import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { notAttached } from "./fixtures";
import { NotAttachedChip } from "./not-attached-chip";
import { expect, screen } from "storybook/test";

const meta = {
  title: "planes/NotAttachedChip",
  component: NotAttachedChip,
  args: { clusters: notAttached },
} satisfies Meta<typeof NotAttachedChip>;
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

export const Open: Story = { name: "Open", args: { defaultOpen: true } };

export const LongUnbrokenValues: Story = {
  name: "Long unbroken values",
  args: {
    defaultOpen: true,
    clusters: [{ namespace: LONG, name: LONG, reason: LONG, message: LONG }],
  },
  play: async () => {
    const list = await screen.findByRole("dialog");
    await expectInside(list, list.querySelectorAll("*"));
  },
};
