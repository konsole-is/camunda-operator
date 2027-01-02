import { Check, ChevronDown } from "lucide-react";
import { useRef } from "react";
import { DropdownMenu as Menu } from "radix-ui";
import { cn } from "@/lib/utils";
import styles from "./dashboard.module.css";

type Props<T extends string> = {
  label: string;
  value: string;
  options: readonly T[];
  onChange: (value: T) => void;
  className?: string;
  hints?: Partial<Record<T, string>>;
  dots?: Partial<Record<T, string>>;
  dotColor?: string;
};

export function Dropdown<T extends string>({
  label,
  value,
  options,
  onChange,
  className,
  hints,
  dots,
  dotColor,
}: Props<T>) {
  const selected = useRef<HTMLDivElement>(null);
  const dot = dots?.[value as T];
  return (
    <Menu.Root
      modal={false}
      onOpenChange={(open) => {
        if (open)
          requestAnimationFrame(() => {
            selected.current?.focus({ preventScroll: true });
            selected.current?.scrollIntoView({ block: "nearest" });
          });
      }}
    >
      <Menu.Trigger
        aria-label={label + ", " + value}
        className={cn(styles.control, styles.trigger, className)}
      >
        <span>
          {(dotColor ?? dot) && (
            <span
              style={{ backgroundColor: dotColor }}
              className={cn(
                "mr-2 inline-block size-2 rounded-full bg-current",
                dot,
              )}
            />
          )}
          {value}
        </span>
        <ChevronDown size={15} />
      </Menu.Trigger>
      <Menu.Content
        sideOffset={6}
        collisionPadding={10}
        align="start"
        className={styles.menu}
        aria-label={label}
      >
        <Menu.RadioGroup
          value={value}
          onValueChange={(next) => onChange(next as T)}
          className="space-y-0.5 p-1"
        >
          {options.map((option) => (
            <Menu.RadioItem
              ref={value === option ? selected : undefined}
              key={option}
              value={option}
              textValue={option}
              className={styles.option}
            >
              <div className="min-w-0 grow">
                <span>
                  {dots?.[option] && (
                    <span
                      className={cn(
                        "mr-2 inline-block size-2 rounded-full bg-current",
                        dots[option],
                      )}
                    />
                  )}
                  {option}
                </span>
                {hints?.[option] && (
                  <div className="mt-0.5 text-xs font-normal text-muted">
                    {hints[option]}
                  </div>
                )}
              </div>
              <Menu.ItemIndicator>
                <Check size={16} strokeWidth={2.5} />
              </Menu.ItemIndicator>
            </Menu.RadioItem>
          ))}
        </Menu.RadioGroup>
      </Menu.Content>
    </Menu.Root>
  );
}
