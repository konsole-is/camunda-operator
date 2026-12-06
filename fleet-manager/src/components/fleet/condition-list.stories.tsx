import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, within } from "storybook/test";
import { ConditionList } from "./condition-list";

const meta = {
  title: "fleet/ConditionList",
  component: ConditionList,
  args: {
    now: "2026-10-15T12:00:00Z",
    label: "Optimize conditions",
    conditions: [],
  },
  decorators: [
    (Story) => (
      <div className="max-w-80">
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof ConditionList>;
export default meta;
type Story = StoryObj<typeof meta>;

export const OneAppDegraded: Story = {
  name: "One app degraded",
  args: {
    conditions: [
      {
        type: "Ready",
        status: "False",
        reason: "Degraded",
        message: "The importer has 0 of 1 pods ready.",
        lastTransitionTime: "2026-10-15T11:48:00Z",
      },
      {
        type: "WebappReady",
        status: "True",
        reason: "Healthy",
        message: "",
        lastTransitionTime: "2026-10-14T09:00:00Z",
      },
      {
        type: "ImporterReady",
        status: "False",
        reason: "Degraded",
        message: "0 of 1 pods ready",
        lastTransitionTime: "2026-10-15T11:48:00Z",
      },
    ],
  },
};

export const NoConditions: Story = { name: "No conditions" };

export const ReasonsOfDifferentLength: Story = {
  name: "Reasons of different length",
  decorators: [
    (Story) => (
      <div className="w-[min(40rem,100%)]">
        <Story />
      </div>
    ),
  ],
  args: {
    label: "orders-db conditions",
    conditions: [
      {
        type: "Ready",
        status: "True",
        reason: "Healthy",
        lastTransitionTime: "2026-10-15T11:40:00Z",
      },
      {
        type: "ParametersReady",
        status: "False",
        reason: "ParameterRefused",
        message:
          "The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.",
        lastTransitionTime: "2026-10-15T11:40:00Z",
      },
      {
        type: "ArchiveReady",
        status: "Unknown",
        reason: "WaitingForTheFirstWalArchiveOfTheServer",
      },
    ],
  },
  // The dots and the reasons are one column, each dot is level with the
  // first line of its type, and a long reason wraps inside its row.
  play: async ({ canvasElement }) => {
    const boxes = within(canvasElement)
      .getAllByRole("listitem")
      .map((item) => {
        const dot = within(item).getByRole("img");
        const label = dot.parentElement!.parentElement!;
        const reason = label.lastElementChild as HTMLElement;
        return {
          type: within(item)
            .getByText(/Ready$/)
            .getBoundingClientRect(),
          dot: dot.getBoundingClientRect(),
          reason,
          label: label.getBoundingClientRect(),
          row: item.getBoundingClientRect(),
        };
      });
    for (const box of boxes) {
      await expect(box.dot.left).toBe(boxes[0].dot.left);
      await expect(box.reason.getBoundingClientRect().left).toBe(
        boxes[0].reason.getBoundingClientRect().left,
      );
    }
    for (const box of boxes) {
      await expect(box.dot.top + box.dot.height / 2).toBe(box.type.top + 8);
      await expect(box.reason.scrollWidth).toBeLessThanOrEqual(
        box.reason.clientWidth,
      );
      await expect(box.label.right).toBeLessThanOrEqual(box.row.right);
    }
  },
};
