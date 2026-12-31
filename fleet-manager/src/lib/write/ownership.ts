import { EMPTY_MAP_IS_VALUE } from "@/lib/fields/empty-map";
import { LAST_APPLIED_ANNOTATION } from "@/lib/labels";
import {
  APP_FIELD_MANAGER,
  type FieldOwner,
  type FieldPath,
  type ManagedObject,
  type OwnedStep,
  type OwnerTree,
  isKnownManager,
  isOwnEntry,
  itemOwners,
  managerKind,
  ownerTree,
  stepOf,
  stepPath,
} from "@/lib/merge";
import { equalJSON } from "@/lib/policy/json";
import { refKey, refOf } from "./refs";
import type {
  ApiError,
  Change,
  ForeignField,
  ForeignManager,
  KubeObject,
  ObjectOwnership,
  ObjectRef,
  RefKey,
} from "./types";

type JsonMap = Record<string, unknown>;

const PARTIAL_SAVE = "The fleet manager saved the ";

/**
 * partialSaveMessage is the message of an error of a save that updated ref
 * and did not record the fields of the fleet manager. message is the error
 * of that step.
 */
export function partialSaveMessage(ref: ObjectRef, message: string): string {
  return `${PARTIAL_SAVE}${ref.kind} ${ref.name}, but did not record its fields. The next save of the ${ref.kind} records them. ${message}`;
}

/** isPartialSave reports whether error has a message of partialSaveMessage. */
export function isPartialSave(error: ApiError): boolean {
  return error.message.startsWith(PARTIAL_SAVE);
}

/**
 * foreignFields returns the fields of spec, metadata.labels, and
 * metadata.annotations of live that a server-side apply of applied by the
 * fleet manager changes or clears while another field manager owns them.
 * Every managedFields entry other than an entry of the fleet manager is
 * another manager. An entry of a subresource is not another manager.
 *
 * changed holds each field that applied sets to another value than live.
 * The apply fails on such a field unless it forces. cleared holds the
 * topmost field that live holds and applied leaves out, under a field
 * that applied holds, with every other manager of it or of a field below
 * it. The apply keeps such a field. keep names paths through maps only.
 * No field at or under one is in either list, and no field above one that
 * live holds. In place of such a cleared field, cleared holds the topmost
 * fields under it that hold no path of keep. The annotation
 * LAST_APPLIED_ANNOTATION is in neither list. The fields are in the
 * code-unit order of their paths, and the managers of a field by name.
 */
export function foreignFields(
  live: KubeObject,
  applied: KubeObject,
  keep: readonly FieldPath[] = [],
): { changed: ForeignField[]; cleared: ForeignField[] } {
  const tree = ownerTree(
    live as ManagedObject,
    (entry) => !entry.subresource && !isOwnEntry(entry),
  );
  const changed: ForeignField[] = [];
  const cleared: ForeignField[] = [];
  walkApplied(tree, live, applied, keep, {
    leftOut: (node, path, steps) => {
      const owners = ownersBelow(node);
      if (owners.length > 0)
        cleared.push({ path, steps, managers: foreignManagers(owners, live) });
    },
    changed: (node, path, steps) =>
      changed.push({
        path,
        steps,
        managers: foreignManagers(node.whole, live),
      }),
  });
  return { changed: byPath(changed), cleared: byPath(cleared) };
}

/**
 * prunedFields returns the topmost fields of spec, metadata.labels, and
 * metadata.annotations that live holds and applied leaves out, and that
 * only entries of the fleet manager own, at them and below: the fields
 * that the fleet manager set and the change drops. Under a left-out field
 * that another manager also owns, it names such fields below it. keep is as in
 * foreignFields. The fields are in the code-unit order of their paths.
 */
