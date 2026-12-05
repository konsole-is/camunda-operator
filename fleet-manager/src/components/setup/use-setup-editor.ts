"use client";

import { useRouter } from "next/navigation";
import { type RefCallback, useCallback, useEffect, useState } from "react";
import { REVISION_ANNOTATION } from "@/lib/labels";
import { equalJSON } from "@/lib/policy";
import { refKey } from "@/lib/write/refs";
import type { Change, WriteResult } from "@/lib/write/types";

/** SetupObject is the part of an object that useSetupEditor reads. namespace is unset for a cluster-scoped kind. */
export type SetupObject = {
  kind: string;
  metadata: {
    name?: string;
    namespace?: string;
    resourceVersion?: string;
    annotations?: Record<string, string>;
  };
};

/** SetupReview is the change under review, a save or a delete. */
export type SetupReview = { change: Change; kind: "save" | "delete" };

/**
 * useSetupEditor holds the form state of the editor of one object of a
 * Setup page, cluster-scoped or namespaced. live is the object of the live list, undefined
 * for a new object and until the list shows it. base is the copy that the
 * draft started from, so a save of a stale draft fails with Stale. Until
 * setDraft runs or the element of trackInput gets input after the last
 * reset of the draft, and while the form is not locked, base follows a live
 * copy that has another resourceVersion. Put trackInput on the element that
 * holds the controls. Such a follow resets the draft only when draftOf(live)
 * differs from the draft. The form
 * is locked while a change is under review and after an ok write: after a
 * save until the list shows the saved copy, in Git mode the pushed revision
 * or another one that replaced it;
 * after a create until the page moves to hrefOf of the new name and
 * namespace, once the list shows it. written looks up the pushed revision
 * of the object in the namespace that it gets, else in the namespace of
 * base. An ok delete moves the page to listHref. onReset runs on
 * each reset of the draft, and generation changes with it.
 */
export function useSetupEditor<T extends SetupObject, D>({
  live,
  isNew,
  listed,
  draftOf,
  listHref,
  hrefOf,
  onReset,
}: {
  live: T | undefined;
  isNew: boolean;
  /** listed are the names of the live list. */
  listed: readonly string[];
  draftOf: (object: T | undefined) => D;
  listHref: string;
  hrefOf: (name: string, namespace?: string) => string;
  onReset?: () => void;
}): {
  base: T | undefined;
  draft: D;
  setDraft: (update: (draft: D) => D) => void;
  trackInput: RefCallback<HTMLElement>;
  generation: number;
  reviewing: SetupReview | undefined;
  locked: boolean;
  review: (review: SetupReview) => void;
  cancel: () => void;
  discard: () => void;
  written: (result: WriteResult, name: string, namespace?: string) => void;
} {
  const router = useRouter();
  const [base, setBase] = useState<T | undefined>(live);
  const [draft, setDraftState] = useState<D>(() => draftOf(live));
  const [generation, setGeneration] = useState(0);
  const [reviewing, setReviewing] = useState<SetupReview>();
  const [waiting, setWaiting] = useState<
    { revision: string; before?: string } | "save"
  >();
  const [created, setCreated] = useState<{
    name: string;
    namespace?: string;
  }>();
  const [deleted, setDeleted] = useState(false);

  // touched is true after any change of the draft or input in the form since
  // the last reset, also one that left the draft as it was.
  const [touched, setTouched] = useState(false);
  const trackInput = useCallback((node: HTMLElement | null) => {
    if (!node) return;
    const touch = () => setTouched(true);
    node.addEventListener("input", touch, true);
    node.addEventListener("change", touch, true);
    return () => {
      node.removeEventListener("input", touch, true);
      node.removeEventListener("change", touch, true);
    };
  }, []);

  const reset = (to: T | undefined) => {
    setBase(to);
    setDraftState(draftOf(to));
    setGeneration((g) => g + 1);
    setReviewing(undefined);
    setWaiting(undefined);
    setTouched(false);
    onReset?.();
  };
  // The first list can miss the object that the page found by name.
  if (!isNew && live && !base) reset(live);
  const locked =
    reviewing !== undefined ||
    waiting !== undefined ||
    created !== undefined ||
    deleted;
  // The first list can also be an old copy that the cache kept from an
  // earlier page.
  if (
    !isNew &&
    live &&
    base &&
    !locked &&
    !touched &&
    live.metadata.resourceVersion !== base.metadata.resourceVersion
  ) {
    if (equalJSON(draftOf(live), draft)) setBase(live);
    else reset(live);
  }
  const liveRevision = live?.metadata.annotations?.[REVISION_ANNOTATION];
  if (
    typeof waiting === "object" &&
    (liveRevision === waiting.revision || liveRevision !== waiting.before)
  )
    reset(live);
  if (
    waiting === "save" &&
    live &&
    live.metadata.resourceVersion !== base?.metadata.resourceVersion
  )
    reset(live);

  const createdShown = created !== undefined && listed.includes(created.name);
  useEffect(() => {
    if (createdShown) router.push(hrefOf(created.name, created.namespace));
  }, [createdShown, created, hrefOf, router]);
  useEffect(() => {
    if (deleted) router.push(listHref);
  }, [deleted, listHref, router]);

  return {
    base,
    draft,
    setDraft: (update) => {
      setTouched(true);
      setDraftState(update);
    },
    trackInput,
    generation,
    reviewing,
    locked,
    review: setReviewing,
    cancel: () => setReviewing(undefined),
    discard: () => reset(live),
    written: (result, name, namespace) => {
      const kind = reviewing?.kind;
      setReviewing(undefined);
      if (!result.ok) return;
      if (kind === "delete") setDeleted(true);
      else if (isNew) setCreated({ name, namespace });
      else {
        const revision =
          result.mode === "git"
            ? result.revisions[
                refKey({
                  kind: base?.kind ?? "",
                  namespace: namespace ?? base?.metadata.namespace,
                  name,
                })
              ]
            : undefined;
        const before = base?.metadata.annotations?.[REVISION_ANNOTATION];
        setWaiting(revision ? { revision, before } : "save");
      }
    },
  };
}
