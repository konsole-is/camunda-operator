import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { claimAfter } from "@/lib/session";
import { ComponentSettings, reviewErrors } from "./component-settings";
import { clusters } from "./fixtures";
import { configOf, sessionFor, stepsOf, writeClaim } from "./settings-data";

afterEach(cleanup);

const config = {
  ...configOf(clusters[0]),
  attachments: {
    optimize: {
      managementAuthConfigRef: "keycloak",
      externalUrl: "https://optimize.example.com",
    },
  },
};
const cluster = { ...clusters[0], config };

it("identifies saved Optimize settings as claim overrides that can be reset", () => {
  render(
    <ComponentSettings
      cluster={cluster}
      draft={config}
      current={config}
      component="optimize"
      changes={[]}
      write={vi.fn()}
      invalid={vi.fn()}
      back={{ label: "Claim", go: vi.fn() }}
      claim={vi.fn()}
      topology={vi.fn()}
    />,
  );
  expect(screen.getByText(/^2 of \d+ set in the claim$/)).toBeTruthy();
  const url = within(screen.getByRole("group", { name: "externalUrl" }));
  expect(url.getByText("Changed in the claim")).toBeTruthy();
  expect(url.getByRole("button", { name: /Reset/ })).toBeTruthy();
});

it("requires the Optimize authentication reference while the attachment remains", () => {
  expect(reviewErrors(cluster, config)).toEqual([]);
  const changed = writeClaim(
    sessionFor(cluster),
    stepsOf("spec.attachments.optimize.managementAuthConfigRef"),
  );
  const draft = claimAfter(changed).spec;
  expect(draft.attachments?.optimize?.externalUrl).toBe(
    "https://optimize.example.com",
  );
  expect(reviewErrors(cluster, draft)).toContainEqual(
    expect.stringMatching(/Optimize/),
  );
});
