import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, within } from "storybook/test";
import { ToneChip } from "./status-chip";
import { StatusRows } from "./status-rows";

const meta = {
  title: "fleet/StatusRows",
  component: StatusRows,
  args: {
    label: "Environments of the release",
    rows: [
      {
        key: "production",
        name: <span className="text-sm font-medium">Production</span>,
        status: <ToneChip tone="ok">Default</ToneChip>,
      },
      {
        key: "sandbox",
        name: (
          <span className="text-sm font-medium">
            sandbox-for-the-team-that-tests-the-orders-flow-on-each-push
          </span>
        ),
        status: <ToneChip tone="muted">Not allowed</ToneChip>,
        detail: <p className="text-xs text-muted">Changed 2d ago</p>,
      },
      {
        key: "staging",
        name: <span className="text-sm font-medium">Staging</span>,
        status: (
          <ToneChip tone="bad">
            Not ready · EnvironmentNamespaceSelectorDoesNotMatchAnything
          </ToneChip>
        ),
      },
    ],
  },
} satisfies Meta<typeof StatusRows>;
export default meta;
type Story = StoryObj<typeof meta>;

// Each status in a list must start at one x position, its top must be level
// with the top of its name, and it must stay one line high inside its row.
async function expectOneColumn(canvasElement: HTMLElement) {
  const items = within(canvasElement).getAllByRole("listitem");
  const boxes = items.map((item) => {
    const [name, status] = [...item.children] as HTMLElement[];
    const chip = status.firstElementChild!;
    return {
      row: item.getBoundingClientRect(),
      name: name.getBoundingClientRect(),
      chip: chip.getBoundingClientRect(),
      dot: chip.querySelector("[aria-hidden]")!.getBoundingClientRect(),
      text: chip.lastElementChild!.getBoundingClientRect(),
    };
  });
  for (const box of boxes) {
    await expect(box.dot.left).toBe(boxes[0].dot.left);
    await expect(box.text.left).toBe(boxes[0].text.left);
    await expect(box.chip.top).toBe(box.name.top);
    await expect(box.chip.height).toBeLessThanOrEqual(20);
    await expect(box.chip.right).toBeLessThanOrEqual(box.row.right);
  }
}

export const LabelsOfDifferentLength: Story = {
  name: "Labels of different length",
  play: ({ canvasElement }) => expectOneColumn(canvasElement),
};

export const NarrowColumn: Story = {
  name: "Narrow column",
  decorators: [
    (Story) => (
      <div className="max-w-72">
        <Story />
      </div>
    ),
  ],
  play: ({ canvasElement }) => expectOneColumn(canvasElement),
};
