import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { SignInCard } from "@/components/auth/sign-in-card";
import { authConfig } from "@/lib/auth/config";
import { ACCOUNT_COOKIE } from "@/lib/auth/sign-in";

export const dynamic = "force-dynamic";

export default async function NoAccessPage() {
  const { issuerUrl } = authConfig() ?? redirect("/fleet");
  return (
    <SignInCard
      state="no-access"
      provider={new URL(issuerUrl).host}
      account={(await cookies()).get(ACCOUNT_COOKIE)?.value}
      href="/auth/sign-in?account=other"
    />
  );
}
