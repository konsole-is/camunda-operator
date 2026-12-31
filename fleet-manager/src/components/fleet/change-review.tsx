"use client";

import { CircleAlert } from "lucide-react";
import { type ReactNode, useEffect, useMemo, useRef, useState } from "react";
import {
  failedPreview,
  failedWrite,
  useSessionRenewals,
} from "@/lib/auth/browser-session";
import { byCodeUnit, equalJSON, isObject } from "@/lib/policy";
import { withTakeOver } from "@/lib/write/ownership";
import { refKey, refOf } from "@/lib/write/refs";
import type {
  ApiError,
  Change,
  KubeObject,
  ObjectOwnership,
  Preview,
  PreviewObject,
  WriteMode,
  WriteResult,
} from "@/lib/write/types";
import type { ReviewConfirm } from "./claim-review";
import { DiffView } from "./diff-view";
import { ReviewPanel } from "./review-panel";
import {
  TakeOverChoice,
  takeOverOpen,
  withoutTakeOverConflicts,
} from "./take-over-choice";

/**
 * ChangeReview previews change once for each change object, and again after
 * a new sign-in, and shows the diff of each object of the preview, also of
 * each object that a field of another tool stops, the first under diffLabel,
 * with the effects and the caution. The confirm stays disabled until the
 * preview is clean and writes something, and while hold is set.
 *
 * In direct mode, unless offerTakeOver is false, it asks in TakeOverChoice
 * before the save takes over a field of another tool. The choice starts off
 * for each new change and after a new sign-in. While it is on, preview and
 * apply get the change of withTakeOver. Set offerTakeOver to false when
 * apply refuses takeOver and remove. Set otherWrite when preview gives the
 * ownership of a write other than change, such as the policy write before
 * the delete of a claim. apply then also gets the ownership that the choice
 * takes over, which is empty without the choice. While the choice is on,
 * preview gets that ownership too.
 *
 * A confirm writes once, and Back is hidden while it runs. An ok write goes
 * to show with savedMessage, then onWritten. A refused write shows its
 * errors and keeps the confirm off, unless the API server did not answer or
 * the session ended. onWriting gets true when the write starts and false
 * when it settles.
 */
