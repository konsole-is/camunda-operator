import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it } from "vitest";
import { SETUP_ITEMS } from "../fleet/nav";
import { Workspace } from "./workspace";

afterEach(cleanup);

it("links each Setup section to its own destination", () => {
  render(<Workspace initialPath="/setup" />);
  const home = within(screen.getByRole("main"));
  for (const item of SETUP_ITEMS) {
    expect(
      home.getByRole("link", { name: item.label }).getAttribute("href"),
    ).toBe("#" + item.href);
  }
});

it("keeps a denied Setup page out of the cluster manager workspace", async () => {
  const user = userEvent.setup();
  render(<Workspace role="cluster-manager" initialPath="/setup/settings" />);
  expect(
    screen.getByRole("heading", { name: "Setup is for admins" }),
  ).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Setup" })).toBeNull();
  expect(screen.queryByLabelText("Repository")).toBeNull();
  await user.click(screen.getByRole("link", { name: "Go to Fleet" }));
  expect(screen.getByRole("heading", { name: "Fleet overview" })).toBeTruthy();
});

it("shows no cluster counts or empty result when the list is unreadable", () => {
  render(<Workspace scenario="Unreadable" />);
  expect(screen.getByRole("alert").textContent).toContain(
    "Cannot read clusters",
  );
  expect(
    screen.queryByText(/0 clusters|No clusters|No active alerts|of 0 ready/),
  ).toBeNull();
  expect(screen.queryByRole("searchbox")).toBeNull();
});

it("pins two orders clusters independently and opens the right namespace", async () => {
  const user = userEvent.setup();
  render(<Workspace />);
  await user.click(
    screen.getByRole("button", { name: "Pin team-west/orders" }),
  );
  const pins = within(
    screen.getByRole("navigation", { name: "Pinned clusters" }),
  );
  expect(pins.getByRole("link", { name: "team-orders/orders" })).toBeTruthy();
  await user.click(pins.getByRole("link", { name: "team-west/orders" }));
  expect(
    screen.getByRole("heading", { name: "team-west/orders" }),
  ).toBeTruthy();
});

it("keeps global alerts when an environment scopes the fleet and search only narrows the table", async () => {
  const user = userEvent.setup();
  render(<Workspace />);
  await user.click(screen.getByRole("link", { name: "Production 4" }));
  const alerts = within(
    screen.getByRole("region", { name: "Needs attention" }),
  );
  expect(alerts.getByText(/Global/)).toBeTruthy();
  expect(alerts.queryByText(/team-store/)).toBeNull();
  await user.type(
    screen.getByRole("searchbox", { name: "Search clusters" }),
    "missing",
  );
  expect(screen.getByText(/No clusters match/)).toBeTruthy();
  expect(alerts.getByText(/team-billing/)).toBeTruthy();
  expect(screen.getByText("3 of 4 ready")).toBeTruthy();
});

it("keeps the settings draft on a conflict and tests only saved values", async () => {
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/settings" scenario="Conflict" />);
  const branch = screen.getByRole("textbox", { name: "Branch" });
  await user.clear(branch);
  await user.type(branch, "release");
  expect(
    screen.getByRole("button", { name: "Test the connection" }),
  ).toHaveProperty("disabled", true);
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  expect(screen.getByRole("alert").textContent).toContain("changed");
  expect(branch).toHaveProperty("value", "release");
  await user.click(screen.getByRole("button", { name: "Reload" }));
  expect(branch).toHaveProperty("value", "main");
});
