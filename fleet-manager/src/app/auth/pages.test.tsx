import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ThemeProvider } from "@/components/fleet/theme-switch";
import { LOGIN_ENV } from "../../../test/fakes/login";
import FailedPage from "./failed/page";
import NoAccessPage from "./no-access/page";
import SessionEndedPage from "./session-ended/page";
import SignedInPage from "./signed-in/page";
import SignedOutPage from "./signed-out/page";
import UnreachablePage from "./unreachable/page";

const account = vi.hoisted(() => ({ value: undefined as string | undefined }));
vi.mock("next/headers", () => ({
  cookies: async () => ({
    get: (name: string) =>
      name === "__Host-fleet-account" && account.value !== undefined
        ? { name, value: account.value }
        : undefined,
  }),
}));
class Redirected extends Error {}
vi.mock("next/navigation", () => ({
  redirect: (path: string) => {
    throw new Redirected(path);
  },
}));

const query = (value?: string) => ({
  searchParams: Promise.resolve(value === undefined ? {} : { return: value }),
});
const show = async (page: Promise<React.ReactElement>) =>
  render(<ThemeProvider initial="system">{await page}</ThemeProvider>);
const button = () => screen.getByRole("link").getAttribute("href");

beforeEach(() => {
  account.value = undefined;
  for (const [name, value] of Object.entries(LOGIN_ENV))
    vi.stubEnv(name, value);
});
afterEach(() => {
  cleanup();
  vi.unstubAllEnvs();
});

describe.each([
  ["session-ended", SessionEndedPage, "Your session ended", "Sign in again"],
  ["unreachable", UnreachablePage, "Sign in", "Try again"],
  ["failed", FailedPage, "Sign in", "Try again"],
])("/auth/%s", (_, Page, title, action) => {
  it("goes back to the page of the person after sign-in", async () => {
    await show(Page(query("/fleet/planes?q=a&b=c")));
    expect(screen.getByRole("heading").textContent).toBe(title);
    expect(screen.getByRole("link").textContent).toBe(action);
    expect(button()).toBe(
      "/auth/sign-in?return=%2Ffleet%2Fplanes%3Fq%3Da%26b%3Dc",
    );
  });

  it("does not go to another host", async () => {
    await show(Page(query("//evil.example")));
    expect(button()).toBe("/auth/sign-in?return=%2Ffleet");
  });
});

it("/auth/unreachable names the provider", async () => {
  await show(UnreachablePage(query()));
  expect(
    screen.getByText("The login provider login.example.com does not answer."),
  ).toBeTruthy();
});

it("/auth/signed-out says that the provider can still know the person", async () => {
  await show(SignedOutPage(query()));
  expect(
    screen.getByText("You can still be signed in at login.example.com."),
  ).toBeTruthy();
  expect(button()).toBe("/auth/sign-in?return=%2Ffleet");
});

it("/auth/signed-in has nothing more to do", async () => {
  await show(SignedInPage(query()));
  expect(screen.getByRole("heading").textContent).toBe("You are signed in");
  expect(screen.getByText("Close this tab.")).toBeTruthy();
  expect(screen.queryByRole("link")).toBeNull();
});

it("/auth/no-access names the account and offers another one", async () => {
  account.value = "nina@example.com";
  await show(NoAccessPage(query("/fleet/planes")));
  expect(screen.getByText("nina@example.com")).toBeTruthy();
  expect(button()).toBe("/auth/sign-in?return=%2Ffleet%2Fplanes&account=other");
});

it("/auth/no-access also works after the name of the account is gone", async () => {
  await show(NoAccessPage(query()));
  expect(
    screen.getByText(
      "Your account is in no group that can use the fleet manager.",
    ),
  ).toBeTruthy();
});

it.each([
  ["session-ended", () => SessionEndedPage(query())],
  ["no-access", () => NoAccessPage(query())],
])("/auth/%s opens Fleet in an app without login", async (_, page) => {
  vi.unstubAllEnvs();
  await expect(page()).rejects.toEqual(new Redirected("/fleet"));
});
