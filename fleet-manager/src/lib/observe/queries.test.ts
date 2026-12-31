import { describe, expect, it } from "vitest";
import { parseTemplate, render } from "@/lib/gotemplate";
import type { Resource } from "@/lib/k8s/kinds";
import {
  BACKPRESSURE_RATES,
  CAMUNDA_8_9,
  PARTITION_HEALTH,
  POD_QUERIES,
  coreMetricDefs,
  coreQueries,
  inVersionRange,
  podsPattern,
  queriesFor,
  registrationQueries,
  renderCoreQuery,
} from "./queries";
import type { QueryError } from "./types";

const CAMUNDA_SOURCE =
  "https://docs.camunda.io/docs/8.9/self-managed/operational-guides/monitoring/metrics/#available-metrics";
const KUBELET_SOURCE =
  "https://kubernetes.io/docs/reference/instrumentation/metrics/";

const registration = {
  metadata: { name: "rustfs-bucket" },
  spec: {
    metricQueries: [
      {
        label: "Requests",
        query:
          'sum(rate(rustfs_requests_total{namespace="{{ .namespace }}",pod=~"{{ .pods }}",bucket="{{ .outputs.bucket }}"}[5m]))',
        unit: "req/s",
      },
      {
        label: "Claim",
        query:
          'x{claim="{{ .claim }}",request="{{ .request }}",sa="{{ .serviceAccount }}",r="{{ .parameters.region }}"}',
      },
      { label: "Bad", query: "{{ if .namespace }}x{{ end }}" },
    ],
  },
} as unknown as Resource<"PluginRegistration">;

const request = {
  metadata: {
    name: "orders-backup-storage",
    namespace: "team-a",
    generation: 2,
  },
  spec: {
    claimRef: { name: "orders" },
    target: { serviceAccountName: "orders-camunda" },
    parameters: { region: "eu-1" },
  },
  status: {
    outputs: { bucket: "b-1" },
    conditions: [
      { type: "OutputsReady", status: "True", observedGeneration: 2 },
    ],
  },
} as unknown as Resource<"PluginRequest">;

const withOutputsReady = (condition?: object) =>
  ({
    ...request,
    status: {
      outputs: { bucket: "b-1" },
      conditions: condition ? [{ type: "OutputsReady", ...condition }] : [],
    },
  }) as unknown as Resource<"PluginRequest">;

describe("registrationQueries", () => {
  it("renders the placeholders into PromQL", () =>
    expect(
      registrationQueries(registration, request, [
        "rustfs-0",
        "rustfs-1",
      ]).slice(0, 2),
    ).toEqual([
      {
        label: "Requests",
        unit: "req/s",
        source: "rustfs-bucket",
        query:
          'sum(rate(rustfs_requests_total{namespace="team-a",pod=~"rustfs-0|rustfs-1",bucket="b-1"}[5m]))',
      },
      {
        label: "Claim",
        source: "rustfs-bucket",
        query:
          'x{claim="orders",request="orders-backup-storage",sa="orders-camunda",r="eu-1"}',
      },
    ]));

  it("returns an error that names the if construct", () => {
    const bad = registrationQueries(registration, request, [
      "p",
    ])[2] as QueryError;
    expect(bad.label).toBe("Bad");
    expect(bad.source).toBe("rustfs-bucket");
    expect(bad.error).toContain("if");
  });

  it("leaves out a .pods query when the request has no pods", () =>
    expect(
      registrationQueries(registration, request, []).map((q) => q.label),
    ).toEqual(["Claim", "Bad"]));

  it("returns an error for an output that the request does not have yet", () => {
    const pending = { ...request, status: {} } as Resource<"PluginRequest">;
    expect(registrationQueries(registration, pending, ["p"])[0]).toEqual({
      label: "Requests",
      source: "rustfs-bucket",
      error: 'output "bucket" has no value',
    });
  });

  it.each([
    ["no OutputsReady condition", undefined],
    ["OutputsReady False", { status: "False", observedGeneration: 2 }],
    [
      "OutputsReady of an older generation",
      { status: "True", observedGeneration: 1 },
    ],
  ])("does not use the outputs with %s", (_, condition) => {
    expect(
      registrationQueries(registration, withOutputsReady(condition), ["p"])[0],
    ).toEqual({
      label: "Requests",
      source: "rustfs-bucket",
      error: 'output "bucket" has no value',
    });
  });

  it("a registration without metricQueries has no queries", () =>
    expect(
      registrationQueries({ ...registration, spec: {} } as never, request, [
        "p",
      ]),
    ).toEqual([]));
});

