import { execFileSync } from "node:child_process";
import { expect, type Page, test } from "@playwright/test";
import { JOURNEYS_DIR, shot } from "../../shot";
import { releaseOf, reviewOtherRelease } from "../release";

const [namespace, name] = (process.env.FLEET_JOURNEYS_CLUSTER ?? "").split("/");

/** signIn opens path, and signs in at Keycloak as the person called username. */
async function signIn(page: Page, username: string, path: string) {
  await page.goto(path);
  await expect(page).toHaveURL(
    /^https:\/\/keycloak\.fleet-harness\.svc:8443\/realms\/fleet\//,
  );
  await page.getByLabel("Username or email").fill(username);
  await page
    .getByRole("textbox", { name: "Password" })
    .fill(`${username}-harness-password`);
  await page.getByRole("button", { name: "Sign In" }).click();
}

/** writes returns the log lines of the fleet manager about a write. */
function writes(): Record<string, unknown>[] {
  const log = execFileSync(
    "kubectl",
    [
      "logs",
      "-n",
      "camunda-operator-system",
      "deployment/camunda-operator-fleet-manager",
    ],
    { encoding: "utf8" },
  );
  return log
    .split("\n")
    .filter((line) => line.startsWith("{"))
    .map((line) => JSON.parse(line) as Record<string, unknown>)
    .filter((line) => line.event === "write");
}

test.beforeAll(() => {
  expect(
    namespace && name,
    "FLEET_JOURNEYS_CLUSTER is <namespace>/<name>",
  ).toBeTruthy();
});

test("an admin signs in through Keycloak and gets Setup, the clusters, and a log", async ({
  page,
  baseURL,
}) => {
  await signIn(page, "ada", "/setup/settings");
  await expect(page).toHaveURL(`${baseURL}/setup/settings`);
  await expect(
    page.getByRole("button", { name: "account of Ada Admin" }),
  ).toBeVisible();
  await expect(page.getByRole("link", { name: baseURL })).toBeVisible();
  await shot(page, "admin-settings", { dir: JOURNEYS_DIR });

  await page
    .getByRole("navigation", { name: "Main" })
    .getByRole("link", { name: "Fleet" })
    .click();
  await expect(page.getByRole("link", { name, exact: true })).toBeVisible();

  // A log is a live stream, which an Ingress controller can hold back.
  await page.goto(
    `/fleet/clusters/${namespace}/${name}?tab=overview&component=section%3Abackup-storage`,
  );
  await page.getByRole("tab", { name: "Logs" }).click();
  await expect(
    page.getByRole("log").getByText("PluginRequest").first(),
  ).toBeVisible({ timeout: 60_000 });
});

test("a cluster manager signs in through Keycloak and changes a cluster, but gets no Setup", async ({
  page,
  baseURL,
}) => {
  test.setTimeout(240_000);
  await signIn(page, "carl", "/fleet");
  await expect(page).toHaveURL(`${baseURL}/fleet`);
  const nav = page.getByRole("navigation", { name: "Main" });
  await expect(nav.getByRole("link", { name: "Fleet" })).toBeVisible();
  await expect(nav.getByRole("link", { name: "Setup" })).toHaveCount(0);
  await shot(page, "cluster-manager-fleet", { dir: JOURNEYS_DIR });

  await page.goto("/setup/settings");
  await expect(
    page.getByRole("heading", { name: "Setup is for admins" }),
  ).toBeVisible();

  const { target, save } = await reviewOtherRelease(page, namespace, name);
  const before = writes().length;
  await save.click();
  await expect(
    page.getByRole("status").filter({ hasText: `The claim ${name} is saved.` }),
  ).toBeVisible();
  await expect
    .poll(() => releaseOf("camundacluster", namespace, name), {
      timeout: 120_000,
    })
    .toBe(target);
  expect(writes().slice(before)).toContainEqual(
    expect.objectContaining({
      person: expect.objectContaining({
        name: "Carl Manager",
        email: "carl@example.com",
      }),
      objects: [
        { key: `CamundaClusterClaim/${namespace}/${name}`, action: "apply" },
      ],
      result: "ok",
    }),
  );
});
