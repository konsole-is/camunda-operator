// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Person } from "@/lib/auth/person";
import { ada } from "../../../test/fakes/people";
import { fakeSession } from "../../../test/fakes/session";
import { PersonProvider } from "./person-context";
import { SessionEndedBanner } from "./session-ended-banner";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const page = (person?: Person, endsAt?: number) =>
  render(
    <PersonProvider person={person} endsAt={endsAt}>
      <SessionEndedBanner />
    </PersonProvider>,
  );

describe("SessionEndedBanner", () => {
  it("shows while the session is over, and opens the sign-in on a new tab", async () => {
    const session = fakeSession(null);
    page(ada, Date.now() + 60_000);
    expect(screen.queryByRole("alert")).toBeNull();

    session.end();
    await session.focus();
    expect(screen.getByRole("alert").textContent).toContain(
      "Your session ended. Your changes are still on this page.",
    );
    const signIn = screen.getByRole("link", { name: "Open sign-in" });
    expect(signIn.getAttribute("href")).toBe(
      "/auth/sign-in?return=/auth/signed-in",
    );
    expect(signIn.getAttribute("target")).toBe("_blank");

    session.renew();
    await session.focus();
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("never shows without login", async () => {
    const session = fakeSession(null);
    page();
    session.end();
    await session.focus();
    expect(screen.queryByRole("alert")).toBeNull();
    expect(session.asked).not.toHaveBeenCalled();
  });
});
