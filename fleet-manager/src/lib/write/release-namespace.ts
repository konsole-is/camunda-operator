import "server-only";
import { hasRole, type Person } from "@/lib/auth/person";
import { appNamespace } from "@/lib/settings/keys";
import { refOf } from "./refs";
import type { ApiError, Change } from "./types";

/**
 * releaseNamespaceRefusals gives one Forbidden for each object of change
 * that person cannot write because it is in the namespace of the fleet
 * manager, or is that Namespace. An admin gets none.
 */
export function releaseNamespaceRefusals(
  person: Person,
  change: Change,
): ApiError[] {
  if (hasRole(person, "admin")) return [];
  // That namespace holds the client secret of the login and the Git
  // credentials. A cluster there can load a Secret, and its log can show it.
  const release = appNamespace();
  return [...change.apply.map(refOf), ...(change.delete ?? [])]
    .filter((ref) =>
      ref.kind === "Namespace"
        ? ref.name === release
        : ref.namespace === release,
    )
    .map((ref) => ({
      code: "Forbidden",
      message: `Only an admin can change objects in the namespace ${release} of the fleet manager.`,
      ref,
    }));
}
