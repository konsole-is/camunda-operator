import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { SignInCard } from "@/components/auth/sign-in-card";
import { authConfig } from "@/lib/auth/config";
import { returnPath } from "@/lib/auth/return-path";
import { ACCOUNT_COOKIE, withReturn } from "@/lib/auth/sign-in";
import type { SignInPageProps } from "../sign-in-page";

export const dynamic = "force-dynamic";

export default async function NoAccessPage({ searchParams }: SignInPageProps) {
  const { issuerUrl } = authConfig() ?? redirect("/fleet");
  const returnTo = returnPath((await searchParams).return);
  return (
    <SignInCard
      state="no-access"
      provider={new URL(issuerUrl).host}
      account={(await cookies()).get(ACCOUNT_COOKIE)?.value}
      href={`${withReturn("/auth/sign-in", returnTo)}&account=other`}
    />
  );
}
