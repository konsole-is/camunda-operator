import { requireRoute } from "@/lib/auth/access";
import { isDNSLabel, isDNSSubdomain } from "@/lib/labels";
import { healthHistory } from "@/lib/observe/health-history";
import { METRICS_RANGES } from "@/lib/observe/metrics";
import type { MetricsRange } from "@/lib/observe/types";

export const dynamic = "force-dynamic";

export async function GET(request: Request): Promise<Response> {
  const access = await requireRoute("cluster-manager");
  if (access instanceof Response) return access;
  const params = new URL(request.url).searchParams;
  const namespace = params.get("namespace");
  const cluster = params.get("cluster");
  const range = params.get("range") ?? "6h";
  if (
    !namespace ||
    !isDNSLabel(namespace) ||
    !cluster ||
    !isDNSSubdomain(cluster) ||
    !Object.hasOwn(METRICS_RANGES, range) ||
    [...params.keys()].some(
      (key) => !["namespace", "cluster", "range"].includes(key),
    )
  ) {
    return new Response("Invalid cluster, namespace or range", { status: 400 });
  }
  try {
    const history = await healthHistory(
      namespace,
      cluster,
      range as MetricsRange,
      Date.now(),
    );
    if (!history)
      return new Response("The cluster does not exist", { status: 404 });
    return Response.json(
      { history },
      { headers: { "Cache-Control": "no-store" } },
    );
  } catch {
    return new Response("Could not read the health history", { status: 502 });
  }
}
