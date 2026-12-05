import type { Page } from "@playwright/test";
import type { CloudNativePGSettings } from "../../src/generated/crds/cloudnativepgsettings";
import { kubeRequest } from "../../test/scenarios/kube";
import { docShot } from "./docs-shot";
import { expect, test } from "./fixture";
import { checkPage } from "./themes";

test.use({ scenarioName: "database-classes" });

// The tests of this file share one envtest, so they run in this order.

const SETTINGS_PATH =
  "/apis/providers.camunda.io/v1/cloudnativepgsettings/default";
const EDITOR_PATH =
  "/setup/database-class-settings/CloudNativePGSettings/default";

const parametersOf = (page: Page) =>
  page.getByRole("group", { name: "Parameters", exact: true });

test("edits the schedule and a parameter of the shipped settings, with the take-over of the schedule", async ({
  page,
  scenario,
}) => {
  await page.goto("/setup/database-classes/cloudnative-pg");
  await page
    .getByRole("region", { name: "Settings" })
    .getByRole("link", { name: "Edit the settings" })
    .click();
  await expect(page).toHaveURL(new RegExp(`${EDITOR_PATH}$`));
  await expect(
    page.getByRole("heading", { level: 1, name: "default" }),
  ).toBeVisible();
  await expect(
    page.getByRole("navigation", { name: "Breadcrumb" }),
  ).toContainText("Setup / Database classes / CloudNativePGSettings default");
  await expect(
    page
      .getByRole("navigation", { name: "Setup" })
      .getByRole("link", { name: "Database classes" }),
  ).toHaveAttribute("aria-current", "page");

  const classes = page.getByRole("region", { name: "Classes" });
  await expect(
    classes.getByRole("link", { name: "cloudnative-pg", exact: true }),
  ).toBeVisible();
  await expect(
    classes.getByRole("link", { name: "cloudnative-pg-large" }),
  ).toBeVisible();
  await expect(classes.getByRole("note")).toHaveText(
    "A change of some PostgreSQL parameters restarts the instances of each server of these classes. 1 server uses them now.",
  );

  const parameters = parametersOf(page);
  await parameters.getByRole("button", { name: "Add a parameter" }).click();
  const row = parameters.getByRole("group", { name: "Parameter 1" });
  await row.getByLabel("Name").fill("wal_level");
  await row.getByLabel("Value").fill("minimal");
  await expect(
    row.getByText(
      "Parameter wal_level belongs to the operator or the provider and cannot be set.",
    ),
  ).toBeVisible();
  const bar = page.getByRole("region", { name: "Unsaved changes" });
  await expect(bar.getByRole("button", { name: "Review" })).toBeDisabled();

  await row.getByLabel("Name").fill("work_mem");
  await row.getByLabel("Value").fill("16MB");
  const schedule = page.getByLabel("Base backup schedule");
  await schedule.fill("0 3 * * *");
  await expect(page.getByText(/^The schedule has five fields\./)).toBeVisible();
  await schedule.fill("0 0 3 * * *");
  await checkPage(page, "cloudnativepg-settings");
  await docShot(page, "cloudnativepg-settings-editor", { ready: classes });

  await bar.getByRole("button", { name: "Review" }).click();
  const review = page.getByRole("region", { name: "Review the settings" });
  // The scenario wrote the settings as the operator does, so the schedule
  // is a field of another tool.
  const fields = review.getByRole("group", {
    name: "Fields that another tool set",
  });
  await expect(
    fields
      .getByRole("listitem")
      .filter({ hasText: "spec.archive.baseBackupSchedule" }),
  ).toBeVisible();
  const save = review.getByRole("button", { name: "Save" });
  await expect(save).toBeDisabled();
  await checkPage(page, "cloudnativepg-settings-review");
  await review
    .getByRole("checkbox", { name: "Take over these fields" })
    .click();
  await expect(save).toBeEnabled();
  await save.click();
  await expect(
    page.getByText("The CloudNativePGSettings default is saved."),
  ).toBeVisible();

  const saved = await kubeRequest<CloudNativePGSettings>(
    scenario.admin,
    "GET",
    SETTINGS_PATH,
  );
  expect(saved.spec.parameters).toEqual({ work_mem: "16MB" });
  expect(saved.spec.archive?.baseBackupSchedule).toBe("0 0 3 * * *");

  await page.reload();
  await expect(page.getByLabel("Base backup schedule")).toHaveValue(
    "0 0 3 * * *",
  );
  await expect(
    parameters.getByRole("group", { name: "Parameter 1" }).getByLabel("Name"),
  ).toHaveValue("work_mem");
});

test("a save after another writer changed the settings shows the conflict", async ({
  page,
  scenario,
}) => {
  await page.goto(EDITOR_PATH);
  const parameters = parametersOf(page);
  await expect(
    parameters.getByRole("group", { name: "Parameter 1" }).getByLabel("Name"),
  ).toHaveValue("work_mem");
  await parameters.getByRole("button", { name: "Add a parameter" }).click();
  const row = parameters.getByRole("group", { name: "Parameter 2" });
  await row.getByLabel("Name").fill("max_connections");
  await row.getByLabel("Value").fill("200");
  await page
    .getByRole("region", { name: "Unsaved changes" })
    .getByRole("button", { name: "Review" })
    .click();
  const review = page.getByRole("region", { name: "Review the settings" });
  const save = review.getByRole("button", { name: "Save" });
  await expect(save).toBeEnabled();

  await kubeRequest(
    scenario.admin,
    "PATCH",
    SETTINGS_PATH,
    { spec: { storageClassName: "fast" } },
    "application/merge-patch+json",
  );
  await save.click();

  await expect(
    review.getByText(
      "The CloudNativePGSettings default changed since you opened it.",
    ),
  ).toBeVisible();
  const saved = await kubeRequest<CloudNativePGSettings>(
    scenario.admin,
    "GET",
    SETTINGS_PATH,
  );
  expect(saved.spec.parameters).toEqual({ work_mem: "16MB" });
});

test("a pasted value with a line break shows the error under its row", async ({
  page,
}) => {
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.goto(EDITOR_PATH);
  const parameters = parametersOf(page);
  await parameters.getByRole("button", { name: "Add a parameter" }).click();
  const row = parameters.getByRole("group", { name: "Parameter 2" });
  await row.getByLabel("Name").fill("log_line_prefix");
  await page.evaluate(() =>
    navigator.clipboard.writeText("%m\nlisten_addresses = '*'"),
  );
  await row.getByLabel("Value").focus();
  await page.keyboard.press("ControlOrMeta+V");

  await expect(
    row.getByText(
      "A parameter value must not hold a control character, such as a line break, or a backslash.",
    ),
  ).toBeVisible();
  await expect(
    page
      .getByRole("region", { name: "Unsaved changes" })
      .getByRole("button", { name: "Review" }),
  ).toBeDisabled();
});
