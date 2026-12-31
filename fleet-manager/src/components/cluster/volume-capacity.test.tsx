import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { VolumeCapacityData } from "@/lib/observe/types";
import { DetailMetricsView } from "./detail-metrics";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

const GiB = 1024 ** 3;
const end = 3600000;
const data: VolumeCapacityData = {
  backend: "PostgreSQL",
  shared: true,
  window: { start: 0, end, stepSeconds: 30 },
  volumes: [
    {
      name: "pg-1",
      capacity: 100 * GiB,
      used: [[end, 50 * GiB]],
      free: [[end, 49 * GiB]],
    },
    {
      name: "pg-wal",
      capacity: 10 * GiB,
      used: [
        [0, 7 * GiB],
        [end, 9 * GiB],
      ],
      free: [
        [0, 2 * GiB],
        [end, 0],
      ],
    },
  ],
};

function show(volumeCapacity: VolumeCapacityData) {
  render(
    <DetailMetricsView
      pods={[]}
      usage={[]}
      charts={{
        prometheus: "answered",
        charts: [],
        errors: [],
        volumeCapacity,
      }}
      range="1h"
    />,
  );
  return within(screen.getByRole("region", { name: "Volume capacity" }));
}

describe("Volume capacity", () => {
  it("orders by the fraction used and shows server-wide free space independently of capacity", () => {
    const panel = show(data);
    const rows = panel.getAllByRole("listitem");
    expect(rows).toHaveLength(2);
    expect(rows[0].textContent).toContain("pg-wal");
    expect(rows[0].textContent).toContain("90%");
    expect(rows[0].textContent).toContain("9 GiB used");
    expect(rows[0].textContent).toContain("0 B free");
    expect(rows[0].textContent).toContain("+2 GiB");
    expect(rows[1].textContent).toContain("49 GiB free");
    expect(panel.getByText(/shared server/i)).toBeTruthy();
    expect(screen.queryByText("No metric has data for this range.")).toBeNull();
  });

  it("expands one claim to its used and free history and explains gaps", async () => {
    vi.stubGlobal(
      "ResizeObserver",
      class {
        observe() {}
        disconnect() {}
      },
    );
    vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue(
      new DOMRect(0, 0, 480, 200),
    );
    const panel = show(data);
    expect(panel.queryByRole("figure")).toBeNull();
    await userEvent.click(panel.getByText("pg-wal"));
    expect(await panel.findAllByRole("figure")).toHaveLength(1);
    const chart = panel.getByRole("img", { name: "pg-wal, Used, Free" });
    expect(chart.querySelectorAll("circle")).toHaveLength(4);
    expect(panel.getByText(/gaps/i)).toBeTruthy();
  });

  it("never reports an old or missing sample as the current value or a zero", () => {
    const panel = show({
      ...data,
      volumes: [
        {
          name: "pg-2",
          used: [[end - 30000, 6 * GiB]],
          free: [[end, GiB]],
          capacity: 8 * GiB,
        },
        { name: "pg-3", used: [[end, 2 * GiB]], free: [], capacity: 0 },
        { name: "pg-4", used: [], free: [] },
      ],
    });
    expect(panel.getByText(/1 GiB free/)).toBeTruthy();
    expect(panel.getByText(/2 GiB used/)).toBeTruthy();
    expect(panel.queryByText(/6 GiB|0 B|%|Infinity|NaN/)).toBeNull();
    expect(panel.getByText("No data for this range")).toBeTruthy();
  });

  it.each([
    [
      "unavailable",
      /Prometheus did not answer the used and free space queries/,
    ],
    ["unread", /Could not read the storage resources/],
  ] as const)(
    "distinguishes %s volumes from an empty series",
    (status, message) => {
      render(
        <DetailMetricsView
          pods={[]}
          usage={[]}
          charts={{
            prometheus: "answered",
            charts: [],
            errors: [],
            volumeCapacity: status,
          }}
          range="1h"
        />,
      );
      const panel = screen.getByRole("region", { name: "Volume capacity" });
      expect(within(panel).getByText(message)).toBeTruthy();
      expect(screen.queryByText("No data for this range")).toBeNull();
    },
  );

  it("names the failed query while keeping readings from other queries", () => {
    const panel = show({
      ...data,
      failed: ["used"],
      volumes: [
        { name: "one", used: [], free: [] },
        { name: "two", used: [], free: [[end, GiB]] },
      ],
    });
    expect(panel.getByText(/Could not read used space/)).toBeTruthy();
    expect(panel.getByText(/1 GiB free/)).toBeTruthy();
    expect(panel.getByText("one").closest("summary")).toBeNull();
    expect(panel.getByText("two").closest("summary")).toBeTruthy();
    expect(panel.queryByText("No data for this range")).toBeNull();
  });

  it("keeps the registration error when Prometheus cannot answer the volume queries", () => {
    render(
      <DetailMetricsView
        pods={[]}
        usage={[]}
        charts={{
          prometheus: "unavailable",
          errors: [
            { label: "Writes", declaredBy: "Store", error: "Missing output" },
          ],
        }}
        range="1h"
      />,
    );
    expect(screen.getByText(/Prometheus did not answer/)).toBeTruthy();
    expect(
      screen.getByText(/Writes, declared by Store: Missing output/),
    ).toBeTruthy();
  });

  it("shows a storage read error alongside a Prometheus outage", () => {
    render(
      <DetailMetricsView
        pods={[]}
        usage={[]}
        charts={{ prometheus: "unavailable", volumeCapacity: "unread" }}
        range="1h"
      />,
    );
    expect(screen.getByText(/Prometheus did not answer/)).toBeTruthy();
    expect(
      screen.getByText(/Could not read the storage resources/),
    ).toBeTruthy();
  });

  it("omits the panel when Prometheus has no URL", () => {
    render(
      <DetailMetricsView
        pods={[]}
        usage={[]}
        charts={{ prometheus: "notConfigured" }}
        range="1h"
      />,
    );
    expect(
      screen.queryByRole("region", { name: "Volume capacity" }),
    ).toBeNull();
  });
});
