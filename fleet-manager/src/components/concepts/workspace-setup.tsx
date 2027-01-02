import { useState, type ReactNode } from "react";
import {
  ArrowUpRight,
  Boxes,
  Cable,
  Database,
  Globe,
  Layers,
  Package,
  Plug,
  Plus,
  Search,
  Settings2,
  SlidersHorizontal,
  type LucideIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { SETUP_ITEMS, setupItemOf, type SetupItem } from "../fleet/nav";
import { Facts } from "./dashboard-parts";
import {
  ResourceDetail,
  ResourceEditor,
  ResourceHeader,
  ResourceList,
  ResourcePanel,
  type ResourceRow,
} from "./workspace-resources";
import { WorkspaceLink } from "./workspace-navigation";
import { sampleFleet } from "./workspace-fleet";
import type { Scenario } from "./workspace";
import styles from "./dashboard.module.css";

const groups = [
  {
    title: "Define cluster defaults",
    sections: ["environments", "presets", "releases", "management-releases"],
  },
  {
    title: "Connect services",
    sections: ["platform", "connections", "database-classes", "search-classes"],
  },
  { title: "Manage Fleet Manager", sections: ["plugins", "settings"] },
];
const catalog: Record<string, [LucideIcon, string, string?]> = {
  environments: [Globe, "Group namespaces and set policy."],
  presets: [
    SlidersHorizontal,
    "Define reusable cluster settings.",
    "cluster/standard",
  ],
  releases: [Package, "Choose versions for clusters.", "camunda-8-9-23"],
  "management-releases": [
    Boxes,
    "Choose versions for management planes.",
    "management-8-9-23",
  ],
  platform: [Layers, "Configure shared platform services.", "platform-eu"],
  connections: [
    Cable,
    "Inspect service contracts and their users.",
    "object-storage/team-a/backups",
  ],
  "database-classes": [
    Database,
    "Review database capacity and defaults.",
    "postgres-medium",
  ],
  "search-classes": [
    Search,
    "Review search capacity and defaults.",
    "search-small",
  ],
  plugins: [
    Plug,
    "Inspect registered providers and their health.",
    "existing-search",
  ],
  settings: [Settings2, "Manage access, Git mode and metrics."],
};

function SetupHome() {
  return (
    <>
      <ResourceHeader
        title="Setup"
        description="Configure the platform and manage Fleet Manager."
      />
      {groups.map((group) => (
        <section key={group.title} className="grid gap-3">
          <h2>{group.title}</h2>
          <div className="grid gap-4 @min-[520px]/content:grid-cols-2 @min-[960px]/content:grid-cols-4">
            {group.sections.map((slug) => {
              const item = SETUP_ITEMS.find(
                (section) => section.slug === slug,
              )!;
              const [Icon, hint] = catalog[slug];
              return (
                <div
                  key={slug}
                  className={cn(
                    styles.panel,
                    "group relative grid content-start gap-2 p-5 hover:border-control-edge",
                  )}
                >
                  <span className="mb-1 flex items-center justify-between">
                    <Icon
                      size={20}
                      className="text-muted group-hover:text-accent"
                    />
                    <ArrowUpRight size={16} className="text-muted" />
                  </span>
                  <WorkspaceLink
                    href={item.href}
                    className="font-heading font-semibold after:absolute after:inset-0"
                  >
                    {item.label}
                  </WorkspaceLink>
                  <span className="text-[13px] text-muted">{hint}</span>
                </div>
              );
            })}
          </div>
        </section>
      ))}
    </>
  );
}

function environmentRows(scenario: Scenario): ResourceRow[] {
  if (scenario === "No environments" || scenario === "Empty") return [];
  const fleet = sampleFleet(scenario);
  function usage(name: string) {
    if (scenario === "Stale" || scenario === "Loading")
      return { scope: "Unavailable", usage: "Unavailable" };
    const rows = fleet.filter((row) => row.environment === name);
    const count = new Set(rows.map((row) => row.namespace)).size;
    return {
      scope: count === 1 ? "1 namespace" : count + " namespaces",
      usage: rows.length === 1 ? "1 cluster" : rows.length + " clusters",
    };
  }
  return [
    {
      name: "production",
      href: "/setup/environments/production",
      state: "Ready",
      tone: "ok",
      ...usage("Production"),
    },
    {
      name: "staging",
      href: "/setup/environments/staging",
      state: "Warning",
      tone: "warn",
      ...usage("Staging"),
    },
    {
      name: "development",
      href: "/setup/environments/development",
      state: "Ready",
      tone: "ok",
      ...usage("Development"),
    },
    {
      name: "new",
      href: "/setup/environments/new",
      scope: "No namespaces",
      state: "Unknown",
      tone: "muted",
      usage: "None",
    },
  ];
}

const back = { href: "/setup/environments", label: "Back to environments" };

function Environment({
  row,
  rows,
  gitBranch,
  readOnly,
}: {
  row?: ResourceRow;
  rows: ResourceRow[];
  readOnly: string;
  gitBranch?: string;
}) {
  const [saved, save] = useState({ name: row?.name ?? "", color: "#285cbd" });
  const [draft, setDraft] = useState(saved);
  const [editing, edit] = useState(!row);
  const [ownsColor, setOwnsColor] = useState(false);
  const [takeover, allow] = useState(false);
  const [result, report] = useState("");
  const git = !!gitBranch;
  const protectedField =
    !!row && !git && !ownsColor && draft.color !== saved.color;
  const dirty = draft.color !== saved.color || draft.name !== saved.name;
  const invalid = !/^#[a-f0-9]{6}$/i.test(draft.color)
    ? "Enter a six-digit hex color."
    : !/^[a-z0-9]([-a-z0-9]*[a-z0-9])?$/.test(draft.name)
      ? "Enter a lowercase name with letters, digits or hyphens."
      : !row && rows.some((item) => item.name === draft.name)
        ? "That name already exists."
        : "";
  function reset() {
    setDraft(saved);
    allow(false);
    report("");
  }
  const usage = (
    <ResourcePanel title="Usage and impact">
      <Facts
        facts={[
          ["Scope", row?.scope ?? "No namespaces"],
          ["Used by", row?.usage ?? "None"],
        ]}
      />
      {row && row.name !== "new" && (
        <WorkspaceLink
          href={
            "/fleet?environment=" +
            row.name[0].toUpperCase() +
            row.name.slice(1)
          }
          className="inline-flex min-h-8 items-center gap-2 text-info"
        >
          View clusters <ArrowUpRight size={15} />
        </WorkspaceLink>
      )}
      <p className="text-muted">
        The color identifies the environment in Fleet Manager. A color change
        leaves running workloads in place.
      </p>
    </ResourcePanel>
  );
  if (!editing && row)
    return (
      <ResourceDetail
        title={row.name}
        description={"Environment · " + row.state}
        back={back}
        aside={usage}
        action={
          readOnly ? (
            <p className="text-muted">{readOnly}</p>
          ) : (
            <button className={styles.primary} onClick={() => edit(true)}>
              Edit environment
            </button>
          )
        }
      >
        <ResourcePanel title="Identity">
          <Facts
            facts={[
              ["Name", row.name],
              [
                "Color",
                <span key="color" className="flex items-center gap-2">
                  <span
                    className="size-3 rounded-sm"
                    style={{ background: saved.color }}
                  />
                  {saved.color}
                </span>,
              ],
            ]}
          />
          {result && <p role="status">{result}</p>}
        </ResourcePanel>
      </ResourceDetail>
    );
  return (
    <ResourceEditor
      title={row ? "Edit environment" : "New environment"}
      description={
        git
          ? "Preview a commit to " + gitBranch + ". GitOps applies it later."
          : "Preview a direct change to Kubernetes."
      }
      back={back}
      aside={usage}
      dirty={dirty}
      blocked={
        invalid ||
        (protectedField && !takeover
          ? "Take over the color field to save."
          : undefined)
      }
      onReset={reset}
      feedback={result && !dirty ? <p role="status">{result}</p> : undefined}
      onSave={() => {
        if (takeover) setOwnsColor(true);
        save(draft);
        report(
          git
            ? "Preview pushed. Waiting for GitOps."
            : "Saved in this preview.",
        );
        allow(false);
        if (row) edit(false);
      }}
    >
      <ResourcePanel title="Identity">
        <label className="grid gap-2">
          Name
          <input
            className={styles.control}
            readOnly={!!row || !!saved.name}
            value={draft.name}
            onChange={(event) =>
              setDraft({ ...draft, name: event.target.value })
            }
          />
        </label>
        {(row || saved.name) && (
          <span className="text-xs text-muted">
            The name is fixed after creation.
          </span>
        )}
        <label className="grid gap-2">
          Color
          <input
            className={styles.control}
            value={draft.color}
            onChange={(event) => {
              setDraft({ ...draft, color: event.target.value });
              allow(false);
            }}
          />
        </label>
        {dirty && (
          <p className="text-muted">
            Color · {saved.color} → {draft.color}
          </p>
        )}
        {protectedField && (
          <div className="grid gap-2 rounded-lg bg-panel-2 p-4">
            <p>
              kubectl owns spec.color. Saving transfers ownership to Fleet
              Manager.
            </p>
            <label className="flex min-h-9 items-center gap-2">
              <input
                type="checkbox"
                checked={takeover}
                onChange={(event) => allow(event.target.checked)}
              />{" "}
              Take over these fields
            </label>
          </div>
        )}
      </ResourcePanel>
    </ResourceEditor>
  );
}

function Resources({
  item,
  path,
  gitBranch,
  scenario,
  retry,
}: {
  item: SetupItem;
  path: string;
  gitBranch?: string;
  scenario: Scenario;
  retry: () => void;
}) {
  const [, description, ref] = catalog[item.slug];
  const readOnly =
    scenario === "Expired"
      ? "Read only · Sign in again to make changes."
      : scenario === "Read only"
        ? "Read only · No write permission"
        : "";
  const rows: ResourceRow[] =
    scenario === "Empty"
      ? []
      : ref
        ? [
            {
              name: ref.split("/").at(-1)!,
              scope: item.slug === "connections" ? "team-a" : "Cluster-wide",
              state: "Unknown",
              tone: "muted",
              usage: "Unavailable",
              href: item.href + "/" + ref,
            },
          ]
        : environmentRows(scenario);
  const row = rows.find((entry) => entry.href === path);
  if (scenario === "Unreadable")
    return (
      <ResourceList
        title={item.label}
        description={description}
        rows={[]}
        error="Cannot read resources. The API server denied access."
        retry={retry}
      />
    );
  if (item.slug === "environments" && (row || item.create?.href === path)) {
    if (!row && readOnly)
      return (
        <ResourceDetail
          title="New environment"
          description={readOnly}
          back={back}
        >
          <p>Return to the list to view environments.</p>
        </ResourceDetail>
      );
    return (
      <Environment
        key={path}
        row={row}
        rows={rows}
        gitBranch={gitBranch}
        readOnly={readOnly}
      />
    );
  }
  if (row)
    return (
      <ResourceDetail title={row.name} description={item.label} back={item}>
        <ResourcePanel title="Resource">
          <Facts
            facts={[
              ["Scope", row.scope],
              ["State", row.state],
              ["Used by", row.usage],
            ]}
          />
        </ResourcePanel>
      </ResourceDetail>
    );
  return (
    <ResourceList
      title={item.label}
      description={description}
      rows={rows}
      action={
        item.slug === "environments" &&
        item.create &&
        !readOnly && (
          <WorkspaceLink className={styles.primary} href={item.create.href}>
            <Plus size={16} />
            {item.create.label}
          </WorkspaceLink>
        )
      }
    />
  );
}

export function Setup({
  path,
  gitBranch,
  scenario,
  settings,
  retry,
}: {
  path: string;
  gitBranch?: string;
  scenario: Scenario;
  settings: ReactNode;
  retry: () => void;
}) {
  const item = setupItemOf(path);
  if (!item) return <SetupHome />;
  if (item.slug === "settings") return settings;
  return (
    <Resources
      key={path}
      item={item}
      gitBranch={gitBranch}
      path={path}
      scenario={scenario}
      retry={retry}
    />
  );
}
