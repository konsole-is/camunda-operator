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
import { CloudNativePGSettingsEditor } from "./cloudnativepg-settings-editor";
import { classFixtures } from "./fixtures";
import type { ClassSources } from "@/lib/serverclass/kinds";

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
// with its schedule.
function sources(
  resourceVersion: string,
  schedule: string,
): ClassSources<"database"> {
  const lists = classFixtures();
  lists.settings[0].metadata.resourceVersion = resourceVersion;
  lists.settings[0].spec.archive = { baseBackupSchedule: schedule };
  return lists;
}

function editor(lists: ClassSources<"database">) {
  return (
    <GitPushesProvider>
      <CloudNativePGSettingsEditor
        name="default"
        sources={lists}
        errors={[]}
        mode="direct"
        actions={actions}
      />
    </GitPushesProvider>
  );
}

describe("CloudNativePGSettingsEditor and a newer copy of the settings", () => {
  it("shows the newer copy before the first edit", () => {
    const view = render(editor(sources("1", "0 0 2 * * *")));

    view.rerender(editor(sources("2", "0 0 4 * * *")));

    expect(
      (screen.getByLabelText("Base backup schedule") as HTMLInputElement).value,
    ).toBe("0 0 4 * * *");
  });

  it.each([
    [
      "text in Node affinity that does not parse",
      (form: HTMLElement) =>
        fireEvent.change(within(form).getByLabelText("Node affinity"), {
          target: { value: "required: [" },
        }),
      () =>
        (screen.getByLabelText("Node affinity") as HTMLTextAreaElement).value,
      "required: [",
    ],
    [
      "a pod label with a value and no key",
      (form: HTMLElement) => {
        const labels = within(form).getByRole("group", { name: "Pod labels" });
        fireEvent.click(
          within(labels).getByRole("button", { name: "Add an entry" }),
        );
        fireEvent.change(within(labels).getByLabelText("Value"), {
          target: { value: "data" },
        });
      },
      () =>
        (
          within(
            screen.getByRole("group", { name: "Pod labels" }),
          ).getByLabelText("Value") as HTMLInputElement
        ).value,
      "data",
    ],
  ] as const)(
    "keeps %s when a newer copy comes",
    (_case, type, read, typed) => {
      const view = render(editor(sources("1", "0 0 2 * * *")));
      type(document.body);

      view.rerender(editor(sources("2", "0 0 4 * * *")));

      expect(read()).toBe(typed);
      expect(
        (screen.getByLabelText("Base backup schedule") as HTMLInputElement)
          .value,
      ).toBe("0 0 2 * * *");
    },
  );
});
