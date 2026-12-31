import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { get, list } from "@/lib/k8s/read";
import { CLAIM_LABEL } from "@/lib/labels";
import { getSettings, type Settings } from "@/lib/settings";
import { healthHistory } from "./health-history";
import type { MetricsRange } from "./types";

vi.mock("@/lib/k8s/read", () => ({ get: vi.fn(), list: vi.fn() }));
vi.mock("@/lib/settings", () => ({ getSettings: vi.fn() }));

const start = Date.parse("2026-10-30T06:00:00Z");
const now = start + 3600000;
const metadata = { name: "orders", namespace: "team-a" };
const cluster = { kind: "CamundaCluster", metadata, spec: {} };
const database = {
  kind: "DatabaseConfig",
  name: "store",
  id: "team-a/store",
} as const;
const server = {
  kind: "DatabaseServerConfig",
  name: "pg",
  id: "team-a/pg",
} as const;
const postgres = {
  CamundaCluster: {
    ...cluster,
    spec: { storage: { database: database.name } },
  },
  DatabaseConfig: {
    kind: database.kind,
    metadata: { ...metadata, name: database.name },
    spec: { serverRef: server.name },
  },
  DatabaseServerConfig: {
    kind: server.kind,
    metadata: { ...metadata, name: server.name },
  },
};
const identity = {
  kind: "CamundaCluster",
  name: "orders",
  id: "team-a/orders",
  namespace: "manager",
  exported_namespace: "team-a",
};

function sample(
  condition: string,
  status: string,
  times: number[],
  since = -60,
  labels: Record<string, string> = {},
) {
  return {
    metric: { ...identity, condition, status, ...labels },
    values: times.map((t) => [start / 1000 + t, String(start / 1000 + since)]),
  };
}

