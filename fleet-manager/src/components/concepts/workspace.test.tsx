import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, onTestFinished, vi } from "vitest";
import { SETUP_ITEMS } from "../fleet/nav";
import { Workspace } from "./workspace";
import {
  Navigation,
  WorkspaceLink,
  WorkspaceStory,
} from "./workspace-navigation";
import { sampleFleet } from "./workspace-fleet";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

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
  expect(alerts.getByText("3")).toBeTruthy();
  expect(alerts.queryByText(/team-store/)).toBeNull();
  expect(alerts.queryByRole("button", { name: "View all" })).toBeNull();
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

it("starts each embedded story on its own page even if the frame has a previous route", async () => {
  vi.stubGlobal("top", {});
  window.history.replaceState(null, "", "/iframe.html?viewMode=story#/setup");
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/settings" />);
  expect(screen.getByRole("textbox", { name: "Branch" })).toBeTruthy();
  await user.click(screen.getByRole("link", { name: "Fleet overview" }));
  expect(screen.getByRole("heading", { name: "Fleet overview" })).toBeTruthy();
  expect(window.location.hash).toBe("#/setup");
});

it("keeps the global outage visible for an empty environment", async () => {
  const user = userEvent.setup();
  render(<Workspace scenario="Partial" />);
  await user.click(screen.getByRole("link", { name: "No environment 0" }));
  expect(screen.getByText("No clusters yet")).toBeTruthy();
  expect(screen.getByText("Backup storage unavailable")).toBeTruthy();
});

it.each(["Read only", "Expired"] as const)(
  "prevents environment changes in the %s preview",
  (scenario) => {
    const { unmount } = render(
      <Workspace
        initialPath="/setup/environments/production"
        scenario={scenario}
      />,
    );
    expect(
      screen.queryByRole("button", { name: "Edit environment" }),
    ).toBeNull();
    unmount();
    render(
      <Workspace initialPath="/setup/new-environment" scenario={scenario} />,
    );
    expect(screen.queryByRole("textbox", { name: "Name" })).toBeNull();
    expect(screen.getByRole("main").textContent).toContain("Read only");
  },
);

it.each(["No environments", "Empty"] as const)(
  "lets the first environment use an absent name in the %s preview",
  async (scenario) => {
    const user = userEvent.setup();
    render(<Workspace initialPath="/setup/environments" scenario={scenario} />);
    expect(screen.getByText("No resources yet.")).toBeTruthy();
    await user.click(screen.getByRole("link", { name: "New environment" }));
    await user.type(
      screen.getByRole("textbox", { name: "Name" }),
      "production",
    );
    expect(screen.getByRole("button", { name: "Save preview" })).toHaveProperty(
      "disabled",
      false,
    );
  },
);

it.each(["Empty", "Unreadable", "Loading", "Stale"] as const)(
  "keeps sample clusters out of management planes when the fleet is %s",
  async (scenario) => {
    const user = userEvent.setup();
    render(<Workspace scenario={scenario} />);
    await user.click(screen.getByRole("link", { name: "Management planes" }));
    const main = within(screen.getByRole("main"));
    expect(
      main.getByRole("heading", { name: "Management planes" }),
    ).toBeTruthy();
    expect(main.queryByRole("button", { name: "orders" })).toBeNull();
    if (scenario === "Unreadable")
      expect(main.getByRole("alert").textContent).toContain(
        "Cannot read clusters",
      );
  },
);

it("does not offer Production when there are no environments", async () => {
  const user = userEvent.setup();
  render(<Workspace scenario="No environments" />);
  await user.click(screen.getByRole("link", { name: "New cluster" }));
  expect(screen.getByRole("heading", { name: "New cluster" })).toBeTruthy();
  expect(screen.queryByRole("button", { name: /^Environment,/ })).toBeNull();
  expect(screen.getByText(/No environments configured/)).toBeTruthy();
});

