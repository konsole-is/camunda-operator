import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

/** StatusRow is one row of StatusRows. */
export type StatusRow = {
  key: string;
  name: ReactNode;
  status: ReactNode;
  detail?: ReactNode;
};

/**
 * StatusRows lists rows of a name and a status label, in the order given.
 * The labels form one column, at most half the list wide, so each label
 * starts at the same x position. The top of a label is level with the top
 * of its name. detail spans the row under both. label names the list.
 * With the option dense set, the rows have no lines between them.
 */
export function StatusRows({
  rows,
  label,
  dense = false,
}: {
  rows: StatusRow[];
  label: string;
  dense?: boolean;
}) {
  return (
    <ul
      aria-label={label}
      className={cn(
        "grid grid-cols-[minmax(6rem,1fr)_fit-content(50%)] gap-x-3",
        dense ? "gap-y-1" : "divide-y divide-border",
      )}
    >
      {rows.map((row) => (
        <li
          key={row.key}
          className={cn(
            "col-span-full grid grid-cols-subgrid items-start gap-y-0.5",
            !dense && "py-2.5 first:pt-0 last:pb-0",
          )}
        >
          <div className="min-w-0 break-words">{row.name}</div>
          <div className="flex min-w-0">{row.status}</div>
          {row.detail && (
            <div className="col-span-full flex min-w-0 flex-col gap-0.5 break-words">
              {row.detail}
            </div>
          )}
        </li>
      ))}
    </ul>
  );
}
