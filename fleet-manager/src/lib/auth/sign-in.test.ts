import { describe, expect, it } from "vitest";
import { decodeAttempt, encodeAttempt, withReturn } from "./sign-in";

const attempt = {
  state: "state-1",
  nonce: "nonce-1",
  verifier: "verifier-1",
  returnTo: "/fleet?q=ä;b=c",
};

describe("the cookie of a sign-in", () => {
  it("holds the attempt in characters that a cookie can hold", () => {
    const value = encodeAttempt(attempt);
    expect(value).toMatch(/^[\w-]+$/);
    expect(decodeAttempt(value)).toEqual(attempt);
  });

  it.each([
    ["no cookie", undefined],
    ["an empty value", ""],
    ["no JSON", "forged"],
    ["another type", Buffer.from("null").toString("base64url")],
    [
      "an attempt without a state",
      Buffer.from(JSON.stringify({ ...attempt, state: "" })).toString(
        "base64url",
      ),
    ],
  ])("gives no attempt for %s", (_, value) => {
    expect(decodeAttempt(value)).toBeUndefined();
  });
});

it("withReturn keeps the query of the path in one parameter", () => {
  const url = new URL(
    withReturn("/auth/sign-in", "/fleet?a=1&account=other"),
    "https://fleet.example.com",
  );
  expect([...url.searchParams]).toEqual([
    ["return", "/fleet?a=1&account=other"],
  ]);
});
