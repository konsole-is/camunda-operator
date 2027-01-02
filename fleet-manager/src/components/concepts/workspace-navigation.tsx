import {
  createContext,
  useContext,
  useState,
  type ComponentProps,
  type ReactNode,
} from "react";
import { ChevronRight, CircleAlert, LogOut, SunMoon } from "lucide-react";
import { Popover } from "radix-ui";
import { Logo } from "../fleet/logo";
import { setupBreadcrumb, setupItemOf } from "../fleet/nav";
import type { SignInState } from "../auth/sign-in-card";
import { cn } from "@/lib/utils";
import styles from "./dashboard.module.css";
import { Dropdown } from "./dropdown";

export const Navigation = createContext<(path: string) => void>(() => {});

const PreviewUrl = createContext("");

export function WorkspaceStory({
  id,
  children,
}: {
  id: string;
  children: ReactNode;
}) {
  const query = new URLSearchParams(window.location.search);
  if (query.get("viewMode") !== "docs") return children;
  query.set("viewMode", "story");
  query.set("id", id);
  return <PreviewUrl value={"?" + query}>{children}</PreviewUrl>;
}

/** WorkspaceLink keeps app paths inside the preview, even in a new tab. */
export function WorkspaceLink({
  href,
  onClick,
  ...props
}: ComponentProps<"a"> & { href: string }) {
  const navigate = useContext(Navigation);
  const preview = useContext(PreviewUrl);
  return (
    <a
      {...props}
      href={preview + "#" + href}
      onClick={(event) => {
        onClick?.(event);
        if (
          event.defaultPrevented ||
          (props.target && props.target !== "_self") ||
          event.currentTarget.hasAttribute("download") ||
          event.metaKey ||
          event.ctrlKey ||
          event.shiftKey ||
          event.altKey ||
          event.button !== 0
        )
          return;
        event.preventDefault();
        navigate(href);
      }}
    />
  );
}

export type WorkspaceRole = "admin" | "cluster-manager" | "local";

export function Account({
  role,
  expired,
}: {
  role: WorkspaceRole;
  expired: boolean;
}) {
  if (role === "local") return null;
  const admin = role === "admin";
  return (
    <Popover.Root>
      <Popover.Trigger
        aria-label={admin ? "AM, Account" : "JS, Account"}
        className="grid size-9 shrink-0 place-items-center rounded-full bg-[var(--violet)]/15 text-[13px] font-semibold text-[var(--violet)]"
      >
        {admin ? "AM" : "JS"}
      </Popover.Trigger>
      <Popover.Content
        aria-label="Account"
        sideOffset={10}
        align="end"
        collisionPadding={12}
        className={cn(styles.menu, "grid w-64 gap-3 p-4")}
      >
        <div>
          <strong>{admin ? "Alex Morgan" : "Jamie Sun"}</strong>
          <p className="text-muted">{admin ? "alex" : "jamie"}@example.com</p>
        </div>
        <div>
          {admin ? "Administrator" : "Cluster manager"}
          <p className="text-xs text-muted">
            {expired ? "Session ended" : "Session ends at 18:30 UTC"}
          </p>
        </div>
        <WorkspaceLink href="/auth/signed-out" className={styles.control}>
          <LogOut size={15} /> Sign out
        </WorkspaceLink>
      </Popover.Content>
    </Popover.Root>
  );
}

const outcomes = {
  "signed-in": [
    "You are signed in",
    "Close this tab and return to your work.",
    "",
  ],
  "signed-out": [
    "You are signed out",
    "You can still be signed in at login.example.com.",
    "Sign in again",
  ],
  "session-ended": [
    "Your session ended",
    "Sessions last 8 hours. Sign in to return to the page you had open.",
    "Sign in again",
  ],
  unreachable: [
    "Login provider unavailable",
    "The login provider login.example.com did not respond. Try again in a moment.",
    "Try again",
  ],
  failed: [
    "Sign-in failed",
    "Sign-in did not finish. If this happens again, contact your administrator.",
    "Try again",
  ],
  "no-access": [
    "No access",
    "The account sam@example.com belongs to no Fleet Manager group. Ask an administrator for access.",
    "Sign in with another account",
  ],
  "sign-in": [
    "Sign in",
    "Use your organization’s account at login.example.com to open Fleet Manager.",
    "Continue to sign in",
  ],
} satisfies Record<SignInState | "sign-in", string[]>;

export function SignIn({
  path,
  returnTo,
  theme,
}: {
  path: string;
  returnTo: string;
  theme: ReactNode;
}) {
  const state = path.slice("/auth/".length);
  const [title, message, action] = Object.hasOwn(outcomes, state)
    ? outcomes[state as keyof typeof outcomes]
    : outcomes["sign-in"];
  const problem = ["no-access", "unreachable", "failed"].includes(state);
  return (
    <div className="min-h-dvh px-4 py-5">
      <div className="flex justify-end">{theme}</div>
      <main
        tabIndex={-1}
        className={cn(
          styles.panel,
          "mx-auto mt-[12vh] grid max-w-[432px] gap-6 p-7",
        )}
      >
        <div className={styles.brand}>
          <Logo />
        </div>
        <div className="grid gap-3">
          <h1>{title}</h1>
          <div className="flex gap-2 text-text-2">
            {problem && (
              <CircleAlert className="mt-0.5 shrink-0 text-bad" size={17} />
            )}
            <p>{message}</p>
          </div>
        </div>
        {action && (
          <WorkspaceLink href={returnTo} className={styles.primary}>
            {action}
            <ChevronRight size={16} />
          </WorkspaceLink>
        )}
      </main>
    </div>
  );
}

export function useWorkspaceTheme() {
  const [choice, choose] = useState("Theme");
  const scheme =
    choice === "System"
      ? "light dark"
      : choice === "Theme"
        ? undefined
        : choice.toLowerCase();
  const theme = (
    <div className="flex items-center gap-1">
      <SunMoon size={16} className="hidden text-muted @min-[640px]:block" />
      <Dropdown
        label="Theme"
        value={choice}
        onChange={choose}
        options={["Light", "Dark", "System"]}
      />
    </div>
  );
  return { scheme, theme };
}

export function Breadcrumbs({ path, title }: { path: string; title: string }) {
  const item = setupItemOf(path);
  const detail = setupBreadcrumb(path);
  const parent = path.startsWith("/setup") ? "/setup" : "/fleet";
  const crumb = "inline-flex min-h-7 items-center text-muted hover:text-text";
  return (
    <nav
      aria-label="Breadcrumb"
      className="flex min-w-0 flex-1 flex-wrap items-center gap-x-1.5 text-[13px]"
    >
      {path !== parent && (
        <>
          <WorkspaceLink href={parent} className={crumb}>
            {parent === "/setup" ? "Setup" : "Fleet"}
          </WorkspaceLink>
          <ChevronRight size={13} className="text-muted" />
        </>
      )}
      {detail && (
        <>
          <WorkspaceLink href={detail.item.href} className={crumb}>
            {detail.item.label}
          </WorkspaceLink>
          <ChevronRight size={13} className="text-muted" />
        </>
      )}
      <span aria-current="page" className="min-w-0 wrap-anywhere">
        {detail?.name ?? item?.label ?? title}
      </span>
    </nav>
  );
}
