"use client";

import { CircleAlert } from "lucide-react";
import { type ReactNode, useMemo, useState } from "react";
import { CHANGES_OFF } from "@/components/cluster/edit/cluster-edit";
import { ChangeBar } from "@/components/fleet/change-bar";
import { ChangeReview } from "@/components/fleet/change-review";
import { NotRead, OldCopy } from "@/components/fleet/not-read";
import { StatusChip } from "@/components/fleet/status-chip";
import { Toast, useWriteToast } from "@/components/fleet/toast";
import { TypedConfirm } from "@/components/fleet/typed-confirm";
import { EditorSection } from "@/components/setup/form-parts";
import { useSetupEditor } from "@/components/setup/use-setup-editor";
import type { FleetEnvironmentConditionType } from "@/generated/conditions";
import type { Environment } from "@/generated/crds/environment";
import { environmentReady } from "@/lib/environments";
import { ENVIRONMENT_IN_USE_TEXT } from "@/lib/usage";
import {
  deleteWaits,
  PENDING_DELETE_TEXT,
  type ReadError,
  unreadKinds,
} from "@/lib/k8s/unread";
import { equalJSON } from "@/lib/policy";
import type { ValidationError } from "@/lib/schema";
import type {
  Change,
  Preview,
  WriteMode,
  WriteResult,
} from "@/lib/write/types";
import { BasicsSection } from "./basics-section";
import {
  createChange,
  deleteChange,
  draftErrors,
  draftOf,
  type EnvironmentDraft,
  specOf,
  updateChange,
} from "./draft";
import { Swatch } from "./environment-name";
import { environmentImpact, withoutKept } from "./impact";
import { ImpactLine, impactLines } from "./impact-line";
import { NamespaceCreationSection } from "./namespace-creation-section";
import { NamespacesSection } from "./namespaces-section";
import { ReferencesSection } from "./references-section";
import { labelledNamespaces } from "./rows";
import { OptionSettingsSection } from "./option-settings";
import { sectionGroups, unknownSections, withSectionPolicy } from "./sections";
import { SectionsTable } from "./sections-table";
import {
  optionSettings,
  settingErrors,
  unknownOptions,
  withoutOption,
} from "./settings";
import { UnknownNames } from "./unknown-names";
import {
  type EnvironmentSnapshot,
  type EnvironmentSources,
  useEnvironmentSources,
} from "./sources";
import { Radio } from "@/components/ui/radio";

const READY: FleetEnvironmentConditionType = "Ready";

/** EnvironmentActions are the writes of the editor: the server actions on the page, fakes in tests and stories. */
export type EnvironmentActions = {
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
  previewLabel: (change: Change) => Promise<Preview>;
  applyLabel: (change: Change) => Promise<WriteResult>;
};

/**
 * EnvironmentEditor edits the environment name of sources, or a new one
 * without name, with the form state of useSetupEditor. A save and a delete
 * each show a review with a dry run before the write. The delete is offered
 * only while the namespaces are read, their watch is fresh (deleteWaits),
 * and no namespace carries the label of the environment. Without mode the
 * form is disabled. While Environment is not read, the page says that the
 * environment can be old when the list has it, and shows no form and says
 * that it has no current list of Environment when the page has no copy of
 * it.
 */
