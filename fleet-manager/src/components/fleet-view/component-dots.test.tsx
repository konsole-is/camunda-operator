// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { ComponentDots } from "./component-dots";
import type { ComponentDot } from "./model";

afterEach(cleanup);

// jsdom has no ResizeObserver, and the Radix popover measures its trigger.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

const dots: ComponentDot[] = [
  {
    id: "zeebe",
    label: "Brokers",
    used: true,
    condition: {
      status: "False",
      reason: "PodsNotReady",
      message: "2 of 3 brokers are ready",
    },
  },
  {
    id: "gateway",
    label: "Gateway",
    used: true,
    condition: { status: "True", reason: "Healthy" },
  },
  {
    id: "operate",
    label: "Operate",
    used: true,
    condition: { status: "True", reason: "Healthy" },
  },
  {
    id: "optimize",
    label: "Optimize",
    used: true,
    condition: { status: "Unknown", reason: "Starting" },
  },
  { id: "connectors", label: "Connectors", used: false },
];

const trigger = () => screen.getByRole("button", { name: /components:/ });

describe("ComponentDots", () => {
  it("is one button for all its dots, named by the count of each state", () => {
    render(<ComponentDots dots={dots} name="orders" />);
    expect(screen.getAllByRole("button")).toHaveLength(1);
    expect(
      screen.getByRole("button", {
        name: "5 components: 2 ready, 1 not ready, 1 unknown, 1 not used",
      }),
    ).toBeTruthy();
    expect(trigger().getAttribute("aria-expanded")).toBe("false");
  });

  it("names one component in the singular", () => {
    render(<ComponentDots dots={dots.slice(1, 2)} name="orders" />);
    expect(
      screen.getByRole("button", { name: "1 component: 1 ready" }),
    ).toBeTruthy();
  });

  it("counts a component without a condition as no status", () => {
    render(
      <ComponentDots
        dots={[{ id: "zeebe", label: "Brokers", used: true }]}
        name="orders"
      />,
    );
    expect(
      screen.getByRole("button", { name: "1 component: 1 no status" }),
    ).toBeTruthy();
  });

  it("opens a list of each component with its state, reason, and message on a click", async () => {
    render(<ComponentDots dots={dots} name="orders" />);
    expect(screen.queryByRole("dialog")).toBeNull();
    await userEvent.click(trigger());
    expect(trigger().getAttribute("aria-expanded")).toBe("true");
    const list = screen.getByRole("dialog", { name: "Components of orders" });
    expect(
      within(list)
        .getAllByRole("listitem")
        .map((item) => item.textContent),
    ).toEqual([
      "BrokersNot readyPodsNotReady: 2 of 3 brokers are ready",
      "GatewayReady",
      "OperateReady",
      "OptimizeUnknownStarting",
      "ConnectorsNot used",
    ]);
  });

  it("keeps the focus on the button when a click opens the list", async () => {
    render(<ComponentDots dots={dots} name="orders" />);
    await userEvent.click(trigger());
    expect(document.activeElement).toBe(trigger());
  });

  it("closes the list on a second click and on a click outside", async () => {
    render(
      <>
        <p>Outside</p>
        <ComponentDots dots={dots} name="orders" />
      </>,
    );
    await userEvent.click(trigger());
    await userEvent.click(trigger());
    expect(screen.queryByRole("dialog")).toBeNull();
    await userEvent.click(trigger());
    await userEvent.click(screen.getByText("Outside"));
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("opens with Enter or Space into the list, and Escape gives the focus back", async () => {
    render(<ComponentDots dots={dots} name="orders" />);
    await userEvent.tab();
    await userEvent.keyboard("{Enter}");
    const list = screen.getByRole("dialog");
    expect(list.contains(document.activeElement)).toBe(true);
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(trigger());
    await userEvent.keyboard(" ");
    expect(screen.getByRole("dialog")).toBeTruthy();
  });

  it("does not open on hover or on focus", async () => {
    render(<ComponentDots dots={dots} name="orders" />);
    await userEvent.hover(trigger());
    await userEvent.tab();
    expect(document.activeElement).toBe(trigger());
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("moves the focus on from the button when Tab leaves the list", async () => {
    render(
      <>
        <ComponentDots dots={dots} name="orders" />
        <button type="button">After</button>
      </>,
    );
    await userEvent.tab();
    await userEvent.keyboard("{Enter}");
    await userEvent.tab();
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "After" }),
    );
  });

  it("starts open with defaultOpen", () => {
    render(<ComponentDots dots={dots} name="orders" defaultOpen />);
    expect(screen.getByRole("dialog")).toBeTruthy();
  });

  it("comes back closed after its dots cleared while the list was open", async () => {
    const { rerender } = render(<ComponentDots dots={dots} name="orders" />);
    await userEvent.click(trigger());
    rerender(<ComponentDots dots={[]} name="orders" />);
    rerender(<ComponentDots dots={dots} name="orders" />);
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(trigger().getAttribute("aria-expanded")).toBe("false");
  });

  it("shows a dash without components", () => {
    render(<ComponentDots dots={[]} name="orders" />);
    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.getByText("-")).toBeTruthy();
  });
});
