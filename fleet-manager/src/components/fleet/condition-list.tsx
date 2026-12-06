import { age } from "./age";
import type { ConditionRow } from "./conditions-table";
import { StatusDot } from "./status-dot";
import { StatusRows } from "./status-rows";

/**
 * ConditionList lists conditions in the order given, for a narrow column:
 * the type, a dot of the state with the reason, and under them the message
 * and the time since the last change, as far as the condition has them.
 * label names the list. now is the time that the ages count to.
 */
export function ConditionList({
  conditions,
  label,
  now,
}: {
  conditions: ConditionRow[];
  label: string;
  now: string;
}) {
  if (conditions.length === 0) {
    return <p className="text-sm text-muted">No conditions</p>;
  }
  return (
    <StatusRows
      label={label}
      rows={conditions.map((c) => ({
        key: c.type,
        name: (
          <span className="block font-mono text-xs text-text">{c.type}</span>
        ),
        status: (
          <span
            title={c.reason}
            className="flex h-4 min-w-0 items-center gap-1.5 text-xs text-text-2"
          >
            <StatusDot label={c.type} condition={c} />
            <span className="truncate">{c.reason}</span>
          </span>
        ),
        detail: (c.message || c.lastTransitionTime) && (
          <>
            {c.message && (
              <p className="text-xs break-words text-muted">{c.message}</p>
            )}
            {c.lastTransitionTime && (
              <p className="text-xs text-muted">
                Changed {age(c.lastTransitionTime, now)} ago
              </p>
            )}
          </>
        ),
      }))}
    />
  );
}
