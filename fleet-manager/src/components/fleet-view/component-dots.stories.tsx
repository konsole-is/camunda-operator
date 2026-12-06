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
