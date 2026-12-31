import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { fn } from "storybook/test";
import { PersonProvider } from "@/components/auth/person-context";
import { SessionEndedBannerView } from "@/components/auth/session-ended-banner";
import type { Person } from "@/lib/auth/person";
import { ada, carl } from "../../../test/fakes/people";
import { AppShell } from "./app-shell";
import { ChangeBar } from "./change-bar";
import { claimPush, heading, namespacePush, now } from "./fixtures";
import { GitBannerView } from "./git-banner";
import { GitWaitingLine } from "./git-waiting-line";
import { ResourcesEditor } from "./resources-editor";
import { SetupBreadcrumb } from "./setup-breadcrumb";
import { SetupNav } from "./setup-nav";

const longRelease =
  "/setup/releases/camunda-8-9-long-term-support-with-extended-security-patches-eu-north-1";

const meta = {
  title: "fleet/AppShell",
  component: AppShell,
  args: { pathname: "/fleet", children: heading("Fleet") },
} satisfies Meta<typeof AppShell>;
export default meta;
type Story = StoryObj<typeof meta>;

const signedIn = (person: Person): Story["decorators"] => [
  (Story) => (
    <PersonProvider person={person}>
      <Story />
    </PersonProvider>
  ),
];

export const FleetPage: Story = { name: "Fleet page" };

export const FleetPageAsAdmin: Story = {
  name: "Fleet page as admin",
  decorators: signedIn(ada),
};

export const FleetPageAsClusterManager: Story = {
  name: "Fleet page as cluster manager",
  decorators: signedIn(carl),
};

export const SessionEndedDuringAnEdit: Story = {
  name: "Session ended during an edit",
  decorators: signedIn(carl),
  args: {
    banner: <SessionEndedBannerView />,
    children: (
      <div className="flex flex-col gap-6">
        {heading("orders")}
        <ResourcesEditor
          label="Zeebe resources"
          onChange={fn()}
          defaultValue={{
            requests: { cpu: "1", memory: "4Gi" },
            limits: { cpu: "2", memory: "4Gi" },
          }}
        />
        <ChangeBar count={2} blocked="Sign in before you review." />
      </div>
    ),
  },
};

export const SetupDetailPage: Story = {
  name: "Setup detail page",
  args: {
    pathname: "/setup/presets/gold",
    sideNav: <SetupNav pathname="/setup/presets/gold" />,
    children: (
      <>
        <SetupBreadcrumb pathname="/setup/presets/gold" />
        {heading("gold")}
      </>
    ),
  },
};

export const SetupDetailWithALongName: Story = {
  name: "Setup detail with a long name",
  args: {
    pathname: "/setup/releases/x",
    sideNav: <SetupNav pathname="/setup/releases/x" />,
    children: (
      <>
        <SetupBreadcrumb pathname={longRelease} />
        {heading("Release")}
      </>
    ),
  },
};

export const WithGitWaitingBanner: Story = {
  name: "With Git waiting banner",
  args: {
    banner: (
      <GitBannerView count={2}>
        <GitWaitingLine pushed={claimPush} now={now} />
        <GitWaitingLine pushed={namespacePush} now={now} />
      </GitBannerView>
    ),
  },
};
