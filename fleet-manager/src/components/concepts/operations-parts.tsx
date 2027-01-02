import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  type ReactNode,
} from "react";
import { ArrowLeft, CircleAlert, Info } from "lucide-react";
import { cn } from "@/lib/utils";
import styles from "./dashboard.module.css";

export const columns =
  "grid items-start gap-5 @min-[800px]/content:grid-cols-[minmax(0,1.8fr)_minmax(280px,1fr)]";
export const fields = "grid gap-4 @min-[600px]/content:grid-cols-2";
export const actions = "flex flex-wrap items-center gap-3";
export const control =
  "min-h-10 w-full min-w-0 rounded-lg border border-control-edge-strong bg-panel px-3 text-sm text-text disabled:bg-panel-2";
export const tabs = "flex flex-wrap gap-x-5 gap-y-1 border-b border-border";
export const tab =
  "min-h-10 border-b-2 border-transparent font-medium text-muted hover:text-text aria-pressed:border-accent aria-pressed:text-accent";

export function story(id: string) {
  return "./?path=/story/concepts-" + id;
}

const HeadingContext = createContext<
  ((node: HTMLHeadingElement, title: ReactNode) => void) | null
>(null);

export function HeadingFocus({ children }: { children: ReactNode }) {
  const previous = useRef<{
    node: HTMLHeadingElement;
    title: ReactNode;
  } | null>(null);
  const focus = useCallback((node: HTMLHeadingElement, title: ReactNode) => {
    const last = previous.current;
    previous.current = { node, title };
    if (!last || (last.node === node && last.title === title)) return;
    if (node.getBoundingClientRect().top < 0) node.scrollIntoView?.();
    node.focus({ preventScroll: true });
  }, []);
  return <HeadingContext value={focus}>{children}</HeadingContext>;
}

export function Heading({
  children,
  back,
  onBack,
  tools,
}: {
  children: ReactNode;
  back?: string;
  onBack?: () => void;
  tools?: ReactNode;
}) {
  const ref = useRef<HTMLHeadingElement>(null);
  const focus = useContext(HeadingContext);
  useEffect(() => {
    if (ref.current) focus?.(ref.current, children);
  }, [children, focus]);
  return (
    <div className="space-y-2">
      {onBack && (
        <button
          className="flex min-h-8 items-center gap-2 text-[13px] text-muted hover:text-text"
          onClick={onBack}
        >
          <ArrowLeft size={15} />
          {back}
        </button>
      )}
      <div className={cn(actions, "justify-between")}>
        <h1 ref={ref} tabIndex={-1}>
          {children}
        </h1>
        {tools}
      </div>
    </div>
  );
}

export function Panel({
  title,
  tools,
  children,
}: {
  title: string;
  tools?: ReactNode;
  children: ReactNode;
}) {
  const ref = useRef<HTMLHeadingElement>(null);
  const previous = useRef(title);
  useEffect(() => {
    if (previous.current === title) return;
    previous.current = title;
    ref.current?.focus();
  }, [title]);
  return (
    <section aria-label={title} className={styles.panel}>
      <div
        className={cn(
          actions,
          "min-h-15 justify-between border-b border-divider px-5 py-3",
        )}
      >
        <h2 ref={ref} tabIndex={-1}>
          {title}
        </h2>
        {tools}
      </div>
      <div className="space-y-4 p-5">{children}</div>
    </section>
  );
}

export function Notice({
  children,
  error = false,
}: {
  children: ReactNode;
  error?: boolean;
}) {
  const Icon = error ? CircleAlert : Info;
  return (
    <div
      role={error ? "alert" : "note"}
      className={cn(
        "flex items-start gap-3 rounded-lg border p-4",
        error
          ? "border-bad/30 bg-bad/5 text-bad"
          : "border-info/30 bg-info/5 text-info",
      )}
    >
      <Icon size={18} className="mt-0.5 shrink-0" />
      <div>{children}</div>
    </div>
  );
}

export function Field({
  label,
  value,
  onChange,
  options,
  type = "text",
  disabled = false,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  options?: readonly string[];
  type?: string;
  disabled?: boolean;
}) {
  return (
    <label className="flex min-w-0 flex-col gap-2 text-[13px] font-medium text-text-2">
      {label}
      {options ? (
        <select
          className={control}
          disabled={disabled}
          value={value}
          onChange={(event) => onChange(event.target.value)}
        >
          {options.map((item) => (
            <option key={item}>{item}</option>
          ))}
        </select>
      ) : (
        <input
          className={control}
          disabled={disabled}
          type={type}
          value={value}
          onChange={(event) => onChange(event.target.value)}
        />
      )}
    </label>
  );
}

export function Discard({
  cancel,
  confirm,
}: {
  cancel: () => void;
  confirm: () => void;
}) {
  return (
    <>
      <Heading>Discard unsaved changes?</Heading>
      <p>The saved claim stays as it is. You lose the edits in this draft.</p>
      <div className={actions}>
        <button className={styles.primary} onClick={cancel}>
          Keep editing
        </button>
        <button className={styles.control} onClick={confirm}>
          Discard changes
        </button>
      </div>
    </>
  );
}

export function Check({
  children,
  checked,
  onChange,
  disabled = false,
}: {
  children: ReactNode;
  checked: boolean;
  onChange: (checked: boolean) => void;
  disabled?: boolean;
}) {
  return (
    <label className="flex min-h-9 items-center gap-3">
      <input
        type="checkbox"
        className="size-5 shrink-0 accent-accent"
        disabled={disabled}
        checked={checked}
        onChange={(event) => onChange(event.target.checked)}
      />
      {children}
    </label>
  );
}
