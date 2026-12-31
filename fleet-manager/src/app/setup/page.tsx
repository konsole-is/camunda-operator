import { requirePage } from "@/lib/auth/access";

// A prerender has no person, so the guard must run on each request.
export const dynamic = "force-dynamic";

export default async function SetupPage() {
  await requirePage("admin");
  return (
    <h1 className="font-heading text-3xl font-bold tracking-[-0.02em]">
      Setup
    </h1>
  );
}
