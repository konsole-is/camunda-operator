import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { SessionEndedBannerView } from "./session-ended-banner";

const meta = {
  title: "auth/SessionEndedBanner",
  component: SessionEndedBannerView,
  parameters: { layout: "fullscreen" },
} satisfies Meta<typeof SessionEndedBannerView>;
export default meta;
type Story = StoryObj<typeof meta>;

export const SessionEnded: Story = { name: "Session ended" };
