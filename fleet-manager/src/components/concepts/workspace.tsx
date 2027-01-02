import { useEffect, useRef, useState, type ReactNode } from "react";
import {
  Box,
  Clock3,
  GitBranch,
  LayoutDashboard,
  Network,
  PanelLeft,
  Settings2,
  X,
} from "lucide-react";
import { returnPath } from "@/lib/auth/return-path";
import { gitBase, gitPath } from "@/lib/git-layout";
import { KindMap } from "@/lib/k8s/kinds";
import { Logo } from "../fleet/logo";
import { cn } from "@/lib/utils";
import {
  Account,
  Breadcrumbs,
  Navigation,
  SignIn,
  WorkspaceLink,
  useWorkspaceTheme,
  type WorkspaceRole,
} from "./workspace-navigation";
import { environments, type Cluster } from "./fixtures";
import { PlanePage, Planes, planes, type Plane } from "./planes-preview";
import {
  WorkspaceFleet,
  clusterPath,
  identity,
  sampleFleet,
} from "./workspace-fleet";
import { Setup, type EnvironmentProposal } from "./workspace-setup";
import { useWorkspaceSettings, WorkspaceSettings } from "./workspace-settings";
import styles from "./dashboard.module.css";
import workspace from "./workspace.module.css";

export const scenarios = [
  "Normal",
  "Loading",
  "Unreadable",
  "Stale",
  "Empty",
  "Quiet",
  "Busy",
  "Partial",
  "No environments",
  "Git",
  "Direct",
  "Expired",
  "Conflict",
  "Read only",
] as const;
export type Scenario = (typeof scenarios)[number];
type Props = {
  initialPath?: string;
  role?: WorkspaceRole;
  scenario?: Scenario;
  collapsed?: boolean;
  palette?: "Graphite" | "Navy";
  renderPage?: (path: string) => ReactNode;
};

function route(initialPath: string) {
  const hash = window.location.hash.slice(1);
  return hash.startsWith("/fleet") ||
    hash.startsWith("/setup") ||
    hash.startsWith("/auth/")
    ? hash
    : initialPath;
}

function PlanesPreview({
  path,
  component,
  colors,
  fleet,
  availablePlanes,
  navigate,
}: {
  path: string;
  component?: string;
  colors: ReadonlyMap<string, string>;
  fleet: Cluster[];
  availablePlanes: Plane[];
  navigate: (path: string) => void;
}) {
  const open = (row: Cluster) => navigate(clusterPath(row));
  const inspect = (plane: Plane, component?: string) =>
    navigate(
      "/fleet/planes/platform/" +
        plane.name +
        (component ? "?component=" + component : ""),
    );
  const plane = availablePlanes.find(
    (item) => path === "/fleet/planes/platform/" + item.name,
  );
  if (!plane)
    return (
      <Planes
        items={availablePlanes}
        fleet={fleet}
        open={open}
        inspect={inspect}
      />
    );
  return (
    <>
      <WorkspaceLink
        href="/fleet/planes"
        className="min-h-7 text-muted hover:text-text"
      >
        Back to management planes
      </WorkspaceLink>
      <PlanePage
        plane={plane}
        colors={colors}
        open={open}
        fleet={fleet}
        component={component}
      />
    </>
  );
}

function Banners({
  scenario,
  files,
  onSignedIn,
}: {
  scenario: Scenario;
  files: string[];
  onSignedIn: () => void;
}) {
  if (scenario === "Expired")
    return (
      <div
        role="alert"
        className={cn(styles.panel, "flex flex-wrap items-center gap-3 p-4")}
      >
        <Clock3 size={18} className="text-warn" />
        <div className="min-w-40 flex-1">
          <strong>Your session ended</strong>
          <p className="text-muted">
            Your edits stay here. Sign in on the new tab, then return to this
            page.
          </p>
        </div>
        <WorkspaceLink
          href="/auth/signed-in"
          target="_blank"
          rel="noreferrer"
          onClick={onSignedIn}
          className={styles.control}
        >
          Open sign-in
        </WorkspaceLink>
      </div>
    );
  if (!files.length) return null;
  return (
    <section className={cn(styles.panel, "flex items-start gap-3 p-4")}>
      <GitBranch size={18} className="mt-0.5 shrink-0 text-info" />
      <div className="min-w-0">
        <h2>GitOps has pending changes</h2>
        {files.map((file, index) => (
          <p key={file} className="mt-1 text-[13px] text-muted">
            <code>{file}</code> ·{" "}
            {scenario === "Git" && index === 0
              ? "Pushed 2 min ago"
              : "Just pushed"}
          </p>
        ))}
      </div>
    </section>
  );
}

