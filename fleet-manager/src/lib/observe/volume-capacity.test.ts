import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { GET } from "@/app/api/metrics/route";
import type { KindName } from "@/lib/k8s/kinds";
import { componentMetrics, requestMetrics } from "./metrics";

const objects = vi.hoisted(() => ({}) as Partial<Record<KindName, unknown[]>>);
let stale: KindName | undefined;
vi.mock("@/lib/k8s/cache", () => ({
  defaultCache: () => ({
    objects: async (kind: KindName) => {
      if (kind === stale) throw new Error("watch is stale");
      return (objects[kind] ?? []).map((object) => ({
        kind,
        ...(object as object),
      }));
    },
  }),
}));
vi.mock("@/lib/settings", () => ({
  getSettings: async () => ({ "prometheus.url": url }),
}));

const now = 1700000000000;
const namespace = "team-a";
const queries: string[] = [];
let url: string;
const cluster = (name: string, storage: object) => ({
  metadata: { namespace, name, labels: { "fleet.camunda.io/claim": name } },
  spec: { storage },
});

function claim(name: string, created = 0, ns = namespace) {
  return {
    metadata: {
      name,
      namespace: ns,
      creationTimestamp: new Date(created).toISOString(),
    },
  };
}

function pod(
  name: string,
  labels: Record<string, string>,
  ...claims: string[]
) {
  return {
    metadata: { namespace, name, labels },
    spec: {
      containers: [
        {
          name: "server",
          volumeMounts: claims.map((name) => ({ name, mountPath: "/" + name })),
        },
      ],
      volumes: [
        ...claims.map((claimName) => ({
          name: claimName,
          persistentVolumeClaim: { claimName },
        })),
        { name: "unused", persistentVolumeClaim: { claimName: "unused" } },
        { name: "settings", configMap: { name: "settings" } },
      ],
    },
  };
}

function published(
  name: string,
  kind: string,
  server: string,
  uid = "server-id",
) {
  return {
    metadata: {
      namespace,
      name,
      ownerReferences: [
        {
          apiVersion: "core.camunda.io/v1",
          kind,
          name: server,
          uid,
          controller: true,
        },
      ],
    },
    spec: {},
  };
}

function matrix(name: string, ...values: [number, string][]) {
  return Response.json({
    status: "success",
    data: {
      resultType: "matrix",
      result: [{ metric: { persistentvolumeclaim: name }, values }],
    },
  });
}

const brokers = {
  "camunda.io/cluster": "orders",
  "camunda.io/component": "zeebe",
};
const search = {
  "camunda.io/search-server": "es",
  "camunda.io/component": "elasticsearch",
};
const database = {
  "cnpg.io/cluster": "pg",
  "camunda.io/database-server": "pg",
  "camunda.io/component": "postgres",
};

beforeEach(() => {
  stale = undefined;
  url = "http://prometheus:9090";
  queries.length = 0;
  objects.CamundaCluster = [cluster("orders", { search: "contract" })];
  objects.SearchConfig = [published("contract", "SearchServer", "es")];
  objects.SearchServer = [
    {
      metadata: { namespace, name: "es", uid: "server-id" },
      spec: { searchConfig: "contract", class: "eck" },
    },
  ];
  objects.Pod = [pod("es-0", search, "data.es")];
  objects.PersistentVolumeClaim = [
    "data.es",
    "data",
    "wal",
    "tablespace",
    "replacement",
    "old",
    "new",
    "other",
    "unused",
    "exporter",
    "other-cluster",
    "other-namespace",
  ].map((name) => claim(name));
  vi.stubGlobal("fetch", async (input: URL) => {
    const query = input.searchParams.get("query")!;
    queries.push(query);
    if (query.includes("used_bytes"))
      return matrix("data.es", [now / 1000, "81"]);
    if (query.includes("available_bytes"))
      return matrix("data.es", [now / 1000, "16"]);
    if (query.includes("capacity_bytes"))
      return matrix("data.es", [now / 1000, "100"]);
    return Response.json({
      status: "success",
      data: { resultType: "matrix", result: [] },
    });
  });
});

