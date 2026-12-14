import { describe, expect, it } from "vitest";
import { specOf } from "./draft";
import {
  searchServerVersion,
  withSearchServerVersion,
} from "./search-server-versions";

describe("searchServerVersion and withSearchServerVersion", () => {
  it("searchServerVersion reads the entry of an engine", () => {
    expect(
      searchServerVersion(
        {
          version: "8.9.0",
          elasticsearch: { version: "9.1.0" },
          searchServer: {
            versions: [{ engine: "elasticsearch", version: "9.2.4" }],
          },
        },
        "elasticsearch",
      ),
    ).toBe("9.2.4");
    expect(
      searchServerVersion(
        { version: "8.9.0", elasticsearch: { version: "9.1.0" } },
        "elasticsearch",
      ),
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
