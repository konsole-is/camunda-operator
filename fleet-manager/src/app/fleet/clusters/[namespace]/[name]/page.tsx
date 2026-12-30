import { notFound } from "next/navigation";
import { requirePage } from "@/lib/auth/access";
import { writeMode } from "@/lib/write/writer";
import { ClusterPage as ClusterClient } from "./cluster-page";
import { loadClusterPage } from "./load";

// A prerender has no person, so the guard must run on each request.
export const dynamic = "force-dynamic";

export default async function ClusterPage({
  params,
}: PageProps<"/fleet/clusters/[namespace]/[name]">) {
  await requirePage("cluster-manager");
  const { namespace, name } = await params;
  const data = await loadClusterPage(namespace, name);
  if (!data) notFound();
  const mode = await writeMode().catch(() => undefined);
  return (
    <ClusterClient
      initial={data}
      now={new Date().toISOString()}
      writeMode={mode}
    />
  );
}
