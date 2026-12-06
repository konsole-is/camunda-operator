"use client";

import { ChevronDown, CircleAlert, TriangleAlert } from "lucide-react";
import Link from "next/link";
import { type ReactNode, useRef, useState } from "react";
import { age } from "@/components/fleet/age";
import { CHIP_TONE } from "@/components/fleet/status";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import type { Unavailable } from "@/lib/observe/types";
import type { PodWarnings, Warning } from "@/lib/warnings";
import { cn } from "@/lib/utils";

const SETTINGS = "/setup/settings";
const LINK = "text-info underline underline-offset-2";

/**
 * WarningSummary shows the most severe warning of a row: the first Error,
 * else the first Warning. With more warnings, the chip and a count of the
 * others are one button, and a click, Enter, or Space on it opens a list of
 * every warning, Error first, with its detail and the age of since. Escape,
 * a second click, or a click outside closes the list. name is the name of
 * the row. Without warnings it shows "-".
 */
export function WarningSummary({
  warnings,
  name,
  now,
}: {
  warnings: Warning[];
  name: string;
  now: string;
}): ReactNode {
  const [open, setOpen] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  if (warnings.length === 0) return <span className="text-muted">-</span>;
  const ordered = [
    ...warnings.filter((w) => w.severity === "Error"),
    ...warnings.filter((w) => w.severity !== "Error"),
  ];
  const [first] = ordered;
  if (ordered.length === 1) return <WarningChip warning={first} />;
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <button
          ref={trigger}
          type="button"
          className="group relative inline-flex max-w-full items-center gap-1 rounded-full outline-none hit-area focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          <span className="sr-only">
            {`${ordered.length} warnings, most severe:`}
          </span>{" "}
          <WarningChip warning={first} />
          <span
            aria-hidden
            className="inline-flex shrink-0 items-center gap-0.5 rounded-full border border-border bg-panel-2 py-px pr-1 pl-1.5 text-xs font-medium text-text-2 tabular-nums"
          >
            {`+${ordered.length - 1}`}
            <ChevronDown className="size-3 transition-transform group-aria-expanded:rotate-180" />
          </span>
        </button>
      </PopoverTrigger>
      <PopoverContent
        aria-label={`Warnings of ${name}`}
        align="start"
        collisionPadding={8}
        // The list is in a portal at the end of the page. Tab from the list
        // goes on from the button, not from the end of the page.
        onKeyDown={(event) => {
          if (event.key === "Tab") trigger.current?.focus();
        }}
        className="max-h-(--radix-popover-content-available-height) w-80 max-w-[calc(100vw-2rem)] overflow-y-auto rounded-md border border-border bg-panel-2 p-3 text-xs text-text-2 shadow-lg ring-0 focus-visible:ring-3 focus-visible:ring-ring/50"
      >
        <ul className="flex flex-col gap-2.5">
          {ordered.map((warning, i) => (
            <li
              key={`${warning.kind}-${i}`}
              className="flex flex-col items-start gap-1"
            >
              <WarningChip warning={warning} />
              <span className="break-words">
                {warning.since
                  ? `${sentence(warning.detail)}, ${age(warning.since, now)} ago.`
                  : `${sentence(warning.detail)}.`}
              </span>
            </li>
          ))}
        </ul>
      </PopoverContent>
    </Popover>
  );
}

// WarningChip is the chip of one warning. A screen reader hears the severity
// before the label.
function WarningChip({ warning }: { warning: Warning }) {
  const Icon = warning.severity === "Error" ? CircleAlert : TriangleAlert;
  return (
    <span
      className={cn(
        "inline-flex max-w-full min-w-0 items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap",
        CHIP_TONE[warning.severity === "Error" ? "bad" : "warn"],
      )}
    >
      <Icon aria-hidden className="size-3 shrink-0" />
      <span className="sr-only">{warning.severity}:</span>{" "}
      <span className="truncate">{warning.label}</span>
    </span>
  );
}

// A detail can be a condition message that ends with its own period.
function sentence(detail: string): string {
  return detail.endsWith(".") ? detail.slice(0, -1) : detail;
}

/**
 * MissingSources says once which source of the pod and metric warnings is
 * missing, and which warnings do not show because of it. It shows nothing
 * before the first answer and while no source is missing.
 */
export function MissingSources({
  pods,
}: {
  pods: PodWarnings | Unavailable | undefined;
}): ReactNode {
  if (pods === undefined) return null;
  if (pods === "unavailable") {
    return (
      <p className="text-sm text-muted">
        The warnings of the pods do not show, because the fleet manager could
        not read them.
      </p>
    );
  }
  if (pods.missing.length === 0) return null;
  return (
    <div className="flex flex-col gap-1 text-sm text-muted">
      {pods.missing.includes("metrics-server") && (
        <p>
          metrics-server is not found, so the near memory and CPU limit warnings
          do not show.{" "}
          <Link href={SETTINGS} className={LINK}>
            Open Settings
          </Link>
        </p>
      )}
      {pods.missing.includes("prometheus") && (
        <p>
          Prometheus is not set or does not answer, so the backpressure warning
          does not show.{" "}
          <Link href={SETTINGS} className={LINK}>
            Set the Prometheus URL in Settings
          </Link>
        </p>
      )}
    </div>
  );
}
