// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { ListDisclosure } from "./list-disclosure";

afterEach(cleanup);

// jsdom has no ResizeObserver, and the Radix popover measures its trigger.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

function Page({ more = 0 }: { more?: number }) {
  return (
    <>
      <button type="button">Before</button>
      <ListDisclosure label="Warnings of orders" more={more} list={<p>List</p>}>
        Out of memory
      </ListDisclosure>
      <button type="button">After</button>
    </>
  );
}

const disclosure = () => screen.getByRole("button", { name: /Out of memory/ });
const list = () => screen.queryByRole("dialog", { name: "Warnings of orders" });

describe("ListDisclosure", () => {
  it("shows a count only when more is above 0", () => {
    const { rerender } = render(<Page />);
    expect(within(disclosure()).queryByText(/^\+/)).toBeNull();
    rerender(<Page more={2} />);
    expect(within(disclosure()).getByText("+2")).toBeTruthy();
    expect(disclosure().getAttribute("aria-expanded")).toBe("false");
  });

  it("opens on a click, keeps the focus on the button, and closes on a second click", async () => {
    render(<Page />);
    await userEvent.click(disclosure());
    expect(list()).toBeTruthy();
    expect(disclosure().getAttribute("aria-expanded")).toBe("true");
    expect(document.activeElement).toBe(disclosure());
    await userEvent.click(disclosure());
    expect(list()).toBeNull();
  });

  it("closes on a click outside", async () => {
    render(<Page />);
    await userEvent.click(disclosure());
    await userEvent.click(document.body);
    expect(list()).toBeNull();
  });

  it("does not open on hover or on focus", async () => {
    render(<Page />);
    await userEvent.hover(disclosure());
    disclosure().focus();
    expect(list()).toBeNull();
  });

  it("opens with Enter or Space into the list, and Escape gives the focus back", async () => {
    render(<Page />);
    disclosure().focus();
    await userEvent.keyboard("{Enter}");
    expect(list()?.contains(document.activeElement)).toBe(true);
    await userEvent.keyboard("{Escape}");
    expect(list()).toBeNull();
    expect(document.activeElement).toBe(disclosure());
    await userEvent.keyboard(" ");
    expect(list()?.contains(document.activeElement)).toBe(true);
  });

  it("goes on from the button when Tab leaves the list", async () => {
    render(<Page />);
    disclosure().focus();
    await userEvent.keyboard("{Enter}");
    await userEvent.tab();
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "After" }),
    );
  });

  it("goes back to the button when Shift+Tab leaves the list", async () => {
    render(<Page />);
    disclosure().focus();
    await userEvent.keyboard("{Enter}");
    await userEvent.tab({ shift: true });
    expect(document.activeElement).toBe(disclosure());
  });

  it("starts open with defaultOpen and leaves the focus where it is", () => {
    render(
      <ListDisclosure label="Warnings of orders" list={<p>List</p>} defaultOpen>
        Out of memory
      </ListDisclosure>,
    );
    expect(list()).toBeTruthy();
    expect(document.activeElement).toBe(document.body);
  });
});
