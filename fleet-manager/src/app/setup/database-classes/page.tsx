import { ClassListLive } from "@/components/setup/database-classes/class-list";
import { loadDatabaseClasses } from "./load";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function DatabaseClassesPage() {
  return <ClassListLive initial={await loadDatabaseClasses()} />;
}
