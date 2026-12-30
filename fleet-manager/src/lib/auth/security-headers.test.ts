import { afterEach, describe, expect, it, vi } from "vitest";
import { securityHeaders } from "./security-headers";

const directives = (policy: string) =>
  Object.fromEntries(
    policy.split("; ").map((d) => {
      const [name, ...values] = d.split(" ");
      return [name, values];
    }),
  );

afterEach(() => vi.unstubAllEnvs());

describe("securityHeaders", () => {
  it("lets only a script with the nonce run", () => {
    const policy = directives(
      securityHeaders("bm9uY2U=", true)["Content-Security-Policy"],
    );
    expect(policy["script-src"]).toContain("'nonce-bm9uY2U='");
    expect(policy["script-src"]).not.toContain("'unsafe-inline'");
    expect(policy["script-src"]).not.toContain("'unsafe-eval'");
    expect(policy["default-src"]).toEqual(["'self'"]);
    expect(policy["object-src"]).toEqual(["'none'"]);
    expect(policy["base-uri"]).toEqual(["'none'"]);
  });

  it("refuses frames, a guess of the content type, and an address for other sites", () => {
    const headers = securityHeaders("n", false);
    expect(
      directives(headers["Content-Security-Policy"])["frame-ancestors"],
    ).toEqual(["'none'"]);
    expect(headers["X-Content-Type-Options"]).toBe("nosniff");
    expect(headers["Referrer-Policy"]).toBe("same-origin");
  });

  it("asks for HTTPS only with login, because a port-forward has no TLS", () => {
    expect(securityHeaders("n", true)["Strict-Transport-Security"]).toMatch(
      /^max-age=\d{8}$/,
    );
    expect(
      securityHeaders("n", false)["Strict-Transport-Security"],
    ).toBeUndefined();
  });

  it("lets React use eval only in development", () => {
    vi.stubEnv("NODE_ENV", "development");
    expect(securityHeaders("n", false)["Content-Security-Policy"]).toContain(
      "'unsafe-eval'",
    );
  });
});
