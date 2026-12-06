import { age } from "./age";
import type { ConditionRow } from "./conditions-table";
import { StatusDot } from "./status-dot";
import { StatusLabel } from "./status-label";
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
          <StatusLabel
            dot={<StatusDot label={c.type} condition={c} />}
            className="text-xs text-text-2"
          >
            {c.reason}
          </StatusLabel>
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