export function EnvironmentEditor({
  sources,
  name,
  mode,
  actions,
}: {
  sources: EnvironmentSources & {
    errors: ReadError[];
    stale?: readonly string[];
    unfresh?: readonly string[];
  };
  name?: string;
  mode?: WriteMode;
  actions: EnvironmentActions;
}): ReactNode {
  const isNew = name === undefined;
  const live = isNew
    ? undefined
    : sources.environments.find((e) => e.metadata.name === name);
  const [labelErrors, setLabelErrors] = useState<ValidationError[]>([]);
  const [textErrors, setTextErrors] = useState<ValidationError[]>([]);
  const [labelReview, setLabelReview] = useState(false);
  const [writing, setWriting] = useState(false);
  const editor = useSetupEditor({
    live,
    isNew,
    listed: sources.environments.map((e) => e.metadata.name ?? ""),
    draftOf,
    listHref: LIST_HREF,
    hrefOf,
    onReset: () => {
      setLabelErrors([]);
      setTextErrors([]);
    },
  });
  const { base, draft, reviewing, locked, trackInput } = editor;
  const { toast, show, dismiss } = useWriteToast();

  const settings = optionSettings(
    sources.registrations,
    draft.spec,
    sources.sections,
  );
  const errors = [
    ...draftErrors(draft, {
      isNew,
      taken: sources.environments.map((e) => e.metadata.name ?? ""),
    }),
    ...settingErrors(settings, draft.spec),
  ];
  const count = changeCount(base, draft, isNew);
  const impact = useMemo(
    () => environmentImpact(base, draft, sources),
    [base, draft, sources],
  );
  const members = labelledNamespaces(name ?? "", sources.namespaces);
  const namespacesUnread =
    (sources.stale ?? []).includes("Namespace") ||
    sources.errors.some((e) => e.kind === "Namespace");
  const deleteWait = deleteWaits(sources, ["Namespace"]);
  const blocked =
    errors[0]?.message ??
    (labelErrors.length > 0
      ? "Correct the fixed labels of a new namespace."
      : textErrors.length > 0
        ? "Correct the text of the settings of the options."
        : undefined);
  const setSpec = (spec: EnvironmentDraft["spec"]) =>
    editor.setDraft((d) => ({ ...d, spec }));

  if (!isNew && !live && !base) {
    if (!unreadKinds(sources).includes("Environment")) {
      return (
        <p role="alert" className="text-sm text-bad">
          The environment {name} does not exist.
        </p>
      );
    }
    return (
      <div className="flex flex-col gap-6">
        <header>
          <h1 className="font-heading text-3xl font-bold tracking-[-0.02em] break-all">
            {name}
          </h1>
        </header>
        {sources.errors.map((e) => (
          <p key={e.kind} role="alert" className="text-sm text-bad">
            Could not read {e.kind}: {e.message}
          </p>
        ))}
        <NotRead kinds={["Environment"]} />
      </div>
    );
  }

  const ready = live && environmentReady(live);
  const condition = live?.status?.conditions?.find((c) => c.type === READY);
  const title = draft.spec.displayName || draft.name || "New environment";
  const deleting = reviewing?.kind === "delete";
  // A namespace can get the label, the namespaces can turn unreadable, or
  // another actor can delete the environment, after the delete review
  // opened. A delete that already runs cannot stop.
  if (
    deleting &&
    !writing &&
    (!live || members.length > 0 || namespacesUnread || deleteWait)
  )
    editor.cancel();

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-2">
        <div className="flex flex-wrap items-center gap-3">
          <Swatch color={draft.spec.color} />
          <h1 className="font-heading text-3xl font-bold tracking-[-0.02em]">
            {title}
          </h1>
          {condition && <StatusChip condition={condition} />}
        </div>
        {!isNew && title !== name && (
          <p className="font-mono text-sm text-muted">{name}</p>
        )}
      </header>
      {!mode && (
        <p role="alert" className="text-sm text-bad">
          {CHANGES_OFF}
        </p>
      )}
      {sources.errors.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}: {e.message}
        </p>
      ))}
      {ready && !ready.ready && (
        <div
          role="alert"
          className="flex gap-3 rounded-md border border-bad/40 bg-bad/10 p-3 text-sm text-text"
        >
          <CircleAlert
            aria-hidden
            className="mt-0.5 size-4 shrink-0 text-bad"
          />
          <p>{ready.message}</p>
        </div>
      )}
      {!isNew && !live && (
        <p role="alert" className="text-sm text-bad">
          The environment {name} was deleted.
        </p>
      )}
      {live && unreadKinds(sources).includes("Environment") && (
        <OldCopy noun="environment" />
      )}
      <fieldset
        {...trackInput}
        disabled={locked || (!isNew && !live) || !mode}
        className="flex min-w-0 flex-col gap-4"
      >
        <BasicsSection
          draft={draft}
          isNew={isNew}
          errors={errors}
          onName={(n) => editor.setDraft((d) => ({ ...d, name: n }))}
          onSpec={setSpec}
        />
        <EditorSection title="Namespaces">
          <NamespacesSection
            environment={name ?? ""}
            isNew={isNew}
            sources={sources}
            mode={mode}
            actions={actions}
            show={show}
            onReview={setLabelReview}
          />
          <NamespaceCreationSection
            key={editor.generation}
            value={draft.spec.namespaceCreation}
            errors={errors}
            onChange={(namespaceCreation, rowErrors) => {
              setSpec({ ...draft.spec, namespaceCreation });
              setLabelErrors(rowErrors);
            }}
          />
        </EditorSection>
        <ReferencesSection
          spec={draft.spec}
          sources={sources}
          errors={errors}
          onSpec={setSpec}
        />
        <EditorSection title="When a claim is deleted">
          <DeletionPolicyField
            value={draft.spec.deletionPolicy ?? "Delete"}
            onChange={(deletionPolicy) =>
              setSpec({ ...draft.spec, deletionPolicy })
            }
          />
        </EditorSection>
        <EditorSection title="Sections">
          <UnknownNames
            label="Sections that do not exist"
            text="The environment names sections that do not exist. Remove them, so the environment can be ready."
            names={unknownSections(sources.sections, draft.spec)}
            onRemove={(section) =>
              setSpec(
                withSectionPolicy(draft.spec, section, {
                  required: false,
                  allowed: [],
                }),
              )
            }
          />
          <SectionsTable
            groups={sectionGroups(
              sources.sections,
              sources.registrations,
              draft.spec,
            )}
            errors={errors}
            onPolicy={(section, policy) =>
              setSpec(withSectionPolicy(draft.spec, section, policy))
            }
          />
        </EditorSection>
        <EditorSection title="Settings of the options">
          <UnknownNames
            label="Settings of options that do not exist"
            text="The environment has settings for options that do not exist. Remove them, so the environment can be ready."
            names={unknownOptions(sources.registrations, draft.spec)}
            onRemove={(registration) =>
              setSpec(withoutOption(draft.spec, registration))
            }
          />
          <OptionSettingsSection
            key={editor.generation}
            settings={settings}
            sources={sources}
            environment={{
              apiVersion: "fleet.camunda.io/v1alpha1",
              kind: "Environment",
              metadata: { name: draft.name },
              spec: draft.spec,
            }}
            errors={errors}
            onSpec={setSpec}
            onTextErrors={setTextErrors}
          />
        </EditorSection>
        {!isNew && live && (
          <EditorSection title="Delete the environment">
            {labelReview ? (
              <p className="text-sm text-muted">
                Delete is possible when the review of the namespace is closed.
              </p>
            ) : namespacesUnread ? (
              <p className="text-sm text-muted">
                Delete is possible when the fleet manager can read the
                namespaces.
              </p>
            ) : members.length > 0 ? (
              <p className="text-sm text-muted">{ENVIRONMENT_IN_USE_TEXT}</p>
            ) : deleteWait ? (
              <p className="text-sm text-muted">{PENDING_DELETE_TEXT}</p>
            ) : (
              <TypedConfirm
                name={name ?? ""}
                confirmLabel="Review the delete"
                onConfirm={() =>
                  editor.review({ change: deleteChange(live), kind: "delete" })
                }
              >
                Claims cannot pick this environment any more. No namespace
                carries its label.
              </TypedConfirm>
            )}
          </EditorSection>
        )}
      </fieldset>
      {reviewing && mode ? (
        <section
          aria-label={deleting ? "Review the delete" : "Review the environment"}
          className="rounded-md border border-border bg-panel p-5"
        >
          <ChangeReview
            change={reviewing.change}
            mode={mode}
            diffLabel="Changes to the environment"
            effects={
              deleting
                ? [
                    `The environment ${name} is deleted.`,
                    ...(mode === "git"
                      ? [
                          "In Git mode the delete is a commit that removes the file of the environment. GitOps must prune the Environment to delete it from the cluster.",
                        ]
                      : []),
                  ]
                : (preview) =>
                    impactLines(
                      withoutKept(impact, keptSpec(preview, draft.name)),
                    )
            }
            confirm={
              deleting
                ? {
                    label: "Delete the environment",
                    gitLabel: "Push the delete to Git",
                    danger: true,
                  }
                : { label: "Save" }
            }
            savedMessage={
              deleting
                ? `The environment ${name} is deleted.`
                : `The environment ${draft.name} is saved.`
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
        </section>
      ) : (
        count > 0 &&
        !locked && (
          <div className="flex flex-col gap-3">
            <ImpactLine impact={impact} />
            <ChangeBar
              count={count}
              blocked={blocked}
              onDiscard={editor.discard}
              onReview={() => {
                const change = isNew
                  ? createChange(draft)
                  : base && updateChange(base, draft);
                if (change) editor.review({ change, kind: "save" });
              }}
            />
          </div>
        )
      )}
      {toast && (
        <div className="fixed right-4 bottom-4 z-20">
          <Toast result={toast} onDismiss={dismiss} />
        </div>
      )}
    </div>
  );
}

