import { useEffect, useRef, useState } from "react";
import {
  Box,
  ChevronRight,
  Clock3,
  DatabaseBackup,
  LayoutDashboard,
  Network,
  PanelLeft,
  Plus,
  X,
} from "lucide-react";
import { Logo } from "../fleet/logo";
import { cn } from "@/lib/utils";
import styles from "./dashboard.module.css";
import { HeadingFocus, story } from "./operations-parts";
import { Create } from "./operations-create";
import { Delete, ClusterState } from "./operations-cluster";
import { Recovery, recoveryStarts } from "./operations-backups";
import { Management, planeStarts } from "./operations-plane";

export const starts = [
  "New cluster",
  "Waiting claim",
  "Rejected claim",
  "Git pending",
  "Unmanaged cluster",
  "Suspended cluster",
  "Diagnostics",
  "Delete cluster",
  "Blocked delete",
  ...recoveryStarts,
  "New plane",
  ...planeStarts,
  "Delete plane",
] as const;
type Start = (typeof starts)[number];

const destinations = [
  ["Fleet overview", "dashboard--fleet", LayoutDashboard],
  ["Management planes", "dashboard--planes", Network],
  ["New cluster", "operations--create-cluster", Plus],
  ["New management plane", "operations--create-plane", Plus],
  ["orders", "dashboard--healthy", Box],
  ["Backups", "operations--backups", DatabaseBackup],
  ["plane-production", "operations--plane", Network],
] as const;

export function Operations({ start }: { start: Start }) {
  const [toggle, setToggle] = useState(false);
  const toggleButton = useRef<HTMLButtonElement>(null);
  const closeButton = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (toggle) closeButton.current?.focus();
  }, [toggle]);
  const plane =
    start === "New plane" ||
    start === "Delete plane" ||
    planeStarts.some((item) => item === start);
  const title = plane ? "Management planes" : "Fleet overview";
  return (
    <div
      className={cn(
        styles.dashboard,
        "@container wrap-anywhere [--control-edge-strong:light-dark(#838997,#777e8c)]",
      )}
    >
      <div className="min-h-dvh @min-[1024px]:flex">
        <div
          className={cn(
            styles.rail,
            "shrink-0",
            toggle
              ? "block @min-[1024px]:hidden"
              : "hidden @min-[1024px]:block",
          )}
        >
          <aside className={styles.sidebar}>
            <div
              className={cn(
                styles.brand,
                "flex min-h-17 items-center justify-between pl-2",
              )}
            >
              <Logo />
              <button
                ref={closeButton}
                aria-label="Close navigation"
                className={cn(styles.icon, "@min-[1024px]:invisible")}
                onClick={() => {
                  setToggle(false);
                  toggleButton.current?.focus();
                }}
              >
                <X size={16} />
              </button>
            </div>
            <nav aria-label="Workspace" className="space-y-1">
              {destinations.map(([label, id, Icon], index) => (
                <div key={id}>
                  {index === 4 && (
                    <p className="px-3 pt-6 pb-2 text-[11px] font-semibold tracking-widest text-muted uppercase">
                      Shortcuts
                    </p>
                  )}
                  <a
                    target="_top"
                    className={styles.nav}
                    href={story(id)}
                    aria-current={label === title ? "location" : undefined}
                  >
                    <Icon size={17} />
                    {label}
                  </a>
                </div>
              ))}
            </nav>
            <div className="mt-auto border-t border-divider px-2 pt-5">
              Alex Morgan
              <span className="block text-xs text-muted">Cluster manager</span>
            </div>
          </aside>
        </div>
        <div className="min-w-0 grow">
          <header className="flex min-h-15 items-center gap-2 border-b border-border px-3 text-[13px] @min-[650px]:px-6">
            <button
              ref={toggleButton}
              className={styles.icon}
              onClick={() => setToggle(!toggle)}
              aria-label="Toggle navigation"
            >
              <PanelLeft size={17} />
            </button>
            <a
              href={story(plane ? "dashboard--planes" : "dashboard--fleet")}
              target="_top"
              className="inline-flex min-h-8 items-center text-muted hover:text-text"
            >
              {title}
            </a>
            <ChevronRight className="shrink-0 text-muted" size={14} />
            <span>{start}</span>
            <span className="ml-auto flex shrink-0 items-center gap-2 text-xs text-muted">
              <Clock3 size={14} />
              Preview
              <span className="hidden @min-[600px]:inline">
                · Nov 10, 12:00 UTC
              </span>
            </span>
          </header>
          <main className="mx-auto max-w-[1480px] px-4 py-6 @min-[640px]:px-8 @min-[1250px]:px-10 @min-[1250px]:py-8">
            <div key={start} className="@container/content flex flex-col gap-5">
              <HeadingFocus>
                <Page start={start} />
              </HeadingFocus>
            </div>
          </main>
        </div>
      </div>
    </div>
  );
}

function Page({ start }: { start: Start }) {
  switch (start) {
    case "New cluster":
    case "New plane":
      return <Create plane={start === "New plane"} />;
    case "Blocked delete":
    case "Delete cluster":
    case "Delete plane":
      return (
        <Delete
          plane={start === "Delete plane"}
          blocked={start === "Blocked delete"}
        />
      );
    case "Waiting claim":
    case "Rejected claim":
    case "Git pending":
    case "Unmanaged cluster":
    case "Suspended cluster":
    case "Diagnostics":
      return <ClusterState start={start} />;
    default:
      const recovery = recoveryStarts.find((item) => item === start);
      if (recovery) return <Recovery start={recovery} />;
      const management = planeStarts.find((item) => item === start);
      return management && <Management start={management} />;
  }
}
