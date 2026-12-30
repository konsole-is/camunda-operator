import "server-only";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { authConfig } from "./config";
import { logEvent } from "./event-log";
import { hasRole, LOCAL_PERSON, type Person, type Role } from "./person";
import { SESSION_COOKIE, sessionOf } from "./sessions";

/** Access is the person of a request, and a signal that aborts when their session ends. endsAt is the time when it ends at the latest, unset without login. */
export type Access = { person: Person; endsAt?: number; ended: AbortSignal };

const LOCAL_ACCESS: Access = {
  person: LOCAL_PERSON,
  ended: new AbortController().signal,
};

/** AccessRefused is thrown by an action whose caller has no session or not the role. */
export class AccessRefused extends Error {
  constructor() {
    super("The person of this request cannot do this");
    this.name = "AccessRefused";
  }
}

/** currentAccess returns the access of the request in progress, or undefined without a session. Without login, it is the local admin. */
export async function currentAccess(): Promise<Access | undefined> {
  if (!authConfig()) return LOCAL_ACCESS;
  const session = sessionOf((await cookies()).get(SESSION_COOKIE)?.value);
  return (
    session && {
      person: session.person,
      endsAt: session.endsAt,
      ended: session.ended,
    }
  );
}

/**
 * requirePage returns the person of a page that needs role. Without a
 * session it redirects to sign-in, and without the role to the no-access
 * page. Each page awaits it first.
 */
export async function requirePage(role: Role): Promise<Person> {
  const access = await currentAccess();
  if (!access) redirect("/auth/sign-in");
  if (refused(access.person, role, "page")) redirect("/fleet/no-access");
  return access.person;
}

/** requireAction returns the person of a server action that needs role, and throws AccessRefused without one. Each action awaits it first. */
export async function requireAction(role: Role): Promise<Person> {
  const access = await currentAccess();
  if (!access || refused(access.person, role, "action"))
    throw new AccessRefused();
  return access.person;
}

/**
 * requireRoute returns the access of a route handler that needs role, or the
 * answer to return: 401 without a session, 403 without the role. Each route
 * handler awaits it first. A handler that streams ends the stream when ended
 * of the access aborts.
 */
export async function requireRoute(role: Role): Promise<Access | Response> {
  const access = await currentAccess();
  if (!access) return new Response("Sign in first", { status: 401 });
  if (refused(access.person, role, "route"))
    return new Response("Your role cannot read this", { status: 403 });
  return access;
}

function refused(
  person: Person,
  needs: Role,
  entry: "page" | "action" | "route",
): boolean {
  if (hasRole(person, needs)) return false;
  logEvent("access-refused", { person, needs, for: entry });
  return true;
}
