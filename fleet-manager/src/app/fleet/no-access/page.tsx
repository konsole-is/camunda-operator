import Link from "next/link";
import { Button } from "@/components/ui/button";
import { requirePage } from "@/lib/auth/access";

export default async function NoAccessPage() {
  await requirePage("cluster-manager");
  return (
    <div className="flex max-w-[60ch] flex-col items-start gap-4">
      <h1 className="font-heading text-3xl font-bold tracking-[-0.02em]">
        Setup is for admins
      </h1>
      <p className="text-text-2">
        Your role is cluster manager. You can create and change clusters and
        management planes, but only an admin can change environments, presets,
        releases, connections, and settings.
      </p>
      <Button asChild variant="outline">
        <Link href="/fleet">Go to Fleet</Link>
      </Button>
    </div>
  );
}