it("keeps ownership of the color after a direct save", async () => {
  const user = userEvent.setup();
  render(
    <Workspace
      initialPath="/setup/environments/production"
      scenario="Direct"
    />,
  );
  async function changeColor(value: string) {
    await user.click(screen.getByRole("button", { name: "Edit environment" }));
    const field = screen.getByRole("textbox", { name: "Color" });
    await user.clear(field);
    await user.type(field, value);
  }
  await changeColor("#af2255");
  await user.click(
    screen.getByRole("checkbox", { name: "Take over these fields" }),
  );
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  expect(screen.getByText("#af2255")).toBeTruthy();
  const marker = screen
    .getByRole("link", { name: "Production 4" })
    .querySelector("span");
  expect(marker?.style.backgroundColor).toBe("rgb(175, 34, 85)");
  await changeColor("#222222");
  expect(
    screen.queryByRole("checkbox", { name: "Take over these fields" }),
  ).toBeNull();
  expect(screen.getByRole("button", { name: "Save preview" })).toHaveProperty(
    "disabled",
    false,
  );
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  await user.click(screen.getByRole("link", { name: "Management planes" }));
  await user.click(screen.getByRole("heading", { name: "plane-production" }));
  const plane = within(screen.getByRole("main"));
  const dot = plane.getByText("Production").querySelector("span");
  expect(dot?.style.backgroundColor).toBe("rgb(34, 34, 34)");
});

it("distinguishes clusters by namespace in the list of links", () => {
  render(<Workspace />);
  const table = within(screen.getByRole("region", { name: "Clusters" }));
  for (const id of ["team-orders/orders", "team-west/orders"]) {
    expect(table.getByRole("link", { name: id }).getAttribute("href")).toBe(
      "#/fleet/clusters/" + id,
    );
  }
});

it("keeps the settings draft when the user visits Fleet and returns", async () => {
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/settings" />);
  await user.type(screen.getByRole("textbox", { name: "Branch" }), "-preview");
  await user.click(screen.getByRole("link", { name: "Fleet overview" }));
  expect(screen.queryByRole("textbox", { name: "Branch" })).toBeNull();
  await user.click(screen.getByRole("link", { name: "Setup" }));
  await user.click(
    within(screen.getByRole("main")).getByRole("link", { name: "Settings" }),
  );
  expect(screen.getByRole("textbox", { name: "Branch" })).toHaveProperty(
    "value",
    "main-preview",
  );
  await user.click(screen.getByRole("button", { name: "Reset" }));
  expect(screen.getByRole("textbox", { name: "Branch" })).toHaveProperty(
    "value",
    "main",
  );
});

it.each([
  ["release", "release"],
  ["", "the repository’s default branch"],
])(
  "uses the saved Git branch %j for environment edits",
  async (saved, label) => {
    const user = userEvent.setup();
    render(<Workspace initialPath="/setup/settings" />);
    expect(screen.getByRole("checkbox", { name: "Git mode" })).toHaveProperty(
      "checked",
      true,
    );
    const branch = screen.getByRole("textbox", { name: "Branch" });
    await user.clear(branch);
    if (saved) await user.type(branch, saved);
    await user.click(screen.getByRole("button", { name: "Save preview" }));
    await user.type(branch, "-draft");
    await user.click(screen.getByRole("checkbox", { name: "Git mode" }));
    await user.click(
      within(screen.getByRole("navigation", { name: "Breadcrumb" })).getByRole(
        "link",
        { name: "Setup" },
      ),
    );
    await user.click(
      within(screen.getByRole("main")).getByRole("link", {
        name: "Environments",
      }),
    );
    await user.click(screen.getByRole("link", { name: /^production/ }));
    await user.click(screen.getByRole("button", { name: "Edit environment" }));
    expect(screen.getByText(/Preview a commit/).textContent).toContain(label);
  },
);

it("keeps the empty environment list consistent with the navigation", () => {
  render(<Workspace scenario="Empty" />);
  expect(screen.queryByRole("navigation", { name: "Environments" })).toBeNull();
});

it("shows only healthy planes in the quiet fleet", () => {
  render(<Workspace initialPath="/fleet/planes" scenario="Quiet" />);
  expect(screen.getByText("plane-production")).toBeTruthy();
  expect(screen.queryByText("plane-nonproduction")).toBeNull();
});

it("reports an unavailable broker as a readiness failure without a separate warning", () => {
  render(<Workspace initialPath="/fleet/clusters/team-orders/returns" />);
  expect(screen.getByText("One broker is unavailable")).toBeTruthy();
  expect(screen.getByText("None reported")).toBeTruthy();
});

