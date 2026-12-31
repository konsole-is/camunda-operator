import { requirePage } from "@/lib/auth/access";

// A prerender has no person, so the guard must run on each request.
export const dynamic = "force-dynamic";

export default async function WatchProbeNextPage() {
  await requirePage("cluster-manager");
  return (
    <main className="mx-auto max-w-[1280px] px-4 py-6 md:px-8">
      <h1 className="font-heading text-3xl font-bold">Navigation done</h1>
    </main>
  );
}
