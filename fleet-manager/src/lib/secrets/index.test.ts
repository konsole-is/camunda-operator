import { describe, expect, it, vi } from "vitest";
import { list } from "@/lib/k8s/read";
import { listSecretRefsIn } from "./index";

vi.mock("@/lib/k8s/read", () => ({ list: vi.fn() }));

describe("listSecretRefsIn", () => {
  it("reads the Secret refs of each namespace, keyed by namespace", async () => {
    vi.mocked(list).mockImplementation((async (
      _kind: string,
      opts?: { namespace?: string },
    ) =>
      opts?.namespace === "team-a"
        ? [{ metadata: { name: "db" }, keys: ["password"] }]
        : [{ metadata: { name: "smtp" }, keys: ["token"] }]) as never);

    expect(await listSecretRefsIn(["team-a", "team-b"])).toEqual({
      "team-a": [{ name: "db", keys: ["password"] }],
      "team-b": [{ name: "smtp", keys: ["token"] }],
    });
  });

  it("leaves out a namespace whose read fails", async () => {
    vi.mocked(list).mockImplementation((async (
      _kind: string,
      opts?: { namespace?: string },
    ) => {
      if (opts?.namespace === "team-b") throw new Error("forbidden");
      return [{ metadata: { name: "db" }, keys: ["password"] }];
    }) as never);

    expect(await listSecretRefsIn(["team-a", "team-b"])).toEqual({
      "team-a": [{ name: "db", keys: ["password"] }],
    });
  });
});
