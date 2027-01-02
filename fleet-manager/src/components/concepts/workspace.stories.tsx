import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import { Workspace, scenarios } from "./workspace";
import { WorkspaceStory } from "./workspace-navigation";

const settings = "/setup/settings";
const list = "/setup/environments";
const meta = {
  title: "concepts/Workspace",
  component: Workspace,
  parameters: {
    layout: "fullscreen",
    docs: {
      description: {
        component:
          "Explore the workspace as an administrator or cluster manager. All accounts, resources and edits stay in this example. Use Workspace with renderPage to supply additional Setup pages. ResourceList, ResourceDetail and ResourceEditor live in workspace-resources.tsx.",
      },
    },
  },
  args: {
    initialPath: "/fleet",
    role: "admin",
    scenario: "Normal",
    collapsed: false,
    palette: "Graphite",
  },
  argTypes: {
    role: { options: ["admin", "cluster-manager", "local"], control: "radio" },
    scenario: { options: scenarios, control: "select" },
    palette: { options: ["Graphite", "Navy"], control: "radio" },
    renderPage: { control: false },
  },
  render: (args, { id }) => (
    <WorkspaceStory id={id}>
      <Workspace key={JSON.stringify(args)} {...args} />
    </WorkspaceStory>
  ),
} satisfies Meta<typeof Workspace>;
export default meta;
type Story = StoryObj<typeof meta>;

function atStart(path: string | undefined, expected: string) {
  return (
    path === expected &&
    !(window.top === window && window.location.hash.startsWith("#/"))
  );
}

