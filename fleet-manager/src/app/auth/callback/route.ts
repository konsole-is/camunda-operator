import { redirect } from "next/navigation";
import { type NextRequest, NextResponse } from "next/server";
import { authConfig } from "@/lib/auth/config";
import { logEvent } from "@/lib/auth/event-log";
import type { Person } from "@/lib/auth/person";
import { type Claims, finishSignIn, SignInError } from "@/lib/auth/provider";
import { returnPath } from "@/lib/auth/return-path";
import { groupsOf, roleOf } from "@/lib/auth/role";
import { endSession, SESSION_COOKIE, startSession } from "@/lib/auth/sessions";
import {
  ACCOUNT_COOKIE,
  ACCOUNT_SECONDS,
  decodeAttempt,
  HOST_COOKIE,
  SIGN_IN_COOKIE,
  withReturn,
} from "@/lib/auth/sign-in";

export const dynamic = "force-dynamic";

/** GET is the redirect address of the provider. It starts the session of the person. */
export async function GET(request: NextRequest): Promise<Response> {
  const config = authConfig();
  if (!config) redirect("/fleet");
  const goTo = (path: string) =>
    NextResponse.redirect(config.externalUrl + path, 303);

  const query = request.nextUrl.searchParams;
  const attempt = decodeAttempt(request.cookies.get(SIGN_IN_COOKIE)?.value);
  if (!attempt || attempt.state !== query.get("state")) {
    // Another tab can have started a later sign-in. Its cookie stays, so
    // that the other tab can finish.
    logEvent("sign-in-failed", {
      reason: "the answer is not for the last sign-in of this browser",
    });
    return goTo("/auth/failed");
  }

  const returnTo = returnPath(attempt.returnTo);
  let claims: Claims;
  try {
    claims = await finishSignIn(config, request.nextUrl.search, attempt);
  } catch (error) {
    if (!(error instanceof SignInError)) throw error;
    logEvent("sign-in-failed", { reason: error.message });
    const page = error.unreachable ? "/auth/unreachable" : "/auth/failed";
    const response = goTo(withReturn(page, returnTo));
    remove(response, SIGN_IN_COOKIE);
    return response;
  }

  // The new sign-in replaces the session of this browser, also when the new
  // account has no role.
  endSession(request.cookies.get(SESSION_COOKIE)?.value);
  const person = personOf(claims);
  const groups = claims[config.groupsClaim];
  const role = roleOf(groups, config);
  if (!role) {
    logEvent("sign-in-refused", { person, groups: groupsOf(groups) });
    const response = goTo("/auth/no-access");
    remove(response, SIGN_IN_COOKIE);
    remove(response, SESSION_COOKIE);
    // A browser drops a cookie over 4096 bytes, and one character can take 12.
    const account = [...(person.email || person.name)].slice(0, 300).join("");
    response.cookies.set(ACCOUNT_COOKIE, account, {
      ...HOST_COOKIE,
      maxAge: ACCOUNT_SECONDS,
    });
    return response;
  }

  const { id } = startSession({ ...person, role });
  logEvent("signed-in", { person: { ...person, role } });
  const response = goTo(returnTo);
  remove(response, SIGN_IN_COOKIE);
  // Without maxAge, the cookie can outlast the session. The proxy then knows
  // that the session ended, and says so.
  response.cookies.set(SESSION_COOKIE, id, HOST_COOKIE);
  return response;
}

function remove(response: NextResponse, cookie: string): void {
  response.cookies.set(cookie, "", { ...HOST_COOKIE, maxAge: 0 });
}

const MAX_LENGTH = 500;

/** personOf returns the person of claims. The id is exactly the one of the provider. The name and the email are one line of plain text, so that a log, a commit, and a page can show them. */
function personOf(claims: Claims): Omit<Person, "role"> {
  const email = oneLine(claims.email);
  const name =
    oneLine(claims.name) ||
    oneLine(claims.preferred_username) ||
    email ||
    oneLine(claims.sub);
  return { id: claims.sub, name, email };
}

function oneLine(claim: unknown): string {
  if (typeof claim !== "string") return "";
  // These also match the line breaks and the direction marks that JSON keeps.
  const line = claim.replace(/[\s\p{Cc}\p{Cs}\p{Bidi_Control}]+/gu, " ").trim();
  return [...line].slice(0, MAX_LENGTH).join("");
}
