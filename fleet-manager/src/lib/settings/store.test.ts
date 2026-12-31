import { beforeEach, describe, expect, it, vi } from "vitest";
import { KubernetesRequestError, getJSON } from "@/lib/k8s/client";
import type { Change, WriteResult } from "@/lib/write/types";
import { directWriter, getWriter } from "@/lib/write/writer";
import { ada } from "../../../test/fakes/people";
import { captureWriteLog } from "../../../test/fakes/write-log";
import { getSettings, readSettings, updateSettings } from "./store";

vi.mock("@/lib/k8s/client", async (real) => ({
  ...(await real<typeof import("@/lib/k8s/client")>()),
  getJSON: vi.fn(),
  requestJSON: vi.fn(),
}));
vi.mock("@/lib/write/writer", async (real) => ({
  ...(await real<typeof import("@/lib/write/writer")>()),
  directWriter: vi.fn(),
  getWriter: vi.fn(),
}));

const apply = vi.fn<(change: Change) => Promise<WriteResult>>();
const writer = { mode: "direct" as const, preview: vi.fn(), apply };

const configMap = (data: Record<string, string>, resourceVersion: string) => ({
  apiVersion: "v1",
  kind: "ConfigMap",
  metadata: {
    name: "fleet-manager-settings",
    namespace: "fleet",
    resourceVersion,
  },
  data,
});

beforeEach(() => {
  vi.resetAllMocks();
  process.env.FLEET_NAMESPACE = "fleet";
  vi.mocked(directWriter).mockReturnValue(writer);
  apply.mockResolvedValue({ ok: true, mode: "direct" });
});

describe("getSettings", () => {
  it("reads the ConfigMap of FLEET_NAMESPACE and writes nothing when it exists", async () => {
    vi.mocked(getJSON).mockResolvedValue(
      configMap({ kubernetesClusterName: "a" }, "7"),
    );

    expect((await getSettings()).kubernetesClusterName).toBe("a");
    expect(vi.mocked(getJSON).mock.calls[0][1]).toBe(
      "/api/v1/namespaces/fleet/configmaps/fleet-manager-settings",
    );
    expect(apply).not.toHaveBeenCalled();
  });

  it("a first create does not take over keys that an admin set at the same time", async () => {
    vi.mocked(getJSON).mockRejectedValue(
      new KubernetesRequestError(404, "not found"),
    );
    apply.mockImplementation(async (change) =>
      change.force
        ? { ok: true, mode: "direct" }
        : {
            ok: false,
            errors: [
              {
                code: "Conflict",
                message: 'conflict with "kubectl-create"',
                manager: "kubectl-create",
              },
            ],
          },
    );

    await expect(getSettings()).rejects.toThrow(
      'conflict with "kubectl-create"',
    );
  });

  it("reads wait for no write", async () => {
    vi.mocked(getJSON).mockResolvedValue(configMap({ "git.path": "a" }, "1"));
    let release = () => {};
    apply.mockImplementation(
      () =>
        new Promise((resolve) => {
          release = () => resolve({ ok: true, mode: "direct" });
        }),
    );

    const update = updateSettings(ada, { "git.path": "b" });
    await new Promise((resolve) => setTimeout(resolve, 5));

    expect((await getSettings())["git.path"]).toBe("a");
    release();
    await update;
  });

  it("a refused create throws with the message of the API server", async () => {
    vi.mocked(getJSON).mockRejectedValue(
      new KubernetesRequestError(404, "not found"),
    );
    apply.mockResolvedValue({
      ok: false,
      errors: [{ code: "Forbidden", message: "cannot patch configmaps" }],
    });

    await expect(getSettings()).rejects.toThrow("cannot patch configmaps");
  });
});

describe("reads of the ConfigMap", () => {
  it("each read has a deadline, so a stalled answer cannot hold the settings", async () => {
    vi.mocked(getJSON)
      .mockRejectedValueOnce(new KubernetesRequestError(404, "not found"))
      .mockResolvedValue(configMap({}, "1"));

    await getSettings();

    expect(getJSON).toHaveBeenCalledTimes(2);
    for (const call of vi.mocked(getJSON).mock.calls) {
      expect(call[2]).toBeGreaterThan(0);
    }
  });
});

