// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { ada, carl } from "../../../test/fakes/people";
import { PersonProvider } from "./person-context";
import { SetupLink } from "./setup-link";

afterEach(cleanup);

const link = (
  <SetupLink href="/setup/settings" className="text-info">
    Open Settings
  </SetupLink>
);

describe("SetupLink", () => {
  it.each([
    ["an admin", ada],
    ["everyone without login", undefined],
  ])("is a link for %s", (_, person) => {
    render(<PersonProvider person={person}>{link}</PersonProvider>);
    const a = screen.getByRole("link", { name: "Open Settings" });
    expect(a.getAttribute("href")).toBe("/setup/settings");
    expect(a.className).toBe("text-info");
  });

  it("is plain text for a cluster manager", () => {
    const { container } = render(
      <PersonProvider person={carl}>{link}</PersonProvider>,
    );
    expect(container.innerHTML).toBe("Open Settings");
  });
});