function answer(...result: ReturnType<typeof sample>[]) {
  const fetch = vi.fn<(url: URL) => Promise<Response>>(async () =>
    Response.json({
      status: "success",
      data: { resultType: "matrix", result },
    }),
  );
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

function resources(
  found: Record<string, unknown>,
  lists: Record<string, unknown[]> = {},
) {
  vi.mocked(get).mockImplementation(
    async (kind: string) => found[kind] as never,
  );
  vi.mocked(list).mockImplementation(
    async (kind: string) => (lists[kind] ?? []) as never,
  );
}

const read = (range: MetricsRange = "1h") =>
  healthHistory("team-a", "orders", range, now);
const interval = (from: number, to: number, state: string) => ({
  start: start + from * 1000,
  end: start + to * 1000,
  state,
});

beforeEach(() => {
  vi.mocked(getSettings).mockResolvedValue({
    "prometheus.url": "http://prom:9090",
  } as Settings);
  resources({ CamundaCluster: cluster });
});
afterEach(() => vi.unstubAllGlobals());

describe("healthHistory", () => {
  it("reads only the live cluster in the requested namespace", async () => {
    resources({});
    const fetch = answer();
    expect(await read()).toBeUndefined();
    expect(get).toHaveBeenCalledWith("CamundaCluster", "team-a", "orders");
    expect(fetch).not.toHaveBeenCalled();
  });

  it("skips discovery and Prometheus without a URL", async () => {
    vi.mocked(getSettings).mockResolvedValue({} as Settings);
    const fetch = answer();
    expect(await read()).toEqual({ prometheus: "notConfigured" });
    expect(list).not.toHaveBeenCalled();
    expect(fetch).not.toHaveBeenCalled();
  });

  it.each([
    ["1h", 3600, 30],
    ["6h", 21600, 30],
    ["24h", 86400, 30],
  ] as const)(
    "asks once for the exact resource and the active conditions over %s",
    async (range, seconds, step) => {
      const fetch = answer();
      expect(await read(range)).toMatchObject({
        prometheus: "answered",
        rows: [],
      });
      expect(fetch).toHaveBeenCalledTimes(1);
      const params = new URL(fetch.mock.calls[0][0]).searchParams;
      expect(params.get("start")).toBe(String(now / 1000 - seconds));
      expect(params.get("end")).toBe(String(now / 1000));
      expect(params.get("step")).toBe(String(step));
      const query = params.get("query");
      for (const part of [
        "camunda_operator_controller_condition",
        'kind="CamundaCluster"',
        'id="team-a/orders"',
        "exported_namespace",
        "ZeebeReady",
        "GatewayReady",
      ]) {
        expect(query).toContain(part);
      }
      expect(query).not.toMatch(
        /ConnectorsReady|OperateReady|AdminSecretReady/,
      );
    },
  );

  it("distinguishes an unavailable Prometheus from an empty answer", async () => {
    vi.stubGlobal("fetch", async () => new Response(null, { status: 503 }));
    expect(await read()).toEqual({ prometheus: "unavailable" });
  });

  it("uses the newest transition at each sample and leaves gaps for absent or unknown status", async () => {
    answer(
      sample("Ready", "False", [30, 60], 17),
      sample("Ready", "True", [0, 30, 60], -300),
      sample("Ready", "True", [90], 82),
      sample("Ready", "Unknown", [150], 125),
      sample("Ready", "True", [180], 156),
    );
    expect(await read()).toMatchObject({
      rows: [
        {
          label: "Cluster",
          intervals: [
            interval(0, 17, "Ready"),
            interval(17, 82, "Not ready"),
            interval(82, 120, "Ready"),
            interval(120, 156, "No data"),
            interval(156, 210, "Ready"),
            interval(210, 3600, "No data"),
          ],
        },
        { label: "Brokers", intervals: [interval(0, 3600, "No data")] },
        { label: "Gateway", intervals: [interval(0, 3600, "No data")] },
      ],
    });
  });

  it.each(["6h", "24h"] as const)(
    "keeps a short outage between the old chart samples in %s",
    async (range) => {
      answer(
        sample("Ready", "True", [3480], 3400),
        sample("Ready", "False", [3510], 3500),
        sample("Ready", "True", [3540, 3570, 3600], 3530),
      );
      const history = await read(range);
      if (history?.prometheus !== "answered")
        throw new Error("Missing history");
      const intervals = history.rows[0].intervals;
      expect(intervals.slice(-3)).toEqual([
        interval(3480, 3500, "Ready"),
        interval(3500, 3530, "Not ready"),
        interval(3530, 3600, "Ready"),
      ]);
      const outage = intervals.at(-2)!;
      expect(outage.end - outage.start).toBe(30_000);
    },
  );

  it.each(["1h", "6h", "24h"] as const)(
    "ends an outage at the transition to unknown in %s",
    async (range) => {
      const last = 3570;
      answer(
        sample("Ready", "False", [last], last - 10),
        sample("Ready", "Unknown", [3600], last + 12),
      );
      const history = await read(range);
      if (history?.prometheus !== "answered")
        throw new Error("Missing history");
      expect(history.rows[0].intervals).toContainEqual(
        interval(last - 10, last + 12, "Not ready"),
      );
    },
  );

  it.each([true, false])(
    "treats a tied suspension as a gap until a new transition (stale first: %s)",
    async (staleFirst) => {
      const stale = sample("Ready", "True", [0, 30, 60], -60, {
        reason: "Suspended",
      });
      const live = sample("Ready", "True", [0, 30], -60, { reason: "Healthy" });
      answer(
        ...(staleFirst ? [stale, live] : [live, stale]),
        sample("Ready", "False", [60], 45),
        sample("ZeebeReady", "True", [0, 30, 60]),
      );
      expect(await read()).toMatchObject({
        rows: [
          {
            intervals: [
              interval(0, 45, "No data"),
              interval(45, 90, "Not ready"),
              interval(90, 3600, "No data"),
            ],
          },
          {
            intervals: [
              interval(0, 90, "Ready"),
              interval(90, 3600, "No data"),
            ],
          },
          {},
        ],
      });
    },
  );

  it("excludes suspension from downtime even when a component stays false", async () => {
    answer(
      sample("Ready", "True", [0]),
      sample("Ready", "False", [30], 25, { reason: "Suspending" }),
      sample("Ready", "True", [60], 48, { reason: "Suspended" }),
      sample("Ready", "True", [90], 48, { reason: "Healthy" }),
      sample("ZeebeReady", "False", [0, 30, 60, 90]),
      sample("GatewayReady", "True", [0], -60, { reason: "Suspended" }),
    );
    expect(await read()).toMatchObject({
      rows: [
        {
          intervals: [
            interval(0, 25, "Ready"),
            interval(25, 90, "Suspended"),
            interval(90, 120, "Ready"),
            interval(120, 3600, "No data"),
          ],
        },
        {
          intervals: [
            interval(0, 25, "Not ready"),
            interval(25, 90, "Suspended"),
            interval(90, 120, "Not ready"),
            interval(120, 3600, "No data"),
          ],
        },
        {
          intervals: [
            interval(0, 30, "Suspended"),
            interval(30, 3600, "No data"),
          ],
        },
      ],
    });
  });

  it("recognizes suspension when a failed reference check masks it on Ready", async () => {
    answer(
      sample("Ready", "False", [0, 30, 60], -90, { reason: "MissingSecret" }),
      sample("GatewayReady", "True", [0]),
      sample("GatewayReady", "False", [30], 15, { reason: "Suspending" }),
      sample("GatewayReady", "True", [60], 45, { reason: "Suspended" }),
      sample("ZeebeReady", "False", [0, 30, 60]),
    );
    const intervals = [
      interval(0, 15, "Not ready"),
      interval(15, 90, "Suspended"),
      interval(90, 3600, "No data"),
    ];
    expect(await read()).toMatchObject({
      rows: [{ intervals }, { intervals }, {}],
    });
  });

  it.each(["Embedded", "Standalone"] as const)(
    "uses the gateway mode at each sample when it is now %s",
    async (mode) => {
      resources({
        CamundaCluster: {
          ...cluster,
          spec: { gateway: { mode } },
        },
      });
      const fetch = answer(
        sample("Ready", "False", [0, 30, 60, 90], -60, {
          reason: "MissingSecret",
        }),
        sample("GatewayReady", "True", [0, 90], -60, { reason: "Disabled" }),
        sample("GatewayReady", "True", [30], -60, { reason: "Healthy" }),
        sample("GatewayReady", "True", [60], -60, { reason: "Suspended" }),
        sample("ZeebeReady", "True", [0, 30], -60, { reason: "Suspended" }),
        sample("ZeebeReady", "True", [60, 90], -60, { reason: "Healthy" }),
      );
      const history = await read();
      if (history?.prometheus !== "answered")
        throw new Error("Missing history");
      const query = new URL(fetch.mock.calls[0][0]).searchParams.get("query");
      expect(query).toContain("GatewayReady");
      expect(query).toContain("ZeebeReady");
      expect(history.rows.map((r) => r.label)).toEqual(
        mode === "Embedded"
          ? ["Cluster", "Brokers"]
          : ["Cluster", "Brokers", "Gateway"],
      );
      expect(history.rows[0].intervals).toEqual([
        interval(0, 30, "Suspended"),
        interval(30, 60, "Not ready"),
        interval(60, 90, "Suspended"),
        interval(90, 120, "Not ready"),
        interval(120, 3600, "No data"),
      ]);
    },
  );

  it("requires explicit, unambiguous Disabled before using broker suspension", async () => {
    resources({
      CamundaCluster: { ...cluster, spec: { gateway: { mode: "Embedded" } } },
    });
    answer(
      sample("Ready", "False", [0, 30, 60], -60, { reason: "MissingSecret" }),
      sample("ZeebeReady", "True", [0, 30, 60], -60, { reason: "Suspended" }),
      sample("GatewayReady", "True", [30, 60], -60, { reason: "Disabled" }),
      sample("GatewayReady", "True", [30], -60, { reason: "Healthy" }),
    );
    expect(await read()).toMatchObject({
      rows: [
        {
          intervals: [
            interval(0, 60, "Not ready"),
            interval(60, 90, "Suspended"),
            interval(90, 3600, "No data"),
          ],
        },
        {},
      ],
    });
  });

  it.each([
    "PendingSuspension",
    "SuspensionHeld",
    "StorageAlreadyAttached",
    "WaitingForHandover",
  ])("shows the cluster suspension for %s", async (reason) => {
    answer(sample("Ready", "False", [0], -60, { reason }));
    expect(await read()).toMatchObject({
      rows: [
        {
          intervals: [
            interval(0, 30, "Suspended"),
            interval(30, 3600, "No data"),
          ],
        },
        {},
        {},
      ],
    });
  });

  it("rejects other kinds, identities, namespaces and conditions, including a scrape target namespace", async () => {
    answer(
      sample("Ready", "False", [0], -10, { kind: "CamundaOptimize" }),
      sample("Ready", "False", [0], -10, {
        namespace: "team-a",
        exported_namespace: "team-b",
      }),
      sample("Ready", "False", [0], -10, { id: "team-b/orders" }),
      sample("Ready", "False", [0], -10, { name: "other" }),
      sample("AdminSecretReady", "False", [0]),
      sample("Ready", "True", [0], -100, {
        namespace: "team-a",
        exported_namespace: "",
      }),
    );
    expect(await read()).toMatchObject({
      rows: [
        {
          intervals: [interval(0, 30, "Ready"), interval(30, 3600, "No data")],
        },
        {},
        {},
      ],
    });
  });

  it("ignores the previous cluster with the same name and future transitions", async () => {
    resources({
      CamundaCluster: {
        ...cluster,
        metadata: {
          ...metadata,
          creationTimestamp: new Date(start).toISOString(),
        },
      },
    });
    answer(
      sample("Ready", "False", [0, 30]),
      sample("ZeebeReady", "False", [0], 10),
    );
    expect(await read()).toMatchObject({ rows: [] });
  });

  it("uses the last sample for a transition inside the last step", async () => {
    answer(sample("Ready", "False", [3600], 3594));
    expect(await read()).toMatchObject({
      rows: [
        {
          intervals: [
            interval(0, 3594, "No data"),
            interval(3594, 3600, "Not ready"),
          ],
        },
        {},
        {},
      ],
    });
  });

  it("does not paint an earlier disabled component as ready", async () => {
    answer(sample("GatewayReady", "True", [0], -100, { reason: "Disabled" }));
    expect(await read()).toMatchObject({ rows: [] });
  });

  it("uses the selected storage contract once for a cluster with a claim", async () => {
    const selection = { section: "storage", registration: "search" };
    resources(
      {
        CamundaCluster: {
          ...cluster,
          metadata: { ...metadata, labels: { [CLAIM_LABEL]: "claim" } },
          spec: { storage: { search: "store" } },
        },
        SearchConfig: {
          kind: "SearchConfig",
          metadata: { ...metadata, name: "store" },
        },
        CamundaClusterClaim: {
          metadata,
          spec: { plugins: [selection] },
          status: { requests: [{ ...selection, name: "storage-request" }] },
        },
      },
      {
        PluginSection: [
          {
            metadata: { name: "storage" },
            spec: { label: "Secondary storage", slot: "secondaryStorage" },
          },
        ],
        PluginRequest: [
          {
            kind: "PluginRequest",
            metadata: { ...metadata, name: "storage-request" },
            spec: {
              registration: "search",
              claimRef: { name: "claim", kind: "CamundaClusterClaim" },
            },
          },
        ],
      },
    );
    const fetch = answer(
      sample("Ready", "True", [0], -10, {
        kind: "SearchConfig",
        id: "team-a/store",
        name: "store",
      }),
    );
    expect(await read()).toMatchObject({
      rows: [{}, {}, {}, { label: "Secondary storage" }],
    });
    expect(
      new URL(fetch.mock.calls[0][0]).searchParams.get("query"),
    ).not.toContain("storage-request");
  });

  it.each([
    ["database", "DatabaseConfig"],
    ["search", "SearchConfig"],
  ])(
    "follows %s storage, the preset topology and the attached Optimize",
    async (key, kind) => {
      const attachment = { ...metadata, name: "reports" };
      resources(
        {
          CamundaCluster: {
            ...cluster,
            spec: { presetRef: "large", storage: { [key]: "store" } },
          },
          CamundaClusterPreset: {
            spec: {
              cluster: {
                gateway: { mode: "Embedded" },
                connectors: { enabled: true },
              },
            },
          },
          DatabaseConfig: postgres.DatabaseConfig,
          DatabaseServerConfig: postgres.DatabaseServerConfig,
          SearchConfig: {
            kind: "SearchConfig",
            metadata: { ...metadata, name: "store" },
          },
        },
        {
          CamundaOptimize: [
            { metadata, spec: { clusterRef: { name: "other" } } },
            {
              kind: "CamundaOptimize",
              metadata: attachment,
              spec: { clusterRef: { name: "orders" } },
            },
          ],
        },
      );
      const fetch = answer(
        sample("Ready", "True", [0], -10, server),
        sample("Ready", "True", [0], -10, {
          kind,
          name: "store",
          id: "team-a/store",
        }),
        sample("Ready", "False", [0], -10, {
          kind: "CamundaOptimize",
          name: "reports",
          id: "team-a/reports",
        }),
      );
      const result = await read();
      expect(get).toHaveBeenCalledWith(kind, "team-a", "store");
      if (key === "search") {
        expect(get).not.toHaveBeenCalledWith(
          "DatabaseServerConfig",
          "team-a",
          "pg",
        );
        expect(
          new URL(fetch.mock.calls[0][0]).searchParams.get("query"),
        ).not.toContain("DatabaseServerConfig");
      }
      expect(list).toHaveBeenCalledWith("CamundaOptimize", {
        namespace: "team-a",
      });
      expect(
        new URL(fetch.mock.calls[0][0]).searchParams.get("query"),
      ).toContain('id="team-a/reports"');
      expect(result).toMatchObject({
        rows: [
          { label: "Cluster" },
          { label: "Brokers" },
          { label: "Connectors" },
          {
            label: "Optimize",
            intervals: [
              interval(0, 30, "Not ready"),
              interval(30, 3600, "No data"),
            ],
          },
          {
            label: "Secondary storage",
            intervals: [
              interval(0, 30, "Ready"),
              interval(30, 3600, "No data"),
            ],
          },
        ],
      });
    },
  );

  describe("PostgreSQL secondary storage", () => {
    beforeEach(() => resources(postgres));

    async function storageIntervals() {
      const history = await read();
      if (history?.prometheus !== "answered")
        throw new Error("Missing history");
      expect(history.rows.map((r) => r.label)).toEqual([
        "Cluster",
        "Brokers",
        "Gateway",
        "Secondary storage",
      ]);
      return history.rows[3].intervals;
    }

    it("shows a connection failure and recovery while the database config stays ready", async () => {
      const fetch = answer(
        sample("Ready", "True", [0, 30, 60, 90], -60, database),
        sample("Ready", "True", [0], -60, server),
        sample("Ready", "False", [30, 60], 12, {
          ...server,
          reason: "ConnectionFailed",
        }),
        sample("Ready", "True", [90], 76, server),
      );
      expect(await storageIntervals()).toEqual([
        interval(0, 12, "Ready"),
        interval(12, 76, "Not ready"),
        interval(76, 120, "Ready"),
        interval(120, 3600, "No data"),
      ]);
      expect(get).toHaveBeenCalledWith("DatabaseServerConfig", "team-a", "pg");
      expect(fetch).toHaveBeenCalledTimes(1);
      const query = new URL(fetch.mock.calls[0][0]).searchParams.get("query");
      for (const { kind, id } of [database, server]) {
        expect(query).toContain(`kind="${kind}"`);
        expect(query).toContain(`id="${id}",condition=~"Ready"`);
      }
    });

    it("keeps contract, connection and suspension boundaries within a sample step", async () => {
      answer(
        sample("Ready", "False", [0], -60, {
          ...database,
          reason: "MissingSecret",
        }),
        sample("Ready", "True", [30], 8, database),
        sample("Ready", "False", [60], 55, database),
        sample("Ready", "True", [0], -60, server),
        sample("Ready", "False", [30], 14, server),
        sample("Ready", "True", [60], 48, server),
        sample("Ready", "True", [0]),
        sample("Ready", "False", [30], 20, { reason: "Suspending" }),
        sample("Ready", "True", [60], 39),
      );
      expect(await storageIntervals()).toEqual([
        interval(0, 8, "Not ready"),
        interval(8, 14, "Ready"),
        interval(14, 20, "Not ready"),
        interval(20, 39, "Suspended"),
        interval(39, 48, "Not ready"),
        interval(48, 55, "Ready"),
        interval(55, 90, "Not ready"),
        interval(90, 3600, "No data"),
      ]);
    });

    it.each([
      [database, server],
      [server, database],
    ])(
      "retains failures but requires both signals when %o is missing or unknown",
      async (missing, other) => {
        answer(
          sample("Ready", "True", [0, 30], -60, other),
          sample("Ready", "False", [60, 90], 45, other),
          sample("Ready", "Unknown", [30, 60], -60, missing),
        );
        expect(await storageIntervals()).toEqual([
          interval(0, 45, "No data"),
          interval(45, 120, "Not ready"),
          interval(120, 3600, "No data"),
        ]);
      },
    );

    it.each([
      [database, server],
      [server, database],
    ])(
      "checks the identity, creation time and replica conflicts of %o independently",
      async (subject, other) => {
        resources({
          ...postgres,
          [subject.kind]: {
            ...postgres[subject.kind],
            metadata: {
              ...metadata,
              name: subject.name,
              creationTimestamp: new Date(start).toISOString(),
            },
          },
        });
        answer(
          sample("Ready", "True", [0, 30, 60], -60, other),
          sample("Ready", "False", [0], -10, subject),
          sample("Ready", "False", [0], 0, { ...subject, id: "team-b/wrong" }),
          sample("Ready", "True", [30], 8, subject),
          sample("Ready", "False", [30], 8, subject),
          sample("Ready", "True", [60], 46, subject),
        );
        expect(await storageIntervals()).toEqual([
          interval(0, 46, "No data"),
          interval(46, 90, "Ready"),
          interval(90, 3600, "No data"),
        ]);
      },
    );

    it("requires a live server config even if Prometheus still has a series for it", async () => {
      resources({ ...postgres, DatabaseServerConfig: undefined });
      answer(
        sample("Ready", "True", [0], -60, database),
        sample("Ready", "False", [30], 16, database),
        sample("Ready", "True", [0, 30], -60, server),
      );
      expect(await storageIntervals()).toEqual([
        interval(0, 16, "No data"),
        interval(16, 60, "Not ready"),
        interval(60, 3600, "No data"),
      ]);
    });
  });

  it("keeps the query scoped and short for all 32 selections of a claim", async () => {
    const requests = Array.from({ length: 32 }, (_, i) => ({
      section: "access",
      registration: `gateway-${i}`,
      name: `orders.endpoint-${i}`,
    }));
    resources(
      {
        CamundaCluster: {
          ...cluster,
          metadata: { ...metadata, labels: { [CLAIM_LABEL]: "claim" } },
        },
        CamundaClusterClaim: {
          metadata,
          spec: { plugins: requests },
          status: { requests },
        },
      },
      {
        PluginSection: [
          {
            metadata: { name: "access" },
            spec: { label: "Access", selection: "Many" },
          },
        ],
        PluginRequest: requests.map(({ name, registration }) => ({
          kind: "PluginRequest",
          metadata: { ...metadata, name },
          spec: {
            registration,
            claimRef: { name: "claim", kind: "CamundaClusterClaim" },
          },
        })),
      },
    );
    const fetch = answer(
      sample("Ready", "False", [0], -10, {
        kind: "PluginRequest",
        id: "team-a/orders.endpoint-1",
        name: "orders.endpoint-1",
      }),
      sample("Ready", "True", [0], -10, {
        kind: "PluginRequest",
        id: "team-a/orders.endpoint-0",
        name: "orders.endpoint-0",
      }),
    );
    const history = await read();
    if (history?.prometheus !== "answered") throw new Error("Missing history");
    expect(history.rows).toHaveLength(35);
    const labels = history.rows.slice(3).map((row) => row.label);
    expect(new Set(labels).size).toBe(32);
    expect(labels[0]).toBe("Access (gateway-0)");
    expect(labels[1]).toBe("Access (gateway-1)");
    expect(history.rows[3].intervals[0].state).toBe("Ready");
    expect(history.rows[4].intervals[0].state).toBe("Not ready");
    const url = new URL(fetch.mock.calls[0][0]);
    expect(url.href.length).toBeLessThan(8192);
    expect(url.searchParams.get("query")).toContain("orders[.]endpoint-31");
  });
});
