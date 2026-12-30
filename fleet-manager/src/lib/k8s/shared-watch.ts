"use client";
// The one connection to /api/watch of a QueryClient. It imports only types
// from the server modules of src/lib/k8s, and the isomorphic deltas module.
import type { QueryClient } from "@tanstack/react-query";
import { sessionEnded } from "@/lib/auth/browser-session";
import {
  applyDelta,
  type NamedObject,
  type WatchDelta,
  type WatchFailure,
  type WatchSnapshot,
} from "./deltas";
import type { KindName } from "./kinds";

/** WatchSpec is one watch: a kind and the filter of a hook. */
export interface WatchSpec {
  kind: KindName;
  namespace?: string;
  labelSelector?: string;
  name?: string;
}

/** watchKey is the query key of the list of a watch. */
export function watchKey(spec: WatchSpec) {
  return [
    "k8s",
    spec.kind,
    spec.namespace ?? "",
    spec.labelSelector ?? "",
    spec.name ?? "",
  ] as const;
}

/**
 * failureKey is the query key that holds the message of the last failure of
 * a watch, or null when its last frame was a snapshot.
 */
export function failureKey(spec: WatchSpec) {
  return [
    "k8s-failure",
    spec.kind,
    spec.namespace ?? "",
    spec.labelSelector ?? "",
    spec.name ?? "",
  ] as const;
}

/**
 * freshKey is the query key that is true once the watch got its snapshot,
 * until an error of the connection, a failure of the watch,
 * SNAPSHOT_WAIT_MS after the first new connection that has not sent its
 * snapshot yet, or the end of the watch. A list from before that can be out
 * of date.
 */
export function freshKey(spec: WatchSpec) {
  return [
    "k8s-fresh",
    spec.kind,
    spec.namespace ?? "",
    spec.labelSelector ?? "",
    spec.name ?? "",
  ] as const;
}

/**
 * overdueKey is the query key that is true while the watch has no snapshot
 * since an error of the connection, since a failure of the watch, or since
 * SNAPSHOT_WAIT_MS after the first new connection that has not sent its
 * snapshot yet. Until then, a list that never had a snapshot is the initial
 * data of its query.
 */
export function overdueKey(spec: WatchSpec) {
  return [
    "k8s-overdue",
    spec.kind,
    spec.namespace ?? "",
    spec.labelSelector ?? "",
    spec.name ?? "",
  ] as const;
}

/** watchId is the value of the parameter watch of /api/watch for spec. */
export function watchId(spec: WatchSpec): string {
  const params = new URLSearchParams({ kind: spec.kind });
  if (spec.namespace) params.set("namespace", spec.namespace);
  if (spec.labelSelector) params.set("labelSelector", spec.labelSelector);
  if (spec.name) params.set("name", spec.name);
  return params.toString();
}

/**
 * REOPEN_DELAY_MS is the wait before a new connection after the browser gave
 * up on the old one. It is the retry time that /api/watch sends.
 */
export const REOPEN_DELAY_MS = 5_000;

/**
 * SNAPSHOT_WAIT_MS is the time that a new connection has to send the
 * snapshot of each watch.
 */
// The server sends a snapshot once its cache holds the kind. A shorter
// wait marks a list out of date while the server still lists a kind for
// the first time. A longer wait keeps a list current that no longer updates.
export const SNAPSHOT_WAIT_MS = 5_000;

/**
 * SharedWatch keeps one EventSource to /api/watch for all watches of its
 * QueryClient.
 */
export interface SharedWatch {
  /**
   * subscribe adds one subscriber to the watch of spec. Subscribers of an
   * equal spec share one watch, which is the only writer of its entries at
   * watchKey, failureKey, freshKey, and overdueKey. It writes no list before the first
   * snapshot, so the initial data of a query stays. The function it returns
   * removes the subscriber once, also when it is called again. A change of
   * the set of watches opens a new connection in a microtask, so the
   * subscribes of one render share one connection. A watch that was fresh
   * stays fresh until its snapshot on the new connection, but at most
   * SNAPSHOT_WAIT_MS, also when the set changes again. An error of the
   * connection sets freshKey of each watch to false until its next snapshot,
   * and a failure of a watch does so for that watch. A watch without subscribers leaves its
   * list in the cache, sets its failure to null, and sets freshKey and
   * overdueKey to false.
   */
  subscribe(spec: WatchSpec): () => void;
}

const watches = new WeakMap<QueryClient, SharedWatch>();

/** sharedWatch returns the one SharedWatch of client. */
export function sharedWatch(client: QueryClient): SharedWatch {
  let watch = watches.get(client);
  if (!watch) {
    watch = new Connection(client);
    watches.set(client, watch);
  }
  return watch;
}

