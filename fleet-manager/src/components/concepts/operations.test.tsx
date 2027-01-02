import { StrictMode } from "react";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it } from "vitest";
import { Operations } from "./operations";

afterEach(cleanup);

const button = (name: string) =>
  screen.getByRole<HTMLButtonElement>("button", { name });

const heading = (name: string) =>
  screen.getByRole("heading", { level: 1, name });

it("keeps focus on Docs navigation when multiple stories mount", () => {
  render(<button>Docs navigation</button>);
  const navigation = button("Docs navigation");
  navigation.focus();
  render(
    <StrictMode>
      <Operations start="Release change" />
      <Operations start="Schedule" />
    </StrictMode>,
  );
  expect(document.activeElement).toBe(navigation);
});

it("moves focus into mobile navigation and back to the toggle", async () => {
  const user = userEvent.setup();
  render(<Operations start="Plane overview" />);
  const toggle = button("Toggle navigation");
  toggle.focus();
  await user.keyboard("{Enter}");
  expect(document.activeElement).toBe(button("Close navigation"));
  await user.tab();
  expect(document.activeElement).toBe(
    screen.getByRole("link", { name: "Fleet overview" }),
  );
  await user.tab({ shift: true });
  await user.keyboard("{Enter}");
  expect(document.activeElement).toBe(toggle);
});

it("focuses the plane heading when entering claim editing", async () => {
  const user = userEvent.setup();
  render(<Operations start="Plane overview" />);
  await user.click(button("Claim"));
  await user.click(button("Edit"));
  expect(document.activeElement).toBe(heading("plane-production"));
});

it("focuses the plane heading when closing an unchanged draft", async () => {
  const user = userEvent.setup();
  render(<Operations start="Edit plane" />);
  await user.click(button("Reset edits"));
  expect(document.activeElement).toBe(heading("plane-production"));
});

it("returns focus to Suspend when confirmation is canceled", async () => {
  const user = userEvent.setup();
  render(<Operations start="Plane overview" />);
  await user.click(button("Suspend"));
  await user.click(button("Cancel"));
  expect(document.activeElement).toBe(button("Suspend"));
});

it("focuses the served clusters tab when opening the full list", async () => {
  const user = userEvent.setup();
  render(<Operations start="Plane overview" />);
  await user.click(button("View all"));
  expect(document.activeElement).toBe(button("Clusters served"));
});

it("focuses the cluster heading after comparing a stale draft", async () => {
  const user = userEvent.setup();
  render(<Operations start="Claim conflict" />);
  await user.click(button("Compare draft with latest claim"));
  expect(document.activeElement).toBe(heading("orders"));
});

it("focuses the heading on plane review and on return to editing", async () => {
  const user = userEvent.setup();
  render(<Operations start="Release change" />);
  button("Review changes").focus();
  await user.keyboard("{Enter}");
  expect(document.activeElement).toBe(heading("Review changes"));
  await user.click(button("Back to editing"));
  expect(document.activeElement).toBe(heading("plane-production"));
});

it("focuses the discard prompt and the plane when editing resumes", async () => {
  const user = userEvent.setup();
  render(<Operations start="Release change" />);
  button("Reset edits").focus();
  await user.keyboard("{Enter}");
  expect(document.activeElement).toBe(heading("Discard unsaved changes?"));
  await user.click(button("Keep editing"));
  expect(document.activeElement).toBe(heading("plane-production"));
});

it("focuses the updated heading when starting a manual backup", async () => {
  const user = userEvent.setup();
  render(<Operations start="Backups" />);
  await user.click(button("Back up now"));
  expect(document.activeElement).toBe(heading("Back up orders"));
});

it("focuses the heading when plane deletion starts", async () => {
  const user = userEvent.setup();
  render(<Operations start="Delete plane" />);
  await user.type(screen.getByLabelText(/to confirm/), "plane-production");
  await user.click(button("Delete the management plane"));
  expect(document.activeElement).toBe(heading("Delete plane-production"));
});

it("focuses the cluster heading after requesting resume", async () => {
  const user = userEvent.setup();
  render(<Operations start="Suspended cluster" />);
  await user.click(button("Resume cluster"));
  expect(document.activeElement).toBe(heading("orders"));
});

