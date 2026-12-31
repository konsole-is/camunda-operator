import { NextRequest } from "next/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { StubProvider } from "../../../../e2e/app/stub-provider";
import {
  LOGIN_ENV,
  signInAt,
  stubProvider,
} from "../../../../test/fakes/login";
import { ada, carl } from "../../../../test/fakes/people";
import { SESSION_COOKIE, sessionOf, startSession } from "@/lib/auth/sessions";
import { ACCOUNT_COOKIE, SIGN_IN_COOKIE } from "@/lib/auth/sign-in";

let provider: StubProvider;
let startSignIn: typeof import("../sign-in/route").GET;
let callback: typeof import("./route").GET;

beforeEach(async () => {
  vi.spyOn(console, "log").mockImplementation(() => {});
  for (const [name, value] of Object.entries(LOGIN_ENV))
    vi.stubEnv(name, value);
  provider = stubProvider();
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) =>
    provider.handle(new Request(url, init)),
  );
  vi.resetModules();
  startSignIn = (await import("../sign-in/route")).GET;
  callback = (await import("./route")).GET;
});
afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const lines = () =>
  vi.mocked(console.log).mock.calls.map(([line]) => JSON.parse(line as string));

/** Browser keeps the cookies of the app. The server sees its listen address in the URL of a request. */
class Browser {
  cookies = new Map<string, string>();
  setCookies: string[] = [];

  async get(route: typeof callback, pathAndQuery: string) {
    const cookie = [...this.cookies].map((c) => c.join("=")).join("; ");
    const answer = await route(
      new NextRequest(`http://0.0.0.0:3000${pathAndQuery}`, {
        headers: { cookie, host: "evil.example" },
      }),
    );
    this.setCookies = answer.headers.getSetCookie();
    for (const line of this.setCookies) {
      const [, name, value] = /^([^=]+)=([^;]*)/.exec(line)!;
      if (/Max-Age=0/.test(line)) this.cookies.delete(name);
      else this.cookies.set(name, value);
    }
    return answer.headers.get("Location")!;
  }

  /** start opens sign-in, and returns the address of the provider. */
  start = (path = "/fleet/planes") =>
    this.get(startSignIn, `/auth/sign-in?return=${encodeURIComponent(path)}`);

  /** finish signs in at the provider, and returns where the app sends the browser. */
  async finish(url: string, account: string) {
    const back = await signInAt(provider, url, account);
    return this.get(callback, back.pathname + back.search);
  }

  person = () => sessionOf(this.cookies.get(SESSION_COOKIE))?.person;
}

