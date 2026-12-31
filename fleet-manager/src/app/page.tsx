import { redirect } from "next/navigation";
import { requirePage } from "@/lib/auth/access";

// A prerender has no person, so the guard must run on each request.
export const dynamic = "force-dynamic";

export default async function Home() {
  await requirePage("cluster-manager");
  redirect("/fleet");
}
