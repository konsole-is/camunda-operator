import { useRef, useState } from "react";
import { ChevronRight, Copy } from "lucide-react";
import { keycloakIssuer } from "@/lib/planes/identity";
import {
  KEYCLOAK_DELETED,
  OIDC_CALLBACKS,
  OPTIMIZE_RESTARTS,
} from "@/lib/planes/impacts";
import { versionChangeWarnings, versionsOf } from "@/lib/planes/versions";
import { parseVersion, versionBelow } from "@/lib/policy";
import { cn } from "@/lib/utils";
import { TypedField } from "../fleet/typed-confirm";
import { notAttached } from "../planes/fixtures";
import { ReleasePicker } from "../planes/release-picker";
import { Facts } from "./dashboard-parts";
import { busyFleet, isReady } from "./fixtures";
import { planes } from "./planes-preview";
import {
  actions,
  Check,
  columns,
  Discard,
  Field,
  fields,
  Heading,
  Notice,
  Panel,
  story,
  tab,
  tabs,
} from "./operations-parts";
import styles from "./dashboard.module.css";

export const planeStarts = [
  "Plane overview",
  "Clusters served",
  "Callbacks",
  "Contract",
  "Plane endpoints",
  "Edit plane",
  "Release change",
  "Suspended plane",
  "Unmanaged plane",
] as const;
const plane = planes[0];
const attached = [
  ...busyFleet.filter(
    (c) =>
      c.environment === "Production" &&
      !notAttached.some((row) => row.name === c.name),
  ),
  { ...busyFleet[0], name: "dispatch", namespace: "team-logistics" },
];
const ready = attached.filter(isReady).length;
const pages = [
  "Overview",
  "Clusters served",
  "Optimize",
  "Contract",
  "Endpoints",
  "Claim",
] as const;
type Page = (typeof pages)[number];

