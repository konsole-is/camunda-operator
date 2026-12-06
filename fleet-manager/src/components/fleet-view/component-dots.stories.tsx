import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, screen, userEvent, within } from "storybook/test";
import { ComponentDots } from "./component-dots";
import { NOW, fleet } from "./fixtures";
import { clusterRows } from "./model";

const meta = {
  title: "fleet-view/ComponentDots",
  component: ComponentDots,
  args: {
    dots: clusterRows(fleet, NOW).find((r) => r.name === "returns")!.components,
    name: "returns",
  },
} satisfies Meta<typeof ComponentDots>;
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

export const Closed: Story = {
  name: "Closed",
  play: async ({ canvasElement }) => {
    const button = within(canvasElement).getByRole("button", {
      name: /^5 components: /,
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  },
};

export const Open: Story = {
  name: "Open",
  // The states in the list are one column, whatever the length of the
  // component names.
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog", {
      name: "Components of returns",
    });
    const states = within(list)
      .getAllByText(/^(Ready|Not ready|Unknown|No status|Not used)$/)
      .map((state) => state.getBoundingClientRect());
    await expect(states).toHaveLength(5);
    for (const state of states) await expect(state.left).toBe(states[0].left);
  },
};

export const LongUnbrokenValues: Story = {
  name: "Long unbroken values",
  args: {
    dots: [
      {
        id: "long",
        label: LONG,
        used: true,
        condition: { status: "False", reason: LONG, message: LONG },
      },
    ],
  },
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog");
    await expectInside(list, list.querySelectorAll("*"));
  },
};
