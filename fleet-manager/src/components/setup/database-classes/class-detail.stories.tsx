import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, userEvent, within } from "storybook/test";
import { DATABASE_CLASSES } from "@/lib/serverclass/kinds";
import { ClassDetailPage } from "../server-classes/class-detail";
import { MANAGED_REF, classFixtures, managedRead } from "./fixtures";

const meta = {
  title: "setup/database-classes/ClassDetail",
  component: ClassDetailPage,
  args: {
    kind: DATABASE_CLASSES,
    name: "cloudnative-pg",
    sources: classFixtures(),
    errors: [],
  },
} satisfies Meta<typeof ClassDetailPage>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Accepted: Story = {
  name: "Accepted class with its settings, size offers, and servers",
};

export const Refused: Story = {
  name: "Class that its controller refused",
  args: { name: "cloudnative-pg-large" },
};

export const WithoutController: Story = {
  name: "Class that no controller serves, settings kind not installed",
  args: {
    name: "managed-postgres",
    read: { ref: MANAGED_REF, state: "not-installed" },
  },
};

export const OtherKindRead: Story = {
  name: "Settings of another kind, read as YAML",
  args: { name: "managed-postgres", read: managedRead },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "Show YAML" }));
    await expect(
      canvas.getByRole("region", { name: "ManagedPostgresSettings YAML" }),
    ).toHaveTextContent("region: eu-west-1");
  },
};

export const OtherKindForbidden: Story = {
  name: "Settings of another kind that the fleet manager may not read",
  args: {
    name: "managed-postgres",
    read: { ref: MANAGED_REF, state: "forbidden" },
  },
};

export const NotCurrent: Story = {
  name: "Class and settings lists that are not current",
  args: { stale: ["DatabaseServerClass", "CloudNativePGSettings"] },
};

export const Gone: Story = {
  name: "Class that no longer exists",
  args: { name: "removed" },
};
