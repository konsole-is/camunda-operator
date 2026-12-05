// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  ConnectionList,
  ConnectionListLive,
  type ContractRow,
  contractRows,
} from "./connection-list";
import {
  MANAGEMENT_CLUSTER_LABEL,
  MANAGEMENT_CLUSTER_NAMESPACE_LABEL,
} from "@/lib/labels";
import { ownerName } from "@/lib/labels/owner-name";
import { connectionFixtures } from "./fixtures";
import { CONNECTION_SOURCE_KINDS } from "./source-kinds";
import { kindWords } from "./draft";
import { CONNECTION_TABS, type ConnectionTab, newContractHref } from "./tabs";

const failing = vi.hoisted(() => ({ kind: "", fresh: [] as string[] }));
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
    ...(kind === failing.kind && { error: `${kind} is forbidden` }),
  }),
  useWatchesFresh: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => failing.fresh.includes(kind)),
  // A watch that is not fresh here never answered and is overdue.
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists
      .map(({ kind }) => failing.fresh.includes(kind))
      .map((fresh) => !fresh),
}));

vi.mock("next/navigation", () => ({
  useSearchParams: () => new URLSearchParams(),
}));

afterEach(() => {
  cleanup();
  failing.kind = "";
  failing.fresh = [];
});

const ALL_KINDS = Object.values(CONNECTION_SOURCE_KINDS);

function rowsOf(): Record<ConnectionTab, ContractRow[]> {
  const sources = connectionFixtures();
  return Object.fromEntries(
    CONNECTION_TABS.map((t) => [t.value, contractRows(sources, t.kind)]),
  ) as Record<ConnectionTab, ContractRow[]>;
}

function show(tab: ConnectionTab, errors = []) {
  render(
    <ConnectionList
      tab={tab}
      rows={rowsOf()}
      errors={errors}
      onTab={vi.fn()}
    />,
  );
}

function rowOf(name: string): HTMLElement {
  return screen.getByRole("link", { name }).closest("tr")!;
}

describe("ConnectionList", () => {
  it.each(CONNECTION_TABS)("links the create page from the tab $value", (t) => {
    show(t.value);
    expect(
      within(screen.getByRole("tabpanel"))
        .getByRole("link", { name: `New ${kindWords(t.kind)} contract` })
        .getAttribute("href"),
    ).toBe(newContractHref(t.value));
  });

  it("has the five tabs, including Databases", () => {
    show("object-storage");
    expect(screen.getAllByRole("tab").map((t) => t.textContent)).toEqual([
      "Object storage",
      "Search engines",
      "Database servers",
      "Databases",
      "Management Identity",
    ]);
  });

  it("shows each writer of the Object storage tab", () => {
    show("object-storage");
    expect(within(rowOf("backups")).getByText("Created by hand")).toBeTruthy();
    expect(
      within(rowOf("orders-backup")).getByText("Registration aws-s3"),
    ).toBeTruthy();
    expect(
      within(rowOf("old-backup")).getByText("Kept from aws-s3"),
    ).toBeTruthy();
  });

  it("shows the owner of a search engine contract", () => {
    show("search");
    expect(
      within(rowOf("orders-es")).getByText("ElasticsearchCluster orders-es"),
    ).toBeTruthy();
  });

  it("shows the plane of a Management Identity contract, without a Namespace column", () => {
    show("management-identity");
    expect(
      within(rowOf("plane-a-optimize")).getByText(
        "Management plane platform/plane-a",
      ),
    ).toBeTruthy();
    expect(
      screen.queryByRole("columnheader", { name: /Namespace/ }),
    ).toBeNull();
  });

  it("shows the key facts of the kind", () => {
    show("database-servers");
    expect(screen.getByRole("columnheader", { name: /Host/ })).toBeTruthy();
    expect(within(rowOf("postgres")).getByText("pg.team-a:5432")).toBeTruthy();
  });

  it("links a contract to its page", () => {
    show("object-storage");
    expect(
      screen.getByRole("link", { name: "backups" }).getAttribute("href"),
    ).toBe("/setup/connections/object-storage/team-a/backups");
  });

  it("counts the users of a contract", () => {
    show("database-servers");
    const cells = within(rowOf("postgres")).getAllByRole("cell");
    const users = screen
      .getAllByRole("columnheader")
      .findIndex((h) => h.textContent?.startsWith("Users"));
    expect(cells[users].textContent).toBe("2");
  });

  it("says in the Users column that a user kind could not be read", () => {
    const sources = {
      ...connectionFixtures(),
      errors: [{ kind: "CamundaCluster", message: "forbidden" }],
    };
    render(
      <ConnectionList
        tab="object-storage"
        rows={{
          ...rowsOf(),
          "object-storage": contractRows(sources, "ObjectStorageConfig"),
        }}
        errors={sources.errors}
        onTab={vi.fn()}
      />,
    );
    expect(
      within(rowOf("backups")).getByText("Could not read CamundaCluster"),
    ).toBeTruthy();
  });

  it("filters by writer", async () => {
    show("object-storage");
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Writer" }),
      "Created by hand",
    );
    expect(screen.getByRole("link", { name: "backups" })).toBeTruthy();
    expect(screen.queryByRole("link", { name: "orders-backup" })).toBeNull();
    expect(screen.queryByRole("link", { name: "old-backup" })).toBeNull();
  });

  it("shows the Ready of the contract", () => {
    show("database-servers");
    expect(
      within(rowOf("postgres")).getByText("Not ready · ConnectionFailed"),
    ).toBeTruthy();
    cleanup();
    show("object-storage");
    expect(within(rowOf("backups")).getByText("Ready")).toBeTruthy();
  });

  it("shows the read errors above the tabs", () => {
    render(
      <ConnectionList
        tab="object-storage"
        rows={rowsOf()}
        errors={[{ kind: "DatabaseServer", message: "forbidden" }]}
        onTab={vi.fn()}
      />,
    );
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read DatabaseServer: forbidden",
    );
  });

  it("says that a tab has no contract", () => {
    render(
      <ConnectionList
        tab="databases"
        rows={{ ...rowsOf(), databases: [] }}
        errors={[]}
        onTab={vi.fn()}
      />,
    );
    expect(screen.getByText("No databases contract yet.")).toBeTruthy();
  });

  it("does not say that a tab has no contract while its kind is not read", () => {
    render(
      <ConnectionList
        tab="object-storage"
        rows={{ ...rowsOf(), "object-storage": [] }}
        errors={[{ kind: "ObjectStorageConfig", message: "forbidden" }]}
        onTab={vi.fn()}
      />,
    );
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read ObjectStorageConfig: forbidden",
    );
    expect(screen.queryByText(/contract yet/)).toBeNull();
    expect(screen.queryByText(/No rows match/)).toBeNull();
  });
});

