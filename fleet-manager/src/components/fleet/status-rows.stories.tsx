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

// Each status in a list starts at one x position, and its top is level with
// the top of its name, also when the name wraps. A long status wraps inside
// its row and is not cut. tall asks for at least one name that is higher
// than its status, so that the check of the tops can fail.
async function expectOneColumn(canvasElement: HTMLElement, tall = false) {
  const items = within(canvasElement).getAllByRole("listitem");
  const boxes = items.map((item) => {
    const [name, status] = [...item.children] as HTMLElement[];
    const chip = status.firstElementChild!;
    const text = chip.lastElementChild as HTMLElement;
    return {
      row: item.getBoundingClientRect(),
      name: name.getBoundingClientRect(),
      chip: chip.getBoundingClientRect(),
      dot: chip.querySelector("[aria-hidden]")!.getBoundingClientRect(),
      text,
    };
  });
  for (const box of boxes) {
    await expect(box.dot.left).toBe(boxes[0].dot.left);
    await expect(box.text.getBoundingClientRect().left).toBe(
      boxes[0].text.getBoundingClientRect().left,
    );
    await expect(box.chip.top).toBe(box.name.top);
    await expect(box.text.scrollWidth).toBeLessThanOrEqual(
      box.text.clientWidth,
    );
    await expect(box.chip.right).toBeLessThanOrEqual(box.row.right);
  }
  if (tall) {
    await expect(boxes.some((box) => box.name.height > box.chip.height)).toBe(
      true,
    );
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
  play: ({ canvasElement }) => expectOneColumn(canvasElement, true),
};

export const LongUnbrokenValues: Story = {
  name: "Long unbroken values",
  decorators: [
    (Story) => (
      <div data-box className="w-60">
        <Story />
      </div>
    ),
  ],
  args: {
    rows: [
      {
        key: "long",
        name: <span className="text-sm font-medium">{LONG}</span>,
        status: <ToneChip tone="bad">{LONG}</ToneChip>,
        detail: <p className="text-xs text-muted">{LONG}</p>,
      },
    ],
  },
  play: async ({ canvasElement }) => {
    const box = canvasElement.querySelector("[data-box]")!;
    await expectInside(box, box.querySelectorAll("*"));
  },
};
