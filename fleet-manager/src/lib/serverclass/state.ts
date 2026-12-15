// This module runs in the browser and on the server.
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import type { SearchServerClass } from "@/generated/crds/searchserverclass";

/** ServerClass is a class of any server kind: the object that names the controller of a kind of server. */
export type ServerClass = DatabaseServerClass | SearchServerClass;

/** NOT_ACCEPTED_TEXT is the state of a class whose status has no Accepted condition. */
export const NOT_ACCEPTED_TEXT = "No controller accepted the class";

/** MISSING_CLASS_TEXT is the state of a class that does not exist. */
export const MISSING_CLASS_TEXT = "The class does not exist";

/**
 * ClassState is what a page says about a server class. accepted is
 * true only while the Accepted condition of the class is True. text is
 * "Accepted", the message of the condition (else its reason) when it is not
 * True, NOT_ACCEPTED_TEXT without the condition, and MISSING_CLASS_TEXT
 * without a class.
 */
export type ClassState = { accepted: boolean; text: string };

/** classState returns the state of cls, a server class or its model. */
export function classState(
  cls: Pick<ServerClass, "status"> | undefined,
): ClassState {
  if (!cls) return { accepted: false, text: MISSING_CLASS_TEXT };
  const condition = cls.status?.conditions?.find((c) => c.type === "Accepted");
  if (!condition) return { accepted: false, text: NOT_ACCEPTED_TEXT };
  if (condition.status === "True") return { accepted: true, text: "Accepted" };
  return { accepted: false, text: condition.message || condition.reason };
}
