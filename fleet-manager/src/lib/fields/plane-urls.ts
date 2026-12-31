import { PLANE_URL_FIELDS } from "./slots";

/** Running says which of the optional apps run. Identity always runs. */
export type Running = {
  keycloak: boolean;
  console: boolean;
  webModeler: boolean;
  hub: boolean;
};

/** PlaneUrlId names one URL of a plane. */
export type PlaneUrlId =
  | "keycloak"
  | "identity"
  | "console"
  | "webModeler"
  | "webModelerWebsockets"
  | "hub"
  | "hubWebsockets";

/**
 * PlaneUrlField is one URL of a running app: names is its path under
 * spec.management of the claim, suffix the fixed path that an access
 * option gives it, and label and placeholder its copy.
 */
export type PlaneUrlField = {
  id: PlaneUrlId;
  label: string;
  names: readonly string[];
  suffix: string;
  placeholder: string;
};

/** PLANE_URL_LABEL is the name of the app of each URL of a plane. */
export const PLANE_URL_LABEL: Record<PlaneUrlId, string> = {
  keycloak: "Keycloak",
  identity: "Management Identity",
  console: "Console",
  webModeler: "Web Modeler",
  hub: "Hub",
  hubWebsockets: "Hub websockets",
  webModelerWebsockets: "Web Modeler websockets",
};

export const EXAMPLE_HOST = "https://management.example.com";

/**
 * planeUrlFields returns the URL fields of the running apps, from
 * PLANE_URL_FIELDS, in their order.
 */
export function planeUrlFields(running: Running): PlaneUrlField[] {
  return PLANE_URL_FIELDS.flatMap((row) => {
    // The rows name the field of the CamundaManagementCluster. The claim
    // holds it under spec.management.
    const names = row.names.slice(1);
    const id = planeUrlIdOf(names);
    const app =
      id === "webModelerWebsockets"
        ? "webModeler"
        : id === "hubWebsockets"
          ? "hub"
          : id;
    const runs = app === "identity" || running[app];
    if (!runs) return [];
    const suffix = row.suffix ?? "";
    return [
      {
        id,
        label: PLANE_URL_LABEL[id],
        names,
        suffix,
        placeholder: `${EXAMPLE_HOST}${suffix}`,
      },
    ];
  });
}

export function planeUrlIdOf(names: readonly string[]): PlaneUrlId {
  if (names[0] === "identityProvider") return "keycloak";
  if (names.at(-1) === "websocketsExternalUrl")
    return names[0] === "hub" ? "hubWebsockets" : "webModelerWebsockets";
  return names[0] as PlaneUrlId;
}
