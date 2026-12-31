import { notFound } from "next/navigation";
import { ConnectionDetailLive } from "@/components/setup/connections/connection-detail";
import {
  contractRefOf,
  contractsOf,
} from "@/components/setup/connections/tabs";
import { requirePage } from "@/lib/auth/access";
import { knownAbsent } from "@/lib/k8s/snapshot";
import { writeMode } from "@/lib/write/writer";
import { applyContractChange, previewContractChange } from "../../actions";
import { loadConnections } from "../../load";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function ConnectionPage({
  params,
}: PageProps<"/setup/connections/[kind]/[...ref]">) {
  await requirePage("admin");
  const { kind, ref } = await params;
  const target = contractRefOf(kind, ref);
  if (!target) notFound();
  const [sources, mode] = await Promise.all([
    loadConnections(),
    writeMode().catch(() => undefined),
  ]);
  const { kind: contractKind, namespace, name } = target;
  const contracts = contractsOf(sources, contractKind);
  if (
    knownAbsent(sources.readErrors, contractKind, contracts, name, namespace)
  ) {
    notFound();
  }
  return (
    <ConnectionDetailLive
      initial={sources}
      target={target}
      mode={mode}
      actions={{
        previewChange: previewContractChange,
        applyChange: applyContractChange,
      }}
    />
  );
}
