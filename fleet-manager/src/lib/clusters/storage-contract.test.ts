import { describe, expect, it } from "vitest";
import {
  parseStorageOutput,
  storageContractOf,
  storageOutputNames,
  storageTypeOf,
} from "./storage-contract";

describe("storageContractOf", () => {
  it("names the SearchConfig of a cluster on a search engine", () => {
    expect(storageContractOf({ storage: { search: "a" } })).toEqual({
      key: "search",
      kind: "SearchConfig",
      type: "elasticsearch",
      name: "a",
    });
  });

  it("names the DatabaseConfig of a cluster on a database", () => {
    expect(storageContractOf({ storage: { database: "b" } })).toEqual({
      key: "database",
      kind: "DatabaseConfig",
      type: "rdbms",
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

describe("parseStorageOutput", () => {
  it("reads a search engine", () => {
    expect(parseStorageOutput('{"search":"orders-es"}')).toEqual({
      contract: {
        key: "search",
        kind: "SearchConfig",
        type: "elasticsearch",
        name: "orders-es",
      },
    });
  });

  it("reads a database", () => {
    expect(parseStorageOutput('{"database":"orders-db"}')).toEqual({
      contract: {
        key: "database",
        kind: "DatabaseConfig",
        type: "rdbms",
        name: "orders-db",
      },
    });
  });

  it("ignores a key that names no contract next to one that does", () => {
    expect(parseStorageOutput('{"search":"orders-es","note":1}')).toEqual({
      contract: {
        key: "search",
        kind: "SearchConfig",
        type: "elasticsearch",
        name: "orders-es",
      },
    });
  });

  it.each([
    ["orders-es", "NotJSON", "the value is not JSON"],
    ['"orders-es"', "NotAnObject", "the value is not a JSON object"],
    ["null", "NotAnObject", "the value is not a JSON object"],
    ['["orders-es"]', "NotAnObject", "the value is not a JSON object"],
    [
      '{"other":"x"}',
      "NoContract",
      "the value names neither search nor database",
    ],
    [
      '{"search":"a","database":"b"}',
      "TwoContracts",
      "the value names both search and database",
    ],
    ['{"search":7}', "NotAName", "the search value is not a name"],
    [
      '{"search":"orders-es","database":{}}',
      "NotAName",
      "the database value is not a name",
    ],
    [
      '{"search":""}',
      "NoContract",
      "the value names neither search nor database",
    ],
    [
      '{"search":null}',
      "NoContract",
      "the value names neither search nor database",
    ],
    [
      '{"search":"a","DATABASE":"b"}',
      "TwoContracts",
      "the value names both search and database",
    ],
    [
      '{"Search":"orders-es","search":""}',
      "NoContract",
      "the value names neither search nor database",
    ],
  ])("refuses %s with %s", (text, failure, message) => {
    expect(parseStorageOutput(text)).toEqual({ failure, message });
  });

  // The claim controller sorts the keys, decodes them with encoding/json,
  // and makes a cluster on orders-es from each of these.
  it.each([
    '{"search":"orders-es","database":""}',
    '{"search":"orders-es","database":null}',
    '{"Search":"orders-es"}',
    '{"\u017fearch":"orders-es"}',
    '{"search":"orders-es","SEARCH":"other"}',
    '{"SEARCH":"other","search":"orders-es"}',
    '{"search":"orders-es","SEARCH":null}',
  ])("reads %s as the SearchConfig orders-es", (text) => {
    expect(parseStorageOutput(text)).toEqual({
      contract: {
        key: "search",
        kind: "SearchConfig",
        type: "elasticsearch",
        name: "orders-es",
      },
    });
  });
});

describe("storageOutputNames", () => {
  it("names each contract under a key that matches search or database", () => {
    expect(
      storageOutputNames(
        '{"search":"a","SEARCH":"b","Database":"c","note":"d","search2":"e"}',
      ),
    ).toEqual([
      { kind: "SearchConfig", name: "a" },
      { kind: "SearchConfig", name: "b" },
      { kind: "DatabaseConfig", name: "c" },
    ]);
  });

  it("names no contract for an empty or a non-string value", () => {
    expect(
      storageOutputNames('{"search":"","database":null,"SEARCH":7}'),
    ).toEqual([]);
  });

  it.each(["orders-es", '"orders-es"', "null", '["orders-es"]'])(
    "names no contract for %s, which is not a JSON object",
    (text) => {
      expect(storageOutputNames(text)).toEqual([]);
    },
  );
});
