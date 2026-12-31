import { execFileSync } from "node:child_process";
import { expect, type Locator, type Page } from "@playwright/test";

/** releaseOf returns the release of the claim or of the CamundaCluster called name. */
export function releaseOf(
  kind: "camundaclusterclaim" | "camundacluster",
  namespace: string,
  name: string,
): string {
  return execFileSync(
    "kubectl",
    ["get", kind, name, "-n", namespace, "-o", "jsonpath={.spec.releaseRef}"],
    { encoding: "utf8" },
  );
}

/**
 * reviewOtherRelease picks the other one of the two releases of the harness
 * for the claim called name, and opens the review of the change. It returns
 * that release, and the button that saves the change.
 */
export async function reviewOtherRelease(
  page: Page,
  namespace: string,
  name: string,
): Promise<{ target: string; save: Locator }> {
  // An earlier run on the same harness can have saved either release.
  const target =
    releaseOf("camundaclusterclaim", namespace, name) === "fleet-harness-8-9-1"
      ? "fleet-harness-8-9-0"
      : "fleet-harness-8-9-1";
  await page.goto(`/fleet/clusters/${namespace}/${name}?tab=claim`);
  await page.getByRole("button", { name: "Edit Release and preset" }).click();
  await page.getByLabel("Release", { exact: true }).selectOption(target);
  await page
    .getByRole("region", { name: "Unsaved changes" })
    .getByRole("button", { name: "Review" })
    .click();
  const save = page.getByRole("dialog").getByRole("button", { name: "Save" });
  await expect(save).toBeEnabled({ timeout: 30_000 });
  return { target, save };
}
