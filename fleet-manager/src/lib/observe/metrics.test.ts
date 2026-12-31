import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Resource } from "@/lib/k8s/kinds";
import { get, list } from "@/lib/k8s/read";
import { requestPods } from "@/lib/observe/kube";
import { promRange } from "@/lib/observe/prometheus";
import { type Settings, getSettings } from "@/lib/settings";
import { chartsOf, componentMetrics, requestMetrics } from "./metrics";
import type { Series } from "./types";
import { podVolumes } from "./volume-capacity";

vi.mock("@/lib/k8s/read", () => ({ get: vi.fn(), list: vi.fn() }));
vi.mock("@/lib/observe/prometheus", () => ({ promRange: vi.fn() }));
vi.mock("@/lib/observe/kube", () => ({ requestPods: vi.fn() }));
vi.mock("@/lib/settings", () => ({ getSettings: vi.fn() }));

const NOW = 1_700_000_000_000;
const PROMETHEUS = {
  "prometheus.url": "http://prometheus:9090",
} as unknown as Settings;

const cluster = (version?: string) =>
  ({
    metadata: { name: "orders", namespace: "team-a" },
    status: version ? { management: { version } } : {},
  }) as unknown as Resource<"CamundaCluster">;

const broker = (n: number) =>
  ({
    metadata: { name: `orders-zeebe-${n}` },
    spec: {
      containers: [
        {
          name: "broker",
          volumeMounts: [{ name: "data", mountPath: "/data" }],
        },
      ],
      volumes: [
        {
          name: "data",
          persistentVolumeClaim: { claimName: `data-orders-zeebe-${n}` },
        },
        { name: "config", configMap: { name: "orders-zeebe" } },
      ],
    },
  }) as unknown as Resource<"Pod">;

const request = {
  metadata: {
    name: "orders-backup-storage",
    namespace: "team-a",
    generation: 1,
  },
  spec: {
    registration: "rustfs-bucket",
    claimRef: { name: "orders" },
    target: {},
  },
  status: {
    outputs: { bucket: "b-1" },
    conditions: [
      { type: "OutputsReady", status: "True", observedGeneration: 1 },
    ],
  },
} as unknown as Resource<"PluginRequest">;

const registration = {
  metadata: { name: "rustfs-bucket" },
  spec: {
    label: "Bucket on RustFS",
    metricQueries: [
      {
        label: "Requests",
        query:
          'sum(rate(rustfs_requests_total{namespace="{{ .namespace }}",pod=~"{{ .pods }}",bucket="{{ .outputs.bucket }}"}[5m]))',
        unit: "req/s",
      },
      { label: "Bad", query: "{{ if .namespace }}x{{ end }}" },
    ],
  },
} as unknown as Resource<"PluginRegistration">;

const one: Series[] = [{ name: 'pod="orders-zeebe-0"', points: [[1, 2]] }];

function objects(found: Partial<Record<string, unknown>>) {
  vi.mocked(get).mockImplementation(
    async (kind: string) => found[kind] as never,
  );
}

function lists(found: Partial<Record<string, unknown[]>>) {
  const claims = [0, 1].map((n) => ({
    metadata: {
      name: `data-orders-zeebe-${n}`,
      creationTimestamp: new Date(0).toISOString(),
    },
  }));
  const resources: typeof found = { PersistentVolumeClaim: claims, ...found };
  vi.mocked(list).mockImplementation(
    async (kind: string) => (resources[kind] ?? []) as never,
  );
}

const queries = () => vi.mocked(promRange).mock.calls.map(([q]) => q);

beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(getSettings).mockResolvedValue(PROMETHEUS);
  vi.mocked(promRange).mockResolvedValue(one);
});

