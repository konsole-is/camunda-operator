import { notFound } from "next/navigation";
import { presetKindOf, presetsOf } from "@/components/setup/presets/kinds";
import { PresetDetailLive } from "@/components/setup/presets/preset-detail";
import {
  secretNamespaces,
  secretsUnread,
} from "@/components/setup/presets/secrets";
import { requirePage } from "@/lib/auth/access";
import { knownAbsent } from "@/lib/k8s/snapshot";
import { listSecretRefsIn } from "@/lib/secrets";
import { writeMode } from "@/lib/write/writer";
import { applyPresetChange, previewPresetChange } from "../../actions";
import { loadPresets } from "../../load";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function PresetPage({
  params,
}: PageProps<"/setup/presets/[kind]/[name]">) {
  await requirePage("admin");
  const { kind: slug, name } = await params;
  const kind = presetKindOf(slug);
  if (!kind) notFound();
  const [sources, mode] = await Promise.all([
    loadPresets(),
    writeMode().catch(() => undefined),
  ]);
  const presets = presetsOf(kind, sources);
  if (knownAbsent(sources.readErrors, kind, presets, name)) notFound();
  const found = presets.find((p) => p.metadata.name === name);
  // The Secret lists are read once, when the page opens.
  const secrets = await listSecretRefsIn(
    found ? secretNamespaces(found, sources, sources.readErrors) : [],
  );
  return (
    <PresetDetailLive
      initial={sources}
      secrets={secrets}
      secretsUnread={secretsUnread(kind, sources.readErrors)}
      kind={kind}
      name={name}
      mode={mode}
      actions={{
        previewChange: previewPresetChange,
        applyChange: applyPresetChange,
      }}
    />
  );
}
