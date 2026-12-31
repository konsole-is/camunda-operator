import { redirect } from "next/navigation";
import { type NextRequest, NextResponse } from "next/server";
import { authConfig } from "@/lib/auth/config";
import { logEvent } from "@/lib/auth/event-log";
import { SignInError, startSignIn } from "@/lib/auth/provider";
import { returnPath } from "@/lib/auth/return-path";
import {
  encodeAttempt,
  HOST_COOKIE,
  SIGN_IN_COOKIE,
  SIGN_IN_SECONDS,
  withReturn,
} from "@/lib/auth/sign-in";

export const dynamic = "force-dynamic";

/** GET sends the browser to the provider, and brings the person back to the parameter return. account=other asks for another account. */
export async function GET(request: NextRequest): Promise<Response> {
  const config = authConfig();
  if (!config) redirect("/fleet");
  // The proxy also sends the requests of the router and for an icon here.
  // They must not replace the cookie of a sign-in in progress. The router
  // opens the address as a page when it gets an error.
  const mode = request.headers.get("sec-fetch-mode");
  if (mode && mode !== "navigate")
    return new Response("Open this address as a page", { status: 401 });

  const query = request.nextUrl.searchParams;
  const returnTo = returnPath(query.get("return"));
  try {
    const { url, attempt } = await startSignIn(config, {
      returnTo,
      otherAccount: query.get("account") === "other",
    });
    const response = NextResponse.redirect(url, 303);
    response.cookies.set(SIGN_IN_COOKIE, encodeAttempt(attempt), {
      ...HOST_COOKIE,
      maxAge: SIGN_IN_SECONDS,
    });
    return response;
  } catch (error) {
    if (!(error instanceof SignInError)) throw error;
    logEvent("sign-in-failed", { reason: error.message });
    return NextResponse.redirect(
      config.externalUrl + withReturn("/auth/unreachable", returnTo),
      303,
    );
  }
}
