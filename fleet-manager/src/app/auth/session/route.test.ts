import { expect, it, vi } from "vitest";
import type { Access } from "@/lib/auth/access";
import { ada } from "../../../../test/fakes/people";
import { GET } from "./route";

const session = vi.hoisted(() => ({ access: undefined as unknown }));
vi.mock("@/lib/auth/access", () => ({
  currentAccess: async () => session.access,
}));

it.each([
  [401, undefined],
  [200, { person: ada, ended: new AbortController().signal } satisfies Access],
])("answers %i without a body or a copy in a cache", async (status, access) => {
  session.access = access;
  const answer = await GET();
  expect(answer.status).toBe(status);
  expect(await answer.text()).toBe("");
  expect(answer.headers.get("Cache-Control")).toBe("no-store");
});
