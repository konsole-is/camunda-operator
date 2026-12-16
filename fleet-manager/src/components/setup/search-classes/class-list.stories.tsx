import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { classRow } from "@/lib/serverclass/class-view";
import { SEARCH_CLASSES } from "@/lib/serverclass/kinds";
import { ClassList } from "../server-classes/class-list";
import { searchClassFixtures } from "./fixtures";

const sources = searchClassFixtures();
const rows = sources.classes.map((cls) => classRow(cls, sources.servers));

const meta = {
  title: "setup/search-classes/ClassList",
  component: ClassList,
  args: { kind: SEARCH_CLASSES, rows, errors: [] },
} satisfies Meta<typeof ClassList>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Classes: Story = {
  name: "An accepted class, a refused class, and a class without a controller",
};

export const NoClass: Story = { name: "No class", args: { rows: [] } };

export const ServersNotRead: Story = {
  name: "The list of servers cannot be read",
  args: {
    errors: [{ kind: "SearchServer", message: "searchservers is forbidden" }],
  },
};
