import "server-only";
import type { AuthConfig } from "./config";
import type { Role } from "./person";

/** roleOf returns the role that the groups claim of a person gives, or undefined for none. A group counts only when it is exactly the one of config. */
export function roleOf(claim: unknown, config: AuthConfig): Role | undefined {
  const groups = groupsOf(claim);
  const { adminGroup, clusterManagerGroup } = config;
  if (groups.includes(adminGroup)) return "admin";
  if (clusterManagerGroup && groups.includes(clusterManagerGroup))
    return "cluster-manager";
  return undefined;
}

/** groupsOf returns the strings of a groups claim, which is a string or a list. Anything else holds no group. */
export function groupsOf(claim: unknown): string[] {
  const values: unknown[] = Array.isArray(claim) ? claim : [claim];
  return values.filter((value) => typeof value === "string");
}
