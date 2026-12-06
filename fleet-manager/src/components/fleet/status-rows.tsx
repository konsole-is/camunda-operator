import type { ReactNode } from "react";

/** StatusRow is one row of StatusRows. detail shows under the name. */
export type StatusRow = {
  key: string;
  name: ReactNode;
  status: ReactNode;
  detail?: ReactNode;
};

/**
 * StatusRows lists rows of a name and a status label, in the order given.
 * The labels are one column, as wide as the widest label but at most half
 * the list, so that each label starts at the same x position. A label that
 * does not fit is cut, never wrapped. The top of a label is level with the top of its name, so a status
 * that is as high as one line of the name lines up with the first line.
 * detail takes the full width of the row. label names the list.
 */
export function StatusRows({
  rows,
  label,
}: {
  rows: StatusRow[];
  label: string;
}) {
  return (
    <ul
      aria-label={label}
      className="grid grid-cols-[minmax(6rem,1fr)_fit-content(50%)] gap-x-3 divide-y divide-border"
    >
      {rows.map((row) => (
        <li
          key={row.key}
          className="col-span-full grid grid-cols-subgrid items-start gap-y-0.5 py-2.5 first:pt-0 last:pb-0"
        >
          <div className="min-w-0 break-words">{row.name}</div>
          <div className="flex min-w-0">{row.status}</div>
          {row.detail && (
            <div className="col-span-full flex min-w-0 flex-col gap-0.5">
              {row.detail}
            </div>
          )}
        </li>
      ))}
    </ul>
  );
}
