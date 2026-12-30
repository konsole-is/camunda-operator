// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import type { Person } from "@/lib/auth/person";
import { ada, carl } from "../../../test/fakes/people";
import { AccountMenu } from "./account-menu";
import { PersonProvider } from "./person-context";

afterEach(cleanup);

// jsdom has no ResizeObserver, and the Radix popover measures its trigger.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

const menu = (person?: Person) =>
  render(
    <PersonProvider person={person}>
      <AccountMenu />
    </PersonProvider>,
  );

describe("AccountMenu", () => {
  it.each([
    [ada, "AA", "Admin"],
    [carl, "CM", "Cluster manager"],
  ])("names the person and the role", async (person, initials, role) => {
    menu(person);
    const button = screen.getByRole("button", {
      name: `${initials}, account of ${person.name}`,
    });
    expect(button.textContent).toBe(initials);
    await userEvent.click(button);
    expect(screen.getByText(person.name)).toBeTruthy();
    expect(screen.getByText(person.email)).toBeTruthy();
    expect(screen.getByText(role)).toBeTruthy();
  });

  it("signs out with a POST", async () => {
    menu(ada);
    await userEvent.click(screen.getByRole("button"));
    const button = screen.getByRole<HTMLButtonElement>("button", {
      name: "Sign out",
    });
    expect(button.type).toBe("submit");
    expect(button.form?.method).toBe("post");
    expect(button.form?.getAttribute("action")).toBe("/auth/sign-out");
  });

  it.each([
    ["the email", { email: "ada@example.com" }, "ada@example.com"],
    ["the id", { email: "" }, "ada-id"],
  ])("names a person without a name by %s", async (_, over, label) => {
    menu({ ...ada, name: "", ...over });
    expect(
      screen.getByRole("button", { name: `A, account of ${label}` })
        .textContent,
    ).toBe("A");
  });

  it("does not show without login", () => {
    const { container } = menu();
    expect(container.innerHTML).toBe("");
  });
});