it.each(["Expired", "Read only"] as const)(
  "shows saved credentials without a picker for %s settings",
  (scenario) => {
    render(<Workspace initialPath="/setup/settings" scenario={scenario} />);
    expect(screen.getByText("fleet-git")).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: /^Git credentials Secret/ }),
    ).toBeNull();
  },
);

it("counts each namespace once in the environment summary", () => {
  render(<Workspace initialPath="/setup/environments" />);
  const main = within(screen.getByRole("main"));
  expect(main.getByRole("link", { name: /^production/ }).textContent).toContain(
    "3 namespaces",
  );
  expect(
    main.getByRole("link", { name: /^development/ }).textContent,
  ).toContain("4 namespaces");
});

function mockMenuScroll() {
  const scroll = Element.prototype.scrollIntoView;
  Element.prototype.scrollIntoView = vi.fn();
  onTestFinished(() => {
    Element.prototype.scrollIntoView = scroll;
  });
}

it("allows a cleared Secret to be restored while listing is unavailable", async () => {
  mockMenuScroll();
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/settings" scenario="Partial" />);
  const branch = screen.getByRole("textbox", { name: "Branch" });
  await user.type(branch, "-draft");
  await user.click(
    screen.getByRole("button", { name: "Git credentials Secret, fleet-git" }),
  );
  await user.click(await screen.findByRole("menuitemradio", { name: "None" }));
  await user.click(
    screen.getByRole("button", { name: "Git credentials Secret, None" }),
  );
  await user.click(
    await screen.findByRole("menuitemradio", { name: "fleet-git" }),
  );
  expect(
    screen.getByRole("button", { name: "Git credentials Secret, fleet-git" }),
  ).toBeTruthy();
  expect(branch).toHaveProperty("value", "main-draft");
});

it("names the affected backup storage in the breadcrumb", async () => {
  const user = userEvent.setup();
  render(<Workspace />);
  await user.click(screen.getByText("Backup storage unavailable"));
  const trail = within(screen.getByRole("navigation", { name: "Breadcrumb" }));
  expect(trail.getByText("archive-store").getAttribute("aria-current")).toBe(
    "page",
  );
});

it("accepts a DNS name and an optional color but rejects an overlong environment name", async () => {
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/new-environment" />);
  const name = screen.getByRole("textbox", { name: "Name" });
  const save = screen.getByRole("button", { name: "Save preview" });
  await user.type(name, "a".repeat(64));
  expect(save).toHaveProperty("disabled", true);
  await user.clear(name);
  await user.type(name, "eu.prod");
  await user.clear(screen.getByRole("textbox", { name: "Color" }));
  expect(save).toHaveProperty("disabled", false);
});

it("keeps a claim without a cluster visible without offering cluster actions", async () => {
  const user = userEvent.setup();
  render(<Workspace />);
  expect(screen.queryByRole("link", { name: "team-intake/claims" })).toBeNull();
  expect(
    screen.queryByRole("button", { name: "Pin team-intake/claims" }),
  ).toBeNull();
  await user.click(
    screen.getByRole("button", { name: /^Status for team-intake\/claims/ }),
  );
  expect(screen.getByText(/Claim accepted/)).toBeTruthy();
});

it.each(["Normal", "Busy", "Partial"] as const)(
  "assigns a namespace to one environment in the %s fleet",
  (scenario) => {
    const byNamespace = new Map<string, string>();
    for (const { namespace, environment } of sampleFleet(scenario)) {
      if (byNamespace.has(namespace))
        expect(byNamespace.get(namespace)).toBe(environment);
      byNamespace.set(namespace, environment);
    }
  },
);

it("opens the Backups tab from an alert and the overview from the same cluster’s row", async () => {
  const user = userEvent.setup();
  render(<Workspace initialPath="/fleet?environment=Production" />);
  const alerts = within(
    screen.getByRole("region", { name: "Needs attention" }),
  );
  await user.click(alerts.getByText("Backup failed"));
  expect(screen.getByRole("heading", { name: "Backups" })).toBeTruthy();
  await user.click(
    screen.getByRole("link", { name: "Back to fleet overview" }),
  );
  await user.click(screen.getByRole("link", { name: "team-billing/billing" }));
  expect(screen.getByRole("heading", { name: "Overview" })).toBeTruthy();
});