export function Management({ start }: { start: (typeof planeStarts)[number] }) {
  const unmanaged = start === "Unmanaged plane";
  const suspended = start === "Suspended plane";
  const oidc = start === "Callbacks";
  const edit = start === "Edit plane" || start === "Release change";
  const [page, setPage] = useState<Page>(
    edit
      ? "Claim"
      : start === "Clusters served" || start === "Contract"
        ? start
        : oidc
          ? "Optimize"
          : start === "Plane endpoints"
            ? "Endpoints"
            : "Overview",
  );
  const [confirm, setConfirm] = useState(false);
  const suspendButton = useRef<HTMLButtonElement>(null);
  const servedTab = useRef<HTMLButtonElement>(null);
  const [pending, setPending] = useState<"git" | "direct">();
  const [discard, setDiscard] = useState(false);
  const [editing, setEditing] = useState(edit);
  const [review, setReview] = useState(false);
  const [draft, setDraft] = useState({
    ...defaults,
    identity: oidc ? oidcLabel : defaults.identity,
    release: start === "Release change" ? "next" : defaults.release,
  });
  const change = (patch: Partial<typeof draft>) =>
    setDraft({ ...draft, ...patch });
  const send = (git = false) => {
    setPending(git ? "git" : "direct");
    setConfirm(false);
    setReview(false);
    setEditing(false);
  };
  const locked = pending || editing;
  const savedIdentity = oidc ? oidcLabel : defaults.identity;
  const changed =
    draft.identity !== savedIdentity ||
    draft.selector !== defaults.selector ||
    draft.release !== defaults.release;
  const reset = () => {
    setDraft({ ...defaults, identity: savedIdentity });
    setEditing(false);
    setDiscard(false);
  };
  if (discard)
    return <Discard cancel={() => setDiscard(false)} confirm={reset} />;
  if (review)
    return (
      <PlaneReview
        draft={draft}
        oidc={oidc}
        cancel={() => setReview(false)}
        send={send}
      />
    );
  return (
    <>
      <Heading
        key={pending ?? (editing ? "editing" : "overview")}
        tools={
          !unmanaged && (
            <div className={actions}>
              <button
                ref={suspendButton}
                className={styles.control}
                disabled={!!locked}
                onClick={() => (suspended ? send() : setConfirm(!confirm))}
              >
                {suspended ? "Resume" : "Suspend"}
              </button>
              {locked ? (
                <button className={styles.control} disabled>
                  Delete
                </button>
              ) : (
                <a
                  className={styles.control}
                  target="_top"
                  href={story("operations--delete-plane")}
                >
                  Delete
                </a>
              )}
            </div>
          )
        }
      >
        {plane.name}
      </Heading>
      <div className={actions}>
        <span className={suspended ? "text-warn" : "text-ok"}>
          {suspended ? "Ready · Suspended" : "Ready"}
        </span>
        <span className="text-muted">
          platform · Production · {oidc ? "OIDC" : "Keycloak"} · sso · standard
          / 8.9.23
        </span>
      </div>
      {unmanaged && (
        <Notice>
          Not managed by the fleet manager. This plane has no claim. Change it
          in the system that owns it.
        </Notice>
      )}
      {pending && (
        <p role="status">
          {pending === "git"
            ? "Pushed to Git. Waiting for GitOps to apply the claim."
            : "Change submitted in this preview. Waiting for the plane to report its new state."}
        </p>
      )}
      {confirm && (
        <Panel title="Suspend management plane">
          <p>
            Data stays. The served clusters keep running. Sign-in to Console,
            Web Modeler and Optimize stops.
            {!oidc && " Clients that use this Keycloak cannot get tokens."}
          </p>
          <div className={actions}>
            <button
              className={styles.control}
              onClick={() => {
                setConfirm(false);
                suspendButton.current?.focus();
              }}
            >
              Cancel
            </button>
            <button className={styles.primary} onClick={() => send()}>
              Suspend the management plane
            </button>
          </div>
        </Panel>
      )}
      <div className={tabs} role="group" aria-label="Management plane">
        {pages.map((title) => (
          <button
            key={title}
            ref={title === "Clusters served" ? servedTab : undefined}
            className={tab}
            aria-pressed={page === title}
            onClick={() => {
              setPage(title);
              setConfirm(false);
            }}
          >
            {title}
          </button>
        ))}
      </div>
      {page === "Overview" && (
        <Overview
          oidc={oidc}
          suspended={suspended}
          unmanaged={unmanaged}
          all={() => {
            setPage("Clusters served");
            servedTab.current?.focus();
          }}
        />
      )}
      {page === "Clusters served" && <Served />}
      {page === "Optimize" && (
        <Panel title="Optimize callbacks">
          <Notice>
            {oidc
              ? "Add the callbacks to your identity provider. The plane does not register them in OIDC mode."
              : "Keycloak manages the callbacks for this plane."}
          </Notice>
          <Address
            label="team-orders / orders · Callback"
            url="https://orders.example.com/optimize/api/authentication/callback"
          />
        </Panel>
      )}
      {page === "Contract" && <Contract oidc={oidc} />}
      {page === "Endpoints" && <Endpoints oidc={oidc} suspended={suspended} />}
      {page === "Claim" &&
        !unmanaged &&
        (editing ? (
          <PlaneEdit draft={draft} change={change} />
        ) : (
          <Panel
            title="Claim"
            tools={
              <button
                className={styles.control}
                disabled={!!pending}
                onClick={() => {
                  setEditing(true);
                  setConfirm(false);
                }}
              >
                Edit
              </button>
            }
          >
            <Facts
              facts={[
                ["Hosting environment", "Production"],
                ["Management release", "standard"],
                ["Sign-in", oidc ? oidcLabel : defaults.identity],
                ["Cluster labels", "All clusters"],
                ["Database", "PostgreSQL 17"],
                ["Access", "Gateway"],
              ]}
            />
          </Panel>
        ))}
      {editing && (
        <div
          className={cn(
            styles.panel,
            actions,
            "z-10 justify-between p-4 @min-[700px]/content:sticky @min-[700px]/content:bottom-2",
          )}
        >
          <span>
            Plane claim · {draft.release} · {draft.identity}
          </span>
          <button
            className={styles.primary}
            disabled={!changed}
            onClick={() => setReview(true)}
          >
            Review changes
          </button>
          <button
            className={styles.control}
            onClick={() => (changed ? setDiscard(true) : reset())}
          >
            Reset edits
          </button>
        </div>
      )}
    </>
  );
}

