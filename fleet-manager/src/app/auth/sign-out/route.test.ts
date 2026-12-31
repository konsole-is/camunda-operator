import { NextRequest } from "next/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { SESSION_COOKIE, sessionOf, startSession } from "@/lib/auth/sessions";
import { LOGIN_ENV } from "../../../../test/fakes/login";
import { ada } from "../../../../test/fakes/people";
import { POST } from "./route";

beforeEach(() => {
  for (const [name, value] of Object.entries(LOGIN_ENV))
    vi.stubEnv(name, value);
});
afterEach(() => vi.unstubAllEnvs());

const signOut = (cookie = "") =>
  POST(
    new NextRequest("http://0.0.0.0:3000/auth/sign-out", {
      method: "POST",
      headers: { cookie },
    }),
  );

describe("POST /auth/sign-out", () => {
  it("ends the session and removes its cookie", () => {
    const { id, session } = startSession(ada);
    const answer = signOut(`${SESSION_COOKIE}=${id}`);
    expect(sessionOf(id)).toBeUndefined();
    expect(session.ended.aborted).toBe(true);
    // A browser ignores a __Host- cookie without Secure and Path=/.
    expect(answer.headers.getSetCookie()).toEqual([
      expect.stringMatching(
        /^__Host-fleet-session=; Path=\/;.*Max-Age=0; Secure; HttpOnly; SameSite=lax$/,
      ),
    ]);
    expect(answer.status).toBe(303);
    expect(answer.headers.get("Location")).toBe(
      "https://fleet.example.com/auth/signed-out",
    );
  });

  it("shows the same page without a session", () => {
    expect(signOut().headers.get("Location")).toBe(
      "https://fleet.example.com/auth/signed-out",
    );
  });
});
