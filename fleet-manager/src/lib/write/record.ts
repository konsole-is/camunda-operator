import "server-only";
import { logEvent } from "@/lib/auth/event-log";
import { isLocal, type Person } from "@/lib/auth/person";
import { refKey } from "./refs";
import type { ApiErrorCode, WriteMode, WriteResult } from "./types";

// Longer than each text that the app sends itself: a RefKey, and an intent
// with the longest name of an object.
const MAX_LENGTH = 500;

/**
 * commitMessage returns the message of a commit that person makes: intent on
 * one line, and the trailer Changed-by with the name and the email of
 * person. The local person gives no trailer. No intent, name, or email adds
 * a line, a trailer, or an address.
 */
export function commitMessage(intent: string, person: Person): string {
  // Some commands of Git end a message at a line that starts with "---", and
  // others drop a line that starts with "#".
  const subject =
    oneLine(oneLine(intent).replace(/^[-#\s]+/, "")) || "Change objects";
  if (isLocal(person)) return subject;
  const name = noBrackets(person.name) || noBrackets(person.id);
  const email = noBrackets(person.email);
  return `${subject}\n\nChanged-by: ${name}${email && ` <${email}>`}`;
}

/**
 * recordWrite runs write, the save of input by person, and logs one line for
 * it, also when write throws. input is a Change as the browser sent it, and
 * can have any shape. write calls began when it knows where it writes. The
 * line holds no other part of an object than its key, and no text of an
 * error.
 */
export async function recordWrite(
  person: Person,
  input: unknown,
  write: (began: (mode: WriteMode) => void) => Promise<WriteResult>,
): Promise<WriteResult> {
  let mode: WriteMode | undefined;
  let result: WriteResult | undefined;
  try {
    result = await write((m) => (mode = m));
    return result;
  } finally {
    logEvent("write", {
      person: {
        id: oneLine(person.id),
        name: oneLine(person.name),
        email: oneLine(person.email),
      },
      intent: textOf(fieldsOf(input).intent),
      objects: objectsOf(input),
      mode,
      ...outcomeOf(result),
    });
  }
}

function outcomeOf(result: WriteResult | undefined): {
  result: "ok" | ApiErrorCode[];
  commit?: string;
  createdNamespace?: string;
} {
  if (result === undefined) return { result: ["Unavailable"] };
  if (!result.ok)
    return {
      result: [...new Set(result.errors.map((e) => e.code))],
      createdNamespace: result.createdNamespace,
    };
  return {
    result: "ok",
    ...(result.mode === "git" && { commit: result.commit }),
  };
}

function objectsOf(
  input: unknown,
): { key: string; action: "apply" | "delete" }[] {
  const { apply, delete: deleted } = fieldsOf(input);
  const keyOf = (kind: unknown, ref: Record<string, unknown>) =>
    refKey({
      kind: textOf(kind),
      namespace: textOf(ref.namespace),
      name: textOf(ref.name),
    });
  return [
    ...itemsOf(apply).map((object) => ({
      key: keyOf(object.kind, fieldsOf(object.metadata)),
      action: "apply" as const,
    })),
    ...itemsOf(deleted).map((ref) => ({
      key: keyOf(ref.kind, ref),
      action: "delete" as const,
    })),
  ];
}

function itemsOf(value: unknown): Record<string, unknown>[] {
  return Array.isArray(value) ? value.map(fieldsOf) : [];
}

function fieldsOf(value: unknown): Record<string, unknown> {
  return typeof value === "object" && value !== null
    ? (value as Record<string, unknown>)
    : {};
}

function textOf(value: unknown): string {
  return typeof value === "string" ? oneLine(value) : "";
}

function noBrackets(text: string): string {
  return oneLine(text.replace(/[<>]/g, " "));
}

// oneLine keeps no character that a terminal or a log viewer takes for a line
// break, a command, or a change of direction.
function oneLine(text: string): string {
  const line = text.replace(/[\s\p{Cc}\p{Cs}\p{Bidi_Control}]+/gu, " ").trim();
  const characters = [...line];
  return characters.length > MAX_LENGTH
    ? `${characters.slice(0, MAX_LENGTH).join("")}…`
    : line;
}
