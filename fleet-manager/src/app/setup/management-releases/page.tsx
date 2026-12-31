import { ManagementListLive } from "@/components/setup/management-releases/management";
import { loadManagementReleases } from "./load";

export const dynamic = "force-dynamic";

export default async function ManagementReleasesPage() {
  return <ManagementListLive {...await loadManagementReleases()} />;
}
