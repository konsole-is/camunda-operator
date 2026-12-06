// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { StatusRows } from "./status-rows";

afterEach(cleanup);

describe("StatusRows", () => {
  it("lists each row in the order given, with its name, status, and detail", () => {
    render(
      <StatusRows
        label="Environments"
        rows={[
          { key: "b", name: "Staging", status: "Allowed" },
          {
            key: "a",
            name: "Production",
            status: "Default",
            detail: "Used by 3 clusters",
          },
        ]}
      />,
    );
    const list = screen.getByRole("list", { name: "Environments" });
    expect(
      within(list)
        .getAllByRole("listitem")
        .map((item) => item.textContent),
    ).toEqual(["StagingAllowed", "ProductionDefaultUsed by 3 clusters"]);
  });

  it("lists no rows for an empty list", () => {
    render(<StatusRows label="Environments" rows={[]} />);
    expect(
      within(screen.getByRole("list", { name: "Environments" })).queryAllByRole(
        "listitem",
      ),
    ).toEqual([]);
  });
});
