import { redirect } from "next/navigation";
import { requirePage } from "@/lib/auth/access";

export default async function Home() {
  await requirePage("cluster-manager");
  redirect("/fleet");
}
