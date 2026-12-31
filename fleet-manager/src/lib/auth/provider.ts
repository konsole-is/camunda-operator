import "server-only";
import * as oidc from "openid-client";
import type { AuthConfig } from "./config";
import type { SignInAttempt } from "./sign-in";

const TIMEOUT_SECONDS = 10;

/** SignInError is a sign-in that the provider did not complete. The message holds no token, no code, and no secret, so a log can hold it. */
export class SignInError extends Error {
  /** unreachable says that the provider did not answer, or that its address does not lead to a provider. */
  readonly unreachable: boolean;

  constructor(message: string, unreachable: boolean) {
    super(message);
    this.name = "SignInError";
    this.unreachable = unreachable;
  }
}

/** Claims are what the provider says about a person. sub is never empty. */
export type Claims = { sub: string; [claim: string]: unknown };

/**
 * startSignIn returns the address of the provider that signs a person in,
 * and the attempt that finishSignIn needs. With otherAccount, the provider
 * asks for an account also when it knows the browser. It throws SignInError
 * when the provider does not answer within 10 s.
 */
export async function startSignIn(
  config: AuthConfig,
  { returnTo, otherAccount }: { returnTo: string; otherAccount: boolean },
): Promise<{ url: URL; attempt: SignInAttempt }> {
  // The browser goes to the provider next, so an outage must show here, also
  // when the endpoints are known.
  const provider = await discover(config);
  const attempt = {
    state: oidc.randomState(),
    nonce: oidc.randomNonce(),
    verifier: oidc.randomPKCECodeVerifier(),
    returnTo,
  };
  try {
    const url = oidc.buildAuthorizationUrl(provider, {
      redirect_uri: callbackUrl(config).href,
      scope: config.scopes,
      state: attempt.state,
      nonce: attempt.nonce,
      code_challenge: await oidc.calculatePKCECodeChallenge(attempt.verifier),
      code_challenge_method: "S256",
      ...(otherAccount && { prompt: "login" }),
    });
    return { url, attempt };
  } catch (error) {
    throw new SignInError(textOf(error), true);
  }
}

/**
 * finishSignIn checks the answer of the provider against attempt, and
 * returns the claims of the person. query is the query of the callback. The
 * claims are those of the ID token. When it does not hold the groups claim
 * of config, they are also those of UserInfo. It throws SignInError when a
 * check fails, or when the provider needs more than 10 s for all its answers.
 */
export async function finishSignIn(
  config: AuthConfig,
  query: string,
  attempt: SignInAttempt,
): Promise<Claims> {
  let timer: NodeJS.Timeout | undefined;
  // The timeout of the library starts again for each request.
  const late = new Promise<never>((_, reject) => {
    timer = setTimeout(
      () => reject(new SignInError("the provider answers too slowly", true)),
      TIMEOUT_SECONDS * 1000,
    );
  });
  try {
    return await Promise.race([claimsOf(config, query, attempt), late]);
  } finally {
    clearTimeout(timer);
  }
}

async function claimsOf(
  config: AuthConfig,
  query: string,
  attempt: SignInAttempt,
): Promise<Claims> {
  const provider = known ?? (await discover(config));
  const answer = callbackUrl(config);
  answer.search = query;
  try {
    const tokens = await oidc.authorizationCodeGrant(provider, answer, {
      expectedState: attempt.state,
      expectedNonce: attempt.nonce,
      pkceCodeVerifier: attempt.verifier,
      idTokenExpected: true,
    });
    const claims = tokens.claims()!;
    if (!claims.sub) throw new Error("the ID token names no person");
    if (
      Object.hasOwn(claims, config.groupsClaim) ||
      !provider.serverMetadata().userinfo_endpoint
    )
      return claims;
    const userInfo = await oidc.fetchUserInfo(
      provider,
      tokens.access_token,
      claims.sub,
    );
    return { ...userInfo, ...claims };
  } catch (error) {
    throw new SignInError(textOf(error), isOutage(error));
  }
}

/** callbackUrl is the redirect address that a person registers at the provider. */
function callbackUrl(config: AuthConfig): URL {
  return new URL("/auth/callback", config.externalUrl);
}

let known: oidc.Configuration | undefined;
let asked: Promise<oidc.Configuration> | undefined;

/** discover asks the provider for its endpoints. Calls at the same time share one request. */
async function discover(config: AuthConfig): Promise<oidc.Configuration> {
  asked ??= oidc
    .discovery(
      new URL(config.issuerUrl),
      config.clientId,
      undefined,
      clientSecret(config.clientSecret),
      {
        timeout: TIMEOUT_SECONDS,
        // The library trusts the TLS connection to the provider, and checks
        // the signature of the ID token only when it is told to.
        execute: [oidc.enableNonRepudiationChecks],
      },
    )
    .finally(() => (asked = undefined));
  try {
    return (known = await asked);
  } catch (error) {
    throw new SignInError(textOf(error), true);
  }
}

/** clientSecret sends the secret in the way that the provider takes. A provider that names no way takes HTTP Basic. */
function clientSecret(secret: string): oidc.ClientAuth {
  const post = oidc.ClientSecretPost(secret);
  const basic = oidc.ClientSecretBasic(secret);
  return (server, ...request) =>
    server.token_endpoint_auth_methods_supported?.includes("client_secret_post")
      ? post(server, ...request)
      : basic(server, ...request);
}

function isOutage(error: unknown): boolean {
  // fetch throws a TypeError when a connection fails.
  return (
    error instanceof TypeError ||
    (error instanceof oidc.ClientError && error.code === "OAUTH_TIMEOUT")
  );
}

/** textOf names what went wrong. The cause of an error of the library can hold a token or a code, so only the error code of the provider and of the network come from below the message. */
function textOf(error: unknown): string {
  if (!(error instanceof Error)) return "unknown error";
  const detail =
    error instanceof oidc.ResponseBodyError ||
    error instanceof oidc.AuthorizationResponseError
      ? error.error
      : error instanceof TypeError
        ? (error.cause as { code?: string } | undefined)?.code
        : undefined;
  return detail ? `${error.message}: ${detail}` : error.message;
}
