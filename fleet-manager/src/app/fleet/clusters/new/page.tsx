import { ClusterCreateFlow } from "@/components/create/cluster-create-flow";
import { requirePage } from "@/lib/auth/access";
import { writeMode } from "@/lib/write/writer";
import { createCluster, previewClusterCreate } from "./actions";
import { loadCreateCluster } from "./load";

export const dynamic = "force-dynamic";

export default async function NewClusterPage() {
  await requirePage("cluster-manager");
  const [initial, mode] = await Promise.all([loadCreateCluster(), writeMode()]);
  return (
    <div className="flex flex-col gap-6">
      <h1 className="font-heading text-3xl font-bold tracking-[-0.02em]">
        New cluster
      </h1>
      <ClusterCreateFlow
        initial={initial}
        mode={mode}
        preview={previewClusterCreate}
        create={createCluster}
      />
    </div>
  );
}
