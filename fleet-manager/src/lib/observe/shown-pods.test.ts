import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Resource } from "@/lib/k8s/kinds";
import { ownerName } from "@/lib/labels/owner-name";
import { isShownPod } from "./shown-pods";

// live holds the objects of the cluster by kind. The reads run as they are.
let live: Record<string, unknown[]> = {};
// unread is the kind whose read fails.
let unread: string | undefined;
vi.mock("@/lib/k8s/cache", () => ({
  defaultCache: () => ({
    objects: async (kind: string) => {
      if (kind === unread) throw new Error(`no ${kind}`);
      return live[kind] ?? [];
    },
  }),
}));

const object = (name: string, namespace?: string, rest: object = {}) => ({
  metadata: { name, namespace },
  ...rest,
});

/** pod adds a pod to the live objects and returns it. */
function pod(
  namespace: string,
  labels: Record<string, string> = {},
  serviceAccountName = "default",
): Resource<"Pod"> {
  const added = {
    metadata: { name: "pod-0", namespace, labels },
    spec: { containers: [{ name: "main" }], serviceAccountName },
  };
  live.Pod = [...(live.Pod ?? []), added];
  return added;
}

const optimize = (name: string, uid: string, created: string) => ({
  metadata: { name, namespace: "team-a", uid, creationTimestamp: created },
  spec: { clusterRef: { name: "orders" } },
});

const request = (podSelector?: object) =>
  object("orders-storage", "team-a", {
    spec: { registration: "database-server" },
    status: { podSelector },
  });

const registration = (namespace: string, name: string) =>
  object("rustfs-bucket", undefined, {
    spec: { serviceAccount: { namespace, name } },
  });

const broker = {
  "camunda.io/cluster": "orders",
  "camunda.io/component": "zeebe",
};
const optimizePod = (uid: string) => ({
  "camunda.io/cluster": "orders",
  "camunda.io/component": "optimize-webapp",
  "camunda.io/optimize-uid": uid,
});
const keycloak = {
  "camunda.io/management-cluster": "main",
  "camunda.io/component": "keycloak",
};

beforeEach(() => {
  live = {};
  unread = undefined;
  vi.stubEnv("FLEET_NAMESPACE", "camunda-system");
  vi.stubEnv("FLEET_SERVICE_NAME", "camunda-operator-fleet-manager");
});

describe("isShownPod for the pods of a CamundaCluster", () => {
  beforeEach(() => {
    live.CamundaCluster = [object("orders", "team-a")];
  });

  it.each(["zeebe", "gateway", "operate", "tasklist", "admin", "connectors"])(
    "shows a pod of the component %s",
    async (component) => {
      const labels = { ...broker, "camunda.io/component": component };
      expect(await isShownPod(pod("team-a", labels))).toBe(true);
    },
  );

  it("shows a pod of a cluster whose name is longer than a label value", async () => {
    const name = "o".repeat(70);
    live.CamundaCluster = [object(name, "team-a")];
    const labels = { ...broker, "camunda.io/cluster": ownerName(name) };
    expect(await isShownPod(pod("team-a", labels))).toBe(true);
  });

  it.each([
    ["names a cluster that does not exist", { "camunda.io/cluster": "gone" }],
    ["has a component without a card", { "camunda.io/component": "restore" }],
  ])("hides a pod that %s", async (_, labels) => {
    expect(await isShownPod(pod("team-a", { ...broker, ...labels }))).toBe(
      false,
    );
  });

  it("hides a pod that copies the labels in another namespace", async () => {
    expect(await isShownPod(pod("kube-system", broker))).toBe(false);
  });
});

describe("isShownPod for the pods of a CamundaOptimize", () => {
  beforeEach(() => {
    live.CamundaCluster = [object("orders", "team-a")];
    live.CamundaOptimize = [
      optimize("second", "uid-2", "2026-01-02T00:00:00Z"),
      optimize("first", "uid-1", "2026-01-01T00:00:00Z"),
    ];
  });

  it("shows a pod of the CamundaOptimize that the cluster page shows", async () => {
    expect(await isShownPod(pod("team-a", optimizePod("uid-1")))).toBe(true);
  });

  it("hides a pod of another CamundaOptimize", async () => {
    expect(await isShownPod(pod("team-a", optimizePod("uid-2")))).toBe(false);
  });

  it("hides a pod with an empty UID when the cluster has no CamundaOptimize", async () => {
    live.CamundaOptimize = [];
    expect(await isShownPod(pod("team-a", optimizePod("")))).toBe(false);
  });
});

describe("isShownPod for the pods of a management plane", () => {
  beforeEach(() => {
    live.CamundaManagementCluster = [object("main", "camunda-mgmt")];
  });

  it.each([
    "keycloak",
    "management-identity",
    "console",
    "web-modeler-restapi",
    "web-modeler-websockets",
  ])("shows a pod of the component %s", async (component) => {
    const labels = { ...keycloak, "camunda.io/component": component };
    expect(await isShownPod(pod("camunda-mgmt", labels))).toBe(true);
  });

  it.each([
    ["in another namespace", "team-a", keycloak],
    [
      "that names a plane that does not exist",
      "camunda-mgmt",
      { ...keycloak, "camunda.io/management-cluster": "gone" },
    ],
  ])("hides a pod %s", async (_, namespace, labels) => {
    expect(await isShownPod(pod(namespace, labels))).toBe(false);
  });
});

