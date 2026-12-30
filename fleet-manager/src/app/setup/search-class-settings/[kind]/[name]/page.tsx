import { ECKSettingsEditorLive } from "@/components/setup/search-classes/eck-settings-editor";
import { ClassSettingsRoute } from "@/components/setup/server-classes/routes";
import { requirePage } from "@/lib/auth/access";
import { SEARCH_CLASSES } from "@/lib/serverclass/kinds";
import { applySettingsChange, previewSettingsChange } from "../../actions";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function SearchClassSettingsPage({
  params,
}: PageProps<"/setup/search-class-settings/[kind]/[name]">) {
  await requirePage("admin");
  const { kind, name } = await params;
  return ClassSettingsRoute({
    kind: SEARCH_CLASSES,
    settingsKind: kind,
    name,
    Editor: ECKSettingsEditorLive,
    actions: {
      previewChange: previewSettingsChange,
      applyChange: applySettingsChange,
    },
  });
}
