import {
  ArrowUpRight,
  Braces,
  FileSliders,
  GitCompareArrows,
  LockKeyhole,
  Paperclip,
  SlidersHorizontal,
} from "lucide-react";
import { useState } from "react";
import { stringify } from "yaml";
import { lineDiff } from "@/lib/diff";
import { DiffView } from "../fleet/diff-view";
import { AttachmentFields } from "../cluster/attachment-fields";
import { Checkbox } from "../ui/checkbox";
import { Input } from "../ui/input";
import { cn } from "@/lib/utils";
import type { Cluster } from "./fixtures";
import {
  claimOf,
  components,
  labels,
  pluginValues,
  policyLabel,
  workloads,
  type Changes,
  type Config,
  type Configure,
  type Edit,
  type Write,
} from "./settings-data";
import { General, Field, fieldGrid } from "./settings-preview";
import { Dropdown } from "./dropdown";
import type { Invalid } from "./component-settings";
import styles from "./dashboard.module.css";

type ClaimState = {
  cluster: Cluster;
  current: Config;
  draft: Config;
  changes: Changes;
};

type ClaimMode = "Saved" | "Proposed" | "Diff";
export function ClaimYaml({
  cluster,
  current,
  draft,
  changes,
  initial = "Diff",
}: ClaimState & { initial?: ClaimMode }) {
  const [mode, select] = useState<ClaimMode>(initial);
  const saved = stringify(claimOf(cluster, current), { sortMapEntries: true });
  const proposed = stringify(claimOf(cluster, draft), { sortMapEntries: true });
  const diff =
    changes.length > 0 && mode === "Diff"
      ? lineDiff(saved, proposed)
      : undefined;
  return (
    <section className={styles.panel}>
      <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-4">
        <div className="flex flex-wrap items-center gap-3">
          <h2>CamundaClusterClaim</h2>
          {diff && (
            <div className="flex gap-2 font-mono text-xs font-medium">
              <span className="rounded-md bg-ok/10 px-2 py-1 text-ok">
                +{diff.filter((line) => line.op === "added").length}
                <span className="sr-only"> lines added</span>
              </span>
              <span className="rounded-md bg-bad/10 px-2 py-1 text-bad">
                −{diff.filter((line) => line.op === "removed").length}
                <span className="sr-only"> lines removed</span>
              </span>
            </div>
          )}
        </div>
        {changes.length > 0 && (
          <div
            role="group"
            aria-label="Claim comparison"
            className="flex rounded-lg border border-border bg-bg/60 p-1"
          >
            {(["Saved", "Proposed", "Diff"] as const).map((item) => (
              <button
                key={item}
                aria-pressed={mode === item}
                onClick={() => select(item)}
                className="flex min-h-8 items-center gap-1.5 rounded-md px-3 text-[13px] text-muted hover:text-text aria-pressed:bg-panel-2 aria-pressed:text-text"
              >
                {item === "Diff" && <GitCompareArrows size={14} />}
                {item}
              </button>
            ))}
          </div>
        )}
      </div>
      {diff ? (
        <div className={styles.claimDiff}>
          <DiffView label="Claim diff" lines={diff} />
        </div>
      ) : (
        <pre
          tabIndex={0}
          aria-label="Claim YAML"
          className="overflow-auto rounded-b-xl border-t border-divider bg-bg/50 p-5 text-[13px] leading-6 text-text-2"
        >
          {(mode === "Saved" ? saved : proposed).split("\n").map((line, i) => {
            const [key, ...text] = line.split(": ");
            return (
              <span key={i}>
                <span className="text-info">{key}</span>
                {text.length > 0 && ": " + text.join(": ")}
                {"\n"}
              </span>
            );
          })}
        </pre>
      )}
    </section>
  );
}