describe("updateSettings", () => {
  it("applies the read data with the patch and the resourceVersion it read", async () => {
    vi.mocked(getJSON).mockResolvedValue(
      configMap({ kubernetesClusterName: "a", "custom.note": "x" }, "7"),
    );

    await updateSettings(ada, { kubernetesClusterName: "b" });

    expect(apply).toHaveBeenCalledTimes(1);
    const change = apply.mock.calls[0][0] as Change;
    expect(change.apply).toEqual([
      expect.objectContaining({
        kind: "ConfigMap",
        metadata: { name: "fleet-manager-settings", namespace: "fleet" },
        data: { kubernetesClusterName: "b", "custom.note": "x" },
      }),
    ]);
    expect(change.preconditions).toEqual({
      "ConfigMap/fleet/fleet-manager-settings": "7",
    });
  });

  it("returns Stale from the writer and does not retry", async () => {
    vi.mocked(getJSON).mockResolvedValue(
      configMap({ kubernetesClusterName: "a" }, "7"),
    );
    apply.mockResolvedValue({
      ok: false,
      errors: [{ code: "Stale", message: "changed" }],
    });

    expect(await updateSettings(ada, { kubernetesClusterName: "b" })).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Stale" })],
    });
    expect(apply).toHaveBeenCalledTimes(1);
  });

  it("an invalid patch sends no request", async () => {
    expect(await updateSettings(ada, { "secretStore.kind": "Vault" })).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Invalid" })],
    });
    expect(getJSON).not.toHaveBeenCalled();
    expect(apply).not.toHaveBeenCalled();
  });

  it("an API server that does not answer gives Unavailable", async () => {
    vi.mocked(getJSON).mockRejectedValue(new Error("connect ECONNREFUSED"));

    expect(await updateSettings(ada, { "git.path": "fleet" })).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Unavailable",
          message: "connect ECONNREFUSED",
        }),
      ],
    });
  });
});

describe("a first read beside an update", () => {
  it("a slow first create does not undo an update", async () => {
    let live: Record<string, string> | undefined;
    vi.mocked(getJSON).mockImplementation(async () => {
      if (!live) throw new KubernetesRequestError(404, "not found");
      return configMap(live, "1");
    });
    let release = () => {};
    const slow = new Promise<void>((resolve) => (release = resolve));
    apply.mockImplementation(async (change) => {
      if (apply.mock.calls.length === 1) await slow;
      live = change.apply[0].data as Record<string, string>;
      return { ok: true, mode: "direct" };
    });

    const first = getSettings();
    const update = updateSettings(ada, { "git.path": "fleet" });
    await new Promise((resolve) => setTimeout(resolve, 10));
    release();
    await Promise.all([first, update]);

    expect(live?.["git.path"]).toBe("fleet");
  });
});

// Contract 6.1: the settings never go to Git.
describe("in Git mode", () => {
  it("the first create and each update go to the API, not to Git", async () => {
    const missing = new KubernetesRequestError(404, "not found");
    vi.mocked(getJSON)
      .mockRejectedValueOnce(missing)
      .mockRejectedValueOnce(missing)
      .mockResolvedValue(configMap({}, "1"));

    await getSettings();
    await updateSettings(ada, { "git.path": "fleet" });

    expect(apply).toHaveBeenCalledTimes(2);
    for (const [change] of apply.mock.calls) {
      expect(change.directOnly).toBe(true);
    }
    expect(getWriter).not.toHaveBeenCalled();
  });
});

describe("readSettings", () => {
  it("returns the settings with the resourceVersion of the ConfigMap", async () => {
    vi.mocked(getJSON).mockResolvedValue(
      configMap({ kubernetesClusterName: "a" }, "7"),
    );

    const read = await readSettings();

    expect(read.resourceVersion).toBe("7");
    expect(read.settings.kubernetesClusterName).toBe("a");
  });
});

