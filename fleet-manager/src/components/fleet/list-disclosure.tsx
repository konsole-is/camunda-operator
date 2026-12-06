"use client";

import { ChevronDown } from "lucide-react";
import { type ReactNode, useRef, useState } from "react";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { cn } from "@/lib/utils";

/**
 * ListDisclosure is a button that opens a list beside it. A click, Enter, or
 * Space on the button opens the list. Escape, a second click, or a click
 * outside closes it. Nothing opens on hover. The button shows children, then
 * "+<more>" when more is more than 0, then a chevron. aria-label names the
 * button in place of its text. label names the list. A list opened from the
 * keyboard takes the focus. A list opened with the pointer, or with
 * defaultOpen, leaves the focus where it is.
 */
export function ListDisclosure({
  label,
  list,
  more = 0,
  defaultOpen = false,
  "aria-label": ariaLabel,
  children,
}: {
  label: string;
  list: ReactNode;
  more?: number;
  defaultOpen?: boolean;
  "aria-label"?: string;
  children: ReactNode;
}) {
  const [open, setOpen] = useState(defaultOpen);
  const trigger = useRef<HTMLButtonElement>(null);
  const byKeyboard = useRef(false);
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <button
          ref={trigger}
          type="button"
          aria-label={ariaLabel}
          onPointerDown={() => {
            byKeyboard.current = false;
          }}
          onKeyDown={() => {
            byKeyboard.current = true;
          }}
          className="group relative inline-flex max-w-full items-start gap-1 rounded-full outline-none hit-area focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          {children}
          <span
            aria-hidden
            className="inline-flex min-h-5 shrink-0 items-center gap-0.5 rounded-full border border-border bg-panel-2 px-1 text-xs font-medium text-text-2 tabular-nums"
          >
            {more > 0 && <span className="pl-0.5">{`+${more}`}</span>}
            <ChevronDown className="size-3 transition-transform group-aria-expanded:rotate-180" />
          </span>
        </button>
      </PopoverTrigger>
      <PopoverContent
        aria-label={label}
        align="start"
        collisionPadding={8}
        onOpenAutoFocus={(event) => {
          if (!byKeyboard.current) event.preventDefault();
        }}
        // The list is in a portal at the end of the page, but it follows
        // the button in the order of the focus.
        onKeyDown={(event) => {
          if (event.key !== "Tab") return;
          if (event.shiftKey) event.preventDefault();
          trigger.current?.focus();
        }}
        className={cn(
          "max-h-(--radix-popover-content-available-height) w-80 max-w-[calc(100vw-2rem)] overflow-y-auto rounded-md border border-border bg-panel-2 p-3 text-xs text-text-2 shadow-lg ring-0",
          "focus-visible:ring-3 focus-visible:ring-ring/50",
        )}
      >
        {list}
      </PopoverContent>
    </Popover>
  );
}
