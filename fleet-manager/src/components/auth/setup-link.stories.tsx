import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { ada, carl } from "../../../test/fakes/people";
import { PersonProvider } from "./person-context";
import { SetupLink } from "./setup-link";

const meta = {
  title: "auth/SetupLink",
  component: SetupLink,
  args: {
    href: "/setup/settings",
    className: "text-info underline underline-offset-2",
    children: "Set the Prometheus URL in Settings",
  },
  render: (args) => (
    <p className="text-sm text-muted">
      Prometheus is not configured, so the charts do not show.{" "}
      <SetupLink {...args} />
    </p>
  ),
} satisfies Meta<typeof SetupLink>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Admin: Story = {
  name: "Admin",
  decorators: [
    (Story) => (
      <PersonProvider person={ada}>
        <Story />
      </PersonProvider>
    ),
  ],
};

export const ClusterManager: Story = {
  name: "Cluster manager",
  decorators: [
    (Story) => (
      <PersonProvider person={carl}>
        <Story />
      </PersonProvider>
    ),
  ],
};
