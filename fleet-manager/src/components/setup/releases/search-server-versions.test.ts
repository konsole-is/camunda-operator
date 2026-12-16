import { describe, expect, it } from "vitest";
import { SEARCH_FLOORS } from "@/generated/versionfloors";
import { specOf } from "./draft";
import {
  allowsFloor,
  floorOf,
  lowestFloor,
  searchServerVersion,
  withSearchServerVersion,
} from "./search-server-versions";

describe("searchServerVersion and withSearchServerVersion", () => {
  it("searchServerVersion reads the entry of an engine", () => {
    expect(
      searchServerVersion(
        {
          version: "8.9.0",
          searchServer: {
            versions: [{ engine: "elasticsearch", version: "9.2.4" }],
          },
        },
        "elasticsearch",
      ),
    ).toBe("9.2.4");
    expect(
      searchServerVersion({ version: "8.9.0" }, "elasticsearch"),
    ).toBeUndefined();
  });

  it("withSearchServerVersion adds, changes, and empties the entry of an engine", () => {
    const base = { version: "8.9.0", connectors: { version: "8.9.7" } };
    const added = withSearchServerVersion(base, "elasticsearch", "9.2.4");
    expect(added).toEqual({
      ...base,
      searchServer: {
        versions: [{ engine: "elasticsearch", version: "9.2.4" }],
      },
    });
    const changed = withSearchServerVersion(added, "elasticsearch", "9.2.8");
    expect(changed.searchServer).toEqual({
      versions: [{ engine: "elasticsearch", version: "9.2.8" }],
    });
    const emptied = withSearchServerVersion(changed, "elasticsearch", "");
    expect(searchServerVersion(emptied, "elasticsearch")).toBe("");
    expect(specOf({ name: "r", spec: emptied })).toEqual(base);
    expect(added.searchServer?.versions?.[0].version).toBe("9.2.4");
    expect(base).toEqual({
      version: "8.9.0",
      connectors: { version: "8.9.7" },
    });
  });
});

describe("floors", () => {
  it("floorOf gives the floor of the Camunda minor", () => {
    expect(floorOf("elasticsearch", "8.10.2")).toEqual({
      minor: "8.10",
      floor: SEARCH_FLOORS.elasticsearch["8.10"],
    });
    expect(floorOf("elasticsearch", "8.10.2")?.floor.text).toBe(
      "Elasticsearch 8.19 or later, or 9.4 or later",
    );
    expect(floorOf("elasticsearch", "8.9.0")?.floor.text).toBe(
      "Elasticsearch 8.19 or later, or 9.2 or later",
    );
  });

  it("floorOf gives no floor for a minor that the operator does not support, or for no x.y.z version", () => {
    for (const version of ["8.11.0", "8.10", "", "v8.10.0"])
      expect(floorOf("elasticsearch", version), version).toBeUndefined();
  });

  it("allowsFloor follows the rule of the operator", () => {
    const floor = SEARCH_FLOORS.elasticsearch["8.10"];
    for (const [version, want] of [
      ["8.19.0", true],
      ["8.20.1", true],
      ["8.18.9", false],
      ["9.3.9", false],
      ["9.4.0", true],
      ["10.0.0", true],
      ["7.17.0", false],
      ["9.4", false],
      ["", false],
      ["9.04.0", false],
      ["09.4.0", false],
      ["9.4.00", false],
      ["9.10.0", true],
    ] as const)
      expect(allowsFloor(floor, version), version).toBe(want);
  });

  it("lowestFloor gives the lowest floor of every supported minor", () => {
    expect(lowestFloor("elasticsearch")?.text).toBe(
      "Elasticsearch 8.19 or later, or 9.2 or later",
    );
  });
});
