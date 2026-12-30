import { act } from "@testing-library/react";
import { vi } from "vitest";
import { followSession } from "@/lib/auth/browser-session";

/**
 * fakeSession makes GET /auth/session answer for one session, and follows
 * that session as a page with login does. end ends it, and renew starts a
 * new one. lose makes the server not answer. The page knows none of this
 * until it asks: focus asks as a return to the tab does. With endsAt null,
 * nothing follows the session: the page is without login, or a
 * PersonProvider of the test follows it. A test calls stop and
 * vi.unstubAllGlobals at its end.
 */
export function fakeSession(
  endsAt: number | null = Date.now() + 60 * 60 * 1000,
) {
  let status: number | undefined = 200;
  const asked = vi.fn(async (url: string) => {
    if (status === undefined) throw new TypeError("Failed to fetch");
    return new Response(null, {
      status: url === "/auth/session" ? status : 404,
    });
  });
  vi.stubGlobal("fetch", asked);
  const stop = endsAt === null ? () => {} : followSession(endsAt);
  return {
    asked,
    stop: () => act(stop),
    end: () => void (status = 401),
    renew: () => void (status = 200),
    lose: () => void (status = undefined),
    focus: () => act(async () => void window.dispatchEvent(new Event("focus"))),
  };
}