function Overview({
  oidc,
  suspended,
  unmanaged,
  all,
}: {
  oidc: boolean;
  suspended: boolean;
  unmanaged: boolean;
  all: () => void;
}) {
  const [offset, setOffset] = useState(0);
  return (
    <>
      <div className="grid gap-5 @min-[820px]/content:grid-cols-2">
        <section className={styles.panel}>
          <div className="flex h-15 items-center px-5">
            <h2>Component health</h2>
          </div>
          {plane.cards.map(({ id, Icon, label, instances, condition }) => {
            const off = oidc && id === "keycloak";
            return (
              <details key={id} className="border-t border-divider">
                <summary className="flex min-h-16 items-center gap-3 px-5">
                  <Icon size={17} className="shrink-0 text-info" />
                  {label}
                  <span className="ml-auto shrink-0 text-[13px] text-muted">
                    {off
                      ? "Disabled"
                      : suspended
                        ? "0 running"
                        : instances.length + " ready"}
                  </span>
                  <ChevronRight size={14} />
                </summary>
                <div className="space-y-2 bg-bg/50 px-5 py-3 text-[13px]">
                  {off ? (
                    "OIDC from the platform config"
                  ) : suspended ? (
                    "Suspended"
                  ) : (
                    <>
                      <p>
                        {condition?.type} · {condition?.reason}
                      </p>
                      {instances.map((pod) => (
                        <p key={pod.name}>
                          <code>{pod.name}</code> · {pod.restarts} restarts
                        </p>
                      ))}
                    </>
                  )}
                </div>
              </details>
            );
          })}
        </section>
        <section className={styles.panel}>
          <div className="flex h-15 items-center justify-between gap-2 px-5">
            <h2>Served clusters</h2>
            <span className="text-[13px] text-muted">
              {ready} / {attached.length} ready
            </span>
          </div>
          {attached.slice(offset, offset + 4).map((c) => (
            <div
              key={c.name}
              className="flex min-h-[65px] items-center justify-between gap-2 border-t border-divider px-5"
            >
              <div>
                {c.name}
                <code className="block text-xs text-muted">{c.namespace}</code>
              </div>
              <span className={isReady(c) ? "text-ok" : "text-bad"}>
                {isReady(c) ? "Ready" : "Not ready"}
              </span>
            </div>
          ))}
          <div className="flex min-h-[65px] flex-wrap items-center justify-between gap-1 border-t border-divider px-5">
            <button className="min-h-9 text-accent" onClick={all}>
              View all
            </button>
            <span className="text-xs text-muted">
              {offset + 1}–{Math.min(offset + 4, attached.length)} of{" "}
              {attached.length}
            </span>
            <button
              className={styles.control}
              onClick={() => setOffset(offset ? 0 : 4)}
            >
              {offset ? "Previous" : "Next"}
            </button>
          </div>
        </section>
      </div>
      <Panel title="Conditions">
        <Facts
          facts={[
            [
              "Management plane",
              suspended ? "Ready · Suspended" : "Ready · Healthy",
            ],
            ["Keycloak", oidc ? "Disabled" : suspended ? "Suspended" : "Ready"],
            [
              "Claim",
              unmanaged
                ? "Not managed"
                : suspended
                  ? "Suspended"
                  : "Ready · Requests ready",
            ],
          ]}
        />
      </Panel>
    </>
  );
}

function Served() {
  const [why, setWhy] = useState("");
  const [filter, setFilter] = useState(false);
  return (
    <Panel
      title="Clusters served"
      tools={
        <Check checked={filter} onChange={setFilter}>
          Not attached only
        </Check>
      }
    >
      <p className="text-muted">
        {filter ? notAttached.length : attached.length + notAttached.length}{" "}
        shown · {attached.length} attached · {notAttached.length} not attached
      </p>
      {notAttached.map((c) => (
        <div key={c.name} className="space-y-3 border-t border-divider pt-4">
          <div className={cn(actions, "justify-between")}>
            <div>
              {c.name} <code className="text-xs text-muted">{c.namespace}</code>
            </div>
            <button
              className={styles.control}
              aria-expanded={why === c.name}
              onClick={() => setWhy(why === c.name ? "" : c.name)}
            >
              Why is {c.name} not attached?
              <ChevronRight size={14} />
            </button>
          </div>
          {why === c.name && (
            <Notice>
              <strong>{c.reason}</strong>
              <p>{c.message}</p>
            </Notice>
          )}
        </div>
      ))}
      {!filter &&
        attached.map((c) => (
          <div
            key={c.name}
            className={cn(
              actions,
              "justify-between border-t border-divider pt-4",
            )}
          >
            <span>
              {c.name} <code className="text-xs text-muted">{c.namespace}</code>
            </span>
            <span>
              Production · Attached · {isReady(c) ? "Ready" : "Not ready"}
            </span>
          </div>
        ))}
    </Panel>
  );
}

