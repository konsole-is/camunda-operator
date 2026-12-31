// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import {
  EnvironmentEditor,
  type EnvironmentActions,
} from "./environment-editor";
import { environmentFixtures } from "./fixtures";
import type { EnvironmentSources } from "./sources";

vi.mock("next/navigation", () => ({ useRouter: () => ({ push: vi.fn() }) }));
vi.mock("@/lib/k8s/hooks", () => ({
  useGitSync: () => "waiting",
  useGitGone: () => "waiting",
}));

function renderEditor(
  name: string,
  sources: EnvironmentSources = environmentFixtures(),
) {
  const actions = {
    previewChange: vi.fn<EnvironmentActions["previewChange"]>(async () => ({
      objects: [],
      errors: [],
    })),
    applyChange: vi.fn<EnvironmentActions["applyChange"]>(async () => ({
      ok: true as const,
      mode: "direct" as const,
    })),
    previewLabel: vi.fn(async () => ({ objects: [], errors: [] })),
    applyLabel: vi.fn(async () => ({
      ok: true as const,
      mode: "direct" as const,
    })),
  };
  render(
    <GitPushesProvider>
      <EnvironmentEditor
        sources={{ ...sources, errors: [] }}
        name={name}
        mode="direct"
        actions={actions}
      />
    </GitPushesProvider>,
  );
  return actions;
}

const checkbox = (name: string) =>
  screen.getByRole("checkbox", {
    name: new RegExp(`^${name.replace(/\./g, "\\.")}`),
  });

afterEach(cleanup);

