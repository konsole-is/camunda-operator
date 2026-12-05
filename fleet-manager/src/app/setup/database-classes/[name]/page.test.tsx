// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { SettingsRead } from "@/lib/databaseservers/settings-object";
import { readSettingsObject } from "@/lib/k8s/settings-object";
import DatabaseClassPage, { dynamic } from "./page";

const served = vi.hoisted(() => ({
  lists: {} as Record<string, { metadata: { name: string } }[]>,
  read: undefined as unknown,
}));

vi.mock("next/navigation", () => ({
  notFound: vi.fn(() => {
    throw new Error("NEXT_NOT_FOUND");
  }),
}));
vi.mock("@/lib/k8s/read", () => ({
  list: vi.fn(async (kind: string) => served.lists[kind] ?? []),
  get: vi.fn(async (kind: string, _ns: unknown, name: string) =>
    (served.lists[kind] ?? []).find((o) => o.metadata.name === name),
  ),
}));
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (_kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
  }),
  useWatchesFresh: (lists: unknown[]) => lists.map(() => true),
}));
vi.mock("@/lib/k8s/settings-object", () => ({
  readSettingsObject: vi.fn(async () => served.read),
}));

const condition = (
  type: string,
  status: string,
  reason: string,
  message = "",
) => ({
  type,
  status,
  reason,
  message,
  observedGeneration: 1,
  lastTransitionTime: "2026-11-30T09:00:00Z",
});

const shipped = {
  apiVersion: "core.camunda.io/v1",
  kind: "DatabaseServerClass",
  metadata: { name: "cloudnative-pg", generation: 1 },
  spec: {
    controller: "camunda.io/cloudnative-pg",
    parametersRef: {
      group: "providers.camunda.io",
      kind: "CloudNativePGSettings",
      name: "default",
    },
    sizes: [
      {
        name: "small",
        description: "For development",
        size: {
          resources: {
            requests: { cpu: "250m", memory: "512Mi" },
            limits: { cpu: "1", memory: "1Gi" },
          },
        },
      },
    ],
  },
  status: { conditions: [condition("Accepted", "True", "Accepted")] },
};

const refused = {
  ...shipped,
  metadata: { name: "cloudnative-pg-large", generation: 1 },
  status: {
    conditions: [
      condition(
        "Accepted",
        "False",
        "InvalidSizes",
        "The offer large has a memory limit of 1Gi, less than its request of 2Gi",
      ),
    ],
  },
};

const managedRef = {
  group: "example.com",
  kind: "ManagedPostgresSettings",
  name: "production",
};
const managed = {
  apiVersion: "core.camunda.io/v1",
  kind: "DatabaseServerClass",
  metadata: { name: "managed-postgres", generation: 1 },
  spec: {
    controller: "example.com/managed-postgres",
    parametersRef: managedRef,
  },
};

const settings = {
  apiVersion: "providers.camunda.io/v1",
  kind: "CloudNativePGSettings",
  metadata: { name: "default" },
  spec: {
    imageRepository: "ghcr.io/cloudnative-pg/postgresql",
    archive: { baseBackupSchedule: "0 0 2 * * *" },
  },
};

const server = {
  apiVersion: "core.camunda.io/v1",
  kind: "DatabaseServer",
  metadata: { namespace: "team-a", name: "orders-db" },
  spec: { class: "cloudnative-pg", databaseServerConfig: "orders-db" },
  status: {
    version: "17",
    conditions: [condition("Ready", "True", "Healthy")],
  },
};

afterEach(() => {
  cleanup();
  vi.mocked(readSettingsObject).mockClear();
  served.lists = {};
  served.read = undefined;
});

function serve(read?: SettingsRead) {
  served.lists = {
    DatabaseServerClass: [shipped, refused, managed],
    DatabaseServer: [server],
    CloudNativePGSettings: [settings],
  };
  served.read = read;
}

const show = async (name: string) =>
  render(
    await DatabaseClassPage({
      params: Promise.resolve({ name }),
      searchParams: Promise.resolve({}),
    }),
  );
const panel = (name: string) => screen.getByRole("region", { name });