function Address({ label, url }: { label: string; url: string }) {
  const [feedback, setFeedback] = useState("");
  return (
    <div className="flex flex-wrap items-center gap-3">
      <div className="min-w-0 flex-1">
        <p className="text-[13px] text-muted">{label}</p>
        <code className="select-all">{url}</code>
      </div>
      <button
        className={styles.icon}
        aria-label={"Copy " + label}
        onClick={async () => {
          try {
            await navigator.clipboard.writeText(url);
            setFeedback("Copied");
          } catch {
            setFeedback("Select the address and copy it manually.");
          }
        }}
      >
        <Copy size={16} />
      </button>
      {feedback && <span role="status">{feedback}</span>}
    </div>
  );
}

function Contract({ oidc }: { oidc: boolean }) {
  const provider = oidc
    ? ({ kind: "known", url: "https://sso.example.com" } as const)
    : keycloakIssuer("https://plane.example.com/auth", undefined);
  if (provider.kind !== "known") return <Notice>Issuer unavailable</Notice>;
  const issuer = provider.url;
  const api = issuer + "/protocol/openid-connect";
  return (
    <div className={columns}>
      <Panel title="ManagementAuthConfig · plane-production">
        <Facts
          facts={[
            ["Base URL", "https://plane.example.com/identity"],
            ["Issuer URL", issuer],
            ["Issuer inside the cluster", "Use issuer URL"],
            ["Authorization URL", api + "/auth"],
            ["Token URL", api + "/token"],
            ["JWKS URL", api + "/certs"],
          ]}
        />
      </Panel>
      <Panel title="Optimize client">
        <Facts
          facts={[
            ["Client ID", "optimize"],
            ["Audience", "optimize-api"],
            [
              "Secret",
              oidc
                ? "platform / optimize-credentials"
                : "platform / plane-production-optimize-client",
            ],
            ["Key", "client-secret"],
            ["Reader", "team-orders / orders"],
          ]}
        />
      </Panel>
    </div>
  );
}

function Endpoints({ oidc, suspended }: { oidc: boolean; suspended: boolean }) {
  return (
    <Panel title="Public endpoints">
      {suspended ? (
        <Notice>The plane is suspended. Its endpoints are unavailable.</Notice>
      ) : (
        <>
          {!oidc && (
            <Address label="Keycloak" url="https://plane.example.com/auth" />
          )}
          <Address
            label="Management Identity"
            url="https://plane.example.com/identity"
          />
          <Address label="Console" url="https://plane.example.com/console" />
          <Address
            label="Web Modeler"
            url="https://plane.example.com/modeler"
          />
          <Address
            label="Web Modeler websockets"
            url="wss://plane.example.com/modeler-ws"
          />
        </>
      )}
    </Panel>
  );
}

export const oidcLabel = "OIDC from the platform config";
const defaults = {
  identity: "Keycloak, run by this plane",
  release: "standard",
  selector: "All clusters",
};
const releases = ["8.9.23", "8.9.24", "8.9.20"].map((version, i) => ({
  metadata: { name: ["standard", "next", "previous"][i] },
  spec: {
    identity: { version },
    console: { version },
    webModeler: { version },
    keycloak: { version: "26.6.4" },
    databaseServer: { version: "17" },
  },
}));
type Draft = typeof defaults;
const apps = { console: true, webModeler: true, hub: false, keycloak: true };

