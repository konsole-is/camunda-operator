import { ManagementDetailLive } from "@/components/setup/management-releases/management";
import { loadManagementEditor } from "../management-releases/load";

export const dynamic = "force-dynamic";

export default async function CreateManagementReleasePage() {
  return <ManagementDetailLive {...await loadManagementEditor()} />;
}
