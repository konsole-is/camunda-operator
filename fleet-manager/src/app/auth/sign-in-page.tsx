import { redirect } from "next/navigation";
import { SignInCard, type SignInState } from "@/components/auth/sign-in-card";
import { authConfig } from "@/lib/auth/config";
import { returnPath } from "@/lib/auth/return-path";
import { withReturn } from "@/lib/auth/sign-in";

type Props = {
  searchParams: Promise<{ return?: string | string[] }>;
};

/** signInPage returns the page of state. Its button starts a sign-in that goes back to the parameter return. An app without login has no such page, so it opens Fleet. */
export function signInPage(state: SignInState) {
  return async function SignInPage({ searchParams }: Props) {
    const { issuerUrl } = authConfig() ?? redirect("/fleet");
    const returnTo = returnPath((await searchParams).return);
    return (
      <SignInCard
        state={state}
        provider={new URL(issuerUrl).host}
        href={withReturn("/auth/sign-in", returnTo)}
      />
    );
  };
}
