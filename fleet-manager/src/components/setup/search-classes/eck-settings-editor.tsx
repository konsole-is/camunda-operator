"use client";

import { type ReactNode, useId, useState } from "react";
import { CHANGES_OFF } from "@/components/cluster/edit/cluster-edit";
import { ChangeBar } from "@/components/fleet/change-bar";
import { ChangeReview } from "@/components/fleet/change-review";
import { KeyValueEditor } from "@/components/fleet/key-value-editor";
import { NotRead, OldCopy } from "@/components/fleet/not-read";
import { SchedulingEditor } from "@/components/fleet/scheduling-editor";
import { Toast, useWriteToast } from "@/components/fleet/toast";
import { YamlEditor } from "@/components/fleet/yaml-editor";
import {
  EditorSection,
  SelectField,
  TextField,
} from "@/components/setup/form-parts";
import { useSetupEditor } from "@/components/setup/use-setup-editor";
import { Checkbox } from "@/components/ui/checkbox";
import { fullSchemas } from "@/generated/fieldschema";
import { type ReadError, unreadKinds } from "@/lib/k8s/unread";
import type { ValidationError } from "@/lib/schema";
import {
  classesHref,
  classesOfSettings,
  serversOfClass,
  settingsHref,
} from "@/lib/serverclass/classes";
import {
  type ClassSnapshot,
  type ClassSources,
  SEARCH_CLASSES,
} from "@/lib/serverclass/kinds";
import type { WriteMode } from "@/lib/write/types";
import {
  changeCount,
  STORAGE_CLASS_MODES,
  type StorageClassMode,
} from "../server-classes/settings-draft";
import {
  ClassesPanel,
  type SettingsActions,
  SettingsEditorFrame,
} from "../server-classes/settings-editor-parts";
import { useClassSources } from "../server-classes/sources";
import {
  type ECKSettingsDraft,
  EXTRA_ENV_SCHEMA,
  eckDraftErrors,
  eckDraftOf,
  eckRestartNote,
  eckSpecOf,
  eckUpdateChange,
} from "./eck-settings-draft";
import { SecureSettingsEditor } from "./secure-settings-editor";

const KIND = SEARCH_CLASSES.settings.kind;
const KEYSTORE_PATH = "spec.secureSettings.";

const WHEN_DELETED: readonly (readonly [
  ECKSettingsDraft["whenDeleted"],
  string,
])[] = [
  ["", "Not set: delete the volumes with the server"],
  ["Delete", "Delete the volumes with the server"],
  ["Retain", "Keep the volumes"],
];

/**
 * ECKSettingsEditor edits the ECKSettings called name, with the form state
 * of useSetupEditor and a review with a dry run before the save. It edits
 * an existing object only, and never changes monitoring.exporter.resources.
 * errors holds the error of each failed watch, and stale the kind of each
 * list that is not current (staleKinds). While ECKSettings is not read, the
 * page says that the settings can be old when the list has them, and shows
 * no form and says that it has no current list of ECKSettings when the page
 * has no copy of them. The classes that use the settings, and the number of
 * their servers, show only while their lists are read. Without mode the
 * form is disabled.
 */
