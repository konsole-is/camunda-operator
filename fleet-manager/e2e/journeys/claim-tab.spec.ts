import { expect, test } from "@playwright/test";
import { blockingViolations } from "../axe";
import { JOURNEYS_DIR, shot } from "../shot";
import { releaseOf, reviewOtherRelease } from "./release";

const [namespace, name] = (process.env.FLEET_JOURNEYS_CLUSTER ?? "").split("/");

// The harness runs no Camunda, so the journey checks the spec that the claim
// controller writes, not a version that the cluster reports.
test("a release change in the Claim tab reaches the CamundaCluster", async ({
  page,
}) => {
  expect(
    namespace && name,
    "FLEET_JOURNEYS_CLUSTER is <namespace>/<name>",
  ).toBeTruthy();
  const { target, save } = await reviewOtherRelease(page, namespace, name);
  expect(
    await blockingViolations(page),
    "serious or critical axe violations in the claim review",
  ).toEqual([]);
  await shot(page, "claim-review", { dir: JOURNEYS_DIR });
  await save.click();
  await expect(
    page.getByRole("status").filter({ hasText: `The claim ${name} is saved.` }),
  ).toBeVisible();
  await expect
    .poll(() => releaseOf("camundacluster", namespace, name), {
      timeout: 120_000,
    })
    .toBe(target);
  await shot(page, "claim-saved", { dir: JOURNEYS_DIR });
});
