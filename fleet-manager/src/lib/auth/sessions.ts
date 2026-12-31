import "server-only";
import { randomBytes } from "node:crypto";
import type { Person } from "./person";

/** SESSION_COOKIE holds the id of a session. A browser takes it only over HTTPS, for this host and the path /. */
export const SESSION_COOKIE = "__Host-fleet-session";

/** SESSION_MS is how long a session lasts. */
export const SESSION_MS = 8 * 60 * 60 * 1000;

/** Session is one sign-in of a person. ended aborts when the session ends, so that a stream can end with it. */
export type Session = { person: Person; endsAt: number; ended: AbortSignal };

type Entry = {
  session: Session;
  abort: AbortController;
  timer: ReturnType<typeof setTimeout>;
};

// Next.js bundles proxy.ts, the pages, and the routes apart, so each has its
// own copy of this module. The copies share the sessions through globalThis.
const STORE = Symbol.for("fleet-manager.sessions");

function store(): Map<string, Entry> {
  const shared = globalThis as { [STORE]?: Map<string, Entry> };
  return (shared[STORE] ??= new Map());
}

/** startSession starts a session of person. The id is the secret of the session: it goes only into the cookie. */
export function startSession(person: Person): { id: string; session: Session } {
  const id = randomBytes(32).toString("base64url");
  const abort = new AbortController();
  const session = {
    person,
    endsAt: Date.now() + SESSION_MS,
    ended: abort.signal,
  };
  const timer = setTimeout(() => endSession(id), SESSION_MS);
  timer.unref();
  store().set(id, { session, abort, timer });
  return { id, session };
}

/** sessionOf returns the session of id, or undefined when there is none or it ended. */
export function sessionOf(id: string | undefined): Session | undefined {
  const session = store().get(id ?? "")?.session;
  if (session && Date.now() >= session.endsAt) {
    endSession(id);
    return undefined;
  }
  return session;
}

/** endSession ends the session of id. It does nothing when there is none. */
export function endSession(id: string | undefined): void {
  const entry = store().get(id ?? "");
  if (!entry) return;
  store().delete(id!);
  clearTimeout(entry.timer);
  entry.abort.abort();
}
