"use client";

import Link from "next/link";
import { type ReactNode, useState } from "react";
import { Panel } from "@/components/cluster/claim-tab";
import { CHANGES_OFF } from "@/components/cluster/edit/cluster-edit";
import { ChangeBar } from "@/components/fleet/change-bar";
import { ChangeReview } from "@/components/fleet/change-review";
import { KeyValueEditor } from "@/components/fleet/key-value-editor";
import { NotRead, OldCopy } from "@/components/fleet/not-read";
import { PostgresParametersEditor } from "@/components/fleet/postgres-parameters-editor";
import { SchedulingEditor } from "@/components/fleet/scheduling-editor";
import { StorageSizeEditor } from "@/components/fleet/storage-size-editor";
import { Toast, useWriteToast } from "@/components/fleet/toast";
import { YamlEditor } from "@/components/fleet/yaml-editor";
import {
  EditorSection,
  SelectField,
  TextField,
} from "@/components/setup/form-parts";
import { ConditionBadge } from "@/components/setup/plugins/condition-badge";
import { useSetupEditor } from "@/components/setup/use-setup-editor";
import { Checkbox } from "@/components/ui/checkbox";
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import { fullSchemas } from "@/generated/fieldschema";
import { classHref } from "@/lib/serverclass/class-view";
import {
  classesHref,
  classesOfSettings,
  serversOfClass,
  settingsHref,
} from "@/lib/serverclass/classes";
import { DATABASE_CLASSES } from "@/lib/serverclass/kinds";
import { type ReadError, unreadKinds } from "@/lib/k8s/unread";
import type { ValidationError } from "@/lib/schema";
import { classState } from "@/lib/serverclass/state";
import type {
  Change,
  Preview,
  WriteMode,
  WriteResult,
} from "@/lib/write/types";
import {
  changeCount,
  draftErrors,
  draftOf,
  type SettingsDraft,
  specOf,
  type StorageClassMode,
  updateChange,
} from "./settings-draft";
import {
  type ClassSnapshot,
  type ClassSources,
  useClassSources,
} from "./sources";

/** SettingsActions are the writes of the settings editor: the server actions on the page, fakes in tests and stories. */
export type SettingsActions = {
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
};

const KNOWN_SETTINGS_GROUP = DATABASE_CLASSES.settings.group;
const KNOWN_SETTINGS_KIND = DATABASE_CLASSES.settings.kind;

const STORAGE_CLASS_MODES: readonly (readonly [StorageClassMode, string])[] = [
  ["default", "The default StorageClass of the cluster"],
  ["none", "No StorageClass: only volumes without a class"],
  ["named", "A StorageClass by name"],
];

/**
 * restartNote says that a parameter change can restart the instances of
 * the servers of the classes. servers is the number of those servers, or
 * undefined while the servers are not read.
 */
export function restartNote(servers: number | undefined): string {
  const note =
    "A change of some PostgreSQL parameters restarts the instances of each server of these classes.";
  if (servers === undefined) return note;
  return `${note} ${servers === 1 ? "1 server uses" : `${servers} servers use`} them now.`;
}

/**
 * CloudNativePGSettingsEditor edits the CloudNativePGSettings called name,
 * with the form state of useSetupEditor and a review with a dry run before
 * the save. It edits an existing object only. errors holds the error of
 * each failed watch, and stale the kind of each list that is not current
 * (staleKinds). While CloudNativePGSettings is not read, the page says that
 * the settings can be old when the list has them, and shows no form and
 * says that it has no current list of CloudNativePGSettings when the page
 * has no copy of them. The classes that use the settings, and
 * the number of their servers, show only while their lists are read.
 * Without mode the form is disabled.
 */
