import { type NextRequest, NextResponse } from "next/server";
import { authConfig } from "@/lib/auth/config";
import { endSession, SESSION_COOKIE } from "@/lib/auth/sessions";
import { HOST_COOKIE } from "@/lib/auth/sign-in";

/** POST ends the session of the browser. The session at the provider stays. */
export function POST(request: NextRequest): Response {
  endSession(request.cookies.get(SESSION_COOKIE)?.value);
  const response = new NextResponse(null, {
    status: 303,
    headers: {
      Location: `${authConfig()?.externalUrl ?? ""}/auth/signed-out`,
    },
  });
  response.cookies.set(SESSION_COOKIE, "", { ...HOST_COOKIE, maxAge: 0 });
  return response;
}