/**
 * Workspace renders sample pages inside the Graphite preview. Pass an app
 * path as initialPath. Return a page from renderPage for each path your
 * story supplies and null to use the built-in examples for other paths.
 */
export function Workspace({
  initialPath = "/fleet",
  scenario = "Normal",
  role = "admin",
  collapsed = false,
  palette = "Graphite",
  renderPage,
}: Props) {
  const standalone =
    window.top === window &&
    new URLSearchParams(window.location.search).get("viewMode") === "story";
  const [url, setUrl] = useState(() =>
    standalone ? route(initialPath) : initialPath,
  );
  const [pathname, query] = url.split("?");
  const params = new URLSearchParams(query);
  const denied = role === "cluster-manager" && pathname.startsWith("/setup");
  const path = denied
    ? "/fleet/no-access"
    : pathname === "/" || (role === "local" && pathname.startsWith("/auth/"))
      ? "/fleet"
      : pathname;
  const [sample, setSample] = useState<Scenario>(
    role === "local" && scenario === "Expired" ? "Normal" : scenario,
  );
  const settings = useWorkspaceSettings(sample);
  const folder = gitBase(settings.saved["git.path"]) ?? "";
  const [claimFile] = useState(() =>
    scenario === "Git"
      ? gitPath(folder, KindMap.CamundaClusterClaim, {
          apiVersion: "",
          kind: "CamundaClusterClaim",
          namespace: "team-a",
          name: "orders",
        })
      : undefined,
  );
  const [pending, setPending] = useState(
    new Map<string, EnvironmentProposal>(),
  );
  const [colors, setColors] = useState(new Map<string, string>());
  const files = Array.from(pending.values(), (change) => change.file);
  if (claimFile) files.unshift(claimFile);
  const rows = sampleFleet(sample);
  const available = !(
    ["Unreadable", "Loading", "Stale"] as Scenario[]
  ).includes(sample);
  const [pins, setPins] = useState(["team-orders/orders", "team-old/archive"]);
  function togglePin(id: string) {
    setPins((prev) =>
      prev.includes(id) ? prev.filter((pin) => pin !== id) : [...prev, id],
    );
  }
  const [mobileOpen, setMobileOpen] = useState(false);
  const [hidden, hide] = useState(collapsed);
  const { scheme, theme } = useWorkspaceTheme();
  const root = useRef<HTMLDivElement>(null);
  const toggle = useRef<HTMLButtonElement>(null);
  const rail = useRef<HTMLElement>(null);
  const prev = useRef(url);
  useEffect(() => {
    if (!standalone) return;
    const back = () => {
      setMobileOpen(false);
      setUrl(route(initialPath));
    };
    window.addEventListener("popstate", back);
    return () => window.removeEventListener("popstate", back);
  }, [initialPath, standalone]);
  useEffect(() => {
    if (prev.current === url) return;
    prev.current = url;
    root.current?.querySelector("main")?.focus({ preventScroll: true });
    root.current?.scrollIntoView?.({ block: "start" });
  }, [url]);
  function navigate(next: string) {
    if (sample === "Expired" && signIn && !next.startsWith("/auth/"))
      setSample("Normal");
    if (standalone && next !== url)
      window.history.pushState(null, "", "#" + next);
    setMobileOpen(false);
    if (next === url) root.current?.querySelector("main")?.focus();
    setUrl(next);
  }
  const mobile = () => (root.current?.clientWidth ?? 0) < 1024;
  function close() {
    setMobileOpen(false);
    toggle.current?.focus();
  }
  const admin = role !== "cluster-manager";
  const isSetup = path.startsWith("/setup");
  const isPlanes = path.startsWith("/fleet/planes");
  const labels = new Set<string>(
    sample === "No environments" || sample === "Empty" ? [] : environments,
  );
  for (const name of colors.keys())
    labels.add(name[0].toUpperCase() + name.slice(1));
  const choices = [...labels];
  const hasEnvironments = choices.length > 0;
  const scope = hasEnvironments ? (params.get("environment") ?? "") : "";
  const isPinned = pins.some((pin) => path === "/fleet/clusters/" + pin);
  const title =
    path === "/setup"
      ? "Setup"
      : isPlanes
        ? "Management planes"
        : path === "/fleet/no-access"
          ? "Access denied"
          : path === "/fleet/option"
            ? "archive-store"
            : path === "/fleet/attention"
              ? "Needs attention"
              : path === "/fleet/clusters/new"
                ? "New cluster"
                : path.startsWith("/fleet/clusters/")
                  ? path.split("/").at(-1)!
                  : scope || "Fleet overview";
  const signIn = path.startsWith("/auth/") && role !== "local";
  const status =
    sample === "Stale"
      ? "Disconnected"
      : sample === "Loading"
        ? "Connecting"
        : sample === "Unreadable"
          ? "Unavailable"
          : sample === "Expired"
            ? "Session ended"
            : sample === "Partial"
              ? "Partial data"
              : "Live";
  function content() {
    if (path === "/fleet/no-access")
      return (
        <div
          className={cn(
            styles.panel,
            "grid max-w-xl justify-items-start gap-4 p-6",
          )}
        >
          <h1>Setup is for admins</h1>
          <p>
            As a cluster manager, you can manage clusters and management planes.
            Ask an admin to change Setup.
          </p>
          <WorkspaceLink href="/fleet" className={styles.primary}>
            Go to Fleet
          </WorkspaceLink>
        </div>
      );
    const custom = renderPage?.(path);
    if (custom != null) return custom;
    if (isSetup)
      return (
        <Setup
          path={path}
          scenario={sample}
          edits={{
            choices,
            colors,
            apply: (name, color) =>
              setColors((prev) => new Map(prev).set(name, color)),
            branch: settings.saved["git.repository"]
              ? settings.saved["git.branch"] ||
                "the repository’s default branch"
              : undefined,
            pending,
            push: (name, color) => {
              const file = gitPath(folder, KindMap.Environment, {
                apiVersion: "",
                kind: "Environment",
                name,
              });
              setPending((prev) => new Map(prev).set(name, { color, file }));
            },
          }}
          settings={
            <WorkspaceSettings
              settings={settings}
              local={role === "local"}
              scenario={sample}
              retry={() => setSample("Normal")}
            />
          }
          retry={() => setSample("Normal")}
        />
      );
    if (isPlanes && available)
      return (
        <PlanesPreview
          colors={colors}
          component={params.get("component") ?? undefined}
          path={path}
          availablePlanes={
            sample === "Quiet" || sample === "Empty"
              ? planes.filter((plane) => !plane.issue)
              : planes
          }
          fleet={rows.filter(
            (row): row is Cluster =>
              !row.mode &&
              environments.some((name) => name === row.environment),
          )}
          navigate={navigate}
        />
      );
    return (
      <WorkspaceFleet
        key={scope}
        rows={rows}
        choices={choices}
        colors={colors}
        path={path}
        tab={params.get("tab")}
        scope={scope}
        scenario={sample}
        pins={pins}
        togglePin={togglePin}
        retry={() => setSample("Normal")}
      />
    );
  }
  return (
    <Navigation value={navigate}>
      <div
        ref={root}
        className={cn(
          styles.dashboard,
          workspace.root,
          "@container text-sm wrap-anywhere",
        )}
        data-palette={palette}
        style={{ colorScheme: scheme }}
      >
        {signIn ? (
          <SignIn
            path={path}
            theme={theme}
            returnTo={returnPath(params.get("return"))}
          />
        ) : (
          <div className="min-h-dvh @min-[1024px]:flex">
            <div
              className={cn(
                styles.rail,
                "shrink-0",
                mobileOpen ? "block" : "hidden",
                hidden ? "@min-[1024px]:hidden" : "@min-[1024px]:block",
              )}
            >
              <aside
                ref={rail}
                className={styles.sidebar}
                onKeyDown={(e) => {
                  if (e.key === "Escape" && mobile()) close();
                }}
              >
                <div
                  className={cn(
                    styles.brand,
                    "flex min-h-17 items-center justify-between pl-2",
                  )}
                >
                  <Logo />
                  <button
                    className={cn(
                      styles.icon,
                      "@min-[1024px]:absolute @min-[1024px]:invisible",
                    )}
                    aria-label="Close navigation"
                    onClick={close}
                  >
                    <X size={16} />
                  </button>
                </div>
                <nav aria-label="Workspace" className="space-y-1">
                  <WorkspaceLink
                    className={styles.nav}
                    href="/fleet"
                    aria-current={
                      !scope &&
                      !isPinned &&
                      !isSetup &&
                      !isPlanes &&
                      path !== "/fleet/no-access"
                        ? "page"
                        : undefined
                    }
                  >
                    <LayoutDashboard size={17} />
                    Fleet overview
                  </WorkspaceLink>
                  <WorkspaceLink
                    className={styles.nav}
                    href="/fleet/planes"
                    aria-current={isPlanes ? "page" : undefined}
                  >
                    <Network size={17} />
                    Management planes
                  </WorkspaceLink>
                  {admin && (
                    <WorkspaceLink
                      className={styles.nav}
                      href="/setup"
                      aria-current={isSetup ? "page" : undefined}
                    >
                      <Settings2 size={17} />
                      Setup
                    </WorkspaceLink>
                  )}
                </nav>
                {hasEnvironments && (
                  <nav aria-label="Environments">
                    <p className={workspace.caption}>Environments</p>
                    {[...choices, "No environment"].map((name) => (
                      <WorkspaceLink
                        key={name}
                        href={"/fleet?environment=" + encodeURIComponent(name)}
                        className={styles.nav}
                        aria-current={
                          scope === name && !isPinned && !isPlanes
                            ? "page"
                            : undefined
                        }
                      >
                        <span
                          style={{
                            backgroundColor: colors.get(name.toLowerCase()),
                          }}
                          className={cn(
                            "size-2 rounded-[2px]",
                            colors.get(name.toLowerCase()) === ""
                              ? "bg-muted"
                              : name === "Production"
                                ? "bg-info"
                                : name === "Staging"
                                  ? "bg-[var(--violet)]"
                                  : name === "Development"
                                    ? "bg-warn"
                                    : "bg-muted",
                          )}
                        />
                        {name}{" "}
                        {available && (
                          <span className="ml-auto text-xs">
                            {
                              rows.filter((row) => row.environment === name)
                                .length
                            }
                          </span>
                        )}
                      </WorkspaceLink>
                    ))}
                  </nav>
                )}
                {pins.length > 0 && (
                  <nav aria-label="Pinned clusters">
                    <p className={workspace.caption}>Pinned clusters</p>
                    {pins.map((id) => {
                      const row = rows.find((row) => identity(row) === id);
                      return available && row ? (
                        <WorkspaceLink
                          key={id}
                          href={clusterPath(row)}
                          className={styles.nav}
                          aria-current={
                            clusterPath(row) === path ? "page" : undefined
                          }
                        >
                          <Box size={16} className="shrink-0" />
                          <span>{id}</span>
                        </WorkspaceLink>
                      ) : (
                        <div
                          key={id}
                          className="flex items-center justify-between pl-3 text-xs text-muted"
                        >
                          <span>
                            {id}
                            <br />
                            Unavailable
                          </span>
                          <button
                            aria-label={"Remove pin " + id}
                            className={styles.icon}
                            onClick={() => togglePin(id)}
                          >
                            <X size={14} />
                          </button>
                        </div>
                      );
                    })}
                  </nav>
                )}
                <div className="mt-auto border-t border-divider px-3 pt-4 text-muted">
                  {role === "local"
                    ? "Login off"
                    : admin
                      ? "Alex Morgan"
                      : "Jamie Sun"}
                  <p className="font-medium text-text">
                    {admin ? "Administrator" : "Cluster manager"}
                  </p>
                </div>
              </aside>
            </div>
            <div className="min-w-0 grow">
              <header className="flex min-h-15 flex-wrap items-center gap-2 border-b border-border px-3 py-2 @min-[650px]:gap-3 @min-[650px]:px-6">
                <button
                  ref={toggle}
                  aria-label="Toggle navigation"
                  className={styles.icon}
                  onClick={() => {
                    if (!mobile()) {
                      hide(!hidden);
                      if (hidden)
                        requestAnimationFrame(() =>
                          rail.current
                            ?.querySelector<HTMLElement>("a")
                            ?.focus(),
                        );
                      return;
                    }
                    if (mobileOpen) {
                      close();
                      return;
                    }
                    setMobileOpen(true);
                    requestAnimationFrame(() =>
                      (
                        rail.current?.querySelector<HTMLElement>(
                          "a[aria-current]",
                        ) ?? rail.current?.querySelector<HTMLElement>("a")
                      )?.focus(),
                    );
                  }}
                >
                  <PanelLeft size={17} />
                </button>
                <Breadcrumbs path={path} title={title} />
                <span className="flex items-center gap-1.5 text-xs text-muted">
                  <span
                    className={cn(
                      "size-1.5 rounded-full",
                      status === "Live" ? "bg-ok" : "bg-warn",
                    )}
                  />
                  {status}
                </span>
                {theme}
                <Account role={role} expired={sample === "Expired"} />
              </header>
              <main
                tabIndex={-1}
                className="mx-auto max-w-[1480px] px-4 py-6 @min-[640px]:px-8 @min-[1250px]:px-10 @min-[1250px]:py-8"
              >
                <div className="@container/content flex flex-col gap-5">
                  <Banners
                    scenario={sample}
                    files={files}
                    onSignedIn={() => setSample("Normal")}
                  />
                  {content()}
                </div>
              </main>
            </div>
          </div>
        )}
      </div>
    </Navigation>
  );
}
