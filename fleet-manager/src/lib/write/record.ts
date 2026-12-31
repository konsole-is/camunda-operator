import "server-only";
import { logEvent } from "@/lib/auth/event-log";
import { isLocal, type Person } from "@/lib/auth/person";
import { oneLine } from "@/lib/text";
import { refKey } from "./refs";
import type { ApiErrorCode, WriteMode, WriteResult } from "./types";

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
      intent: oneLine(fieldsOf(input).intent),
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
      kind: oneLine(kind),
      namespace: oneLine(ref.namespace),
      name: oneLine(ref.name),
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

function noBrackets(text: string): string {
  return oneLine(text.replace(/[<>]/g, " "));
}
