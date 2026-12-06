import type { ComponentProps, ReactNode } from "react";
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
 * ToneChip is the pill of a state, a dot and a text in the colors of the
 * tone. An icon takes the place of the dot. A long text wraps.
 */
export function ToneChip({
  tone,
  dot = true,
  icon,
  className,
  children,
  ...props
}: ComponentProps<"span"> & {
  tone: StatusTone;
  dot?: boolean;
  icon?: ReactNode;
}) {
  return (
    <span
      {...props}
      className={cn(
        "inline-flex max-w-full min-w-0 items-start gap-1.5 rounded-full px-2.5 py-0.5 text-left text-xs font-medium",
        CHIP_TONE[tone],
        className,
      )}
    >
      {(icon || dot) && (
        <span
          aria-hidden
          className="flex h-[1lh] shrink-0 items-center [&_svg]:size-3"
        >
          {icon ?? (
            <span className={cn("size-1.5 rounded-full", DOT_TONE[tone])} />
          )}
        </span>
      )}
      <span className="min-w-0 whitespace-normal break-words">{children}</span>
    </span>
  );
}
