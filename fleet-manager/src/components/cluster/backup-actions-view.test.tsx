// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { applyBackupChange } from "@/app/fleet/clusters/[namespace]/[name]/actions";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import { Toast, useWriteToast } from "@/components/fleet/toast";
import { SESSION_ENDED } from "@/lib/auth/browser-session";
import type { WriteMode, WriteResult } from "@/lib/write/types";
import { FakeEventSource } from "../../../test/fakes/event-source";
import { managedCluster } from "../../../test/fakes/managed-cluster";
import { fakeSession } from "../../../test/fakes/session";
import { fakeWriter } from "../../../test/fakes/writer";
import type { BackupContext } from "./backup-actions";
import { BackupHeaderActions, BackupRowActions } from "./backup-actions-view";
import type {
  BackupRow,
  BackupStorage,
  RestoreInterval,
  ServerUse,
} from "./backups";

vi.mock("@/lib/write/writer", () => import("../../../test/fakes/writer"));

const es: BackupStorage = {
  kind: "search",
  bucket: { name: "backups", location: "s3://acme-backups" },
  repository: "camunda-backups",
  schedules: [],
};
const rdbms: BackupStorage = {
  kind: "rdbms",
  bucket: { name: "backups", location: "s3://acme-backups" },
  schedules: [],
};

const context = (over: Partial<BackupContext> = {}): BackupContext => ({
  namespace: "team-a",
  cluster: "orders",
  storage: es,
  backupNames: [],
  restoreNames: [],
  readingRestores: [],
  clusterVersion: "8.9.3",
  now: "2026-11-10T14:30:05Z",
  ...over,
});

const row = (over: Partial<BackupRow> = {}): BackupRow => ({
  kind: "LogicalBackupSearch",
  name: "nightly-1",
  origin: "Manual",
  started: "2026-11-10 02:00 UTC",
  finished: "2026-11-10 02:12 UTC",
  duration: "12m",
  phase: "Completed",
  tone: "ok",
  step: "-",
  version: "8.9.3",
  details: [],
  ...over,
});

// Page owns the toast of the page, as the edit host does.
function Page({ children }: { children: (show: Show) => ReactNode }) {
  const { toast, show, dismiss } = useWriteToast();
  return (
    <>
      {children(show)}
      {toast && <Toast result={toast} onDismiss={dismiss} />}
    </>
  );
}
type Show = ReturnType<typeof useWriteToast>["show"];

function renderPage(children: (show: Show) => ReactNode) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <GitPushesProvider>
        <Page>{children}</Page>
      </GitPushesProvider>
    </QueryClientProvider>,
  );
}

const header = (c: BackupContext = context()) =>
  renderPage((show) => (
    <BackupHeaderActions context={c} apply={applyBackupChange} show={show} />
  ));

const rowActions = (r: BackupRow, c: BackupContext = context()) =>
  renderPage((show) => (
    <BackupRowActions
      context={c}
      row={r}
      apply={applyBackupChange}
      show={show}
    />
  ));

const NAME = "orders-manual-20261110-143005";

