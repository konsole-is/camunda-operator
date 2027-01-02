import {
  Boxes,
  AppWindow,
  ArrowUpRight,
  FileSliders,
  SlidersHorizontal,
  ChevronDown,
  Clock3,
  Minus,
  Network,
  Plus,
  RotateCcw,
  Server,
  ShieldCheck,
  Workflow,
} from "lucide-react";
import { useEffect, useRef, type ReactNode } from "react";
import { cn } from "@/lib/utils";
import styles from "./dashboard.module.css";
import { Dropdown } from "./dropdown";
import {
  components,
  inherited,
  maxPreviewReplicas,
  presets,
  requests,
  versionOf,
  versions,
  releaseName,
  replicasOf,
  labels,
  workloads,
  quantity,
  policyLabel,
  scheduleLabel,
  standardSchedule,
  type Configure,
  type Config,
  type Edit,
} from "./settings-data";

import type { Process } from "../cluster/topology";
const sections = {
  "Backup schedule": Clock3,
  "Deletion policy": ShieldCheck,
  zeebe: Server,
  gateway: Network,
  connectors: Boxes,
  operate: AppWindow,
  tasklist: AppWindow,
  admin: AppWindow,
};
export type Section = "Release and preset" | keyof typeof sections;
type EditorProps = Edit & {
  current: Config;
  section: Section;
  select: (name: Section) => void;
  topology: () => void;
  configure: Configure;
  claim: () => void;
};

export const fieldGrid = "grid gap-4 @min-[665px]/content:grid-cols-3";

export function Field({
  label,
  hint,
  children,
}: {
  label: string;
  hint?: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <div
        className={cn(styles.fieldName, "text-[13px] font-medium text-text-2")}
      >
        {label}
      </div>
      {children}
      {hint && <div className="text-xs text-muted">{hint}</div>}
    </div>
  );
}

function Count({
  value,
  label,
  min,
  max,
  set,
}: {
  value: number;
  label: string;
  min: number;
  max: number;
  set: (value: number) => void;
}) {
  return (
    <div className="flex min-h-[38px] w-full items-center justify-between gap-1 rounded-lg border border-control-edge bg-panel">
      <button
        className={cn(styles.icon, "disabled:opacity-40")}
        disabled={value <= min}
        aria-label={"Decrease " + label}
        onClick={() => set(value - 1)}
      >
        <Minus size={14} />
      </button>
      <output aria-label={label} className="w-10 text-center font-medium">
        {value}
      </output>
      <button
        className={cn(styles.icon, "disabled:opacity-40")}
        disabled={value >= max}
        aria-label={"Increase " + label}
        onClick={() => set(value + 1)}
      >
        <Plus size={14} />
      </button>
    </div>
  );
}

export function General({
  current,
  draft,
  update,
}: Edit & { current: Config }) {
  const releases = versions.filter((v) => v >= versionOf(current));
  return (
    <>
      <Field label="Camunda release">
        <Dropdown
          label="Camunda release"
          value={versionOf(draft)}
          options={releases}
          hints={{ [versionOf(current)]: "Current release" }}
          onChange={(release) => update("releaseRef", releaseName(release))}
        />
      </Field>
      <Field label="Preset">
        <Dropdown
          label="Preset"
          value={draft.presetRef}
          options={presets}
          hints={Object.fromEntries(
            presets.map((p) => {
              const req = inherited(p, "zeebe");
              return [p, req.cpu + " · " + req.memory + " per broker"];
            }),
          )}
          onChange={(preset) => update("presetRef", preset)}
        />
      </Field>
      <Field label="Platform config">
        <Dropdown
          label="Platform config"
          value={draft.platformConfigRef ?? "Environment default"}
          options={[
            "Environment default",
            "shared-platform",
            "dedicated-platform",
          ]}
          onChange={(platform) =>
            update(
              "platformConfigRef",
              platform === "Environment default" ? undefined : platform,
            )
          }
        />
      </Field>
    </>
  );
}

function BackupSettings({ draft, update }: Edit) {
  const schedule = draft.attachments?.backupSchedule;
  if (!schedule)
    return (
      <button
        className={styles.control}
        onClick={() => update("attachments.backupSchedule", standardSchedule)}
      >
        Enable daily backups
      </button>
    );
  const daily = /^0 (\d+) \* \* \*$/.exec(schedule.schedule);
  return (
    <>
      <Field label="Daily backup (UTC)">
        <Dropdown
          label="Daily backup"
          options={Array.from(
            { length: 24 },
            (_, h) => String(h).padStart(2, "0") + ":00",
          )}
          value={daily ? daily[1].padStart(2, "0") + ":00" : schedule.schedule}
          onChange={(time) =>
            update(
              "attachments.backupSchedule.schedule",
              "0 " + Number(time.slice(0, 2)) + " * * *",
            )
          }
        />
      </Field>
      <Field label="Completed backups to keep">
        <Count
          label="completed backups"
          value={schedule.retained?.completed ?? 7}
          min={1}
          max={30}
          set={(completed) =>
            update("attachments.backupSchedule.retained.completed", completed)
          }
        />
      </Field>
      <Field label="Failed backups to keep">
        <Count
          label="failed backups"
          value={schedule.retained?.failed ?? 3}
          min={0}
          max={30}
          set={(failed) =>
            update("attachments.backupSchedule.retained.failed", failed)
          }
        />
      </Field>
    </>
  );
}

