import { CircleAlert } from "lucide-react";
import type { ReactNode } from "react";
import { Logo } from "@/components/fleet/logo";
import { ThemeSwitch } from "@/components/fleet/theme-switch";
import { Button } from "@/components/ui/button";

/** SignInState is what a page of sign-in tells the person. */
export type SignInState =
  | "signed-out"
  | "session-ended"
  | "unreachable"
  | "failed"
  | "signed-in"
  | "no-access";

type Content = {
  title: string;
  problem?: string;
  text: ReactNode;
  button?: string;
};

/**
 * SignInCard is a whole page of sign-in, without the navigation of the app.
 * provider is the host of the login provider. account is the name of the
 * account of the state no-access. href is the address of the button, which
 * the state signed-in does not have. It needs a ThemeProvider above it.
 */
export function SignInCard({
  state,
  provider,
  account,
  href,
}: {
  state: SignInState;
  provider: string;
  account?: string;
  href?: string;
}) {
  const { title, problem, text, button } = contentOf(state, provider, account);
  return (
    <div className="flex min-h-dvh flex-col bg-bg text-text">
      <div className="flex justify-end p-4">
        <ThemeSwitch />
      </div>
      <main className="flex flex-1 items-start justify-center px-4 pt-[12vh]">
        <div className="flex w-full max-w-[420px] flex-col gap-5 rounded-xl border border-border bg-panel p-7 shadow-lg">
          <Logo />
          <h1 className="font-heading text-2xl font-bold tracking-[-0.02em]">
            {title}
          </h1>
          {problem && (
            <p className="flex items-start gap-2 rounded-lg border border-border bg-panel-2 px-3 py-2.5 text-sm text-text">
              <CircleAlert
                aria-hidden
                className="mt-0.5 size-4 shrink-0 text-bad"
              />
              {problem}
            </p>
          )}
          <div className="flex flex-col gap-5 text-sm wrap-anywhere text-text-2">
            {text}
          </div>
          {button && (
            <Button
              asChild
              size="lg"
              variant={state === "no-access" ? "outline" : "default"}
              className="w-full"
            >
              {/* The address leads to another host, so the router cannot open it. */}
              <a href={href}>{button}</a>
            </Button>
          )}
        </div>
      </main>
    </div>
  );
}

function contentOf(
  state: SignInState,
  provider: string,
  account: string | undefined,
): Content {
  const tryAgain = (
    <p>
      Try again in a moment. If the problem stays, tell the person who runs the
      fleet manager.
    </p>
  );
  switch (state) {
    case "signed-out":
      return {
        title: "You are signed out",
        text: <p>You can still be signed in at {provider}.</p>,
        button: "Sign in again",
      };
    case "session-ended":
      return {
        title: "Your session ended",
        text: (
          <p>
            A session lasts 8 hours. Sign in to go back to the page that you had
            open.
          </p>
        ),
        button: "Sign in again",
      };
    case "unreachable":
      return {
        title: "Sign in",
        problem: `The login provider ${provider} does not answer.`,
        text: tryAgain,
        button: "Try again",
      };
    case "failed":
      return {
        title: "Sign in",
        problem: "The sign-in did not finish.",
        text: tryAgain,
        button: "Try again",
      };
    case "signed-in":
      return { title: "You are signed in", text: <p>Close this tab.</p> };
    case "no-access":
      return {
        title: "No access",
        text: (
          <>
            <p>
              {account ? (
                <>
                  You signed in as{" "}
                  <strong className="text-text">{account}</strong>, but this
                  account
                </>
              ) : (
                "Your account"
              )}{" "}
              is in no group that can use the fleet manager.
            </p>
            <p>
              Ask the person who runs the fleet manager to add you to a group.
              Then sign in again.
            </p>
          </>
        ),
        button: "Sign in with another account",
      };
  }
}
