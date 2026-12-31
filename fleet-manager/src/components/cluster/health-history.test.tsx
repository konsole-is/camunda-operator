import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useHealthHistory } from "@/lib/observe/use-observe";
import { HealthHistory, HealthHistoryView } from "./health-history";

vi.mock("@/lib/observe/use-observe", () => ({ useHealthHistory: vi.fn() }));

afterEach(cleanup);

const start = Date.parse("2026-10-30T06:00:00Z");
const end = start + 21600000;
const range = { start, end, stepSeconds: 30 };
const history = {
  prometheus: "answered" as const,
  range,
  rows: [
    {
      label: "Cluster",
      intervals: [
        { start, end: end - 2160000, state: "Ready" as const },
        {
          start: end - 2160000,
          end: end - 1080000,
          state: "Not ready" as const,
        },
        { start: end - 1080000, end, state: "Suspended" as const },
      ],
    },
    {
      label: "Brokers",
      intervals: [{ start, end, state: "No data" as const }],
    },
  ],
};

describe("HealthHistoryView", () => {
  it("opens all UTC intervals for one component from the keyboard or by tapping", async () => {
    const user = userEvent.setup();
    const rows = [
      history.rows[0],
      {
        label: "Brokers",
        intervals: [
          { start, end: start + 40_000, state: "Not ready" as const },
          { start: start + 40_000, end, state: "Ready" as const },
        ],
      },
    ];
    render(<HealthHistoryView history={{ ...history, rows }} range="6h" />);
    const brokers = screen.getByRole("button", {
      name: "Brokers health intervals",
    });
    expect(brokers.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByRole("list")).toBeNull();
    brokers.focus();
    await user.keyboard("{Enter}");
    expect(brokers.getAttribute("aria-expanded")).toBe("true");
    const list = screen.getByRole("list", { name: "Brokers health intervals" });
    const items = within(list).getAllByRole("listitem");
    expect(items.map((item) => item.textContent)).toEqual([
      "Not ready from 2026-10-30 06:00:00 to 06:00:40 UTC",
      "Ready from 2026-10-30 06:00:40 to 12:00:00 UTC",
    ]);
    expect(
      screen
        .getByRole("button", { name: "Cluster health intervals" })
        .getAttribute("aria-expanded"),
    ).toBe("false");
    await user.keyboard(" ");
    expect(screen.queryByRole("list")).toBeNull();
    await user.pointer([{ keys: "[TouchA]", target: brokers }]);
    expect(screen.getByRole("list")).toBeTruthy();
  });

  it.each(["6h", "24h"] as const)(
    "shows a short outage and the sampling limit in %s",
    (value) => {
      const start = end - parseInt(value) * 3_600_000;
      render(
        <HealthHistoryView
          range={value}
          history={{
            prometheus: "answered",
            range: { ...range, start },
            rows: [
              {
                label: "Cluster",
                intervals: [
                  { start, end: end - 100_000, state: "Ready" },
                  {
                    start: end - 100_000,
                    end: end - 70_000,
                    state: "Not ready",
                  },
                  { start: end - 70_000, end, state: "Ready" },
                ],
              },
            ],
          }}
        />,
      );
      expect(
        screen.getByText(/not ready.*11:58:20.*11:58:50.*30 s/),
      ).toBeTruthy();
      expect(screen.getByText(/every 30 seconds.*short/i)).toBeTruthy();
    },
  );

  it("keeps keyboard focus on the range while new data loads", async () => {
    vi.mocked(useHealthHistory).mockImplementation((_ns, _name, range) =>
      range === "6h" ? history : undefined,
    );
    render(
      <HealthHistory namespace="team-a" cluster="orders" uid="uid-orders" />,
    );
    const select = screen.getByRole("combobox", { name: "Range" });
    await userEvent.selectOptions(select, "1h");
    expect(document.activeElement).toBe(select);
    expect(screen.queryByRole("img", { name: /Cluster/ })).toBeNull();
  });

  it("names the components that were not ready with the cluster", () => {
    const intervals = history.rows[0].intervals.slice(0, 2);
    const rows = ["Cluster", "Brokers"].map((label) => ({ label, intervals }));
    render(<HealthHistoryView history={{ ...history, rows }} range="6h" />);
    expect(
      screen.getByText(/cluster and Brokers were not ready.*11:24.*11:42/),
    ).toBeTruthy();
  });

  it("omits the panel when there is no Prometheus URL", () => {
    render(
      <HealthHistoryView
        history={{ prometheus: "notConfigured" }}
        range="6h"
      />,
    );
    expect(screen.queryByRole("region")).toBeNull();
  });

  it("distinguishes no samples from a failed read", () => {
    const { rerender } = render(
      <HealthHistoryView history={{ ...history, rows: [] }} range="6h" />,
    );
    expect(screen.getByText(/No health data/)).toBeTruthy();
    rerender(
      <HealthHistoryView history={{ prometheus: "unavailable" }} range="6h" />,
    );
    expect(screen.getByText(/Prometheus did not answer/)).toBeTruthy();
    rerender(<HealthHistoryView history="unavailable" range="6h" />);
    expect(screen.getByText(/Could not read/)).toBeTruthy();
  });

  it("gives UTC times and counts only the outage as time not ready", () => {
    render(<HealthHistoryView history={history} range="6h" />);
    expect(screen.getByText("As of 2026-10-30 12:00 UTC")).toBeTruthy();
    expect(
      screen.getByRole("img", {
        name: /Cluster.*Ready.*Not ready.*11:24:00.*11:42:00.*Suspended.*12:00:00/,
      }),
    ).toBeTruthy();
    expect(screen.getByRole("img", { name: /Brokers.*No data/ })).toBeTruthy();
    expect(screen.getByText(/not ready.*18 min/i)).toBeTruthy();
  });

  it("offers the same ranges as component metrics", async () => {
    const onRange = vi.fn();
    render(
      <HealthHistoryView history={history} range="6h" onRange={onRange} />,
    );
    const select = screen.getByRole("combobox", { name: "Range" });
    for (const value of ["1h", "24h", "6h"]) {
      await userEvent.selectOptions(select, value);
      expect(onRange).toHaveBeenLastCalledWith(value);
    }
  });
});