class Connection implements SharedWatch {
  private readonly watches = new Map<
    string,
    { spec: WatchSpec; count: number }
  >();
  private source?: EventSource;
  private openIds: string[] = [];
  private reopen?: ReturnType<typeof setTimeout>;
  // A deadline stays across later changes of the set of watches, so that
  // changes in quick succession cannot keep a list current for good.
  private deadlines = new Map<string, ReturnType<typeof setTimeout>>();
  private scheduled = false;

  constructor(private readonly client: QueryClient) {}

  subscribe(spec: WatchSpec): () => void {
    const id = watchId(spec);
    const watch = this.watches.get(id) ?? { spec, count: 0 };
    watch.count++;
    this.watches.set(id, watch);
    this.schedule();
    let left = false;
    return () => {
      if (left) return;
      left = true;
      watch.count--;
      this.schedule();
    };
  }

  // A hook that unmounts and mounts again in one tick, as React Strict Mode
  // does, keeps its connection and its failure, because the microtask runs
  // after both.
  private schedule() {
    if (this.scheduled) return;
    this.scheduled = true;
    queueMicrotask(() => {
      this.scheduled = false;
      for (const [id, watch] of this.watches) {
        if (watch.count > 0) continue;
        this.watches.delete(id);
        this.client.setQueryData(failureKey(watch.spec), null);
        this.client.setQueryData(freshKey(watch.spec), false);
        this.client.setQueryData(overdueKey(watch.spec), false);
      }
      const ids = [...this.watches.keys()].sort();
      if (ids.join("\n") !== this.openIds.join("\n")) this.open(ids);
    });
  }

  private open(ids: string[]) {
    this.source?.close();
    clearTimeout(this.reopen);
    for (const [id, deadline] of this.deadlines) {
      if (ids.includes(id)) continue;
      clearTimeout(deadline);
      this.deadlines.delete(id);
    }
    this.openIds = ids;
    this.source = undefined;
    if (ids.length === 0) return;
    const params = new URLSearchParams(ids.map((id) => ["watch", id]));
    const source = new EventSource(`/api/watch?${params}`);
    this.source = source;
    for (const id of ids) {
      if (this.deadlines.has(id)) continue;
      this.deadlines.set(
        id,
        setTimeout(() => {
          this.deadlines.delete(id);
          this.markOverdue([id]);
        }, SNAPSHOT_WAIT_MS),
      );
    }
    // A closed source can still deliver frames that were in flight. Only the
    // open source writes, so a late frame cannot bring back an old state.
    const on = <T extends { watch: string }>(
      event: string,
      apply: (spec: WatchSpec, frame: T) => void,
    ) =>
      source.addEventListener(event, (message) => {
        if (this.source !== source) return;
        const frame = JSON.parse((message as MessageEvent<string>).data) as T;
        const watch = this.watches.get(frame.watch);
        if (watch) apply(watch.spec, frame);
      });
    on<WatchSnapshot>("snapshot", (spec, frame) => {
      this.client.setQueryData(watchKey(spec), frame.objects);
      this.client.setQueryData(failureKey(spec), null);
      this.client.setQueryData(freshKey(spec), true);
      this.client.setQueryData(overdueKey(spec), false);
      clearTimeout(this.deadlines.get(frame.watch));
      this.deadlines.delete(frame.watch);
    });
    on<WatchDelta>("delta", (spec, frame) => {
      this.client.setQueryData<NamedObject[]>(watchKey(spec), (list = []) =>
        applyDelta(list, frame),
      );
    });
    on<WatchFailure>("failure", (spec, frame) => {
      this.client.setQueryData(failureKey(spec), frame.message);
      this.markOverdue([frame.watch]);
    });
    // EventSource does not connect again after an HTTP error status or a
    // body that is not text/event-stream. It then has readyState CLOSED.
    source.addEventListener("error", () => {
      if (this.source !== source) return;
      // The server closes the stream when the session ends.
      void sessionEnded();
      this.deadlines.forEach(clearTimeout);
      this.deadlines.clear();
      this.markOverdue(this.openIds);
      if (source.readyState !== EventSource.CLOSED) return;
      this.reopen = setTimeout(() => this.open(this.openIds), REOPEN_DELAY_MS);
    });
  }

  private markOverdue(ids: readonly string[]) {
    for (const id of ids) {
      const watch = this.watches.get(id);
      if (!watch) continue;
      this.client.setQueryData(freshKey(watch.spec), false);
      this.client.setQueryData(overdueKey(watch.spec), true);
    }
  }
}
