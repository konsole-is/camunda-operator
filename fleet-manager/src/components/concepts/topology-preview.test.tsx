import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { useState } from "react";
import { ClusterPage } from "./cluster-preview";
import { ComponentInspector } from "./component-inspector";
import { reviewErrors } from "./component-settings";
import {
  clusters,
  isReady,
  type Cluster,
  type ClusterPageName,
} from "./fixtures";
import { configOf, sessionFor, stepsOf, writeClaim } from "./settings-data";
import { partsOf, podsOf } from "./topology-data";
import { Topology } from "./topology-preview";

afterEach(cleanup);

const orders = clusters[0];

function Preview({ initial }: { initial: Cluster }) {
  const [cluster, setCluster] = useState(initial);
  const [view, setView] = useState<ClusterPageName>("Review changes");
  return (
    <ClusterPage
      cluster={cluster}
      view={view}
      updateCluster={(patch) => setCluster((c) => ({ ...c, ...patch(c) }))}
      open={(_, tab) => setView(tab ?? "Overview")}
      pinned={false}
      onPin={vi.fn()}
    />
  );
}

it("keeps the original service account annotation keys in review", () => {
  const draft = writeClaim(
    sessionFor(orders),
    stepsOf("spec.cluster.serviceAccount.annotations"),
    { "a..b": "one", "example.com/team": "two" },
  );
  render(<Preview initial={{ ...orders, draft }} />);
  expect(screen.getByText("a..b")).toBeTruthy();
  expect(screen.getByText("example.com/team")).toBeTruthy();
});

it("reports the saved broker count when the failed pod remains", async () => {
  const user = userEvent.setup();
  const returns = clusters[1];
  const draft = writeClaim(
    sessionFor(returns),
    stepsOf("spec.cluster.zeebe.replicas"),
    4,
  );
  render(<Preview initial={{ ...returns, draft }} />);
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  expect(
    screen.getAllByText(/Only 3 of 4 brokers are ready/).length,
  ).toBeGreaterThan(0);
  expect(screen.getByRole("button", { name: "Inspect pod" })).toBeTruthy();
});

it("clears the broker alert after the failed pod leaves the preview", async () => {
  const user = userEvent.setup();
  const returns = clusters[1];
  const draft = writeClaim(
    writeClaim(
      sessionFor(returns),
      stepsOf("spec.cluster.zeebe.replicationFactor"),
      2,
    ),
    stepsOf("spec.cluster.zeebe.replicas"),
    2,
  );
  render(<Preview initial={{ ...returns, draft }} />);
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  expect(screen.getByText(/Saved in this preview/)).toBeTruthy();
  expect(screen.queryByText("Broker not ready")).toBeNull();
  expect(screen.queryByText("View backups")).toBeNull();
});

it("uses the saved access host for embedded apps", () => {
  const config = configOf(orders);
  const cluster = {
    ...orders,
    config: {
      ...config,
      plugins: config.plugins!.map((plugin) =>
        plugin.section === "access"
          ? { ...plugin, parameters: { host: "custom.example.com" } }
          : plugin,
      ),
    },
  };
  render(
    <ComponentInspector
      cluster={cluster}
      part={partsOf(cluster).services[0]}
      app="Operate"
      close={vi.fn()}
      edit={vi.fn()}
      claim={vi.fn()}
    />,
  );
  expect(screen.getByText("https://custom.example.com/operate")).toBeTruthy();
});

it("blocks a gateway with no pods in the preview", () => {
  expect(
    reviewErrors(orders, {
      ...configOf(orders),
      cluster: { gateway: { replicas: 0 } },
    }),
  ).toContainEqual(expect.stringMatching(/replicas for Gateway/));
});

it("shows both partition leaders on the only broker after scaling down", () => {
  const config = {
    ...configOf(orders),
    cluster: { zeebe: { replicas: 1, replicationFactor: 1, partitions: 2 } },
  };
  expect(reviewErrors(orders, config)).toEqual([]);
  const cluster = { ...orders, config };
  render(
    <ComponentInspector
      cluster={cluster}
      part={partsOf(cluster).brokers}
      close={vi.fn()}
      edit={vi.fn()}
      claim={vi.fn()}
    />,
  );
  expect(screen.getAllByText(/^Partition \d+$/)).toHaveLength(2);
  expect(
    screen.getAllByText("orders-zeebe-0", { selector: "dd" }),
  ).toHaveLength(2);
});

it.each(["zeebe", "gateway"])(
  "applies the six-replica preview limit to %s in the full editor",
  (component) => {
    const errors = (replicas: number) =>
      reviewErrors(orders, {
        ...configOf(orders),
        cluster: { [component]: { replicas } },
      });
    expect(errors(6)).toEqual([]);
    expect(errors(7)).toContainEqual(expect.stringMatching(/6 replicas/));
  },
);

it("shows a saved Optimize attachment in the topology list", async () => {
  const user = userEvent.setup();
  const config = {
    ...configOf(orders),
    attachments: { optimize: { managementAuthConfigRef: "keycloak" } },
  };
  render(
    <Topology
      parts={partsOf({ ...orders, config })}
      inspect={vi.fn()}
      edit={vi.fn()}
    />,
  );
  await user.click(screen.getByRole("button", { name: "List" }));
  expect(screen.getByText("Optimize · Enabled")).toBeTruthy();
});

it("stops showing running workloads after the user saves a suspension", async () => {
  const user = userEvent.setup();
  const draft = writeClaim(sessionFor(orders), stepsOf("spec.suspend"), true);
  render(<Preview initial={{ ...orders, draft }} />);
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  expect(screen.getByText("Suspended")).toBeTruthy();
  expect(screen.queryAllByText(/pods ready/)).toHaveLength(0);
  expect(screen.getByRole("button", { name: "Edit claim" })).toBeTruthy();
});

it("excludes suspended workloads from fleet readiness", () => {
  const cluster = { ...orders, config: { ...configOf(orders), suspend: true } };
  expect(isReady(cluster)).toBe(false);
  expect(podsOf(partsOf(cluster))).toEqual([]);
});

it("shows the broker service for access when the gateway is embedded", () => {
  const cluster = {
    ...orders,
    config: {
      ...configOf(orders),
      cluster: { gateway: { mode: "Embedded" as const } },
    },
  };
  render(
    <ComponentInspector
      cluster={cluster}
      part={partsOf(cluster).access}
      close={vi.fn()}
      edit={vi.fn()}
      claim={vi.fn()}
    />,
  );
  expect(screen.getByText("orders-zeebe")).toBeTruthy();
});

it("restores the memory alert when the affected broker starts again", async () => {
  const user = userEvent.setup();
  const checkout = clusters.find((c) => c.name === "checkout")!;
  const draft = writeClaim(sessionFor(checkout), stepsOf("spec.suspend"), true);
  render(<Preview initial={{ ...checkout, draft }} />);
  const click = (name: string) =>
    user.click(screen.getByRole("button", { name }));
  await click("Save preview");
  await click("Edit claim");
  await user.click(
    screen.getByRole("checkbox", { name: "Suspend the cluster" }),
  );
  await click("Review changes");
  await click("Save preview");
  expect(screen.getByRole("button", { name: "Inspect pod" })).toBeTruthy();
  expect(screen.getByText(/A broker uses 86%/)).toBeTruthy();
});
