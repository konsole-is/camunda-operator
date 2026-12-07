import { docShot } from "./docs-shot";
import { expect, test } from "./fixture";
import { checkPage } from "./themes";

test.use({ scenarioName: "claim-ready" });

test("the fleet page shows the cluster of a claim in its environment tab as ready", async ({
  page,
}) => {
  await page.goto("/fleet");
  await page.getByRole("tab", { name: /Production/ }).click();
  const row = page.getByRole("row", { name: /orders/ });
  await expect(row.getByRole("link", { name: "orders" })).toHaveAttribute(
    "href",
    "/fleet/clusters/team-orders/orders",
  );
  await expect(row.getByText("Ready", { exact: true })).toBeVisible();
  await expect(row.getByText("Not managed")).toHaveCount(0);
  await row.getByRole("button", { name: /components:/ }).click();
  await expect(
    page
      .getByRole("dialog", { name: "Components of orders" })
      .getByText("Secondary storage", { exact: false }),
  ).toBeVisible();
  // A click outside closes the list and leaves no focus ring in the shot.
  await page.getByRole("heading", { level: 1, name: "Fleet" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await checkPage(page, "fleet-claim-ready");
  await docShot(page, "fleet-view-environment-tab", { ready: row });
});