export function ECKSettingsEditor({
  name,
  sources,
  errors,
  stale = [],
  mode,
  actions,
}: {
  name: string;
  sources: ClassSources<"search">;
  errors: ReadError[];
  stale?: readonly string[];
  mode?: WriteMode;
  actions: SettingsActions;
}): ReactNode {
  const antiAffinityHint = useId();
  const unread = unreadKinds({ errors, stale });
  const settingsUnread = unread.includes(KIND);
  const live = sources.settings.find((s) => s.metadata.name === name);
  const [fieldErrors, setFieldErrors] = useState<
    Record<string, ValidationError[]>
  >({});
  const listHref = classesHref(SEARCH_CLASSES);
  const editor = useSetupEditor({
    live,
    isNew: false,
    listed: sources.settings.map((s) => s.metadata.name ?? ""),
    draftOf: eckDraftOf,
    listHref,
    hrefOf: (n) =>
      settingsHref(SEARCH_CLASSES, {
        group: SEARCH_CLASSES.settings.group,
        kind: KIND,
        name: n,
      }) ?? listHref,
    onReset: () => setFieldErrors({}),
  });
  const { base, draft, reviewing, locked, trackInput } = editor;
  const { toast, show, dismiss } = useWriteToast();

  if (!base) {
    if (!settingsUnread) {
      return (
        <p role="alert" className="text-sm text-bad">
          The {KIND} {name} does not exist.
        </p>
      );
    }
    return (
      <SettingsEditorFrame
        name={name}
        title={SEARCH_CLASSES.settings.title}
        errors={errors}
      >
        <NotRead kinds={[KIND]} />
      </SettingsEditorFrame>
    );
  }

  const errorsOf = (field: string) => (found: ValidationError[]) =>
    setFieldErrors((all) => ({ ...all, [field]: found }));
  const set = (patch: Partial<ECKSettingsDraft>) =>
    editor.setDraft((d) => ({ ...d, ...patch }));
  const own = eckDraftErrors(draft);
  const allErrors = [...own, ...Object.values(fieldErrors).flat()];
  const ownError = (path: string) => own.find((e) => e.path === path)?.message;
  const keystoreErrors = own
    .filter((e) => e.path.startsWith(KEYSTORE_PATH))
    .map((e) => ({ ...e, path: e.path.slice(KEYSTORE_PATH.length) }));
  const count = changeCount(base.spec, eckSpecOf(base.spec, draft));
  const ref = { group: SEARCH_CLASSES.settings.group, kind: KIND, name };
  const classes = classesOfSettings(sources.classes, ref);
  const classesRead = !unread.includes(SEARCH_CLASSES.classKind);
  const servers = unread.includes(SEARCH_CLASSES.serverKind)
    ? undefined
    : classes.reduce(
        (sum, cls) =>
          sum + serversOfClass(sources.servers, cls.metadata.name ?? "").length,
        0,
      );
  const note = eckRestartNote(classesRead ? servers : undefined);

  return (
    <SettingsEditorFrame
      name={name}
      title={SEARCH_CLASSES.settings.title}
      errors={errors}
    >
      {!mode && (
        <p role="alert" className="text-sm text-bad">
          {CHANGES_OFF}
        </p>
      )}
      {!live && (
        <p role="alert" className="text-sm text-bad">
          The {KIND} {name} was deleted.
        </p>
      )}
      {live && settingsUnread && <OldCopy noun="settings object" />}
      <ClassesPanel
        kind={SEARCH_CLASSES}
        classes={classes}
        read={classesRead}
        note={note}
      />
      <fieldset
        key={editor.generation}
        {...trackInput}
        disabled={locked || !live || !mode}
        className="flex min-w-0 flex-col gap-4"
      >
        <EditorSection title="Storage">
          <SelectField
            label="StorageClass of the data volumes"
            value={draft.storageClassMode}
            options={STORAGE_CLASS_MODES}
            onChange={(value) =>
              set({ storageClassMode: value as StorageClassMode })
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
            A server that names its own StorageClass uses that one. A server
            whose ECK resource exists keeps its StorageClass.
          </p>
          <SelectField
            label="Volumes when a server is deleted"
            value={draft.whenDeleted}
            options={WHEN_DELETED}
            onChange={(value) =>
              set({ whenDeleted: value as ECKSettingsDraft["whenDeleted"] })
            }
          />
          <p className="text-xs text-muted">
            A suspended server always keeps its volumes.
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
              set({ nodeAffinity: value as ECKSettingsDraft["nodeAffinity"] })
            }
            onErrors={errorsOf("nodeAffinity")}
          />
          <YamlEditor
            label="Pod affinity"
            schema={fullSchemas.podAffinity}
            rows={6}
            defaultValue={draft.podAffinity}
            onChange={(value) =>
              set({ podAffinity: value as ECKSettingsDraft["podAffinity"] })
            }
            onErrors={errorsOf("podAffinity")}
          />
          <YamlEditor
            label="Pod anti-affinity"
            schema={fullSchemas.podAntiAffinity}
            rows={6}
            describedBy={antiAffinityHint}
            defaultValue={draft.podAntiAffinity}
            onChange={(value) =>
              set({
                podAntiAffinity: value as ECKSettingsDraft["podAntiAffinity"],
              })
            }
            onErrors={errorsOf("podAntiAffinity")}
          />
          <p id={antiAffinityHint} className="text-xs text-muted">
            Empty prefers a separate node for each pod. Write {"{}"} to turn
            that off.
          </p>
          <YamlEditor
            label="Topology spread constraints"
            schema={fullSchemas.topologySpreadConstraints}
            rows={6}
            defaultValue={draft.topologySpreadConstraints}
            onChange={(value) =>
              set({
                topologySpreadConstraints:
                  value as ECKSettingsDraft["topologySpreadConstraints"],
              })
            }
            onErrors={errorsOf("topologySpreadConstraints")}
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
              checked={draft.serviceMonitorEnabled === true}
              onCheckedChange={(checked) =>
                set({ serviceMonitorEnabled: checked === true })
              }
            />
            Deploy the exporter and create a ServiceMonitor
          </label>
          <KeyValueEditor
            label="ServiceMonitor labels"
            format="label"
            defaultValue={draft.serviceMonitorLabels}
            onChange={(serviceMonitorLabels) => set({ serviceMonitorLabels })}
            onErrors={errorsOf("serviceMonitorLabels")}
          />
          <KeyValueEditor
            label="ServiceMonitor annotations"
            format="annotation"
            defaultValue={draft.serviceMonitorAnnotations}
            onChange={(serviceMonitorAnnotations) =>
              set({ serviceMonitorAnnotations })
            }
            onErrors={errorsOf("serviceMonitorAnnotations")}
          />
          <TextField
            label="Exporter image"
            value={draft.exporterImage}
            mono
            hint="Empty uses the image that the operator ships. The editor does not change the resources of the exporter."
            onChange={(exporterImage) => set({ exporterImage })}
          />
        </EditorSection>
        <EditorSection title="Environment">
          <p className="text-sm text-muted">
            Each ConfigMap and Secret that a variable reads must exist in the
            namespace of each server of these classes.
          </p>
          <YamlEditor
            label="Extra environment variables"
            schema={EXTRA_ENV_SCHEMA}
            rows={6}
            defaultValue={draft.extraEnv}
            onChange={(value) =>
              set({ extraEnv: value as ECKSettingsDraft["extraEnv"] })
            }
            onErrors={errorsOf("extraEnv")}
          />
          <YamlEditor
            label="Extra environment sources"
            schema={fullSchemas.extraEnvFrom}
            rows={6}
            defaultValue={draft.extraEnvFrom}
            onChange={(value) =>
              set({ extraEnvFrom: value as ECKSettingsDraft["extraEnvFrom"] })
            }
            onErrors={errorsOf("extraEnvFrom")}
          />
        </EditorSection>
        <EditorSection title="Keystore">
          <p className="text-sm text-muted">
            ECK loads each Secret into the keystore of each node. Each Secret
            must exist in the namespace of each server of these classes. The
            operator adds the credentials of the backup storage itself.
          </p>
          <SecureSettingsEditor
            label="Keystore Secrets"
            rows={draft.secureSettings}
            errors={keystoreErrors}
            onChange={(secureSettings) => set({ secureSettings })}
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
            savedMessage={`The ${KIND} ${name} is saved.`}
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
              editor.review({
                change: eckUpdateChange(base, draft),
                kind: "save",
              })
            }
          />
        )
      )}
      {toast && (
        <div className="fixed right-4 bottom-4 z-20">
          <Toast result={toast} onDismiss={dismiss} />
        </div>
      )}
    </SettingsEditorFrame>
  );
}

/** ECKSettingsEditorLive is ECKSettingsEditor on the live sources, starting from initial. */
export function ECKSettingsEditorLive({
  name,
  initial,
  mode,
  actions,
}: {
  name: string;
  initial: ClassSnapshot<"search">;
  mode?: WriteMode;
  actions: SettingsActions;
}): ReactNode {
  const { errors, stale, ...sources } = useClassSources(
    SEARCH_CLASSES,
    initial,
  );
  return (
    <ECKSettingsEditor
      name={name}
      sources={sources}
      errors={errors}
      stale={stale}
      mode={mode}
      actions={actions}
    />
  );
}
