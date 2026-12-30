// This module runs in the browser and on the server.
import { PLANE_URL_FIELDS } from "@/lib/fields/slots";
import type { Resource } from "@/lib/k8s/kinds";
import {
  type PlaneUrlId,
  type PlaneUrlField,
  planeUrlIdOf,
  EXAMPLE_HOST,
} from "@/lib/fields/plane-urls";
export {
  type PlaneUrlId,
  type PlaneUrlField,
  PLANE_URL_LABEL,
  planeUrlFields,
} from "@/lib/fields/plane-urls";

// DOT_SEGMENT is the rule of the CRD: browsers remove a . or .. segment,
// and the operator does not.
const DOT_SEGMENT = /^[^?#]*\/[.][.]?([/?#]|$)/;

const RAW_URL = /^(https?):\/\/[^/?#]+(.*)$/i;

/**
 * planeExternalUrls returns the external URL of each app as the spec of
 * plane holds it. An app without a URL, or with a value that is not a
 * non-empty string, has no entry. It is empty without a plane.
 */
export function planeExternalUrls(
  plane: Resource<"CamundaManagementCluster"> | undefined,
): Partial<Record<PlaneUrlId, string>> {
  const urls: Partial<Record<PlaneUrlId, string>> = {};
  for (const row of PLANE_URL_FIELDS) {
    // names starts with "spec".
    const value = row.names.reduce<unknown>(
      (at, name) =>
        typeof at === "object" && at !== null
          ? (at as Record<string, unknown>)[name]
          : undefined,
      plane,
    );
    if (typeof value === "string" && value !== "") {
      urls[planeUrlIdOf(row.names.slice(1))] = value;
    }
  }
  return urls;
}

/** accessUrls returns prefix + host + suffix of each field, as the claim controller writes them. */
export function accessUrls(
  host: string,
  fields: readonly PlaneUrlField[],
): Partial<Record<PlaneUrlId, string>> {
  return Object.fromEntries(
    fields.map((f) => [f.id, `https://${host}${f.suffix}`]),
  );
}

/**
 * urlErrors returns the errors of the typed URLs of "No access from
 * outside", at most one for each field, in field order. The rules are the
 * rules of the CRD for each field.
 */
export function urlErrors(
  urls: Partial<Record<PlaneUrlId, string>>,
  fields: readonly PlaneUrlField[],
): string[] {
  return fields.flatMap((field) => {
    const error = urlError(urls[field.id] ?? "", field);
    return error ? [error] : [];
  });
}

function urlError(value: string, field: PlaneUrlField): string | undefined {
  const name = `The ${field.label} URL`;
  if (value === "") return `Enter the ${field.label} URL.`;
  // The CRD checks the text as typed. The URL parser of the browser
  // repairs and normalizes it, so it can accept text that the CRD refuses.
  const raw = RAW_URL.exec(value);
  if (!raw || !URL.canParse(value) || new URL(value).hostname === "") {
    return `${name} must be an http or https URL.`;
  }
  const scheme = raw[1].toLowerCase();
  const path = raw[2].split(/[?#]/)[0];
  if (value.includes("\\")) return `${name} must carry no backslash.`;
  if (field.id === "keycloak") {
    if (value.includes("?") || value.includes("#")) {
      return `${name} must carry no query and no fragment.`;
    }
    return path === "/auth"
      ? undefined
      : `${name} must end in /auth, for example ${EXAMPLE_HOST}/auth.`;
  }
  if (value.includes("%")) {
    return `${name} must carry no percent-encoded character.`;
  }
  if (DOT_SEGMENT.test(value)) {
    return `${name} must carry no . or .. path segment.`;
  }
  if (field.id === "identity" && scheme === "http") {
    return path === "" || path === "/"
      ? undefined
      : `${name} needs https when it has a path.`;
  }
  return undefined;
}
