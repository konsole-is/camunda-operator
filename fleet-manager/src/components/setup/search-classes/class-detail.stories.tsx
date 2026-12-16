import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, userEvent, within } from "storybook/test";
import { SEARCH_CLASSES } from "@/lib/serverclass/kinds";
import { ClassDetailPage } from "../server-classes/class-detail";
import {
  MANAGED_SEARCH_REF,
  managedSearchRead,
  searchClassFixtures,
} from "./fixtures";

const meta = {
  title: "setup/search-classes/ClassDetail",
  component: ClassDetailPage,
  args: {
    kind: SEARCH_CLASSES,
    name: "eck",
    sources: searchClassFixtures(),
    errors: [],
  },
} satisfies Meta<typeof ClassDetailPage>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Accepted: Story = {
  name: "Accepted class with its settings and its server",
};

export const Refused: Story = {
  name: "Class that its controller refused, settings that do not exist",
  args: { name: "eck-large" },
};

export const WithoutController: Story = {
  name: "Class that no controller serves, settings kind not installed",
  args: {
    name: "managed-search",
    read: { ref: MANAGED_SEARCH_REF, state: "not-installed" },
  },
};

export const OtherKindRead: Story = {
  name: "Settings of another kind, read as YAML",
  args: { name: "managed-search", read: managedSearchRead },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "Show YAML" }));
    await expect(
      canvas.getByRole("region", { name: "ManagedSearchSettings YAML" }),
    ).toHaveTextContent("region: eu-west-1");
  },
};

export const OtherKindForbidden: Story = {
  name: "Settings of another kind that the fleet manager may not read",
  args: {
    name: "managed-search",
    read: { ref: MANAGED_SEARCH_REF, state: "forbidden" },
  },
};

export const NotCurrent: Story = {
  name: "Class and settings lists that are not current",
  args: { stale: ["SearchServerClass", "ECKSettings"] },
};

export const Gone: Story = {
  name: "Class that no longer exists",
  args: { name: "removed" },
};