function PlaneEdit({
  draft,
  change,
}: {
  draft: Draft;
  change: (patch: Partial<Draft>) => void;
}) {
  return (
    <div className={columns}>
      <Panel title="Claim settings">
        <div className={fields}>
          <Field
            label="Where users sign in"
            value={draft.identity}
            options={[defaults.identity, oidcLabel]}
            onChange={(identity) => change({ identity })}
          />
          <Field
            label="Cluster labels"
            value={draft.selector}
            options={[defaults.selector, "team=orders"]}
            onChange={(selector) => change({ selector })}
          />
        </div>
        <Facts
          facts={[
            ["Platform config", "sso · OIDC"],
            [
              "First administrator",
              draft.identity === oidcLabel
                ? "sub / admin-01"
                : "admin · admin@example.com",
            ],
            ["Environments served", "Production"],
            ["Database and access", "PostgreSQL 17 · Gateway · Create only"],
          ]}
        />
      </Panel>
      <Panel title="Versions">
        <ReleasePicker
          value={draft.release}
          allowed={releases.map((r) => r.metadata.name)}
          releases={releases}
          running={{ ...apps, keycloak: draft.identity !== oidcLabel }}
          onChange={(release) => change({ release })}
        />
        <p className="text-muted">Hosting environment · Production</p>
      </Panel>
    </div>
  );
}

function PlaneReview({
  draft,
  oidc,
  cancel,
  send,
}: {
  draft: Draft;
  oidc: boolean;
  cancel: () => void;
  send: (git: boolean) => void;
}) {
  const [take, setTake] = useState(false);
  const [typed, setTyped] = useState("");
  const [git, setGit] = useState(false);
  const before = oidc ? oidcLabel : defaults.identity;
  const signIn = draft.identity !== before;
  const running = { ...apps, keycloak: draft.identity !== oidcLabel };
  const current = versionsOf(releases[0], running);
  const target = versionsOf(
    releases.find((r) => r.metadata.name === draft.release),
    running,
  );
  const from = parseVersion(current.identity);
  const to = parseVersion(target.identity);
  const downgrade = !!from && !!to && versionBelow(to, from);
  const warnings = versionChangeWarnings(current, target, running);
  return (
    <>
      <Heading back="Back to editing" onBack={cancel}>
        Review changes
      </Heading>
      <div className={columns}>
        <Panel title="plane-production · Impact">
          {draft.release !== defaults.release && (
            <p>
              Management release · standard → {draft.release}. Management
              Identity, Console and Web Modeler restart. PostgreSQL stays on 17.
            </p>
          )}
          {warnings.length > 0 && (
            <Notice error={downgrade}>
              {warnings.join(" ")}{" "}
              {downgrade &&
                "Only an admin can confirm a downgrade on the management release rollout page."}
            </Notice>
          )}
          {draft.selector !== defaults.selector && (
            <p>
              Cluster labels · {draft.selector}. Console detaches{" "}
              {attached
                .filter((c) => c.name !== "orders")
                .map((c) => c.name)
                .join(", ")}
              . Each restarts once.
            </p>
          )}
          {signIn && (
            <>
              <p>
                Sign-in moves from {before} to {draft.identity}. Management
                Identity and the web apps restart. The previous administrator
                stays.
              </p>
              {draft.identity === oidcLabel && (
                <Notice error>
                  {KEYCLOAK_DELETED} {OIDC_CALLBACKS}
                </Notice>
              )}
              <p>{OPTIMIZE_RESTARTS}</p>
              {!git && (
                <>
                  <p>
                    kubectl owns the identity provider and administrator fields.
                  </p>
                  <Check checked={take} onChange={setTake}>
                    Take over these fields
                  </Check>
                </>
              )}
            </>
          )}
        </Panel>
        <Panel title="Apply the claim">
          <Check
            checked={git}
            onChange={(value) => {
              setGit(value);
              setTake(false);
            }}
          >
            Use Git
          </Check>
          {signIn && (
            <TypedField name={plane.name} value={typed} onChange={setTyped} />
          )}
          <button
            className={styles.primary}
            disabled={
              downgrade || (signIn && ((!git && !take) || typed !== plane.name))
            }
            onClick={() => send(git)}
          >
            {git ? "Push to Git" : "Save"}
          </button>
        </Panel>
      </div>
    </>
  );
}
