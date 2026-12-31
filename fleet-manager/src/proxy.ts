import { randomBytes } from "node:crypto";
import { type NextRequest, NextResponse } from "next/server";
import { type AuthConfig, authConfig } from "@/lib/auth/config";
import { securityHeaders } from "@/lib/auth/security-headers";
import { SESSION_COOKIE, sessionOf } from "@/lib/auth/sessions";
import { withReturn } from "@/lib/auth/sign-in";

/**
 * proxy runs before each request, also one for a static file. With login, it
 * refuses a request without a session, and a write from another site. Each
 * page, action, and route still asks for its role itself. Every answer gets
 * the security headers.
 */
export function proxy(request: NextRequest): NextResponse {
  const config = authConfig();
  const nonce = randomBytes(16).toString("base64");
  const security = securityHeaders(nonce, config !== undefined);
  let response = config && refusal(request, config);
  if (!response) {
    // Next.js reads the nonce of its scripts from this header of the request.
    const headers = new Headers(request.headers);
    headers.set("Content-Security-Policy", security["Content-Security-Policy"]);
    response = NextResponse.next({ request: { headers } });
  }
  for (const [name, value] of Object.entries(security))
    response.headers.set(name, value);
  return response;
}

/** refusal returns the answer to a request that must not go on, or undefined. */
function refusal(
  request: NextRequest,
  config: AuthConfig,
): NextResponse | undefined {
  const { pathname, search } = request.nextUrl;
  const reads = request.method === "GET" || request.method === "HEAD";
  if (!reads && request.headers.get("origin") !== config.externalUrl)
    return new NextResponse("This request comes from another site", {
      status: 403,
    });
  if (needsNoSession(pathname, reads)) return undefined;

  const id = request.cookies.get(SESSION_COOKIE)?.value;
  if (sessionOf(id)) return undefined;
  if (!reads || /^\/(api|_next)(\/|$)/.test(pathname))
    return new NextResponse("Sign in first", { status: 401 });
  const page = id ? "/auth/session-ended" : "/auth/sign-in";
  return NextResponse.redirect(
    config.externalUrl + withReturn(page, pathname + search),
  );
}

function needsNoSession(pathname: string, reads: boolean): boolean {
  // An action can come in on the path of any page, so sign-out is the only
  // write.
  if (!reads) return pathname === "/auth/sign-out";
  return (
    pathname === "/api/healthz" ||
    pathname.startsWith("/auth/") ||
    pathname.startsWith("/_next/static/")
  );
}