export function prunedFields(
  live: KubeObject,
  applied: KubeObject,
  keep: readonly FieldPath[] = [],
): ForeignField[] {
  const tree = ownerTree(live as ManagedObject, (entry) => !entry.subresource);
  const pruned: ForeignField[] = [];
  walkApplied(tree, live, applied, keep, {
    leftOut: (node, path, steps) => {
      const owners = ownersBelow(node);
      if (owners.length === 0) return false;
      if (owners.every((o) => o.manager === APP_FIELD_MANAGER)) {
        pruned.push({ path, steps, managers: foreignManagers(owners, live) });
        return false;
      }
      return node.whole.length === 0;
    },
  });
  return byPath(pruned);
}

/**
 * removedFields returns each topmost field of spec, metadata.labels, and
 * metadata.annotations that before holds and after does not hold, and that
 * an entry of before other than an entry of the fleet manager or of a
 * subresource owns, at it or below, with each such manager.
 * LAST_APPLIED_ANNOTATION is never named. The fields are in the code-unit
 * order of their paths.
 */
export function removedFields(
  before: KubeObject,
  after: KubeObject,
): ForeignField[] {
  return foreignFields(before, after).cleared;
}

// walkApplied walks the fields of spec, metadata.labels, and
// metadata.annotations of live that tree has a node for, against applied.
// leftOut gets each topmost field that applied leaves out, and changed each
// field that a node of tree owns whole and that applied sets to another
// value. Neither gets a field at, under, or holding a path of keep, which
// names paths through maps only. In place of a left-out field that holds a
// kept path, leftOut gets the topmost fields under it that hold none. When
// leftOut returns true, the walk goes on below that field as left out.
function walkApplied(
  tree: OwnerTree,
  live: KubeObject,
  applied: KubeObject,
  keep: readonly FieldPath[],
  on: {
    leftOut: (
      node: OwnerTree,
      path: FieldPath,
      steps: OwnedStep[],
    ) => boolean | void;
    changed?: (node: OwnerTree, path: FieldPath, steps: OwnedStep[]) => void;
  },
): void {
  const keeps = new Set(keep);

  const visit = (
    node: OwnerTree,
    before: unknown,
    after: unknown,
    path: FieldPath,
    steps: OwnedStep[],
    kept: boolean,
  ): void => {
    if (keeps.has(path)) kept = true;
    if (after === undefined) {
      if (kept) return;
      if (holdsKept(before, path)) {
        visitChildren(node, before, {}, path, steps, false);
        return;
      }
      if (on.leftOut(node, path, steps))
        visitChildren(
          node,
          before,
          Array.isArray(before) ? [] : {},
          path,
          steps,
          false,
        );
      return;
    }
    if (node.whole.length > 0) {
      if (!equalJSON(before, after) && !kept && !holdsKept(before, path))
        on.changed?.(node, path, steps);
      return;
    }
    visitChildren(node, before, after, path, steps, kept);
  };

  const holdsKept = (value: unknown, path: FieldPath): boolean =>
    keeps.has(path) ||
    (isRecord(value) &&
      Object.entries(value).some(([key, inner]) =>
        holdsKept(inner, stepPath(path, { field: key })),
      ));

  const visitChildren = (
    node: OwnerTree,
    before: unknown,
    after: unknown,
    path: FieldPath,
    steps: OwnedStep[],
    kept: boolean,
    skip?: string,
  ): void => {
    if (Array.isArray(before)) {
      const items = Array.isArray(after) ? after : [];
      for (const item of before) {
        const found = itemOwners(node, item);
        if (found === undefined) continue;
        visit(
          found.owners,
          item,
          items.find(found.matches),
          stepPath(path, found.step),
          [...steps, found.step],
          kept,
        );
      }
      return;
    }
    if (!isRecord(before)) return;
    const fields = isRecord(after) ? after : {};
    for (const [key, value] of Object.entries(before)) {
      const below = node.children.get(`f:${key}`);
      if (below === undefined || key === skip) continue;
      const step = { field: key };
      visit(
        below,
        value,
        Object.hasOwn(fields, key) ? fields[key] : undefined,
        stepPath(path, step),
        [...steps, step],
        kept,
      );
    }
  };

  // The roots of the scope are containers: their own "." owner is not a
  // field to take over.
  const spec = tree.children.get("f:spec");
  if (spec !== undefined)
    visitChildren(
      spec,
      live.spec,
      applied.spec ?? {},
      "spec",
      [{ field: "spec" }],
      keeps.has("spec"),
    );
  const metadata = tree.children.get("f:metadata");
  for (const name of ["labels", "annotations"]) {
    const node = metadata?.children.get(`f:${name}`);
    if (node === undefined) continue;
    const path = stepPath("metadata", { field: name });
    visitChildren(
      node,
      live.metadata[name],
      applied.metadata[name] ?? {},
      path,
      [{ field: "metadata" }, { field: name }],
      keeps.has(path),
      name === "annotations" ? LAST_APPLIED_ANNOTATION : undefined,
    );
  }
}

