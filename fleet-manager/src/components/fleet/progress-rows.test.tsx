// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { ProgressRows } from "./progress-rows";

afterEach(cleanup);

describe("ProgressRows", () => {
  it("shows the Ready message on top and the state of each check of each row", () => {
    render(
      <ProgressRows
        ready={{
          status: "False",
          reason: "WaitingForOutputs",
          message: "Waiting for Backup storage",
        }}
        rows={[
          {
            id: "backup",
            label: "Backup storage",
            detail: "New S3 bucket",
            checks: [
              {
                label: "Outputs",
                condition: { status: "False", reason: "Provisioning" },
              },
              {
                label: "Ready",
                condition: { status: "False", reason: "Provisioning" },
              },
            ],
          },
          {
            id: "cluster",
            label: "Cluster",
            checks: [{ label: "ClusterReady" }],
          },
        ]}
      />,
    );
    expect(screen.getByText("Waiting for Backup storage")).toBeTruthy();
    expect(
      screen.getByRole("img", { name: "Outputs: Not ready (Provisioning)" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("img", { name: "ClusterReady: No status" }),
    ).toBeTruthy();
  });

  it("puts each check in the column of its label, whatever the checks before it", () => {
    render(
      <ProgressRows
        rows={[
          {
            id: "backup",
            label: "Backup storage",
            checks: [{ label: "Outputs" }, { label: "Ready" }],
          },
          {
            id: "request",
            label: "Cloud identity",
            checks: [{ label: "Ready" }],
          },
          {
            id: "plane",
            label: "Management identity",
            checks: [{ label: "Policy" }, { label: "Ready" }],
          },
        ]}
      />,
    );
    const columns = (name: string) =>
      screen
        .getAllByRole("img", { name })
        .map(
          (dot) => dot.closest<HTMLElement>("[style]")!.style.gridColumnStart,
        );
    expect(columns("Outputs: No status")).toEqual(["2"]);
    expect(columns("Ready: No status")).toEqual(["3", "3", "3"]);
    expect(columns("Policy: No status")).toEqual(["4"]);
  });
});
