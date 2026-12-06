import { notFound } from "next/navigation";
import { ClassDetailLive } from "@/components/setup/database-classes/class-detail";
import { loadDatabaseClass } from "./load";

// The page reads the cache of the server, and the settings object of a kind
// that the fleet manager does not know. A static prerender would call the
// API server at build time.
export const dynamic = "force-dynamic";

export default async function DatabaseClassPage({
  params,
}: PageProps<"/setup/database-classes/[name]">) {
  const { name } = await params;
  const loaded = await loadDatabaseClass(name);
  if (!loaded) notFound();
  return (
    <ClassDetailLive name={name} initial={loaded.initial} read={loaded.read} />
  );
}