export function ChangeReview({
  change,
  mode,
  diffLabel,
  effects,
  caution,
  confirm: confirmProps,
  hold = false,
  offerTakeOver = true,
  otherWrite = false,
  savedMessage,
  preview,
  apply,
  show,
  onWritten,
  onCancel,
  onWriting,
}: {
  change: Change;
  mode: WriteMode;
  diffLabel: string;
  /** effects are the lines of the effects, or a function of the preview that gives them once the preview is in. */
  effects: ReactNode[] | ((preview: Preview) => ReactNode[]);
  caution?: ReactNode;
  confirm: ReviewConfirm;
  hold?: boolean;
  offerTakeOver?: boolean;
  otherWrite?: boolean;
  savedMessage: string;
  preview: (
    change: Change,
    taken?: readonly ObjectOwnership[],
  ) => Promise<Preview>;
  apply: (
    change: Change,
    taken?: readonly ObjectOwnership[],
  ) => Promise<WriteResult>;
  show: (result: WriteResult, message: string) => void;
  onWritten?: () => void;
  onCancel?: () => void;
  onWriting?: (writing: boolean) => void;
}): ReactNode {
  const [previewed, setPreviewed] = useState<Previewed>();
  const [takenPreview, setTakenPreview] = useState<Previewed>();
  const [choice, setChoice] = useState<{
    change: Change;
    renewals: number;
    chosen: boolean;
  }>();
  const [refused, setRefused] = useState<{
    change: Change;
    errors: ApiError[];
  }>();
  const [writing, setWriting] = useState(false);
  // A second click arrives before React disables the button.
  const writingNow = useRef(false);
  const renewals = useSessionRenewals();
  const previewRef = useRef(preview);
  useEffect(() => {
    previewRef.current = preview;
  });

  const given = resultOf(previewed, change, renewals);
  const choosing = mode === "direct" && offerTakeOver;
  const ownership = useMemo(
    () => (choosing ? (given?.ownership ?? []) : []),
    [choosing, given],
  );
  const chosen =
    choice?.change === change && choice.renewals === renewals && choice.chosen;
  const effective = useMemo(
    () => (chosen ? withTakeOver(change, ownership) : change),
    [chosen, change, ownership],
  );

  // withTakeOver gives change itself when the ownership belongs to another
  // write.
  const retaken = effective !== change || (otherWrite && chosen);

  useEffect(
    () => previewOnce(previewRef, change, renewals, setPreviewed),
    [change, renewals],
  );
  useEffect(() => {
    if (!retaken) return;
    return previewOnce(
      previewRef,
      effective,
      renewals,
      setTakenPreview,
      otherWrite ? ownership : undefined,
    );
  }, [retaken, effective, otherWrite, ownership, renewals]);

  const checked = !retaken
    ? given
    : resultOf(takenPreview, effective, renewals);
  const previewErrors = !retaken
    ? withoutTakeOverConflicts(checked?.errors ?? [], ownership)
    : (checked?.errors ?? []);
  const writeErrors = refused?.change === change ? refused.errors : [];
  const shown = useMemo(() => inOrderOf(change, checked), [change, checked]);
  const changesNothing =
    checked !== undefined &&
    previewErrors.length === 0 &&
    shown.length > 0 &&
    shown.every((o) => o.diff.every((line) => line.op === "same"));
  const blocked =
    hold ||
    !checked ||
    previewErrors.length > 0 ||
    changesNothing ||
    takeOverOpen(ownership, chosen) ||
    writeErrors.some((e) => e.code !== "Unavailable");
  const alerts = [...previewErrors, ...writeErrors].map(textOf);
  const kept = choosing
    ? []
    : shown.flatMap((object) => {
        const sent = change.apply.find(
          (o) =>
            o.kind === object.ref.kind &&
            o.metadata.name === object.ref.name &&
            o.metadata.namespace === object.ref.namespace,
        );
        return sent ? keptPaths(sent, object.after) : [];
      });
  const [first, ...others] = shown;

  async function confirm() {
    if (writingNow.current || blocked) return;
    writingNow.current = true;
    setWriting(true);
    onWriting?.(true);
    try {
      const written = otherWrite
        ? apply(effective, chosen ? ownership : [])
        : apply(effective);
      const result = await written.catch(failedWrite);
      if (result.ok) {
        show(result, savedMessage);
        onWritten?.();
        return;
      }
      setRefused({ change, errors: result.errors });
    } finally {
      writingNow.current = false;
      setWriting(false);
      onWriting?.(false);
    }
  }

  return (
    <ReviewPanel
      lines={first?.diff ?? []}
      diffLabel={diffLabel}
      details={others.map((object) => (
        <DiffView
          key={`${object.ref.kind}/${object.ref.namespace ?? ""}/${object.ref.name}`}
          label={`Changes to ${object.ref.kind} ${object.ref.name}`}
          lines={object.diff}
        />
      ))}
      effects={
        typeof effects === "function"
          ? checked
            ? effects(checked)
            : []
          : effects
      }
      caution={caution}
      notices={
        <>
          {!checked && (
            <p role="status" className="text-sm text-muted">
              Checking the change with the API server.
            </p>
          )}
          {changesNothing && (
            <p className="text-sm text-muted">The change writes nothing.</p>
          )}
          {ownership.length > 0 && (
            <TakeOverChoice
              ownership={ownership}
              chosen={chosen}
              onChoose={(next) => {
                // With otherWrite the preview of the choice has the key of
                // change, so a new choice must not find the one before.
                if (!next) setTakenPreview(undefined);
                setChoice({ change, renewals, chosen: next });
              }}
              taken={retaken ? checked : undefined}
            />
          )}
          {kept.length > 0 && (
            <div role="note" aria-label="Kept fields">
              <ul className="flex flex-col gap-1 text-sm text-text-2">
                {kept.map((path) => (
                  <li key={path}>{path} stays, because another tool set it.</li>
                ))}
              </ul>
            </div>
          )}
          {alerts.length > 0 && (
            <div
              role="alert"
              className="flex gap-3 rounded-md border border-bad/40 bg-bad/10 p-3 text-sm text-text"
            >
              <CircleAlert
                aria-hidden
                className="mt-0.5 size-4 shrink-0 text-bad"
              />
              <ul className="flex flex-col gap-1">
                {alerts.map((text, i) => (
                  <li key={i}>{text}</li>
                ))}
              </ul>
            </div>
          )}
        </>
      }
      mode={mode}
      confirmLabel={confirmProps.label ?? "Save"}
      gitConfirmLabel={confirmProps.gitLabel}
      danger={confirmProps.danger}
      typed={confirmProps.typed}
      pending={writing || blocked}
      onConfirm={confirm}
      onCancel={writing ? undefined : onCancel}
    />
  );
}

