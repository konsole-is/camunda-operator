// This module runs in the browser and on the server.
import type { CamundaManagementRelease } from "@/generated/crds/camundamanagementrelease";
import type { Resource } from "@/lib/k8s/kinds";
import type { Running } from "@/lib/fields/plane-urls";
import type { Environment } from "@/generated/crds/environment";
import {
  managementReleaseAllowed,
  parseVersion,
  versionBelow,
} from "@/lib/policy";
import { listOf } from "@/lib/text";

export type { Running } from "@/lib/fields/plane-urls";

export type PlaneVersionField =
  "identity" | "console" | "webModeler" | "hub" | "keycloak";
export type PlaneVersions = Partial<Record<PlaneVersionField, string>>;
export type ManagementRelease = {
  metadata: { name?: string; deletionTimestamp?: unknown };
  spec: Pick<
    CamundaManagementRelease["spec"],
    PlaneVersionField | "databaseServer" | "images"
  >;
};

/** VERSION_LABEL is the name of each app in the copy. */
export const VERSION_LABEL: Record<PlaneVersionField, string> = {
  identity: "Management Identity",
  console: "Console",
  webModeler: "Web Modeler",
  hub: "Hub",
  keycloak: "Keycloak",
};

/** KEYCLOAK_REALM_WARNING is the warning of Keycloak 26.7.0 or later with Management Identity 8.9. */
export const KEYCLOAK_REALM_WARNING =
  "Management Identity 8.9 cannot create its realm in Keycloak 26.7.0 or later. Use a Keycloak version below 26.7.0.";

/** KEYCLOAK_RESTART_WARNING is the warning of a change of the version of a Keycloak that the plane runs. */
export const KEYCLOAK_RESTART_WARNING =
  "Sign-in stops while Keycloak restarts.";

// The limits of pkg/components/camundamanagementcluster/validate.go.
const CAMUNDA_FLOOR = [8, 9, 0];
const KEYCLOAK_FLOOR = [26, 0, 0];
const KEYCLOAK_CEILING = [27, 0, 0];
const KEYCLOAK_REALM_BREAK = [26, 7, 0];

const FIELDS: readonly PlaneVersionField[] = [
  "identity",
  "console",
  "webModeler",
  "hub",
  "keycloak",
];

/** runningFields returns the version fields of the apps that run, in screen order. */
export function runningFields(running: Running): PlaneVersionField[] {
  return FIELDS.filter((field) => field === "identity" || running[field]);
}

export function controlsPlane(
  claim: Resource<"CamundaManagementClusterClaim">,
  plane: Resource<"CamundaManagementCluster">,
): boolean {
  const owner = plane.metadata?.ownerReferences?.find((ref) => ref.controller);
  return Boolean(
    claim.metadata.uid &&
    owner &&
    owner.uid === claim.metadata.uid &&
    owner.kind === claim.kind &&
    owner.apiVersion === claim.apiVersion &&
    owner.name === claim.metadata.name &&
    plane.metadata.namespace === claim.metadata.namespace &&
    plane.metadata.name === claim.metadata.name,
  );
}

export function selectedRelease<T extends ManagementRelease>(
  name: string | undefined,
  releases: readonly T[],
): T | undefined {
  return releases.find(
    (r) => name && r.metadata.name === name && !r.metadata.deletionTimestamp,
  );
}

export function versionsOf(
  release: ManagementRelease | undefined,
  running: Running,
): PlaneVersions {
  const versions: PlaneVersions = {};
  for (const app of runningFields(running)) {
    const version = release?.spec[app]?.version;
    if (version) versions[app] = version;
  }
  return versions;
}

export function releaseMinor(release: ManagementRelease | undefined) {
  return wellFormedMinor(release?.spec.identity?.version);
}

/** An unchanged selection can remain after the environment removes it from the list. */
export function releaseErrors(
  name: string | undefined,
  environment: Environment | undefined,
  release: ManagementRelease | undefined,
  running: Running,
  current?: string,
): string[] {
  if (!name) return ["Pick a management release."];
  if (
    !environment ||
    (name !== current && !managementReleaseAllowed(name, environment))
  )
    return [`The environment does not allow management release ${name}.`];
  if (!release) return [`Management release ${name} does not exist.`];
  const versions = versionsOf(release, running);
  const errors = versionErrors(versions, running);
  const minor = releaseMinor(release);
  if (minor && minor !== "8.9" && minor !== "8.10")
    errors.push("Pick a management release with Identity 8.9 or 8.10.");
  for (const app of ["hub", "console", "webModeler"] as const) {
    const expected = app === "hub" ? "8.10" : "8.9";
    if (
      running[app] &&
      (minor !== expected ||
        (versions[app] && wellFormedMinor(versions[app]) !== expected))
    ) {
      errors.push(
        `${VERSION_LABEL[app]} needs version ${expected} of both the app and Management Identity.`,
      );
    }
  }
  return errors;
}

