import "server-only";
import { z } from "zod";

/** HOST_COOKIE are the attributes of each cookie of the login. A browser takes a cookie with a __Host- name only with secure and this path, also when the cookie is removed. */
export const HOST_COOKIE = {
  path: "/",
  secure: true,
  httpOnly: true,
  sameSite: "lax",
} as const;

/** SIGN_IN_COOKIE holds the SignInAttempt of the browser, so that a request without a session keeps nothing in the memory of the server. */
export const SIGN_IN_COOKIE = "__Host-fleet-sign-in";

/** SIGN_IN_SECONDS is how long a person has to sign in at the provider. */
export const SIGN_IN_SECONDS = 10 * 60;

/** ACCOUNT_COOKIE names the account that signed in and has no role, for the page that says so. */
export const ACCOUNT_COOKIE = "__Host-fleet-account";

/** ACCOUNT_SECONDS is how long the page of an account without a role can name it. */
export const ACCOUNT_SECONDS = 5 * 60;

const attemptSchema = z.object({
  state: z.string().min(1),
  nonce: z.string().min(1),
  verifier: z.string().min(1),
  returnTo: z.string(),
});

/** SignInAttempt is what the callback needs to check the answer of the provider. verifier is the PKCE code verifier. */
export type SignInAttempt = z.infer<typeof attemptSchema>;

/** encodeAttempt returns the value of SIGN_IN_COOKIE for attempt. */
export function encodeAttempt(attempt: SignInAttempt): string {
  return Buffer.from(JSON.stringify(attempt)).toString("base64url");
}

/** decodeAttempt returns the attempt of the value of SIGN_IN_COOKIE, or undefined when the value is missing or broken. */
export function decodeAttempt(
  value: string | undefined,
): SignInAttempt | undefined {
  try {
    return attemptSchema.parse(
      JSON.parse(Buffer.from(value ?? "", "base64url").toString()),
    );
  } catch {
    return undefined;
  }
}

/** withReturn returns the address page with the parameter return, which returnPath reads. */
export function withReturn(page: string, returnTo: string): string {
  return `${page}?return=${encodeURIComponent(returnTo)}`;
}
