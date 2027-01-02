import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { claimAfter } from "@/lib/session";
import { ClusterPage } from "./cluster-preview";
import { ComponentSettings, reviewErrors } from "./component-settings";
import { clusters } from "./fixtures";
import {
  changesOf,
  configOf,
  scheduleLabel,
  sessionFor,
  stepsOf,
  writeClaim,
} from "./settings-data";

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
  expect(screen.queryAllByLabelText("Unsaved")).toHaveLength(0);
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

it("marks edits to a newly attached Optimize as unsaved", () => {
  const orders = clusters[0];
  const session = writeClaim(
    sessionFor(orders),
    stepsOf("spec.attachments.optimize"),
    config.attachments.optimize,
  );
  const draft = claimAfter(session).spec;
  render(
    <ComponentSettings
      cluster={orders}
      draft={draft}
      current={configOf(orders)}
      component="optimize"
      changes={changesOf(session, draft)}
      write={vi.fn()}
      invalid={vi.fn()}
      back={{ label: "Claim", go: vi.fn() }}
      claim={vi.fn()}
      topology={vi.fn()}
    />,
  );
  expect(screen.getAllByText("Unsaved")).toHaveLength(2);
  expect(screen.getByLabelText("Unsaved")).toBeTruthy();
});

it.each(["0 2 99 99 99", "0 2 invalid * *"])(
  "blocks Save preview for an invalid backup schedule of %s",
  (schedule) => {
    const orders = clusters[0];
    const draft = writeClaim(
      sessionFor(orders),
      stepsOf("spec.attachments.backupSchedule.schedule"),
      schedule,
    );
    render(
      <ClusterPage
        cluster={{ ...orders, draft }}
        view="Review changes"
        updateCluster={vi.fn()}
        open={vi.fn()}
        pinned={false}
        onPin={vi.fn()}
      />,
    );
    expect(screen.getByRole("alert").textContent).toMatch(/schedule/);
    expect(screen.getByRole("button", { name: "Save preview" })).toHaveProperty(
      "disabled",
      true,
    );
  },
);

it.each([
  "",
  "0 2 * *",
  "0 2 * * * *",
  "60 12 * * *",
  "0 24 * * *",
  "0 24:00 * * *",
  "0 2,24 * * *",
  "0 3-24 * * *",
  "*/0 3 * * *",
  "0 2 0 * *",
  "0 2 1-32 * *",
  "0 2 * 0 *",
  "0 2 * 1,13 *",
  "0 2 * mon *",
  "0 2 * * 7",
  "0 2 * * fri-mon",
  "0 2 * * mon,,fri",
  "0 2 * */0 *",
  "0 2 31 FEB *",
  "0 2 31 apr,jun ?",
])("rejects an invalid backup schedule of %s", (schedule) => {
  const draft = { ...config, attachments: { backupSchedule: { schedule } } };
  expect(reviewErrors(cluster, draft)).toContainEqual(
    expect.stringMatching(/schedule/),
  );
  expect(scheduleLabel(draft)).not.toMatch(/^Daily at/);
});

it("keeps the last valid daily backup time", () => {
  const draft = {
    ...config,
    attachments: { backupSchedule: { schedule: "59 23 * * *" } },
  };
  expect(reviewErrors(cluster, draft)).toEqual([]);
  expect(scheduleLabel(draft)).toBe("Daily at 23:59 UTC");
});

it.each([
  "*/15 3-6,20 * * *",
  "0 2 1,31 1,12 0-6",
  "0 2 ? Jan-Mar/2 MON-FRI",
  "0 2 29 feb *",
  "0 2 31 Apr-May *",
  "0 2 31 Feb Mon",
])("keeps a valid schedule of %s", (schedule) => {
  const draft = { ...config, attachments: { backupSchedule: { schedule } } };
  expect(reviewErrors(cluster, draft)).toEqual([]);
  expect(scheduleLabel(draft)).toBe(schedule + " UTC");
});

it("only detaches Optimize when the user removes the attachment", () => {
  const saved = {
    ...cluster,
    config: {
      ...config,
      attachments: { optimize: { managementAuthConfigRef: "keycloak" } },
    },
  };
  const session = sessionFor(saved);
  const cleared = writeClaim(
    session,
    stepsOf("spec.attachments.optimize.managementAuthConfigRef"),
  );
  const draft = claimAfter(cleared).spec;
  expect(reviewErrors(saved, draft)).toContainEqual(
    expect.stringMatching(/Optimize/),
  );
  const detached = writeClaim(cleared, stepsOf("spec.attachments.optimize"));
  const removed = claimAfter(detached).spec;
  expect(removed.attachments?.optimize).toBeUndefined();
  expect(reviewErrors(saved, removed)).toEqual([]);
});
