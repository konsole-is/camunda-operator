import {
  ArrowLeft,
  ArrowUpRight,
  Boxes,
  Search,
  Workflow,
  X,
} from "lucide-react";
import { useState } from "react";
import {
  blockingMergedErrors,
  settingsOf,
  type Setting,
} from "../cluster/editable-settings";
import { secrets } from "../cluster/fixtures";
import { SettingRow } from "../cluster/settings-editor";
import { componentSettings, settingsGroupsOf } from "../cluster/settings";
import { clusterFields, type SchemaGroup, type Step } from "@/lib/fields";
import type { Resource } from "@/lib/k8s/kinds";
import { equalJSON } from "@/lib/policy";

import { cn } from "@/lib/utils";
import type { Cluster } from "./fixtures";
import {
  claimOf,
  components,
  configOf,
  labels,
  maxPreviewReplicas,
  mergedOf,
  presetOf,
  scheduleError,
  liveOf,
  fieldTitle,
  workloads,
  type Changes,
  type Config,
  type Write,
} from "./settings-data";
import styles from "./dashboard.module.css";

export type Invalid = (steps: Step[], message?: string) => void;

function optimizeOf(
  cluster: Cluster,
  draft: Config,
): Resource<"CamundaOptimize"> | undefined {
  const optimize =
    configOf(cluster).attachments?.optimize ?? draft.attachments?.optimize;
  if (!optimize) return;
  const { managementAuthConfigRef, ...settings } = optimize;
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaOptimize",
    metadata: { name: cluster.name, namespace: cluster.namespace },
    spec: {
      ...settings,
      clusterRef: { name: cluster.name },
      managementAuthRef: managementAuthConfigRef,
      version: cluster.version,
    },
  };
}

function contextOf(cluster: Cluster, draft: Config) {
  const claim = claimOf(cluster, draft);
  const merged = mergedOf(draft);
  const fields = clusterFields({
    cluster: liveOf(cluster),
    optimize: optimizeOf(cluster, draft),
    claim,
    merged,
    sections: [],
    registrations: [],
  });
  return { fields, merged };
}

export function reviewErrors(cluster: Cluster, draft: Config) {
  const { fields, merged } = contextOf(cluster, draft);
  const errors = blockingMergedErrors(fields, merged.spec, draft.cluster ?? {});
  const optimize = draft.attachments?.optimize;
  if (optimize && !optimize.managementAuthConfigRef?.trim())
    errors.push(
      "Choose an authentication configuration for Optimize on the Claim tab.",
    );
  const schedule = draft.attachments?.backupSchedule;
  const scheduleProblem = schedule && scheduleError(schedule.schedule);
  if (scheduleProblem) errors.push(scheduleProblem);
  for (const component of components) {
    const replicas = merged.spec[component]?.replicas;
    if (replicas != null && (replicas < 1 || replicas > maxPreviewReplicas))
      errors.push(
        `Choose 1 to ${maxPreviewReplicas} replicas for ${labels[component]} in this preview.`,
      );
  }
  if (
    (merged.spec.zeebe?.replicas ?? 0) <
    (merged.spec.zeebe?.replicationFactor ?? 0)
  )
    errors.push("The broker count must cover the replication factor.");
  return errors;
}

const sections = [
  {
    name: "General",
    hint: "Set cluster-wide defaults and references.",
    match:
      /^(documentStorageRef|externalUrl|pause|managementAuthConfigRef|indexReplicas)/,
  },
  {
    name: "Access",
    hint: "Manage authentication and the service account.",
    match: /^(auth|serviceAccount)\./,
  },
  {
    name: "Secrets",
    hint: "Choose how workloads read and cache secrets.",
    match: /^secrets\./,
  },
  {
    name: "Backups",
    hint: "Configure backup jobs and primary storage.",
    match:
      /^backup\.(primaryStorage|dump\.(activeDeadlineSeconds|postgresImage|resources|scratchVolume))/,
  },
  {
    name: "Monitoring",
    hint: "Configure metrics collection.",
    match: /^monitoring\./,
  },
  {
    name: "Workload",
    hint: "Size the workload and set the resources each pod can use.",
    match:
      /^(importer\.|webapp\.)?(replicas|resources|enabled|partitions|replicationFactor)/,
  },
  {
    name: "Storage",
    hint: "Configure broker volumes and retention.",
    match: /^(storage|persistentVolumeClaimRetentionPolicy)/,
  },
  {
    name: "Environment",
    hint: "Set individual variables or load them from a Secret or ConfigMap.",
    match: /extraEnv/i,
  },
  {
    name: "Pod metadata",
    hint: "Add labels and annotations to the pods.",
    match: /podLabels|podAnnotations/,
  },
  {
    name: "Scheduling",
    hint: "Choose which nodes can run these pods.",
    match: /scheduling/,
  },
  {
    name: "Availability",
    hint: "Control voluntary disruptions during maintenance.",
    match: /podDisruptionBudget/,
  },
  {
    name: "Configuration",
    hint: "Edit the remaining settings for this component.",
    match: /.*/,
  },
];
function category(setting: Setting) {
  return sections.find((section) => section.match.test(setting.label))!;
}

