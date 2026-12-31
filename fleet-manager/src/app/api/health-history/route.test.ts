import { beforeEach, describe, expect, it, vi } from "vitest";
import { healthHistory } from "@/lib/observe/health-history";
import { GET } from "./route";

vi.mock("@/lib/observe/health-history", () => ({ healthHistory: vi.fn() }));

const query = "namespace=team-a&cluster=orders";
const call = (params = query) =>
  GET(new Request(`http://localhost/api/health-history?${params}`));

beforeEach(() => vi.resetAllMocks());

describe("GET /api/health-history", () => {
  it.each([
    "cluster=orders",
    "namespace=team-a",
    "namespace=a/b&cluster=orders",
    "namespace=team-a&cluster=a/b",
    `${query}&range=7d`,
    `${query}&range=constructor`,
    `${query}&query=up`,
  ])("rejects invalid parameters before discovery (%s)", async (params) => {
    expect((await call(params)).status).toBe(400);
    expect(healthHistory).not.toHaveBeenCalled();
  });

  it("returns uncached history of the named cluster", async () => {
    const history = { prometheus: "notConfigured" } as const;
    vi.mocked(healthHistory).mockResolvedValue(history);
    const response = await call(`${query}&range=24h`);
    expect(healthHistory).toHaveBeenCalledWith(
      "team-a",
      "orders",
      "24h",
      expect.any(Number),
    );
    expect(response.status).toBe(200);
    expect(response.headers.get("Cache-Control")).toBe("no-store");
    expect(await response.json()).toEqual({ history });
  });

  it("answers 404 when the cluster does not exist", async () => {
    expect((await call()).status).toBe(404);
  });

  it("keeps a cache or credentials error private", async () => {
    vi.mocked(healthHistory).mockRejectedValue(new Error("secret"));
    const response = await call();
    expect(response.status).toBe(502);
    expect(await response.text()).not.toContain("secret");
  });
});
