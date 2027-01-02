import type { CamundaManagementClusterClaim } from "../../src/generated/crds/camundamanagementclusterclaim";
import { kubeRequest } from "../../test/scenarios/kube";
import { PAGES_DIR, shot } from "../shot";
import { docShot } from "./docs-shot";
import { expect, test } from "./fixture";
import { checkPage, inBothThemes } from "./themes";

test.use({ scenarioName: "plane-create" });

const URL_BASE = "https://management.example.com";

test("creates a plane with no access from outside and existing database configs", async ({
  page,
  scenario,
}) => {
  const next = page.getByRole("button", { name: "Next" });
  await page.goto("/fleet/planes/new");

  // Basics
  await page.getByRole("radio", { name: /Platform/ }).check();
  await page.getByLabel("Name", { exact: true }).fill("plane-a");
  await page
    .getByRole("combobox", { name: "Namespace" })
    .selectOption("platform");
  await page
    .getByRole("radio", { name: /Keycloak, run by this plane/ })
    .check();
  await docShot(page, "plane-create-basics", {
    ready: page.getByRole("radio", { name: /Keycloak, run by this plane/ }),
  });
  await next.click();

  // Environments served
  await expect(page.getByRole("checkbox", { name: /Platform/ })).toBeChecked();
  await next.click();

  // Components and management release
  await expect(page.getByLabel("Management release")).toHaveValue("plane-8-9");
  await page.getByLabel("Username").fill("admin");
  await page.getByLabel("Email").fill("admin@example.com");
  await page.getByRole("checkbox", { name: "Run Console" }).click();
  await next.click();

  // Storage and access
  const databases = page.getByRole("group", { name: /Databases/ });
  await expect(
    databases.getByRole("radio", { name: /Existing databases/ }),
  ).toBeChecked();
  await databases
    .getByRole("combobox", { name: "Keycloak" })
    .selectOption("keycloak-db");
  await databases
    .getByRole("combobox", { name: "Management Identity" })
    .selectOption("identity-db");
  await page.getByLabel("Keycloak URL").fill(`${URL_BASE}/auth`);
  await page.getByLabel("Management Identity URL").fill(`${URL_BASE}/identity`);
  await page.getByLabel("Console URL").fill(`${URL_BASE}/console`);
  await next.click();

  // Review
  const create = page.getByRole("button", { name: "Create" });
  await expect(
    page.getByRole("heading", { level: 2, name: "Review" }),
  ).toBeFocused();
  await expect(create).toBeEnabled();
  await checkPage(page, "plane-create-review");
  await docShot(page, "plane-create-review", { ready: create });

  // Back sits beside Create, right after it in the tab order.
  const back = page
    .getByRole("region", { name: "Review" })
    .getByRole("button", { name: "Back" });
  const createBox = await create.boundingBox();
  const backBox = await back.boundingBox();
  expect(backBox?.y).toBe(createBox?.y);
  expect(backBox!.x).toBeGreaterThan(createBox!.x);
  await create.focus();
  await page.keyboard.press("Tab");
  await expect(back).toBeFocused();
  await create.click();

  // Progress: no controller runs, so each row stays pending.
  await expect(
    page.getByRole("heading", {
      name: "Creating the management plane plane-a",
    }),
  ).toBeVisible();
  for (const row of [
    "Environment and policy",
    "Databases",
    "Management cluster",
  ]) {
    await expect(page.getByText(row, { exact: true })).toBeVisible();
  }
  await expect(page.getByText("Access", { exact: true })).toHaveCount(0);
  await inBothThemes(page, (theme) =>
    shot(page, "plane-create-progress", { dir: PAGES_DIR, theme }),
  );

  const claim = await kubeRequest<CamundaManagementClusterClaim>(
    scenario.admin,
    "GET",
    "/apis/fleet.camunda.io/v1alpha1/namespaces/platform/camundamanagementclusterclaims/plane-a",
  );
  const { spec } = claim;
  expect(spec.environments).toEqual(["platform"]);
  expect(spec.clusterSelector).toEqual({});
  expect(spec).not.toHaveProperty("platformConfigRef");
  expect(spec.management.identityProvider).toEqual({
    keycloak: { externalUrl: `${URL_BASE}/auth` },
  });
  expect(spec.management.identity).toEqual({
    externalUrl: `${URL_BASE}/identity`,
    admin: { username: "admin", email: "admin@example.com" },
  });
  expect(spec.management.console).toEqual({
    externalUrl: `${URL_BASE}/console`,
  });
  expect(spec.management).not.toHaveProperty("webModeler");
  expect(spec.releaseRef).toBe("plane-8-9");
  expect(spec).not.toHaveProperty("versions");
  expect(spec.plugins).toEqual([
    {
      section: "management-database",
      registration: "existing-database-configs",
      parameters: { keycloak: "keycloak-db", identity: "identity-db" },
    },
  ]);
  expect(spec).not.toHaveProperty("managementAuthConfigName");
});

