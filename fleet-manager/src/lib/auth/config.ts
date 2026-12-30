// This module does not import "server-only". The instrumentation hook
// imports it, and Next.js does not compile the hook with the react-server
// condition, so that package throws there.

/** AuthConfig is how people sign in through an OIDC provider. */
export type AuthConfig = {
  /** externalUrl is the origin that people open, without a slash at its end. */
  externalUrl: string;
  issuerUrl: string;
  clientId: string;
  clientSecret: string;
  adminGroup: string;
  /** clusterManagerGroup is unset when only admins get in. */
  clusterManagerGroup?: string;
  groupsClaim: string;
  /** scopes are separated by spaces and hold openid. */
  scopes: string;
};

const REQUIRED = [
  "FLEET_EXTERNAL_URL",
  "FLEET_AUTH_ISSUER_URL",
  "FLEET_AUTH_CLIENT_ID",
  "FLEET_AUTH_CLIENT_SECRET",
  "FLEET_AUTH_ADMIN_GROUP",
] as const;

/**
 * authConfigFrom reads the login configuration from the variables of env.
 * It returns undefined, for an app without login, only when none of them is
 * set. The chart always sets FLEET_AUTH_GROUPS_CLAIM and FLEET_AUTH_SCOPES,
 * so those two do not count. A blank variable is unset. It throws an Error
 * that names each missing or wrong variable, and no value.
 */
export function authConfigFrom(
  env: Record<string, string | undefined>,
): AuthConfig | undefined {
  const read = (name: string) => env[name]?.trim() || undefined;
  const clusterManagerGroup = read("FLEET_AUTH_CLUSTER_MANAGER_GROUP");
  const missing = REQUIRED.filter((name) => read(name) === undefined);
  if (missing.length === REQUIRED.length && clusterManagerGroup === undefined)
    return undefined;

  const externalUrl = httpsUrl(read("FLEET_EXTERNAL_URL"));
  const issuerUrl = httpsUrl(read("FLEET_AUTH_ISSUER_URL"));
  const scopes = read("FLEET_AUTH_SCOPES") ?? "openid profile email";
  const problems = missing.map((name) => `${name} is not set`);
  if (!missing.includes("FLEET_EXTERNAL_URL") && externalUrl?.pathname !== "/")
    problems.push(
      "FLEET_EXTERNAL_URL must be an https:// address without a path, a query, or credentials",
    );
  if (!missing.includes("FLEET_AUTH_ISSUER_URL") && !issuerUrl)
    problems.push(
      "FLEET_AUTH_ISSUER_URL must be an https:// address without a query or credentials",
    );
  if (!scopes.split(/\s+/).includes("openid"))
    problems.push("FLEET_AUTH_SCOPES must hold openid");
  if (problems.length > 0)
    throw new Error(
      `The configuration of the login is not complete: ${problems.join(". ")}.`,
    );

  return {
    externalUrl: externalUrl!.origin,
    // A provider compares the issuer as text, so it stays as written.
    issuerUrl: read("FLEET_AUTH_ISSUER_URL")!,
    clientId: read("FLEET_AUTH_CLIENT_ID")!,
    clientSecret: read("FLEET_AUTH_CLIENT_SECRET")!,
    adminGroup: read("FLEET_AUTH_ADMIN_GROUP")!,
    ...(clusterManagerGroup && { clusterManagerGroup }),
    groupsClaim: read("FLEET_AUTH_GROUPS_CLAIM") ?? "groups",
    scopes,
  };
}

/** authConfig is authConfigFrom of the variables of this process. */
export function authConfig(): AuthConfig | undefined {
  return authConfigFrom(process.env);
}

function httpsUrl(value: string | undefined): URL | undefined {
  if (value === undefined || !URL.canParse(value)) return undefined;
  const url = new URL(value);
  const plain =
    url.protocol === "https:" &&
    !url.search &&
    !url.hash &&
    !url.username &&
    !url.password;
  return plain ? url : undefined;
}
