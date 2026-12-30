import { notFound } from "next/navigation";
import { requirePage } from "@/lib/auth/access";
import { writeMode } from "@/lib/write/writer";
import { DeletePage } from "./delete-page";
import { loadDeleteClusterPage } from "./load";

// A prerender has no person, so the guard must run on each request.
export const dynamic = "force-dynamic";

export default async function DeleteClusterPage({
  params,
}: PageProps<"/fleet/clusters/[namespace]/[name]/delete">) {
  await requirePage("cluster-manager");
  const { namespace, name } = await params;
  const data = await loadDeleteClusterPage(namespace, name);
  if (!data) notFound();
  const mode = await writeMode().catch(() => undefined);
  return <DeletePage initial={data} writeMode={mode} />;
}
