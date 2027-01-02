import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, userEvent, within } from "storybook/test";
import {
  Box,
  ChevronRight,
  Clock3,
  LayoutDashboard,
  Network,
  PanelLeft,
  Plus,
  SunMoon,
  X,
} from "lucide-react";
import { useRef, useState } from "react";
import { Logo } from "@/components/fleet/logo";
import { cn } from "@/lib/utils";
import styles from "./dashboard.module.css";

import { sampleDraft } from "./settings-data";
import { ClusterPage } from "./cluster-preview";
import { EnvironmentName } from "./dashboard-parts";
import {
  Planes as PlanesList,
  PlanePage,
  planes,
  type OpenPlane,
} from "./planes-preview";
import { Notifications, notifications, type Notice } from "./attention-preview";
import { ClusterList, NewCluster } from "./fleet-preview";
import {
  clusters as sampleClusters,
  busyFleet,
  environments,
  clusterPages,
  views,
  type View,
  type Cluster as ClusterModel,
  type Environment,
  type OpenCluster,
} from "./fixtures";

const navigation = [
  { label: "Fleet overview", Icon: LayoutDashboard },
  { label: "Management planes", Icon: Network },
] as const;

const isClusterPage = (view: View): view is (typeof clusterPages)[number] =>
  clusterPages.some((tab) => view === tab);

type DashboardProps = {
  start: View;
  busy?: boolean;
  palette: "Graphite" | "Navy";
  clusterName: string;
};