it("offers only configured environments when creating from the unassigned fleet", async () => {
  mockMenuScroll();
  const user = userEvent.setup();
  render(<Workspace initialPath="/fleet?environment=No%20environment" />);
  await user.click(screen.getByRole("link", { name: "New cluster" }));
  await user.click(
    screen.getByRole("button", { name: "Environment, Production" }),
  );
  expect(
    await screen.findByRole("menuitemradio", { name: "Staging" }),
  ).toBeTruthy();
  expect(
    screen.queryByRole("menuitemradio", { name: "No environment" }),
  ).toBeNull();
});

it("keeps the live color and blocks further edits while GitOps is pending", async () => {
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/environments/production" />);
  await user.click(screen.getByRole("button", { name: "Edit environment" }));
  const color = screen.getByRole("textbox", { name: "Color" });
  await user.clear(color);
  await user.type(color, "#af2255");
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  expect(screen.getByText(/Waiting for GitOps/)).toBeTruthy();
  expect(screen.getByText("#285cbd")).toBeTruthy();
  expect(screen.getByText("#af2255")).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Edit environment" })).toBeNull();
  await user.click(screen.getByRole("link", { name: "Back to environments" }));
  await user.click(screen.getByRole("link", { name: /^production/ }));
  expect(screen.getByText(/Waiting for GitOps/)).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Edit environment" })).toBeNull();
});

it("keeps the pending file visible when leaving a new environment", async () => {
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/new-environment" />);
  await user.type(screen.getByRole("textbox", { name: "Name" }), "qa");
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  await user.click(screen.getByRole("link", { name: "Back to environments" }));
  expect(
    screen.getByText("clusters/prod/_cluster/environments/qa.yaml"),
  ).toBeTruthy();
  await user.click(screen.getByRole("link", { name: "New environment" }));
  await user.type(screen.getByRole("textbox", { name: "Name" }), "qa");
  expect(screen.getByRole("button", { name: "Save preview" })).toHaveProperty(
    "disabled",
    true,
  );
});

it("shows the pending claim under the Git folder from Settings", () => {
  render(<Workspace scenario="Git" />);
  expect(
    screen.getByText("clusters/prod/team-a/camundaclusterclaims/orders.yaml"),
  ).toBeTruthy();
});

it("marks only Management planes current after opening a scoped plane alert", async () => {
  const user = userEvent.setup();
  render(<Workspace initialPath="/fleet?environment=Staging" />);
  await user.click(screen.getByText("Console not ready"));
  expect(
    screen.getByRole("link", { name: "Management planes", current: "page" }),
  ).toBeTruthy();
  expect(
    screen.getByRole("link", { name: /^Staging/ }).getAttribute("aria-current"),
  ).toBeNull();
});

it.each([
  ["staging", "#7145c9"],
  ["development", "#885304"],
])("starts %s edits with the environment’s own color", async (name, value) => {
  const user = userEvent.setup();
  render(<Workspace initialPath={"/setup/environments/" + name} />);
  await user.click(screen.getByRole("button", { name: "Edit environment" }));
  expect(screen.getByRole("textbox", { name: "Color" })).toHaveProperty(
    "value",
    value,
  );
});

it("drops a previous environment scope when none are configured", () => {
  render(
    <Workspace
      initialPath="/fleet?environment=Production"
      scenario="No environments"
    />,
  );
  expect(screen.getByText("12 clusters · All environments")).toBeTruthy();
  expect(screen.getByRole("link", { name: "team-west/orders" })).toBeTruthy();
  expect(screen.queryByText("No clusters yet")).toBeNull();
});

it.each([
  ["Read only", "get"],
  ["Expired", "get, patch, update"],
  ["Normal", "get, patch, update"],
] as const)(
  "shows the app’s ConfigMap permissions for the %s scenario",
  (scenario, verbs) => {
    render(<Workspace initialPath="/setup/settings" scenario={scenario} />);
    const row = screen.getByRole("row", { name: /configmaps/ });
    expect(within(row).getByText(verbs)).toBeTruthy();
  },
);

it("omits a ConfigMap grant when Settings cannot read it", () => {
  render(<Workspace initialPath="/setup/settings" scenario="Unreadable" />);
  expect(screen.getByText("Cannot read the settings ConfigMap.")).toBeTruthy();
  expect(screen.queryByRole("row", { name: /configmaps/ })).toBeNull();
});

