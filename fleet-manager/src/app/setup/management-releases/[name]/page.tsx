import { ManagementDetailLive } from "@/components/setup/management-releases/management";
import { requirePage } from "@/lib/auth/access";
import { loadManagementEditor } from "../load";

export const dynamic = "force-dynamic";

export default async function ManagementReleasePage({
  params,
  searchParams,
}: PageProps<"/setup/management-releases/[name]">) {
  await requirePage("admin");
  const { name } = await params;
  const { tab } = await searchParams;
  return (
    <ManagementDetailLive {...await loadManagementEditor(name)} tab={tab} />
  );
}
