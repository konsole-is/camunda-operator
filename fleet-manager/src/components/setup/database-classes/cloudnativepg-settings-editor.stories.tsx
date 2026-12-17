import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import { CloudNativePGSettingsEditor } from "./cloudnativepg-settings-editor";
import { classFixtures, fullSettingsSpec } from "./fixtures";
import type { ClassSources } from "@/lib/serverclass/kinds";

function withFullSettings(): ClassSources<"database"> {
  const sources = classFixtures();
  sources.settings[0].spec = structuredClone(fullSettingsSpec);
  return sources;
}

const meta = {
  title: "setup/database-classes/CloudNativePGSettingsEditor",
  component: CloudNativePGSettingsEditor,
  args: {
    name: "default",
    sources: classFixtures(),
    errors: [],
    mode: "direct",
    actions: {
      previewChange: fn(async () => ({ objects: [], errors: [] })),
      applyChange: fn(async () => ({
        ok: true as const,
        mode: "direct" as const,
      })),
    },
  },
  // The editor keeps the draft of the settings that it opened with, so a
  // change of the settings from the Controls panel remounts it.
  render: (args) => (
    <CloudNativePGSettingsEditor
      key={JSON.stringify(args.sources.settings)}
      {...args}
    />
  ),
} satisfies Meta<typeof CloudNativePGSettingsEditor>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Shipped: Story = { name: "Shipped settings" };

export const Full: Story = {
  name: "Settings with every field set",
  args: { sources: withFullSettings() },
};

export const WithErrors: Story = {
  name: "Settings with errors",
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const schedule = canvas.getByLabelText("Base backup schedule");
    await userEvent.clear(schedule);
    await userEvent.type(schedule, "0 2 * * *");
    await userEvent.click(
      canvas.getByRole("button", { name: "Add a parameter" }),
    );
    await userEvent.type(
      within(canvas.getByRole("group", { name: "Parameter 1" })).getByLabelText(
        "Name",
      ),
      "wal_level",
    );
    await expect(
      canvas.getByText(
        "Parameter wal_level belongs to the operator or the provider and cannot be set.",
      ),
    ).toBeVisible();
    await expect(canvas.getByRole("button", { name: "Review" })).toBeDisabled();
  },
};

export const NotCurrent: Story = {
  name: "Settings and classes that are not current",
  args: { stale: ["CloudNativePGSettings", "DatabaseServerClass"] },
};

export const ChangesOff: Story = {
  name: "Changes off",
  args: { mode: undefined },
};