it("does not claim list access when the Secret list is unavailable", () => {
  render(<Workspace initialPath="/setup/settings" scenario="Partial" />);
  expect(screen.getByText(/Cannot list Secrets/)).toBeTruthy();
  const row = screen.getByRole("row", { name: /secrets/ });
  expect(within(row).getByText("get")).toBeTruthy();
});

it("lists the same environments in Setup, navigation and New cluster", async () => {
  mockMenuScroll();
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/environments" />);
  const list = within(screen.getByRole("main"));
  const names = list
    .getAllByRole("link")
    .filter((link) =>
      link.getAttribute("href")?.startsWith("#/setup/environments/"),
    )
    .map((link) => link.getAttribute("href")?.split("/").at(-1))
    .sort();
  const navigation = within(
    screen.getByRole("navigation", { name: "Environments" }),
  );
  const scopes = navigation
    .getAllByRole("link")
    .map((link) => link.textContent?.replace(/\d+$/, "").trim().toLowerCase())
    .filter((name) => name !== "no environment");
  expect(names).toEqual(scopes.sort());
  await user.click(screen.getByRole("link", { name: "Fleet overview" }));
  await user.click(screen.getByRole("link", { name: "New cluster" }));
  await user.click(screen.getByRole("button", { name: /^Environment,/ }));
  const options = await screen.findAllByRole("menuitemradio");
  expect(
    options.map((option) => option.textContent?.toLowerCase()).sort(),
  ).toEqual(names);
});

it("never asks for a new session when login is off", () => {
  render(
    <Workspace scenario="Expired" role="local" initialPath="/setup/settings" />,
  );
  expect(screen.queryByRole("link", { name: "Open sign-in" })).toBeNull();
  expect(
    screen.getByRole("textbox", { name: "Branch" }).matches(":disabled"),
  ).toBe(false);
});

it("keeps a directly created environment in Setup and the cluster picker", async () => {
  mockMenuScroll();
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/new-environment" scenario="Direct" />);
  await user.type(screen.getByRole("textbox", { name: "Name" }), "qa");
  const color = screen.getByRole("textbox", { name: "Color" });
  await user.clear(color);
  await user.type(color, "#af2255");
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  await user.click(screen.getByRole("link", { name: "Back to environments" }));
  expect(
    within(screen.getByRole("main")).getByRole("link", { name: /^qa/ }),
  ).toBeTruthy();
  await user.click(screen.getByRole("link", { name: "New environment" }));
  await user.type(screen.getByRole("textbox", { name: "Name" }), "qa");
  expect(screen.getByRole("button", { name: "Save preview" })).toHaveProperty(
    "disabled",
    true,
  );
  await user.click(screen.getByRole("link", { name: "Qa 0" }));
  await user.click(screen.getByRole("link", { name: "New cluster" }));
  const picker = screen.getByRole("button", { name: "Environment, Qa" });
  expect(picker.querySelector("span span")?.getAttribute("style")).toContain(
    "rgb(175, 34, 85)",
  );
  await user.click(picker);
  const choice = await screen.findByRole("menuitemradio", { name: "Qa" });
  expect(choice.querySelector("span span")?.getAttribute("style")).toContain(
    "rgb(175, 34, 85)",
  );
});

it("keeps plane alerts out of an environment the plane does not serve", () => {
  render(<Workspace initialPath="/fleet?environment=Qa" />);
  expect(screen.getByText("Backup storage unavailable")).toBeTruthy();
  expect(screen.queryByText("Console not ready")).toBeNull();
});

it("shows the expired session in the account menu", async () => {
  const user = userEvent.setup();
  render(<Workspace scenario="Expired" />);
  await user.click(screen.getByRole("button", { name: "AM, Account" }));
  const account = within(
    await screen.findByRole("dialog", { name: "Account" }),
  );
  expect(account.getByText("Session ended")).toBeTruthy();
  expect(account.queryByText(/Session ends at/)).toBeNull();
});