/**
 * laidOver returns live without each field of removed, with applied laid
 * over it. A map of applied goes into the map of live key by key. A list
 * and a scalar replace the value of live, and so does a map that a
 * managedFields entry of live owns whole, other than a top-level field,
 * metadata.labels, or metadata.annotations. It lays over spec,
 * metadata.labels, metadata.annotations, and each other top-level field
 * of applied but apiVersion, kind, metadata, and status. Neither input
 * changes, and a key __proto__ stays a key.
 */
export function laidOver(
  live: KubeObject,
  applied: KubeObject,
  removed: readonly ForeignField[],
): KubeObject {
  const result = withoutFields(live, removed) as KubeObject & JsonMap;
  const tree = ownerTree(live as ManagedObject, () => true);
  // The roots are containers, as in walkApplied: an owner of a root owns
  // no value of it.
  const lay = (
    under: unknown,
    over: unknown,
    node: OwnerTree | undefined,
    root = false,
  ): unknown => {
    if (
      !isRecord(over) ||
      !isRecord(under) ||
      (!root && (node?.whole.length ?? 0) > 0)
    )
      return copyJSON(over);
    for (const [key, value] of Object.entries(over))
      setKey(
        under,
        key,
        lay(
          Object.hasOwn(under, key) ? under[key] : undefined,
          value,
          node?.children.get(`f:${key}`),
        ),
      );
    return under;
  };
  for (const [key, value] of Object.entries(applied)) {
    if (["apiVersion", "kind", "metadata", "status"].includes(key)) continue;
    setKey(
      result,
      key,
      lay(
        Object.hasOwn(result, key) ? result[key] : undefined,
        value,
        tree.children.get(`f:${key}`),
        true,
      ),
    );
  }
  const metadata = result.metadata as JsonMap;
  for (const name of ["labels", "annotations"]) {
    if (applied.metadata[name] === undefined) continue;
    setKey(
      metadata,
      name,
      lay(
        Object.hasOwn(metadata, name) ? metadata[name] : undefined,
        applied.metadata[name],
        tree.children.get("f:metadata")?.children.get(`f:${name}`),
        true,
      ),
    );
  }
  return result;
}

/** MAX_KEEP_PATHS is the most paths that the keep list of a change holds for one object. */
export const MAX_KEEP_PATHS = 64;

/**
 * keepEmpty returns change with keep extended, for the applied object of
 * live, by each cleared field of foreignFields whose live value is empty
 * and whose value in edited, the object as the page edits it, is empty or
 * absent. Empty is "", [], {}, or a map or list of only empty or undefined
 * values. A field of EMPTY_MAP_IS_VALUE, a field in it, and a map that
 * holds it are never empty. The apply leaves a field that keepEmpty adds to
 * keep as it is. A field in a list item is not kept, and keep holds at most
 * MAX_KEEP_PATHS paths. It returns change itself when change has no
 * precondition for live or there is no such field.
 */
