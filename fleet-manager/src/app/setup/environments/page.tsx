import { EnvironmentListLive } from "@/components/setup/environments/environment-list";
import { requirePage } from "@/lib/auth/access";
import { loadEnvironments } from "./load";

// The page reads the cache of the server. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function EnvironmentsPage() {
  await requirePage("admin");
  return <EnvironmentListLive initial={await loadEnvironments()} />;
}
