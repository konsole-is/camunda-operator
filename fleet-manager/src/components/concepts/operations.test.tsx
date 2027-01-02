import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it } from "vitest";
import { Operations } from "./operations";

afterEach(cleanup);

const button = (name: string) =>
  screen.getByRole<HTMLButtonElement>("button", { name });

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
