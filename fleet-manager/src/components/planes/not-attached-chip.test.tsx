// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { NotAttachedChip } from "./not-attached-chip";

afterEach(cleanup);

// jsdom has no ResizeObserver, and the Radix popover measures its trigger.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

const clusters = [
  {
    namespace: "team-b",
    name: "billing",
    reason: "ClaimedElsewhere",
    message: "plane-b holds it",
  },
  { namespace: "team-c", name: "search", reason: "NotReady" },
];

describe("NotAttachedChip", () => {
  it("renders nothing when every cluster is attached", () => {
    const { container } = render(<NotAttachedChip clusters={[]} />);
    expect(container.firstChild).toBeNull();
  });

  it("shows the count of clusters that are not attached", () => {
    render(<NotAttachedChip clusters={clusters} />);
    expect(screen.getByRole("button", { name: "2 not attached" })).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("lists each cluster with its reason and message on a click", async () => {
    render(<NotAttachedChip clusters={clusters} />);
    await userEvent.click(
      screen.getByRole("button", { name: "2 not attached" }),
    );
    const list = screen.getByRole("dialog", { name: "Clusters not attached" });
    expect(
      within(list)
        .getAllByRole("listitem")
        .map((item) => item.textContent),
    ).toEqual([
      "team-b/billingClaimedElsewhere: plane-b holds it",
      "team-c/searchNotReady",
    ]);
  });

  it("does not open on hover or on focus", async () => {
    render(<NotAttachedChip clusters={clusters} />);
    await userEvent.hover(
      screen.getByRole("button", { name: "2 not attached" }),
    );
    await userEvent.tab();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("shows the list outside a box that scrolls, so the box does not clip it", () => {
    const { container } = render(
      <div style={{ overflowX: "auto" }}>
        <NotAttachedChip clusters={clusters} defaultOpen />
      </div>,
    );
    const list = screen.getByRole("dialog");
    expect(container.contains(list)).toBe(false);
    expect(document.body.contains(list)).toBe(true);
  });

  it("starts open with defaultOpen", () => {
    render(<NotAttachedChip clusters={clusters} defaultOpen />);
    expect(screen.getByRole("dialog")).toBeTruthy();
  });
});