function Dashboard({ start, palette, clusterName, busy }: DashboardProps) {
  const [view, setView] = useState<View>(start);
  const [clusters, setClusters] = useState<ClusterModel[]>(() =>
    (busy ? busyFleet : sampleClusters).map((c) => {
      if (c.name !== clusterName) return c;
      if (
        start === "Topology" ||
        start === "Component settings" ||
        start === "Review changes" ||
        start === "Claim diff" ||
        start === "Claim"
      ) {
        return {
          ...c,
          draft: sampleDraft(c, start === "Claim diff" ? "Claim" : start),
        };
      }
      return c;
    }),
  );
  const [active, setActive] = useState(clusterName);
  const cluster = clusters.find((c) => c.name === active) ?? clusters[0];
  const updateCluster = (
    patch: (current: ClusterModel) => Partial<ClusterModel>,
  ) =>
    setClusters((prev) =>
      prev.map((c) => (c.name === cluster.name ? { ...c, ...patch(c) } : c)),
    );
  const [plane, setPlane] = useState(planes[1]);
  const [component, setComponent] = useState<string>();
  const [environment, setEnvironment] = useState<Environment>();
  const [pins, setPins] = useState(["orders", "billing"]);
  const [toggleMenu, setToggleMenu] = useState(false);
  const [scheme, setScheme] = useState<"light" | "dark">();
  const root = useRef<HTMLDivElement>(null);
  const detail = isClusterPage(view);
  const fleet = environment
    ? clusters.filter((c) => c.environment === environment)
    : clusters;
  const title = view === "Fleet overview" && environment ? environment : view;

  function navigate(next: View, env?: Environment) {
    setEnvironment(env);
    setView(next);
    if (root.current && root.current.clientWidth < 1024) setToggleMenu(false);
    if (root.current && root.current.getBoundingClientRect().top < 0)
      root.current.scrollIntoView();
  }
  const open: OpenCluster = (next, tab = "Overview") => {
    setActive(next.name);
    navigate(tab);
  };
  const inspect: OpenPlane = (next, id) => {
    setPlane(next);
    setComponent(id);
    navigate("Management plane");
  };
  const items = notifications(fleet, environment);
  function show(item: Notice) {
    if ("plane" in item) inspect(item.plane);
    else
      open(
        item.cluster,
        item.cluster.issue === "backup" ? "Backups" : "Overview",
      );
  }
  const pinned = pins.includes(cluster.name);
  return (
    <div
      ref={root}
      className={cn(styles.dashboard, "@container")}
      data-palette={palette}
      data-scheme={scheme}
    >
      <div className="min-h-dvh @min-[1024px]:flex">
        <div
          className={cn(
            styles.rail,
            "shrink-0",
            toggleMenu
              ? "block @min-[1024px]:hidden"
              : "hidden @min-[1024px]:block",
          )}
        >
          <aside className={styles.sidebar}>
            <div
              className={cn(
                styles.brand,
                "flex min-h-17 items-center justify-between pl-2",
              )}
            >
              <Logo />
              <button
                aria-label="Close navigation"
                onClick={() => setToggleMenu(false)}
                className={cn(
                  styles.icon,
                  "@min-[1024px]:absolute @min-[1024px]:invisible",
                )}
              >
                <X size={16} />
              </button>
            </div>
            <nav aria-label="Workspace" className="space-y-1">
              {navigation.map(({ label, Icon }) => (
                <button
                  key={label}
                  className={styles.nav}
                  aria-current={
                    (label === view && !environment) ||
                    (label === "Fleet overview" &&
                      ((detail && !pinned) || view === "Needs attention")) ||
                    (label === "Management planes" &&
                      view === "Management plane")
                      ? "page"
                      : undefined
                  }
                  onClick={() => navigate(label)}
                >
                  <Icon size={17} />
                  {label}
                </button>
              ))}
            </nav>
            <nav aria-label="Environments" className="space-y-0.5">
              <p className="mb-2 px-3 text-[11px] font-semibold tracking-widest text-muted uppercase">
                Environments
              </p>
              {environments.map((name) => (
                <button
                  className={styles.nav}
                  key={name}
                  onClick={() => navigate("Fleet overview", name)}
                  aria-current={environment === name ? "page" : undefined}
                >
                  <EnvironmentName name={name} />
                  <span className="ml-auto text-xs text-muted">
                    {clusters.filter((c) => c.environment === name).length}
                  </span>
                </button>
              ))}
            </nav>
            {pins.length > 0 && (
              <nav aria-label="Pinned clusters" className="space-y-0.5">
                <p className="mb-2 px-3 text-[11px] font-semibold tracking-widest text-muted uppercase">
                  Pinned clusters
                </p>
                {clusters
                  .filter((c) => pins.includes(c.name))
                  .map((c) => (
                    <button
                      className={styles.nav}
                      key={c.name}
                      onClick={() => open(c)}
                      aria-current={
                        detail && c === cluster ? "page" : undefined
                      }
                    >
                      <Box size={16} />
                      {c.name}
                    </button>
                  ))}
              </nav>
            )}
            <div className="mt-auto flex items-center gap-3 border-t border-divider px-2 pt-5">
              <span className="grid size-9 place-items-center rounded-full bg-[var(--violet)]/15 text-[13px] font-semibold text-[var(--violet)]">
                AM
              </span>
              <div className="font-medium">
                Alex Morgan
                <span className="block text-xs font-normal text-muted">
                  Administrator
                </span>
              </div>
            </div>
          </aside>
        </div>
        <div className="min-w-0 grow">
          <header className="flex h-15 items-center gap-2 border-b border-border px-3 text-[13px] @min-[650px]:gap-3 @min-[650px]:px-6">
            <button
              aria-label="Toggle navigation"
              className={styles.icon}
              onClick={() => setToggleMenu(!toggleMenu)}
            >
              <PanelLeft size={17} />
            </button>
            <span className="mr-1 h-4 border-r border-control-edge" />
            <button
              className="min-h-7 text-muted hover:text-text"
              onClick={() => navigate("Fleet overview")}
            >
              Fleet
            </button>
            <ChevronRight className="text-muted" size={13} />
            {detail ? (
              cluster.name
            ) : view === "Management plane" ? (
              <>
                <button
                  className="min-h-7 text-muted hover:text-text"
                  onClick={() => navigate("Management planes")}
                >
                  <span className="hidden @min-[520px]:inline">
                    Management{" "}
                  </span>
                  Planes
                </button>
                <ChevronRight className="text-muted" size={13} />
                <span className="truncate">{plane.name}</span>
              </>
            ) : view === "Fleet overview" && !environment ? (
              "Overview"
            ) : (
              title
            )}
            <div className="ml-auto hidden items-center gap-2 text-xs text-muted @min-[540px]:flex">
              <Clock3 size={14} />
              Nov 10 · 12:00 UTC
            </div>
            <button
              aria-label="Switch theme"
              className={cn(styles.icon, "ml-auto @min-[540px]:ml-0")}
              onClick={() =>
                setScheme(
                  getComputedStyle(root.current!).colorScheme === "dark"
                    ? "light"
                    : "dark",
                )
              }
            >
              <SunMoon size={17} />
            </button>
          </header>
          <main className="mx-auto max-w-[1480px] px-4 py-6 @min-[640px]:px-8 @min-[1250px]:px-10 @min-[1250px]:py-8">
            <div className="@container/content flex flex-col gap-5">
              {detail ? (
                <ClusterPage
                  key={cluster.name}
                  cluster={cluster}
                  updateCluster={updateCluster}
                  open={open}
                  view={view}
                  pinned={pinned}
                  onPin={() =>
                    setPins(
                      pinned
                        ? pins.filter((p) => p !== cluster.name)
                        : [...pins, cluster.name],
                    )
                  }
                />
              ) : view === "New cluster" ? (
                <NewCluster
                  environment={environment}
                  back={() => navigate("Fleet overview", environment)}
                />
              ) : view === "Management planes" ? (
                <PlanesList open={open} inspect={inspect} fleet={clusters} />
              ) : view === "Management plane" ? (
                <PlanePage
                  component={component}
                  fleet={clusters}
                  plane={plane}
                  open={open}
                />
              ) : view === "Needs attention" ? (
                <Notifications
                  items={items}
                  show={show}
                  back={() => navigate("Fleet overview", environment)}
                />
              ) : (
                <>
                  <div>
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <h1>{title}</h1>
                      <button
                        className={styles.primary}
                        onClick={() => {
                          navigate("New cluster", environment);
                        }}
                      >
                        <Plus size={16} />
                        New cluster
                      </button>
                    </div>
                    <p className="mt-1 flex items-center gap-2 text-muted">
                      {fleet.length} clusters ·{" "}
                      {environment
                        ? "1 environment · 1 management plane"
                        : environments.length +
                          " environments · 2 management planes"}
                    </p>
                  </div>
                  <ClusterList
                    fleet={fleet}
                    key={title}
                    open={open}
                    attention={{
                      items,
                      show,
                      viewAll: () => navigate("Needs attention", environment),
                    }}
                  />
                </>
              )}
            </div>
          </main>
        </div>
      </div>
    </div>
  );
}

