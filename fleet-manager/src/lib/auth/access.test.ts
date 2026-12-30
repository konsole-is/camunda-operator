import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ada, carl } from "../../../test/fakes/people";
import {
  AccessRefused,
  currentAccess,
  requireAction,
  requirePage,
  requireRoute,
} from "./access";
import { isLocal, type Person } from "./person";
import { endSession, SESSION_COOKIE, startSession } from "./sessions";

const cookie = vi.hoisted(() => ({ value: undefined as string | undefined }));
vi.mock("next/headers", () => ({
  cookies: async () => ({
    get: (name: string) =>
      name === "__Host-fleet-session" && cookie.value !== undefined
        ? { name, value: cookie.value }
        : undefined,
  }),
}));

// redirect of Next.js throws, so nothing after it runs.
class Redirected extends Error {}
vi.mock("next/navigation", () => ({
  redirect: (path: string) => {
    throw new Redirected(path);
  },
}));

const lines = () =>
  vi.mocked(console.log).mock.calls.map(([line]) => JSON.parse(line as string));

const signIn = (person: Person) => {
  const { id, session } = startSession(person);
  cookie.value = id;
  return { id, session };
};

beforeEach(() => {
  cookie.value = undefined;
  vi.spyOn(console, "log").mockImplementation(() => {});
  vi.stubEnv("FLEET_EXTERNAL_URL", "https://fleet.example.com");
  vi.stubEnv("FLEET_AUTH_ISSUER_URL", "https://login.example.com");
  vi.stubEnv("FLEET_AUTH_CLIENT_ID", "fleet-manager");
  vi.stubEnv("FLEET_AUTH_CLIENT_SECRET", "s3cret-value");
  vi.stubEnv("FLEET_AUTH_ADMIN_GROUP", "platform-admins");
});
afterEach(() => {
  vi.unstubAllEnvs();
  vi.restoreAllMocks();
});

it("the session cookie is bound to its host", () => {
  expect(SESSION_COOKIE).toBe("__Host-fleet-session");
});

describe("without login", () => {
  beforeEach(() => vi.unstubAllEnvs());

  it("gives every entry point the local admin", async () => {
    const access = await currentAccess();
    expect(access?.person.role).toBe("admin");
    expect(isLocal(access!.person)).toBe(true);
    expect(access?.ended.aborted).toBe(false);
    expect(access?.endsAt).toBeUndefined();
    expect(isLocal(await requirePage("admin"))).toBe(true);
    expect(isLocal(await requireAction("admin"))).toBe(true);
    expect(await requireRoute("admin")).not.toBeInstanceOf(Response);
  });
});

describe("without a session", () => {
  it("finds no access", async () => {
    expect(await currentAccess()).toBeUndefined();
    cookie.value = "forged";
    expect(await currentAccess()).toBeUndefined();
  });

  it("sends a page to sign-in", async () => {
    await expect(requirePage("cluster-manager")).rejects.toEqual(
      new Redirected("/auth/sign-in"),
    );
  });

  it("refuses an action", async () => {
    await expect(requireAction("cluster-manager")).rejects.toBeInstanceOf(
      AccessRefused,
    );
  });

  it("answers a route with 401", async () => {
    const answer = await requireRoute("cluster-manager");
    expect(answer).toBeInstanceOf(Response);
    expect((answer as Response).status).toBe(401);
  });

  it("refuses the cookie of a session that ended", async () => {
    const { id } = signIn(ada);
    expect((await currentAccess())?.person).toEqual(ada);
    endSession(id);
    expect(await currentAccess()).toBeUndefined();
  });
});

describe("as a cluster manager", () => {
  it("passes an entry point for cluster managers", async () => {
    const { session } = signIn(carl);
    expect(await requirePage("cluster-manager")).toEqual(carl);
    expect(await requireAction("cluster-manager")).toEqual(carl);
    expect(await requireRoute("cluster-manager")).toEqual({
      person: carl,
      endsAt: session.endsAt,
      ended: session.ended,
    });
    expect(isLocal(carl)).toBe(false);
    expect(lines()).toEqual([]);
  });

  it("gets the no-access page in place of an admin page", async () => {
    signIn(carl);
    await expect(requirePage("admin")).rejects.toEqual(
      new Redirected("/fleet/no-access"),
    );
  });

  it("cannot run an admin action", async () => {
    signIn(carl);
    await expect(requireAction("admin")).rejects.toBeInstanceOf(AccessRefused);
  });

  it("gets 403 from an admin route", async () => {
    signIn(carl);
    const answer = await requireRoute("admin");
    expect((answer as Response).status).toBe(403);
  });

  it("leaves a log line for a refusal", async () => {
    signIn(carl);
    await expect(requireAction("admin")).rejects.toThrow();
    expect(lines()).toMatchObject([
      { event: "access-refused", person: carl, needs: "admin", for: "action" },
    ]);
  });
});

describe("as an admin", () => {
  it("passes every entry point", async () => {
    signIn(ada);
    for (const role of ["cluster-manager", "admin"] as const) {
      expect(await requirePage(role)).toEqual(ada);
      expect(await requireAction(role)).toEqual(ada);
      expect(await requireRoute(role)).toMatchObject({ person: ada });
    }
  });
});
