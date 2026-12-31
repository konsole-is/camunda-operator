"use client";
// The browser half of a session: what the page knows about the session of
// its person. The session itself is only on the server.
import { useSyncExternalStore } from "react";
import type { ApiError, Preview, WriteResult } from "@/lib/write/types";

/** SESSION_ENDED is what a page says when an action failed because the session ended. */
export const SESSION_ENDED =
  "Your session ended. Sign in again, then try again.";

const ASK_AGAIN_MS = 60_000;
const ANSWER_LIMIT_MS = 10_000;

let followed = false;
let ended = false;
let renewals = 0;
let asking: Promise<boolean> | undefined;
const listeners = new Set<() => void>();

/**
 * followSession follows the session of the page, which ends at endsAt, until
 * the caller calls the function that it returns. A page without login never
 * calls it, and nothing here then asks the server. One page follows one
 * session at a time.
 */
export function followSession(endsAt: number): () => void {
  followed = true;
  let timer: ReturnType<typeof setTimeout>;
  // A new sign-in starts a session whose end the page does not know, and the
  // clock of the browser can be ahead of the server. So one question at
  // endsAt is not enough.
  const askIn = (ms: number) => {
    timer = setTimeout(() => {
      void sessionEnded();
      askIn(ASK_AGAIN_MS);
    }, ms);
  };
  askIn(Math.max(0, endsAt - Date.now()));
  // An action or a stream can find the end before endsAt.
  const unsubscribe = subscribe(() => {
    if (!ended) return;
    clearTimeout(timer);
    askIn(ASK_AGAIN_MS);
  });
  const onFocus = () => void sessionEnded();
  window.addEventListener("focus", onFocus);
  return () => {
    followed = false;
    unsubscribe();
    clearTimeout(timer);
    window.removeEventListener("focus", onFocus);
    setEnded(false);
  };
}

/**
 * sessionEnded asks the server whether the session of the page ended. When
 * the server does not answer, it returns what the page knew before. It is
 * false without login.
 */
export function sessionEnded(): Promise<boolean> {
  if (!followed) return Promise.resolve(false);
  return (asking ??= ask().finally(() => (asking = undefined)));
}

async function ask(): Promise<boolean> {
  const status = await fetch("/auth/session", {
    cache: "no-store",
    signal: AbortSignal.timeout(ANSWER_LIMIT_MS),
  }).then(
    (response) => response.status,
    () => undefined,
  );
  if (followed && status === 401) setEnded(true);
  if (followed && status === 200) {
    if (ended) renewals++;
    setEnded(false);
  }
  return ended;
}

function setEnded(next: boolean) {
  if (ended === next) return;
  ended = next;
  listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** useSessionEnded says that the session of the page ended and the person did not sign in again. */
export function useSessionEnded(): boolean {
  return useSyncExternalStore(
    subscribe,
    () => ended,
    () => false,
  );
}

/**
 * useSessionRenewals returns a number that changes each time the person signs
 * in again. An effect that depends on it runs again then.
 */
export function useSessionRenewals(): number {
  return useSyncExternalStore(
    subscribe,
    () => renewals,
    () => 0,
  );
}

/**
 * failureOf is the error that a page shows for a server action that threw
 * error. A production build hides the message of a thrown action, so
 * failureOf asks whether the session ended, and says so. Otherwise the
 * message is text.
 */
export async function failureOf(
  error: unknown,
  text = String(error),
): Promise<ApiError> {
  return {
    code: "Unavailable",
    message: (await sessionEnded()) ? SESSION_ENDED : text,
  };
}

/** failedWrite is the result of a write whose server action threw error, with failureOf error. */
export async function failedWrite(error: unknown): Promise<WriteResult> {
  return { ok: false, errors: [await failureOf(error)] };
}

/** failedPreview is the preview of a change whose server action threw error, with failureOf error. */
export async function failedPreview(error: unknown): Promise<Preview> {
  return { objects: [], errors: [await failureOf(error)] };
}
