import { KubeError, kubeRequest } from "../../test/scenarios/kube";
import { docShot } from "./docs-shot";
import { type ScenarioHandle, expect, test } from "./fixture";
import { checkPage } from "./themes";

test.use({ scenarioName: "search-classes" });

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
      "/apis/core.camunda.io/v1/searchserverclasses",
      {
        apiVersion: "core.camunda.io/v1",
        kind: "SearchServerClass",
        metadata: { name: "managed-search" },
        spec: {
          controller: "example.com/managed-search",
          parametersRef: {
            group: "example.com",
            kind: "ManagedSearchSettings",
            name: "production",
          },
          sizes: [
            {
              name: "medium",
              description: "Two vCPUs and 8 GiB of memory",
              size: { instanceClass: "search.m5.large" },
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

test("the list shows each search class with its state and its numbers of size offers and servers", async ({
  page,
}) => {
  await page.goto("/setup/search-classes");
  await expect(
    page.getByRole("heading", { level: 1, name: "Search classes" }),
  ).toBeVisible();
  const table = page.getByRole("region", { name: "Search classes" });
  const row = (name: string) =>
    table.getByRole("row").filter({
      has: page.getByRole("link", { name, exact: true }),
    });
  await expect(row("eck")).toContainText("Accepted");
  await expect(row("eck").getByRole("cell").nth(4)).toHaveText("1");
  await expect(row("eck-large")).toContainText("the memory limit");
  await expect(row("eck-large").getByRole("cell").nth(3)).toHaveText("2");
  await expect(row("managed-search")).toContainText(
    "No controller accepted the class",
  );
  await expect(
    page
      .getByRole("navigation", { name: "Setup" })
      .getByRole("link", { name: "Search classes" }),
  ).toHaveAttribute("aria-current", "page");
  await expect(page.getByText(/^Not known:/)).toHaveCount(0);
  await checkPage(page, "search-classes");
  await docShot(page, "search-classes-list", {
    ready: row("managed-search"),
  });
});

test("the page of the shipped class shows its settings and lists its server", async ({
  page,
}) => {
  await page.goto("/setup/search-classes");
  await page
    .getByRole("region", { name: "Search classes" })
    .getByRole("link", { name: "eck", exact: true })
    .click();
  await expect(page).toHaveURL(/\/setup\/search-classes\/eck$/);
  await expect(
    page.getByRole("heading", { level: 1, name: "eck" }),
  ).toBeVisible();
  await expect(
    page.getByRole("navigation", { name: "Breadcrumb" }),
  ).toContainText("Setup / Search classes / eck");
  await expect(
    page
      .getByRole("region", { name: "Controller" })
      .getByText("Accepted: True"),
  ).toBeVisible();
  const settings = page.getByRole("region", { name: "Settings" });
  await expect(settings.getByText("ECKSettings")).toBeVisible();
  await expect(
    settings.getByRole("link", { name: "Edit the settings" }),
  ).toHaveAttribute("href", "/setup/search-class-settings/ECKSettings/default");
  const servers = page.getByRole("region", { name: "Servers", exact: true });
  await expect(servers.getByText("orders-search")).toBeVisible();
  await expect(servers.getByText("team-a")).toBeVisible();
  await expect(
    servers.getByText(/Ready: False · SizeFormMissing/),
  ).toBeVisible();
  await checkPage(page, "search-class");
  await docShot(page, "search-class-page", { ready: servers });
});

test("a refused class shows the reason and the message of its refusal", async ({
  page,
}) => {
  await page.goto("/setup/search-classes/eck-large");
  const controller = page.getByRole("region", { name: "Controller" });
  await expect(
    controller.getByText("Accepted: False · InvalidSizes"),
  ).toBeVisible();
  await expect(controller.getByText(/the memory limit/)).toBeVisible();
  await checkPage(page, "search-class-refused");
});

test("a class without a controller says so, and that its settings kind is not installed", async ({
  page,
}) => {
  // The cache of a fresh app can miss the class that beforeEach created,
  // and a page that answered not found does not update. So the test opens
  // the page again until it shows the class.
  await expect(async () => {
    await page.goto("/setup/search-classes/managed-search");
    await expect(
      page.getByRole("heading", { level: 1, name: "managed-search" }),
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
        "The kind ManagedSearchSettings of example.com is not installed.",
      ),
  ).toBeVisible();
  await checkPage(page, "search-class-without-controller");
});
