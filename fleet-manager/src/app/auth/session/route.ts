import { currentAccess } from "@/lib/auth/access";

export const dynamic = "force-dynamic";

/** GET answers 200 while the browser has a session, and 401 without one. */
export async function GET(): Promise<Response> {
  return new Response(null, {
    status: (await currentAccess()) ? 200 : 401,
    headers: { "Cache-Control": "no-store" },
  });
}