describe("chartsOf", () => {
  const def = (label: string, declaredBy?: string) => ({
    label,
    query: "q",
    source: "s",
    ...(declaredBy && { declaredBy }),
  });

  it("gives one chart for each query with a series, named by the pod", () =>
    expect(chartsOf([def("CPU")], [one], [])).toEqual({
      prometheus: "answered",
      charts: [
        {
          label: "CPU",
          source: "s",
          series: [{ name: "orders-zeebe-0", points: [[1, 2]] }],
        },
      ],
      errors: [],
    }));

  it("keeps the unit and the registration that declared the query", () =>
    expect(
      chartsOf(
        [{ ...def("Requests", "Bucket on RustFS"), unit: "req/s" }],
        [one],
        [],
      ),
    ).toMatchObject({
      charts: [
        { label: "Requests", unit: "req/s", declaredBy: "Bucket on RustFS" },
      ],
    }));

  it("hides the chart of a query without a series", () =>
    expect(
      chartsOf([def("CPU"), def("Disk used")], [one, []], []),
    ).toMatchObject({
      charts: [{ label: "CPU" }],
    }));

  it("hides the chart of one query that Prometheus refused", () =>
    expect(
      chartsOf([def("CPU"), def("Memory")], [one, "unavailable"], []),
    ).toMatchObject({ prometheus: "answered", charts: [{ label: "CPU" }] }));

  it("is unavailable when Prometheus answered no query", () =>
    expect(chartsOf([def("CPU")], ["unavailable"], [])).toEqual({
      prometheus: "unavailable",
    }));

  it("answers with no charts when there is no query", () =>
    expect(chartsOf([], [], [])).toEqual({
      prometheus: "answered",
      charts: [],
      errors: [],
    }));

  it("keeps a series name with more than one label as it is", () =>
    expect(
      chartsOf(
        [def("x")],
        [[{ name: 'partition="1", pod="p"', points: [[1, 1]] }]],
        [],
      ),
    ).toMatchObject({
      charts: [{ series: [{ name: 'partition="1", pod="p"' }] }],
    }));

  it.each([
    ["no points", []],
    [
      "only values that are not numbers",
      [
        [1, Number.NaN],
        [2, Infinity],
      ],
    ],
  ] as const)("hides the chart of a query whose series have %s", (_, points) =>
    expect(
      chartsOf(
        [def("CPU")],
        [[{ name: 'pod="p"', points: [...points] as [number, number][] }]],
        [],
      ),
    ).toMatchObject({ prometheus: "answered", charts: [] }),
  );

  it("leaves out a series without a point and keeps the others", () =>
    expect(
      chartsOf(
        [def("CPU")],
        [
          [
            { name: 'pod="a"', points: [] },
            { name: 'pod="b"', points: [[1, 2]] },
          ],
        ],
        [],
      ),
    ).toMatchObject({ charts: [{ series: [{ name: "b" }] }] }));

  it("keeps the errors", () => {
    const errors = [{ label: "Bad", declaredBy: "R", error: "e" }];
    expect(chartsOf([], [], errors)).toEqual({
      prometheus: "answered",
      charts: [],
      errors,
    });
    expect(chartsOf([], [], errors, "unavailable")).toEqual({
      prometheus: "unavailable",
      errors,
    });
  });
});

describe("podVolumes", () => {
  it("lists the claims of the volumes of the pods once, sorted", () =>
    expect(podVolumes([broker(1), broker(0), broker(1)])).toEqual([
      "data-orders-zeebe-0",
      "data-orders-zeebe-1",
    ]));

  it("is empty for pods without a claim", () =>
    expect(
      podVolumes([{ metadata: { name: "p" } } as Resource<"Pod">]),
    ).toEqual([]));
});

