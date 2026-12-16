import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { renderToString } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import { DATABASE_CLASSES } from "@/lib/serverclass/kinds";
import { ClassDetailLive } from "./server-classes/class-detail";
import { CloudNativePGSettingsEditorLive } from "./database-classes/cloudnativepg-settings-editor";
import { classFixtures } from "./database-classes/fixtures";
import { EnvironmentEditorLive } from "./environments/environment-editor";
import { environmentFixtures } from "./environments/fixtures";
import { platformFixtures, twoMinorTable } from "./platform/fixtures";
import { PlatformDetailLive } from "./platform/platform-detail";
import { detailData } from "./plugins/fixtures";
import { RegistrationDetailLive } from "./plugins/registration-detail";
import { presetFixtures } from "./presets/fixtures";
import { PresetDetailLive } from "./presets/preset-detail";

vi.mock("next/navigation", () => ({ useRouter: () => ({ push: vi.fn() }) }));

// The server renders a page before any watch answers. Each line below says
// that a list is not current, so the first render must hold none of them.
const NOT_CURRENT = [
  "It can be old",
  "Not known:",
  "Not read:",
  "no current list",
  "users are not known",
  "fleet manager can read",
  "fleet manager cannot read",
];

const serverRender = (page: ReactNode) =>
  renderToString(
    <QueryClientProvider client={new QueryClient()}>
      <GitPushesProvider>{page}</GitPushesProvider>
    </QueryClientProvider>,
  );

const writes = {
  previewChange: async () => ({ objects: [], errors: [] }),
  applyChange: async () => ({ ok: true as const, mode: "direct" as const }),
};

describe("the first render of a Setup detail page", () => {
  it("says of no list of the class page that it is not current", () => {
    const html = serverRender(
      <ClassDetailLive
        kind={DATABASE_CLASSES}
        name="cloudnative-pg"
        initial={{ ...classFixtures(), readErrors: [] }}
      />,
    );
    expect(html).toContain("cloudnative-pg");
    for (const text of NOT_CURRENT) expect(html).not.toContain(text);
  });

  it("says of no list of the registration page that it is not current", () => {
    const html = serverRender(
      <RegistrationDetailLive
        initial={detailData("search-server")}
        tab="about"
        now="2026-11-13T09:00:00Z"
      />,
    );
    expect(html).toContain("search-server");
    for (const text of NOT_CURRENT) expect(html).not.toContain(text);
  });

  it("says of no list of the environment page that it is not current", () => {
    const html = serverRender(
      <EnvironmentEditorLive
        initial={{ ...environmentFixtures(), readErrors: [] }}
        name="production"
        mode="direct"
        actions={{
          ...writes,
          previewLabel: writes.previewChange,
          applyLabel: writes.applyChange,
        }}
      />,
    );
    expect(html).toContain("production");
    for (const text of NOT_CURRENT) expect(html).not.toContain(text);
  });

  it("says of no list of the platform config page that it is not current", () => {
    const html = serverRender(
      <PlatformDetailLive
        initial={{ ...platformFixtures(), readErrors: [] }}
        imagesTable={twoMinorTable}
        name="basic-lab"
        mode="direct"
        actions={writes}
      />,
    );
    expect(html).toContain("basic-lab");
    for (const text of NOT_CURRENT) expect(html).not.toContain(text);
  });

  it("says of no list of the CloudNativePG settings page that it is not current", () => {
    const html = serverRender(
      <CloudNativePGSettingsEditorLive
        name="default"
        initial={{ ...classFixtures(), readErrors: [] }}
        mode="direct"
        actions={writes}
      />,
    );
    expect(html).toContain("default");
    for (const text of NOT_CURRENT) expect(html).not.toContain(text);
  });

  it("says of no list of the preset page that it is not current", () => {
    const html = serverRender(
      <PresetDetailLive
        initial={{ ...presetFixtures(), readErrors: [] }}
        kind="CamundaClusterPreset"
        name="medium"
        secrets={{}}
        secretsUnread={[]}
        mode="direct"
        actions={writes}
      />,
    );
    expect(html).toContain("medium");
    for (const text of NOT_CURRENT) expect(html).not.toContain(text);
  });
});
