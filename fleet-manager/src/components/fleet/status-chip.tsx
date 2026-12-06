import type { ComponentProps } from "react";
import { cn } from "@/lib/utils";
import {
  CHIP_TONE,
  type ConditionLike,
  DOT_TONE,
  type StatusTone,
  describeReady,
} from "./status";

/**
 * StatusChip shows the Ready condition of an object: "Ready", or "Not ready"
 * and "Unknown" with the reason. readyReason shows the reason of "Ready"
 * too when it is not Healthy, such as Suspended. The message is the hover
 * text. loading wins over condition while the page has no status yet.
 * Unless loading, unknown says "Not known" in place of condition, for a
 * condition that the page could not read.
 */
export function StatusChip({
  condition,
  loading = false,
  readyReason = false,
  unknown = false,
}: {
  condition?: ConditionLike;
  loading?: boolean;
  readyReason?: boolean;
  unknown?: boolean;
}) {
  const ready = loading
    ? { tone: "muted" as const, label: "Loading", reason: undefined }
    : unknown
      ? { tone: "muted" as const, label: "Not known", reason: undefined }
      : describeReady(condition, { trueReason: readyReason });
  return (
    <ToneChip
      tone={ready.tone}
      aria-busy={loading || undefined}
      title={loading || unknown ? undefined : condition?.message}
    >
      {ready.reason ? `${ready.label} · ${ready.reason}` : ready.label}
    </ToneChip>
  );
}

/**
 * ToneChip is the pill of a state: a dot and a text in the colors of tone,
 * one line high. A text that does not fit is cut, never wrapped.
 */
export function ToneChip({
  tone,
  className,
  children,
  ...props
}: ComponentProps<"span"> & { tone: StatusTone }) {
  return (
    <span
      {...props}
      className={cn(
        "inline-flex max-w-full items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap",
        CHIP_TONE[tone],
        className,
      )}
    >
      <span
        aria-hidden
        className={cn("size-1.5 shrink-0 rounded-full", DOT_TONE[tone])}
      />
      <span className="truncate">{children}</span>
    </span>
  );
}
