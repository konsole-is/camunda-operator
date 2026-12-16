import { ClassListRoute } from "@/components/setup/server-classes/routes";
import { DATABASE_CLASSES } from "@/lib/serverclass/kinds";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function DatabaseClassesPage() {
  return ClassListRoute({ kind: DATABASE_CLASSES });
}
