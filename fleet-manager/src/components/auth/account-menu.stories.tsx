import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { userEvent, within } from "storybook/test";
import type { Person } from "@/lib/auth/person";
import { ada, carl } from "../../../test/fakes/people";
import { AccountMenu } from "./account-menu";
import { PersonProvider } from "./person-context";

const meta = {
  title: "auth/AccountMenu",
  component: AccountMenu,
  decorators: [
    (Story) => (
      <div className="flex min-h-60 justify-end">
        <Story />
      </div>
    ),
  ],
  play: async ({ canvasElement }) => {
    await userEvent.click(
      within(canvasElement).getByRole("button", { name: /account of/ }),
    );
  },
} satisfies Meta<typeof AccountMenu>;
export default meta;
type Story = StoryObj<typeof meta>;

const signedIn = (person: Person): Story["decorators"] => [
  (Story) => (
    <PersonProvider person={person}>
      <Story />
    </PersonProvider>
  ),
];

export const Admin: Story = { name: "Admin", decorators: signedIn(ada) };

export const ClusterManager: Story = {
  name: "Cluster manager",
  decorators: signedIn(carl),
};

export const LongNameWithoutSpaces: Story = {
  name: "Long name without spaces",
  decorators: signedIn({
    ...carl,
    name: "",
    email: "carl.with-a-very-long-address@operations.example.com",
  }),
};