const meta = {
  title: "concepts/Dashboard",
  component: Dashboard,
  parameters: {
    layout: "fullscreen",
    docs: {
      description: {
        component:
          "These previews use sample data. Select a health group to filter the fleet. Open a cluster and select a component or pod in its topology. Edit cluster settings or change the topology, then review and save a sample change. Reload to reset the preview. Use the palette control to compare Graphite with the current navy background.",
      },
    },
  },
  args: { start: "Fleet overview", palette: "Graphite", clusterName: "orders" },
  argTypes: {
    start: { options: views, control: "select" },
    palette: { options: ["Graphite", "Navy"], control: "radio" },
    clusterName: {
      options: sampleClusters.map((c) => c.name),
      control: "select",
    },
  },
  render: (args) => (
    <Dashboard
      key={args.start + args.clusterName + String(args.busy)}
      {...args}
    />
  ),
} satisfies Meta<typeof Dashboard>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Fleet: Story = { name: "Fleet overview" };
export const Compact: Story = {
  name: "Fleet overview · 10 notifications",
  args: { start: "Fleet overview", busy: true },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Fleet overview" || !args.busy) return;
    const canvas = within(canvasElement);
    const summary = within(
      canvas.getByRole("region", { name: "Needs attention" }),
    );
    await expect(summary.getByText("10")).toBeVisible();
    await expect(summary.getAllByRole("button", { name: /ago$/ })).toHaveLength(
      3,
    );
    await userEvent.click(summary.getByRole("button", { name: "View all" }));
    await expect(canvas.getByRole("status")).toHaveTextContent(
      "1–6 of 10 notifications",
    );
    await userEvent.click(
      canvas.getByRole("button", { name: "Next notifications" }),
    );
    await expect(canvas.getByRole("status")).toHaveTextContent(
      "7–10 of 10 notifications",
    );
    await userEvent.type(
      canvas.getByRole("searchbox", { name: "Search notifications" }),
      "portal",
    );
    await expect(
      canvas.getByRole("button", { name: /Backup failed.*portal/ }),
    ).toBeVisible();
    await expect(
      canvas.queryByRole("button", { name: "Next notifications" }),
    ).not.toBeInTheDocument();
    await userEvent.click(
      canvas.getByRole("button", { name: "Back to fleet overview" }),
    );
  },
};
export const Planes: Story = {
  name: "Management planes",
  args: { start: "Management planes" },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Management planes") return;
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: /^Console .*healthy$/ }),
    );
    await expect(
      canvas.getByRole("heading", { name: "plane-production" }),
    ).toBeVisible();
    await expect(canvas.getByText("plane-production-console-0")).toBeVisible();
    await userEvent.click(canvas.getByRole("button", { name: /Planes$/ }));
  },
};
export const Plane: Story = {
  name: "Management plane health",
  args: { start: "Management plane" },
};
export const Cluster: Story = {
  name: "Cluster health",
  args: { start: "Overview", clusterName: "returns" },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Overview" || args.clusterName !== "returns") return;
    const canvas = within(canvasElement);
    const topology = within(canvas.getByRole("region", { name: "Topology" }));
    await userEvent.click(topology.getByRole("button", { name: "List" }));
    await userEvent.click(
      topology.getByRole("button", { name: /^Brokers .*Not ready/ }),
    );
    await expect(
      canvas.getByRole("button", { name: /returns-zeebe-2/, pressed: true }),
    ).toBeVisible();
    await expect(canvas.getByText(/Readiness probe failed/)).toBeVisible();
    await userEvent.click(
      canvas.getByRole("button", { name: "Back to overview" }),
    );
  },
};
export const Healthy: Story = {
  name: "Healthy cluster",
  args: { start: "Overview", clusterName: "orders" },
};
export const Backups: Story = {
  name: "Backup history",
  args: { start: "Backups", clusterName: "billing" },
};

