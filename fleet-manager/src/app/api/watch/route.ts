import { requireRoute } from "@/lib/auth/access";
import { defaultCache } from "@/lib/k8s/cache";
import {
  parseWatchRequests,
  watchStream,
  WatchRequestError,
} from "@/lib/k8s/watch";

// Pages call this route with EventSource to get live changes of the kinds
// they show. One connection carries all watches of a page. Each connection
// reads the shared informer cache of the server.
export const dynamic = "force-dynamic";

export async function GET(request: Request): Promise<Response> {
  const access = await requireRoute("cluster-manager");
  if (access instanceof Response) return access;
  let watches;
  try {
    watches = parseWatchRequests(new URL(request.url).searchParams);
  } catch (error) {
    if (error instanceof WatchRequestError) {
      return new Response(error.message, { status: 400 });
    }
    throw error;
  }
  const ended = AbortSignal.any([request.signal, access.ended]);
  return new Response(watchStream(defaultCache(), watches, ended), {
    headers: {
      "Content-Type": "text/event-stream; charset=utf-8",
      // no-transform keeps the compression of Next.js from buffering the stream.
      "Cache-Control": "no-cache, no-transform",
      "X-Accel-Buffering": "no",
    },
  });
}
