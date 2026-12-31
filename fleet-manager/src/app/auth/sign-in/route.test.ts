import { NextRequest } from "next/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { decodeAttempt, SIGN_IN_COOKIE } from "@/lib/auth/sign-in";
import { LOGIN_ENV, stubProvider } from "../../../../test/fakes/login";

let GET: typeof import("./route").GET;

beforeEach(async () => {
  vi.spyOn(console, "log").mockImplementation(() => {});
  for (const [name, value] of Object.entries(LOGIN_ENV))
    vi.stubEnv(name, value);
  const provider = stubProvider();
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) =>
    provider.handle(new Request(url, init)),
  );
  vi.resetModules();
  ({ GET } = await import("./route"));
});
afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

// The server sees its listen address in the URL of a request.
const signIn = (query = "", headers: Record<string, string> = {}) =>
  GET(new NextRequest(`http://0.0.0.0:3000/auth/sign-in${query}`, { headers }));
const attemptOf = (answer: Response) =>
  decodeAttempt(
    new RegExp(`${SIGN_IN_COOKIE}=([^;]+)`).exec(
      answer.headers.getSetCookie().join("\n"),
    )?.[1],
  );

describe("GET /auth/sign-in", () => {
  it("sends the browser to the provider", async () => {
    const answer = await signIn("?return=%2Ffleet%2Fplanes");
    const location = new URL(answer.headers.get("Location")!);
    expect(answer.status).toBe(303);
    expect(location.origin).toBe("https://login.example.com");
    expect(attemptOf(answer)).toMatchObject({
      state: location.searchParams.get("state"),
      nonce: location.searchParams.get("nonce"),
      returnTo: "/fleet/planes",
    });
  });

  it("keeps the secrets of the sign-in from scripts and other sites", async () => {
    const [cookie] = (await signIn()).headers.getSetCookie();
    expect(cookie.split("; ").slice(1)).toEqual(
      expect.arrayContaining([
        "Path=/",
        "Max-Age=600",
        "Secure",
        "HttpOnly",
        "SameSite=lax",
      ]),
    );
  });

  it("goes to /fleet after a sign-in with a return to another host", async () => {
    const answer = await signIn("?return=%2F%2Fevil.example");
    expect(attemptOf(answer)?.returnTo).toBe("/fleet");
  });

  it("asks the provider for another account", async () => {
    const answer = await signIn("?account=other");
    expect(answer.headers.get("Location")).toContain("prompt=login");
  });

  it.each(["cors", "no-cors"])(
    "starts no sign-in for a request in the background (%s)",
    async (mode) => {
      const answer = await signIn("", { "sec-fetch-mode": mode });
      expect(answer.status).toBe(401);
      expect(answer.headers.getSetCookie()).toEqual([]);
    },
  );

  it("starts a sign-in for a page", async () => {
    const answer = await signIn("", { "sec-fetch-mode": "navigate" });
    expect(answer.status).toBe(303);
  });

  it("says that the provider does not answer, and keeps the way back", async () => {
    vi.stubGlobal("fetch", async () => {
      throw new TypeError("fetch failed", { cause: { code: "ENOTFOUND" } });
    });
    const answer = await signIn("?return=%2Fsetup");
    expect(answer.headers.get("Location")).toBe(
      "https://fleet.example.com/auth/unreachable?return=%2Fsetup",
    );
    expect(answer.headers.getSetCookie()).toEqual([]);
    expect(JSON.parse(vi.mocked(console.log).mock.calls[0][0])).toMatchObject({
      event: "sign-in-failed",
      reason: "fetch failed: ENOTFOUND",
    });
  });

  it("opens Fleet in an app without login", async () => {
    vi.unstubAllEnvs();
    await expect(signIn()).rejects.toMatchObject({
      digest: expect.stringContaining(";/fleet;"),
    });
  });
});
