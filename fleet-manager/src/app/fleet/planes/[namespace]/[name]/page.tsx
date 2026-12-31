import { notFound } from "next/navigation";
import { PlaneView } from "@/components/planes/plane-view";
import { requirePage } from "@/lib/auth/access";
import { writeMode } from "@/lib/write/writer";
import { applyPlaneClaimChange, previewPlaneClaimChange } from "./actions";
import { loadPlanePage } from "./load";

const claimActions = {
  preview: previewPlaneClaimChange,
  apply: applyPlaneClaimChange,
};

export const dynamic = "force-dynamic";

export default async function PlanePage({
  params,
}: PageProps<"/fleet/planes/[namespace]/[name]">) {
  await requirePage("cluster-manager");
  const { namespace, name } = await params;
  const data = await loadPlanePage(namespace, name);
  if (!data) notFound();
  const mode = await writeMode().catch(() => undefined);
  return <PlaneView data={data} writeMode={mode} claimActions={claimActions} />;
}