export function ComponentSettings({
  cluster,
  draft,
  current,
  component,
  changes,
  write,
  invalid,
  back,
  claim,
  topology,
}: {
  cluster: Cluster;
  draft: Config;
  current: Config;
  component: SchemaGroup;
  changes: Changes;
  write: Write;
  invalid: Invalid;
  back: { label: string; go: () => void };
  claim: () => void;
  topology: () => void;
}) {
  const { fields, merged } = contextOf(cluster, draft);
  const group =
    component === "optimize"
      ? componentSettings(fields, "optimize", merged.spec)[0]
      : settingsGroupsOf(fields, merged.spec).find(
          (group) => group.component === component,
        )!;
  const settings = settingsOf(
    component === "optimize"
      ? {
          group,
          spec: draft.attachments?.optimize ?? {},
          live: current.attachments?.optimize ?? {},
        }
      : {
          group,
          spec: merged.spec,
          live: mergedOf(current).spec,
          claim: draft.cluster ?? {},
          liveClaim: current.cluster ?? {},
          pending: changes.map(({ steps }) => steps),
          below: presetOf(draft.presetRef),
        },
  ).filter((setting) => setting.label !== "mode");
  const host = workloads(draft).find((w) =>
    w.embedded.some((e) => e.process === component),
  );
  const newWorkload =
    workloads(draft).some((w) => w.process === component) &&
    !workloads(current).some((w) => w.process === component);
  const [generation, reset] = useState(0);
  const [query, search] = useState("");
  const [selected, select] = useState<string | undefined>(
    component === "operate" &&
      newWorkload &&
      draft.cluster?.operate?.extraEnv?.length
      ? "Environment"
      : undefined,
  );
  const categories = sections.filter((section) =>
    settings.some((s) => category(s) === section),
  );
  const active = categories.find((c) => c.name === selected) ?? categories[0];
  const base =
    component === "cluster"
      ? "cluster"
      : component === "optimize"
        ? "attachments.optimize"
        : "cluster." + component;
  const text = query.trim().toLowerCase();
  const filtered = settings.filter((s) =>
    text
      ? [fieldTitle(s.label), s.label, category(s).name]
          .join(" ")
          .toLowerCase()
          .includes(text)
      : category(s) === active,
  );
  const isChanged = (s: Setting) =>
    component === "optimize"
      ? "current" in s && !equalJSON(s.value, s.current)
      : changes.some(
          (c) =>
            c.key === base + "." + s.label ||
            c.key.startsWith(base + "." + s.label + "."),
        );
  const mode = host
    ? "Embedded in " + host.label
    : component === "cluster"
      ? "Cluster defaults"
      : component === "optimize"
        ? "Attachment"
        : component === "connectors"
          ? "Deployment"
          : component === "zeebe"
            ? "StatefulSet"
            : "Standalone";
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <button
          className="flex min-h-7 items-center gap-2 text-[13px] text-muted hover:text-text"
          onClick={back.go}
        >
          <ArrowLeft size={15} />
          Back to {back.label}
        </button>
        <button className={styles.control} onClick={claim}>
          View claim
          <ArrowUpRight size={14} />
        </button>
      </div>
      <section className={cn(styles.panel, styles.editor)}>
        <div className="flex flex-wrap items-center gap-3 p-5">
          <span className="hidden size-10 place-items-center rounded-lg bg-info/10 text-info @min-[540px]/content:grid">
            <Boxes size={20} />
          </span>
          <div className="grow">
            <div className="flex flex-wrap items-center gap-2">
              <h2>{labels[component]} settings</h2>
              <span className="rounded-md bg-panel-2 px-2 py-0.5 text-xs text-text-2">
                {mode}
              </span>
              {newWorkload && (
                <span className="rounded-md bg-accent/10 px-2 py-0.5 text-xs font-medium text-accent">
                  New workload
                </span>
              )}
            </div>
            <p className="mt-1 font-mono text-xs wrap-anywhere text-muted">
              spec.{base}
            </p>
          </div>
          {component !== "cluster" && component !== "optimize" && (
            <button className={styles.control} onClick={topology}>
              <Workflow size={15} />
              Change topology
            </button>
          )}
        </div>
        {host && (
          <p className="px-5 pb-4 text-[13px] text-muted">
            This component shares pods with {host.label}. Workload settings take
            effect when it runs standalone.
            {component !== "gateway" &&
              " Environment variables also apply while embedded."}
          </p>
        )}
        <div className="flex flex-wrap items-center gap-2 border-y border-divider bg-panel-2/30 px-4 py-3">
          {categories.map((cat) => (
            <button
              key={cat.name}
              aria-pressed={!text && cat === active}
              onClick={() => {
                select(cat.name);
                search("");
              }}
              className="flex min-h-8 items-center gap-1.5 rounded-lg px-2.5 text-[13px] font-medium text-text-2 hover:bg-panel-2 aria-pressed:bg-accent/10 aria-pressed:text-accent"
            >
              {cat.name}
              <span className="text-xs">
                {settings.filter((s) => category(s) === cat).length}
              </span>
              {settings.some((s) => category(s) === cat && isChanged(s)) && (
                <span
                  aria-label="Unsaved"
                  className="size-1.5 rounded-full bg-accent"
                />
              )}
            </button>
          ))}
          <div className="ml-auto flex min-h-9 w-full items-center gap-2 rounded-lg border border-control-edge bg-panel px-2.5 text-muted @min-[540px]/content:w-48">
            <Search size={15} />
            <input
              className="min-h-8 min-w-0 flex-1 text-[13px] text-text placeholder:text-muted"
              value={query}
              placeholder="Find a setting"
              aria-label="Find a setting"
              onChange={(e) => search(e.target.value)}
            />
            {query && (
              <button
                className={styles.icon}
                aria-label="Clear search"
                onClick={() => search("")}
              >
                <X size={14} />
              </button>
            )}
          </div>
        </div>
        <div className="flex flex-wrap items-center justify-between gap-1 px-5 pt-4 pb-2 text-[13px] text-muted">
          <p>{text ? filtered.length + " matching settings" : active?.hint}</p>
          <p>
            {settings.filter((s) => s.claimSet).length} of {settings.length} set
            in the claim
          </p>
        </div>
        <div key={generation} className="divide-y divide-divider px-5">
          {filtered.map((setting) => (
            <div
              key={setting.key}
              className={cn(
                styles.setting,
                "grid min-w-0 gap-x-6 py-2 @min-[690px]/content:grid-cols-[minmax(190px,0.8fr)_2fr]",
              )}
            >
              <div className="min-w-0 pt-3">
                <h3 className="text-sm font-medium wrap-anywhere">
                  {fieldTitle(setting.label)}
                </h3>
                <div className="mt-1 flex flex-wrap items-center gap-2">
                  <code className="text-xs wrap-anywhere text-muted">
                    {setting.label}
                  </code>
                  {isChanged(setting) && (
                    <span className="text-xs text-accent">Unsaved</span>
                  )}
                </div>
              </div>
              <SettingRow
                setting={setting}
                secrets={secrets}
                set={write}
                reset={write}
                invalid={invalid}
                onReset={() => reset((n) => n + 1)}
              />
            </div>
          ))}
          {!filtered.length && (
            <p className="py-8 text-center text-muted">
              No settings match your search.
            </p>
          )}
        </div>
      </section>
    </>
  );
}