export function keepEmpty(
  change: Change,
  live: {
    kind: string;
    metadata: {
      name?: string;
      namespace?: string;
      managedFields?: readonly object[];
    };
    spec: unknown;
  },
  edited: KubeObject,
): Change {
  const { name = "", namespace } = live.metadata;
  const key = refKey({ kind: live.kind, namespace, name });
  const applied = change.apply.find((o) => refKey(refOf(o)) === key);
  if (applied === undefined || change.preconditions?.[key] === undefined)
    return change;
  const object = live as unknown as KubeObject;
  const { changed, cleared } = foreignFields(
    object,
    applied,
    change.keep?.[key],
  );
  const candidates = cleared.filter(
    (f) =>
      // keep names paths through maps only.
      f.steps.every((s) => "field" in s) &&
      !f.path.includes("[") &&
      !f.steps.some((s) => "field" in s && EMPTY_MAP_IS_VALUE.has(s.field)) &&
      isEmpty(fieldValue(object, f)) &&
      emptyOrAbsent(fieldValue(edited, f)),
  );
  // A keep path is a dotted string, so a map key with a dot can cover
  // another field. Such a field stays offered.
  const others = [...changed, ...cleared.filter((f) => !candidates.includes(f))]
    .map((f) => f.path)
    .concat(setPaths(applied));
  const empty = candidates
    .map((f) => f.path)
    .filter(
      (path) =>
        !others.some(
          (other) =>
            other === path ||
            other.startsWith(`${path}.`) ||
            path.startsWith(`${other}.`),
        ),
    );
  if (empty.length === 0) return change;
  const kept = [...new Set([...(change.keep?.[key] ?? []), ...empty])].slice(
    0,
    MAX_KEEP_PATHS,
  );
  return { ...change, keep: { ...change.keep, [key]: kept } };
}

// setPaths returns the path of each value that applied sets in spec,
// metadata.labels, and metadata.annotations, through maps only.
function setPaths(applied: KubeObject): FieldPath[] {
  const paths: FieldPath[] = [];
  const walk = (value: unknown, path: FieldPath) => {
    if (!isRecord(value)) return;
    for (const [field, inner] of Object.entries(value)) {
      const below = stepPath(path, { field });
      if (isRecord(inner) && Object.keys(inner).length > 0) walk(inner, below);
      else paths.push(below);
    }
  };
  walk(applied.spec, "spec");
  for (const name of ["labels", "annotations"])
    walk(applied.metadata[name], stepPath("metadata", { field: name }));
  return paths;
}

function isEmpty(value: unknown): boolean {
  if (value === "") return true;
  if (Array.isArray(value)) return value.every(emptyOrAbsent);
  return (
    isRecord(value) &&
    Object.entries(value).every(
      ([key, item]) =>
        item === undefined || (isEmpty(item) && !EMPTY_MAP_IS_VALUE.has(key)),
    )
  );
}

function emptyOrAbsent(value: unknown): boolean {
  return value === undefined || isEmpty(value);
}

/** offered reports whether the review offers field for a take-over: no controller of the operator owns it. */
export function offered(field: ForeignField): boolean {
  return field.managers.every((m) => m.kind !== "operator");
}

// Two fields can have one path string, and a list names each path once.
function offeredPaths(fields: readonly ForeignField[]): FieldPath[] {
  return [...new Set(fields.filter(offered).map((f) => f.path))];
}

/**
 * withTakeOver returns change with takeOver and remove set to the offered
 * changed and cleared fields of each entry of ownership whose object
 * change applies. A list without a field is left out. It returns change
 * itself when ownership offers no field of an applied object.
 */
export function withTakeOver(
  change: Change,
  ownership: readonly ObjectOwnership[],
): Change {
  const applied = new Set(change.apply.map((o) => refKey(refOf(o))));
  const takeOver: Record<RefKey, FieldPath[]> = {};
  const remove: Record<RefKey, FieldPath[]> = {};
  for (const object of ownership) {
    const key = refKey(object.ref);
    if (!applied.has(key)) continue;
    const taken = offeredPaths(object.changed);
    const removed = offeredPaths(object.cleared);
    if (taken.length > 0) takeOver[key] = taken;
    if (removed.length > 0) remove[key] = removed;
  }
  const hasTakeOver = Object.keys(takeOver).length > 0;
  const hasRemove = Object.keys(remove).length > 0;
  if (!hasTakeOver && !hasRemove) return change;
  const rest = { ...change };
  delete rest.takeOver;
  delete rest.remove;
  return {
    ...rest,
    ...(hasTakeOver ? { takeOver } : {}),
    ...(hasRemove ? { remove } : {}),
  };
}

