// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import type {
  ArchiveView,
  BackupRow,
  BackupStorage,
  DatabaseView,
  RestoreRow,
} from "./backups";
import { BackupsTab } from "./backups-tab";

afterEach(cleanup);

const esStorage: BackupStorage = {
  kind: "elasticsearch",
  bucket: { name: "backups", location: "s3://acme-backups" },
  repository: "camunda-backups",
  schedules: [],
};

const failedRow: BackupRow = {
  kind: "LogicalBackupRDBMS",
  name: "manual-1",
  origin: "Manual",
  started: "2026-10-18 10:00 UTC",
  finished: "-",
  duration: "-",
  phase: "Failed",
  tone: "bad",
  step: "ZeebeBackup",
  version: "-",
  details: [
    { label: "Backup ID", value: "7" },
    { label: "Failure", value: "Zeebe refused the backup" },
  ],
};

const restoreRow: RestoreRow = {
  kind: "PointInTimeRestore",
  name: "pitr-1",
  label: "Point-in-time restore",
  source: "To 2026-10-18 09:30 UTC",
  started: "2026-10-18 10:00 UTC",
  duration: "21m",
  phase: "Failed",
  tone: "bad",
  running: false,
  failureMessage: "No WAL after the point",
};

// rowOf is the table row of the backup named name.
function rowOf(name: string): HTMLElement {
  return screen
    .getByRole("button", { name: `Details of ${name}` })
    .closest("tr")!;
}