export const Admin: Story = { name: "Administrator" };
export const ClusterManager: Story = {
  name: "Cluster manager",
  args: { role: "cluster-manager" },
};
export const Account: Story = {
  name: "Account and session",
  args: { role: "cluster-manager" },
  play: async ({ canvasElement, args }) => {
    if (args.role !== "cluster-manager") return;
    if (!atStart(args.initialPath, "/fleet")) return;
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "JS, Account" }));
    const menu = within(await canvas.findByRole("dialog", { name: "Account" }));
    await waitFor(() =>
      expect(menu.getByText("Cluster manager")).toBeVisible(),
    );
    await expect(menu.getByRole("link", { name: "Sign out" })).toBeVisible();
    await userEvent.keyboard("{Escape}");
    await waitFor(() =>
      expect(canvas.getByRole("button", { name: "JS, Account" })).toHaveFocus(),
    );
  },
};
export const Local: Story = {
  name: "Login off",
  args: { role: "local", initialPath: settings },
};
export const Collapsed: Story = {
  name: "Collapsed navigation",
  play: async ({ canvasElement, args }) => {
    if (args.collapsed || !atStart(args.initialPath, "/fleet")) return;
    const canvas = within(canvasElement);
    const toggle = canvas.getByRole("button", { name: "Toggle navigation" });
    const mobile = canvasElement.clientWidth < 1024;
    if (mobile) await userEvent.click(toggle);
    const rail = canvas.getByRole("navigation", { name: "Workspace" });
    await expect(rail).toBeVisible();
    await userEvent.click(
      mobile
        ? canvas.getByRole("button", { name: "Close navigation" })
        : toggle,
    );
    await expect(rail).not.toBeVisible();
  },
};
export const Navigation: Story = {
  name: "Keyboard navigation",
  args: { collapsed: true },
  play: async ({ canvasElement, args }) => {
    if (!args.collapsed || args.role !== "admin") return;
    if (!atStart(args.initialPath, "/fleet")) return;
    const canvas = within(canvasElement);
    const toggle = canvas.getByRole("button", { name: "Toggle navigation" });
    toggle.focus();
    await userEvent.keyboard("{Enter}");
    const nav = within(
      await canvas.findByRole("navigation", { name: "Workspace" }),
    );
    const first = nav.getByRole("link", { name: "Fleet overview" });
    await waitFor(() => expect(first).toHaveFocus());
    await userEvent.tab();
    await userEvent.tab();
    await expect(nav.getByRole("link", { name: "Setup" })).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    await expect(canvas.getByRole("heading", { name: "Setup" })).toBeVisible();
    await expect(canvas.getByRole("main")).toHaveFocus();
  },
};
export const SignIn: Story = {
  name: "Sign in",
  args: { initialPath: "/auth/sign-in" },
};
export const Failed: Story = {
  name: "Sign-in failed",
  args: { initialPath: "/auth/failed" },
};
export const Unreachable: Story = {
  name: "Provider unavailable",
  args: { initialPath: "/auth/unreachable" },
};
export const NoAccess: Story = {
  name: "Account without a role",
  args: { initialPath: "/auth/no-access" },
};
export const SignedOut: Story = {
  name: "Signed out",
  args: { initialPath: "/auth/signed-out" },
};
export const SignedIn: Story = {
  name: "Signed in on a new tab",
  args: { initialPath: "/auth/signed-in" },
};
export const SessionEnded: Story = {
  name: "Session ended",
  args: { initialPath: "/auth/session-ended?return=/setup/settings" },
};
export const Expired: Story = {
  name: "Session ended with unsaved edits",
  args: { initialPath: settings, scenario: "Expired" },
};
export const Denied: Story = {
  name: "Setup denied",
  args: { role: "cluster-manager", initialPath: settings },
};
export const Git: Story = {
  name: "Waiting for GitOps",
  args: { scenario: "Git" },
};
export const Unreadable: Story = {
  name: "Cannot read clusters",
  args: { scenario: "Unreadable" },
};
export const Empty: Story = {
  name: "Empty fleet",
  args: { scenario: "Empty" },
};
export const Loading: Story = {
  name: "Loading fleet",
  args: { scenario: "Loading" },
};
export const Stale: Story = {
  name: "Disconnected watch",
  args: { scenario: "Stale" },
};
export const Partial: Story = {
  name: "Incomplete warnings",
  args: { scenario: "Partial" },
};
export const Quiet: Story = { name: "No alerts", args: { scenario: "Quiet" } };
export const NoEnvironments: Story = {
  name: "No environments configured",
  args: { scenario: "No environments" },
};
export const Unassigned: Story = {
  name: "No environment",
  args: { initialPath: "/fleet?environment=No%20environment" },
};
export const Filtered: Story = {
  name: "Production with table filters",
  args: { initialPath: "/fleet?environment=Production" },
  play: async ({ canvasElement, args }) => {
    if (args.scenario !== "Normal") return;
    if (!atStart(args.initialPath, "/fleet?environment=Production")) return;
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: "Namespace, All namespaces" }),
    );
    await userEvent.click(
      await canvas.findByRole("menuitemradio", { name: "team-orders" }),
    );
    await expect(canvas.getByText("2 of 4")).toBeVisible();
    await userEvent.type(
      canvas.getByRole("searchbox", { name: "Search clusters" }),
      "returns",
    );
    await expect(canvas.getByText("1 of 4")).toBeVisible();
    await expect(canvas.getByText("3 of 4 ready")).toBeVisible();
  },
};
export const Notifications: Story = {
  name: "Ten notifications",
  args: { scenario: "Busy" },
  play: async ({ canvasElement, args }) => {
    if (args.scenario !== "Busy") return;
    if (!atStart(args.initialPath, "/fleet")) return;
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "View all" }));
    await expect(canvas.getByText("1–6 of 10 notifications")).toBeVisible();
    await userEvent.click(
      canvas.getByRole("button", { name: "Next notifications" }),
    );
    await expect(canvas.getByText("7–10 of 10 notifications")).toBeVisible();
  },
};
export const Setup: Story = {
  name: "Setup home",
  args: { initialPath: "/setup" },
};
export const ResourceList: Story = {
  name: "Resource list",
  args: { initialPath: list },
};
export const EmptyList: Story = {
  name: "Empty resource list",
  args: { initialPath: list, scenario: "Empty" },
};
export const ListError: Story = {
  name: "Resource list unavailable",
  args: { initialPath: list, scenario: "Unreadable" },
};
export const ResourceDetail: Story = {
  name: "Resource detail",
  args: { initialPath: list + "/production" },
};
export const ReadOnly: Story = {
  name: "Read-only resource",
  args: { initialPath: list + "/staging", scenario: "Read only" },
};
export const Create: Story = {
  name: "Create resource",
  args: { initialPath: "/setup/new-environment" },
};
export const ResourceEditor: Story = {
  name: "Resource editor and field ownership",
  args: { initialPath: list + "/production", scenario: "Direct" },
  play: async ({ canvasElement, args }) => {
    if (args.scenario !== "Direct" || args.role === "cluster-manager") return;
    if (!atStart(args.initialPath, list + "/production")) return;
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: "Edit environment" }),
    );
    const color = canvas.getByRole("textbox", { name: "Color" });
    await userEvent.clear(color);
    await userEvent.type(color, "#7145c9");
    const save = canvas.getByRole("button", { name: "Save preview" });
    await expect(save).toBeDisabled();
    await userEvent.click(
      canvas.getByRole("checkbox", { name: "Take over these fields" }),
    );
    await expect(save).toBeEnabled();
  },
};
export const Settings: Story = {
  name: "Fleet Manager settings",
  args: { initialPath: settings },
};
export const SettingsUnavailable: Story = {
  name: "Settings unavailable",
  args: { initialPath: settings, scenario: "Unreadable" },
};
export const PartialSettings: Story = {
  name: "Incomplete permissions and metrics",
  args: { initialPath: settings, scenario: "Partial" },
};
export const SettingsConflict: Story = {
  name: "Settings conflict",
  args: { initialPath: settings, scenario: "Conflict" },
  play: async ({ canvasElement, args }) => {
    if (args.scenario !== "Conflict" || args.role === "cluster-manager") return;
    if (!atStart(args.initialPath, settings)) return;
    const canvas = within(canvasElement);
    const branch = canvas.getByRole("textbox", { name: "Branch" });
    await userEvent.type(branch, "-next");
    await userEvent.click(canvas.getByRole("button", { name: "Save preview" }));
    await expect(canvas.getByRole("alert")).toHaveTextContent("changed");
    await expect(branch).toHaveValue("main-next");
  },
};
export const InvalidSettings: Story = {
  name: "Invalid Git path",
  args: { initialPath: settings },
  play: async ({ canvasElement, args }) => {
    if (args.scenario !== "Normal" || args.role === "cluster-manager") return;
    if (!atStart(args.initialPath, settings)) return;
    const canvas = within(canvasElement);
    await userEvent.type(canvas.getByRole("textbox", { name: "Path" }), "/..");
    await expect(
      canvas.getByRole("button", { name: "Save preview" }),
    ).toBeDisabled();
    await expect(canvas.getByRole("alert")).toHaveTextContent("git.path");
  },
};
export const LongMenu: Story = {
  name: "Keyboard selection in a long menu",
  args: { initialPath: settings },
  play: async ({ canvasElement, args }) => {
    if (args.scenario !== "Normal" || args.role === "cluster-manager") return;
    if (!atStart(args.initialPath, settings)) return;
    const canvas = within(canvasElement);
    const button = canvas.getByRole("button", {
      name: /^Git credentials Secret,/,
    });
    button.focus();
    await userEvent.keyboard("{Enter}");
    await waitFor(() =>
      expect(
        canvas.getByRole("menuitemradio", { name: "fleet-git" }),
      ).toHaveFocus(),
    );
    await userEvent.keyboard("{End}");
    await waitFor(() =>
      expect(
        canvas.getByRole("menuitemradio", { name: "platform-service-24" }),
      ).toHaveFocus(),
    );
    await userEvent.keyboard("{Enter}");
    await waitFor(() => expect(button).toHaveFocus());
    await expect(button).toHaveTextContent("platform-service-24");
    await userEvent.keyboard("{Enter}");
    await waitFor(() =>
      expect(
        canvas.getByRole("menuitemradio", { name: "platform-service-24" }),
      ).toHaveFocus(),
    );
    await userEvent.keyboard("{Escape}");
    await waitFor(() => expect(button).toHaveFocus());
  },
};
