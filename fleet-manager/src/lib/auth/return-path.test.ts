import { describe, expect, it } from "vitest";
import { returnPath } from "./return-path";

describe("returnPath", () => {
  it.each([
    "/fleet",
    "/",
    "/fleet/clusters/team-a/orders?tab=logs&pod=orders-zeebe-0",
    "/setup/presets/gold#versions",
    "/authors",
    // The page of the tab that a person opens to sign in again.
    "/auth/signed-in",
  ])("keeps the path %s of the app", (path) => {
    expect(returnPath(path)).toBe(path);
  });

  it.each([
    ["nothing", null],
    ["an empty value", ""],
    ["two values", ["/fleet/planes", "/setup"]],
    ["another host", "https://evil.example"],
    ["the app itself as a full address", "https://fleet.example.com/setup"],
    ["a script", "javascript:alert(1)"],
    ["a path without a slash", "evil.example"],
    ["a host without a scheme", "//evil.example"],
    ["a host after a backslash", "/\\evil.example"],
    ["a host after a tab", "/\t/evil.example"],
    ["a host after a line break", "/\n/evil.example"],
    ["a host after a dot", "/.//evil.example"],
    ["a host after a parent", "/fleet/..//evil.example"],
    ["a host after a parent with backslashes", "/fleet\\..\\\\evil.example"],
    ["a host after an encoded parent", "/fleet/%2e%2e//evil.example"],
    ["a host after a space", " //evil.example"],
    ["a new sign-in", "/auth/sign-in"],
    ["the callback", "/auth/callback?code=x"],
    ["a sign-out", "/auth/sign-out"],
    ["the directory of sign-in", "/auth"],
    ["a sign-in after a parent", "/fleet/../auth/sign-in"],
    ["an encoded sign-in", "/%61uth/sign-in"],
    ["a path below the signed-in page", "/auth/signed-in/../sign-in"],
    ["a broken escape", "/fleet/%zz"],
    ["a path that is too long for a cookie", `/fleet?q=${"x".repeat(2000)}`],
    [
      "a path that is too long after its encoding",
      `/fleet?q=${"\u540d".repeat(1900)}`,
    ],
    [
      "a path that is too long for a cookie because of its backslashes",
      `/fleet?q=${"\\".repeat(1900)}`,
    ],
  ])("gives /fleet for %s", (_, value) => {
    expect(returnPath(value)).toBe("/fleet");
  });
});
