import { notFound } from "next/navigation";
import { EnvironmentEditorLive } from "@/components/setup/environments/environment-editor";
import { requirePage } from "@/lib/auth/access";
import { knownAbsent } from "@/lib/k8s/snapshot";
import { writeMode } from "@/lib/write/writer";
import {
  applyEnvironmentChange,
  applyNamespaceLabel,
  previewEnvironmentChange,
  previewNamespaceLabel,
} from "../actions";
import { loadEnvironments } from "../load";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function EnvironmentPage({
  params,
}: PageProps<"/setup/environments/[name]">) {
  await requirePage("admin");
  const { name } = await params;
  const [sources, mode] = await Promise.all([
    loadEnvironments(),
    writeMode().catch(() => undefined),
  ]);
  const { readErrors, environments } = sources;
  if (knownAbsent(readErrors, "Environment", environments, name)) notFound();
  return (
    <EnvironmentEditorLive
      initial={sources}
      name={name}
      mode={mode}
      actions={{
        previewChange: previewEnvironmentChange,
        applyChange: applyEnvironmentChange,
        previewLabel: previewNamespaceLabel,
        applyLabel: applyNamespaceLabel,
      }}
    />
  );
}
