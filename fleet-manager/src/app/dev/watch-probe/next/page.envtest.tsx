import { requirePage } from "@/lib/auth/access";

export default async function WatchProbeNextPage() {
  await requirePage("cluster-manager");
  return (
    <main className="mx-auto max-w-[1280px] px-4 py-6 md:px-8">
      <h1 className="font-heading text-3xl font-bold">Navigation done</h1>
    </main>
  );
}
