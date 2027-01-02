import { useState, type ReactNode } from "react";
import { ArrowLeft, ChevronRight, Search } from "lucide-react";
import { cn } from "@/lib/utils";
import { Dropdown } from "./dropdown";
import { WorkspaceLink } from "./workspace-navigation";
import styles from "./dashboard.module.css";

export function ResourceHeader({
  title,
  description,
  action,
}: {
  title: string;
  description: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div className="min-w-0">
        <h1>{title}</h1>
        <div className="mt-1 text-muted">{description}</div>
      </div>
      {action}
    </div>
  );
}

export function ResourcePanel({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  return (
    <section
      className={cn(styles.panel, "grid grid-cols-1 content-start gap-4 p-5")}
    >
      <h2>{title}</h2>
      {children}
    </section>
  );
}

export type ResourceRow = {
  href: string;
  name: string;
  scope: string;
  state: string;
  tone: "ok" | "warn" | "bad" | "muted";
  usage: ReactNode;
};
const columns =
  "grid-cols-[minmax(0,1fr)_auto_16px] @min-[640px]/content:grid-cols-[1.4fr_1fr_1fr_1fr_16px]";

/** ResourceList takes one app path per row. An error replaces the count and all rows. */
export function ResourceList({
  title,
  description,
  action,
  rows,
  error,
  retry,
}: {
  title: string;
  description: ReactNode;
  action?: ReactNode;
  rows: ResourceRow[];
  error?: string;
  retry?: () => void;
}) {
  const [query, search] = useState("");
  const [status, filter] = useState("All states");
  const matches = rows.filter(
    (row) =>
      (status === "All states" || row.state === status) &&
      [row.name, row.scope].some((field) =>
        field.toLowerCase().includes(query.trim().toLowerCase()),
      ),
  );
  return (
    <>
      <ResourceHeader title={title} description={description} action={action} />
      {error ? (
        <div
          role="alert"
          className={cn(
            styles.panel,
            "flex flex-wrap items-center justify-between gap-3 p-5 text-bad",
          )}
        >
          {error}
          {retry && (
            <button className={styles.control} onClick={retry}>
              Retry
            </button>
          )}
        </div>
      ) : (
        <section className={styles.panel}>
          <div className="flex flex-wrap items-center gap-3 p-5">
            <h2 className="mr-auto">
              {matches.length} of {rows.length} resources
            </h2>
            <label className={cn(styles.control, "min-w-0")}>
              <Search size={16} />
              <input
                aria-label={"Search " + title}
                placeholder="Search name or scope"
                type="search"
                value={query}
                onChange={(event) => search(event.target.value)}
              />
            </label>
            <Dropdown
              label="State"
              options={["All states", ...new Set(rows.map((row) => row.state))]}
              value={status}
              onChange={filter}
            />
          </div>
          <div aria-hidden className={cn(styles.row, styles.labels, columns)}>
            <span>Name</span>
            <span className="hidden @min-[640px]/content:block">Scope</span>
            <span>State</span>
            <span className="hidden @min-[640px]/content:block">Used by</span>
          </div>
          {matches.map((row) => (
            <WorkspaceLink
              href={row.href}
              key={row.href}
              className={cn(styles.row, columns, "py-3 hover:bg-panel-2/50")}
            >
              <span>
                <span className="font-mono font-medium text-text">
                  {row.name}
                </span>
                <span className="mt-1 block text-xs text-muted @min-[640px]/content:hidden">
                  {row.scope} · {row.usage}
                </span>
              </span>
              <span className="hidden @min-[640px]/content:block">
                {row.scope}
              </span>
              <span
                className={cn(
                  "flex items-center gap-2 font-medium",
                  {
                    ok: "text-ok",
                    bad: "text-bad",
                    warn: "text-warn",
                    muted: "text-muted",
                  }[row.tone],
                )}
              >
                <span className="size-1.5 rounded-full bg-current" />
                {row.state}
              </span>
              <span className="hidden @min-[640px]/content:block">
                {row.usage}
              </span>
              <ChevronRight size={15} />
            </WorkspaceLink>
          ))}
          {!matches.length && (
            <p role="status" className="p-8 text-center text-muted">
              {rows.length
                ? "No resources match these filters."
                : "No resources yet."}
            </p>
          )}
        </section>
      )}
    </>
  );
}

type PageProps = {
  title: string;
  description: ReactNode;
  children: ReactNode;
  aside?: ReactNode;
  action?: ReactNode;
  back?: { href: string; label: string };
};

export function ResourceDetail({
  back,
  children,
  aside,
  ...header
}: PageProps) {
  return (
    <>
      {back && (
        <WorkspaceLink
          href={back.href}
          className="flex min-h-7 w-fit items-center gap-2 text-muted hover:text-text"
        >
          <ArrowLeft size={16} />
          {back.label}
        </WorkspaceLink>
      )}
      <ResourceHeader {...header} />
      <div
        className={cn(
          "grid items-start gap-5",
          aside &&
            "@min-[760px]/content:grid-cols-[minmax(0,1.8fr)_minmax(260px,1fr)]",
        )}
      >
        <div className="grid min-w-0 gap-5">{children}</div>
        {aside && <div className="grid min-w-0 gap-5">{aside}</div>}
      </div>
    </>
  );
}

/** ResourceEditor keeps its actions in view. The caller owns the draft and save feedback. */
export function ResourceEditor({
  dirty,
  blocked,
  onReset,
  onSave,
  feedback,
  saveLabel = "Save preview",
  ...page
}: PageProps & {
  dirty: boolean;
  blocked?: string;
  feedback?: ReactNode;
  onReset: () => void;
  onSave: () => void;
  saveLabel?: string;
}) {
  return (
    <>
      <ResourceDetail {...page} />
      <div
        className={cn(
          styles.panel,
          "sticky bottom-2 z-10 flex flex-wrap items-center gap-3 p-4 shadow-sm",
        )}
      >
        <div className="min-w-24 flex-1 text-[13px] text-muted">
          {feedback ?? (
            <p role="status">
              {blocked || (dirty ? "Unsaved changes" : "No unsaved changes")}
            </p>
          )}
        </div>
        <button className={styles.control} disabled={!dirty} onClick={onReset}>
          Reset
        </button>
        <button
          className={styles.primary}
          disabled={!dirty || !!blocked}
          onClick={onSave}
        >
          {saveLabel}
        </button>
      </div>
    </>
  );
}
