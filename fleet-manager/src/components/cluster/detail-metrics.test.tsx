// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { PersonProvider } from "@/components/auth/person-context";
import type { MetricChartData, MetricsAnswer } from "@/lib/observe/types";
import { carl } from "../../../test/fakes/people";
import { USAGE_UNAVAILABLE } from "./pod-table";
import { DetailMetrics, DetailMetricsView } from "./detail-metrics";

const live = vi.hoisted(() => ({
  calls: [] as unknown[][],
  answer: undefined as unknown,
}));
vi.mock("@/lib/observe/use-observe", () => ({
  useMetrics: (...args: unknown[]) => {
    live.calls.push(args);
    return live.answer;
  },
}));

beforeEach(() => {
  live.calls = [];
  live.answer = undefined;
});
afterEach(cleanup);

const pod = (name: string) => ({
  metadata: { name, creationTimestamp: "2026-11-10T08:00:00Z" },
  status: { phase: "Running" },
});
const usageOf = (name: string, cores: number) => ({
  pod: name,
  cpu: { usedCores: cores, limitCores: 1 },
  memory: { usedBytes: 2 ** 30, limitBytes: 4 * 2 ** 30 },
});
const chart = (label: string, declaredBy?: string): MetricChartData => ({
  label,
  source: "s",
  ...(declaredBy && { declaredBy }),
  series: [{ name: "orders-zeebe-0", points: [[1, 2]] }],
});
type Answered = Extract<MetricsAnswer, { prometheus: "answered" }>;

const answered = (
  charts: MetricChartData[],
  errors: Answered["errors"] = [],
): Answered => ({ prometheus: "answered", charts, errors });

const pods = [pod("orders-zeebe-0"), pod("orders-zeebe-1")];
const usage = [usageOf("orders-zeebe-0", 0.5), usageOf("orders-zeebe-1", 0.7)];

