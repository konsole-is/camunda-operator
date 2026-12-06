import type { ReactNode } from "react";
import type { ConditionRow } from "@/components/fleet/conditions-table";
import { CONDITION_TONE, HEALTHY_REASON } from "@/components/fleet/status";
import { ToneChip } from "@/components/fleet/status-chip";

/**
 * ConditionBadge shows one condition of a row by its type: "<type>: <status>",
 * with the reason after a dot when the status is not True or the reason is
 * not Healthy. Without a condition it shows "<type>: No status", and with
 * unknown "<type>: Not known". The message is the hover text.
 */
export function ConditionBadge({
  type,
  condition,
  unknown = false,
}: {
  type: string;
  condition?: ConditionRow;
  unknown?: boolean;
}): ReactNode {
  if (unknown) return <ToneChip tone="off">{`${type}: Not known`}</ToneChip>;
  const tone = condition ? CONDITION_TONE[condition.status] : "off";
  const reason =
    condition?.reason &&
    (condition.status !== "True" || condition.reason !== HEALTHY_REASON)
      ? condition.reason
      : undefined;
  const text = condition
    ? `${type}: ${condition.status}${reason ? ` · ${reason}` : ""}`
    : `${type}: No status`;
  return (
    <ToneChip tone={tone} title={condition?.message || undefined}>
      {text}
    </ToneChip>
  );
}
