import type { CSSProperties, ReactNode } from "react";
import { type ConditionLike } from "./status";
import { StatusChip } from "./status-chip";
import { StatusDot } from "./status-dot";
import { StatusLabel } from "./status-label";

/** ProgressRow is one row of the progress after a create: a request or the cluster. */
export type ProgressRow = {
  id: string;
  label: string;
  detail?: string;
  summary?: string;
  checks: { label: string; condition?: ConditionLike }[];
};

/**
 * ProgressRows shows the progress after a create: on top the Ready
 * condition of the claim with its message, then one row for each request
 * and component, with the state of each of its checks and its summary
 * headline. done, when given, shows under the rows, for example a link to
 * the new cluster.
 */
export function ProgressRows({
  ready,
  rows,
  done,
}: {
  ready?: ConditionLike;
  rows: ProgressRow[];
  done?: ReactNode;
}) {
  const labels = [
    ...new Set(rows.flatMap((row) => row.checks.map((check) => check.label))),
  ];
  return (
    <div className="flex min-w-0 flex-col gap-4">
      {ready && (
        <div className="flex flex-col gap-1">
          <StatusChip condition={ready} />
          {ready.message && (
            <p className="text-sm text-text-2">{ready.message}</p>
          )}
        </div>
      )}
      <ol
        // From sm, each check label has its own column, so that the dots of
        // one check line up from row to row.
        style={
          { "--progress-columns": columnsOf(rows, labels) } as CSSProperties
        }
        className="flex flex-col divide-y divide-divider rounded-md border border-border sm:grid sm:grid-cols-(--progress-columns) sm:gap-x-4"
      >
        {rows.map((row) => (
          <li
            key={row.id}
            className="flex flex-col gap-1 px-3 py-2 sm:col-span-full sm:grid sm:grid-cols-subgrid sm:items-start sm:gap-x-4"
          >
            <div className="min-w-0 sm:col-start-1 sm:row-start-1">
              <p className="text-sm font-medium text-text">{row.label}</p>
              {row.detail && <p className="text-xs text-muted">{row.detail}</p>}
            </div>
            <div className="flex flex-wrap items-center gap-3 sm:contents">
              {row.checks.map((check) => (
                <StatusLabel
                  key={check.label}
                  dot={
                    <StatusDot
                      label={check.label}
                      condition={check.condition}
                    />
                  }
                  className="text-xs leading-5 whitespace-nowrap text-text-2"
                  style={{
                    gridColumnStart: labels.indexOf(check.label) + 2,
                    gridRowStart: 1,
                  }}
                >
                  <span aria-hidden>{check.label}</span>
                </StatusLabel>
              ))}
            </div>
            {row.summary && (
              <p className="text-xs text-muted sm:col-start-[-2] sm:row-start-1 sm:py-0.5">
                {row.summary}
              </p>
            )}
          </li>
        ))}
      </ol>
      {done}
    </div>
  );
}

function columnsOf(rows: ProgressRow[], labels: string[]): string {
  const summary = rows.some((row) => row.summary) ? " 14rem" : "";
  return `minmax(0,1fr)${" max-content".repeat(labels.length)}${summary}`;
}
