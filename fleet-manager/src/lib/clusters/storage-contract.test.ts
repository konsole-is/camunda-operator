import { describe, expect, it } from "vitest";
import { storageContractOf, storageTypeOf } from "./storage-contract";

describe("storageContractOf", () => {
  it("names the SearchConfig of a cluster on a search engine", () => {
    expect(storageContractOf({ storage: { search: "a" } })).toEqual({
      kind: "SearchConfig",
      name: "a",
    });
  });

  it("names the DatabaseConfig of a cluster on a database", () => {
    expect(storageContractOf({ storage: { database: "b" } })).toEqual({
      kind: "DatabaseConfig",
      name: "b",
    });
  });

  it("names no contract for a spec without storage or with an empty one", () => {
    expect(storageContractOf({})).toBeUndefined();
    expect(storageContractOf({ storage: {} })).toBeUndefined();
    expect(storageContractOf({ storage: { search: "" } })).toBeUndefined();
  });
});

describe("storageTypeOf", () => {
  it("gives elasticsearch for a search engine and rdbms for a database", () => {
    expect(storageTypeOf({ storage: { search: "a" } })).toBe("elasticsearch");
    expect(storageTypeOf({ storage: { database: "b" } })).toBe("rdbms");
    expect(storageTypeOf({})).toBeUndefined();
  });
});
