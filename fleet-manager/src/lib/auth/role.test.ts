import { describe, expect, it } from "vitest";
import type { AuthConfig } from "./config";
import { groupsOf, roleOf } from "./role";

const config: AuthConfig = {
  externalUrl: "https://fleet.example.com",
  issuerUrl: "https://login.example.com",
  clientId: "fleet-manager",
  clientSecret: "s3cret-value",
  adminGroup: "platform-admins",
  clusterManagerGroup: "camunda-operators",
  groupsClaim: "groups",
  scopes: "openid profile email",
};

describe("roleOf", () => {
  it.each([
    ["a list with the admin group", ["staff", "platform-admins"], "admin"],
    [
      "a list with the group of cluster managers",
      ["camunda-operators"],
      "cluster-manager",
    ],
    ["both groups", ["camunda-operators", "platform-admins"], "admin"],
    ["one string", "platform-admins", "admin"],
  ])("gives the role of %s", (_, claim, role) => {
    expect(roleOf(claim, config)).toBe(role);
  });

  it.each([
    ["no claim", undefined],
    ["null", null],
    ["an empty list", []],
    ["other groups", ["staff"]],
    ["an object with the group as a key", { "platform-admins": true }],
    ["an object with the group as a value", { group: "platform-admins" }],
    ["a list in a list", [["platform-admins"]]],
    ["a list that also holds a number", [7, "platform-admins"]],
    ["a list that also holds null", ["camunda-operators", null]],
    ["the group in other letters", ["Platform-Admins"]],
    ["a group path", ["/platform-admins"]],
    ["a longer name", ["platform-admins-readonly"]],
    ["the group with a space", ["platform-admins "]],
    ["two groups in one string", "staff platform-admins"],
    ["true", true],
  ])("gives no role for %s", (_, claim) => {
    expect(roleOf(claim, config)).toBeUndefined();
  });

  it("gives nobody the role of cluster manager without a group for it", () => {
    const adminsOnly = { ...config, clusterManagerGroup: undefined };
    for (const claim of [["camunda-operators"], [undefined], undefined, [""]])
      expect(roleOf(claim, adminsOnly)).toBeUndefined();
    expect(roleOf(["platform-admins"], adminsOnly)).toBe("admin");
  });
});

describe("groupsOf", () => {
  it.each([
    [
      ["a", "b"],
      ["a", "b"],
    ],
    ["a", ["a"]],
    [["a", 7, null, ["b"], { c: 1 }], ["a"]],
    [undefined, []],
    [{ a: "a" }, []],
  ])("reads the groups of %j", (claim, groups) => {
    expect(groupsOf(claim)).toEqual(groups);
  });
});
