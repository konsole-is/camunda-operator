"use client";

import { useState } from "react";
import { CHANGES_OFF } from "@/components/cluster/edit/cluster-edit";
import { ChangeBar } from "@/components/fleet/change-bar";
import { ChangeReview } from "@/components/fleet/change-review";
import { EnvEditor } from "@/components/fleet/env-editor";
import type { SecretRefs } from "@/components/fleet/secret-ref-picker";
import {
  secretRefsUnion,
  withSecretRefs,
} from "@/components/fleet/secret-refs-union";
import { Toast, useWriteToast } from "@/components/fleet/toast";
import { TypedConfirm } from "@/components/fleet/typed-confirm";
import { YamlEditor } from "@/components/fleet/yaml-editor";
import { EditorSection, TextField } from "@/components/setup/form-parts";
import type { EnvFromSource } from "@/components/setup/releases/env";
import { OTHER_SOURCE_REASON } from "@/components/setup/releases/env-scopes";
import { useSetupEditor } from "@/components/setup/use-setup-editor";
import { fullSchemaOf } from "@/lib/fields/schema";
import { deleteWaits, unreadKinds } from "@/lib/k8s/unread";
import { envOf, PROCESSES } from "@/lib/planes/release-processes";
import { equalJSON } from "@/lib/policy";
import { managementReleaseDeleteBlock, pendingDeleteBlock } from "@/lib/usage";
import { deleteChangeOf } from "@/lib/write/delete";
import type { WriteMode } from "@/lib/write/types";
import {
  draftErrors,
  draftOf,
  effectsOf,
  saveChange,
  withEnv,
  withPin,
  withVersion,
} from "./draft";
import {
  APP_LABELS,
  APPS,
  hrefOf,
  LIST_HREF,
  type ManagementActions,
  type ManagementData,
  type Release,
} from "./model";

