import "server-only";
import type { AuthConfig } from "./config";
import type { Role } from "./person";

/** roleOf returns the role that the groups claim of a person gives, or undefined for none. A group counts only when it is exactly the one of config. A claim that is not a string or a list of strings gives no role. */
export function roleOf(claim: unknown, config: AuthConfig): Role | undefined {
  const groups = groupsOf(claim);
  if (Array.isArray(claim) && groups.length < claim.length) return undefined;
  const { adminGroup, clusterManagerGroup } = config;
  if (groups.includes(adminGroup)) return "admin";
  if (clusterManagerGroup && groups.includes(clusterManagerGroup))
    return "cluster-manager";
  return undefined;
}

/** groupsOf returns the strings of a groups claim, so that a log can name them. A claim with other values can hold strings and still give no role. */
export function groupsOf(claim: unknown): string[] {
  const values: unknown[] = Array.isArray(claim) ? claim : [claim];
  return values.filter((value) => typeof value === "string");
}
