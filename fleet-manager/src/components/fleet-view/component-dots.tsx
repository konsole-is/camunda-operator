"use client";

import { ListDisclosure } from "@/components/fleet/list-disclosure";
import { describeReady } from "@/components/fleet/status";
import { StatusDot } from "@/components/fleet/status-dot";
import { StatusLabel } from "@/components/fleet/status-label";
import { StatusRows } from "@/components/fleet/status-rows";
import type { ComponentDot } from "./model";

// STATES is the order in which the name of the button counts the states.
const STATES = ["Ready", "Not ready", "Unknown", "No status", "Not used"];

/**
 * ComponentDots shows one dot for each component of a cluster. The dots are
 * a button that opens a list of the components. name is the name of the
 * cluster. Without dots it shows "-".
 */
export function ComponentDots({
  dots,
  name,
  defaultOpen = false,
}: {
  dots: ComponentDot[];
  name: string;
  defaultOpen?: boolean;
}) {
  if (dots.length === 0) return <span className="text-muted">-</span>;
  return (
    <ListDisclosure
      label={`Components of ${name}`}
      aria-label={countsOf(dots)}
      defaultOpen={defaultOpen}
      list={
        <StatusRows
          label="Components"
          rows={dots.map((dot) => {
            const detail = detailOf(dot);
            return {
              key: dot.id,
              name: (
                <span className="block text-xs text-text">{dot.label}</span>
              ),
              status: (
                <StatusLabel
                  tone={dot.used ? describeReady(dot.condition).tone : "off"}
                  className="text-xs text-text-2"
                >
                  {stateOf(dot)}
                </StatusLabel>
              ),
              detail: detail && (
                <p className="text-xs break-words text-muted">{detail}</p>
              ),
            };
          })}
        />
      }
    >
      <span
        aria-hidden
        className="flex min-h-5 max-w-56 flex-wrap items-center gap-2 px-1"
      >
        {dots.map((dot) => (
          <StatusDot
            key={dot.id}
            label={dot.label}
            condition={
              dot.condition && {
                status: dot.condition.status,
                reason: dot.condition.reason,
              }
            }
            off={!dot.used}
          />
        ))}
      </span>
    </ListDisclosure>
  );
}

function stateOf(dot: ComponentDot): string {
  return dot.used ? describeReady(dot.condition).label : "Not used";
}

function detailOf(dot: ComponentDot): string {
  if (!dot.used) return "";
  const { reason } = describeReady(dot.condition);
  return [reason, dot.condition?.message].filter(Boolean).join(": ");
}

function countsOf(dots: ComponentDot[]): string {
  const counts = STATES.flatMap((state) => {
    const n = dots.filter((dot) => stateOf(dot) === state).length;
    return n > 0 ? [`${n} ${state.toLowerCase()}`] : [];
  });
  const total = `${dots.length} component${dots.length === 1 ? "" : "s"}`;
  return `${total}: ${counts.join(", ")}`;
}
