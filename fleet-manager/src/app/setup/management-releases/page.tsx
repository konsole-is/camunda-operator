import { ManagementListLive } from "@/components/setup/management-releases/management";
import { requirePage } from "@/lib/auth/access";
import { loadManagementReleases } from "./load";

export const dynamic = "force-dynamic";

export default async function ManagementReleasesPage() {
  await requirePage("admin");
  return <ManagementListLive {...await loadManagementReleases()} />;
}
