// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import type { ClassSources } from "@/lib/serverclass/kinds";
import { ECKSettingsEditor } from "./eck-settings-editor";
import { searchClassFixtures } from "./fixtures";

vi.mock("next/navigation", () => ({ useRouter: () => ({ push: vi.fn() }) }));

afterEach(cleanup);

const actions = {
  previewChange: vi.fn(async () => ({ objects: [], errors: [] })),
  applyChange: vi.fn(async () => ({
    ok: true as const,
    mode: "direct" as const,
  })),
};

// sources gives the fixtures with the settings default at resourceVersion,
// with its exporter image.
function sources(
  resourceVersion: string,
  image: string,
): ClassSources<"search"> {
  const lists = searchClassFixtures();
  lists.settings[0].metadata.resourceVersion = resourceVersion;
  lists.settings[0].spec.monitoring = { exporter: { image } };
  return lists;
}

function editor(lists: ClassSources<"search">, stale: string[] = []) {
  return (
    <GitPushesProvider>
      <ECKSettingsEditor
        name="default"
        sources={lists}
        errors={[]}
        stale={stale}
        mode="direct"
        actions={actions}
      />
    </GitPushesProvider>
  );
}

const image = () =>
  (screen.getByLabelText("Exporter image") as HTMLInputElement).value;

describe("ECKSettingsEditor", () => {
  it("shows a newer copy of the settings before the first edit", () => {
    const view = render(editor(sources("1", "exporter:1")));

    view.rerender(editor(sources("2", "exporter:2")));

    expect(image()).toBe("exporter:2");
  });

  it("keeps an edit when a newer copy comes", () => {
    const view = render(editor(sources("1", "exporter:1")));
    fireEvent.change(screen.getByLabelText("Exporter image"), {
      target: { value: "exporter:mine" },
    });

    view.rerender(editor(sources("2", "exporter:2")));

    expect(image()).toBe("exporter:mine");
  });

  it("keeps the review closed while an extra environment variable has no name", () => {
    render(editor(sources("1", "exporter:1")));
    fireEvent.change(screen.getByLabelText("Extra environment variables"), {
      target: { value: '- value: "1"' },
    });

    const bar = within(screen.getByRole("region", { name: "Unsaved changes" }));
    expect(bar.getByText("Fix 1 field before review.")).toBeTruthy();
    expect(
      (bar.getByRole("button", { name: "Review" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
  });

  it("says no number of servers while the list of servers is not current", () => {
    render(editor(sources("1", "exporter:1"), ["SearchServer"]));
    expect(screen.getByRole("note").textContent).toBe(
      "A change in Scheduling, Pods, Environment, or Keystore restarts the Elasticsearch nodes of each server of these classes. ECK restarts one node at a time. A change in Monitoring, or in what happens to the volumes when a server is deleted, restarts no node. A new StorageClass reaches only a server whose ECK resource does not exist yet.",
    );
  });

  it("says that the settings do not exist when the current list has no such object", () => {
    render(
      <GitPushesProvider>
        <ECKSettingsEditor
          name="gone"
          sources={searchClassFixtures()}
          errors={[]}
          mode="direct"
          actions={actions}
        />
      </GitPushesProvider>,
    );
    expect(screen.getByRole("alert").textContent).toBe(
      "The ECKSettings gone does not exist.",
    );
  });
});