function Resources({ name, draft, update }: Edit & { name: Process }) {
  const defaults = inherited(draft.presetRef, name);
  const values = requests(draft, name);
  return (
    <>
      <Field
        label="Replicas"
        hint={
          name === "zeebe"
            ? (draft.cluster?.zeebe?.partitions ?? 3) +
              " partitions · Replication factor " +
              (draft.cluster?.zeebe?.replicationFactor ?? 3)
            : "Number of pods in the deployment."
        }
      >
        <Count
          label={labels[name] + " replicas"}
          min={
            name === "zeebe"
              ? (draft.cluster?.zeebe?.replicationFactor ?? 3)
              : 1
          }
          max={maxPreviewReplicas}
          value={replicasOf(draft, name)}
          set={(v) => update("cluster." + name + ".replicas", v)}
        />
      </Field>
      {(["Cpu", "Memory"] as const).map((kind) => {
        const key = kind === "Cpu" ? "cpu" : "memory";
        const path = "cluster." + name + ".resources.requests." + key;
        const cpu = kind === "Cpu";
        const base = cpu ? defaults.cpu : defaults.memory;
        const label = cpu ? "CPU request" : "Memory request";
        return (
          <Field
            key={kind}
            label={label}
            hint={
              draft.cluster?.[name]?.resources?.requests?.[key] != null ? (
                <div className="flex flex-wrap items-center gap-x-3">
                  Changed in the claim
                  <button
                    className="flex min-h-6 items-center gap-1 text-accent hover:underline"
                    onClick={() => update(path)}
                  >
                    <RotateCcw size={12} /> Reset to preset
                  </button>
                </div>
              ) : (
                "From the " + draft.presetRef + " preset · per pod"
              )
            }
          >
            <Dropdown
              label={label}
              options={
                cpu
                  ? ["0.25 vCPU", "0.5 vCPU", "1 vCPU", "2 vCPU", "4 vCPU"]
                  : ["1 GiB", "2 GiB", "4 GiB", "8 GiB", "16 GiB"]
              }
              value={cpu ? values.cpu : values.memory}
              hints={{ [base]: "Preset default" }}
              onChange={(v) =>
                update(path, v === base ? undefined : quantity(v))
              }
            />
          </Field>
        );
      })}
    </>
  );
}

type RowProps = Pick<EditorProps, "section" | "select"> & {
  name: keyof typeof sections;
  summary: ReactNode;
  inline?: boolean;
  configure?: () => void;
  children: ReactNode;
};

function EditorRow({
  name,
  section,
  select,
  summary,
  children,
  inline,
  configure,
}: RowProps) {
  const expanded = section === name;
  const label = name in labels ? labels[name as Process] : name;
  const Icon = sections[name];
  const row = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (expanded) row.current?.scrollIntoView({ block: "nearest" });
  }, [expanded]);
  return (
    <div
      ref={row}
      className={cn(
        styles.settingsRow,
        configure && styles.componentRow,
        "scroll-mb-24 last:rounded-b-xl",
        expanded && "bg-panel-2/45",
      )}
    >
      <button
        aria-expanded={expanded}
        className="group min-h-16 rounded-[inherit] text-left hover:bg-panel-2"
        onClick={() => select(expanded ? "Release and preset" : name)}
      >
        <span
          className={cn(
            "grid size-8 shrink-0 place-items-center rounded-lg bg-current/10",
            name === "zeebe"
              ? "text-[var(--violet)]"
              : name === "Deletion policy"
                ? "text-muted"
                : "text-info",
          )}
        >
          <Icon size={16} />
        </span>
        <span className="font-medium">{label}</span>
        {!expanded && <span className={styles.settingValues}>{summary}</span>}
        <ChevronDown
          size={16}
          className={cn(
            "shrink-0 text-muted transition-transform group-hover:text-text",
            expanded && "rotate-180 text-accent",
          )}
        />
      </button>
      {configure && (
        <div className={styles.configure}>
          <button
            aria-label={"Configure " + label}
            onClick={configure}
            className="flex min-h-8 items-center gap-1 rounded-md px-2 text-[13px] font-medium text-accent hover:bg-accent/10"
          >
            <SlidersHorizontal size={14} />
            <span className="hidden @min-[765px]/content:inline">
              Configure
            </span>
          </button>
        </div>
      )}
      {expanded && (
        <div
          className={inline ? styles.inlineFields : "col-span-full pb-5 pt-1"}
        >
          {children}
        </div>
      )}
    </div>
  );
}

