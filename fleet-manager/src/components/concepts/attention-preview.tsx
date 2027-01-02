import {
  ArrowLeft,
  ChevronLeft,
  ChevronRight,
  CircleCheck,
  Network,
  Search,
} from "lucide-react";
import { useState } from "react";
import { cn } from "@/lib/utils";
import { issueOf, type Cluster, type Environment } from "./fixtures";
import { planes } from "./planes-preview";
import { Dropdown } from "./dropdown";
import styles from "./dashboard.module.css";

export function notifications(
  fleet: Cluster[],
  environment: Environment | undefined,
) {
  const clusters = fleet.flatMap((c) => {
    const issue = issueOf(c);
    if (!issue) return [];
    return [
      {
        ...issue,
        subject: c.name,
        scope: c.environment as string,
        priority: c.issue === "broker" ? 0 : c.issue === "backup" ? 1 : 2,
        cluster: c,
      },
    ];
  });
  const management = planes.flatMap((plane) =>
    plane.issue &&
    (!environment || plane.production === (environment === "Production"))
      ? [
          {
            subject: plane.name,
            scope: "Management plane",
            priority: 0,
            title: "Console not ready",
            detail: plane.issue,
            icon: Network,
            color: "text-bad",
            age: "8 min",
            plane,
          },
        ]
      : [],
  );
  return [...management, ...clusters].sort((a, b) => a.priority - b.priority);
}
export type Notice = ReturnType<typeof notifications>[number];
export type NoticeFields = Pick<
  Notice,
  | "title"
  | "detail"
  | "subject"
  | "scope"
  | "icon"
  | "color"
  | "priority"
  | "age"
>;
type OpenNotice<T> = (item: T) => void;
export type AttentionProps<T extends NoticeFields = Notice> = {
  show: OpenNotice<T>;
  items: T[];
  viewAll: () => void;
};

function NoticeRow<T extends NoticeFields>({
  item,
  show,
  full = false,
}: {
  show: OpenNotice<T>;
  item: T;
  full?: boolean;
}) {
  return (
    <button
      className="group flex min-h-17 w-full items-center gap-3 border-b border-divider py-3 text-left last:border-none"
      onClick={() => show(item)}
    >
      <span
        className={cn(
          "grid size-8 shrink-0 place-items-center rounded-lg bg-current/10",
          item.color,
        )}
      >
        <item.icon size={16} />
      </span>
      <span
        className={cn(
          "grid min-w-0 grow items-center gap-x-4",
          full && "@min-[760px]/content:grid-cols-[minmax(215px,1fr)_2fr]",
        )}
      >
        <span>
          <span className="block leading-5 font-medium group-hover:underline">
            {item.title}
          </span>
          <span className="block text-[13px] wrap-anywhere text-muted">
            {item.subject} · {item.scope}
          </span>
        </span>
        {full && (
          <span className="mt-1 text-[13px] text-text-2">{item.detail}</span>
        )}
      </span>
      {full && (
        <span
          className={cn(
            "hidden rounded-md bg-current/10 px-2 py-1 text-xs font-medium @min-[540px]/content:inline",
            item.color,
          )}
        >
          {item.priority === 2 ? "Warning" : "Critical"}
        </span>
      )}
      <span className="text-xs whitespace-nowrap text-muted">
        {item.age} ago
      </span>
      <ChevronRight
        className="shrink-0 text-muted group-hover:text-text"
        size={15}
      />
    </button>
  );
}
export function Attention<T extends NoticeFields>({
  items,
  viewAll,
  show,
}: AttentionProps<T>) {
  return (
    <section
      aria-label="Needs attention"
      className={cn(
        styles.panel,
        "order-first flex flex-col px-5 @min-[720px]/content:order-none",
      )}
    >
      <div className="flex flex-wrap items-center gap-2 pt-4 pb-1">
        <h2>Needs attention</h2>
        <span className="rounded-md bg-panel-2 px-2 text-xs leading-5 font-semibold text-text-2">
          {items.length}
        </span>
        {items.length > 3 && (
          <button
            className="ml-auto flex min-h-8 items-center gap-1 text-[13px] font-medium text-accent hover:underline"
            onClick={viewAll}
          >
            View all
            <ChevronRight size={14} />
          </button>
        )}
      </div>
      {items.slice(0, 3).map((item) => (
        <NoticeRow show={show} key={item.subject} item={item} />
      ))}
      {!items.length && (
        <div className="flex grow items-center justify-center gap-2 py-6 text-sm text-muted">
          <CircleCheck size={18} className="text-ok" />
          No active alerts
        </div>
      )}
    </section>
  );
}

const pageSize = 6;
export function Notifications<T extends NoticeFields>({
  items,
  show,
  back,
}: {
  show: OpenNotice<T>;
  items: T[];
  back: () => void;
}) {
  const [query, search] = useState("");
  const [severity, filter] = useState("All severities");
  const [page, go] = useState(0);
  const filtered = items.filter(
    (item) =>
      (severity === "All severities" ||
        (severity === "Warning") === (item.priority === 2)) &&
      [item.title, item.subject, item.scope, item.detail]
        .join(" ")
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  );
  const start = page * pageSize;
  return (
    <>
      <button
        className="flex min-h-7 w-fit items-center gap-2 text-[13px] text-muted hover:text-text"
        onClick={back}
      >
        <ArrowLeft size={14} />
        Back to fleet overview
      </button>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1>Needs attention</h1>
        <div className="flex flex-wrap gap-2">
          <label className={cn(styles.control, "min-w-36 flex-1")}>
            <Search size={16} />
            <input
              aria-label="Search notifications"
              type="search"
              placeholder="Search notifications"
              value={query}
              onChange={(event) => {
                search(event.target.value);
                go(0);
              }}
            />
          </label>
          <Dropdown
            label="Severity"
            value={severity}
            options={["All severities", "Critical", "Warning"]}
            onChange={(value) => {
              filter(value);
              go(0);
            }}
            dots={{ Critical: "text-bad", Warning: "text-warn" }}
          />
        </div>
      </div>
      <section className={styles.panel}>
        <div className="px-5">
          {filtered.slice(start, start + pageSize).map((item) => (
            <NoticeRow show={show} key={item.subject} item={item} full />
          ))}
        </div>
        {!filtered.length ? (
          <p role="status" className="p-6 text-center text-muted">
            No notifications match these filters.
          </p>
        ) : (
          <div className="flex flex-wrap items-center justify-between gap-2 border-t border-divider px-5 py-3">
            <p role="status" className="text-[13px] text-muted">
              {start + 1}–{Math.min(start + pageSize, filtered.length)} of{" "}
              {filtered.length} notifications
            </p>
            {filtered.length > pageSize && (
              <div className="flex gap-2">
                <button
                  className={styles.control}
                  aria-label="Previous notifications"
                  disabled={!page}
                  onClick={() => go(page - 1)}
                >
                  <ChevronLeft size={15} />
                </button>
                <button
                  className={styles.control}
                  aria-label="Next notifications"
                  disabled={start + pageSize >= filtered.length}
                  onClick={() => go(page + 1)}
                >
                  <ChevronRight size={15} />
                </button>
              </div>
            )}
          </div>
        )}
      </section>
    </>
  );
}