describe("ReferencesSection", () => {
  it("refuses a default release that is not allowed before the API does", () => {
    const { previewChange } = renderEditor("production");
    fireEvent.click(checkbox("8.9.23"));
    expect(
      screen.getByLabelText("Default release").getAttribute("aria-invalid"),
    ).toBe("true");
    expect(
      screen.getAllByText(
        "The default release must be one of the allowed releases.",
      ),
    ).toHaveLength(2);
    const review = screen.getByRole("button", { name: "Review" });
    expect(review).toHaveProperty("disabled", true);
    fireEvent.click(review);
    expect(previewChange).not.toHaveBeenCalled();
  });

  it("shows a listed release that does not exist as Not found and lets the admin clear it", async () => {
    const sources = environmentFixtures();
    sources.environments[0].spec.releases = {
      allowed: ["8.9.23", "8.9.9"],
      default: "8.9.23",
    };
    const { applyChange } = renderEditor("production", sources);
    const missing = checkbox("8.9.9");
    expect(missing.getAttribute("aria-checked")).toBe("true");
    expect(missing.closest("label")?.textContent).toContain("Not found");
    fireEvent.click(missing);
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const save = screen.getByRole("button", { name: "Save" });
    await waitFor(() => expect(save).toHaveProperty("disabled", false));
    fireEvent.click(save);
    await waitFor(() => expect(applyChange).toHaveBeenCalledTimes(1));
    expect(applyChange.mock.calls[0][0].apply[0].spec).toMatchObject({
      releases: { allowed: ["8.9.23"], default: "8.9.23" },
    });
  });

  it("offers the platform configs with None, and saves the choice", async () => {
    const { applyChange } = renderEditor("staging");
    const select = screen.getByLabelText(
      "Platform config",
    ) as HTMLSelectElement;
    expect(Array.from(select.options).map((o) => o.text)).toEqual([
      "None",
      "shared",
    ]);
    fireEvent.change(select, { target: { value: "shared" } });
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const save = screen.getByRole("button", { name: "Save" });
    await waitFor(() => expect(save).toHaveProperty("disabled", false));
    fireEvent.click(save);
    await waitFor(() => expect(applyChange).toHaveBeenCalledTimes(1));
    expect(applyChange.mock.calls[0][0].apply[0].spec).toMatchObject({
      platformConfigRef: "shared",
    });
  });

  it("shows the error of too many allowed releases beside the list", () => {
    const sources = environmentFixtures();
    sources.environments[0].spec.releases = {
      allowed: Array.from({ length: 65 }, (_, i) => `r-${i}`),
    };
    renderEditor("production", sources);
    const list = screen.getByRole("group", { name: "Allowed releases" });
    expect(list.textContent).toContain("At most 64 allowed releases.");
  });

  it("says that an empty list allows no database server class", () => {
    renderEditor("production");
    expect(
      screen.getByText(
        "No class is allowed, so the built-in PostgreSQL of a new claim can use none.",
      ),
    ).toBeTruthy();
  });

  it("offers the database server classes with the state of a class that no controller accepted, and saves the choice", async () => {
    const { applyChange } = renderEditor("production");
    const list = screen.getByRole("group", { name: "Database server classes" });
    expect(within(list).getByText("cloudnative-pg")).toBeTruthy();
    expect(
      within(within(list).getByText("managed").closest("label")!).getByText(
        "No controller accepted the class",
      ),
    ).toBeTruthy();
    expect(
      within(
        within(list).getByText("cloudnative-pg").closest("label")!,
      ).queryByText(/accepted/),
    ).toBeNull();
    fireEvent.click(
      within(
        within(list).getByText("cloudnative-pg").closest("label")!,
      ).getByRole("checkbox"),
    );
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const save = screen.getByRole("button", { name: "Save" });
    await waitFor(() => expect(save).toHaveProperty("disabled", false));
    fireEvent.click(save);
    await waitFor(() => expect(applyChange).toHaveBeenCalledTimes(1));
    expect(applyChange.mock.calls[0][0].apply[0].spec).toMatchObject({
      databaseServerClasses: ["cloudnative-pg"],
    });
  });

  it("lists the search server classes and writes spec.searchServerClasses", async () => {
    const { applyChange } = renderEditor("production");
    const list = screen.getByRole("group", { name: "Search server classes" });
    expect(
      within(list).getByText(
        "No class is allowed, so the built-in search server of a new claim can use none.",
      ),
    ).toBeTruthy();
    fireEvent.click(
      within(within(list).getByText("eck").closest("label")!).getByRole(
        "checkbox",
      ),
    );
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const save = screen.getByRole("button", { name: "Save" });
    await waitFor(() => expect(save).toHaveProperty("disabled", false));
    fireEvent.click(save);
    await waitFor(() => expect(applyChange).toHaveBeenCalledTimes(1));
    expect(applyChange.mock.calls[0][0].apply[0].spec).toMatchObject({
      searchServerClasses: ["eck"],
    });
  });

  it("notes a search server class that is not accepted", () => {
    const sources = environmentFixtures();
    sources.searchServerClasses.push({
      apiVersion: "core.camunda.io/v1",
      kind: "SearchServerClass",
      metadata: { name: "refused" },
      spec: { controller: "camunda.io/eck" },
      status: {
        conditions: [
          {
            type: "Accepted",
            status: "False",
            reason: "InvalidParameters",
            message: "The settings do not exist",
            lastTransitionTime: "2026-01-01T00:00:00Z",
          },
        ],
      },
    });
    renderEditor("production", sources);
    const list = screen.getByRole("group", { name: "Search server classes" });
    expect(
      within(within(list).getByText("refused").closest("label")!).getByText(
        "The settings do not exist",
      ),
    ).toBeTruthy();
    expect(
      within(within(list).getByText("eck").closest("label")!).queryByText(
        /accepted|exist/,
      ),
    ).toBeNull();
  });

  it("says that no search server class exists", () => {
    const sources = environmentFixtures();
    sources.searchServerClasses = [];
    renderEditor("production", sources);
    const list = screen.getByRole("group", { name: "Search server classes" });
    expect(
      within(list).getByText("No search server class exists."),
    ).toBeTruthy();
  });

  it("says that an empty list allows no release and no cluster preset", () => {
    const sources = environmentFixtures();
    sources.environments[0].spec.releases = undefined;
    sources.environments[0].spec.presets = undefined;
    renderEditor("production", sources);
    expect(
      screen.getByText("No release is allowed, so a claim can use none."),
    ).toBeTruthy();
    expect(
      screen.getByText(
        "No cluster preset is allowed, so a cluster claim can use none.",
      ),
    ).toBeTruthy();
  });
});

it("sets the allowed management releases and default without changing the cluster release", async () => {
  const sources = environmentFixtures();
  sources.managementReleases = [
    {
      apiVersion: "core.camunda.io/v1",
      kind: "CamundaManagementRelease",
      metadata: { name: "canary" },
      spec: { identity: { version: "8.10.7" } },
    },
  ];
  const { applyChange } = renderEditor("production", sources);
  fireEvent.click(checkbox("canary"));
  fireEvent.change(screen.getByLabelText("Default management release"), {
    target: { value: "canary" },
  });
  fireEvent.click(checkbox("canary"));
  expect(
    screen
      .getByLabelText("Default management release")
      .getAttribute("aria-invalid"),
  ).toBe("true");
  fireEvent.click(checkbox("canary"));
  fireEvent.click(screen.getByRole("button", { name: "Review" }));
  const save = screen.getByRole("button", { name: "Save" });
  await waitFor(() => expect(save).toHaveProperty("disabled", false));
  fireEvent.click(save);
  await waitFor(() => expect(applyChange).toHaveBeenCalledTimes(1));
  expect(applyChange.mock.calls[0][0].apply[0].spec).toMatchObject({
    releases: { allowed: ["8.9.22", "8.9.23"], default: "8.9.23" },
    managementReleases: { allowed: ["canary"], default: "canary" },
  });
});