describe("BackupsTab", () => {
  it("rowActions renders in an Actions column of each backup row", () => {
    const second = { ...failedRow, name: "manual-2" };
    render(
      <BackupsTab
        storage={esStorage}
        backups={[failedRow, second]}
        restores={[]}
        rowActions={(r) => <button>Act on {r.name}</button>}
      />,
    );
    expect(screen.getByRole("columnheader", { name: "Actions" })).toBeTruthy();
    for (const name of ["manual-1", "manual-2"]) {
      expect(
        within(rowOf(name)).getByRole("button", { name: `Act on ${name}` }),
      ).toBeTruthy();
    }
  });

  it("without rowActions the table has no Actions column", () => {
    render(
      <BackupsTab storage={esStorage} backups={[failedRow]} restores={[]} />,
    );
    expect(screen.queryByRole("columnheader", { name: "Actions" })).toBeNull();
  });

  it("the details of a row span every column, the Actions column too", async () => {
    render(
      <BackupsTab
        storage={esStorage}
        backups={[failedRow]}
        restores={[]}
        rowActions={() => <button>Act</button>}
      />,
    );
    const toggle = screen.getByRole("button", { name: "Details of manual-1" });
    await userEvent.click(toggle);
    const details = document.getElementById(
      toggle.getAttribute("aria-controls") ?? "",
    )!;
    const columns = within(
      screen.getByRole("region", { name: "Backups" }),
    ).getAllByRole("columnheader").length;
    expect(details.querySelector("td")?.colSpan).toBe(columns);
  });

  it("a row expands to its details and closes again", async () => {
    render(
      <BackupsTab storage={esStorage} backups={[failedRow]} restores={[]} />,
    );
    const toggle = screen.getByRole("button", { name: "Details of manual-1" });
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByText("Zeebe refused the backup")).toBeNull();

    await userEvent.click(toggle);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    const details = document.getElementById(
      toggle.getAttribute("aria-controls") ?? "",
    );
    expect(details).not.toBeNull();
    expect(within(details!).getByText("Zeebe refused the backup")).toBeTruthy();

    await userEvent.click(toggle);
    expect(screen.queryByText("Zeebe refused the backup")).toBeNull();
  });

  it("shows the columns of a backup row", () => {
    render(
      <BackupsTab storage={esStorage} backups={[failedRow]} restores={[]} />,
    );
    const [, row] = within(
      screen.getByRole("region", { name: "Backups" }),
    ).getAllByRole("row");
    expect(
      within(row)
        .getAllByRole("cell")
        .map((c) => c.textContent),
    ).toEqual([
      "manual-1",
      "Manual",
      "2026-10-18 10:00 UTC",
      "-",
      "-",
      "Failed",
      "ZeebeBackup",
      "-",
    ]);
  });

  it("shows a restore with its type, source, phase, and failure", () => {
    render(
      <BackupsTab storage={esStorage} backups={[]} restores={[restoreRow]} />,
    );
    const restores = screen.getByRole("region", { name: "Restores" });
    for (const text of [
      "pitr-1",
      "Point-in-time restore",
      "To 2026-10-18 09:30 UTC",
      "21m",
      "Failed",
      "No WAL after the point",
    ]) {
      expect(within(restores).getByText(text)).toBeTruthy();
    }
  });

  it("says so when there are no backups and no restores", () => {
    render(<BackupsTab storage={esStorage} backups={[]} restores={[]} />);
    expect(screen.getByText("No backups yet.")).toBeTruthy();
    expect(screen.getByText("No restores.")).toBeTruthy();
    expect(
      screen.getByText(
        "No backup schedule. Backups run only when someone starts one.",
      ),
    ).toBeTruthy();
  });

  it("shows the bucket and the repository of an Elasticsearch cluster", () => {
    render(<BackupsTab storage={esStorage} backups={[]} restores={[]} />);
    const storage = screen.getByRole("region", { name: "Backup storage" });
    expect(within(storage).getByText("s3://acme-backups")).toBeTruthy();
    expect(within(storage).getByText("camunda-backups")).toBeTruthy();
  });

  it("names a missing bucket and an unregistered repository", () => {
    render(
      <BackupsTab
        storage={{
          kind: "elasticsearch",
          bucket: { name: "gone" },
          schedules: [],
        }}
        backups={[]}
        restores={[]}
      />,
    );
    const storage = screen.getByRole("region", { name: "Backup storage" });
    expect(within(storage).getByText("gone (not found)")).toBeTruthy();
    expect(within(storage).getByText("Not registered yet")).toBeTruthy();
  });

  it("names a missing SearchConfig", () => {
    render(
      <BackupsTab
        storage={{
          kind: "elasticsearch",
          missing: "SearchConfig orders-es",
          bucket: { name: "backups", location: "s3://acme-backups" },
          schedules: [],
        }}
        backups={[]}
        restores={[]}
      />,
    );
    const storage = screen.getByRole("region", { name: "Backup storage" });
    expect(
      within(storage).getByText("SearchConfig orders-es does not exist"),
    ).toBeTruthy();
    expect(within(storage).getByText("Secondary storage")).toBeTruthy();
  });

  it("names the missing link of the PostgreSQL chain", () => {
    render(
      <BackupsTab
        storage={{
          kind: "rdbms",
          bucket: { name: "backups", location: "s3://acme-backups" },
          database: { missing: "DatabaseConfig orders-db" },
          schedules: [],
        }}
        backups={[]}
        restores={[]}
      />,
    );
    expect(
      screen.getByText("DatabaseConfig orders-db does not exist"),
    ).toBeTruthy();
  });

  function pgStorage(
    pitr: DatabaseView["pitr"],
    archive: Partial<ArchiveView> = {},
  ): BackupStorage {
    return {
      kind: "rdbms",
      bucket: { name: "backups", location: "s3://acme-backups" },
      database: {
        serverConfig: "orders-pg",
        endpoint: "orders-pg-rw.team-a.svc:5432",
        pitr,
        archive: {
          server: "orders-pg",
          state: { tone: "ok", label: "Archiving" },
          bucket: { name: "wal", location: "gs://acme-wal" },
          ...archive,
        },
      },
      schedules: [],
    };
  }

  it("shows a failing archive with the one interval of its window", () => {
    render(
      <BackupsTab
        storage={pgStorage(
          { enabled: true, recovery: "operator", retentionDays: 30 },
          {
            state: {
              tone: "bad",
              label: "ArchiveFailing",
              message: "The upload of WAL failed",
            },
            window: [{ from: "2026-09-18T12:00:00Z" }],
          },
        )}
        backups={[]}
        restores={[]}
      />,
    );
    const storage = screen.getByRole("region", { name: "Backup storage" });
    expect(
      within(storage)
        .getByText("ArchiveFailing")
        .closest("[title]")
        ?.getAttribute("title"),
    ).toBe("The upload of WAL failed");
    expect(within(storage).getByText("gs://acme-wal")).toBeTruthy();
    expect(
      within(storage).getByText("On, 30 days, recovery by the operator"),
    ).toBeTruthy();
    expect(
      within(storage)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual(["2026-09-18 12:00 UTC to now"]);
  });

  it("shows an open interval as running to now", () => {
    render(
      <BackupsTab
        storage={pgStorage(
          { enabled: true, recovery: "operator", retentionDays: 30 },
          { window: [{ from: "2026-09-22T06:00:00Z" }] },
        )}
        backups={[]}
        restores={[]}
      />,
    );
    expect(screen.getByText("2026-09-22 06:00 UTC to now")).toBeTruthy();
    expect(
      screen.queryByText("No restore point after this time yet"),
    ).toBeNull();
  });

  it("notes that a window that ends before now has no later restore point", () => {
    render(
      <BackupsTab
        storage={pgStorage(
          { enabled: true, recovery: "operator", retentionDays: 30 },
          {
            window: [
              { from: "2026-09-22T06:00:00Z", to: "2026-09-25T10:00:00Z" },
            ],
          },
        )}
        backups={[]}
        restores={[]}
      />,
    );
    const storage = screen.getByRole("region", { name: "Backup storage" });
    expect(
      within(storage)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual([
      "2026-09-22 06:00 UTC to 2026-09-25 10:00 UTC" +
        "No restore point after this time yet",
    ]);
  });

  it("shows no restore point yet for an empty window", () => {
    render(
      <BackupsTab
        storage={pgStorage(
          { enabled: true, recovery: "operator", retentionDays: 30 },
          { state: { tone: "warn", label: "Waiting" }, window: [] },
        )}
        backups={[]}
        restores={[]}
      />,
    );
    expect(screen.getByText("No restore point yet")).toBeTruthy();
  });

  it("shows no Archive row for an archive without a state", () => {
    render(
      <BackupsTab
        storage={pgStorage(
          { enabled: true, recovery: "operator", retentionDays: 30 },
          { state: undefined, window: [] },
        )}
        backups={[]}
        restores={[]}
      />,
    );
    const storage = screen.getByRole("region", { name: "Backup storage" });
    expect(within(storage).queryByText("Archive")).toBeNull();
    expect(within(storage).getByText("gs://acme-wal")).toBeTruthy();
  });

  it("shows point-in-time restore Off and no restore window", () => {
    render(
      <BackupsTab
        storage={pgStorage({ enabled: false })}
        backups={[]}
        restores={[]}
      />,
    );
    expect(screen.getByText("Off")).toBeTruthy();
    expect(screen.getByText("Archiving")).toBeTruthy();
    expect(screen.queryByText("Restore window")).toBeNull();
  });

  it("lists each schedule with its cron, retention, and last backup", () => {
    render(
      <BackupsTab
        storage={{
          kind: "none",
          schedules: [
            {
              name: "nightly",
              cron: "0 2 * * *",
              completed: 7,
              failed: 3,
              lastBackup: "nightly-1",
            },
          ],
        }}
        backups={[]}
        restores={[]}
      />,
    );
    const schedule = screen.getByRole("region", { name: "Backup schedule" });
    expect(schedule.textContent).toContain(
      "nightly: 0 2 * * *, keeps 7 completed and 3 failed",
    );
    expect(within(schedule).getByText("Last backup nightly-1")).toBeTruthy();
  });

  it("without backup storage shows only the sentence in the storage block", () => {
    render(
      <BackupsTab
        storage={{ kind: "none", schedules: [] }}
        backups={[]}
        restores={[]}
      />,
    );
    const storage = screen.getByRole("region", { name: "Backup storage" });
    expect(
      within(storage).getByText(
        "This cluster has no backup storage. Backups need a bucket from the Backup storage section.",
      ),
    ).toBeTruthy();
    expect(within(storage).queryByText("Bucket")).toBeNull();
  });

  it("mounts the actions node in the header", () => {
    render(
      <BackupsTab
        storage={esStorage}
        backups={[]}
        restores={[]}
        actions={<button>Back up now</button>}
      />,
    );
    expect(screen.getByRole("button", { name: "Back up now" })).toBeTruthy();
  });
});