/**
 * takenFields returns each field that a managedFields entry of before
 * other than an entry of the fleet manager owns, that no entry of
 * the same manager and operation owns in after, and whose value after
 * still holds: the fields that a write from before to after took from
 * their managers. Each field names the managers that lost it. The fields
 * are in the code-unit order of their paths.
 */
export function takenFields(
  before: KubeObject,
  after: KubeObject,
): ForeignField[] {
  const lost = ownerTree(
    before as ManagedObject,
    (entry) => !isOwnEntry(entry),
  );
  const kept = ownerTree(after as ManagedObject, () => true);
  const taken: ForeignField[] = [];
  const walk = (
    node: OwnerTree,
    still: OwnerTree | undefined,
    path: FieldPath,
    steps: OwnedStep[],
  ) => {
    const gone = node.owners.filter(
      (o) => !still?.owners.some((k) => sameOwner(k, o)),
    );
    if (gone.length > 0 && valueAt(after, steps) !== undefined)
      taken.push({ path, steps, managers: foreignManagers(gone, before) });
    for (const [key, below] of node.children) {
      const step = stepOf(key);
      if (step === undefined) continue;
      walk(below, still?.children.get(key), stepPath(path, step), [
        ...steps,
        step,
      ]);
    }
  };
  walk(lost, kept, "", []);
  return byPath(taken);
}

/**
 * withoutFields returns a copy of object without each of fields, found by
 * its steps. A field that object does not hold is skipped. A list item
 * leaves the list, and the other items keep their order. object is not
 * changed, and a key __proto__ stays a key.
 */
export function withoutFields<T extends object>(
  object: T,
  fields: readonly ForeignField[],
): T {
  const copy = copyJSON(object) as T;
  // Find each item before the first splice, which moves the items after it.
  const items = new Map<unknown[], Set<number>>();
  const keys: [JsonMap, string][] = [];
  for (const field of fields) {
    const last = field.steps.at(-1);
    if (last === undefined) continue;
    const parent = valueAt(copy, field.steps.slice(0, -1));
    if (Array.isArray(parent)) {
      const index = indexIn(parent, last);
      if (index < 0) continue;
      const found = items.get(parent) ?? new Set<number>();
      items.set(parent, found.add(index));
    } else if (isRecord(parent) && "field" in last) {
      keys.push([parent, last.field]);
    }
  }
  for (const [parent, key] of keys)
    if (Object.hasOwn(parent, key)) delete parent[key];
  for (const [list, indexes] of items)
    for (const index of [...indexes].sort((a, b) => b - a))
      list.splice(index, 1);
  return copy;
}

/** fieldValue returns the value of field in object, or undefined when object does not hold it. */
export function fieldValue(object: unknown, field: ForeignField): unknown {
  return valueAt(object, field.steps);
}

/**
 * withValuesOf returns a copy of object in which each field of fields that
 * from holds has the value of from. It sets only a field whose last step
 * names a key, under a JSON object that object holds.
 */
export function withValuesOf<T extends object>(
  object: T,
  fields: readonly ForeignField[],
  from: unknown,
): T {
  const copy = copyJSON(object) as T;
  for (const field of fields) {
    const last = field.steps.at(-1);
    const value = valueAt(from, field.steps);
    if (last === undefined || !("field" in last) || value === undefined)
      continue;
    const parent = valueAt(copy, field.steps.slice(0, -1));
    if (isRecord(parent))
      Object.defineProperty(parent, last.field, {
        value: copyJSON(value),
        enumerable: true,
        writable: true,
        configurable: true,
      });
  }
  return copy;
}