beforeEach(() => {
  fakeWriter.reset();
  fakeWriter.objects = [managedCluster("team-a", "orders")];
  FakeEventSource.instances = [];
  vi.stubGlobal("EventSource", FakeEventSource);
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

async function startBackup() {
  await userEvent.click(screen.getByRole("button", { name: "Back up now" }));
  expect(screen.getByLabelText("Name")).toHaveProperty("value", NAME);
  await userEvent.click(screen.getByRole("button", { name: "Start backup" }));
}

const esBackup = {
  intent: "Back up orders",
  apply: [
    {
      apiVersion: "core.camunda.io/v1",
      kind: "LogicalBackupSearch",
      metadata: { name: NAME, namespace: "team-a" },
      spec: { clusterRef: { name: "orders" } },
    },
  ],
  create: [`LogicalBackupSearch/team-a/${NAME}`],
  directOnly: true,
};

describe("BackupHeaderActions", () => {
  it("back up now writes the exact search backup in direct mode", async () => {
    header();
    await startBackup();
    await waitFor(() => expect(fakeWriter.applied).toEqual([esBackup]));
    expect((await screen.findByRole("status")).textContent).toContain(
      `Backup ${NAME} created.`,
    );
    expect(screen.queryByLabelText("Name")).toBeNull();
  });

  it("back up now writes the same backup in Git mode and does not wait for GitOps", async () => {
    fakeWriter.reset("git" satisfies WriteMode);
    fakeWriter.objects = [managedCluster("team-a", "orders")];
    header();
    await startBackup();
    await waitFor(() => expect(fakeWriter.applied).toEqual([esBackup]));
    const status = await screen.findByRole("status");
    expect(status.textContent).toContain(`Backup ${NAME} created.`);
    expect(status.textContent).not.toContain("Waiting for GitOps to apply");
  });

  it("back up now writes an RDBMS backup for relational storage", async () => {
    header(context({ storage: rdbms }));
    await startBackup();
    await waitFor(() =>
      expect(fakeWriter.applied).toEqual([
        {
          intent: "Back up orders",
          apply: [
            {
              apiVersion: "core.camunda.io/v1",
              kind: "LogicalBackupRDBMS",
              metadata: { name: NAME, namespace: "team-a" },
              spec: { clusterRef: { name: "orders" } },
            },
          ],
          create: [`LogicalBackupRDBMS/team-a/${NAME}`],
          directOnly: true,
        },
      ]),
    );
  });

  it.each([
    [
      context({ running: { what: "Backup", name: "nightly-1" } }),
      "Backup nightly-1 is running. The new backup waits until it ends.",
    ],
    [
      context({
        suspension: "held",
        running: { what: "Restore", name: "r1" },
      }),
      "Restore r1 is running. The new backup waits until it ends.",
    ],
  ])(
    "back up now stays enabled with its note while a backup or a restore runs",
    async (c, note) => {
      header(c);
      const button = screen.getByRole("button", { name: "Back up now" });
      expect(button).toHaveProperty("disabled", false);
      await userEvent.click(button);
      expect(screen.getByText(note)).toBeTruthy();
    },
  );

  it.each([
    [
      context({ storage: { kind: "none", schedules: [] } }),
      "This cluster has no backup storage.",
    ],
    [
      context({
        storage: {
          kind: "search",
          missing: "SearchConfig orders-es",
          bucket: { name: "backups" },
          schedules: [],
        },
      }),
      "The SearchConfig orders-es does not exist. A search backup needs it.",
    ],
    [
      context({
        storage: {
          kind: "rdbms",
          missing: "DatabaseConfig orders-db",
          bucket: { name: "backups" },
          schedules: [],
        },
      }),
      "The DatabaseConfig orders-db does not exist. A PostgreSQL backup needs it.",
    ],
    [
      context({ suspension: "requested" }),
      "The cluster is suspended. A backup waits until it runs again, so resume the cluster first.",
    ],
    [
      context({ suspension: "StorageAlreadyAttached" }),
      "Another cluster holds the secondary storage of this cluster, so the operator keeps this cluster suspended, and a backup waits until it runs again. Give this cluster storage of its own, or delete the cluster that holds the storage.",
    ],
  ])(
    "back up now is disabled with its reason without backup storage, with unknown storage, and on a suspended cluster",
    (c, reason) => {
      header(c);
      const button = screen.getByRole("button", { name: "Back up now" });
      expect(button).toHaveProperty("disabled", true);
      const described = button.getAttribute("aria-describedby") ?? "";
      expect(document.getElementById(described)?.textContent).toBe(reason);
    },
  );

  it.each([
    [
      context({ suspension: "requested" }),
      "The cluster is suspended. A backup waits until it runs again, so resume the cluster first.",
    ],
    [
      context({ storage: { kind: "none", schedules: [] } }),
      "This cluster has no backup storage.",
    ],
  ])(
    "start backup turns off with the reason when back up now turns off while the form is open",
    async (off, reason) => {
      const client = new QueryClient();
      const page = (c: BackupContext) => (
        <QueryClientProvider client={client}>
          <GitPushesProvider>
            <Page>
              {(show) => (
                <BackupHeaderActions
                  context={c}
                  apply={applyBackupChange}
                  show={show}
                />
              )}
            </Page>
          </GitPushesProvider>
        </QueryClientProvider>
      );
      const { rerender } = render(page(context()));
      await userEvent.click(
        screen.getByRole("button", { name: "Back up now" }),
      );
      rerender(page(off));
      const start = screen.getByRole("button", { name: "Start backup" });
      expect(start).toHaveProperty("disabled", true);
      const described = start.getAttribute("aria-describedby") ?? "";
      expect(document.getElementById(described)?.textContent).toBe(reason);
    },
  );

  it("a taken name blocks Start backup", async () => {
    header(context({ backupNames: [NAME] }));
    await userEvent.click(screen.getByRole("button", { name: "Back up now" }));
    expect(
      screen.getByText(`A backup named ${NAME} exists. Choose another name.`),
    ).toBeTruthy();
    const start = screen.getByRole("button", { name: "Start backup" });
    expect(start).toHaveProperty("disabled", true);

    const field = screen.getByLabelText("Name");
    await userEvent.clear(field);
    await userEvent.type(field, "orders-before-upgrade");
    expect(start).toHaveProperty("disabled", false);
  });

  it("a refused backup keeps the form open and shows the error", async () => {
    fakeWriter.results = [
      {
        ok: false,
        errors: [{ code: "Invalid", message: "spec is immutable" }],
      },
    ];
    header();
    await startBackup();
    expect((await screen.findByRole("alert")).textContent).toContain(
      "spec is immutable",
    );
    expect(screen.getByLabelText("Name")).toHaveProperty("value", NAME);
  });

  it("cancel closes the form and writes nothing", async () => {
    header();
    await userEvent.click(screen.getByRole("button", { name: "Back up now" }));
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByLabelText("Name")).toBeNull();
    expect(fakeWriter.applied).toEqual([]);
  });

  it("change schedule links to the attachments of the Claim tab", () => {
    header();
    expect(
      screen
        .getByRole("link", { name: "Change schedule" })
        .getAttribute("href"),
    ).toBe("?tab=claim&section=attachments");
  });

  it("the header says that backups and restores skip Git", () => {
    header();
    expect(
      screen.getByText(
        "Backups and restores go straight to the cluster, also in Git mode.",
      ),
    ).toBeTruthy();
  });
});

describe("BackupRowActions", () => {
  it.each(["direct", "git"] as const)(
    "delete writes the exact delete of the backup in %s mode",
    async (mode) => {
      fakeWriter.reset(mode);
      fakeWriter.objects = [managedCluster("team-a", "orders")];
      rowActions(row({ kind: "LogicalBackupRDBMS" }));
      await userEvent.click(screen.getByRole("button", { name: "Delete" }));
      await userEvent.click(
        screen.getByRole("button", { name: "Delete backup" }),
      );
      await waitFor(() =>
        expect(fakeWriter.applied).toEqual([
          {
            intent: "Delete backup nightly-1",
            apply: [],
            delete: [
              {
                apiVersion: "core.camunda.io/v1",
                kind: "LogicalBackupRDBMS",
                namespace: "team-a",
                name: "nightly-1",
              },
            ],
            directOnly: true,
          },
        ]),
      );
      const status = await screen.findByRole("status");
      expect(status.textContent).toContain("Backup nightly-1 deleted.");
      expect(status.textContent).not.toContain("Waiting for GitOps to apply");
    },
  );

  it("the delete confirm lists the artifacts that go and what stays", async () => {
    rowActions(row({ kind: "LogicalBackupRDBMS", origin: "Scheduled" }));
    await userEvent.click(screen.getByRole("button", { name: "Delete" }));
    const confirm = screen.getByRole("group", { name: "Delete" });
    const items = within(confirm)
      .getAllByRole("listitem")
      .map((li) => li.textContent);
    expect(items).toEqual([
      "Backup nightly-1, with its database dump in the bucket.",
      "The Zeebe backups. Zeebe removes them after the retention window of the cluster.",
      "The other backups of the schedule. The schedule deletes the oldest of them beyond the counts it keeps.",
    ]);
    expect(fakeWriter.applied).toEqual([]);
  });
  it("delete is off with the name of the restore that reads the backup", async () => {
    rowActions(
      row(),
      context({
        readingRestores: [
          {
            name: "r1",
            kind: "LogicalBackupSearch",
            backup: "nightly-1",
          },
        ],
      }),
    );
    const button = screen.getByRole("button", { name: "Delete" });
    expect(button).toHaveProperty("disabled", true);
    const described = button.getAttribute("aria-describedby") ?? "";
    expect(document.getElementById(described)?.textContent).toBe(
      "Restore r1 reads this backup. Delete the backup after the restore ends.",
    );
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("a page that cannot write", () => {
  const OFF = "Changes are off: the fleet manager could not read its settings.";

  it("back up now and delete are off with the reason of the page", () => {
    renderPage((show) => (
      <>
        <BackupHeaderActions
          context={context({ changesOff: OFF })}
          apply={applyBackupChange}
          show={show}
        />
        <BackupRowActions
          context={context({ changesOff: OFF })}
          row={row()}
          apply={applyBackupChange}
          show={show}
        />
      </>
    ));
    for (const name of ["Back up now", "Delete"]) {
      const button = screen.getByRole("button", { name });
      expect(button).toHaveProperty("disabled", true);
      const described = button.getAttribute("aria-describedby") ?? "";
      expect(document.getElementById(described)?.textContent).toBe(OFF);
    }
  });
});

describe("a request that rejects", () => {
  let calls = 0;
  const rejects = async (): Promise<WriteResult> => {
    calls++;
    throw new Error("fetch failed");
  };
  beforeEach(() => {
    calls = 0;
  });

  it("a rejected backup shows the error and keeps the form open", async () => {
    renderPage((show) => (
      <BackupHeaderActions context={context()} apply={rejects} show={show} />
    ));
    await startBackup();
    expect((await screen.findByRole("alert")).textContent).toContain(
      "fetch failed",
    );
    expect(screen.getByLabelText("Name")).toHaveProperty("value", NAME);
  });

  it("a rejected backup asks for a new sign-in after the session ended", async () => {
    const session = fakeSession();
    session.end();
    renderPage((show) => (
      <BackupHeaderActions context={context()} apply={rejects} show={show} />
    ));
    await startBackup();
    expect((await screen.findByRole("alert")).textContent).toContain(
      SESSION_ENDED,
    );
    expect(screen.getByLabelText("Name")).toHaveProperty("value", NAME);
    session.stop();
    vi.unstubAllGlobals();
  });

  it("a rejected delete shows the error, and the next confirm sends the delete again", async () => {
    renderPage((show) => (
      <BackupRowActions
        context={context()}
        row={row()}
        apply={rejects}
        show={show}
      />
    ));
    await userEvent.click(screen.getByRole("button", { name: "Delete" }));
    const confirm = screen.getByRole("button", { name: "Delete backup" });
    await userEvent.click(confirm);
    expect((await screen.findByRole("alert")).textContent).toContain(
      "fetch failed",
    );
    await userEvent.click(confirm);
    await waitFor(() => expect(calls).toBe(2));
  });
});

describe("restore of a backup", () => {
  const RESTORE = "orders-restore-20261110-143005";
  const dump = (over: Partial<BackupRow> = {}) =>
    row({ kind: "LogicalBackupRDBMS", version: "8.9.3", ...over });
  // stored is the backup of dump() on the API server, which the server
  // action reads before it writes a restore.
  const stored = {
    apiVersion: "core.camunda.io/v1",
    kind: "LogicalBackupRDBMS",
    metadata: { name: "nightly-1", namespace: "team-a" },
    spec: { clusterRef: { name: "orders" } },
    status: { phase: "Completed", version: "8.9.3" },
  };

  async function openRestore() {
    await userEvent.click(screen.getByRole("button", { name: "Restore" }));
    return screen.getByRole("dialog", { name: "Restore orders" });
  }

  async function confirm(dialog: HTMLElement) {
    await userEvent.type(
      within(dialog).getByLabelText("Type orders to confirm"),
      "orders",
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Restore" }),
    );
  }

  it.each(["direct", "git"] as const)(
    "restore of a completed backup writes the exact logical restore in %s mode",
    async (mode) => {
      fakeWriter.reset(mode);
      fakeWriter.objects = [managedCluster("team-a", "orders"), stored];
      rowActions(dump(), context({ storage: rdbms }));
      await confirm(await openRestore());
      await waitFor(() =>
        expect(fakeWriter.applied).toEqual([
          {
            intent: "Restore orders from backup nightly-1",
            apply: [
              {
                apiVersion: "core.camunda.io/v1",
                kind: "LogicalRestoreRDBMS",
                metadata: { name: RESTORE, namespace: "team-a" },
                spec: {
                  backupRef: { name: "nightly-1" },
                  targetClusterRef: { name: "orders" },
                },
              },
            ],
            create: [`LogicalRestoreRDBMS/team-a/${RESTORE}`],
            directOnly: true,
          },
        ]),
      );
      const status = await screen.findByRole("status");
      expect(status.textContent).toContain(`Restore ${RESTORE} created.`);
      expect(status.textContent).not.toContain("Waiting for GitOps to apply");
      expect(screen.queryByRole("dialog")).toBeNull();
    },
  );

  it.each([
    [
      "PostgreSQL",
      () => dump(),
      "The restore drops the tables in the database of the cluster and restores the tables of the backup with pg_restore. It also deletes the broker volumes and creates them again from the Zeebe data of the backup.",
      "the database and the broker volumes",
    ],
    [
      "Elasticsearch",
      () => row(),
      "The restore deletes the Camunda indices in the search engine and restores the snapshots of the backup. It also deletes the broker volumes and creates them again from the Zeebe data of the backup.",
      "the Camunda indices and the broker volumes",
    ],
  ])(
    "the %s restore confirm says what is lost, what goes, and what a failure leaves, before the typed name",
    async (_, backup, deletes, broken) => {
      rowActions(
        backup(),
        context({
          storage: backup().kind === "LogicalBackupRDBMS" ? rdbms : es,
          clusterVersion: "8.10.1",
        }),
      );
      const dialog = await openRestore();
      const lead = within(dialog).getByText(
        "The cluster goes back to backup nightly-1. Everything that it wrote after that backup is lost.",
      );
      const items = within(dialog)
        .getAllByRole("listitem")
        .map((li) => li.textContent);
      expect(items).toEqual([
        "Backup nightly-1 has Camunda 8.9.3. The cluster has 8.10.1. The restore sets the cluster to 8.9.3.",
        deletes,
        "The restore suspends the cluster while it runs, and starts it again when it completes.",
        `If the restore fails, ${broken} can be empty or half written. Then the cluster has no usable data, and it stays suspended. Do not resume it. Correct the cause and restore again, as "When the cluster starts again" in the Operations guide shows.`,
      ]);
      const typed = within(dialog).getByLabelText("Type orders to confirm");
      expect(
        lead.compareDocumentPosition(typed) & Node.DOCUMENT_POSITION_FOLLOWING,
      ).toBeTruthy();
    },
  );

  it("the restore confirm says that a cluster its owner suspended stays suspended", async () => {
    rowActions(dump(), context({ storage: rdbms, suspension: "requested" }));
    const dialog = await openRestore();
    expect(
      within(dialog).getByText(
        "The cluster is suspended now. If its owner suspended it, it stays suspended after the restore, and the owner resumes it.",
      ),
    ).toBeTruthy();
    expect(
      within(dialog).queryByText(
        "The restore suspends the cluster while it runs, and starts it again when it completes.",
      ),
    ).toBeNull();
  });

  it("the confirm stays disabled until the cluster name is typed", async () => {
    rowActions(dump(), context({ storage: rdbms }));
    const dialog = await openRestore();
    const button = within(dialog).getByRole("button", { name: "Restore" });
    expect(button).toHaveProperty("disabled", true);
    await userEvent.type(
      within(dialog).getByLabelText("Type orders to confirm"),
      "Orders",
    );
    expect(button).toHaveProperty("disabled", true);
    expect(fakeWriter.applied).toEqual([]);
  });

  it("restore of an RDBMS backup stays enabled when the cluster runs another minor", () => {
    rowActions(
      dump({ version: "8.8.4" }),
      context({ storage: rdbms, clusterVersion: "8.10.1" }),
    );
    expect(screen.getByRole("button", { name: "Restore" })).toHaveProperty(
      "disabled",
      false,
    );
  });

  it("restore is disabled with its reason when the backup recorded no version", () => {
    rowActions(dump({ version: "-" }), context({ storage: rdbms }));
    const button = screen.getByRole("button", { name: "Restore" });
    expect(button).toHaveProperty("disabled", true);
    const described = button.getAttribute("aria-describedby") ?? "";
    expect(document.getElementById(described)?.textContent).toBe(
      "Backup nightly-1 recorded no Camunda version, so it cannot be restored.",
    );
  });

  it.each(["Failed", "Running", "Pending"])(
    "restore is not offered on a %s backup",
    (phase) => {
      rowActions(dump({ phase }), context({ storage: rdbms }));
      expect(screen.queryByRole("button", { name: "Restore" })).toBeNull();
      expect(screen.getByRole("button", { name: "Delete" })).toBeTruthy();
    },
  );

  it("restore stays enabled with its note while a backup runs", async () => {
    rowActions(
      dump(),
      context({
        storage: rdbms,
        running: { what: "Backup", name: "nightly-2" },
      }),
    );
    const dialog = await openRestore();
    expect(
      within(dialog).getByText(
        "Backup nightly-2 is running. The new restore waits until it ends.",
      ),
    ).toBeTruthy();
  });

  it("a refused restore closes the confirm and shows the error", async () => {
    fakeWriter.objects = [
      managedCluster("team-a", "orders"),
      stored,
      {
        apiVersion: "core.camunda.io/v1",
        kind: "LogicalRestoreRDBMS",
        metadata: { name: "r0", namespace: "team-a" },
        spec: {
          backupRef: { name: "nightly-0" },
          targetClusterRef: { name: "orders" },
        },
        status: { phase: "Pending" },
      },
    ];
    rowActions(dump(), context({ storage: rdbms }));
    await confirm(await openRestore());
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Restore r0 of this cluster has not ended.",
    );
    expect(fakeWriter.applied).toEqual([]);
  });
});

describe("restore to a point in time", () => {
  const ago = (days: number) =>
    new Date(
      Date.parse("2026-11-10T14:30:05Z") - days * 86_400_000,
    ).toISOString();
  const archived = (window: RestoreInterval[]): BackupStorage => ({
    ...rdbms,
    database: {
      serverConfig: "orders-pg",
      serverUse: { state: "dedicated" },
      archive: {
        server: "orders-db",
        state: { tone: "ok", label: "Archiving" },
        window,
      },
    },
  });
  const window: RestoreInterval[] = [
    { from: "2026-11-05T00:00:00Z", to: "2026-11-08T00:00:00Z" },
    { from: "2026-11-09T00:00:30Z" },
  ];

  async function openPoint() {
    await userEvent.click(
      screen.getByRole("button", { name: "Restore to a point in time" }),
    );
    return screen.getByRole("dialog", {
      name: "Restore orders to a point in time",
    });
  }

  function pick(dialog: HTMLElement, value: string) {
    fireEvent.change(within(dialog).getByLabelText("Time (UTC)"), {
      target: { value },
    });
  }

  it("point in time is not offered on Elasticsearch nor without a DatabaseServerConfig, and is offered with the archive window", () => {
    header(context());
    header(context({ storage: rdbms }));
    expect(
      screen.queryByRole("button", { name: "Restore to a point in time" }),
    ).toBeNull();
    cleanup();
    header(context({ storage: archived(window) }));
    expect(
      screen.getByRole("button", { name: "Restore to a point in time" }),
    ).toHaveProperty("disabled", false);
  });

  it("point in time lists the window to the second and refuses a point outside it", async () => {
    header(context({ storage: archived(window) }));
    const dialog = await openPoint();
    const items = within(dialog)
      .getAllByRole("listitem")
      .map((li) => li.textContent);
    expect(items).toEqual([
      "2026-11-05 00:00:00 UTC to 2026-11-08 00:00:00 UTC",
      "2026-11-09 00:00:30 UTC to now",
    ]);
    pick(dialog, "2026-11-08T12:00:00");
    expect(
      within(dialog).getByText("Choose a point inside the restore window."),
    ).toBeTruthy();
    expect(
      within(dialog).queryByLabelText("Type orders to confirm"),
    ).toBeNull();
    pick(dialog, "2026-11-11T12:00:00");
    expect(
      within(dialog).getByText("Choose a point in the past."),
    ).toBeTruthy();
  });

  it("point in time notes a window that ends before now and refuses a later point", async () => {
    header(
      context({
        storage: archived([
          { from: "2026-11-05T00:00:00Z", to: "2026-11-08T00:00:00Z" },
        ]),
      }),
    );
    const dialog = await openPoint();
    expect(
      within(dialog)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual([
      "2026-11-05 00:00:00 UTC to 2026-11-08 00:00:00 UTC. No restore point after this time yet.",
    ]);
    pick(dialog, "2026-11-09T00:00:00");
    expect(
      within(dialog).getByText("Choose a point inside the restore window."),
    ).toBeTruthy();
  });

  it.each(["direct", "git"] as const)(
    "point in time writes the exact PointInTimeRestore in %s mode",
    async (mode) => {
      fakeWriter.reset(mode);
      fakeWriter.objects = [managedCluster("team-a", "orders")];
      header(context({ storage: archived(window) }));
      const dialog = await openPoint();
      pick(dialog, "2026-11-09T09:30:15");
      expect(
        within(dialog)
          .getAllByRole("listitem")
          .map((li) => li.textContent)
          .slice(2),
      ).toEqual([
        "The database server rolls back to that time. The restore also deletes the broker volumes and creates them again from the Zeebe backup that covers the point.",
        "The restore suspends the cluster while it runs, and starts it again when it completes.",
        "If no Zeebe backup covers the point, the restore fails after it erased the broker volumes.",
        'If the restore fails, the broker volumes can be empty or half written. Then the cluster has no usable data, and it stays suspended. Do not resume it. Correct the cause and restore again, as "When the cluster starts again" in the Operations guide shows.',
      ]);
      expect(
        within(dialog).getByText(
          "The cluster goes back to 2026-11-09 09:30:15 UTC. Everything that it wrote after that time is lost.",
        ),
      ).toBeTruthy();
      await userEvent.type(
        within(dialog).getByLabelText("Type orders to confirm"),
        "orders",
      );
      await userEvent.click(
        within(dialog).getByRole("button", { name: "Restore" }),
      );
      await waitFor(() =>
        expect(fakeWriter.applied).toEqual([
          {
            intent: "Restore orders to 2026-11-09T09:30:15Z",
            apply: [
              {
                apiVersion: "core.camunda.io/v1",
                kind: "PointInTimeRestore",
                metadata: {
                  name: "orders-pitr-20261110-143005",
                  namespace: "team-a",
                },
                spec: {
                  clusterRef: { name: "orders" },
                  timestamp: "2026-11-09T09:30:15Z",
                },
              },
            ],
            create: ["PointInTimeRestore/team-a/orders-pitr-20261110-143005"],
            directOnly: true,
          },
        ]),
      );
      const status = await screen.findByRole("status");
      expect(status.textContent).toContain(
        "Restore orders-pitr-20261110-143005 created.",
      );
      expect(status.textContent).not.toContain("Waiting for GitOps to apply");
    },
  );

  it("point in time is disabled when the cluster keeps its Zeebe backups for a window the fleet manager cannot read", () => {
    header(
      context({
        storage: archived([{ from: ago(1) }]),
        retentionWindow: "P1W",
      }),
    );
    const button = screen.getByRole("button", {
      name: "Restore to a point in time",
    });
    expect(button).toHaveProperty("disabled", true);
    const described = button.getAttribute("aria-describedby") ?? "";
    expect(document.getElementById(described)?.textContent).toBe(
      "The cluster keeps its Zeebe backups for P1W, which the fleet manager cannot read, so it cannot offer a point.",
    );
  });

  const manual = (
    pitr: { enabled: boolean; recovery?: string; retentionDays?: number } = {
      enabled: true,
      recovery: "external",
      retentionDays: 3,
    },
    serverUse: ServerUse = { state: "dedicated" },
  ): BackupStorage => ({
    ...rdbms,
    database: {
      serverConfig: "orders-pg",
      endpoint: "orders-pg.example.com:5432",
      pitr,
      serverUse,
    },
  });
  const ROLLED = "I rolled the database server back to this time";
  const ROLL =
    "The operator does not roll the database server back. Suspend the cluster, so that it writes nothing more to the database. Then roll the server back to this time before you confirm.";
  const OTHERS =
    "A rollback also undoes a database on the server that no Database resource describes. Roll back only a server that holds no such database.";
  const HOST =
    "If the provider creates a new instance, update host on DatabaseServerConfig orders-pg before you confirm. If its CA differs, save the public CA certificates in a new Secret in the same namespace. Update host and caSecretRef together.";
  const items = (dialog: HTMLElement) =>
    within(dialog)
      .getAllByRole("listitem")
      .map((li) => li.textContent);
  const rolled = (dialog: HTMLElement) =>
    within(dialog).getByRole("checkbox", { name: ROLLED });

  it("shows how to update the host and CA together for a manual rollback", async () => {
    header(context({ storage: manual() }));
    const dialog = await openPoint();
    expect(items(dialog)).toEqual(["2026-11-07 14:30:05 UTC to now"]);
    pick(dialog, "2026-11-09T09:30:15");
    expect(items(dialog).slice(1, 4)).toEqual([ROLL, OTHERS, HOST]);
  });

  it("the typed confirm shows only after the rollback is ticked", async () => {
    header(context({ storage: manual() }));
    const dialog = await openPoint();
    pick(dialog, "2026-11-09T09:30:15");
    expect(
      within(dialog).queryByLabelText("Type orders to confirm"),
    ).toBeNull();
    await userEvent.click(rolled(dialog));
    expect(
      within(dialog).getByLabelText("Type orders to confirm"),
    ).toBeTruthy();
  });

  it("a new time clears the tick, because the rollback was for the old time", async () => {
    header(context({ storage: manual() }));
    const dialog = await openPoint();
    pick(dialog, "2026-11-09T09:30:15");
    await userEvent.click(rolled(dialog));
    pick(dialog, "2026-11-09T10:00:00");
    expect(rolled(dialog).getAttribute("aria-checked")).toBe("false");
    expect(
      within(dialog).queryByLabelText("Type orders to confirm"),
    ).toBeNull();
  });

  it("a dialog opened again starts without the tick", async () => {
    header(context({ storage: manual() }));
    let dialog = await openPoint();
    pick(dialog, "2026-11-09T09:30:15");
    await userEvent.click(rolled(dialog));
    await userEvent.keyboard("{Escape}");
    dialog = await openPoint();
    pick(dialog, "2026-11-09T09:30:15");
    expect(rolled(dialog).getAttribute("aria-checked")).toBe("false");
  });

  it("after a manual rollback the field refuses a point older than the retention period and a point in the future", async () => {
    header(context({ storage: manual() }));
    const dialog = await openPoint();
    pick(dialog, "2026-11-06T12:00:00");
    expect(
      within(dialog).getByText("Choose a point inside the restore window."),
    ).toBeTruthy();
    expect(within(dialog).queryByRole("checkbox")).toBeNull();
    pick(dialog, "2026-11-11T12:00:00");
    expect(
      within(dialog).getByText("Choose a point in the past."),
    ).toBeTruthy();
  });

  it("the action is off with the reason when the DatabaseServerConfig does not enable point-in-time recovery", () => {
    header(
      context({ storage: manual({ enabled: false, recovery: "external" }) }),
    );
    const button = screen.getByRole("button", {
      name: "Restore to a point in time",
    });
    expect(button).toHaveProperty("disabled", true);
    const described = button.getAttribute("aria-describedby") ?? "";
    expect(document.getElementById(described)?.textContent).toBe(
      "DatabaseServerConfig orders-pg does not declare point-in-time recovery, so the operator cannot restore the cluster to a point. When the database server archives its write-ahead log, set spec.pitr.enabled to true.",
    );
  });

  it.each(["direct", "git"] as const)(
    "after a manual rollback the action writes the exact PointInTimeRestore in %s mode",
    async (mode) => {
      fakeWriter.reset(mode);
      fakeWriter.objects = [managedCluster("team-a", "orders")];
      header(context({ storage: manual() }));
      const dialog = await openPoint();
      pick(dialog, "2026-11-09T09:30:15");
      await userEvent.click(rolled(dialog));
      await userEvent.type(
        within(dialog).getByLabelText("Type orders to confirm"),
        "orders",
      );
      await userEvent.click(
        within(dialog).getByRole("button", { name: "Restore" }),
      );
      await waitFor(() =>
        expect(fakeWriter.applied).toEqual([
          {
            intent: "Restore orders to 2026-11-09T09:30:15Z",
            apply: [
              {
                apiVersion: "core.camunda.io/v1",
                kind: "PointInTimeRestore",
                metadata: {
                  name: "orders-pitr-20261110-143005",
                  namespace: "team-a",
                },
                spec: {
                  clusterRef: { name: "orders" },
                  timestamp: "2026-11-09T09:30:15Z",
                },
              },
            ],
            create: ["PointInTimeRestore/team-a/orders-pitr-20261110-143005"],
            directOnly: true,
          },
        ]),
      );
      const status = await screen.findByRole("status");
      expect(status.textContent).toContain(
        "Restore orders-pitr-20261110-143005 created.",
      );
      expect(status.textContent).not.toContain("Waiting for GitOps to apply");
    },
  );

  it("the action is off with the reason when another Database resource uses the server, and names it", () => {
    header(
      context({
        storage: manual(
          { enabled: true, recovery: "external", retentionDays: 3 },
          { state: "shared", other: "team-b/payments-db" },
        ),
      }),
    );
    const button = screen.getByRole("button", {
      name: "Restore to a point in time",
    });
    expect(button).toHaveProperty("disabled", true);
    const described = button.getAttribute("aria-describedby") ?? "";
    expect(document.getElementById(described)?.textContent).toBe(
      "Database team-b/payments-db also uses the server of this cluster. A rollback of the server rolls that database back too.",
    );
  });

  it("with recovery by the operator the dialog has no rollback tick and no rollback lines", async () => {
    header(context({ storage: archived(window) }));
    const dialog = await openPoint();
    pick(dialog, "2026-11-09T09:30:15");
    expect(within(dialog).queryByRole("checkbox")).toBeNull();
    expect(within(dialog).queryByText(ROLL)).toBeNull();
    expect(
      within(dialog).getByLabelText("Type orders to confirm"),
    ).toBeTruthy();
  });
});
