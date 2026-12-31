import { NextRequest } from "next/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { endSession, startSession } from "@/lib/auth/sessions";
import { LOGIN_ENV } from "../test/fakes/login";
import { carl } from "../test/fakes/people";
import { proxy } from "./proxy";

const ORIGIN = LOGIN_ENV.FLEET_EXTERNAL_URL;

/** send returns the answer of the proxy. The server sees its listen address in the URL of a request. */
function send(
  method: string,
  path: string,
  { session, ...headers }: Record<string, string> = {},
) {
  return proxy(
    new NextRequest(`http://0.0.0.0:3000${path}`, {
      method,
      headers: {
        host: "evil.example",
        ...(session && { cookie: `__Host-fleet-session=${session}` }),
        ...headers,
      },
    }),
  );
}
const passes = (answer: Response) =>
  answer.headers.get("x-middleware-next") === "1";

describe("with login", () => {
  beforeEach(() => {
    for (const [name, value] of Object.entries(LOGIN_ENV))
      vi.stubEnv(name, value);
  });
  afterEach(() => vi.unstubAllEnvs());

  it.each([
    ["GET", "/api/healthz"],
    ["GET", "/auth/sign-in?return=%2Ffleet"],
    ["GET", "/auth/callback?code=x"],
    ["GET", "/_next/static/chunks/main.js"],
    ["HEAD", "/api/healthz"],
  ])("lets %s %s through without a session", (method, path) => {
    expect(passes(send(method, path))).toBe(true);
  });

  it("sends a page without a cookie to sign-in, with the way back", () => {
    const answer = send("GET", "/fleet/planes?q=a&b=c");
    expect(answer.status).toBe(307);
    expect(answer.headers.get("Location")).toBe(
      `${ORIGIN}/auth/sign-in?return=%2Ffleet%2Fplanes%3Fq%3Da%26b%3Dc`,
    );
  });

  it("says that the session ended for a cookie without a session", () => {
    const { id } = startSession(carl);
    endSession(id);
    expect(
      send("GET", "/fleet/planes", { session: id }).headers.get("Location"),
    ).toBe(`${ORIGIN}/auth/session-ended?return=%2Ffleet%2Fplanes`);
  });

  it.each([
    "/api/watch",
    "/api/logs?namespace=a&pod=b",
    "/api/healthz/more",
    "/api",
    "/_next/image?url=x",
  ])("answers 401 for GET %s without a session", (path) => {
    expect(send("GET", path).status).toBe(401);
    expect(send("GET", path, { session: "forged" }).status).toBe(401);
  });

  it.each(["/authors", "/auth", "/fleet/../setup", "/%61uth/x", "/"])(
    "does not take %s for a page of sign-in",
    (path) => {
      expect(passes(send("GET", path))).toBe(false);
    },
  );

  it.each(["GET", "POST"])("lets %s with a session through", (method) => {
    const { id } = startSession(carl);
    expect(
      passes(send(method, "/fleet", { session: id, origin: ORIGIN })),
    ).toBe(true);
  });

  it.each(["POST", "PUT", "PATCH", "DELETE", "OPTIONS"])(
    "refuses %s from another site, also with a session",
    (method) => {
      const { id } = startSession(carl);
      const origins: Record<string, string>[] = [
        {},
        { origin: "https://evil.example" },
        { origin: "null" },
        { origin: "http://fleet.example.com" },
        { origin: "https://fleet.example.com.evil.example" },
        { origin: "http://0.0.0.0:3000" },
      ];
      for (const headers of origins)
        for (const path of ["/fleet", "/auth/sign-out", "/api/healthz"])
          expect(send(method, path, { session: id, ...headers }).status).toBe(
            403,
          );
    },
  );

  it("lets only sign-out write without a session", () => {
    const origin = { origin: ORIGIN };
    expect(passes(send("POST", "/auth/sign-out", origin))).toBe(true);
    for (const path of ["/fleet", "/auth/signed-out", "/api/healthz"])
      expect(send("POST", path, origin).status).toBe(401);
  });

  it("puts the security headers on every answer", () => {
    for (const answer of [
      send("GET", "/api/healthz"),
      send("GET", "/api/watch"),
      send("GET", "/fleet"),
      send("POST", "/fleet"),
    ]) {
      expect(answer.headers.get("Content-Security-Policy")).toContain(
        "frame-ancestors 'none'",
      );
      expect(answer.headers.get("Strict-Transport-Security")).toBeTruthy();
    }
  });
});

describe("without login", () => {
  it("lets every request through", () => {
    for (const path of ["/fleet", "/setup", "/api/watch"])
      expect(passes(send("GET", path))).toBe(true);
    expect(passes(send("POST", "/fleet"))).toBe(true);
  });

  it("gives Next.js the nonce of the answer, new for each request", () => {
    const nonces = [1, 2].map(() => {
      const answer = send("GET", "/fleet", {
        "content-security-policy": "script-src 'nonce-chosen'",
      });
      const policy = answer.headers.get("Content-Security-Policy")!;
      expect(
        answer.headers.get("x-middleware-request-content-security-policy"),
      ).toBe(policy);
      expect(answer.headers.has("Strict-Transport-Security")).toBe(false);
      return /'nonce-([^']+)'/.exec(policy)![1];
    });
    expect(nonces[0]).not.toBe(nonces[1]);
  });
});
