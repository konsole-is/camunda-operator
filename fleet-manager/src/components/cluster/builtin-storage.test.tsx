// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { PersonProvider } from "@/components/auth/person-context";
import type { Resource } from "@/lib/k8s/kinds";
import { carl } from "../../../test/fakes/people";
import { BuiltinStorage } from "./builtin-storage";
import { fixtureCondition, requestNow } from "./request-fixtures";

afterEach(cleanup);

function databaseServer(status?: object): Resource<"DatabaseServer"> {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServer",
    metadata: { namespace: "team-a", name: "orders-db" },
    spec: { class: "cloudnative-pg", databaseServerConfig: "orders-db" },
    ...(status && { status }),
  } as unknown as Resource<"DatabaseServer">;
}

function serverClass(
  accepted?: "True" | "False",
): Resource<"DatabaseServerClass"> {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServerClass",
    metadata: { name: "cloudnative-pg" },
    spec: { controller: "camunda.io/cloudnative-pg" },
    ...(accepted && {
      status: {
        conditions: [
          fixtureCondition(
            "Accepted",
            accepted,
            accepted === "True" ? "Accepted" : "InvalidParameters",
          ),
        ],
      },
    }),
  } as unknown as Resource<"DatabaseServerClass">;
}

function searchServer(status?: object): Resource<"SearchServer"> {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "SearchServer",
    metadata: { namespace: "team-a", name: "orders-search" },
    spec: { class: "eck", engine: "elasticsearch" },
    ...(status && { status }),
  } as unknown as Resource<"SearchServer">;
}

function searchServerClass(
  accepted?: "True" | "False",
): Resource<"SearchServerClass"> {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "SearchServerClass",
    metadata: { name: "eck" },
    spec: { controller: "camunda.io/eck" },
    ...(accepted && {
      status: {
        conditions: [
          fixtureCondition(
            "Accepted",
            accepted,
            accepted === "True" ? "Accepted" : "ECKNotInstalled",
          ),
        ],
      },
    }),
  } as unknown as Resource<"SearchServerClass">;
}

const term = (box: HTMLElement, label: string) =>
  within(box).getByText(label, { selector: "dt" }).nextElementSibling
    ?.textContent;