describe("GET /auth/callback", () => {
  it.each([
    ["ada", ada],
    ["carl", carl],
  ])(
    "starts the session of %s and goes back to the page",
    async (name, person) => {
      const browser = new Browser();
      expect(await browser.finish(await browser.start(), name)).toBe(
        "https://fleet.example.com/fleet/planes",
      );
      expect(browser.person()).toEqual(person);
      expect(browser.cookies.has(SIGN_IN_COOKIE)).toBe(false);
      expect(lines()).toMatchObject([{ event: "signed-in", person }]);
    },
  );

  it("keeps the session id from scripts and other sites, until the browser closes", async () => {
    const browser = new Browser();
    await browser.finish(await browser.start(), "ada");
    const cookie = browser.setCookies.find((c) =>
      c.startsWith(SESSION_COOKIE),
    )!;
    expect(cookie.split("; ").slice(1).sort()).toEqual([
      "HttpOnly",
      "Path=/",
      "SameSite=lax",
      "Secure",
    ]);
  });

  it("gives each sign-in a new session and ends the old one", async () => {
    const browser = new Browser();
    const { id, session } = startSession(ada);
    browser.cookies.set(SESSION_COOKIE, id);
    await browser.finish(await browser.start(), "ada");
    expect(browser.cookies.get(SESSION_COOKIE)).not.toBe(id);
    expect(session.ended.aborted).toBe(true);
    expect(browser.person()).toEqual(ada);
  });

  it("starts no session under an id that the browser brings", async () => {
    const browser = new Browser();
    browser.cookies.set(SESSION_COOKIE, "chosen-by-someone-else");
    await browser.finish(await browser.start(), "ada");
    expect(sessionOf("chosen-by-someone-else")).toBeUndefined();
    expect(browser.person()).toEqual(ada);
  });

  it("refuses an account without a role, names it, and logs its groups", async () => {
    const browser = new Browser();
    const { id, session } = startSession(ada);
    browser.cookies.set(SESSION_COOKIE, id);
    expect(
      await browser.finish(await browser.start("/fleet/planes"), "nina"),
    ).toBe("https://fleet.example.com/auth/no-access?return=%2Ffleet%2Fplanes");
    expect([...browser.cookies]).toEqual([
      [ACCOUNT_COOKIE, encodeURIComponent("nina@example.com")],
    ]);
    expect(
      browser.setCookies.find((c) => c.startsWith(ACCOUNT_COOKIE)),
    ).toMatch(/Max-Age=300;.*Secure; HttpOnly/);
    expect(session.ended.aborted).toBe(true);
    expect(lines()).toMatchObject([
      {
        event: "sign-in-refused",
        person: { id: "nina-id" },
        groups: ["staff"],
      },
    ]);
  });

  it("names an account with a long name in a cookie that a browser keeps", async () => {
    provider.idToken = { name: "\u{1d49c}".repeat(500), email: "" };
    const browser = new Browser();
    await browser.finish(await browser.start(), "nina");
    const cookie = `${ACCOUNT_COOKIE}=${browser.cookies.get(ACCOUNT_COOKIE)}`;
    expect(decodeURIComponent(cookie)).toMatch(/=\u{1d49c}{100,}$/u);
    // A browser drops a cookie over 4096 bytes.
    expect(cookie.length).toBeLessThanOrEqual(4096);
  });

  it("lets only the last of two tabs finish, and the other try again", async () => {
    const browser = new Browser();
    const older = await browser.start("/fleet/planes");
    const newer = await browser.start("/setup");

    expect(await browser.finish(older, "ada")).toBe(
      "https://fleet.example.com/auth/failed",
    );
    expect(browser.person()).toBeUndefined();
    expect(await browser.finish(newer, "ada")).toBe(
      "https://fleet.example.com/setup",
    );
    expect(browser.person()).toEqual(ada);
  });

  it("lets the older tab fail after the newer one signed in, and keeps the session", async () => {
    const browser = new Browser();
    const older = await browser.start();
    await browser.finish(await browser.start(), "ada");
    expect(await browser.finish(older, "ada")).toBe(
      "https://fleet.example.com/auth/failed",
    );
    expect(browser.person()).toEqual(ada);
  });

  it("refuses an answer that another browser started", async () => {
    const attacker = new Browser();
    const url = await attacker.start();
    const victim = new Browser();
    expect(await victim.finish(url, "ada")).toBe(
      "https://fleet.example.com/auth/failed",
    );
    expect(victim.person()).toBeUndefined();
  });

  it("goes to the failed page with the way back when a check fails", async () => {
    provider.idToken = { nonce: "other" };
    const browser = new Browser();
    expect(await browser.finish(await browser.start(), "ada")).toBe(
      "https://fleet.example.com/auth/failed?return=%2Ffleet%2Fplanes",
    );
    expect([...browser.cookies]).toEqual([]);
    expect(lines()).toMatchObject([{ event: "sign-in-failed" }]);
  });

  it("says that the provider does not answer when it stops during the sign-in", async () => {
    const browser = new Browser();
    const url = await browser.start();
    const back = await signInAt(provider, url, "ada");
    vi.stubGlobal("fetch", async () => {
      throw new TypeError("fetch failed");
    });
    expect(await browser.get(callback, back.pathname + back.search)).toBe(
      "https://fleet.example.com/auth/unreachable?return=%2Ffleet%2Fplanes",
    );
  });

  it("does not go to another host, also when the cookie says so", async () => {
    const browser = new Browser();
    const url = await browser.start();
    const attempt = JSON.parse(
      Buffer.from(browser.cookies.get(SIGN_IN_COOKIE)!, "base64url").toString(),
    );
    browser.cookies.set(
      SIGN_IN_COOKIE,
      Buffer.from(
        JSON.stringify({ ...attempt, returnTo: "//evil.example" }),
      ).toString("base64url"),
    );
    expect(await browser.finish(url, "ada")).toBe(
      "https://fleet.example.com/fleet",
    );
  });

  it("names a person by what the provider sends", async () => {
    provider.idToken = {
      name: { first: "Ada" },
      email: undefined,
      preferred_username: "ada",
    };
    const browser = new Browser();
    await browser.finish(await browser.start(), "ada");
    expect(browser.person()).toEqual({ ...ada, name: "ada", email: "" });
  });

  it("makes one line of plain text of the name and the email, and keeps the id", async () => {
    provider.idToken = {
      sub: "ada\u2028id",
      name: " Ada\u2028\u2029\u0085\u001b\r\nAdmin\u202e\ud800 ",
      email: `ada\u2066@example.com${"x".repeat(1000)}`,
    };
    const browser = new Browser();
    await browser.finish(await browser.start(), "ada");
    const { id, name, email } = browser.person()!;
    expect(id).toBe("ada\u2028id");
    expect(name).toBe("Ada Admin");
    expect(email).toMatch(/^ada @example\.comx+…$/);
    expect(email).toHaveLength(500);
    expect(lines()[0].person).toMatchObject({ name, email });
  });
});