export function ClaimPanel(
  props: ClaimState &
    Edit & {
      startDiff: boolean;
      write: Write;
      invalid: Invalid;
      configure: Configure;
      topology: () => void;
    },
) {
  const {
    cluster,
    draft,
    update,
    write,
    invalid,
    changes,
    configure,
    topology,
  } = props;
  const [yaml, showYaml] = useState<ClaimMode | undefined>(
    props.startDiff ? "Diff" : undefined,
  );
  const layout = workloads(draft);
  const parameters = pluginValues(draft);
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <FileSliders size={18} className="text-accent" />
          <h2>Cluster claim</h2>
          <span className="rounded-md bg-panel-2 px-2 py-1 text-xs text-muted">
            {changes.length ? changes.length + " unsaved" : "Saved"}
          </span>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {!yaml && changes.length > 0 && (
            <button className={styles.control} onClick={() => showYaml("Diff")}>
              <GitCompareArrows size={15} />
              View diff
            </button>
          )}
          <button
            className={styles.control}
            onClick={() => showYaml(yaml ? undefined : "Proposed")}
          >
            {yaml ? <FileSliders size={15} /> : <Braces size={15} />}
            {yaml ? "Edit claim" : "View YAML"}
          </button>
        </div>
      </div>
      {yaml ? (
        <ClaimYaml {...props} initial={yaml} />
      ) : (
        <>
          <section className={cn(styles.panel, "space-y-5 p-5")}>
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h2>{cluster.name}</h2>
                <p className="mt-1 flex items-center gap-1.5 text-[13px] text-muted">
                  <LockKeyhole size={13} />
                  {cluster.namespace} · {cluster.environment}
                </p>
              </div>
              <label className="flex min-h-8 items-center gap-2 text-[13px] font-medium">
                <Checkbox
                  checked={draft.suspend ?? false}
                  onCheckedChange={(on) => update("suspend", on || undefined)}
                />
                Suspend the cluster
              </label>
            </div>
            {draft.suspend && (
              <p className="text-[13px] text-warn">
                Suspending the cluster stops its workloads and keeps its
                volumes.
              </p>
            )}
            <div className={cn(fieldGrid, "border-t border-divider pt-4")}>
              <General {...props} />
            </div>
          </section>
          <section className={styles.panel}>
            <div className="flex flex-wrap items-center justify-between gap-2 px-5 py-4">
              <div>
                <h2>Component overrides</h2>
                <p className="mt-1 text-[13px] text-muted">
                  Open a component to edit its settings in this claim.
                </p>
              </div>
              <button className={styles.control} onClick={topology}>
                Change topology
                <ArrowUpRight size={14} />
              </button>
            </div>
            <div className="grid gap-2 px-5 pb-5 @min-[545px]/content:grid-cols-2 @min-[950px]/content:grid-cols-3">
              {(["cluster", ...components] as const).map((name) => {
                const embedded = layout.find((box) =>
                  box.embedded.some((e) => e.process === name),
                );
                const count = changes.filter((c) =>
                  name === "cluster"
                    ? c.key.startsWith("cluster.") &&
                      !components.some((p) =>
                        c.key.startsWith("cluster." + p + "."),
                      )
                    : c.key.startsWith("cluster." + name + "."),
                ).length;
                const detail =
                  name === "cluster"
                    ? "Shared settings"
                    : embedded
                      ? "In " + embedded.label
                      : (layout.find((b) => b.process === name)?.workload ??
                        "Disabled");
                return (
                  <button
                    key={name}
                    onClick={() => configure(name)}
                    className="flex min-h-12 flex-wrap items-center gap-2 rounded-lg border border-border px-3 py-2 text-left text-[13px] font-medium hover:border-control-edge hover:bg-panel-2"
                  >
                    <SlidersHorizontal
                      size={14}
                      className={count ? "text-accent" : "text-muted"}
                    />
                    {labels[name]}
                    <span
                      className={cn(
                        "ml-auto text-xs font-normal",
                        count ? "text-accent" : "text-muted",
                      )}
                    >
                      {count ? count + " unsaved" : detail}
                    </span>
                  </button>
                );
              })}
            </div>
          </section>
          <section className={cn(styles.panel, "p-5")}>
            <h2>Storage and access</h2>
            <p className="mt-1 mb-4 text-[13px] text-muted">
              The cluster keeps the options chosen at creation. You can edit
              their parameters.
            </p>
            <div className="grid gap-4 @min-[540px]/content:grid-cols-2 @min-[900px]/content:grid-cols-4">
              {draft.plugins?.map((plugin, i) => {
                const label = ["Secondary storage", "Access", "Backup storage"][
                  i
                ];
                const parameter = plugin.section === "access" ? "host" : "name";
                return (
                  <Field
                    key={plugin.section}
                    label={label}
                    hint={plugin.registration + " · " + parameter}
                  >
                    <Input
                      className="h-[38px]"
                      aria-label={label + " " + parameter}
                      value={parameters[i]}
                      onChange={(event) =>
                        write(
                          [
                            { field: "spec" },
                            { field: "plugins" },
                            { index: i },
                            { field: "parameters" },
                            { field: parameter },
                          ],
                          event.target.value,
                        )
                      }
                    />
                  </Field>
                );
              })}
              <Field label="Deletion policy" hint="When the cluster is deleted">
                <Dropdown
                  label="Deletion policy"
                  value={policyLabel(draft)}
                  options={["Keep resources", "Delete resources"]}
                  onChange={(value) =>
                    update(
                      "deletionPolicy",
                      value === "Keep resources" ? "Orphan" : "Delete",
                    )
                  }
                />
              </Field>
            </div>
          </section>
          <section
            className={cn(styles.panel, styles.editor, styles.attachments)}
          >
            <div className="flex flex-wrap items-center justify-between gap-2 px-5 py-4">
              <h2 className="flex items-center gap-2">
                <Paperclip size={16} className="text-muted" />
                Attachments
              </h2>
              {draft.attachments?.optimize && (
                <button
                  className={styles.control}
                  onClick={() => configure("optimize")}
                >
                  Configure Optimize
                  <ArrowUpRight size={14} />
                </button>
              )}
            </div>
            <AttachmentFields
              value={draft.attachments}
              set={write}
              reset={write}
              invalid={invalid}
              context={{
                secondaryStorage: "search",
                backupStorage: true,
                managementAuthConfigs: ["keycloak", "platform-auth"],
                lock: () => undefined,
                errors: [],
                pending: changes.length,
              }}
            />
          </section>
        </>
      )}
    </>
  );
}
