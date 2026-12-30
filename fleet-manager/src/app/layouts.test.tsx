// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  render as renderPage,
  screen,
  within,
} from "@testing-library/react";
import type { ReactElement } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import { ThemeProvider } from "@/components/fleet/theme-switch";
import { SESSION_COOKIE, startSession } from "@/lib/auth/sessions";
import { THEME_COOKIE } from "@/lib/theme";
import { ada, carl } from "../../test/fakes/people";
import FleetLayout from "./fleet/layout";
import RootLayout from "./layout";
import SetupLayout from "./setup/layout";

const pathname = vi.hoisted(() => ({ current: "/fleet" }));
vi.mock("next/navigation", () => ({
  usePathname: () => pathname.current,
  redirect: vi.fn(),
}));

const cookie = vi.hoisted(() => ({
  value: undefined as string | undefined,
  session: undefined as string | undefined,
}));
vi.mock("next/headers", () => ({
  cookies: async () => ({
    get: (name: string) => {
      const value =
        name === THEME_COOKIE
          ? cookie.value
          : name === SESSION_COOKIE
            ? cookie.session
            : undefined;
      return value === undefined ? undefined : { name, value };
    },
  }),
}));

afterEach(() => {
  cleanup();
  cookie.session = undefined;
  vi.unstubAllEnvs();
});

// The root layout gives each section layout these providers.
const render = (page: ReactElement) =>
  renderPage(
    <ThemeProvider initial="system">
      <QueryClientProvider client={new QueryClient()}>
        <GitPushesProvider>{page}</GitPushesProvider>
      </QueryClientProvider>
    </ThemeProvider>,
  );

describe("root layout", () => {
  it.each([
    [undefined, undefined],
    ["light", "light"],
    ["dark", "dark"],
    ["purple", undefined],
  ])(
    "renders the theme cookie %j as the class %j of <html>",
    async (value, className) => {
      cookie.value = value;
      const html = (await RootLayout({ children: "page" })) as ReactElement<{
        className?: string;
      }>;
      expect(html.type).toBe("html");
      expect(html.props.className).toBe(className);
    },
  );
});

describe("section layouts", () => {
  it.each([
    "/fleet",
    "/fleet/clusters/team-orders/orders",
    "/fleet/management/plane-a",
  ])("a Fleet page (%s) has no Setup navigation", async (path) => {
    pathname.current = path;
    render(await FleetLayout({ children: "page" }));
    expect(screen.getByRole("navigation", { name: "Main" })).toBeTruthy();
    expect(screen.queryByRole("navigation", { name: "Setup" })).toBeNull();
  });

  it.each(["/setup", "/setup/environments", "/setup/presets/gold"])(
    "a Setup page (%s) has the Setup navigation",
    async (path) => {
      pathname.current = path;
      render(await SetupLayout({ children: "page" }));
      expect(screen.getByRole("navigation", { name: "Main" })).toBeTruthy();
      expect(screen.getByRole("navigation", { name: "Setup" })).toBeTruthy();
    },
  );

  it("a section layout has the theme switch", async () => {
    pathname.current = "/fleet";
    render(await FleetLayout({ children: "page" }));
    expect(screen.getByRole("group", { name: "Theme" })).toBeTruthy();
  });

  it("a section layout shows no banner while nothing waits", async () => {
    pathname.current = "/fleet";
    render(await FleetLayout({ children: "page" }));
    render(await SetupLayout({ children: "page" }));
    expect(screen.queryByText("Waiting for GitOps to apply")).toBeNull();
  });

  it.each([
    ["Fleet", FleetLayout],
    ["Setup", SetupLayout],
  ])(
    "the %s layout has no account and shows Setup without login",
    async (_, Layout) => {
      pathname.current = "/fleet";
      render(await Layout({ children: "page" }));
      expect(screen.queryByRole("button", { name: /account of/ })).toBeNull();
      const main = screen.getByRole("navigation", { name: "Main" });
      expect(within(main).getByRole("link", { name: "Setup" })).toBeTruthy();
    },
  );

  it.each([
    [ada, "Setup"],
    [carl, null],
  ])(
    "shows the person of the session their part of the app",
    async (person, setup) => {
      vi.stubEnv("FLEET_EXTERNAL_URL", "https://fleet.example.com");
      vi.stubEnv("FLEET_AUTH_ISSUER_URL", "https://login.example.com");
      vi.stubEnv("FLEET_AUTH_CLIENT_ID", "fleet-manager");
      vi.stubEnv("FLEET_AUTH_CLIENT_SECRET", "s3cret-value");
      vi.stubEnv("FLEET_AUTH_ADMIN_GROUP", "platform-admins");
      cookie.session = startSession(person).id;
      pathname.current = "/fleet";
      render(await FleetLayout({ children: "page" }));
      expect(
        screen.getByRole("button", {
          name: new RegExp(`account of ${person.name}$`),
        }),
      ).toBeTruthy();
      const main = screen.getByRole("navigation", { name: "Main" });
      expect(
        within(main).queryByRole("link", { name: "Setup" })?.textContent ??
          null,
      ).toBe(setup);
    },
  );
});
