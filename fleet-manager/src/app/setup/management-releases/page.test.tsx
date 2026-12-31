import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import { managementFixtures } from "@/components/setup/management-releases/fixtures";
import ManagementReleasesPage from "./page";
import ManagementReleasePage from "./[name]/page";
import CreatePage from "../new-management-release/page";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn() }),
  notFound: () => {
    throw new Error("Missing");
  },
}));
vi.mock("@/lib/k8s/read", () => ({
  list: async (kind: string) =>
    Object.values(managementFixtures())
      .flat()
      .filter((o) => typeof o === "object" && "kind" in o && o.kind === kind),
}));
vi.mock("@/lib/write/writer", () => ({ writeMode: async () => "direct" }));
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (_kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
  }),
  useWatchesFresh: (lists: unknown[]) => lists.map(() => true),
  useWatchesOverdue: (lists: unknown[]) => lists.map(() => false),
  useGitSync: () => "waiting",
  useGitGone: () => "waiting",
}));
vi.mock("@/lib/secrets", () => ({
  listSecretRefsIn: async () => ({ prod: [] }),
}));
afterEach(cleanup);

it("lists a management release with a link to its own page", async () => {
  render(await ManagementReleasesPage());
  expect(
    screen.getByRole("link", { name: "stable" }).getAttribute("href"),
  ).toBe("/setup/management-releases/stable");
  expect(
    screen
      .getByRole("link", { name: "New management release" })
      .getAttribute("href"),
  ).toBe("/setup/new-management-release");
});
it("opens a new release without a live name", async () => {
  render(<GitPushesProvider>{await CreatePage()}</GitPushesProvider>);
  expect(screen.getByLabelText("Management release name")).toHaveProperty(
    "value",
    "",
  );
});
it("keeps an unsaved change while the admin checks which environments use the release", async () => {
  render(
    <GitPushesProvider>
      {await ManagementReleasePage({
        params: Promise.resolve({ name: "stable" }),
        searchParams: Promise.resolve({ tab: "settings" }),
      })}
    </GitPushesProvider>,
  );
  fireEvent.change(screen.getByLabelText("PostgreSQL major"), {
    target: { value: "18" },
  });
  const switchTo = (name: string) =>
    fireEvent.mouseDown(screen.getByRole("tab", { name }), { button: 0 });
  switchTo("Environments");
  expect(screen.getByRole("link", { name: "live" })).toBeTruthy();
  switchTo("Settings");
  expect(screen.getByLabelText("PostgreSQL major")).toHaveProperty(
    "value",
    "18",
  );
});
it.each(["settings", "environments", "rollout"])(
  "opens the %s tab",
  async (tab) => {
    render(
      <GitPushesProvider>
        {await ManagementReleasePage({
          params: Promise.resolve({ name: "stable" }),
          searchParams: Promise.resolve({ tab }),
        })}
      </GitPushesProvider>,
    );
    expect(
      screen
        .getByRole("tab", { name: new RegExp(tab, "i") })
        .getAttribute("aria-selected"),
    ).toBe("true");
    if (tab === "environments") {
      expect(
        screen.getByRole("link", { name: "live" }).getAttribute("href"),
      ).toBe("/setup/environments/live");
      expect(screen.getByText("Default")).toBeTruthy();
    }
  },
);