/**
 * keptPaths returns the path of each field under spec that after holds and
 * applied does not, in code-unit order, as "spec.sections.backup-storage",
 * and the path of each list in which after keeps a member that applied
 * leaves out.
 * Another field manager owns such a field, so the save keeps it. A field
 * whose parent applied also leaves out is named once, by the parent.
 */
export function keptPaths(
  applied: KubeObject,
  after: KubeObject | undefined,
): string[] {
  if (!after) return [];
  return missingIn(applied.spec, after.spec, "spec").sort(byCodeUnit);
}

function missingIn(sent: unknown, kept: unknown, path: string): string[] {
  if (Array.isArray(kept)) {
    const members = Array.isArray(sent) ? sent : [];
    return kept.some((item) => !members.some((m) => equalJSON(m, item)))
      ? [path]
      : [];
  }
  if (!isObject(kept)) return [];
  const object = isObject(sent) ? sent : {};
  return Object.entries(kept).flatMap(([key, value]) =>
    Object.hasOwn(object, key)
      ? missingIn(object[key], value, `${path}.${key}`)
      : [`${path}.${key}`],
  );
}

type Previewed = { change: Change; renewals: number; result: Preview };

// resultOf returns the result of a preview of change that started after the
// last sign-in.
function resultOf(
  previewed: Previewed | undefined,
  change: Change,
  renewals: number,
): Preview | undefined {
  return previewed?.change === change && previewed.renewals === renewals
    ? previewed.result
    : undefined;
}

// previewOnce previews change and hands the result to set, unless the
// returned cleanup ran first.
function previewOnce(
  previewRef: {
    current: (
      change: Change,
      taken?: readonly ObjectOwnership[],
    ) => Promise<Preview>;
  },
  change: Change,
  renewals: number,
  set: (previewed: Previewed) => void,
  taken?: readonly ObjectOwnership[],
): () => void {
  let current = true;
  (taken ? previewRef.current(change, taken) : previewRef.current(change))
    .catch(failedPreview)
    .then((result) => {
      if (current) set({ change, renewals, result });
    });
  return () => {
    current = false;
  };
}

// inOrderOf returns the objects of preview, each blocked object before the
// first object that comes after it in the apply list of change.
function inOrderOf(
  change: Change,
  preview: Preview | undefined,
): PreviewObject[] {
  const order = change.apply.map((o) => refKey(refOf(o)));
  const rank = (object: PreviewObject) => {
    const index = order.indexOf(refKey(object.ref));
    return index < 0 ? order.length : index;
  };
  const shown = [...(preview?.objects ?? [])];
  for (const object of preview?.blocked ?? []) {
    const at = shown.findIndex((o) => rank(o) > rank(object));
    shown.splice(at < 0 ? shown.length : at, 0, object);
  }
  return shown;
}

function textOf(error: ApiError): string {
  return error.path ? `${error.path}: ${error.message}` : error.message;
}
