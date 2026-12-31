import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { SignInCard } from "./sign-in-card";

const meta = {
  title: "auth/SignInCard",
  component: SignInCard,
  parameters: { layout: "fullscreen" },
  args: {
    provider: "login.example.com",
    href: "/auth/sign-in?return=%2Ffleet",
  },
} satisfies Meta<typeof SignInCard>;
export default meta;
type Story = StoryObj<typeof meta>;

export const SignedOut: Story = {
  name: "Signed out",
  args: { state: "signed-out" },
};
export const SessionEnded: Story = {
  name: "Session ended",
  args: { state: "session-ended" },
};
export const ProviderUnreachable: Story = {
  name: "Provider does not answer",
  args: { state: "unreachable" },
};
export const Failed: Story = {
  name: "Sign-in failed",
  args: { state: "failed" },
};
export const SignedIn: Story = {
  name: "Signed in on a new tab",
  args: { state: "signed-in", href: undefined },
};
export const NoAccess: Story = {
  name: "Account without a role",
  args: {
    state: "no-access",
    account: "nina@example.com",
    href: "/auth/sign-in?account=other",
  },
};
export const NoAccessWithoutAName: Story = {
  name: "Account without a role and without a name",
  args: { state: "no-access", href: "/auth/sign-in?account=other" },
};
