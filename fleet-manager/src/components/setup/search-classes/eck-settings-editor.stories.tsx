import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import type { ClassSources } from "@/lib/serverclass/kinds";
import { ECKSettingsEditor } from "./eck-settings-editor";
import { fullECKSettingsSpec, searchClassFixtures } from "./fixtures";

function withFullSettings(): ClassSources<"search"> {
  const sources = searchClassFixtures();
  sources.settings[0].spec = structuredClone(fullECKSettingsSpec);
  return sources;
}

const meta = {
  title: "setup/search-classes/ECKSettingsEditor",
  component: ECKSettingsEditor,
  args: {
    name: "default",
    sources: searchClassFixtures(),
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
    <ECKSettingsEditor key={JSON.stringify(args.sources.settings)} {...args} />
  ),
} satisfies Meta<typeof ECKSettingsEditor>;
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
    await userEvent.click(canvas.getByRole("button", { name: "Add a Secret" }));
    await expect(
      canvas.getByText("Enter the name of the Secret."),
    ).toBeVisible();
    await expect(canvas.getByRole("button", { name: "Review" })).toBeDisabled();
  },
};

export const NotCurrent: Story = {
  name: "Settings and classes that are not current",
  args: { stale: ["ECKSettings", "SearchServerClass"] },
};

export const ChangesOff: Story = {
  name: "Changes off",
  args: { mode: undefined },
};
