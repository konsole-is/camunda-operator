import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { imagesFixture, releaseFixtures } from "./fixtures";
import { ReleaseSettings } from "./release-settings";

const meta = {
  title: "setup/releases/ReleaseSettings",
  component: ReleaseSettings,
  args: {
    sources: { ...releaseFixtures(), errors: [] },
    name: "camunda-8-9-0",
    imagesTable: imagesFixture,
    secrets: {
      "team-orders": [{ name: "orders-db", keys: ["password"] }],
      "team-billing": [{ name: "billing-db", keys: ["password"] }],
    },
    mode: "direct",
    actions: {
      previewChange: fn(async () => ({ objects: [], errors: [] })),
      applyChange: fn(async () => ({
        ok: true as const,
        mode: "direct" as const,
      })),
      previewMove: fn(async () => ({ objects: [], errors: [] })),
      applyMove: fn(async () => ({
        ok: true as const,
        mode: "direct" as const,
      })),
    },
  },
} satisfies Meta<typeof ReleaseSettings>;
export default meta;
type Story = StoryObj<typeof meta>;

export const ExistingRelease: Story = { name: "Existing release" };

export const ReleaseThatCanBeDeleted: Story = {
  name: "Release that can be deleted",
  args: { name: "camunda-8-9-1", secrets: {} },
};

export const NewReleaseFromACopy: Story = {
  name: "New release from a copy",
  args: { name: undefined, copyFrom: "camunda-8-9-0", secrets: {} },
};

export const ElasticsearchBelowTheFloor: Story = {
  name: "Elasticsearch below the floor",
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const field = canvas.getByLabelText("Elasticsearch version");
    await userEvent.clear(field);
    await userEvent.type(field, "9.1.4");
    const [message] = canvas.getAllByText(
      "Camunda needs Elasticsearch 8.19 or later, or 9.2 or later. A search server refuses a lower version.",
    );
    await expect(message).toBeVisible();
  },
};

export const ElasticsearchBelowTheFloorOfTheMinor: Story = {
  name: "Elasticsearch below the floor of the minor",
  args: { name: "camunda-8-10-0" },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const field = canvas.getByLabelText("Elasticsearch version");
    await userEvent.clear(field);
    await userEvent.type(field, "9.2.4");
    await expect(
      canvas.getByText(
        "Camunda 8.10 needs Elasticsearch 8.19 or later, or 9.4 or later. A cluster of this release is not Ready while its search server runs a lower version.",
      ),
    ).toBeVisible();
  },
};
