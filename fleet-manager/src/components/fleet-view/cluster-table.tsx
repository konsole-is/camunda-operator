import Link from "next/link";
import type { ReactNode } from "react";
import { age } from "@/components/fleet/age";
import { DataTable } from "@/components/fleet/data-table";
import { Button } from "@/components/ui/button";
import { CHIP_TONE } from "@/components/fleet/status";
import { StatusChip } from "@/components/fleet/status-chip";
import { cn } from "@/lib/utils";
import type { RefKey } from "@/lib/write/types";
import type { Warning } from "@/lib/warnings";
import { ComponentDots } from "./component-dots";
import type { ClusterRow, WaitingRow } from "./model";
import { WarningSummary } from "./warning-summary";

const CHIP =
  "inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap";

// The groups of the fleet view stack several cluster tables. Fixed column
// widths keep their columns in line from one table to the next.
const COLUMN_WIDTHS =
  "md:[&_table]:table-fixed md:[&_th:nth-child(1)]:w-[19%] md:[&_th:nth-child(2)]:w-[17%] md:[&_th:nth-child(3)]:w-[11%] md:[&_th:nth-child(4)]:w-[17%] md:[&_th:nth-child(5)]:w-[13%]";

// The cells of a fixed column break a long name, which has no spaces.
const WRAP = "min-w-0 whitespace-normal break-words";

const CLUSTER_COLUMNS = [
  { key: "cluster", label: "Cluster" },
  { key: "status", label: "Status" },
  { key: "version", label: "Version" },
  { key: "components", label: "Components" },
  { key: "backup", label: "Last backup" },
  { key: "warnings", label: "Warnings" },
];

/**
 * ClusterTable is one cluster table. A row with href links its name to the
 * cluster page. warnings holds the warnings of each row by its id.
 */
export function ClusterTable({
  label,
  rows,
  warnings,
  now,
  emptyText,
}: {
  label: string;
  rows: ClusterRow[];
  warnings: ReadonlyMap<string, Warning[]>;
  now: string;
  emptyText?: string;
}): ReactNode {
  return (
    <div className={COLUMN_WIDTHS}>
      <DataTable
        label={label}
        toolbar={false}
        emptyText={emptyText}
        columns={CLUSTER_COLUMNS}
        rows={rows.map((row) => ({
          id: row.id,
          label: row.name,
          cells: {
            cluster: (
              <Name name={row.name} namespace={row.namespace} href={row.href}>
                {!row.managed && (
                  <span className={cn(CHIP, "mt-1 w-fit", CHIP_TONE.muted)}>
                    Not managed
                  </span>
                )}
              </Name>
            ),
            status: <StatusChip condition={row.ready} readyReason />,
            version: (
              <span className={cn("flex flex-col", WRAP)}>
                <span className="text-text-2">{row.version ?? "-"}</span>
                {row.preset && (
                  <span className="text-xs text-muted">{row.preset}</span>
                )}
              </span>
            ),
            components: <ComponentDots dots={row.components} />,
            backup: row.lastBackup ? (
              <span className="flex flex-col gap-1">
                <span
                  className={cn(CHIP, "w-fit", CHIP_TONE[row.lastBackup.tone])}
                >
                  {row.lastBackup.phase}
                </span>
                <span className="text-xs whitespace-nowrap text-muted">
                  {row.lastBackup.started}
                </span>
              </span>
            ) : (
              <span className="text-muted">No backups</span>
            ),
            warnings: (
              <WarningSummary
                warnings={warnings.get(row.id) ?? []}
                name={row.name}
                now={now}
              />
            ),
          },
        }))}
      />
    </div>
  );
}

/**
 * WaitingTable lists the claims that wait for GitOps, with their file and the
 * age of the push. Stop waiting gives the key of the push to onStopWaiting.
 */
export function WaitingTable({
  rows,
  now,
  onStopWaiting,
}: {
  rows: WaitingRow[];
  now: string;
  onStopWaiting?: (key: RefKey) => void;
}): ReactNode {
  return (
    <DataTable
      label="Waiting for GitOps"
      toolbar={false}
      columns={[
        { key: "cluster", label: "Cluster" },
        { key: "status", label: "Status" },
        { key: "file", label: "File" },
        { key: "pushed", label: "Pushed" },
        { key: "stop", label: "" },
      ]}
      rows={rows.map((row) => ({
        id: row.id,
        label: row.name,
        cells: {
          cluster: <Name name={row.name} namespace={row.namespace} />,
          status: (
            <span className={cn(CHIP, "bg-info/15 text-info")}>
              Waiting for GitOps
            </span>
          ),
          file: <code className="font-mono text-xs break-all">{row.path}</code>,
          pushed: (
            <span className="whitespace-nowrap">{`${age(row.pushedAt, now)} ago`}</span>
          ),
          stop: (
            <Button
              variant="ghost"
              size="sm"
              // The cells are top-aligned. The button is taller than a line
              // of text, so it reaches 4 px above and below the first line.
              className="-my-1"
              onClick={() => onStopWaiting?.(row.key)}
            >
              Stop waiting
            </Button>
          ),
        },
      }))}
    />
  );
}

function Name({
  name,
  namespace,
  href,
  children,
}: {
  name: string;
  namespace: string;
  href?: string;
  children?: ReactNode;
}) {
  return (
    <span className={cn("flex flex-col", WRAP, "min-w-40 md:min-w-0")}>
      {href ? (
        <Link
          href={href}
          className="relative font-medium text-text hit-area hover:text-info"
        >
          {name}
        </Link>
      ) : (
        <span className="font-medium text-text">{name}</span>
      )}
      <span className="text-xs text-muted">{namespace}</span>
      {children}
    </span>
  );
}