describe("isShownPod for the pods of a PluginRequest", () => {
  const server = { "camunda.io/database-server": "orders-db" };

  it("shows a pod that status.podSelector selects", async () => {
    live.PluginRequest = [request({ matchLabels: server })];
    expect(await isShownPod(pod("team-a", server))).toBe(true);
  });

  it("hides a pod that the selector matches in another namespace", async () => {
    live.PluginRequest = [request({ matchLabels: server })];
    expect(await isShownPod(pod("team-b", server))).toBe(false);
  });

  it.each([
    ["no selector", undefined],
    ["an empty selector", {}],
  ])("hides each pod of a request with %s", async (_, selector) => {
    live.PluginRequest = [request(selector)];
    expect(await isShownPod(pod("team-a", server))).toBe(false);
  });

  it.each([
    ["operator", { matchExpressions: [{ key: "app", operator: "Like" }] }],
    ["key", { matchLabels: { "a/b/c": "x" } }],
  ])(
    "passes over a request whose selector has an invalid %s",
    async (_, bad) => {
      live.PluginRequest = [request(bad)];
      expect(await isShownPod(pod("team-a"))).toBe(false);

      live.PluginRequest = [request(bad), request({ matchLabels: server })];
      expect(await isShownPod(pod("team-a", server))).toBe(true);
    },
  );
});

describe("isShownPod for a selector that Kubernetes refuses", () => {
  it.each([
    ["a second requirement in a value", { matchLabels: { app: "web,env!=a" } }],
    [
      "values for DoesNotExist",
      {
        matchExpressions: [
          { key: "env", operator: "DoesNotExist", values: ["a"] },
        ],
      },
    ],
  ])("hides a pod that %s would select", async (_, selector) => {
    live.PluginRequest = [request(selector)];
    expect(await isShownPod(pod("team-a", { app: "web" }))).toBe(false);
  });
});

describe("isShownPod when the read of a kind fails", () => {
  beforeEach(() => {
    live.CamundaCluster = [object("orders", "team-a")];
    live.CamundaManagementCluster = [object("main", "team-a")];
    live.PluginRequest = [request({ matchLabels: { app: "database" } })];
  });

  it.each([
    ["Pod", { app: "database" }],
    ["CamundaOptimize", broker],
    ["CamundaOptimize", keycloak],
    ["CamundaCluster", keycloak],
    ["PluginRegistration", broker],
  ])(
    "without %s, shows a pod whose owner it can read",
    async (kind, labels) => {
      unread = kind;
      expect(await isShownPod(pod("team-a", labels))).toBe(true);
    },
  );

  it("fails for a pod that no other kind owns", async () => {
    unread = "CamundaCluster";
    await expect(isShownPod(pod("team-a", broker))).rejects.toThrow(
      "no CamundaCluster",
    );
  });
});

describe("isShownPod for the controller of a PluginRegistration", () => {
  beforeEach(() => {
    live.PluginRegistration = [registration("plugins", "rustfs-controller")];
  });

  it("shows a pod that runs under its ServiceAccount", async () => {
    expect(await isShownPod(pod("plugins", {}, "rustfs-controller"))).toBe(
      true,
    );
  });

  it.each([
    ["under another ServiceAccount", "plugins", "default"],
    [
      "under that ServiceAccount name in another namespace",
      "team-a",
      "rustfs-controller",
    ],
  ])("hides a pod that runs %s", async (_, namespace, account) => {
    expect(await isShownPod(pod(namespace, {}, account))).toBe(false);
  });
});

describe("isShownPod for the pods of other systems", () => {
  it("hides a pod that belongs to nothing", async () => {
    live.CamundaCluster = [object("orders", "team-a")];
    live.PluginRegistration = [registration("camunda-system", "operator")];
    expect(await isShownPod(pod("kube-system", { app: "dns" }))).toBe(false);
  });

  it("hides the pod of the fleet manager, also when a plugin selects it", async () => {
    const wide = { matchExpressions: [{ key: "x", operator: "DoesNotExist" }] };
    live.PluginRequest = [
      object("wide", "camunda-system", { status: { podSelector: wide } }),
    ];
    const account = "camunda-operator-fleet-manager";
    expect(await isShownPod(pod("camunda-system", {}, account))).toBe(false);
    expect(await isShownPod(pod("camunda-system", {}, "other"))).toBe(true);
  });

  it("the chart runs the fleet manager under a ServiceAccount named as its Service", () => {
    const chart = readFileSync(
      fileURLToPath(
        new URL("../../../deploy/chart/deployment.yaml", import.meta.url),
      ),
      "utf8",
    );
    const name = '{{ include "fleet-manager.name" . }}';
    expect(chart).toContain(`serviceAccountName: ${name}\n`);
    expect(chart).toContain(
      `- name: FLEET_SERVICE_NAME\n              value: ${name}\n`,
    );
  });
});
