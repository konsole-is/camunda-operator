// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { PersonProvider } from "@/components/auth/person-context";
import type { Warning } from "@/lib/warnings";
import { carl } from "../../../test/fakes/people";
import { MissingSources, WarningSummary } from "./warning-summary";

afterEach(cleanup);

// jsdom has no ResizeObserver, and the Radix popover measures its trigger.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

const NOW = "2026-11-10T12:00:00Z";

const restarts: Warning = {
  kind: "restarts",
  severity: "Warning",
  label: "Restarts",
  detail: "Container zeebe of pod orders-zeebe-1 restarted 5 times",
  since: "2026-11-10T11:55:00Z",
};
const oom: Warning = {
  kind: "oom",
  severity: "Error",
  label: "Out of memory",
  detail: "Container zeebe of pod orders-zeebe-0 ran out of memory",
  since: "2026-11-10T11:48:00Z",
};
const backup: Warning = {
  kind: "backup",
  severity: "Warning",
  label: "Backup failed",
  detail: "The newest backup orders-nightly failed",
};

describe("WarningSummary", () => {
  const summary = () =>
    screen.getByRole("button", { name: /^\d+ warnings?[,:]/ });

  it("shows one warning as a button without a count, whose list holds its detail", async () => {
    render(<WarningSummary warnings={[oom]} name="orders" now={NOW} />);
    const button = screen.getByRole("button", {
      name: "1 warning: Error: Out of memory",
    });
    expect(within(button).queryByText(/^\+/)).toBeNull();
    await userEvent.click(button);
    expect(
      within(screen.getByRole("dialog", { name: "Warnings of orders" }))
        .getAllByRole("listitem")
        .map((item) => item.textContent),
    ).toEqual([
      "Error: Out of memoryContainer zeebe of pod orders-zeebe-0 ran out of memory, 12m ago.",
    ]);
  });

  it("shows the first Error, a count of the others, and the number of warnings in the name", () => {
    render(
      <WarningSummary
        warnings={[restarts, oom, backup]}
        name="orders"
        now={NOW}
      />,
    );
    expect(screen.getAllByRole("button")).toHaveLength(1);
    expect(
      screen.getByRole("button", {
        name: "3 warnings, most severe: Error: Out of memory",
      }),
    ).toBe(summary());
    expect(within(summary()).getByText("+2")).toBeTruthy();
    expect(summary().getAttribute("aria-expanded")).toBe("false");
  });

  it("shows the first warning in the order given when none is an Error", () => {
    render(
      <WarningSummary warnings={[backup, restarts]} name="orders" now={NOW} />,
    );
    expect(
      screen.getByRole("button", {
        name: "2 warnings, most severe: Warning: Backup failed",
      }),
    ).toBe(summary());
    expect(within(summary()).getByText("+1")).toBeTruthy();
  });

  it("opens a list of every warning, Error first, with its detail and age, on a click", async () => {
    render(
      <WarningSummary
        warnings={[restarts, oom, backup]}
        name="orders"
        now={NOW}
      />,
    );
    expect(screen.queryByRole("dialog")).toBeNull();
    await userEvent.click(summary());
    expect(summary().getAttribute("aria-expanded")).toBe("true");
    const list = screen.getByRole("dialog", { name: "Warnings of orders" });
    expect(
      within(list)
        .getAllByRole("listitem")
        .map((item) => item.textContent),
    ).toEqual([
      "Error: Out of memoryContainer zeebe of pod orders-zeebe-0 ran out of memory, 12m ago.",
      "Warning: RestartsContainer zeebe of pod orders-zeebe-1 restarted 5 times, 5m ago.",
      "Warning: Backup failedThe newest backup orders-nightly failed.",
    ]);
  });

  it("closes the list on a second click", async () => {
    render(<WarningSummary warnings={[oom, backup]} name="orders" now={NOW} />);
    await userEvent.click(summary());
    await userEvent.click(summary());
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(summary().getAttribute("aria-expanded")).toBe("false");
  });

  it("closes the list on a click outside", async () => {
    render(
      <>
        <p>Outside</p>
        <WarningSummary warnings={[oom, backup]} name="orders" now={NOW} />
      </>,
    );
    await userEvent.click(summary());
    await userEvent.click(screen.getByText("Outside"));
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("opens with Enter and Space, and closes with Escape back on the button", async () => {
    render(<WarningSummary warnings={[oom, backup]} name="orders" now={NOW} />);
    await userEvent.tab();
    expect(document.activeElement).toBe(summary());
    await userEvent.keyboard("{Enter}");
    expect(screen.getByRole("dialog").contains(document.activeElement)).toBe(
      true,
    );
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(summary());
    await userEvent.keyboard(" ");
    expect(screen.getByRole("dialog")).toBeTruthy();
  });

  it("keeps the focus on the button when a click opens the list", async () => {
    render(<WarningSummary warnings={[oom, backup]} name="orders" now={NOW} />);
    await userEvent.click(summary());
    expect(document.activeElement).toBe(summary());
  });

  it("does not open on hover", async () => {
    render(<WarningSummary warnings={[oom, backup]} name="orders" now={NOW} />);
    await userEvent.hover(summary());
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("moves the focus on from the button when Tab leaves the list", async () => {
    render(
      <>
        <WarningSummary warnings={[oom, backup]} name="orders" now={NOW} />
        <button type="button">After</button>
      </>,
    );
    await userEvent.click(summary());
    await userEvent.tab();
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "After" }),
    );
  });

  it("does not double the period of a detail that ends with one", async () => {
    const failing: Warning = {
      kind: "request",
      severity: "Error",
      label: "Storage not ready",
      detail: "The bucket is failing.",
    };
    render(
      <WarningSummary
        warnings={[{ ...failing, since: "2026-11-10T11:55:00Z" }, failing]}
        name="orders"
        now={NOW}
      />,
    );
    await userEvent.click(summary());
    expect(
      screen.getAllByRole("listitem").map((item) => item.textContent),
    ).toEqual([
      "Error: Storage not readyThe bucket is failing, 5m ago.",
      "Error: Storage not readyThe bucket is failing.",
    ]);
  });

  it("comes back closed after its warnings cleared while the list was open", async () => {
    const { rerender } = render(
      <WarningSummary warnings={[oom, backup]} name="orders" now={NOW} />,
    );
    await userEvent.click(summary());
    rerender(<WarningSummary warnings={[]} name="orders" now={NOW} />);
    rerender(
      <WarningSummary warnings={[oom, backup]} name="orders" now={NOW} />,
    );
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(summary().getAttribute("aria-expanded")).toBe("false");
  });

  it("shows a dash without warnings", () => {
    const { container } = render(
      <WarningSummary warnings={[]} name="orders" now={NOW} />,
    );
    expect(container.textContent).toBe("-");
  });
});

describe("MissingSources", () => {
  it("says once that metrics-server is missing", () => {
    render(
      <MissingSources pods={{ clusters: {}, missing: ["metrics-server"] }} />,
    );
    expect(
      screen.getAllByText(
        "metrics-server is not found, so the near memory and CPU limit warnings do not show.",
        { exact: false },
      ),
    ).toHaveLength(1);
    expect(screen.getByRole("link").getAttribute("href")).toBe(
      "/setup/settings",
    );
  });

  it("says that Prometheus is missing", () => {
    render(<MissingSources pods={{ clusters: {}, missing: ["prometheus"] }} />);
    expect(
      screen.getByText(
        "Prometheus is not set or does not answer, so the backpressure warning does not show.",
        { exact: false },
      ),
    ).toBeTruthy();
    expect(screen.getByRole("link").getAttribute("href")).toBe(
      "/setup/settings",
    );
  });

  it("gives a cluster manager the text without a link to Setup", () => {
    render(
      <PersonProvider person={carl}>
        <MissingSources
          pods={{ clusters: {}, missing: ["metrics-server", "prometheus"] }}
        />
      </PersonProvider>,
    );
    expect(screen.queryByRole("link")).toBeNull();
    expect(screen.getByText(/Open Settings$/)).toBeTruthy();
    expect(
      screen.getByText(/Set the Prometheus URL in Settings$/),
    ).toBeTruthy();
  });

  it("says that the warnings of the pods do not show while the route is unavailable", () => {
    const { container } = render(<MissingSources pods="unavailable" />);
    expect(container.textContent).toBe(
      "The warnings of the pods do not show, because the fleet manager could not read them.",
    );
  });

  it("says nothing when no source is missing", () => {
    const { container } = render(
      <MissingSources pods={{ clusters: {}, missing: [] }} />,
    );
    expect(container.textContent).toBe("");
  });

  it("says nothing before the first answer", () => {
    const { container } = render(<MissingSources pods={undefined} />);
    expect(container.textContent).toBe("");
  });
});