describe("podsPattern", () => {
  it("sorts, joins, and writes a dot as [.]", () =>
    expect(podsPattern(["b-1", "a.x"])).toBe("a[.]x|b-1"));
});

describe("coreQueries", () => {
  const all = Object.values(coreQueries).flat();

  it("every core query names a metric that its query uses, and a source URL", () => {
    for (const q of all) {
      expect(q.query).toContain(q.metric);
      expect(q.source).toMatch(/^https:\/\//);
      expect(parseTemplate(q.query, "metric")).not.toHaveProperty("error");
    }
  });

  it("every core query selects the namespace, and the pods or the volumes of the pods", () => {
    for (const q of all) {
      expect(q.query).toContain('namespace="{{ .namespace }}"');
      expect(q.query).toContain(
        q.over === "volumes"
          ? 'persistentvolumeclaim=~"{{ .pods }}"'
          : 'pod=~"{{ .pods }}"',
      );
    }
  });

  it("every Camunda query has a version range and the 8.9 metrics page as its source", () => {
    for (const q of all) {
      if (q.metric.startsWith("zeebe_")) {
        expect(q.versions, q.label).toEqual(CAMUNDA_8_9);
        expect(q.source, q.label).toBe(CAMUNDA_SOURCE);
      } else {
        expect(q.versions, q.label).toBeUndefined();
      }
    }
  });

  it("every chart query gives one series for each pod, or for each volume over volumes", () => {
    for (const q of all) {
      expect(q.query, q.label).toMatch(
        q.over === "volumes"
          ? /^max by \(persistentvolumeclaim\) /
          : /^(sum|min) by \(pod\) /,
      );
    }
  });

  it("the disk query reads the kubelet volume stats of the PVCs of the pods", () => {
    const disk = POD_QUERIES.find((q) => q.label === "Disk used")!;
    expect(disk).toMatchObject({
      metric: "kubelet_volume_stats_used_bytes",
      source: KUBELET_SOURCE,
      over: "volumes",
      unit: "bytes",
    });
    expect(renderCoreQuery(disk, "team-a", ["data-o-zeebe-0"])).toBe(
      'max by (persistentvolumeclaim) (kubelet_volume_stats_used_bytes{namespace="team-a", persistentvolumeclaim=~"data-o-zeebe-0"})',
    );
  });

  it("process instances count the activated PROCESS elements", () => {
    const q = coreQueries.zeebe.find(
      (x) => x.label === "Process instances activated",
    )!;
    expect(q.unit).toBe("instances/s");
    expect(renderCoreQuery(q, "team-a", ["o-zeebe-0"])).toBe(
      'sum by (pod) (rate(zeebe_element_instance_events_total{namespace="team-a", pod=~"o-zeebe-0", action="activated", type="PROCESS"}[5m]))',
    );
  });

  it("has no query of the exporter lag", () => {
    for (const q of all) expect(q.query).not.toContain("exporter_last");
  });

  it("each cAdvisor query drops the pod-level series", () => {
    const cadvisor = all.filter((q) => q.metric.startsWith("container_"));
    expect(cadvisor.length).toBeGreaterThan(0);
    for (const q of cadvisor) expect(q.query).toContain('container!=""');
  });
});

describe("inVersionRange", () => {
  it.each([
    ["8.9.0", true],
    ["8.9.26", true],
    ["8.10.0", false],
    ["8.8.9", false],
    ["8.9.0-alpha1", false],
    ["", false],
    [undefined, false],
  ])("8.9.0 to below 8.10.0 holds %j: %s", (version, holds) =>
    expect(inVersionRange(version, CAMUNDA_8_9)).toBe(holds),
  );

  it("a range without an upper bound holds every later version", () => {
    expect(inVersionRange("10.0.0", { min: "8.9.0" })).toBe(true);
    expect(inVersionRange("8.8.0", { min: "8.9.0" })).toBe(false);
  });

  it("a query without a range applies to every version, also to none", () => {
    expect(inVersionRange(undefined, undefined)).toBe(true);
    expect(inVersionRange("9.0.0", undefined)).toBe(true);
  });
});

describe("queriesFor", () => {
  it("gives the brokers of 8.9 CPU, memory and Camunda charts alongside volume capacity", () =>
    expect(queriesFor("zeebe", "8.9.4").map((q) => q.label)).toEqual([
      "CPU",
      "Memory",
      "Process instances activated",
      "Records processed",
      "Records exported",
      "Requests dropped by backpressure",
      "Partition health",
    ]));

  it.each([["8.10.0"], [undefined]])(
    "gives the brokers of %j only CPU and memory alongside volume capacity",
    (version) =>
      expect(queriesFor("zeebe", version).map((q) => q.label)).toEqual([
        "CPU",
        "Memory",
      ]),
  );

  it("gives Optimize the pod queries", () =>
    expect(queriesFor("optimize", "8.9.0")).toEqual(POD_QUERIES));
});

describe("coreMetricDefs", () => {
  it("renders the pod queries for the pods and a volume query for the volumes", () => {
    const defs = coreMetricDefs(POD_QUERIES, "team-a", {
      pods: ["o-zeebe-0"],
      volumes: ["data-o-zeebe-0"],
    });
    expect(defs.map((d) => d.label)).toEqual(["CPU", "Memory", "Disk used"]);
    expect(defs[2].query).toContain('persistentvolumeclaim=~"data-o-zeebe-0"');
    expect(defs[0].query).toContain('pod=~"o-zeebe-0"');
  });

  it("leaves out a volume query when the pods have no volume", () =>
    expect(
      coreMetricDefs(POD_QUERIES, "n", { pods: ["p"], volumes: [] }).map(
        (d) => d.label,
      ),
    ).toEqual(["CPU", "Memory"]));

  it("gives nothing for a component without pods", () =>
    expect(
      coreMetricDefs(POD_QUERIES, "n", { pods: [], volumes: ["v"] }),
    ).toEqual([]));

  it("keeps the label, the unit, and the source of the query", () =>
    expect(
      coreMetricDefs(POD_QUERIES.slice(0, 1), "n", {
        pods: ["p"],
        volumes: [],
      })[0],
    ).toMatchObject({
      label: "CPU",
      unit: "cores",
      source: POD_QUERIES[0].source,
    }));
});

describe("PARTITION_HEALTH", () => {
  it("renders a query of zeebe_health for the namespace and the pods", () => {
    const rendered = render(
      PARTITION_HEALTH.query,
      {
        namespace: "team-a",
        pods: "orders-zeebe-0",
        claim: "",
        request: "",
        serviceAccount: "",
        parameters: {},
        outputs: {},
      },
      "metric",
    );

    expect(PARTITION_HEALTH.metric).toBe("zeebe_health");
    expect(rendered).toEqual({
      text: 'min by (partition) (zeebe_health{namespace="team-a", pod=~"orders-zeebe-0"})',
    });
  });

  it("applies to the Camunda versions of its metrics page", () =>
    expect(PARTITION_HEALTH.versions).toEqual(CAMUNDA_8_9));
});

describe("BACKPRESSURE_RATES", () => {
  it("gives the received and the dropped requests of each pod of every namespace", () =>
    expect(BACKPRESSURE_RATES.query).toBe(
      'label_replace(sum by (namespace, pod) (rate(zeebe_received_request_count_total[5m])), "kind", "received", "", "") or label_replace(sum by (namespace, pod) (rate(zeebe_dropped_request_count_total[5m])), "kind", "dropped", "", "")',
    ));

  it("names its documented source", () => {
    expect(BACKPRESSURE_RATES.metric).toBe("zeebe_dropped_request_count_total");
    expect(BACKPRESSURE_RATES.source).toBe(
      "https://docs.camunda.io/docs/8.9/self-managed/components/orchestration-cluster/zeebe/operations/backpressure/#backpressure-tuning",
    );
  });

  it("applies to the Camunda versions of its source", () =>
    expect(BACKPRESSURE_RATES.versions).toEqual(CAMUNDA_8_9));
});