/**
 * withKeptFields returns withValuesOf of object, fields, and from, with each
 * keyed or set list item of fields that from holds and the list of object
 * lacks. Such an item goes in at its index in from, or at the end of a
 * shorter list. A list item by index is skipped.
 */
export function withKeptFields<T extends object>(
  object: T,
  fields: readonly ForeignField[],
  from: unknown,
): T {
  const copy = withValuesOf(object, fields, from);
  const missing: { list: unknown[]; at: number; item: unknown }[] = [];
  for (const field of fields) {
    const last = field.steps.at(-1);
    if (last === undefined || "field" in last || "index" in last) continue;
    const parent = field.steps.slice(0, -1);
    const list = valueAt(copy, parent);
    const source = valueAt(from, parent);
    if (!Array.isArray(list) || !Array.isArray(source)) continue;
    const at = indexIn(source, last);
    if (at < 0 || indexIn(list, last) >= 0) continue;
    missing.push({ list, at, item: source[at] });
  }
  // An item can go in at its index only after the items before it.
  for (const { list, at, item } of missing.sort((a, b) => a.at - b.at))
    list.splice(Math.min(at, list.length), 0, copyJSON(item));
  return copy;
}

function valueAt(object: unknown, steps: readonly OwnedStep[]): unknown {
  let at: unknown = object;
  for (const step of steps) {
    if ("field" in step) {
      at =
        isRecord(at) && Object.hasOwn(at, step.field)
          ? at[step.field]
          : undefined;
    } else if (Array.isArray(at)) {
      const index = indexIn(at, step);
      at = index < 0 ? undefined : at[index];
    } else return undefined;
    if (at === undefined) return undefined;
  }
  return at;
}

function indexIn(list: unknown[], step: OwnedStep): number {
  if ("item" in step) {
    const keys = Object.entries(step.item);
    return list.findIndex(
      (item) =>
        isRecord(item) &&
        keys.every(([key, value]) => equalJSON(item[key], value)),
    );
  }
  if ("value" in step)
    return list.findIndex((item) => equalJSON(item, step.value));
  if ("index" in step) return step.index < list.length ? step.index : -1;
  return -1;
}

function ownersBelow(node: OwnerTree): FieldOwner[] {
  const owners: FieldOwner[] = [];
  const collect = (at: OwnerTree) => {
    for (const owner of at.owners)
      if (!owners.some((o) => sameOwner(o, owner))) owners.push(owner);
    for (const below of at.children.values()) collect(below);
  };
  collect(node);
  return owners;
}

function foreignManagers(
  owners: FieldOwner[],
  object: KubeObject,
): ForeignManager[] {
  return owners
    .map((o) => {
      const kind = managerKind(
        o.manager,
        object as Parameters<typeof managerKind>[1],
      );
      return {
        name: o.manager,
        operation: o.operation,
        kind,
        known: kind !== "other" || isKnownManager(o.manager),
      };
    })
    .sort((a, b) =>
      a.name === b.name
        ? compare(a.operation, b.operation)
        : compare(a.name, b.name),
    );
}

function byPath(fields: ForeignField[]): ForeignField[] {
  return fields.sort((a, b) => compare(a.path, b.path));
}

function compare(a: string, b: string): number {
  return a < b ? -1 : a > b ? 1 : 0;
}

function sameOwner(a: FieldOwner, b: FieldOwner): boolean {
  return a.manager === b.manager && a.operation === b.operation;
}

function copyJSON(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(copyJSON);
  if (!isRecord(value)) return value;
  const copy: JsonMap = {};
  for (const [key, inner] of Object.entries(value))
    setKey(copy, key, copyJSON(inner));
  return copy;
}

function setKey(map: JsonMap, key: string, value: unknown): void {
  // A plain assignment of the key __proto__ sets the prototype, not a field.
  Object.defineProperty(map, key, {
    value,
    enumerable: true,
    writable: true,
    configurable: true,
  });
}

function isRecord(value: unknown): value is JsonMap {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
