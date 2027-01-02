import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, userEvent, within } from "storybook/test";
import { Operations, starts } from "./operations";

const meta = {
  title: "concepts/Operations",
  component: Operations,
  parameters: {
    layout: "fullscreen",
    docs: {
      description: {
        component:
          "Explore cluster and management plane operations with sample data. Writes stay in the preview. Reload to reset the example.",
      },
    },
  },
  args: { start: "New cluster" },
  argTypes: { start: { options: starts, control: "select" } },
  render: (args) => <Operations key={args.start} {...args} />,
} satisfies Meta<typeof Operations>;
export default meta;
type Story = StoryObj<typeof meta>;

export const CreateCluster: Story = { name: "Create a cluster" };
export const Waiting: Story = {
  name: "Cluster · waiting for storage",
  args: { start: "Waiting claim" },
};
export const Rejected: Story = {
  name: "Cluster · claim rejected",
  args: { start: "Rejected claim" },
};
export const Git: Story = {
  name: "Cluster · waiting for GitOps",
  args: { start: "Git pending" },
};
export const Suspended: Story = {
  name: "Cluster · suspended",
  args: { start: "Suspended cluster" },
};
export const Unmanaged: Story = {
  name: "Cluster · not managed",
  args: { start: "Unmanaged cluster" },
};
export const Diagnostics: Story = {
  name: "Cluster · partial telemetry",
  args: { start: "Diagnostics" },
};
export const Schedule: Story = {
  name: "Cluster · edit backup schedule",
  args: { start: "Schedule" },
};
export const Conflict: Story = {
  name: "Cluster · claim conflict",
  args: { start: "Claim conflict" },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Claim conflict") return;
    const canvas = within(canvasElement);
    const field = canvas.getByRole("spinbutton", {
      name: "Completed backups to keep",
    });
    await userEvent.clear(field);
    await userEvent.type(field, "14");
    await userEvent.click(
      canvas.getByRole("button", { name: "Review changes" }),
    );
    await expect(canvas.getByRole("alert")).toHaveTextContent(/changed/);
    await expect(canvas.getByRole("button", { name: "Save" })).toBeDisabled();
    await userEvent.click(
      canvas.getByRole("button", { name: "Back to editing" }),
    );
    await expect(
      canvas.getByRole("spinbutton", { name: "Completed backups to keep" }),
    ).toHaveValue(14);
  },
};
export const DeleteCluster: Story = {
  name: "Delete a cluster",
  args: { start: "Delete cluster" },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Delete cluster") return;
    const canvas = within(canvasElement);
    const field = canvas.getByLabelText(/to confirm/);
    const confirm = canvas.getByRole("button", { name: "Delete the cluster" });
    await userEvent.type(field, "orders ");
    await expect(confirm).toBeDisabled();
    await userEvent.keyboard("{Backspace}");
    await expect(confirm).toBeEnabled();
    await userEvent.clear(field);
    await expect(confirm).toBeDisabled();
  },
};
export const BlockedDelete: Story = {
  name: "Cluster · deletion blocked",
  args: { start: "Blocked delete" },
};
export const Backups: Story = {
  name: "Backups · run and manage",
  args: { start: "Backups" },
};
export const NoStorage: Story = {
  name: "Backups · no storage",
  args: { start: "No storage" },
};
export const Restore: Story = {
  name: "Restore · search snapshot",
  args: { start: "Restore backup" },
};
export const PostgreSQL: Story = {
  name: "Restore · PostgreSQL dump",
  args: { start: "Restore dump" },
};
export const PointInTime: Story = {
  name: "Restore · point in time",
  args: { start: "Point in time" },
};
export const External: Story = {
  name: "Restore · external rollback",
  args: { start: "External recovery" },
};
export const Blocked: Story = {
  name: "Restore · shared server",
  args: { start: "Shared server" },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Shared server") return;
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: "Check recovery" }),
    );
    await expect(canvas.getByRole("alert")).toHaveTextContent(
      "team-b/payments-db",
    );
    await expect(
      canvas.getByRole("button", { name: "Restore" }),
    ).toBeDisabled();
    await expect(canvas.queryByLabelText(/to confirm/)).not.toBeInTheDocument();
  },
};
export const FailedRestore: Story = {
  name: "Restore · failed",
  args: { start: "Failed restore" },
};
export const CreatePlane: Story = {
  name: "Create a management plane",
  args: { start: "New plane" },
};
export const Plane: Story = {
  name: "Plane · overview",
  args: { start: "Plane overview" },
};
export const Served: Story = {
  name: "Plane · attachment reason",
  args: { start: "Clusters served" },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Clusters served") return;
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: "Why is billing not attached?" }),
    );
    await expect(
      canvas.getByText(/platform\/sandbox already serves/),
    ).toBeVisible();
    await expect(canvas.getByText("ClaimedElsewhere")).toBeVisible();
  },
};
export const Callbacks: Story = {
  name: "Plane · Optimize callbacks",
  args: { start: "Callbacks" },
};
export const Contract: Story = {
  name: "Plane · identity contract",
  args: { start: "Contract" },
};
export const Endpoints: Story = {
  name: "Plane · endpoints",
  args: { start: "Plane endpoints" },
};
export const EditPlane: Story = {
  name: "Plane · edit claim",
  args: { start: "Edit plane" },
};
export const Release: Story = {
  name: "Plane · change management release",
  args: { start: "Release change" },
};
export const SuspendedPlane: Story = {
  name: "Plane · suspended",
  args: { start: "Suspended plane" },
};
export const UnmanagedPlane: Story = {
  name: "Plane · not managed",
  args: { start: "Unmanaged plane" },
};
export const DeletePlane: Story = {
  name: "Delete a management plane",
  args: { start: "Delete plane" },
};
