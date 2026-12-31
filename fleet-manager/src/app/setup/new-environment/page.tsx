import { EnvironmentEditorLive } from "@/components/setup/environments/environment-editor";
import { requirePage } from "@/lib/auth/access";
import { writeMode } from "@/lib/write/writer";
import {
  applyEnvironmentChange,
  applyNamespaceLabel,
  previewEnvironmentChange,
  previewNamespaceLabel,
} from "../environments/actions";
import { loadEnvironments } from "../environments/load";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function NewEnvironmentPage() {
  await requirePage("admin");
  const [sources, mode] = await Promise.all([
    loadEnvironments(),
    writeMode().catch(() => undefined),
  ]);
  return (
    <EnvironmentEditorLive
      initial={sources}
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
