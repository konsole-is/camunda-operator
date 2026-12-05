import "server-only";
import { messageOf } from "@/lib/text";
import type { KindName, Resource } from "./kinds";
import { list } from "./read";
import type { ReadError } from "./unread";

/** Snapshot holds the list of each kind of kinds under its key, and readErrors. */
export type Snapshot<M extends Readonly<Record<string, KindName>>> = {
  -readonly [K in keyof M]: Resource<M[K]>[];
} & { readErrors: ReadError[] };

/**
 * loadSnapshot reads the first snapshot of a page from the cache of the
 * server: the list of each kind of kinds, in every namespace. A failed
 * read gives no objects of that kind and an entry in readErrors, in the
 * order of kinds.
 */
export async function loadSnapshot<
  M extends Readonly<Record<string, KindName>>,
>(kinds: M): Promise<Snapshot<M>> {
  const reads = await Promise.all(
    Object.entries(kinds).map(async ([key, kind]) => {
      try {
        return { key, items: await list(kind, {}) };
      } catch (err) {
        return { key, items: [], error: { kind, message: messageOf(err) } };
      }
    }),
  );
  return {
    ...Object.fromEntries(reads.map((r) => [r.key, r.items])),
    readErrors: reads.flatMap((r) => (r.error ? [r.error] : [])),
  } as Snapshot<M>;
}

/**
 * knownAbsent says that the snapshot read the kind called kind, so
 * readErrors has no error of it, and that its list objects has no object
 * called name, in the namespace called namespace when one is given. A
 * detail page answers not found only then.
 */
export function knownAbsent(
  readErrors: readonly ReadError[] | undefined,
  kind: string,
  objects: readonly { metadata?: { name?: string; namespace?: string } }[],
  name: string,
  namespace?: string,
): boolean {
  return (
    !readErrors?.some((e) => e.kind === kind) &&
    !objects.some(
      (o) =>
        o.metadata?.name === name &&
        (namespace === undefined || o.metadata?.namespace === namespace),
    )
  );
}
