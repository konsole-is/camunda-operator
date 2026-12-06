import type { CSSProperties, ReactNode } from "react";
import { cn } from "@/lib/utils";
import { DOT_TONE, type StatusTone, TEXT_TONE } from "./status";

/**
 * StatusLabel is a state as a dot and a text, without a pill. The dot has
 * the color of the tone, or the node dot takes its place, such as a
 * StatusDot with an accessible name. With colored, the text has the color
 * of the tone too. A long text wraps, with the dot level with its first
 * line.
 */
export function StatusLabel({
  tone = "muted",
  dot,
  colored = false,
  title,
  className,
  style,
  children,
}: {
  tone?: StatusTone;
  dot?: ReactNode;
  colored?: boolean;
  title?: string;
  className?: string;
  style?: CSSProperties;
  children: ReactNode;
}) {
  return (
    <span
      title={title}
      style={style}
      className={cn(
        "inline-flex max-w-full min-w-0 items-start gap-1.5",
        colored && TEXT_TONE[tone],
        className,
      )}
    >
      <span
        aria-hidden={dot ? undefined : true}
        className="flex h-[1lh] shrink-0 items-center"
      >
        {dot ?? (
          <span
            className={cn("inline-block size-2 rounded-full", DOT_TONE[tone])}
          />
        )}
      </span>
      <span className="min-w-0 break-words">{children}</span>
    </span>
  );
}