describe("BuiltinStorage", () => {
  it("shows the class, version, earliest restore point, recovery, and conditions of a DatabaseServer", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object: databaseServer({
            version: "17.5",
            reachableFrom: "2026-11-10T09:58:00Z",
            recovery: {
              requestID: "3f2b1c4d",
              targetTime: "2026-11-15T07:30:00Z",
              startedAt: "2026-11-15T07:31:00Z",
              contract: "orders-db",
              requestedBy: "orders",
            },
            conditions: [fixtureCondition("Ready", "False", "ArchiveFailing")],
          }),
          serverClass: serverClass("True"),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "DatabaseServer" });
    expect(term(box, "Class")).toBe("cloudnative-pg");
    expect(
      within(box)
        .getByRole("link", { name: "cloudnative-pg" })
        .getAttribute("href"),
    ).toBe("/setup/database-classes/cloudnative-pg");
    expect(term(box, "Version")).toBe("17.5");
    expect(term(box, "Earliest restore point")).toBe("2026-11-10T09:58:00Z");
    expect(term(box, "Recovery request")).toBe("3f2b1c4d");
    expect(term(box, "Recovery target")).toBe("2026-11-15T07:30:00Z");
    expect(term(box, "Recovery started")).toBe("2026-11-15T07:31:00Z");
    expect(within(box).getByText("ArchiveFailing")).toBeTruthy();
    expect(within(box).queryByText("Snapshot repository")).toBeNull();
    expect(within(box).queryByText("Not used by the class")).toBeNull();
    expect(within(box).queryByText("No volumes reported yet")).toBeNull();
  });

  it("lists each field that the class does not use", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object: databaseServer({
            ignoredFields: ["size.instanceClass", "storage.encryption"],
          }),
          serverClass: serverClass("True"),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "DatabaseServer" });
    expect(
      within(
        within(box).getByRole("list", {
          name: "Fields that the class does not use",
        }),
      )
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual(["spec.size.instanceClass", "spec.storage.encryption"]);
  });

  it("lists the PostgreSQL parameters that the server runs, from its status", () => {
    const object = databaseServer({
      parameters: { work_mem: "16MB", log_min_duration_statement: "1s" },
      conditions: [
        fixtureCondition(
          "ParametersReady",
          "False",
          "ParameterRefused",
          "The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it.",
        ),
      ],
    });
    // The spec can run ahead of the status, so the table never reads it.
    object.spec.parameters = { work_mem: "32MB", log_destination: "stderr" };
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object,
          serverClass: serverClass("True"),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "DatabaseServer" });
    const table = within(box).getByRole("table", {
      name: "PostgreSQL parameters",
    });
    expect(
      within(table)
        .getAllByRole("row")
        .slice(1)
        .map((row) => row.textContent),
    ).toEqual(["log_min_duration_statement1s", "work_mem16MB"]);
    expect(
      within(box).getByText(/A change of some parameters restarts/),
    ).toBeTruthy();
    expect(within(box).getByText("ParametersReady")).toBeTruthy();
  });

  it("shows no parameter table for a server that runs none", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object: databaseServer({}),
          serverClass: serverClass("True"),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "DatabaseServer" });
    expect(
      within(box).queryByRole("table", { name: "PostgreSQL parameters" }),
    ).toBeNull();
  });

  it("names parameters that are not a map of texts", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object: databaseServer({ parameters: { max_connections: 300 } }),
          serverClass: serverClass("True"),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "DatabaseServer" });
    expect(
      within(box).getByText("The parameters are not a map of texts."),
    ).toBeTruthy();
  });

  it.each([
    [
      "has no Accepted condition",
      serverClass(),
      "No controller accepted the class",
    ],
    ["is not accepted", serverClass("False"), "InvalidParameters"],
    ["does not exist", undefined, "The class does not exist"],
  ])("says so beside the class when the class %s", (_, cls, text) => {
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object: databaseServer(),
          ...(cls && { serverClass: cls }),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "DatabaseServer" });
    expect(term(box, "Class")).toBe(`cloudnative-pg${text}`);
    expect(
      within(box).queryAllByRole("link", { name: "cloudnative-pg" }),
    ).toHaveLength(cls ? 1 : 0);
  });

  it("says Not known for the state of the class while the classes are not read", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object: databaseServer(),
        }}
        unread={["DatabaseServerClass"]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "DatabaseServer" });
    expect(term(box, "Class")).toBe("cloudnative-pgNot known");
    expect(within(box).queryByRole("link")).toBeNull();
  });

  it("shows the class, version, snapshot repository, and volumes of a SearchServer", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "SearchServer",
          name: "orders-search",
          object: searchServer({
            version: "9.4.1",
            snapshotRepository: "orders-search",
            ignoredFields: ["size.instanceClass"],
            volumes: [
              {
                name: "elasticsearch-data-orders-search-es-default-0",
                capacity: "50Gi",
              },
            ],
            conditions: [fixtureCondition("Ready", "True", "Healthy")],
          }),
          serverClass: searchServerClass("True"),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "SearchServer" });
    expect(
      within(box).getByText("orders-search", { selector: "span" }),
    ).toBeTruthy();
    expect(term(box, "Class")).toBe("eck");
    expect(term(box, "Version")).toBe("9.4.1");
    expect(term(box, "Snapshot repository")).toBe("orders-search");
    expect(
      within(
        within(box).getByRole("list", {
          name: "Fields that the class does not use",
        }),
      )
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual(["spec.size.instanceClass"]);
    expect(
      within(box).getByRole("row", {
        name: "elasticsearch-data-orders-search-es-default-0 50Gi",
      }),
    ).toBeTruthy();
    expect(
      within(box).getByRole("list", { name: "orders-search conditions" })
        .textContent,
    ).toContain("Healthy");
    expect(within(box).queryByText("Earliest restore point")).toBeNull();
    expect(within(box).queryByText("Recovery request")).toBeNull();
  });

  it("links the class of a SearchServer to the page of its search class", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "SearchServer",
          name: "orders-search",
          object: searchServer(),
          serverClass: searchServerClass("True"),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "SearchServer" });
    expect(
      within(box).getByRole("link", { name: "eck" }).getAttribute("href"),
    ).toBe("/setup/search-classes/eck");
  });

  it("names the class to a cluster manager without a link", () => {
    render(
      <PersonProvider person={carl}>
        <BuiltinStorage
          storage={{
            kind: "SearchServer",
            name: "orders-search",
            object: searchServer(),
            serverClass: searchServerClass("True"),
          }}
          unread={[]}
          now={requestNow}
        />
      </PersonProvider>,
    );
    const box = screen.getByRole("region", { name: "SearchServer" });
    expect(term(box, "Class")).toBe("eck");
    expect(within(box).queryByRole("link")).toBeNull();
  });

  it("gives no link while the class of the SearchServer does not exist", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "SearchServer",
          name: "orders-search",
          object: searchServer(),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "SearchServer" });
    expect(term(box, "Class")).toContain("eck");
    expect(within(box).queryByRole("link", { name: "eck" })).toBeNull();
  });

  it("renders no search class link for a cluster on a relational database", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object: databaseServer(),
          serverClass: serverClass("True"),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    expect(screen.queryByRole("region", { name: "SearchServer" })).toBeNull();
    expect(
      screen
        .queryAllByRole("link")
        .filter((l) =>
          l.getAttribute("href")?.startsWith("/setup/search-classes"),
        ),
    ).toEqual([]);
  });

  it("says beside the class of a SearchServer when no controller accepted it", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "SearchServer",
          name: "orders-search",
          object: searchServer(),
          serverClass: searchServerClass("False"),
        }}
        unread={["DatabaseServerClass"]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "SearchServer" });
    expect(term(box, "Class")).toBe("eckECKNotInstalled");
  });

  it("shows Not known for the class state while SearchServerClass is unread", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "SearchServer",
          name: "orders-search",
          object: searchServer(),
        }}
        unread={["SearchServerClass"]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "SearchServer" });
    expect(term(box, "Class")).toBe("eckNot known");
  });

  it("says Not reported yet for a field that the status does not hold", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object: databaseServer(),
          serverClass: serverClass("True"),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "DatabaseServer" });
    expect(term(box, "Version")).toBe("Not reported yet");
    expect(term(box, "Earliest restore point")).toBe("Not reported yet");
    expect(term(box, "Recovery request")).toBe("Not reported yet");
  });

  it("reads no key of status.provider", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "DatabaseServer",
          name: "orders-db",
          object: databaseServer({
            provider: { archive: { reachableFrom: "2026-11-10T09:58:00Z" } },
          }),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "DatabaseServer" });
    expect(term(box, "Earliest restore point")).toBe("Not reported yet");
  });

  it("shows no health, node, disk, or connection number", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "SearchServer",
          name: "orders-search",
          object: searchServer({ version: "8.19.2" }),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const text = screen.getByRole("region", {
      name: "SearchServer",
    }).textContent;
    expect(text).not.toMatch(/health|nodes|disk|connections|instances/i);
  });

  it("names a value of the wrong type and keeps the box", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "SearchServer",
          name: "orders-search",
          object: searchServer({ version: 8, volumes: "data-0" }),
        }}
        unread={[]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "SearchServer" });
    expect(within(box).getByText("The version is not a text.")).toBeTruthy();
    expect(within(box).getByText("The volumes are not a list.")).toBeTruthy();
  });

  it("marks the conditions Not known and names the kind while it is not read", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "SearchServer",
          name: "orders-search",
          object: searchServer({
            conditions: [fixtureCondition("Ready", "True", "Healthy")],
          }),
        }}
        unread={["SearchServer"]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "SearchServer" });
    expect(
      within(box).getByText(
        "Not known: the fleet manager has no current list of SearchServer.",
      ),
    ).toBeTruthy();
    expect(within(box).getByText("Ready: Not known")).toBeTruthy();
    expect(within(box).queryByText("Healthy")).toBeNull();
  });

  it("says Not known, never Not reported yet or No volumes, for a missing field while the kind is not read", () => {
    render(
      <BuiltinStorage
        storage={{
          kind: "SearchServer",
          name: "orders-search",
          object: searchServer({}),
        }}
        unread={["SearchServer"]}
        now={requestNow}
      />,
    );
    const box = screen.getByRole("region", { name: "SearchServer" });
    expect(term(box, "Version")).toBe("Not known");
    expect(within(box).queryByText("Not reported yet")).toBeNull();
    expect(within(box).queryByText("No volumes reported yet")).toBeNull();
  });

  it("names the kind of an object that is not read yet, and shows nothing for one that is not in the namespace", () => {
    const storage = {
      kind: "SearchServer" as const,
      name: "orders-search",
    };
    const { rerender } = render(
      <BuiltinStorage
        storage={storage}
        unread={["SearchServer"]}
        now={requestNow}
      />,
    );
    expect(
      screen.getByText(
        "Not known: the fleet manager has no current list of SearchServer.",
      ),
    ).toBeTruthy();
    rerender(<BuiltinStorage storage={storage} unread={[]} now={requestNow} />);
    expect(screen.queryByRole("region", { name: "SearchServer" })).toBeNull();
  });
});