describe("contractRows", () => {
  it("names the sections in the Users column of a contract that a slot output can name while they cannot be read", () => {
    failing.fresh = ALL_KINDS;
    failing.kind = "PluginSection";
    render(<ConnectionListLive initial={connectionFixtures()} />);
    expect(
      within(rowOf("backups")).getByText("Could not read PluginSection"),
    ).toBeTruthy();
  });

  it("says in the Users column that the users are not known while a custom request has no outputs for its spec yet", () => {
    failing.fresh = ALL_KINDS;
    const initial = connectionFixtures();
    initial.requests = [
      {
        ...initial.requests[0],
        metadata: { namespace: "team-a", name: "orders-archive" },
        spec: { ...initial.requests[0].spec, registration: "acme-s3" },
        status: {},
      },
    ];
    render(<ConnectionListLive initial={initial} />);
    expect(
      within(rowOf("backups")).getByText(
        "The users are not known. PluginRequest team-a/orders-archive has not given its outputs for its current spec yet.",
      ),
    ).toBeTruthy();
  });

  it("names a missing section as the cause in the Users column, as the page of the contract does", () => {
    failing.fresh = ALL_KINDS;
    const initial = connectionFixtures();
    initial.requests = [
      {
        ...initial.requests[0],
        metadata: { namespace: "team-a", name: "orders-archive" },
        spec: {
          ...initial.requests[0].spec,
          section: "archive",
          registration: "acme-s3",
        },
        status: {},
      },
    ];
    render(<ConnectionListLive initial={initial} />);
    expect(
      within(rowOf("backups")).getByText(
        "The users are not known. The section archive of PluginRequest team-a/orders-archive does not exist.",
      ),
    ).toBeTruthy();
  });

  it("does not say that the section of a request does not exist while PluginSection cannot be read", () => {
    failing.fresh = ALL_KINDS;
    failing.kind = "PluginSection";
    const initial = connectionFixtures();
    initial.sections = [];
    initial.requests = [
      {
        ...initial.requests[0],
        metadata: { namespace: "team-a", name: "orders-archive" },
        spec: { ...initial.requests[0].spec, registration: "acme-s3" },
        status: {},
      },
    ];
    render(<ConnectionListLive initial={initial} />);
    const row = rowOf("backups");
    expect(within(row).getByText("Could not read PluginSection")).toBeTruthy();
    expect(within(row).queryByText(/does not exist/)).toBeNull();
    expect(within(row).queryByText(/not known/i)).toBeNull();
  });

  it("does not say that the section of a request does not exist while the PluginSection list is not current, and says that the users are not known", () => {
    failing.fresh = ALL_KINDS.filter((k) => k !== "PluginSection");
    const initial = connectionFixtures();
    initial.sections = [];
    initial.requests = [
      {
        ...initial.requests[0],
        metadata: { namespace: "team-a", name: "orders-archive" },
        spec: { ...initial.requests[0].spec, registration: "acme-s3" },
        status: {},
      },
    ];
    render(<ConnectionListLive initial={initial} />);
    const row = rowOf("backups");
    expect(within(row).queryByText(/does not exist/)).toBeNull();
    expect(within(row).getByText("Could not read PluginSection")).toBeTruthy();
  });

  it("does not wait for a request while PluginRequest cannot be read", () => {
    failing.fresh = ALL_KINDS;
    failing.kind = "PluginRequest";
    const initial = connectionFixtures();
    initial.requests = [
      {
        ...initial.requests[0],
        metadata: { namespace: "team-a", name: "orders-archive" },
        spec: { ...initial.requests[0].spec, registration: "acme-s3" },
        status: {},
      },
    ];
    render(<ConnectionListLive initial={initial} />);
    const row = rowOf("backups");
    expect(within(row).getByText("Could not read PluginRequest")).toBeTruthy();
    expect(within(row).queryByText(/has not given its outputs/)).toBeNull();
  });

  it("does not wait for a custom request that is being deleted", () => {
    failing.fresh = ALL_KINDS;
    const initial = connectionFixtures();
    initial.requests = [
      {
        ...initial.requests[0],
        metadata: {
          namespace: "team-a",
          name: "orders-archive",
          deletionTimestamp: "2026-11-18T10:00:00Z" as unknown as Date,
        },
        spec: { ...initial.requests[0].spec, registration: "acme-s3" },
        status: {},
      },
    ];
    render(<ConnectionListLive initial={initial} />);
    expect(within(rowOf("backups")).queryByText(/not known/i)).toBeNull();
  });

  it("treats a plugin output as managed while the requests are not known", () => {
    failing.kind = "PluginRequest";
    render(<ConnectionListLive initial={connectionFixtures()} />);
    expect(
      within(rowOf("old-backup")).getByText("Registration aws-s3"),
    ).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toContain("PluginRequest");
  });

  it("treats a plugin output as managed while the first read of the requests failed", () => {
    render(
      <ConnectionListLive
        initial={{
          ...connectionFixtures(),
          requests: [],
          readErrors: [{ kind: "PluginRequest", message: "forbidden" }],
        }}
      />,
    );
    expect(
      within(rowOf("orders-backup")).getByText("Registration aws-s3"),
    ).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read PluginRequest: forbidden",
    );
  });

  it("drops a first read error once the watch of its kind answers", () => {
    failing.fresh = ["PluginRequest"];
    render(
      <ConnectionListLive
        initial={{
          ...connectionFixtures(),
          readErrors: [{ kind: "PluginRequest", message: "forbidden" }],
        }}
      />,
    );
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("names the plane of a long name by the plane object", () => {
    const name = `plane-${"a".repeat(70)}`;
    const sources = connectionFixtures();
    const contract = sources.managementAuthConfigs[0];
    contract.metadata.labels = {
      ...contract.metadata.labels,
      [MANAGEMENT_CLUSTER_LABEL]: ownerName(name),
      [MANAGEMENT_CLUSTER_NAMESPACE_LABEL]: "platform",
    };
    sources.planes = [
      {
        kind: "CamundaManagementCluster",
        metadata: { namespace: "platform", name },
        spec: {},
      } as unknown as (typeof sources.planes)[number],
    ];
    expect(contractRows(sources, "ManagementAuthConfig")[0].writer).toEqual({
      by: "plane",
      namespace: "platform",
      name,
    });
  });

  it("gives each contract of the kind one row, with its writer", () => {
    expect(
      contractRows(connectionFixtures(), "ObjectStorageConfig").map((r) => [
        r.ref.name,
        r.writer.by,
        r.users,
      ]),
    ).toEqual([
      ["backups", "hand", 1],
      ["old-backup", "kept", 0],
      ["orders-backup", "registration", 0],
    ]);
  });
});