export function ManagementSettings({
  data,
  name,
  secrets,
  mode,
  actions,
}: {
  data: ManagementData;
  name?: string;
  secrets: Readonly<Record<string, SecretRefs>>;
  mode?: WriteMode;
  actions: ManagementActions;
}) {
  const isNew = name === undefined;
  const live = data.releases.find((r) => r.metadata.name === name);
  const names = data.releases.map((r) => r.metadata.name ?? "");
  const [envErrors, setEnvErrors] = useState<
    Record<string, string | undefined>
  >({});
  const [writing, setWriting] = useState(false);
  const editor = useSetupEditor({
    live,
    isNew,
    listed: names,
    draftOf,
    listHref: LIST_HREF,
    hrefOf,
    onReset: () => setEnvErrors({}),
  });
  const { base, draft, locked, reviewing } = editor;
  const { toast, show, dismiss } = useWriteToast();
  const { spec } = draft;
  const setSpec = (update: (spec: Release["spec"]) => Release["spec"]) =>
    editor.setDraft((d) => ({ ...d, spec: update(d.spec) }));
  const union = secretRefsUnion(secrets);
  const refs = withSecretRefs(
    union.refs,
    PROCESSES.flatMap((p) =>
      (envOf(spec, p).extraEnv ?? []).flatMap((entry) => {
        const ref = entry.valueFrom?.secretKeyRef;
        return ref?.name ? [{ name: ref.name, keys: [ref.key] }] : [];
      }),
    ),
  );
  const errors = draftErrors(draft, isNew ? names : []);
  const blocked =
    Object.values(errors)[0] ?? Object.values(envErrors).find(Boolean);
  const before = draftOf(base);
  const count =
    ([...APPS, "images", "databaseServer"] as const).filter(
      (k) => !equalJSON(spec[k], before.spec[k]),
    ).length + Number(draft.name !== before.name);
  const unread = unreadKinds(data);
  const guard =
    managementReleaseDeleteBlock(name ?? "", data, unread) ??
    pendingDeleteBlock(deleteWaits(data));
  const deleting = reviewing?.kind === "delete";
  if (deleting && !writing && (guard || !live)) editor.cancel();
  const effects = effectsOf(draft, data);

  return (
    <div className="flex flex-col gap-5">
      {!mode && (
        <p role="alert" className="text-sm text-bad">
          {CHANGES_OFF}
        </p>
      )}
      {!isNew && !live && (
        <p role="alert">The management release is unavailable.</p>
      )}
      <fieldset
        {...editor.trackInput}
        disabled={!mode || locked || (!isNew && !live)}
        className="flex min-w-0 flex-col gap-4"
      >
        {isNew && (
          <TextField
            label="Management release name"
            value={draft.name}
            mono
            error={errors.name}
            onChange={(value) =>
              editor.setDraft((d) => ({ ...d, name: value }))
            }
          />
        )}
        <EditorSection title="Versions">
          <p className="text-sm text-muted">
            Identity is required. Set a version for each app that a plane uses.
            Leave disabled apps blank. For managed Keycloak, install a matching
            Keycloak Operator.
          </p>
          <div className="grid gap-4 md:grid-cols-2">
            {APPS.map((app) => (
              <TextField
                key={app}
                label={APP_LABELS[app] + " version"}
                value={spec[app]?.version ?? ""}
                error={errors[app]}
                mono
                onChange={(v) => setSpec((s) => withVersion(s, app, v))}
              />
            ))}
            <TextField
              label="PostgreSQL major"
              value={spec.databaseServer?.version ?? ""}
              error={errors.databaseServer}
              mono
              hint="The built-in server needs a major such as 17."
              onChange={(v) =>
                setSpec((s) => withVersion(s, "databaseServer", v))
              }
            />
          </div>
        </EditorSection>
        <EditorSection title="Images">
          <p className="text-sm text-muted">
            Enter the full image and tag or digest. A pin applies only when the
            effective version matches this release.
          </p>
          <div className="grid gap-4 md:grid-cols-2">
            {PROCESSES.map(({ image, label }) => (
              <TextField
                key={image}
                label={label + " image"}
                value={spec.images?.[image] ?? ""}
                mono
                error={errors["image." + image]}
                onChange={(v) => setSpec((s) => withPin(s, image, v))}
              />
            ))}
          </div>
        </EditorSection>
        <EditorSection title="Environment variables">
          <p className="text-sm text-muted">
            Each plane reads Secrets and ConfigMaps in its own namespace.
            Keycloak accepts literal values and Secret keys only.
          </p>
          {PROCESSES.map((process) => {
            const { image, label, app } = process;
            const env = envOf(spec, process);
            return (
              <div
                key={editor.generation + "-" + image}
                className="flex flex-col gap-2 border-t border-divider pt-3"
              >
                <EnvEditor
                  label={"Variables of " + label}
                  defaultValue={env.extraEnv}
                  secrets={refs}
                  missingIn={union.missingIn}
                  otherSourceReason={OTHER_SOURCE_REASON}
                  onChange={(extraEnv, listErrors) => {
                    setEnvErrors((current) => ({
                      ...current,
                      [image]: listErrors[0]?.message,
                    }));
                    setSpec((s) => withEnv(s, process, { extraEnv }));
                  }}
                />
                {app !== "keycloak" && (
                  <YamlEditor
                    label={"extraEnvFrom of " + label}
                    rows={3}
                    schema={fullSchemaOf("extraEnvFrom")}
                    defaultValue={env.extraEnvFrom}
                    onChange={(value, listErrors) => {
                      setEnvErrors((current) => ({
                        ...current,
                        [image + ".from"]: listErrors[0]?.message,
                      }));
                      if (!listErrors.length)
                        setSpec((s) =>
                          withEnv(s, process, {
                            extraEnvFrom: value as EnvFromSource[] | undefined,
                          }),
                        );
                    }}
                  />
                )}
              </div>
            );
          })}
        </EditorSection>
        {live && (
          <EditorSection title="Delete the management release">
            {guard ? (
              <p className="text-sm text-muted">{guard.reason}</p>
            ) : (
              <TypedConfirm
                name={draft.name}
                confirmLabel="Review the delete"
                onConfirm={() =>
                  editor.review({
                    kind: "delete",
                    change: deleteChangeOf(
                      [live],
                      `Delete management release ${draft.name}`,
                    ),
                  })
                }
              >
                No resource uses this management release.
              </TypedConfirm>
            )}
          </EditorSection>
        )}
      </fieldset>
      {!reviewing && !isNew && (
        <EditorSection title="Impact">
          <p className="text-sm text-muted">
            Saving changes all planes that follow this release. To move selected
            claims, use the Rollout tab on another release.
          </p>
          {effects.length > 0 ? (
            <ul className="flex flex-col gap-1 text-sm">
              {effects.map((line) => (
                <li key={line}>{line}</li>
              ))}
            </ul>
          ) : (
            <p>{unread.length ? "Usage is unknown." : "No users."}</p>
          )}
        </EditorSection>
      )}
      {reviewing && mode ? (
        <ChangeReview
          change={reviewing.change}
          mode={mode}
          diffLabel="Management release changes"
          effects={
            deleting
              ? [
                  `Delete ${name}.`,
                  ...(mode === "git"
                    ? [
                        "GitOps must prune the deleted release from the cluster.",
                      ]
                    : []),
                ]
              : effects
          }
          caution={
            unread.length
              ? `Usage data is incomplete for ${unread.join(", ")}.`
              : undefined
          }
          confirm={
            deleting
              ? { label: "Delete the management release", danger: true }
              : { label: isNew ? "Create" : "Save" }
          }
          savedMessage={
            deleting
              ? "Deleted the management release."
              : "Saved the management release."
          }
          preview={actions.previewChange}
          apply={actions.applyChange}
          show={(result, message) => {
            show(result, message);
            editor.written(result, draft.name);
          }}
          onCancel={editor.cancel}
          onWriting={setWriting}
        />
      ) : (
        mode &&
        !locked && (
          <ChangeBar
            count={count}
            blocked={blocked}
            onDiscard={editor.discard}
            onReview={() =>
              editor.review({ kind: "save", change: saveChange(draft, base) })
            }
          />
        )
      )}
      {toast && <Toast result={toast} onDismiss={dismiss} />}
    </div>
  );
}
