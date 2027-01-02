import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { ComponentInspector } from "./component-inspector";
import { reviewErrors } from "./component-settings";
import { clusters } from "./fixtures";
import { configOf } from "./settings-data";
import { partsOf } from "./topology-data";
import { Topology } from "./topology-preview";

afterEach(cleanup);

const orders = clusters[0];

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
