import { ManagementDetailLive } from "@/components/setup/management-releases/management";
import { requirePage } from "@/lib/auth/access";
import { loadManagementEditor } from "../management-releases/load";

export const dynamic = "force-dynamic";

export default async function CreateManagementReleasePage() {
  await requirePage("admin");
  return <ManagementDetailLive {...await loadManagementEditor()} />;
}
