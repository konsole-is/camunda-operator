import type { ECKSettings } from "../../src/generated/crds/ecksettings";
import { kubeRequest } from "../../test/scenarios/kube";
import { docShot } from "./docs-shot";
import { expect, test } from "./fixture";
import { checkPage } from "./themes";

test.use({ scenarioName: "search-classes" });

// The tests of this file share one envtest, so they run in this order.

const SETTINGS_PATH = "/apis/providers.camunda.io/v1/ecksettings/default";
const EDITOR_PATH = "/setup/search-class-settings/ECKSettings/default";

test("edits the StorageClass and a keystore Secret of the shipped settings", async ({
  page,
  scenario,
}) => {
  await page.goto("/setup/search-classes/eck");
  await page
    .getByRole("region", { name: "Settings" })
    .getByRole("link", { name: "Edit the settings" })
    .click();
  await expect(page).toHaveURL(new RegExp(`${EDITOR_PATH}$`));
  await expect(
    page.getByRole("heading", { level: 1, name: "default" }),
  ).toBeVisible();
  await expect(
    page
      .getByRole("navigation", { name: "Setup" })
      .getByRole("link", { name: "Search classes" }),
  ).toHaveAttribute("aria-current", "page");
  const classes = page.getByRole("region", { name: "Classes" });
  await expect(
    classes.getByRole("link", { name: "eck", exact: true }),
  ).toBeVisible();
  await expect(classes.getByRole("note")).toContainText(
    "1 server uses them now.",
  );
  await checkPage(page, "eck-settings");
  await docShot(page, "eck-settings-editor", { ready: classes });

  await page
    .getByLabel("StorageClass of the data volumes")
    .selectOption("named");
  await page.getByLabel("Name of the StorageClass").fill("fast");
  const keystore = page.getByRole("group", { name: "Keystore Secrets" });
  await keystore.getByRole("button", { name: "Add a Secret" }).click();
  const secret = keystore.getByRole("group", { name: "Secret 1" });
  await secret.getByLabel("Name of the Secret").fill("s3");
  await secret.getByRole("button", { name: "Add an entry" }).click();
  await secret.getByLabel("Key in the Secret").fill("access-key");
  await secret
    .getByLabel("Keystore entry")
    .fill("s3.client.default.access_key");

  await page
    .getByRole("region", { name: "Unsaved changes" })
    .getByRole("button", { name: "Review" })
    .click();
  const review = page.getByRole("region", { name: "Review the settings" });
  const save = review.getByRole("button", { name: "Save" });
  await expect(save).toBeEnabled();
  await save.click();
  await expect(
    page.getByText("The ECKSettings default is saved."),
  ).toBeVisible();

  const saved = await kubeRequest<ECKSettings>(
    scenario.admin,
    "GET",
    SETTINGS_PATH,
  );
  expect(saved.spec.storageClassName).toBe("fast");
  expect(saved.spec.secureSettings).toEqual([
    {
      secretName: "s3",
      entries: [{ key: "access-key", path: "s3.client.default.access_key" }],
    },
  ]);
});

test("keeps the review closed while a keystore row has no Secret name, and names the field", async ({
  page,
}) => {
  await page.goto(EDITOR_PATH);
  const keystore = page.getByRole("group", { name: "Keystore Secrets" });
  await keystore.getByRole("button", { name: "Add a Secret" }).click();
  await expect(
    keystore
      .getByRole("group", { name: "Secret 2" })
      .getByText("Enter the name of the Secret."),
  ).toBeVisible();
  await expect(
    page
      .getByRole("region", { name: "Unsaved changes" })
      .getByRole("button", { name: "Review" }),
  ).toBeDisabled();
});
