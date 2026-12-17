import type { ReactElement } from "react";
import { describe, expect, it, vi } from "vitest";
import { SERVER_CLASS_KINDS } from "@/lib/serverclass/kinds";
import { ClassListRoute, ClassPageRoute } from "./routes";

vi.mock("server-only", () => ({}));
vi.mock("@/lib/k8s/class-snapshot", () => ({
  loadClassSnapshot: vi.fn(async () => ({
    classes: [],
    servers: [],
    settings: [],
  })),
  loadClassPage: vi.fn(async () => ({
    initial: { classes: [], servers: [], settings: [] },
  })),
}));

// React passes the props of a client component from the server to the
// browser as data, so a prop must survive structuredClone: a function
// does not.
describe.each(SERVER_CLASS_KINDS.map((kind) => [kind.name, kind] as const))(
  "the routes of the %s classes",
  (_name, kind) => {
    it("give the list a client component only props that cross to the browser", async () => {
      const element = (await ClassListRoute({ kind })) as ReactElement;
      expect(() => structuredClone(element.props)).not.toThrow();
    });

    it("give the page of a class a client component only props that cross to the browser", async () => {
      const element = (await ClassPageRoute({
        kind,
        name: "default",
      })) as ReactElement;
      expect(() => structuredClone(element.props)).not.toThrow();
    });
  },
);