it("focuses the plane heading after confirming suspension", async () => {
  const user = userEvent.setup();
  render(<Operations start="Plane overview" />);
  await user.click(button("Suspend"));
  expect(document.activeElement).toBe(button("Suspend"));
  await user.click(button("Suspend the management plane"));
  expect(document.activeElement).toBe(heading("plane-production"));
});

it("focuses the plane heading after requesting resume", async () => {
  const user = userEvent.setup();
  render(<Operations start="Suspended plane" />);
  await user.click(button("Resume"));
  expect(document.activeElement).toBe(heading("plane-production"));
});

it("keeps the cluster name across steps and refuses an unavailable grant", async () => {
  const user = userEvent.setup();
  render(<Operations start="New cluster" />);
  const name = screen.getByRole("textbox", { name: "Name" });
  await user.clear(name);
  await user.type(name, "orders-west");
  await user.click(button("Next"));
  await user.selectOptions(
    screen.getByLabelText("Backup storage"),
    "Restricted bucket",
  );
  expect(button("Next").disabled).toBe(true);
  expect(screen.getByRole("alert").textContent).toMatch(/grant/i);
  await user.click(button("Back"));
  expect(screen.getByDisplayValue("orders-west")).toBeDefined();
});

it("keeps edits on a stale claim and prevents a silent overwrite", async () => {
  const user = userEvent.setup();
  render(<Operations start="Claim conflict" />);
  const count = screen.getByRole("spinbutton", {
    name: "Completed backups to keep",
  });
  await user.clear(count);
  await user.type(count, "12");
  await user.click(button("Review changes"));
  expect(button("Save").disabled).toBe(true);
  expect(screen.getByRole("alert").textContent).toMatch(/changed/i);
  await user.click(button("Back to editing"));
  expect(screen.getByDisplayValue("12")).toBeDefined();
});

it("keeps typed confirmation but drops field takeover in Git mode", async () => {
  const user = userEvent.setup();
  render(<Operations start="Edit plane" />);
  await user.selectOptions(
    screen.getByLabelText("Where users sign in"),
    "OIDC from the platform config",
  );
  await user.click(button("Review changes"));
  await user.click(screen.getByLabelText("Use Git"));
  expect(screen.queryByRole("checkbox", { name: /Take over/ })).toBeNull();
  expect(button("Push to Git").disabled).toBe(true);
  await user.type(screen.getByLabelText(/to confirm/), "plane-production");
  expect(button("Push to Git").disabled).toBe(false);
  await user.click(screen.getByLabelText("Use Git"));
  expect(button("Save").disabled).toBe(true);
});

it("keeps PostgreSQL in both schedule claims after returning from restore", async () => {
  const user = userEvent.setup();
  render(<Operations start="Restore dump" />);
  await user.click(button("Back to backups"));
  await user.click(button("Change schedule"));
  await user.type(screen.getByRole("spinbutton"), "2");
  for (const mode of ["Saved", "Proposed"]) {
    await user.click(button(mode));
    const yaml = screen.getByLabelText("Claim YAML").textContent;
    expect(yaml).toContain("existing-database");
    expect(yaml).not.toContain("existing-search");
  }
});

it("limits completed backup retention to a positive 32-bit integer", async () => {
  const user = userEvent.setup();
  render(<Operations start="Schedule" />);
  const count = screen.getByRole("spinbutton");
  for (const value of ["0", "2147483648", "1.5"]) {
    await user.clear(count);
    await user.type(count, value);
    expect(button("Review changes").disabled).toBe(true);
  }
  await user.clear(count);
  await user.type(count, "1");
  expect(button("Review changes").disabled).toBe(false);
});

it("uses the plane Keycloak realm for the issuer and discovery endpoints", () => {
  render(<Operations start="Contract" />);
  const issuer = "https://plane.example.com/auth/realms/camunda-platform";
  expect(screen.getByText(issuer)).toBeDefined();
  expect(
    screen.getByText("platform / plane-production-optimize-client"),
  ).toBeDefined();
  expect(
    screen.getByText(issuer + "/protocol/openid-connect/token"),
  ).toBeDefined();
});