describe("componentMetrics", () => {
  it("says Prometheus is not configured and asks it nothing without prometheus.url", async () => {
    objects({ CamundaCluster: cluster("8.9.4") });
    vi.mocked(getSettings).mockResolvedValue({} as Settings);

    expect(
      await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
    ).toEqual({ prometheus: "notConfigured" });
    expect(promRange).not.toHaveBeenCalled();
    expect(list).not.toHaveBeenCalled();
  });

  it("is undefined for a cluster that does not exist", async () => {
    objects({});

    expect(
      await componentMetrics("team-a", "gone", "zeebe", "1h", NOW),
    ).toBeUndefined();
    expect(get).toHaveBeenCalledWith("CamundaCluster", "team-a", "gone");
  });

  it("starts the broker, lag and volume queries together for the selected pods and range", async () => {
    objects({ CamundaCluster: cluster("8.9.4") });
    lists({ Pod: [broker(0), broker(1)] });
    const pending = Promise.withResolvers<Series[]>();
    vi.mocked(promRange).mockReturnValue(pending.promise);

    const result = componentMetrics("team-a", "orders", "zeebe", "6h", NOW);
    try {
      await vi.waitFor(() => expect(new Set(queries()).size).toBe(11));
    } finally {
      pending.resolve(one);
    }
    const answer = await result;

    expect(list).toHaveBeenCalledWith("Pod", {
      namespace: "team-a",
      labelSelector: "camunda.io/cluster=orders,camunda.io/component=zeebe",
    });
    expect(queries()).toHaveLength(11);
    expect(queries()).toContainEqual(
      expect.stringContaining('pod=~"orders-zeebe-0|orders-zeebe-1"'),
    );
    expect(queries()).toContainEqual(
      expect.stringContaining(
        'persistentvolumeclaim=~"data-orders-zeebe-0|data-orders-zeebe-1"',
      ),
    );
    expect(vi.mocked(promRange).mock.calls[0][1]).toEqual({
      start: NOW - 21_600_000,
      end: NOW,
      stepSeconds: 120,
    });
    expect(answer).toMatchObject({
      prometheus: "answered",
      errors: [],
      volumeCapacity: { backend: "Brokers" },
      exporterLag: { window: { stepSeconds: 120 } },
    });
  });

  it.each(["8.9.0", "8.9.31", "8.10.0", "8.10.13"])(
    "reads the five-minute mean pickup delay for each broker partition on %s",
    async (version) => {
      objects({ CamundaCluster: cluster(version) });
      lists({ Pod: [broker(1), broker(0)] });
      vi.mocked(promRange).mockImplementation(async (query) =>
        query.includes("zeebe_exporting_latency")
          ? [
              { name: 'partition="10"', points: [[NOW, 0]] },
              {
                name: 'partition="2"',
                points: [
                  [NOW - 120_000, 1],
                  [NOW, 3.5],
                ],
              },
            ]
          : one,
      );

      const answer = await componentMetrics(
        "team-a",
        "orders",
        "zeebe",
        "6h",
        NOW,
      );

      const match =
        'namespace="team-a", pod=~"orders-zeebe-0|orders-zeebe-1", partition=~"[1-9][0-9]*"';
      const window = { start: NOW - 21_600_000, end: NOW, stepSeconds: 120 };
      expect(promRange).toHaveBeenCalledWith(
        `sum by (partition, physicalTenant) (rate(zeebe_exporting_latency_seconds_sum{${match}}[5m])) / (sum by (partition, physicalTenant) (rate(zeebe_exporting_latency_seconds_count{${match}}[5m])) > 0)`,
        window,
      );
      expect(answer).toMatchObject({
        prometheus: "answered",
        exporterLag: {
          window,
          series: [
            {
              name: "Partition 2",
              points: [
                [NOW - 120_000, 1],
                [NOW, 3.5],
              ],
            },
            { name: "Partition 10", points: [[NOW, 0]] },
          ],
        },
      });
    },
  );

  it("keeps the same partition number on two physical tenants separate", async () => {
    objects({ CamundaCluster: cluster("8.10.0") });
    lists({ Pod: [broker(0)] });
    vi.mocked(promRange).mockResolvedValue([
      { name: 'partition="1", physicalTenant="default"', points: [[NOW, 1]] },
      { name: 'partition="1", physicalTenant="west"', points: [[NOW, 2]] },
    ]);
    expect(
      await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
    ).toMatchObject({
      exporterLag: {
        series: [
          { name: "Partition 1", points: [[NOW, 1]] },
          { name: "Partition 1 (west)", points: [[NOW, 2]] },
        ],
      },
    });
  });

  it.each(["8.8.9", "8.10.0-rc1", "8.11.0", undefined])(
    "does not ask for exporter lag on %s",
    async (version) => {
      objects({ CamundaCluster: cluster(version) });
      lists({ Pod: [broker(0)] });
      expect(
        await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
      ).not.toHaveProperty("exporterLag");
      expect(queries().join(" ")).not.toContain("zeebe_exporting_latency");
    },
  );

  it("keeps an idle range empty when Prometheus reports no pickups", async () => {
    objects({ CamundaCluster: cluster("8.9.4") });
    lists({ Pod: [broker(0)] });
    vi.mocked(promRange).mockResolvedValue([]);
    expect(
      await componentMetrics("team-a", "orders", "zeebe", "24h", NOW),
    ).toMatchObject({
      prometheus: "answered",
      exporterLag: {
        series: [],
        window: { start: NOW - 86_400_000, end: NOW, stepSeconds: 150 },
      },
    });
  });

  it("overlaps five-minute lag windows on the 24-hour chart without changing throughput", async () => {
    objects({ CamundaCluster: cluster("8.9.4") });
    lists({ Pod: [broker(0)] });
    await componentMetrics("team-a", "orders", "zeebe", "24h", NOW);

    const range = { start: NOW - 86_400_000, end: NOW };
    expect(promRange).toHaveBeenCalledWith(
      expect.stringContaining("zeebe_exporting_latency"),
      { ...range, stepSeconds: 150 },
    );
    expect(promRange).toHaveBeenCalledWith(
      expect.stringContaining("zeebe_stream_processor_records_total"),
      { ...range, stepSeconds: 300 },
    );
  });

  it("distinguishes a failed lag query from an idle partition", async () => {
    objects({ CamundaCluster: cluster("8.10.2") });
    lists({ Pod: [broker(0)] });
    vi.mocked(promRange).mockImplementation(async (query) =>
      query.includes("zeebe_exporting_latency") ? "unavailable" : one,
    );
    expect(
      await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
    ).toMatchObject({
      prometheus: "answered",
      exporterLag: { series: "unavailable" },
    });
  });

  it("keeps lag when only its query succeeded", async () => {
    objects({ CamundaCluster: cluster("8.10.2") });
    lists({ Pod: [broker(0)] });
    vi.mocked(promRange).mockImplementation(async (query) =>
      query.includes("zeebe_exporting_latency")
        ? [{ name: 'partition="1"', points: [[NOW, 0.02]] }]
        : "unavailable",
    );
    expect(
      await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
    ).toMatchObject({
      prometheus: "answered",
      charts: [],
      volumeCapacity: "unavailable",
      exporterLag: { series: [{ name: "Partition 1" }] },
    });
  });

  it.each([
    { available: "volume capacity alone", lag: false },
    { available: "volume capacity and lag", lag: true },
  ])(
    "keeps $available when broker throughput and pod queries fail",
    async ({ lag }) => {
      objects({ CamundaCluster: cluster("8.9.4") });
      lists({ Pod: [broker(0)] });
      vi.mocked(promRange).mockImplementation(async (query) => {
        if (lag && query.includes("zeebe_exporting_latency")) {
          return [{ name: 'partition="1"', points: [[NOW, 0.2]] }];
        }
        if (!query.includes("kubelet_volume_stats_")) return "unavailable";
        const bytes = query.includes("used_bytes")
          ? 60
          : query.includes("available_bytes")
            ? 40
            : 100;
        return [
          {
            name: 'persistentvolumeclaim="data-orders-zeebe-0"',
            points: [[NOW, bytes]],
          },
        ];
      });

      expect(
        await componentMetrics("team-a", "orders", "zeebe", "24h", NOW),
      ).toMatchObject({
        prometheus: "answered",
        charts: [],
        volumeCapacity: {
          window: { stepSeconds: 300 },
          volumes: [
            {
              name: "data-orders-zeebe-0",
              used: [[NOW, 60]],
              free: [[NOW, 40]],
              capacity: 100,
            },
          ],
        },
        exporterLag: {
          window: { stepSeconds: 150 },
          series: lag
            ? [{ name: "Partition 1", points: [[NOW, 0.2]] }]
            : "unavailable",
        },
      });
    },
  );

  it("reports an unavailable Prometheus when all broker queries fail", async () => {
    objects({ CamundaCluster: cluster("8.9.4") });
    lists({ Pod: [broker(0)] });
    vi.mocked(promRange).mockResolvedValue("unavailable");
    expect(
      await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
    ).toEqual({ prometheus: "unavailable" });
  });

  it.each([
    ["1h", 3_600_000, 30],
    ["24h", 86_400_000, 300],
  ] as const)("reads the range %s", async (range, ms, step) => {
    objects({ CamundaCluster: cluster("8.9.4") });
    lists({ Pod: [broker(0)] });

    await componentMetrics("team-a", "orders", "gateway", range, NOW);

    expect(queries().join(" ")).not.toContain("zeebe_exporting_latency");
    expect(vi.mocked(promRange).mock.calls[0][1]).toEqual({
      start: NOW - ms,
      end: NOW,
      stepSeconds: step,
    });
  });

  it("charts only the pod queries of a cluster without a version, and says so", async () => {
    objects({ CamundaCluster: cluster() });
    lists({ Pod: [broker(0)] });

    expect(
      await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
    ).toMatchObject({ hiddenForVersion: {} });
    expect(vi.mocked(promRange).mock.calls).toHaveLength(5);
  });

  it("names the version for which the Camunda queries are left out", async () => {
    objects({ CamundaCluster: cluster("8.10.0") });
    lists({ Pod: [broker(0)] });

    expect(
      await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
    ).toMatchObject({ hiddenForVersion: { version: "8.10.0" } });
  });

  it.each([
    ["the brokers of a version in range", "zeebe", "8.9.4"],
    ["a component without Camunda queries", "gateway", "8.10.0"],
  ] as const)(
    "leaves no version note for %s",
    async (_, component, version) => {
      objects({ CamundaCluster: cluster(version) });
      lists({ Pod: [broker(0)] });

      expect(
        await componentMetrics("team-a", "orders", component, "1h", NOW),
      ).not.toHaveProperty("hiddenForVersion");
    },
  );

  it.each(["8.9.4", "8.10.0"])(
    "omits charts and version warnings without broker pods on %s",
    async (version) => {
      objects({ CamundaCluster: cluster(version) });
      lists({});

      expect(
        await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
      ).toEqual({ prometheus: "answered", charts: [], errors: [] });
      expect(promRange).not.toHaveBeenCalled();
    },
  );

  it("distinguishes the default tenant from earlier samples during an upgrade", async () => {
    objects({ CamundaCluster: cluster("8.10.0") });
    lists({ Pod: [broker(0)] });
    vi.mocked(promRange).mockResolvedValue([
      { name: 'partition="1"', points: [[NOW - 30_000, 1]] },
      { name: 'partition="1", physicalTenant="default"', points: [[NOW, 2]] },
    ]);
    expect(
      await componentMetrics("team-a", "orders", "zeebe", "1h", NOW),
    ).toMatchObject({
      exporterLag: {
        series: [
          { name: "Partition 1", points: [[NOW - 30_000, 1]] },
          { name: "Partition 1 (default)", points: [[NOW, 2]] },
        ],
      },
    });
  });

  it("selects the pods of the CamundaOptimize of the cluster", async () => {
    objects({ CamundaCluster: cluster("8.9.4") });
    lists({
      CamundaOptimize: [
        {
          metadata: { name: "o", uid: "u-1" },
          spec: { clusterRef: { name: "orders" } },
        },
      ],
    });

    await componentMetrics("team-a", "orders", "optimize", "1h", NOW);

    expect(list).toHaveBeenCalledWith("CamundaOptimize", {
      namespace: "team-a",
    });
    expect(list).toHaveBeenCalledWith("Pod", {
      namespace: "team-a",
      labelSelector:
        "camunda.io/cluster=orders,camunda.io/component in (optimize-webapp,optimize-importer),camunda.io/optimize-uid=u-1",
    });
  });

  it("answers no charts for Optimize when no CamundaOptimize names the cluster", async () => {
    objects({ CamundaCluster: cluster("8.9.4") });
    lists({
      CamundaOptimize: [
        {
          metadata: { name: "o", uid: "u-1" },
          spec: { clusterRef: { name: "other" } },
        },
      ],
      Pod: [broker(0)],
    });

    expect(
      await componentMetrics("team-a", "orders", "optimize", "1h", NOW),
    ).toEqual({ prometheus: "answered", charts: [], errors: [] });
    expect(promRange).not.toHaveBeenCalled();
  });
});