describe("DetailMetricsView", () => {
  const window = { start: 0, end: 90_000, stepSeconds: 30 };

  it.each([
    { available: "both panels", hasLag: true, hasCapacity: true },
    { available: "only lag", hasLag: true, hasCapacity: false },
    { available: "only volume capacity", hasLag: false, hasCapacity: true },
  ])(
    "shows throughput when Prometheus returns data for $available",
    ({ hasLag, hasCapacity }) => {
      render(
        <DetailMetricsView
          pods={pods}
          usage={usage}
          range="1h"
          charts={{
            ...answered([chart("Records processed")]),
            volumeCapacity: !hasCapacity
              ? "unavailable"
              : {
                  backend: "Brokers",
                  shared: false,
                  window,
                  volumes: [
                    {
                      name: "data-orders-zeebe-0",
                      used: [[window.end, 60]],
                      free: [[window.end, 40]],
                      capacity: 100,
                    },
                  ],
                },
            exporterLag: {
              window,
              series: !hasLag
                ? "unavailable"
                : [{ name: "Partition 1", points: [[window.end, 2]] }],
            },
          }}
        />,
      );

      const volumes = screen.getByRole("region", { name: "Volume capacity" });
      expect(volumes.textContent).toContain(
        !hasCapacity
          ? "Prometheus did not answer the used and free space queries"
          : "data-orders-zeebe-0",
      );
      const lag = !hasLag
        ? screen.getByText(/could not load exporter lag/i)
        : screen.getByRole("figure", { name: /Exporter lag/ });
      const throughput = screen.getByRole("figure", {
        name: /Records processed/,
      });
      expect(
        volumes.compareDocumentPosition(lag) & Node.DOCUMENT_POSITION_FOLLOWING,
      ).toBeTruthy();
      expect(
        lag.compareDocumentPosition(throughput) &
          Node.DOCUMENT_POSITION_FOLLOWING,
      ).toBeTruthy();
      expect(screen.queryByText(/No metric has data/)).toBeNull();
    },
  );

  it("shows lag beside throughput and only labels current partition values", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={{
          ...answered([chart("CPU"), chart("Records processed")]),
          exporterLag: {
            window,
            series: [
              {
                name: "Partition 1",
                points: [
                  [0, 9],
                  [30_000, 7],
                ],
              },
              {
                name: "Partition 2",
                points: [
                  [60_000, 2],
                  [90_000, 3.5],
                ],
              },
              { name: "Partition 3", points: [[90_000, 0]] },
            ],
          },
        }}
        range="1h"
      />,
    );
    const figures = screen.getAllByRole("figure");
    expect(figures[0].textContent).toContain("Exporter lag");
    expect(figures[1].textContent).toContain("Records processed");
    expect(figures[2].textContent).toContain("CPU");
    expect(
      screen.getByRole("img", {
        name: /Exporter lag, Partition 1, Partition 2, Partition 3/,
      }),
    ).toBeTruthy();
    const [idle, behind, current] = screen.getAllByRole("listitem");
    expect(idle.textContent).toMatch(/Partition 1\s*No sample/);
    expect(behind.textContent).toMatch(/Partition 2\s*3\.5 s/);
    expect(current.textContent).toMatch(/Partition 3\s*0 s/);
    expect(screen.getByText(/five-minute mean/i).textContent).toContain(
      "Partition 2",
    );
    expect(screen.getByText(/five-minute mean/i).textContent).toContain(
      "00:01 UTC",
    );
  });

  it("leaves a gap at the end when every partition went idle", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={{
          ...answered([]),
          exporterLag: {
            window,
            series: [{ name: "Partition 1", points: [[0, 9]] }],
          },
        }}
        range="1h"
      />,
    );
    expect(screen.getByText(/No samples at 00:01 UTC/)).toBeTruthy();
    expect(screen.getByText("No sample")).toBeTruthy();
    expect(screen.queryByText("9 s")).toBeNull();
  });

  it("distinguishes no pickups from a failed query on a partially supported version", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={{
          ...answered([]),
          hiddenForVersion: { version: "8.10.0" },
          exporterLag: { window, series: [] },
        }}
        range="6h"
      />,
    );
    expect(screen.getByText(/no lag samples/i)).toBeTruthy();
    expect(screen.getByText(/8.10.0/).textContent).toContain(
      "other Camunda charts",
    );
    expect(screen.queryByRole("img", { name: /Exporter lag/ })).toBeNull();
    expect(screen.queryByText("No metric has data for this range.")).toBeNull();
  });

  it("keeps the other charts when Prometheus cannot answer the lag query", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={{
          ...answered([chart("CPU")]),
          exporterLag: { window, series: "unavailable" },
        }}
        range="24h"
      />,
    );
    expect(screen.getByText(/could not load exporter lag/i)).toBeTruthy();
    expect(screen.getByRole("figure", { name: /CPU/ })).toBeTruthy();
    expect(screen.queryByText(/no lag samples/i)).toBeNull();
  });

  it("without Prometheus shows the live rows and the not configured line, and no charts", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={{ prometheus: "notConfigured" }}
        range="1h"
      />,
    );
    const rows = screen.getByRole("region", { name: "Live usage" });
    expect(
      within(rows).getByRole("rowheader", { name: "orders-zeebe-0" }),
    ).toBeTruthy();
    expect(within(rows).getAllByRole("meter", { name: "CPU" })).toHaveLength(2);
    expect(
      screen.getByText(
        "Prometheus is not configured, so the charts do not show.",
      ),
    ).toBeTruthy();
    expect(
      screen
        .getByRole("link", { name: "Set the Prometheus URL in Settings" })
        .getAttribute("href"),
    ).toBe("/setup/settings");
    expect(screen.queryByRole("figure")).toBeNull();
  });

  it("gives a cluster manager no link to Setup", () => {
    render(
      <PersonProvider person={carl}>
        <DetailMetricsView
          pods={pods}
          usage={usage}
          charts={{ prometheus: "notConfigured" }}
          range="1h"
        />
      </PersonProvider>,
    );
    expect(
      screen.getByText(/Set the Prometheus URL in Settings$/),
    ).toBeTruthy();
    expect(screen.queryByRole("link")).toBeNull();
  });

  it("without a metrics server hides the live rows and keeps the charts", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage="unavailable"
        charts={answered([chart("CPU")])}
        range="1h"
      />,
    );
    expect(screen.queryByRole("region", { name: "Live usage" })).toBeNull();
    expect(screen.getByText(USAGE_UNAVAILABLE)).toBeTruthy();
    expect(screen.getByRole("figure", { name: /CPU/ })).toBeTruthy();
  });

  it("shows a dash for a pod without usage", () => {
    render(
      <DetailMetricsView pods={pods} usage={usage.slice(0, 1)} range="1h" />,
    );
    const row = screen
      .getByRole("rowheader", { name: "orders-zeebe-1" })
      .closest("tr")!;
    expect(within(row).getByText("-")).toBeTruthy();
  });

  it("shows no history without charts", () => {
    render(<DetailMetricsView pods={pods} usage={usage} range="1h" />);
    expect(screen.queryByRole("heading", { name: "History" })).toBeNull();
    expect(screen.queryByRole("combobox", { name: "Range" })).toBeNull();
  });

  it("shows one chart for each answered query and names the registration that declared it", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={answered([chart("CPU"), chart("Requests", "Bucket on RustFS")])}
        range="1h"
      />,
    );
    expect(screen.getAllByRole("figure")).toHaveLength(2);
    expect(screen.getByText("Declared by Bucket on RustFS")).toBeTruthy();
  });

  it("names the version for which the app has no Camunda charts", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={{
          ...answered([chart("CPU")]),
          hiddenForVersion: { version: "8.11.0" },
        }}
        range="1h"
      />,
    );
    expect(
      screen.getByText("The app has no Camunda charts for version 8.11.0 yet."),
    ).toBeTruthy();
  });

  it("says that the Camunda charts wait for the version of the cluster", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={{ ...answered([]), hiddenForVersion: {} }}
        range="1h"
      />,
    );
    expect(
      screen.getByText(
        "The cluster reports no Camunda version yet, so the Camunda charts do not show.",
      ),
    ).toBeTruthy();
  });

  it("says so when no metric has data for the range", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={answered([])}
        range="1h"
      />,
    );
    expect(screen.getByText("No metric has data for this range.")).toBeTruthy();
    expect(screen.queryByText(/Prometheus is not configured/)).toBeNull();
  });

  it("says so when Prometheus did not answer", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={{ prometheus: "unavailable" }}
        range="1h"
      />,
    );
    expect(
      screen.getByText(
        "Prometheus did not answer. The charts show again when it answers.",
      ),
    ).toBeTruthy();
    expect(screen.queryByRole("figure")).toBeNull();
  });

  it.each([
    ["loading", "Loading the charts"],
    ["failed", "Could not load the charts."],
  ] as const)("says so while the charts are %s", (charts, text) => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={charts}
        range="1h"
      />,
    );
    expect(screen.getByText(text)).toBeTruthy();
  });

  it("lists a registration query that does not render, with its reason", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={answered(
          [],
          [
            {
              label: "Bad",
              declaredBy: "Bucket on RustFS",
              error: "the if construct is not allowed",
            },
          ],
        )}
        range="1h"
      />,
    );
    expect(
      screen.getByRole("heading", { name: "Queries that do not render" }),
    ).toBeTruthy();
    expect(
      screen.getByText(
        "Bad, declared by Bucket on RustFS: the if construct is not allowed",
      ),
    ).toBeTruthy();
  });

  it("shows the range it is given in the Range select", () => {
    render(
      <DetailMetricsView
        pods={pods}
        usage={usage}
        charts={answered([])}
        range="24h"
      />,
    );
    expect(
      (screen.getByRole("combobox", { name: "Range" }) as HTMLSelectElement)
        .value,
    ).toBe("24h");
  });
});

describe("DetailMetrics", () => {
  it("asks the charts of the last hour first", () => {
    render(
      <DetailMetrics
        namespace="team-a"
        source={{ cluster: "orders", component: "zeebe" }}
        pods={pods}
        usage={usage}
      />,
    );
    expect(live.calls.at(-1)).toEqual([
      "team-a",
      { cluster: "orders", component: "zeebe" },
      "1h",
    ]);
    expect(screen.getByText("Loading the charts")).toBeTruthy();
  });

  it("asks for the range that the user picks", async () => {
    render(
      <DetailMetrics
        namespace="team-a"
        source={{ cluster: "orders", component: "zeebe" }}
        pods={pods}
        usage={usage}
      />,
    );
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Range" }),
      "Last 6 hours",
    );
    expect(live.calls.at(-1)).toEqual([
      "team-a",
      { cluster: "orders", component: "zeebe" },
      "6h",
    ]);
  });

  it("asks no charts without a source and shows no history", () => {
    render(<DetailMetrics namespace="team-a" pods={pods} usage={usage} />);
    expect(live.calls.at(-1)).toEqual(["team-a", undefined, "1h"]);
    expect(screen.queryByRole("heading", { name: "History" })).toBeNull();
  });
});