it("blocks a request to create an existing namespace", async () => {
  const user = userEvent.setup();
  render(<Operations start="New cluster" />);
  await user.selectOptions(
    screen.getByLabelText("Namespace"),
    "Create a namespace",
  );
  const name = screen.getByLabelText("Name");
  await user.clear(name);
  await user.type(name, "team-orders");
  expect(button("Next").disabled).toBe(true);
  expect(screen.getByRole("alert").textContent).toMatch(
    /namespace team-orders already exists/i,
  );
});

it("checks plane contract names across environments", async () => {
  const user = userEvent.setup();
  render(<Operations start="New plane" />);
  await user.selectOptions(screen.getByLabelText("Environment"), "Staging");
  const name = screen.getByLabelText("Name");
  await user.clear(name);
  await user.type(name, "plane-production");
  expect(button("Next").disabled).toBe(true);
  expect(screen.getByRole("alert").textContent).toMatch(
    /contract plane-production/i,
  );
});

it("requires a fresh acknowledgement when the external rollback time changes", async () => {
  const user = userEvent.setup();
  render(<Operations start="External recovery" />);
  await user.click(
    screen.getByRole("checkbox", { name: /rolled the database/ }),
  );
  await user.type(screen.getByLabelText(/to confirm/), "orders");
  expect(button("Restore").disabled).toBe(false);
  await user.clear(screen.getByLabelText("Time (UTC)"));
  expect(button("Restore").disabled).toBe(true);
  expect(
    screen.getByRole<HTMLInputElement>("checkbox", {
      name: /rolled the database/,
    }).checked,
  ).toBe(false);
});

it("does not offer writes on a plane without a claim", async () => {
  const user = userEvent.setup();
  render(<Operations start="Unmanaged plane" />);
  await user.click(button("Claim"));
  expect(screen.getByText(/no claim/i)).toBeDefined();
  for (const name of ["Edit", "Delete", "Suspend"])
    expect(screen.queryByRole("button", { name })).toBeNull();
  expect(screen.queryByRole("link", { name: "Delete" })).toBeNull();
});

it("requires field takeover and the plane name for a sign-in change", async () => {
  const user = userEvent.setup();
  render(<Operations start="Edit plane" />);
  await user.selectOptions(
    screen.getByLabelText("Where users sign in"),
    "OIDC from the platform config",
  );
  await user.click(button("Review changes"));
  expect(button("Save").disabled).toBe(true);
  await user.type(screen.getByLabelText(/to confirm/), "plane-production");
  expect(button("Save").disabled).toBe(true);
  await user.click(screen.getByRole("checkbox", { name: /Take over/ }));
  expect(button("Save").disabled).toBe(false);
  expect(screen.getByText(/deletes the Keycloak/)).toBeDefined();
  expect(
    screen.getByText(/Optimize of each served cluster restarts/),
  ).toBeDefined();
});

it("reviews an external Keycloak Secret reference in the selected environment", async () => {
  const user = userEvent.setup();
  render(<Operations start="New plane" />);
  await user.selectOptions(screen.getByLabelText("Environment"), "Staging");
  await user.selectOptions(
    screen.getByLabelText("Where users sign in"),
    "External Keycloak",
  );
  for (let i = 0; i < 4; i++) await user.click(button("Next"));
  const claim = screen.getByLabelText("Proposed claim").textContent;
  expect(claim).toContain("namespace: platform-staging");
  expect(claim).toMatch(/adminCredentialsSecretRef:\s+name: keycloak-admin/);
});

it("keeps the first policy commit visible after stopping a Git deletion", async () => {
  const user = userEvent.setup();
  render(<Operations start="Delete cluster" />);
  await user.selectOptions(
    screen.getByRole("combobox"),
    "Delete the resources",
  );
  await user.click(screen.getByLabelText("Use Git"));
  await user.type(screen.getByLabelText(/to confirm/), "orders");
  await user.click(button("Push the delete to Git"));
  await user.click(button("Stop waiting"));
  expect(document.activeElement).toBe(heading("Delete orders"));
  expect(screen.getByRole("status").textContent).toMatch(
    /policy commit stays/i,
  );
  expect(screen.queryByLabelText(/to confirm/)).toBeNull();
});

