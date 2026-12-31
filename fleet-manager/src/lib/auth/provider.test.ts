import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { StubProvider } from "../../../e2e/app/stub-provider";
import { StubProvider as Stub } from "../../../e2e/app/stub-provider";
import { LOGIN_ENV, signInAt, stubProvider } from "../../../test/fakes/login";
import { ada } from "../../../test/fakes/people";
import { type AuthConfig, authConfigFrom } from "./config";

const config = authConfigFrom(LOGIN_ENV)!;

let provider: StubProvider;
let network: (request: Request) => Promise<Response>;
let startSignIn: typeof import("./provider").startSignIn;
let finishSignIn: typeof import("./provider").finishSignIn;

beforeEach(async () => {
  provider = stubProvider();
  network = (request) => provider.handle(request);
  vi.stubGlobal("fetch", (url: string, init?: RequestInit) =>
    network(new Request(url, init)),
  );
  // A new copy of the module has read no provider yet.
  vi.resetModules();
  ({ startSignIn, finishSignIn } = await import("./provider"));
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const start = (otherAccount = false, of: AuthConfig = config) =>
  startSignIn(of, { returnTo: "/fleet/planes", otherAccount });

/** signIn runs the whole sign-in of the account, and returns its claims. */
async function signIn(account = "ada", of: AuthConfig = config) {
  const { url, attempt } = await start(false, of);
  const back = await signInAt(provider, url, account);
  return finishSignIn(of, back.search, attempt);
}

describe("startSignIn", () => {
  it("sends the person to the provider with a code challenge, a state, and a nonce", async () => {
    const { url, attempt } = await start();
    expect(url.origin + url.pathname).toBe(
      "https://login.example.com/authorize",
    );
    expect(Object.fromEntries(url.searchParams)).toEqual({
      response_type: "code",
      client_id: "fleet-manager",
      redirect_uri: "https://fleet.example.com/auth/callback",
      scope: "openid profile email",
      state: attempt.state,
      nonce: attempt.nonce,
      code_challenge: expect.stringMatching(/^[\w-]{43}$/),
      code_challenge_method: "S256",
    });
    expect(attempt.returnTo).toBe("/fleet/planes");
    expect(url.href).not.toContain(attempt.verifier);
  });

  it("uses new secrets for each sign-in", async () => {
    const [a, b] = [await start(), await start()];
    for (const key of ["state", "nonce", "verifier"] as const)
      expect(a.attempt[key]).not.toBe(b.attempt[key]);
  });

  it("asks for a new login only for another account", async () => {
    expect((await start(true)).url.searchParams.get("prompt")).toBe("login");
    expect((await start(false)).url.searchParams.has("prompt")).toBe(false);
  });
});

describe("a provider that does not answer", () => {
  it("fails with the reason of the network, and the next sign-in tries again", async () => {
    network = async () => {
      throw new TypeError("fetch failed", { cause: { code: "ECONNREFUSED" } });
    };
    await expect(start()).rejects.toMatchObject({
      unreachable: true,
      message: "fetch failed: ECONNREFUSED",
    });

    network = (request) => provider.handle(request);
    expect((await start()).url.host).toBe("login.example.com");
  });

  it("fails after 10 s", async () => {
    const real = AbortSignal.timeout.bind(AbortSignal);
    const waits = vi
      .spyOn(AbortSignal, "timeout")
      .mockImplementation(() => real(1));
    network = (request) =>
      new Promise((_, reject) => {
        request.signal.addEventListener("abort", () =>
          reject(request.signal.reason),
        );
      });
    await expect(start()).rejects.toMatchObject({ unreachable: true });
    expect(waits).toHaveBeenCalledWith(10_000);
  });

  it("fails for an address that is not the one of the issuer", async () => {
    provider.metadata = { issuer: "https://evil.example" };
    await expect(start()).rejects.toMatchObject({ unreachable: true });
  });

  it("is an outage also when it stops during a sign-in", async () => {
    const { url, attempt } = await start();
    const back = await signInAt(provider, url, "ada");
    network = async () => {
      throw new TypeError("fetch failed");
    };
    await expect(
      finishSignIn(config, back.search, attempt),
    ).rejects.toMatchObject({ unreachable: true });
  });

  it("fails after 10 s in all when each answer of a sign-in is slow", async () => {
    provider.idToken = { groups: undefined };
    const { url, attempt } = await start();
    const back = await signInAt(provider, url, "ada");
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    try {
      network = async (request) => {
        await new Promise((answer) => setTimeout(answer, 6_000));
        return provider.handle(request);
      };
      const ended = vi.fn();
      const result = finishSignIn(config, back.search, attempt);
      result.catch(ended);
      await vi.advanceTimersByTimeAsync(9_999);
      expect(ended).not.toHaveBeenCalled();
      await vi.advanceTimersByTimeAsync(1);
      expect(ended).toHaveBeenCalledWith(
        expect.objectContaining({ unreachable: true }),
      );
    } finally {
      vi.useRealTimers();
    }
  });

  it("fails each new sign-in also after a sign-in that worked", async () => {
    await signIn();
    network = async () => {
      throw new TypeError("fetch failed");
    };
    await expect(start()).rejects.toMatchObject({ unreachable: true });

    network = (request) => provider.handle(request);
    expect((await signIn()).sub).toBe(ada.id);
  });

  it("is asked one time by sign-ins that start together, and not again when they finish", async () => {
    const [{ url, attempt }] = await Promise.all([start(), start()]);
    const back = await signInAt(provider, url, "ada");
    await finishSignIn(config, back.search, attempt);
    expect(
      provider.requests.filter((r) => r.includes("openid-configuration")),
    ).toHaveLength(1);
  });

  it("finishes a sign-in that started before this process", async () => {
    const { url, attempt } = await start();
    const back = await signInAt(provider, url, "ada");
    vi.resetModules();
    const restarted = await import("./provider");
    expect(
      (await restarted.finishSignIn(config, back.search, attempt)).sub,
    ).toBe(ada.id);
  });
});

describe("finishSignIn", () => {
  it("returns the claims of the ID token, and asks for nothing more", async () => {
    expect(await signIn()).toMatchObject({
      sub: ada.id,
      name: ada.name,
      email: ada.email,
      groups: ["platform-admins"],
    });
    expect(provider.requests).not.toContain("GET /userinfo");
  });

  it("reads the groups from UserInfo when the ID token does not hold the claim", async () => {
    provider.idToken = { groups: undefined };
    Object.assign(provider.accounts.ada, {
      userInfo: { groups: ["platform-admins"], name: "Other" },
    });
    expect(await signIn()).toMatchObject({
      sub: ada.id,
      name: ada.name,
      groups: ["platform-admins"],
    });
  });

  it("keeps an empty groups claim of the ID token", async () => {
    provider.idToken = { groups: [] };
    expect((await signIn()).groups).toEqual([]);
    expect(provider.requests).not.toContain("GET /userinfo");
  });

  it("returns no groups when the provider has no UserInfo", async () => {
    provider.idToken = { groups: undefined };
    provider.metadata = { userinfo_endpoint: undefined };
    expect((await signIn()).groups).toBeUndefined();
  });

  it("refuses the UserInfo of another person", async () => {
    provider.idToken = { groups: undefined };
    Object.assign(provider.accounts.ada, {
      userInfo: { sub: "mallory", groups: ["platform-admins"] },
    });
    await expect(signIn()).rejects.toMatchObject({ unreachable: false });
  });

  it.each([["client_secret_basic"], ["client_secret_post"]])(
    "sends the client secret to a provider that takes only %s",
    async (method) => {
      provider.metadata = { token_endpoint_auth_methods_supported: [method] };
      expect((await signIn()).sub).toBe(ada.id);
    },
  );

  it.each([
    ["the nonce of another sign-in", { nonce: "other" }],
    ["another issuer", { iss: "https://evil.example" }],
    ["another client", { aud: "other-app" }],
    ["an end in the past", { exp: 1_000 }],
    ["no person", { sub: undefined }],
    ["an empty person", { sub: "" }],
  ])("refuses an ID token with %s", async (_, claims) => {
    provider.idToken = claims;
    await expect(signIn()).rejects.toMatchObject({
      name: "SignInError",
      unreachable: false,
    });
  });

  it("refuses an ID token that the provider did not sign", async () => {
    provider.signWith = Stub.otherKey();
    await expect(signIn()).rejects.toMatchObject({ unreachable: false });
  });

  it.each(["state", "verifier"] as const)(
    "refuses an answer to a sign-in with another %s",
    async (key) => {
      const { url, attempt } = await start();
      const back = await signInAt(provider, url, "ada");
      await expect(
        finishSignIn(config, back.search, {
          ...attempt,
          [key]: (await start()).attempt[key],
        }),
      ).rejects.toMatchObject({ unreachable: false });
    },
  );

  it("refuses a code that was used", async () => {
    const { url, attempt } = await start();
    const back = await signInAt(provider, url, "ada");
    await finishSignIn(config, back.search, attempt);
    await expect(finishSignIn(config, back.search, attempt)).rejects.toThrow(
      "invalid_grant",
    );
  });

  it("names the error of the provider", async () => {
    const { attempt } = await start();
    await expect(
      finishSignIn(
        config,
        `?error=access_denied&state=${attempt.state}`,
        attempt,
      ),
    ).rejects.toMatchObject({
      unreachable: false,
      message: expect.stringContaining("access_denied"),
    });
  });

  it("puts no secret, code, or token into an error", async () => {
    const { url, attempt } = await start();
    const back = await signInAt(provider, url, "ada");
    provider.idToken = { nonce: "other" };
    const error: Error = await finishSignIn(config, back.search, attempt).then(
      () => expect.unreachable(),
      (e) => e,
    );
    expect(provider.secrets).toHaveLength(3);
    expect(error.cause).toBeUndefined();
    for (const secret of [
      config.clientSecret,
      attempt.verifier,
      ...provider.secrets,
    ])
      expect(String(error)).not.toContain(secret);
  });
});
