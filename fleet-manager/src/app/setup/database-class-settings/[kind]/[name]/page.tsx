import { CloudNativePGSettingsEditorLive } from "@/components/setup/database-classes/cloudnativepg-settings-editor";
import { ClassSettingsRoute } from "@/components/setup/server-classes/routes";
import { requirePage } from "@/lib/auth/access";
import { DATABASE_CLASSES } from "@/lib/serverclass/kinds";
import { applySettingsChange, previewSettingsChange } from "../../actions";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function DatabaseClassSettingsPage({
  params,
}: PageProps<"/setup/database-class-settings/[kind]/[name]">) {
  await requirePage("admin");
  const { kind, name } = await params;
  return ClassSettingsRoute({
    kind: DATABASE_CLASSES,
    settingsKind: kind,
    name,
    Editor: CloudNativePGSettingsEditorLive,
    actions: {
      previewChange: previewSettingsChange,
      applyChange: applySettingsChange,
    },
  });
}
