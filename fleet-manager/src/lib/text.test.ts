import { describe, expect, it } from "vitest";
import { breakParts, listOf, messageOf, oneLine } from "./text";

describe("listOf", () => {
  it.each([
    [[], ""],
    [["a"], "a"],
    [["a", "b"], "a and b"],
    [["a", "b", "c"], "a, b, and c"],
  ])("joins %j as %j", (items, text) => {
    expect(listOf(items)).toBe(text);
  });
});

describe("messageOf", () => {
  it("gives the message of an Error and any other value as text", () => {
    expect(messageOf(new Error("refused"))).toBe("refused");
    expect(messageOf("timeout")).toBe("timeout");
    expect(messageOf(503)).toBe("503");
  });
});

describe("oneLine", () => {
  it.each([
    ["  Ada\t Lovelace \n", "Ada Lovelace"],
    ["a\u2028b\u2029c\u0085d\r\ne", "a b c d e"],
    ["a\u001b[2Kb\0c", "a [2Kb c"],
    ["a\u202eb\u2066c", "a b c"],
    ["a\ud800b", "a b"],
    ["\n\u2028", ""],
    ["", ""],
  ])("makes one line of plain text of %j", (value, line) => {
    expect(oneLine(value)).toBe(line);
  });

  it.each([undefined, null, 503, ["ada"], { name: "ada" }])(
    "is empty for %j, which is no text",
    (value) => {
      expect(oneLine(value)).toBe("");
    },
  );

  it("cuts a text over 500 characters, and shows the cut", () => {
    expect(oneLine("x".repeat(500))).toBe("x".repeat(500));
    expect(oneLine("x".repeat(501))).toBe(`${"x".repeat(499)}…`);
    expect(oneLine("\u{1d49c}".repeat(501))).toBe(
      `${"\u{1d49c}".repeat(499)}…`,
    );
  });
});

describe("breakParts", () => {
  it.each([
    ["DatabaseServerConfig", ["Database", "Server", "Config"]],
    [
      "https://login.example.com/realms/camunda",
      ["https:/", "/", "login.", "example.", "com/", "realms/", "camunda"],
    ],
    ["orders-storage, Ready", ["orders-storage, Ready"]],
    ["3/3", ["3/", "3"]],
    ["IAMRole", ["IAMRole"]],
    ["", [""]],
  ])("splits %j where a line can break", (text, parts) => {
    expect(breakParts(text)).toEqual(parts);
  });

  it("keeps every character", () => {
    const text = "s3://acme-backups/eu.west.1 DatabaseServerConfig";
    expect(breakParts(text).join("")).toBe(text);
  });
});