export const Settings: Story = {
  name: "Cluster settings",
  args: { start: "Settings", clusterName: "orders" },
};
export const Topology: Story = {
  name: "Change topology · standalone Operate",
  args: { start: "Topology", clusterName: "orders" },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Topology") return;
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: "Configure Operate" }),
    );
    await expect(
      canvas.getByRole("heading", { name: "Operate settings" }),
    ).toBeVisible();
    await expect(canvas.getByText("New workload")).toBeVisible();
    await userEvent.click(
      canvas.getByRole("button", { name: "Back to topology" }),
    );
    await expect(
      canvas.getByRole("button", { name: "Operate mode, Standalone" }),
    ).toBeVisible();
  },
};

export const Operate: Story = {
  name: "Configure standalone Operate",
  args: { start: "Component settings", clusterName: "orders" },
};
export const Claim: Story = {
  name: "Edit cluster claim",
  args: { start: "Claim", clusterName: "orders" },
};

export const ClaimDiff: Story = {
  name: "Compare claim YAML",
  args: { start: "Claim diff", clusterName: "orders" },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Claim diff") return;
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "Saved" }));
    await expect(canvas.getByLabelText("Claim YAML")).toHaveTextContent(
      "completed: 7",
    );
    await userEvent.click(canvas.getByRole("button", { name: "Proposed" }));
    await expect(canvas.getByLabelText("Claim YAML")).toHaveTextContent(
      "completed: 14",
    );
    await userEvent.click(canvas.getByRole("button", { name: "Diff" }));
    const diff = within(canvas.getByRole("figure", { name: "Claim diff" }));
    await expect(
      diff.getByText("completed: 7", { selector: "del" }),
    ).toBeVisible();
    await expect(
      diff.getByText("completed: 14", { selector: "ins" }),
    ).toBeVisible();
  },
};
export const Endpoints: Story = {
  name: "Cluster endpoints",
  args: { start: "Endpoints", clusterName: "orders" },
};
export const Review: Story = {
  name: "Review changes",
  args: { start: "Review changes", clusterName: "orders" },
  play: async ({ canvasElement, args }) => {
    if (args.start !== "Review changes") return;
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: "Back to editing" }),
    );
    await userEvent.click(
      canvas.getByRole("button", { name: "Review changes" }),
    );
    await expect(
      canvas.getByRole("heading", { name: "Expected impact" }),
    ).toBeVisible();
    await expect(canvas.getByText("DB_USERNAME")).toBeVisible();
    await expect(canvas.getByText("orders-db")).toBeVisible();
    await expect(canvas.getByText("username")).toBeVisible();
  },
};
