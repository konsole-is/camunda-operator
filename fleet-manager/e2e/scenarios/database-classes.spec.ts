import { KubeError, kubeRequest } from "../../test/scenarios/kube";
import { docShot } from "./docs-shot";
import { type ScenarioHandle, expect, test } from "./fixture";
import { checkPage } from "./themes";

test.use({ scenarioName: "database-classes" });

// A class of a controller that does not run has no status, so the scenario
// generator cannot settle it. Each test adds it to the scenario.
test.beforeEach(async ({ scenario }) => {
  await addManagedClass(scenario);
});

async function addManagedClass(scenario: ScenarioHandle): Promise<void> {
  try {
    await kubeRequest(
      scenario.admin,
      "POST",
      "/apis/core.camunda.io/v1/databaseserverclasses",
      {
        apiVersion: "core.camunda.io/v1",
        kind: "DatabaseServerClass",
        metadata: { name: "managed-postgres" },
        spec: {
          controller: "example.com/managed-postgres",
          parametersRef: {
            group: "example.com",
            kind: "ManagedPostgresSettings",
            name: "production",
          },
          sizes: [
            {
              name: "medium",
              description: "Two vCPUs and 4 GiB of memory",
              size: { instanceClass: "db.t4g.medium" },
            },
          ],
        },
      },
    );
  } catch (error) {
    if (error instanceof KubeError && error.status === 409) return;
    throw error;
  }
}

test("the list shows each class with its state and its numbers of size offers and servers", async ({
  page,
}) => {
  await page.goto("/setup/database-classes");
  await expect(
    page.getByRole("heading", { level: 1, name: "Database classes" }),
  ).toBeVisible();
  const table = page.getByRole("region", { name: "Database classes" });
  const row = (name: string) =>
    table.getByRole("row").filter({
      has: page.getByRole("link", { name, exact: true }),
    });
  await expect(row("cloudnative-pg")).toContainText("Accepted");
  await expect(row("cloudnative-pg").getByRole("cell").nth(4)).toHaveText("1");
  await expect(row("cloudnative-pg-large")).toContainText("the memory limit");
  await expect(row("cloudnative-pg-large").getByRole("cell").nth(3)).toHaveText(
    "2",
  );
  await expect(row("managed-postgres")).toContainText(
    "No controller accepted the class",
  );
  await expect(
    page
      .getByRole("navigation", { name: "Setup" })
      .getByRole("link", { name: "Database classes" }),
  ).toHaveAttribute("aria-current", "page");
  await expect(page.getByText(/^Not known:/)).toHaveCount(0);
  await checkPage(page, "database-classes");
  await docShot(page, "database-classes-list", {
    ready: row("managed-postgres"),
  });
});

test("the page of the shipped class shows its settings and lists its server", async ({
  page,
}) => {
  await page.goto("/setup/database-classes");
  await page
    .getByRole("region", { name: "Database classes" })
    .getByRole("link", { name: "cloudnative-pg", exact: true })
    .click();
  await expect(page).toHaveURL(/\/setup\/database-classes\/cloudnative-pg$/);
  await expect(
    page.getByRole("heading", { level: 1, name: "cloudnative-pg" }),
  ).toBeVisible();
  await expect(
    page.getByRole("navigation", { name: "Breadcrumb" }),
  ).toContainText("Setup / Database classes / cloudnative-pg");
  const controller = page.getByRole("region", { name: "Controller" });
  await expect(controller.getByText("Accepted: True")).toBeVisible();
  const settings = page.getByRole("region", { name: "Settings" });
  await expect(settings.getByText("CloudNativePGSettings")).toBeVisible();
  await expect(
    settings.getByText("ghcr.io/cloudnative-pg/postgresql"),
  ).toBeVisible();
  await expect(
    settings.getByRole("link", { name: "Edit the settings" }),
  ).toHaveAttribute(
    "href",
    "/setup/database-class-settings/CloudNativePGSettings/default",
  );
  const servers = page.getByRole("region", { name: "Servers", exact: true });
  await expect(servers.getByText("orders-db")).toBeVisible();
  await expect(servers.getByText("team-a")).toBeVisible();
  await expect(
    servers.getByText(/Ready: False · SizeFormMissing/),
  ).toBeVisible();
  await checkPage(page, "database-class");
  await docShot(page, "database-class-page", { ready: servers });
});

test("a refused class shows the reason and the message of its refusal", async ({
  page,
}) => {
  await page.goto("/setup/database-classes/cloudnative-pg-large");
  const controller = page.getByRole("region", { name: "Controller" });
  await expect(
    controller.getByText("Accepted: False · InvalidSizes"),
  ).toBeVisible();
  await expect(controller.getByText(/the memory limit/)).toBeVisible();
  await expect(
    page.getByRole("region", { name: "Size offers" }).getByText("4 / 4"),
  ).toBeVisible();
  await checkPage(page, "database-class-refused");
});

test("a class without a controller says so, and that its settings kind is not installed", async ({
  page,
}) => {
  // The cache of a fresh app can miss the class that beforeEach created,
  // and a page that answered not found does not update. So the test opens
  // the page again until it shows the class.
  await expect(async () => {
    await page.goto("/setup/database-classes/managed-postgres");
    await expect(
      page.getByRole("heading", { level: 1, name: "managed-postgres" }),
    ).toBeVisible({ timeout: 1_000 });
  }).toPass({ timeout: 30_000 });
  await expect(
    page
      .getByRole("region", { name: "Controller" })
      .getByText("No controller accepted the class"),
  ).toBeVisible();
  await expect(
    page
      .getByRole("region", { name: "Settings" })
      .getByText(
        "The kind ManagedPostgresSettings of example.com is not installed.",
      ),
  ).toBeVisible();
  await checkPage(page, "database-class-without-controller");
});
