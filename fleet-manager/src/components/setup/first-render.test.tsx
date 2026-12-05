import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { renderToString } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { ClassDetailLive } from "./database-classes/class-detail";
import { classFixtures } from "./database-classes/fixtures";
import { detailData } from "./plugins/fixtures";
import { RegistrationDetailLive } from "./plugins/registration-detail";

// The server renders a page before any watch answers. Each line below says
// that a list is not current, so the first render must hold none of them.
const NOT_CURRENT = [
  "It can be old",
  "Not known:",
  "Not read:",
  "no current list",
];

const serverRender = (page: ReactNode) =>
  renderToString(
    <QueryClientProvider client={new QueryClient()}>
      {page}
    </QueryClientProvider>,
  );

describe("the first render of a Setup detail page", () => {
  it("says of no list of the class page that it is not current", () => {
    const html = serverRender(
      <ClassDetailLive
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
        initial={detailData("elasticsearch")}
        tab="about"
        now="2026-11-13T09:00:00Z"
      />,
    );
    expect(html).toContain("elasticsearch");
    for (const text of NOT_CURRENT) expect(html).not.toContain(text);
  });
});