export function CloudNativePGSettingsEditor({
  name,
  sources,
  errors,
  stale = [],
  mode,
  actions,
}: {
  name: string;
  sources: ClassSources;
  errors: ReadError[];
  stale?: readonly string[];
  mode?: WriteMode;
  actions: SettingsActions;
}): ReactNode {
  const unread = unreadKinds({ errors, stale });
  const settingsUnread = unread.includes(KNOWN_SETTINGS_KIND);
  const live = sources.settings.find((s) => s.metadata.name === name);
  const [fieldErrors, setFieldErrors] = useState<
    Record<string, ValidationError[]>
  >({});
  const editor = useSetupEditor({
    live,
    isNew: false,
    listed: sources.settings.map((s) => s.metadata.name ?? ""),
    draftOf,
    listHref: classesHref(DATABASE_CLASSES),
    hrefOf: (n) =>
      settingsHref(DATABASE_CLASSES, {
        group: KNOWN_SETTINGS_GROUP,
        kind: KNOWN_SETTINGS_KIND,
        name: n,
      }) ?? classesHref(DATABASE_CLASSES),
    onReset: () => setFieldErrors({}),
  });
  const { base, draft, reviewing, locked, trackInput } = editor;
  const { toast, show, dismiss } = useWriteToast();

  if (!base) {
    if (!settingsUnread) {
      return (
        <p role="alert" className="text-sm text-bad">
          The {KNOWN_SETTINGS_KIND} {name} does not exist.
        </p>
      );
    }
    return (
      <Frame name={name} errors={errors}>
        <NotRead kinds={[KNOWN_SETTINGS_KIND]} />
      </Frame>
    );
  }

  const errorsOf = (field: string) => (errors: ValidationError[]) =>
    setFieldErrors((all) => ({ ...all, [field]: errors }));
  const set = (patch: Partial<SettingsDraft>) =>
    editor.setDraft((d) => ({ ...d, ...patch }));
  const own = draftErrors(draft);
  const allErrors = [...own, ...Object.values(fieldErrors).flat()];
  const ownError = (path: string) => own.find((e) => e.path === path)?.message;
  const count = changeCount(base.spec, specOf(base.spec, draft));
  const ref = { group: KNOWN_SETTINGS_GROUP, kind: KNOWN_SETTINGS_KIND, name };
  const classes = classesOfSettings(sources.classes, ref);
  const classesRead = !unread.includes("DatabaseServerClass");
  const servers = unread.includes("DatabaseServer")
    ? undefined
    : classes.reduce(
        (sum, cls) =>
          sum + serversOfClass(sources.servers, cls.metadata.name ?? "").length,
        0,
      );
  const note = restartNote(classesRead ? servers : undefined);

  return (
    <Frame name={name} errors={errors}>
      {!mode && (
        <p role="alert" className="text-sm text-bad">
          {CHANGES_OFF}
        </p>
      )}
      {!live && (
        <p role="alert" className="text-sm text-bad">
          The {KNOWN_SETTINGS_KIND} {name} was deleted.
        </p>
      )}
      {live && settingsUnread && <OldCopy noun="settings object" />}
      <ClassesPanel classes={classes} read={classesRead} note={note} />
      <fieldset
        key={editor.generation}
        {...trackInput}
        disabled={locked || !live || !mode}
        className="flex min-w-0 flex-col gap-4"
      >
        <EditorSection title="Image">
          <TextField
            label="Image repository"
            value={draft.imageRepository}
            mono
            hint="The tag is the major version of the server, so a mirror must publish the same tags."
            onChange={(imageRepository) => set({ imageRepository })}
          />
        </EditorSection>
        <EditorSection title="Storage">
          <SelectField
            label="StorageClass of the data volumes"
            value={draft.storageClassMode}
            options={STORAGE_CLASS_MODES}
            onChange={(mode) =>
              set({ storageClassMode: mode as StorageClassMode })
            }
          />
          {draft.storageClassMode === "named" && (
            <TextField
              label="Name of the StorageClass"
              value={draft.storageClassName}
              mono
              error={ownError("spec.storageClassName")}
              onChange={(storageClassName) => set({ storageClassName })}
            />
          )}
          <p className="text-xs text-muted">
            A server that names its own StorageClass uses that one.
          </p>
          <StorageSizeEditor
            label="Volume of the write-ahead log"
            defaultValue={draft.walStorageSize}
            onChange={(walStorageSize) => set({ walStorageSize })}
            onErrors={errorsOf("walStorageSize")}
          />
          <p className="text-xs text-muted">
            Empty keeps the write-ahead log on the data volume.
          </p>
        </EditorSection>
        <EditorSection title="Scheduling">
          <SchedulingEditor
            label="Tolerations"
            defaultValue={draft.tolerations}
            onChange={(tolerations) => set({ tolerations })}
            onErrors={errorsOf("tolerations")}
          />
          <YamlEditor
            label="Node affinity"
            schema={fullSchemas.nodeAffinity}
            rows={6}
            defaultValue={draft.nodeAffinity}
            onChange={(value) =>
              set({ nodeAffinity: value as SettingsDraft["nodeAffinity"] })
            }
            onErrors={errorsOf("nodeAffinity")}
          />
          <YamlEditor
            label="Pod affinity"
            schema={fullSchemas.podAffinity}
            rows={6}
            defaultValue={draft.podAffinity}
            onChange={(value) =>
              set({ podAffinity: value as SettingsDraft["podAffinity"] })
            }
            onErrors={errorsOf("podAffinity")}
          />
        </EditorSection>
        <EditorSection title="Pods">
          <KeyValueEditor
            label="Pod labels"
            format="label"
            defaultValue={draft.podLabels}
            onChange={(podLabels) => set({ podLabels })}
            onErrors={errorsOf("podLabels")}
          />
          <KeyValueEditor
            label="Pod annotations"
            format="annotation"
            defaultValue={draft.podAnnotations}
            onChange={(podAnnotations) => set({ podAnnotations })}
            onErrors={errorsOf("podAnnotations")}
          />
        </EditorSection>
        <EditorSection title="Monitoring">
          <label className="flex items-center gap-2 text-sm">
            <Checkbox
              checked={draft.podMonitorEnabled === true}
              onCheckedChange={(checked) =>
                set({ podMonitorEnabled: checked === true })
              }
            />
            Create a PodMonitor for the instance pods
          </label>
          <KeyValueEditor
            label="PodMonitor labels"
            format="label"
            defaultValue={draft.podMonitorLabels}
            onChange={(podMonitorLabels) => set({ podMonitorLabels })}
            onErrors={errorsOf("podMonitorLabels")}
          />
          <KeyValueEditor
            label="PodMonitor annotations"
            format="annotation"
            defaultValue={draft.podMonitorAnnotations}
            onChange={(podMonitorAnnotations) => set({ podMonitorAnnotations })}
            onErrors={errorsOf("podMonitorAnnotations")}
          />
          <TextField
            label="Scrape interval"
            value={draft.podMonitorInterval}
            mono
            placeholder="30s"
            hint="Empty leaves the interval to the configuration of Prometheus."
            error={ownError("spec.monitoring.podMonitor.interval")}
            onChange={(podMonitorInterval) => set({ podMonitorInterval })}
          />
        </EditorSection>
        <EditorSection title="Archive">
          <TextField
            label="Base backup schedule"
            value={draft.baseBackupSchedule}
            mono
            placeholder="0 0 2 * * *"
            hint="Six fields with the seconds first, in UTC, or a descriptor such as @daily."
            error={ownError("spec.archive.baseBackupSchedule")}
            onChange={(baseBackupSchedule) => set({ baseBackupSchedule })}
          />
        </EditorSection>
        <EditorSection title="PostgreSQL parameters">
          <p className="text-sm text-muted">
            The default parameters of each server. A server that sets a
            parameter of the same name uses its own value.
          </p>
          <PostgresParametersEditor
            label="Parameters"
            rows={draft.parameters}
            onChange={(parameters) => set({ parameters })}
          />
        </EditorSection>
      </fieldset>
      {reviewing && mode ? (
        <section
          aria-label="Review the settings"
          className="rounded-md border border-border bg-panel p-5"
        >
          <ChangeReview
            change={reviewing.change}
            mode={mode}
            diffLabel="Changes to the settings"
            effects={[note]}
            confirm={{ label: "Save" }}
            savedMessage={`The ${KNOWN_SETTINGS_KIND} ${name} is saved.`}
            preview={actions.previewChange}
            apply={actions.applyChange}
            show={(result, message) => {
              show(result, message);
              editor.written(result, name);
            }}
            onCancel={editor.cancel}
          />
        </section>
      ) : (
        count > 0 &&
        !locked && (
          <ChangeBar
            count={count}
            errors={allErrors}
            onDiscard={editor.discard}
            onReview={() =>
              editor.review({ change: updateChange(base, draft), kind: "save" })
            }
          />
        )
      )}
      {toast && (
        <div className="fixed right-4 bottom-4 z-20">
          <Toast result={toast} onDismiss={dismiss} />
        </div>
      )}
    </Frame>
  );
}

