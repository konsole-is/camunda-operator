import { ClassPageRoute } from "@/components/setup/server-classes/routes";
import { requirePage } from "@/lib/auth/access";
import { SEARCH_CLASSES } from "@/lib/serverclass/kinds";

// The page reads the cache of the server, and the settings object of a kind
// that the fleet manager does not know. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function SearchClassPage({
  params,
}: PageProps<"/setup/search-classes/[name]">) {
  await requirePage("admin");
  const { name } = await params;
  return ClassPageRoute({ kind: SEARCH_CLASSES, name });
}
