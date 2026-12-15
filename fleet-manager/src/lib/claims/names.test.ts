import { describe, expect, it } from "vitest";
import { claimNameErrors, namesIn, searchServerNameErrors } from "./names";

describe("claimNameErrors", () => {
  it.each(["orders", "a", "a-1", "a".repeat(40)])("accepts %s", (name) => {
    expect(claimNameErrors(name, [])).toEqual([]);
  });

  it("asks for a name when it is empty", () => {
    expect(claimNameErrors("", [])).toEqual(["Enter a name"]);
  });

  it.each(["1orders", "Orders", "orders-", "or_ders", "-orders"])(
    "refuses %s by the DNS-1035 rule",
    (name) => {
      expect(claimNameErrors(name, [])).toEqual([
        "Start with a lowercase letter. Use only lowercase letters, digits, and '-'. End with a letter or a digit.",
      ]);
    },
  );

  it("refuses 41 characters", () => {
    expect(claimNameErrors("a".repeat(41), [])).toEqual([
      "Use at most 40 characters.",
    ]);
  });

  it("gives every error of a name that breaks more than one rule", () => {
    const name = `${"a".repeat(41)}-`;
    expect(claimNameErrors(name, [name])).toEqual([
      "Start with a lowercase letter. Use only lowercase letters, digits, and '-'. End with a letter or a digit.",
      "Use at most 40 characters.",
      `The name ${name} is taken in this namespace.`,
    ]);
  });

  it("refuses a name that a claim or a cluster has in the namespace", () => {
    expect(claimNameErrors("orders", ["orders"])).toEqual([
      "The name orders is taken in this namespace.",
    ]);
  });
});

describe("namesIn", () => {
  it("lists the names in one namespace across lists, once each", () => {
    const o = (namespace: string, name: string) => ({
      metadata: { namespace, name },
    });
    expect(
      namesIn(
        "team-a",
        [o("team-a", "orders"), o("team-b", "billing")],
        [o("team-a", "orders"), o("team-a", "search")],
      ),
    ).toEqual(["orders", "search"]);
  });
});

describe("searchServerNameErrors", () => {
  const picked = (registration: string) => [
    { section: "secondary-storage", registration },
  ];

  it("searchServerNameErrors refuses a name over 29 characters with search-server", () => {
    const claim = "a".repeat(30);
    expect(searchServerNameErrors(claim, picked("search-server"))).toEqual([
      `The claim name "${claim}" has 30 characters, and search-server allows at most 29, because the SearchServer "${claim}-search" has a limit of 36 characters.`,
    ]);
  });

  it("searchServerNameErrors accepts 29 characters", () => {
    expect(
      searchServerNameErrors("a".repeat(29), picked("search-server")),
    ).toEqual([]);
  });

  it("searchServerNameErrors ignores other registrations", () => {
    expect(
      searchServerNameErrors("a".repeat(30), picked("database-server")),
    ).toEqual([]);
  });
});