test("creates a Hub plane on 8.10 using the shared Web Modeler database", async ({
  page,
  scenario,
}) => {
  const next = page.getByRole("button", { name: "Next" });
  await page.goto("/fleet/planes/new");
  await page.getByRole("radio", { name: /Platform/ }).check();
  await page.getByLabel("Name", { exact: true }).fill("plane-hub");
  await page
    .getByRole("combobox", { name: "Namespace" })
    .selectOption("platform");
  await page
    .getByRole("radio", { name: /Keycloak, run by this plane/ })
    .check();
  await next.click();
  await expect(page.getByRole("checkbox", { name: /Platform/ })).toBeChecked();
  await next.click();
  await page.getByLabel("Management release").selectOption("plane-8-10");
  await page.getByLabel("Username").fill("admin");
  await page.getByLabel("Email").fill("admin@example.com");
  await page.getByRole("checkbox", { name: "Run Hub" }).click();
  await page.getByLabel("SMTP host").fill("smtp.example.com");
  await page.getByLabel("From address").fill("hub@example.com");
  await next.click();
  const databases = page.getByRole("group", { name: /Databases/ });
  for (const [name, value] of [
    ["Keycloak", "keycloak-db"],
    ["Management Identity", "identity-db"],
    ["Hub", "modeler-db"],
  ]) {
    await databases.getByRole("combobox", { name }).selectOption(value);
  }
  await page.getByLabel("Keycloak URL").fill(`${URL_BASE}/auth`);
  await page.getByLabel("Management Identity URL").fill(`${URL_BASE}/identity`);
  await page.getByLabel("Hub URL").fill(`${URL_BASE}/hub`);
  await page.getByLabel("Hub websockets URL").fill(`${URL_BASE}/hub-ws`);
  await next.click();
  await page.getByRole("button", { name: "Create" }).click();
  await expect(
    page.getByRole("heading", {
      name: "Creating the management plane plane-hub",
    }),
  ).toBeVisible();
  const { spec } = await kubeRequest<CamundaManagementClusterClaim>(
    scenario.admin,
    "GET",
    "/apis/fleet.camunda.io/v1alpha1/namespaces/platform/camundamanagementclusterclaims/plane-hub",
  );
  expect(spec.releaseRef).toBe("plane-8-10");
  expect(spec.management.hub).toMatchObject({
    externalUrl: `${URL_BASE}/hub`,
    websocketsExternalUrl: `${URL_BASE}/hub-ws`,
    mail: { smtpHost: "smtp.example.com", fromAddress: "hub@example.com" },
  });
  expect(spec.management).not.toHaveProperty("webModeler");
  expect(spec.plugins).toMatchObject([
    {
      registration: "existing-database-configs",
      parameters: { webModeler: "modeler-db" },
    },
  ]);
});

test("can clear the only backup bucket after it disappears while creating a plane", async ({
  page,
  scenario,
}) => {
  const core = "/apis/core.camunda.io/v1";
  const buckets = `${core}/namespaces/platform/objectstorageconfigs`;
  await kubeRequest(
    scenario.admin,
    "PATCH",
    `${core}/camundamanagementreleases/plane-8-9`,
    { spec: { databaseServer: { version: "17" } } },
    "application/merge-patch+json",
  );
  await kubeRequest(
    scenario.admin,
    "PATCH",
    "/apis/fleet.camunda.io/v1alpha1/environments/platform",
    {
      spec: {
        databaseServerClasses: ["cloudnative-pg"],
        sections: {
          "management-database": {
            allowed: [
              "existing-database-configs",
              "management-database-server",
            ],
          },
        },
        parameters: {
          "management-database-server": {
            class: { value: "cloudnative-pg" },
            objectStorageRef: { claimEditable: true },
            retentionDays: { claimEditable: true },
          },
        },
      },
    },
    "application/merge-patch+json",
  );
  await kubeRequest(scenario.admin, "POST", buckets, {
    apiVersion: "core.camunda.io/v1",
    kind: "ObjectStorageConfig",
    metadata: { name: "archive", namespace: "platform" },
    spec: {
      type: "S3",
      s3: {
        bucketName: "plane-archive",
        region: "eu-west-1",
        auth: {
          type: "workloadIdentity",
          workloadIdentity: {
            roleArn: "arn:aws:iam::123456789012:role/backups",
          },
        },
      },
    },
  });

  const next = page.getByRole("button", { name: "Next" });
  await page.goto("/fleet/planes/new");
  await page.getByRole("radio", { name: /Platform/ }).check();
  await page.getByLabel("Name", { exact: true }).fill("plane-db");
  await page
    .getByRole("combobox", { name: "Namespace" })
    .selectOption("platform");
  await page
    .getByRole("radio", { name: /Keycloak, run by this plane/ })
    .check();
  await next.click();
  await next.click();
  await page.getByLabel("Username").fill("admin");
  await next.click();
  await page.getByRole("radio", { name: /New PostgreSQL server/ }).check();
  await page.getByLabel("Keycloak URL").fill(`${URL_BASE}/auth`);
  await page.getByLabel("Management Identity URL").fill(`${URL_BASE}/identity`);
  const bucket = page.getByRole("combobox", { name: "Backup storage" });
  const days = page.getByLabel("Retention", { exact: true });
  await bucket.selectOption("archive");
  await expect(next).toBeDisabled();
  await days.fill("7");
  await expect(next).toBeEnabled();

  await kubeRequest(scenario.admin, "DELETE", `${buckets}/archive`);
  await expect(next).toBeDisabled();
  await expect(bucket.locator("option:checked")).toHaveText(
    "archive (unavailable)",
  );
  await bucket.selectOption({ label: "Clear selection" });
  await expect(bucket).toHaveValue("");
  await expect(days).toHaveValue("7");
  await expect(next).toBeDisabled();
  await days.clear();
  await next.click();
  await page.getByRole("button", { name: "Create" }).click();
  await expect(
    page.getByRole("heading", {
      name: "Creating the management plane plane-db",
    }),
  ).toBeVisible();
  const { spec } = await kubeRequest<CamundaManagementClusterClaim>(
    scenario.admin,
    "GET",
    "/apis/fleet.camunda.io/v1alpha1/namespaces/platform/camundamanagementclusterclaims/plane-db",
  );
  expect(spec.plugins).toEqual([
    {
      section: "management-database",
      registration: "management-database-server",
    },
  ]);
});