const LIST_HREF = "/setup/environments";

function hrefOf(name: string): string {
  return `${LIST_HREF}/${encodeURIComponent(name)}`;
}

// keptSpec returns the spec of the environment name in the dry run of a
// save, the spec as the server keeps it.
function keptSpec(
  preview: Preview,
  name: string,
): Environment["spec"] | undefined {
  const after = preview.objects.find(
    (o) => o.ref.kind === "Environment" && o.ref.name === name,
  )?.after;
  return after?.spec as Environment["spec"] | undefined;
}

/** EnvironmentEditorLive is EnvironmentEditor on the live sources. */
export function EnvironmentEditorLive({
  initial,
  name,
  mode,
  actions,
}: {
  initial: EnvironmentSnapshot;
  name?: string;
  mode?: WriteMode;
  actions: EnvironmentActions;
}) {
  const sources = useEnvironmentSources(initial);
  return (
    <EnvironmentEditor
      sources={sources}
      name={name}
      mode={mode}
      actions={actions}
    />
  );
}

const POLICIES = [
  ["Delete", "Delete the resources of the claim"],
  ["Orphan", "Keep the resources of the claim"],
] as const;

function DeletionPolicyField({
  value,
  onChange,
}: {
  value: "Delete" | "Orphan";
  onChange: (value: "Delete" | "Orphan") => void;
}) {
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1 text-sm text-muted">
        This is the default for new claims.
      </legend>
      {POLICIES.map(([policy, text]) => (
        <label key={policy} className="flex min-h-6 items-center gap-2 text-sm">
          <Radio
            name="deletion-policy"
            checked={value === policy}
            onChange={() => onChange(policy)}
          />
          {text}
        </label>
      ))}
    </fieldset>
  );
}

// changeCount counts the top-level fields of the spec that the draft
// changes, and the name of a new environment.
function changeCount(
  base: Environment | undefined,
  draft: EnvironmentDraft,
  isNew: boolean,
): number {
  const before = specOf(draftOf(base)) as Record<string, unknown>;
  const after = specOf(draft) as Record<string, unknown>;
  const keys = new Set([...Object.keys(before), ...Object.keys(after)]);
  const changed = [...keys].filter((k) => !equalJSON(before[k], after[k]));
  return changed.length + (isNew && draft.name !== "" ? 1 : 0);
}