it("unlocks the retained Settings draft when signing in after expiry", async () => {
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/settings" scenario="Expired" />);
  await user.click(screen.getByRole("button", { name: "AM, Account" }));
  await user.click(await screen.findByRole("link", { name: "Sign out" }));
  await user.click(screen.getByRole("link", { name: "Sign in again" }));
  expect(screen.queryByText("Your session ended")).toBeNull();
  await user.click(screen.getByRole("link", { name: "Setup" }));
  await user.click(
    within(screen.getByRole("main")).getByRole("link", { name: "Settings" }),
  );
  const branch = screen.getByRole("textbox", { name: "Branch" });
  expect(branch).toHaveProperty("value", "release");
  expect(branch.matches(":disabled")).toBe(false);
});

it("respects a caller’s link handler and a separate browsing context", async () => {
  const user = userEvent.setup();
  const navigate = vi.fn();
  const clicked = vi.fn();
  render(
    <Navigation value={navigate}>
      <WorkspaceLink href="/setup" target="_blank" onClick={clicked}>
        Setup
      </WorkspaceLink>
    </Navigation>,
  );
  await user.click(screen.getByRole("link", { name: "Setup" }));
  expect(clicked).toHaveBeenCalledOnce();
  expect(navigate).not.toHaveBeenCalled();
});

it("opens destinations from Docs in the source story and keeps the draft editable", async () => {
  const docs =
    "/preview/iframe.html?id=concepts-workspace--docs&viewMode=docs&globals=theme:light";
  window.history.replaceState(null, "", docs);
  const user = userEvent.setup();
  render(
    <WorkspaceStory id="concepts-workspace--expired">
      <Workspace initialPath="/setup/settings" scenario="Expired" />
    </WorkspaceStory>,
  );
  const fleet = screen.getByRole("link", { name: "Fleet overview" });
  const link = screen.getByRole("link", { name: "Open sign-in" });
  expect(link.getAttribute("target")).toBe("_blank");
  for (const [anchor, path] of [
    [fleet, "#/fleet"],
    [link, "#/auth/signed-in"],
  ] as const) {
    const url = new URL(anchor.getAttribute("href")!, window.location.href);
    expect(url.pathname).toBe("/preview/iframe.html");
    expect(url.searchParams.get("viewMode")).toBe("story");
    expect(url.searchParams.get("id")).toBe("concepts-workspace--expired");
    expect(url.searchParams.get("globals")).toBe("theme:light");
    expect(url.hash).toBe(path);
  }
  await user.click(link);
  expect(screen.queryByText("Your session ended")).toBeNull();
  const branch = screen.getByRole("textbox", { name: "Branch" });
  expect(branch).toHaveProperty("value", "release");
  expect(branch.matches(":disabled")).toBe(false);
  await user.click(fleet);
  expect(screen.getByRole("heading", { name: "Fleet overview" })).toBeTruthy();
  expect(window.location.href).toBe(new URL(docs, window.location.origin).href);
});

it("shows a color change only when the color differs", async () => {
  const user = userEvent.setup();
  render(<Workspace initialPath="/setup/new-environment" />);
  await user.type(screen.getByRole("textbox", { name: "Name" }), "qa");
  expect(screen.queryByText(/^Color ·/)).toBeNull();
  await user.clear(screen.getByRole("textbox", { name: "Color" }));
  expect(screen.getByText("Color · #285cbd → Default")).toBeTruthy();
});

it("shows a muted marker in New cluster after clearing an environment color", async () => {
  mockMenuScroll();
  const user = userEvent.setup();
  render(
    <Workspace
      initialPath="/setup/environments/production"
      scenario="Direct"
    />,
  );
  await user.click(screen.getByRole("button", { name: "Edit environment" }));
  await user.clear(screen.getByRole("textbox", { name: "Color" }));
  await user.click(
    screen.getByRole("checkbox", { name: "Take over these fields" }),
  );
  await user.click(screen.getByRole("button", { name: "Save preview" }));
  await user.click(screen.getByRole("link", { name: "View clusters" }));
  await user.click(screen.getByRole("link", { name: "New cluster" }));

  const picker = screen.getByRole("button", {
    name: "Environment, Production",
  });
  expect(picker.querySelector(".bg-muted")).toBeTruthy();
  await user.click(picker);
  const option = await screen.findByRole("menuitemradio", {
    name: "Production",
  });
  expect(option.querySelector(".bg-muted")).toBeTruthy();
});