it("links a pending restore to its backup and prevents its deletion", async () => {
  const user = userEvent.setup();
  render(<Operations start="Restore backup" />);
  await user.type(screen.getByLabelText(/to confirm/), "orders");
  await user.click(button("Restore"));
  expect(screen.getByRole("status").textContent).toMatch(
    /Pending.*orders-nightly/,
  );
  expect(button("Delete backup").disabled).toBe(true);
  expect(button("Restore").disabled).toBe(true);
});

it("queues a restore behind a backup without losing the pending backup", async () => {
  const user = userEvent.setup();
  render(<Operations start="Backups" />);
  await user.click(button("Back up now"));
  const name = screen.getByLabelText<HTMLInputElement>("Name").value;
  await user.click(button("Start backup"));
  await user.click(button("Restore"));
  expect(screen.getByText(/new restore waits/i)).toBeDefined();
  await user.type(screen.getByLabelText(/to confirm/), "orders");
  await user.click(button("Restore"));
  const pending = screen.getByRole("status").textContent;
  expect(pending).toContain(name);
  expect(pending).toContain("orders-nightly");
  expect(button("Delete backup").disabled).toBe(true);
});

it("leaves a downgrade for the rollout page even in Git mode", async () => {
  const user = userEvent.setup();
  render(<Operations start="Release change" />);
  await user.selectOptions(
    screen.getByLabelText("Management release"),
    "previous",
  );
  await user.click(button("Review changes"));
  expect(screen.getByRole("alert").textContent).toMatch(/rollout page/i);
  expect(screen.getByRole("alert").textContent).toMatch(/only an admin/i);
  expect(button("Save").disabled).toBe(true);
  await user.click(screen.getByLabelText("Use Git"));
  expect(button("Push to Git").disabled).toBe(true);
});

it("shows no retention promise or confirmation when the claim is unreadable", () => {
  render(<Operations start="Blocked delete" />);
  expect(screen.getByRole("alert").textContent).toMatch(
    /cannot read the claim/i,
  );
  expect(screen.queryAllByText("Kept")).toHaveLength(0);
  expect(screen.queryByLabelText(/to confirm/)).toBeNull();
  expect(screen.getByRole("link", { name: "Cancel" })).toBeDefined();
});

it("keeps a schedule draft when the user cancels leaving the editor", async () => {
  const user = userEvent.setup();
  render(<Operations start="Backups" />);
  await user.click(button("Change schedule"));
  const count = screen.getByRole("spinbutton");
  await user.clear(count);
  await user.type(count, "12");
  await user.click(button("Back to backups"));
  await user.click(button("Keep editing"));
  expect(screen.getByDisplayValue("12")).toBeDefined();
});

it("keeps a saved schedule on returning to backup history and editing again", async () => {
  const user = userEvent.setup();
  render(<Operations start="Backups" />);
  await user.click(button("Change schedule"));
  const count = screen.getByRole("spinbutton");
  await user.clear(count);
  await user.type(count, "12");
  await user.click(button("Review changes"));
  await user.click(button("Save"));
  await user.click(button("Back to backups"));
  expect(screen.getByText(/12 completed/)).toBeDefined();
  await user.click(button("Change schedule"));
  expect(screen.getByDisplayValue("12")).toBeDefined();
  expect(button("Review changes").disabled).toBe(true);
});

it("allows a deleted backup name to be used again", async () => {
  const user = userEvent.setup();
  render(<Operations start="Backups" />);
  await user.click(button("Delete backup"));
  await user.click(button("Delete backup"));
  await user.click(button("Back up now"));
  const name = screen.getByLabelText("Name");
  await user.clear(name);
  await user.type(name, "orders-nightly");
  expect(button("Start backup").disabled).toBe(false);
});

it("rejects a short administrator email but omits an optional empty email", async () => {
  const user = userEvent.setup();
  render(<Operations start="New plane" />);
  await user.click(button("Next"));
  await user.click(button("Next"));
  const field = screen.getByLabelText("Email");
  await user.clear(field);
  await user.type(field, "@");
  expect(button("Next").disabled).toBe(true);
  await user.clear(field);
  expect(button("Next").disabled).toBe(false);
  await user.click(button("Next"));
  await user.click(button("Next"));
  expect(screen.getByLabelText("Proposed claim").textContent).not.toContain(
    "email:",
  );
});
