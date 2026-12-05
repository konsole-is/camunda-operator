import { notFound } from "next/navigation";
import { CloudNativePGSettingsEditorLive } from "@/components/setup/database-classes/cloudnativepg-settings-editor";
import { KNOWN_SETTINGS_KIND } from "@/lib/databaseservers/classes";
import { knownAbsent } from "@/lib/k8s/snapshot";
import { writeMode } from "@/lib/write/writer";
import { loadDatabaseClasses } from "../../../database-classes/load";
import { applySettingsChange, previewSettingsChange } from "../../actions";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function ClassSettingsPage({
  params,
}: PageProps<"/setup/database-class-settings/[kind]/[name]">) {
  const { kind, name } = await params;
  if (kind !== KNOWN_SETTINGS_KIND) notFound();
  const [initial, mode] = await Promise.all([
    loadDatabaseClasses(),
    writeMode().catch(() => undefined),
  ]);
  if (
    knownAbsent(initial.readErrors, KNOWN_SETTINGS_KIND, initial.settings, name)
  ) {
    notFound();
  }
  return (
    <CloudNativePGSettingsEditorLive
      name={name}
      initial={initial}
      mode={mode}
      actions={{
        previewChange: previewSettingsChange,
        applyChange: applySettingsChange,
      }}
    />
  );
}