describe("requestMetrics", () => {
  beforeEach(() => vi.mocked(requestPods).mockResolvedValue(["rustfs-0"]));

  it("charts the pod queries of the request pods and the queries of its registration", async () => {
    objects({ PluginRequest: request, PluginRegistration: registration });

    const answer = await requestMetrics(
      "team-a",
      "orders-backup-storage",
      "1h",
      NOW,
    );

    expect(get).toHaveBeenCalledWith(
      "PluginRequest",
      "team-a",
      "orders-backup-storage",
    );
    expect(get).toHaveBeenCalledWith(
      "PluginRegistration",
      undefined,
      "rustfs-bucket",
    );
    expect(answer).toMatchObject({
      prometheus: "answered",
      charts: [
        { label: "CPU" },
        { label: "Memory" },
        { label: "Requests", unit: "req/s", declaredBy: "Bucket on RustFS" },
      ],
    });
    expect(queries()).toContainEqual(
      expect.stringContaining('pod=~"rustfs-0",bucket="b-1"'),
    );
  });

  it("names a registration query that does not render, with its reason", async () => {
    objects({ PluginRequest: request, PluginRegistration: registration });

    expect(
      await requestMetrics("team-a", "orders-backup-storage", "1h", NOW),
    ).toMatchObject({
      errors: [
        {
          label: "Bad",
          declaredBy: "Bucket on RustFS",
          error: expect.stringContaining("if"),
        },
      ],
    });
  });

  it("names a registration without a label by its name", async () => {
    objects({
      PluginRequest: request,
      PluginRegistration: {
        ...registration,
        spec: { ...registration.spec, label: "" },
      },
    });

    expect(
      await requestMetrics("team-a", "orders-backup-storage", "1h", NOW),
    ).toMatchObject({ errors: [{ declaredBy: "rustfs-bucket" }] });
  });

  it("charts only the pod queries when the registration is gone", async () => {
    objects({ PluginRequest: request });

    expect(
      await requestMetrics("team-a", "orders-backup-storage", "1h", NOW),
    ).toEqual({
      prometheus: "answered",
      charts: [
        expect.objectContaining({ label: "CPU" }),
        expect.objectContaining({ label: "Memory" }),
      ],
      errors: [],
    });
  });

  it("says Prometheus is not configured and asks it nothing without prometheus.url", async () => {
    objects({ PluginRequest: request, PluginRegistration: registration });
    vi.mocked(getSettings).mockResolvedValue({} as Settings);

    expect(
      await requestMetrics("team-a", "orders-backup-storage", "1h", NOW),
    ).toEqual({ prometheus: "notConfigured" });
    expect(requestPods).not.toHaveBeenCalled();
    expect(promRange).not.toHaveBeenCalled();
  });

  it("is undefined for a request that does not exist", async () => {
    objects({ PluginRegistration: registration });

    expect(await requestMetrics("team-a", "gone", "1h", NOW)).toBeUndefined();
  });
});