/** CloudNativePGSettingsEditorLive is CloudNativePGSettingsEditor on the live sources, starting from initial. */
export function CloudNativePGSettingsEditorLive({
  name,
  initial,
  mode,
  actions,
}: {
  name: string;
  initial: ClassSnapshot;
  mode?: WriteMode;
  actions: SettingsActions;
}): ReactNode {
  const { errors, stale, ...sources } = useClassSources(initial);
  return (
    <CloudNativePGSettingsEditor
      name={name}
      sources={sources}
      errors={errors}
      stale={stale}
      mode={mode}
      actions={actions}
    />
  );
}

function Frame({
  name,
  errors,
  children,
}: {
  name: string;
  errors: ReadError[];
  children: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-6">
      <header className="flex min-w-0 flex-col gap-1">
        <h1 className="font-heading text-3xl font-bold tracking-[-0.02em] break-all">
          {name}
        </h1>
        <p className="text-sm text-muted">CloudNativePG settings</p>
      </header>
      {errors.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}: {e.message}
        </p>
      ))}
      {children}
    </div>
  );
}

function ClassesPanel({
  classes,
  read,
  note,
}: {
  classes: readonly DatabaseServerClass[];
  read: boolean;
  note: string;
}) {
  return (
    <Panel label="Classes">
      {!read ? (
        <NotRead kinds={["DatabaseServerClass"]} />
      ) : classes.length === 0 ? (
        <p className="text-sm text-muted">No class uses these settings.</p>
      ) : (
        <>
          <ul className="flex flex-col gap-2">
            {classes.map((cls) => {
              const className = cls.metadata.name ?? "";
              const accepted = cls.status?.conditions?.find(
                (c) => c.type === "Accepted",
              );
              return (
                <li
                  key={className}
                  className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm"
                >
                  <Link
                    href={classHref(DATABASE_CLASSES, className)}
                    className="relative font-mono text-info underline hit-area hover:text-text"
                  >
                    {className}
                  </Link>
                  {accepted ? (
                    <ConditionBadge type="Accepted" condition={accepted} />
                  ) : (
                    <span className="text-warn">{classState(cls).text}</span>
                  )}
                  {accepted?.status === "False" && accepted.message && (
                    <span className="text-text-2">{accepted.message}</span>
                  )}
                </li>
              );
            })}
          </ul>
          <p
            role="note"
            className="rounded-md border border-warn/40 bg-warn/10 p-3 text-sm text-text"
          >
            {note}
          </p>
        </>
      )}
    </Panel>
  );
}