export function SettingsPage(props: EditorProps) {
  const { draft, update, section, select, topology } = props;
  const row = { section, select };
  const layout = workloads(draft);
  const schedule = draft.attachments?.backupSchedule;
  return (
    <>
      <section className={cn(styles.panel, "p-5")}>
        <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
          <h2>Release and preset</h2>
          <button className={styles.control} onClick={props.claim}>
            <FileSliders size={15} />
            Edit cluster claim
            <ArrowUpRight size={14} />
          </button>
        </div>
        <div className={fieldGrid}>
          <General {...props} />
        </div>
      </section>
      <section className={styles.panel}>
        <div className="flex flex-wrap items-center justify-between gap-2 px-5 py-4">
          <h2>Component settings</h2>
          <button
            className={cn(styles.control, "ml-auto")}
            onClick={() => props.configure("cluster")}
          >
            Whole cluster
          </button>
          <button className={styles.control} onClick={topology}>
            <Workflow size={15} /> Change topology
          </button>
        </div>
        <div
          aria-hidden
          className={cn(
            styles.settingsRow,
            styles.resourceHeading,
            styles.componentRow,
            "bg-panel-2/50 py-2 text-xs font-medium text-muted",
          )}
        >
          <span className="col-start-2">Component</span>
          <span>Replicas</span>
          <span>CPU per pod</span>
          <span>Memory per pod</span>
        </div>
        <div className="divide-y divide-divider border-t border-divider">
          {components.map((name) => {
            const host = layout.find((box) =>
              box.embedded.some((e) => e.process === name),
            );
            const embedded =
              !!host || !layout.some((box) => box.process === name);
            const { cpu, memory } = requests(draft, name);
            const replicas = replicasOf(draft, name);
            return (
              <EditorRow
                key={name}
                name={name}
                {...row}
                inline={!embedded}
                configure={() => props.configure(name)}
                summary={
                  embedded ? (
                    <span className="col-span-3">
                      {host ? "Embedded in " + host.label : "Disabled"}
                    </span>
                  ) : (
                    <>
                      <span>
                        {replicas}
                        <span className="@min-[665px]/content:sr-only">
                          {" "}
                          {replicas === 1 ? "pod" : "pods"}
                        </span>
                      </span>
                      <span>{cpu}</span>
                      <span>{memory}</span>
                    </>
                  )
                }
              >
                {embedded ? (
                  <div className="text-[13px] text-text-2">
                    {host ? "Shares pods with " + host.label + ". " : ""}
                    <button
                      className="min-h-7 text-accent hover:underline"
                      onClick={() => props.configure(name)}
                    >
                      Open {labels[name]} settings
                    </button>
                  </div>
                ) : (
                  <Resources name={name} draft={draft} update={update} />
                )}
              </EditorRow>
            );
          })}
        </div>
      </section>
      <section
        aria-label="Backups and deletion"
        className={cn(styles.panel, "divide-y divide-divider")}
      >
        <EditorRow
          name="Backup schedule"
          {...row}
          summary={
            <span className="col-span-3 flex flex-wrap gap-x-3 gap-y-1">
              <span>{scheduleLabel(draft)}</span>
              {schedule && (
                <span className="text-muted">
                  Keep {schedule.retained?.completed ?? "default"} completed and{" "}
                  {schedule.retained?.failed ?? "default"} failed
                </span>
              )}
            </span>
          }
        >
          <div className={fieldGrid}>
            <BackupSettings draft={draft} update={update} />
          </div>
        </EditorRow>
        <EditorRow
          name="Deletion policy"
          {...row}
          summary={<span className="col-span-3">{policyLabel(draft)}</span>}
        >
          <div className="max-w-sm">
            <Field
              label="Storage and access"
              hint="What happens to these resources when the cluster is deleted."
            >
              <Dropdown
                label="Deletion policy"
                value={policyLabel(draft)}
                options={["Keep resources", "Delete resources"]}
                onChange={(policy) =>
                  update(
                    "deletionPolicy",
                    policy === "Keep resources" ? "Orphan" : "Delete",
                  )
                }
              />
            </Field>
          </div>
        </EditorRow>
      </section>
    </>
  );
}