/** versionErrors returns one error for each running app whose version is missing, malformed, or outside the operator limits. */
export function versionErrors(
  versions: PlaneVersions,
  running: Running,
): string[] {
  return runningFields(running).flatMap(
    (field) => versionError(field, versions[field]) ?? [],
  );
}

/** versionError returns the error of versionErrors for value as the version of field, or undefined when value passes. */
export function versionError(
  field: PlaneVersionField,
  value: string | undefined,
): string | undefined {
  const label = VERSION_LABEL[field];
  if (!value) return `The management release needs a ${label} version.`;
  const parsed = parseVersion(value);
  const keycloak = field === "keycloak";
  if (!parsed) {
    const example = keycloak ? "26.6.4" : "8.9.12";
    return `Enter the ${label} version as major.minor.patch, for example ${example}.`;
  }
  if (keycloak) {
    return versionBelow(parsed, KEYCLOAK_FLOOR) ||
      !versionBelow(parsed, KEYCLOAK_CEILING)
      ? "Keycloak needs a version from 26.0.0 up to, but not including, 27.0.0."
      : undefined;
  }
  return versionBelow(parsed, CAMUNDA_FLOOR)
    ? `${label} needs version 8.9.0 or later.`
    : undefined;
}

/**
 * versionChangeWarnings returns the warnings of a move of the versions of
 * the running apps from before to after, in field order: a Camunda app
 * that moves down or skips a minor, and KEYCLOAK_RESTART_WARNING for any
 * change of the Keycloak version. An app without a version before or after
 * gives no warning, and a malformed version gives no downgrade or skip
 * warning. A warning never blocks a save.
 */
export function versionChangeWarnings(
  before: PlaneVersions,
  after: PlaneVersions,
  running: Running,
): string[] {
  return runningFields(running).flatMap((field) => {
    const from = before[field];
    const to = after[field];
    if (!from || !to || from === to) return [];
    if (field === "keycloak") return [KEYCLOAK_RESTART_WARNING];
    const old = parseVersion(from);
    const next = parseVersion(to);
    if (!old || !next) return [];
    const label = VERSION_LABEL[field];
    if (versionBelow(next, old)) {
      return [
        `${label} moves down from ${from} to ${to}. Camunda documents no downgrade.`,
      ];
    }
    const skips =
      next[0] > old[0] || (next[0] === old[0] && next[1] > old[1] + 1);
    return skips
      ? [
          `${label} skips ${old[0]}.${old[1] + 1}: ${from} to ${to}. Move one minor at a time.`,
        ]
      : [];
  });
}

/**
 * versionMatrixWarning returns a warning when the running Camunda apps with
 * a well-formed version are on more than one minor. It compares the minor
 * only: the apps of one Camunda minor have their own patch lines, as the
 * images table shows. Keycloak is not a Camunda app. A warning never blocks
 * a save.
 */
export function versionMatrixWarning(
  versions: PlaneVersions,
  running: Running,
): string | undefined {
  const apps = runningFields(running).flatMap((field) => {
    const minor =
      field === "keycloak" ? undefined : wellFormedMinor(versions[field]);
    return minor ? [{ label: VERSION_LABEL[field], minor }] : [];
  });
  const minors = [...new Set(apps.map((a) => a.minor))];
  if (minors.length < 2) return undefined;
  return `${listOf(apps.map((a) => a.label))} run on different minors: ${minors.join(", ")}. Camunda supports them together on one minor only.`;
}

/**
 * versionWarnings returns KEYCLOAK_REALM_WARNING when Keycloak runs at
 * 26.7.0 or later with Management Identity 8.9. A warning never blocks the
 * step.
 */
export function versionWarnings(
  versions: PlaneVersions,
  running: Pick<Running, "keycloak">,
): string[] {
  if (!running.keycloak) return [];
  const identity = parseVersion(versions.identity);
  const keycloak = parseVersion(versions.keycloak);
  return identity?.[0] === 8 &&
    identity[1] === 9 &&
    keycloak &&
    !versionBelow(keycloak, KEYCLOAK_REALM_BREAK)
    ? [KEYCLOAK_REALM_WARNING]
    : [];
}

// wellFormedMinor gives the minor only of a version of the form
// major.minor.patch, the form that the operator reads, as numbers: 8.09.1
// gives 8.9. minorOf of lib/merge keeps the digits as written.
function wellFormedMinor(version: string | undefined): string | undefined {
  const parsed = parseVersion(version);
  return parsed && `${parsed[0]}.${parsed[1]}`;
}