describe("DatabaseClassPage", () => {
  it("shows the controller, the size offers, and the servers of a class", async () => {
    serve();
    await show("cloudnative-pg");
    expect(dynamic).toBe("force-dynamic");
    expect(
      screen.getByRole("heading", { level: 1, name: "cloudnative-pg" }),
    ).toBeTruthy();
    expect(
      within(panel("Controller")).getByText("camunda.io/cloudnative-pg"),
    ).toBeTruthy();
    expect(
      within(panel("Controller")).getByText("Accepted: True · Accepted"),
    ).toBeTruthy();
    const offers = within(panel("Size offers"));
    expect(offers.getByText("For development")).toBeTruthy();
    expect(offers.getByText("250m / 1")).toBeTruthy();
    expect(offers.getByText("512Mi / 1Gi")).toBeTruthy();
    const servers = within(panel("Servers"));
    expect(servers.getByText("team-a")).toBeTruthy();
    expect(servers.getByText("orders-db")).toBeTruthy();
    expect(servers.getByText("Ready: True")).toBeTruthy();
    expect(servers.getByText("17")).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("shows a summary of the CloudNativePG settings from the live list and does not read them again", async () => {
    serve();
    await show("cloudnative-pg");
    const box = within(panel("Settings"));
    expect(box.getByText("providers.camunda.io")).toBeTruthy();
    expect(box.getByText("CloudNativePGSettings")).toBeTruthy();
    expect(box.getByText("default")).toBeTruthy();
    expect(box.queryByRole("link")).toBeNull();
    expect(box.getByText("ghcr.io/cloudnative-pg/postgresql")).toBeTruthy();
    expect(box.getByText("0 0 2 * * *")).toBeTruthy();
    expect(readSettingsObject).not.toHaveBeenCalled();
  });

  it("shows the reason and the message of a refused class", async () => {
    serve();
    await show("cloudnative-pg-large");
    const box = within(panel("Controller"));
    expect(box.getByText("Accepted: False · InvalidSizes")).toBeTruthy();
    expect(
      box.getByText(
        "The offer large has a memory limit of 1Gi, less than its request of 2Gi",
      ),
    ).toBeTruthy();
  });

  it("says that no controller accepted a class without status", async () => {
    serve({ ref: managedRef, state: "not-installed" });
    await show("managed-postgres");
    expect(
      within(panel("Controller")).getByText("No controller accepted the class"),
    ).toBeTruthy();
  });

  it("shows the read object of another kind behind Show YAML", async () => {
    serve({
      ref: managedRef,
      state: "read",
      yaml: "kind: ManagedPostgresSettings\n",
      readAt: "2026-01-03T10:00:00Z",
    });
    await show("managed-postgres");
    expect(readSettingsObject).toHaveBeenCalledWith(managedRef);
    const box = within(panel("Settings"));
    expect(box.getByText("2026-01-03T10:00:00Z")).toBeTruthy();
    expect(box.queryByRole("link")).toBeNull();
    fireEvent.click(box.getByRole("button", { name: "Show YAML" }));
    expect(
      box.getByRole("region", { name: "ManagedPostgresSettings YAML" })
        .textContent,
    ).toBe("kind: ManagedPostgresSettings\n");
  });

  it.each([
    [
      "forbidden",
      'The fleet manager has no right to read ManagedPostgresSettings. A ClusterRole with the label fleet.camunda.io/read-class-settings: "true" gives it that right.',
    ],
    [
      "not-installed",
      "The kind ManagedPostgresSettings of example.com is not installed.",
    ],
    [
      "namespaced",
      "The reference names a namespaced kind. The settings of a class are cluster-scoped. Correct spec.parametersRef of the class.",
    ],
    [
      "refused",
      "The fleet manager does not read a Secret or a kind of the core group. Correct spec.parametersRef of the class.",
    ],
    ["missing", "The ManagedPostgresSettings production does not exist."],
  ] as const)("says why it shows no object for %s", async (state, text) => {
    serve(
      state === "refused"
        ? {
            ref: managedRef,
            state,
            reason:
              "The fleet manager does not read a Secret or a kind of the core group.",
          }
        : { ref: managedRef, state },
    );
    await show("managed-postgres");
    expect(within(panel("Settings")).getByText(text)).toBeTruthy();
  });

  it("answers not found for a class that does not exist", async () => {
    serve();
    await expect(
      DatabaseClassPage({
        params: Promise.resolve({ name: "gone" }),
        searchParams: Promise.resolve({}),
      }),
    ).rejects.toThrow("NEXT_NOT_FOUND");
  });
});
