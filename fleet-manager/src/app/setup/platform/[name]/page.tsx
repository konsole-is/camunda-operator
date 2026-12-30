import { notFound } from "next/navigation";
import { PlatformDetailLive } from "@/components/setup/platform/platform-detail";
import { requirePage } from "@/lib/auth/access";
import { loadImagesTable } from "@/lib/bundled/images";
import { knownAbsent } from "@/lib/k8s/snapshot";
import { writeMode } from "@/lib/write/writer";
import {
  applyPlatformConfigChange,
  previewPlatformConfigChange,
} from "../actions";
import { loadPlatformSources } from "../load";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function PlatformConfigPage({
  params,
}: PageProps<"/setup/platform/[name]">) {
  await requirePage("admin");
  const { name } = await params;
  const [sources, mode, imagesTable] = await Promise.all([
    loadPlatformSources(),
    writeMode().catch(() => undefined),
    loadImagesTable(),
  ]);
  const { readErrors, platformConfigs } = sources;
  if (knownAbsent(readErrors, "CamundaPlatformConfig", platformConfigs, name)) {
    notFound();
  }
  return (
    <PlatformDetailLive
      initial={sources}
      imagesTable={imagesTable}
      name={name}
      mode={mode}
      actions={{
        previewChange: previewPlatformConfigChange,
        applyChange: applyPlatformConfigChange,
      }}
    />
  );
}
