import type { Person } from "@/lib/auth/person";
import type { DiffLine } from "@/lib/diff";
import type { FieldPath, ManagerKind, OwnedStep } from "@/lib/merge";

export type { OwnedStep } from "@/lib/merge";

/** WriteMode is how the app saves: to the API, or as a commit in Git. */
export type WriteMode = "direct" | "git";

/** KubeObject is a Kubernetes object as plain JSON. */
export type KubeObject = {
  apiVersion: string;
  kind: string;
  metadata: {
    name: string;
    namespace?: string;
    resourceVersion?: string;
    [key: string]: unknown;
  };
  [key: string]: unknown;
};

/** ObjectRef names one object. namespace is unset for a cluster-scoped kind. */
export type ObjectRef = {
  apiVersion: string;
  kind: string;
  namespace?: string;
  name: string;
};

/** RefKey is "<kind>/<namespace>/<name>", with an empty namespace for a cluster-scoped kind. */
export type RefKey = `${string}/${string}/${string}`;

/**
 * Change is one save of a page: the objects to apply and the objects to
 * delete. preconditions holds the resourceVersion that the page read for
 * an object. A write of that object fails with Stale when the object
 * changed since. uids holds the UID that the page read for an object of
 * delete. Its delete fails with Stale when the live object has another
 * UID, so it never removes an object that was created again under the
 * same name. generations holds the metadata.generation that the page read
 * for an object of delete: the Git writer and runClaimDelete refuse its
 * delete with Stale when the live object has another one. create lists
 * objects of apply that must not exist yet. A write fails with Stale, and
 * changes no object of create, when one exists. force sends each apply of the change with the force option of
 * server-side apply. A change with directOnly goes to the API in Git mode
 * too.
 *
 * takeOver and remove are the choice of a review in direct mode: for an
 * applied object with a precondition, the fields of other field managers
 * that the save changes and takes over, and those that it clears and
 * removes. Each list must equal the fields that Preview.ownership offers
 * for the object at that resourceVersion. A listed field that a controller
 * of the operator owns fails with Conflict, any other difference with
 * Invalid. A change with a list has no force. The Git writer refuses a
 * change with a list and without directOnly.
 *
 * keep names, for an applied object, paths through maps only that the
 * page never sends. The review offers no field at or under such a path,
 * and no field above one that the live object holds, so a list that names
 * one does not equal the offered fields. The Git writer accepts keep.
 *
 * The preview of the direct writer applies an object of previewManagers as
 * the field manager that it maps to, unless it sends the object as a merge
 * patch. It sends an object of previewMergePatches as the JSON merge patch
 * of a client-side apply. An object whose live copy is missing or has no
 * last applied file that is a JSON object gets the server-side-apply dry
 * run. apply ignores both. For a change without directOnly, the Git writer
 * sets both.
 */
export type Change = {
  intent: string;
  apply: KubeObject[];
  delete?: ObjectRef[];
  preconditions?: Record<RefKey, string>;
  uids?: Record<RefKey, string>;
  generations?: Record<RefKey, number>;
  create?: RefKey[];
  force?: boolean;
  takeOver?: Record<RefKey, FieldPath[]>;
  remove?: Record<RefKey, FieldPath[]>;
  keep?: Record<RefKey, FieldPath[]>;
  directOnly?: boolean;
  previewManagers?: Record<RefKey, string>;
  previewMergePatches?: RefKey[];
};

/**
 * ApiErrorCode is why a write failed. Stale: the object changed or was
 * deleted since the page read it. Conflict: another field manager owns a
 * field. Invalid: the API server or the app refused the object. Forbidden:
 * the app may not write it. Unavailable: the API server did not answer,
 * does not serve the kind, or has no such namespace.
 */
export type ApiErrorCode =
  "Stale" | "Conflict" | "Invalid" | "Forbidden" | "Unavailable";

/**
 * ApiError is one refusal. path is the field path, without a leading dot,
 * when the answer names one. manager is the field manager of a Conflict.
 */
export type ApiError = {
  code: ApiErrorCode;
  message: string;
  path?: string;
  manager?: string;
  ref?: ObjectRef;
};

/** PreviewObject is one object of a preview. after is unset for a delete, before for a create. */
export type PreviewObject = {
  ref: ObjectRef;
  before?: KubeObject;
  after?: KubeObject;
  diff: DiffLine[];
};

/**
 * ForeignManager is a field manager other than the server-side apply of
 * the fleet manager. known is false for a manager of the kind other that
 * isKnownManager does not know.
 */
export type ForeignManager = {
  name: string;
  operation: string;
  kind: ManagerKind;
  known: boolean;
};

/**
 * ForeignField is a field that other field managers own. steps lead from
 * the root of the object to the field, as path names it.
 */
export type ForeignField = {
  path: FieldPath;
  steps: OwnedStep[];
  managers: ForeignManager[];
};

/**
 * ObjectOwnership holds the fields of other field managers that a save of
 * ref changes, and those that it leaves out while they own them.
 */
export type ObjectOwnership = {
  ref: ObjectRef;
  changed: ForeignField[];
  cleared: ForeignField[];
};

/**
 * Preview is the result of a dry run. An object with an error is not in
 * objects. ownership holds each updated object with a precondition that
 * has a changed or cleared field of another field manager, also when the
 * object has an error. The Git writer never sets it.
 *
 * blocked holds each updated object with a precondition that has a changed
 * or cleared field of another field manager and that only Conflict errors
 * stop, as a save that takes over its changed fields leaves it. The Git
 * writer sets it only for a change with directOnly. When no dry run
 * returned an object of blocked, the app computes that object without the
 * API server.
 */
export type Preview = {
  objects: PreviewObject[];
  errors: ApiError[];
  ownership?: ObjectOwnership[];
  blocked?: PreviewObject[];
};

/**
 * WriteResult is the result of a write. In Git mode, revisions maps each
 * pushed object to its revision hash, and paths maps it to its file in the
 * repository. deleted maps each deleted object to the file that the commit
 * removed. A deleted object is not in revisions or paths. createdNamespace
 * names the namespace of the object that failed, when that namespace was
 * missing as the write began and the write applied it before the object.
 * The namespace stays.
 */
export type WriteResult =
  | { ok: true; mode: "direct" }
  | {
      ok: true;
      mode: "git";
      commit: string;
      revisions: Record<RefKey, string>;
      paths: Record<RefKey, string>;
      deleted: Record<RefKey, string>;
    }
  | { ok: false; errors: ApiError[]; createdNamespace?: string };

/** Writer saves a Change of person. preview writes nothing. */
export interface Writer {
  mode: WriteMode;
  preview(change: Change): Promise<Preview>;
  apply(change: Change, person: Person): Promise<WriteResult>;
}
