import { ClassPageRoute } from "@/components/setup/server-classes/routes";
import { requirePage } from "@/lib/auth/access";
import { DATABASE_CLASSES } from "@/lib/serverclass/kinds";

// The page reads the cache of the server, and the settings object of a kind
// that the fleet manager does not know. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function DatabaseClassPage({
  params,
}: PageProps<"/setup/database-classes/[name]">) {
  await requirePage("admin");
  const { name } = await params;
  return ClassPageRoute({ kind: DATABASE_CLASSES, name });
}
