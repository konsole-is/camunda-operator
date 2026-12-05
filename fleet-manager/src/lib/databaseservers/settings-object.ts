// This module runs in the browser and on the server.
import type { SettingsRef } from "./classes";

/**
 * CLASS_SETTINGS_READ_LABEL is the label of a ClusterRole that the
 * ClusterRole of the fleet manager chart for class settings aggregates. A
 * plugin chart gives the fleet manager the right to read its settings kind
 * with a ClusterRole that has this label with the value "true".
 */
export const CLASS_SETTINGS_READ_LABEL = "fleet.camunda.io/read-class-settings";

/**
 * SettingsRead is the result of one read of a settings object of a kind
 * that the fleet manager does not know. ref is the reference that was read.
 * read holds the object as YAML without metadata.managedFields, and readAt
 * the time of the read. refused holds why the fleet manager does not send
 * the read at all. failed holds the message of any other failure.
 */
export type SettingsRead = { ref: SettingsRef } & (
  | { state: "read"; yaml: string; readAt: string }
  | { state: "refused"; reason: string }
  | { state: "not-installed" }
  | { state: "namespaced" }
  | { state: "missing" }
  | { state: "forbidden" }
  | { state: "failed"; message: string }
);

/** APIResource is one resource of an APIResourceList of the discovery API. */
export type APIResource = { name: string; kind: string; namespaced: boolean };

/** APIResourceList is the answer of the discovery API for one group version. */
export type APIResourceList = { resources?: readonly APIResource[] };

/**
 * resourceOf returns the resource of discovery that serves kind, with its
 * plural name and whether it is namespaced. A subresource, such as
 * widgets/status, never matches. It returns undefined when no resource
 * serves kind.
 */
export function resourceOf(
  discovery: APIResourceList,
  kind: string,
): { name: string; namespaced: boolean } | undefined {
  const found = discovery.resources?.find(
    (r) => r.kind === kind && !r.name.includes("/"),
  );
  return found && { name: found.name, namespaced: found.namespaced };
}

const DNS_SUBDOMAIN =
  /^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$/;

/**
 * settingsRefusal returns why the fleet manager does not read the object
 * ref, or undefined when it may send the read. It refuses a Secret of any
 * group and each kind of the Kubernetes core API group "", so that no class
 * can make the page show a Secret. It also refuses a group or a name that is
 * not a DNS subdomain, because the read puts both into the path of the
 * request.
 */
export function settingsRefusal(ref: SettingsRef): string | undefined {
  if (ref.group === "" || ref.kind === "Secret") {
    return "The fleet manager does not read a Secret or a kind of the Kubernetes core API group (apiVersion: v1).";
  }
  if (!DNS_SUBDOMAIN.test(ref.group)) {
    return `The group ${ref.group} is not the name of an API group.`;
  }
  if (!DNS_SUBDOMAIN.test(ref.name)) {
    return `The name ${ref.name} is not the name of an object.`;
  }
  return undefined;
}