afterEach(() => {
  for (const key of Object.keys(objects)) delete objects[key as KindName];
  vi.unstubAllGlobals();
});

describe("Volume capacity", () => {
  it("reads only the mounted claims of brokers of this cluster and namespace", async () => {
    const other = pod("orders-zeebe-0", brokers, "other-namespace");
    objects.Pod = [
      pod("orders-zeebe-0", brokers, "data.es"),
      pod("orders-zeebe-1", brokers, "data.es"),
      pod(
        "orders-zeebe-00",
        { ...brokers, "camunda.io/cluster": "orders-2" },
        "other-cluster",
      ),
      { ...other, metadata: { ...other.metadata, namespace: "team-b" } },
    ];
    const result = await componentMetrics(
      namespace,
      "orders",
      "zeebe",
      "6h",
      now,
    );
    expect(result).toMatchObject({
      volumeCapacity: {
        backend: "Brokers",
        window: { start: now - 21600000, end: now, stepSeconds: 120 },
        volumes: [
          {
            name: "data.es",
            used: [[now, 81]],
            free: [[now, 16]],
            capacity: 100,
          },
        ],
      },
    });
    const volumeQueries = queries.filter((q) =>
      q.includes("kubelet_volume_stats_"),
    );
    expect(volumeQueries).toHaveLength(3);
    for (const query of volumeQueries) {
      expect(query).toContain(
        'namespace="team-a", exported_namespace="", persistentvolumeclaim=~"data[.]es"',
      );
      expect(query).toContain(
        '{exported_namespace="team-a", persistentvolumeclaim=~"data[.]es"}',
      );
      const aggregate = query.includes("available_bytes") ? "min" : "max";
      expect(query).toContain(aggregate + " by (persistentvolumeclaim)");
    }
  });

  it("excludes old broker mounts after a cluster is recreated with the same name", async () => {
    objects.CamundaCluster = [
      {
        ...cluster("orders", {}),
        metadata: { name: "orders", namespace, uid: "current" },
      },
    ];
    objects.Pod = [
      pod(
        "orders-zeebe-0",
        { ...brokers, "camunda.io/cluster-uid": "previous" },
        "old",
      ),
      pod(
        "orders-zeebe-1",
        { ...brokers, "camunda.io/cluster-uid": "current" },
        "new",
      ),
    ];
    expect(
      await componentMetrics(namespace, "orders", "zeebe", "1h", now),
    ).toMatchObject({
      volumeCapacity: { volumes: [{ name: "new" }] },
    });
    expect(queries.join(" ")).not.toContain("old");
  });

  it("cuts history at the creation of a replacement claim and keeps a retained claim's history", async () => {
    const start = now - 86400000;
    const created = now - 300000;
    objects.Pod = [pod("orders-zeebe-0", brokers, "data", "retained", "gone")];
    objects.PersistentVolumeClaim = [
      claim("data", created),
      claim("data", start, "team-b"),
      claim("retained", start),
    ];
    vi.stubGlobal("fetch", async (input: URL) => {
      const query = input.searchParams.get("query")!;
      if (!query.includes("kubelet_volume_stats_")) return matrix("unrelated");
      queries.push(query);
      return Response.json({
        status: "success",
        data: {
          resultType: "matrix",
          result: ["data", "retained"].map((name) => ({
            metric: { persistentvolumeclaim: name },
            values: [
              [start / 1000, "90"],
              [created / 1000, "5"],
              [now / 1000, "10"],
            ],
          })),
        },
      });
    });
    const recent = [
      [created, 5],
      [now, 10],
    ];
    const full = [[start, 90], ...recent];
    expect(
      await componentMetrics(namespace, "orders", "zeebe", "24h", now),
    ).toMatchObject({
      volumeCapacity: {
        volumes: [
          { name: "data", used: recent, free: recent },
          { name: "retained", used: full, free: full },
        ],
      },
    });
    expect(queries.join(" ")).not.toContain("gone");
    expect(queries).toHaveLength(3);
    for (const stat of ["used", "available", "capacity"]) {
      const metric = `kubelet_volume_stats_${stat}_bytes`;
      const query = queries.find((q) => q.includes(metric));
      expect(query).toContain(`and ((timestamp(${metric}{namespace="team-a"`);
      expect(query).toContain(
        `or timestamp(${metric}{exported_namespace="team-a"`,
      );
      expect(query).toContain(">= on(persistentvolumeclaim) group_left()");
      expect(query).toContain(
        `label_replace(vector(${created / 1000}), "persistentvolumeclaim", "data", "", "")`,
      );
      expect(query).toContain(
        `label_replace(vector(${start / 1000}), "persistentvolumeclaim", "retained", "", "")`,
      );
    }
  });

  it("uses three requests with short URLs even for many mounted claims", async () => {
    const names = Array.from(
      { length: 50 },
      (_, i) => `data-orders-zeebe-${i}`,
    );
    objects.Pod = names.map((name, i) =>
      pod(`orders-zeebe-${i}`, brokers, name),
    );
    objects.PersistentVolumeClaim = names.map((name) =>
      claim(name, now - 3600000),
    );
    const urls: URL[] = [];
    vi.stubGlobal("fetch", async (input: URL, init: RequestInit) => {
      const params =
        init.body instanceof URLSearchParams ? init.body : input.searchParams;
      const query = params.get("query")!;
      if (query.includes("kubelet_volume_stats_")) {
        urls.push(input);
        queries.push(query);
      }
      return matrix(names[0]);
    });
    await componentMetrics(namespace, "orders", "zeebe", "1h", now);
    expect(urls).toHaveLength(3);
    for (const input of urls) expect(input.href.length).toBeLessThan(8000);
    for (const query of queries) {
      expect(query).toContain(names[49]);
      expect(query).toContain("timestamp(");
    }
  });

  it("keeps broker charts without querying claims when the claim watch is stale", async () => {
    objects.Pod = [pod("orders-zeebe-0", brokers, "data")];
    stale = "PersistentVolumeClaim";
    expect(
      await componentMetrics(namespace, "orders", "zeebe", "1h", now),
    ).toMatchObject({
      prometheus: "answered",
      volumeCapacity: "unread",
    });
    expect(queries).toHaveLength(2);
    expect(queries.join(" ")).not.toContain("kubelet_volume_stats_");
  });

  it("resolves the search server through its contract and excludes exporter and unrelated server pods", async () => {
    objects.Pod!.push(
      pod(
        "es-exporter",
        { ...search, "camunda.io/component": "elasticsearch-exporter" },
        "exporter",
      ),
      pod("es-1-0", { ...search, "camunda.io/search-server": "es-1" }, "other"),
    );
    const response = await GET(
      new Request(
        "http://localhost/api/metrics?namespace=team-a&cluster=orders&component=storage&range=24h&claim=other&query=arbitrary",
      ),
    );
    expect(response.status).toBe(200);
    expect(await response.json()).toMatchObject({
      metrics: {
        volumeCapacity: {
          backend: "Elasticsearch",
          shared: false,
          window: { stepSeconds: 300 },
          volumes: [{ name: "data.es" }],
        },
      },
    });
    expect(queries.join(" ")).not.toMatch(/exporter|other|arbitrary/);
  });

  function postgres() {
    objects.CamundaCluster = [cluster("orders", { database: "db" })];
    objects.DatabaseConfig = ["db", "payments"].map((name) => ({
      metadata: { namespace, name },
      spec: { serverRef: "contract", databaseName: name },
    }));
    objects.DatabaseServerConfig = [
      {
        ...published("contract", "DatabaseServer", "pg"),
        spec: { host: "pg-rw.team-a.svc" },
      },
    ];
    objects.DatabaseServer = [
      {
        metadata: { namespace, name: "pg", uid: "server-id" },
        spec: { databaseServerConfig: "contract", class: "cloudnative-pg" },
      },
    ];
    objects.Pod = [
      pod("pg-1", database, "data", "wal", "tablespace"),
      pod("pg-2", database, "tablespace"),
      pod(
        "pg-1-old",
        { ...database, "camunda.io/database-server": "pg-1" },
        "other",
      ),
    ];
  }

  it("counts data, WAL and tablespace claims once across instances on a shared PostgreSQL server", async () => {
    postgres();
    vi.stubGlobal("fetch", async (input: URL) => {
      const query = input.searchParams.get("query")!;
      const free = query.includes("available_bytes");
      const size = query.includes("capacity_bytes");
      const readings = free
        ? { wal: 0, tablespace: 6, data: 48 }
        : size
          ? { tablespace: 20, data: 100, wal: 10 }
          : { data: 50, wal: 9, tablespace: 14 };
      return Response.json({
        status: "success",
        data: {
          resultType: "matrix",
          result: Object.entries(readings).map(([name, value]) => ({
            metric: { persistentvolumeclaim: name },
            values: [[now / 1000, String(value)]],
          })),
        },
      });
    });
    expect(
      await componentMetrics(namespace, "orders", "storage", "1h", now),
    ).toMatchObject({
      volumeCapacity: {
        backend: "PostgreSQL",
        shared: true,
        window: { stepSeconds: 30 },
        volumes: [
          { name: "data", used: [[now, 50]], free: [[now, 48]], capacity: 100 },
          {
            name: "tablespace",
            used: [[now, 14]],
            free: [[now, 6]],
            capacity: 20,
          },
          { name: "wal", used: [[now, 9]], free: [[now, 0]], capacity: 10 },
        ],
      },
    });
  });

  it("uses only the PostgreSQL cluster serving the published host during recovery", async () => {
    postgres();
    objects.Pod!.push(
      pod(
        "pg-r1-1",
        { ...database, "cnpg.io/cluster": "pg-r1" },
        "replacement",
      ),
    );
    const read = () =>
      componentMetrics(namespace, "orders", "storage", "1h", now);
    expect(await read()).toMatchObject({
      volumeCapacity: {
        volumes: [{ name: "data" }, { name: "tablespace" }, { name: "wal" }],
      },
    });
    objects.DatabaseServerConfig = [
      {
        ...published("contract", "DatabaseServer", "pg"),
        spec: { host: "pg-r1-rw.team-a.svc" },
      },
    ];
    expect(await read()).toMatchObject({
      volumeCapacity: { volumes: [{ name: "replacement" }] },
    });
    objects.DatabaseServerConfig = [
      {
        ...published("contract", "DatabaseServer", "pg"),
        spec: { host: "pg-rw.team-b.svc" },
      },
    ];
    expect(await read()).not.toHaveProperty("volumeCapacity");
  });

  function probedPostgres() {
    postgres();
    objects.DatabaseServerConfig = [
      {
        ...published("contract", "DatabaseServer", "pg"),
        spec: {
          host: "pg-rw.team-a.svc",
          port: 5432,
          adminCredentialsSecretRef: {
            name: "login",
            usernameKey: "user",
            passwordKey: "password",
          },
        },
        status: {
          systemIdentifier: "123",
          probedAt: "2026-01-01T00:00:00Z",
          probedEndpoint: "pg-rw.team-a.svc:5432",
          probedSecretName: "login",
          probedSecretKeys: "user/password",
        },
      },
    ];
  }

  it.each(["payments", "db"])(
    "recognises hand-created contracts for %s on a shared server after a successful probe",
    async (databaseName) => {
      probedPostgres();
      objects.CamundaCluster!.push(
        cluster("payments", { database: "payments" }),
      );
      objects.DatabaseConfig![1] = {
        metadata: { namespace, name: "payments" },
        spec: { serverRef: "contract", databaseName },
      };
      expect(
        await componentMetrics(namespace, "orders", "storage", "1h", now),
      ).toMatchObject({
        volumeCapacity: { shared: true },
      });
    },
  );

  it("distinguishes renamed contracts from another database on the same PostgreSQL instance", async () => {
    probedPostgres();
    objects.DatabaseConfig = ["db", "old"].map((name) => ({
      metadata: { namespace, name },
      spec: { serverRef: "contract", databaseName: "orders" },
    }));
    const placed = (name: string, ns: string, id: string) => ({
      metadata: { namespace: ns, name },
      spec: { databaseName: name },
      status: {
        collisionKey: id + "/" + name,
        conditions: [{ type: "Ready", status: "True" }],
      },
    });
    objects.Database = [
      placed("orders", namespace, "123"),
      placed("other", "team-b", "456"),
    ];
    const read = () =>
      componentMetrics(namespace, "orders", "storage", "1h", now);
    expect
      .soft(await read())
      .toMatchObject({ volumeCapacity: { shared: false } });
    objects.DatabaseConfig.pop();
    objects.Database.push(placed("payments", "team-b", "123"));
    expect(await read()).toMatchObject({
      volumeCapacity: {
        shared: true,
        volumes: [{ name: "data" }, { name: "tablespace" }, { name: "wal" }],
      },
    });
  });

  it("detects one placed database alongside a manual database on the same instance", async () => {
    probedPostgres();
    objects.DatabaseConfig!.pop();
    objects.Database = [
      {
        metadata: { namespace: "team-b", name: "payments" },
        spec: { databaseName: "payments" },
        status: {
          collisionKey: "123/payments",
          conditions: [{ type: "Ready", status: "True" }],
        },
      },
    ];
    expect(
      await componentMetrics(namespace, "orders", "storage", "1h", now),
    ).toMatchObject({
      volumeCapacity: { shared: true },
    });
  });

  it("identifies manual contracts on the same probed instance across namespaces", async () => {
    probedPostgres();
    objects.DatabaseConfig![1] = {
      metadata: { namespace: "team-b", name: "payments" },
      spec: { serverRef: "alias", databaseName: "payments" },
    };
    const alias = {
      ...(objects.DatabaseServerConfig![0] as object),
      metadata: { namespace: "team-b", name: "alias" },
    };
    objects.DatabaseServerConfig!.push(alias);
    const read = () =>
      componentMetrics(namespace, "orders", "storage", "1h", now);
    expect
      .soft(await read())
      .toMatchObject({ volumeCapacity: { shared: true } });
    objects.DatabaseServerConfig![1] = {
      ...alias,
      status: { systemIdentifier: "123" },
    };
    expect(await read()).toMatchObject({ volumeCapacity: { shared: false } });
  });

  it("keeps request charts when the section watch is stale", async () => {
    stale = "PluginSection";
    objects.PluginRequest = [
      {
        metadata: { namespace, name: "backup" },
        spec: {
          registration: "backup",
          section: "bucket",
          claimRef: { kind: "CamundaClusterClaim", name: "orders" },
          target: { kind: "CamundaCluster", name: "orders" },
        },
        status: { podSelector: { matchLabels: search } },
      },
    ];
    vi.stubGlobal("fetch", async () =>
      Response.json({
        status: "success",
        data: {
          resultType: "matrix",
          result: [{ metric: { pod: "es-0" }, values: [[now / 1000, "1"]] }],
        },
      }),
    );
    expect(await requestMetrics(namespace, "backup", "1h", now)).toMatchObject({
      prometheus: "answered",
      charts: [{ label: "CPU" }, { label: "Memory" }],
    });
    objects.PluginRequest[0] = {
      ...(objects.PluginRequest[0] as object),
      status: {},
    };
    objects.PluginRegistration = [
      {
        metadata: { name: "backup" },
        spec: {
          label: "Backup",
          metricQueries: [
            { label: "Bad", query: "{{ if .namespace }}x{{ end }}" },
          ],
        },
      },
    ];
    expect(await requestMetrics(namespace, "backup", "1h", now)).toMatchObject({
      errors: [
        {
          label: "Bad",
          declaredBy: "Backup",
          error: expect.stringContaining("if"),
        },
      ],
    });
  });

  function selectStorage() {
    objects.PluginRequest = [
      {
        metadata: { namespace, name: "selection" },
        spec: {
          registration: "existing",
          section: "store",
          claimRef: { kind: "CamundaClusterClaim", name: "orders" },
          target: { kind: "CamundaCluster", name: "orders" },
        },
      },
    ];
    objects.PluginSection = [
      { metadata: { name: "store" }, spec: { slot: "secondaryStorage" } },
    ];
  }

  it.each(["SearchServer", "DatabaseServer"] as const)(
    "omits capacity for external storage even if the %s watch is stale",
    async (kind) => {
      selectStorage();
      const external = { metadata: { namespace, name: "contract" } };
      if (kind === "SearchServer") {
        objects.SearchConfig = [external];
      } else {
        postgres();
        objects.DatabaseServerConfig = [external];
      }
      stale = kind;
      expect(
        await requestMetrics(namespace, "selection", "1h", now),
      ).not.toHaveProperty("volumeCapacity");
      expect(queries).toEqual([]);
    },
  );

  it("reports a storage read failure even when a request has no other metrics", async () => {
    postgres();
    stale = "DatabaseServerConfig";
    selectStorage();
    expect(
      await requestMetrics(namespace, "selection", "1h", now),
    ).toMatchObject({
      volumeCapacity: "unread",
    });
    expect(queries).toEqual([]);
    objects.PluginRequest![0] = {
      ...(objects.PluginRequest![0] as object),
      status: { podSelector: { matchLabels: database } },
    };
    vi.stubGlobal("fetch", async () => new Response("", { status: 503 }));
    expect(
      await requestMetrics(namespace, "selection", "1h", now),
    ).toMatchObject({
      prometheus: "unavailable",
      volumeCapacity: "unread",
    });
  });

  it.each(["StorageAlreadyAttached", "WaitingForHandover"])(
    "does not count a cluster blocked by %s as sharing storage",
    async (reason) => {
      const blocked = {
        ...cluster("other", { search: "contract" }),
        status: { conditions: [{ type: "Ready", status: "False", reason }] },
      };
      objects.CamundaCluster!.push(blocked);
      expect(
        await componentMetrics(namespace, "orders", "storage", "1h", now),
      ).toMatchObject({ volumeCapacity: { shared: false } });
      expect(
        await componentMetrics(namespace, "other", "storage", "1h", now),
      ).not.toHaveProperty("volumeCapacity");
      probedPostgres();
      objects.DatabaseConfig![1] = {
        metadata: { namespace, name: "alias" },
        spec: { serverRef: "contract", databaseName: "db" },
      };
      objects.CamundaCluster!.push({
        ...blocked,
        spec: { storage: { database: "alias" } },
      });
      expect(
        await componentMetrics(namespace, "orders", "storage", "1h", now),
      ).toMatchObject({ volumeCapacity: { shared: false } });
    },
  );

  it("reports failed usage queries when only the size of the volume is available", async () => {
    vi.stubGlobal("fetch", async (input: URL) =>
      input.searchParams.get("query")?.includes("capacity_bytes")
        ? matrix("data.es", [now / 1000, "100"])
        : new Response("", { status: 503 }),
    );
    expect(
      await componentMetrics(namespace, "orders", "storage", "1h", now),
    ).toMatchObject({
      prometheus: "answered",
      charts: [],
      volumeCapacity: "unavailable",
    });
  });

  it("uses the live cluster behind a secondary storage selection and identifies other users of its server", async () => {
    objects.CamundaCluster!.push(cluster("other", { search: "contract" }));
    selectStorage();
    expect(
      await requestMetrics(namespace, "selection", "1h", now),
    ).toMatchObject({
      volumeCapacity: {
        backend: "Elasticsearch",
        shared: true,
        volumes: [{ name: "data.es" }],
      },
    });
    objects.CamundaCluster = [
      {
        ...cluster("orders", { search: "contract" }),
        metadata: { name: "orders", namespace },
      },
    ];
    expect(
      await requestMetrics(namespace, "selection", "1h", now),
    ).not.toHaveProperty("volumeCapacity");
    objects.CamundaCluster = [cluster("orders", { search: "contract" })];
    objects.PluginSection = [
      { metadata: { name: "store" }, spec: { slot: "backupStorage" } },
    ];
    expect(
      await requestMetrics(namespace, "selection", "1h", now),
    ).not.toHaveProperty("volumeCapacity");
  });

  it.each([
    ["an external contract", { metadata: { namespace, name: "contract" } }],
    [
      "a different controller kind",
      published("contract", "DatabaseServer", "es"),
    ],
    ["a replaced server", published("contract", "SearchServer", "es", "old")],
    ["another server", published("contract", "SearchServer", "other")],
  ])("omits capacity for %s", async (_, contract) => {
    objects.SearchConfig = [contract];
    expect(
      await componentMetrics(namespace, "orders", "storage", "1h", now),
    ).not.toHaveProperty("volumeCapacity");
    expect(queries).toEqual([]);
  });

  it("shows failed volume queries alongside other available broker metrics", async () => {
    objects.Pod = [pod("orders-zeebe-0", brokers, "data")];
    vi.stubGlobal("fetch", async (input: URL) =>
      input.searchParams.get("query")?.includes("kubelet_volume_stats_")
        ? new Response("", { status: 503 })
        : Response.json({
            status: "success",
            data: {
              resultType: "matrix",
              result: [
                {
                  metric: { pod: "orders-zeebe-0" },
                  values: [[now / 1000, "1"]],
                },
              ],
            },
          }),
    );
    expect(
      await componentMetrics(namespace, "orders", "zeebe", "1h", now),
    ).toMatchObject({
      prometheus: "answered",
      charts: [{ label: "CPU" }, { label: "Memory" }],
      volumeCapacity: "unavailable",
    });
  });

  it("omits a server without pods and never queries an empty claim pattern", async () => {
    objects.Pod = [];
    expect(
      await componentMetrics(namespace, "orders", "storage", "1h", now),
    ).not.toHaveProperty("volumeCapacity");
    expect(queries).toEqual([]);
  });

  it.each(["used", "available", "capacity"])(
    "shows a failed %s query even when the remaining series are empty",
    async (stat) => {
      vi.stubGlobal("fetch", async (input: URL) =>
        input.searchParams.get("query")?.includes(stat + "_bytes")
          ? new Response("", { status: 503 })
          : matrix("data.es"),
      );
      expect(
        await componentMetrics(namespace, "orders", "storage", "1h", now),
      ).toMatchObject({
        volumeCapacity: {
          failed: [stat],
          volumes: [{ name: "data.es", used: [], free: [] }],
        },
      });
    },
  );

  it("keeps earlier samples and missing readings separate from a real zero", async () => {
    vi.stubGlobal("fetch", async (input: URL) => {
      const query = input.searchParams.get("query")!;
      if (query.includes("used_bytes"))
        return matrix("data.es", [now / 1000 - 60, "17"], [now / 1000, "NaN"]);
      if (query.includes("available_bytes"))
        return matrix("data.es", [now / 1000, "0"]);
      return new Response("", { status: 503 });
    });
    const answer = await componentMetrics(
      namespace,
      "orders",
      "storage",
      "1h",
      now,
    );
    expect(answer).toMatchObject({
      prometheus: "answered",
      volumeCapacity: {
        volumes: [{ used: [[now - 60000, 17]], free: [[now, 0]] }],
      },
    });
  });

  it("distinguishes no URL from a failed scrape", async () => {
    url = "";
    expect(
      await componentMetrics(namespace, "orders", "storage", "1h", now),
    ).toEqual({ prometheus: "notConfigured" });
    expect(queries).toEqual([]);
    url = "http://prometheus:9090";
    vi.stubGlobal("fetch", async () => new Response("", { status: 503 }));
    expect(
      await componentMetrics(namespace, "orders", "storage", "1h", now),
    ).toEqual({ prometheus: "unavailable" });
  });
});