describe("updateSettings with the version that the page read", () => {
  it("a changed ConfigMap gives Stale and sends no write", async () => {
    vi.mocked(getJSON).mockResolvedValue(
      configMap({ kubernetesClusterName: "a" }, "8"),
    );

    expect(
      await updateSettings(ada, { kubernetesClusterName: "b" }, "7"),
    ).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Stale",
          message:
            "The ConfigMap fleet-manager-settings changed since you opened it.",
        }),
      ],
    });
    expect(apply).not.toHaveBeenCalled();
  });

  it("a deleted ConfigMap gives Stale and is not created again", async () => {
    vi.mocked(getJSON).mockRejectedValue(
      new KubernetesRequestError(404, "not found"),
    );

    expect(
      await updateSettings(ada, { kubernetesClusterName: "b" }, "7"),
    ).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Stale" })],
    });
    expect(apply).not.toHaveBeenCalled();
  });

  it("the same version is the precondition of the write", async () => {
    vi.mocked(getJSON).mockResolvedValue(
      configMap({ kubernetesClusterName: "a" }, "7"),
    );

    await updateSettings(ada, { kubernetesClusterName: "b" }, "7");

    expect((apply.mock.calls[0][0] as Change).preconditions).toEqual({
      "ConfigMap/fleet/fleet-manager-settings": "7",
    });
  });
});

describe("the log line of a settings save", () => {
  const save = {
    "git.repository": "https://git.example.com/hidden.git",
    kubernetesClusterName: "hidden",
  };

  it("names the person and the changed keys, and holds no value", async () => {
    vi.mocked(getJSON).mockResolvedValue(
      configMap({ "git.path": "hidden" }, "7"),
    );
    const lines = captureWriteLog();

    await updateSettings(ada, save, "7");

    expect(lines()).toEqual([
      {
        time: expect.any(String),
        event: "write",
        person: { id: ada.id, name: ada.name, email: ada.email },
        intent: "Change the settings git.repository, kubernetesClusterName",
        objects: [
          { key: "ConfigMap/fleet/fleet-manager-settings", action: "apply" },
        ],
        mode: "direct",
        result: "ok",
      },
    ]);
    expect(JSON.stringify(lines())).not.toContain("hidden");
  });

  it.each([
    ["a refused value", { "secretStore.kind": "hidden" }, "7", "Invalid"],
    ["another version", save, "6", "Stale"],
  ])("gives one line for %s", async (_, patch, version, code) => {
    vi.mocked(getJSON).mockResolvedValue(configMap({}, "7"));
    const lines = captureWriteLog();

    await updateSettings(ada, patch, version);

    expect(lines()).toEqual([expect.objectContaining({ result: [code] })]);
    expect(JSON.stringify(lines())).not.toContain("hidden");
  });

  it("gives one line for settings that cannot be read", async () => {
    vi.mocked(getJSON).mockRejectedValue(new Error("hidden"));
    const lines = captureWriteLog();

    await updateSettings(ada, save, "7");

    expect(lines()).toEqual([
      expect.objectContaining({ result: ["Unavailable"] }),
    ]);
    expect(JSON.stringify(lines())).not.toContain("hidden");
  });

  it("gives one line for a writer that throws, and throws", async () => {
    vi.mocked(getJSON).mockResolvedValue(configMap({}, "7"));
    apply.mockRejectedValue(new Error("no kubeconfig"));
    const lines = captureWriteLog();

    await expect(updateSettings(ada, save, "7")).rejects.toThrow(
      "no kubeconfig",
    );

    expect(lines()).toEqual([
      expect.objectContaining({ result: ["Unavailable"] }),
    ]);
  });

  it("gives one line for a patch that is no object", async () => {
    const lines = captureWriteLog();

    await expect(updateSettings(ada, null as never)).rejects.toThrow();

    expect(lines()).toHaveLength(1);
  });

  it("gives no line when the server creates the settings", async () => {
    vi.mocked(getJSON)
      .mockRejectedValueOnce(new KubernetesRequestError(404, "not found"))
      .mockResolvedValue(configMap({}, "1"));
    const lines = captureWriteLog();

    await getSettings();

    expect(lines()).toEqual([]);
  });
});
