import type { ScopeEnv } from "@/components/setup/releases/env";
import { LAST_APPLIED_ANNOTATION, isDNSSubdomain } from "@/lib/labels";
import { parseVersion } from "@/lib/policy";
import { envOf, PROCESSES, type Process } from "@/lib/planes/release-processes";
import { controlsPlane, versionWarnings } from "@/lib/planes/versions";
import { managementReleaseUsers } from "@/lib/usage";
import { refKey } from "@/lib/write/refs";
import type { Change } from "@/lib/write/types";
import {
  APP_LABELS,
  APPS,
  type App,
  type ManagementData,
  type Release,
} from "./model";
import { projectVersions, versionChanges } from "./rollout";

const registryLabel = "[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?";
const host = String.raw`(${registryLabel}(\.${registryLabel})*|\[[a-fA-F0-9:]+\])`;
const repository = `(${host}(:[0-9]+)?/)?[a-z0-9]+(([._/]|__|-+)[a-z0-9]+)*`;
const tag = ":[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}";
const digest =
  "@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128})";
const pinnedImage = new RegExp(`^${repository}(${tag}|(${tag})?${digest})$`);

type Spec = Release["spec"];
export type Draft = { name: string; spec: Spec };

export function draftOf(release?: Release): Draft {
  return {
    name: release?.metadata.name ?? "",
    spec: release?.spec ?? { identity: { version: "" } },
  };
}

/** Keep other processes and the version when an editor clears its own lists. */
export function withEnv(spec: Spec, process: Process, patch: ScopeEnv): Spec {
  const { app, service } = process;
  const { extraEnv, extraEnvFrom } = { ...envOf(spec, process), ...patch };
  const env = {
    ...(extraEnv?.length && { extraEnv }),
    ...(extraEnvFrom?.length && { extraEnvFrom }),
  };
  if (!service)
    return withBlock(spec, app, { version: spec[app]?.version ?? "", ...env });
  const block = {
    version: "",
    ...spec[app],
    [service]: Object.keys(env).length ? env : undefined,
  };
  return withBlock(spec, app, block);
}

export function withVersion(
  spec: Spec,
  app: App | "databaseServer",
  version: string,
): Spec {
  return withBlock(spec, app, { ...spec[app], version });
}

function withBlock(
  spec: Spec,
  app: App | "databaseServer",
  block: { version: string },
): Spec {
  if (app !== "identity" && !Object.values(block).some(Boolean)) {
    const next = { ...spec };
    delete next[app];
    return next;
  }
  return { ...spec, [app]: block };
}

export function withPin(
  spec: Spec,
  field: Process["image"],
  value: string,
): Spec {
  const { images: before, ...rest } = spec;
  const images = { ...before, [field]: value };
  if (!value) delete images[field];
  return Object.keys(images).length ? { ...rest, images } : rest;
}

export function draftErrors(
  { name, spec }: Draft,
  taken: string[],
): Record<string, string> {
  const errors: Record<string, string> = {};
  if (!name) errors.name = "Give the management release a name.";
  else if (taken.includes(name))
    errors.name = "A management release with this name exists.";
  else if (!isDNSSubdomain(name))
    errors.name =
      "Use lowercase letters, digits, hyphens and dots. Start and end each part with a letter or digit.";
  for (const app of APPS) {
    if ((app === "identity" || spec[app]) && !parseVersion(spec[app]?.version))
      errors[app] =
        `Give ${APP_LABELS[app]} a version such as ${app === "keycloak" ? "26.6.4" : "8.10.7"}.`;
  }
  if (spec.databaseServer && !/^\d+$/.test(spec.databaseServer.version))
    errors.databaseServer = "Use a PostgreSQL major such as 17.";
  for (const { app, image, label } of PROCESSES) {
    const pin = spec.images?.[image];
    if (pin && !pinnedImage.test(pin))
      errors["image." + image] =
        `The ${label} image needs a repository with an explicit tag or digest. Leave out the URL scheme.`;
    else if (pin && !spec[app]?.version)
      errors["image." + image] =
        `The ${label} image needs a ${APP_LABELS[app]} version.`;
  }
  const reserved = spec.identity.extraEnv?.find(
    (v) => v.name === "KEYCLOAK_URL" || v.name === "KEYCLOAK_REALM",
  );
  if (reserved) errors.env = `Identity sets ${reserved.name}. Remove it here.`;
  return errors;
}

export function saveChange({ name, spec }: Draft, live?: Release): Change {
  const kind = "CamundaManagementRelease";
  const key = refKey({ kind, name });
  const labels = live?.metadata.labels;
  const annotations = { ...live?.metadata.annotations };
  delete annotations[LAST_APPLIED_ANNOTATION];
  return {
    intent: `${live ? "Change" : "Create"} the management release ${name}`,
    apply: [
      {
        kind,
        apiVersion: "core.camunda.io/v1",
        metadata: {
          name,
          ...(labels && { labels }),
          ...(Object.keys(annotations).length && { annotations }),
        },
        spec,
      },
    ],
    ...(live
      ? { preconditions: { [key]: live.metadata.resourceVersion! } }
      : { create: [key] }),
  };
}

export function effectsOf(
  { name, spec }: Draft,
  data: ManagementData,
): string[] {
  const users = managementReleaseUsers(name, data);
  const changes = data.planes
    .filter((p) => p.spec.releaseRef === name)
    .map((plane) => {
      const change = projectVersions(plane, spec);
      const warnings = [...change.incompatible];
      if (change.lowered.length) {
        const apps = change.lowered.map((app) => APP_LABELS[app]).join(", ");
        if (
          parseVersion(change.current.identity)?.[1] === 10 &&
          parseVersion(change.target.identity)?.[1] === 9
        )
          warnings.push(
            "Returning to 8.9 needs manual recovery. Suspend the plane and restore the databases before resuming.",
          );
        else if (data.claims.some((claim) => controlsPlane(claim, plane)))
          warnings.push(`Confirm a downgrade of ${apps} on the Rollout tab.`);
        else
          warnings.push(
            `Confirm a downgrade of ${apps} on the plane with the camunda.io/allow-version-downgrade annotation.`,
          );
      }
      return `${plane.metadata.namespace}/${plane.metadata.name} · ${versionChanges(change).join(", ")}. ${warnings.join(" ")}`;
    });
  const databases = data.databaseServers
    .filter((s) => s.spec.managementReleaseRef === name)
    .map((server) => {
      const key = `${server.metadata.namespace}/${server.metadata.name}`;
      const running = server.status?.version;
      const target = server.spec.version || spec.databaseServer?.version;
      if (server.spec.version)
        return `${key} keeps inline PostgreSQL ${target}.`;
      if (!target) return `${key} needs a PostgreSQL major.`;
      if (!running)
        return `${key} has no reported PostgreSQL version. The target is ${target}.`;
      return running === target
        ? `${key} stays on PostgreSQL ${target}.`
        : `${key} runs PostgreSQL ${running} and refuses ${target}. Move its data to another server. App changes can still apply.`;
    });
  const warnings = versionWarnings(
    { identity: spec.identity.version, keycloak: spec.keycloak?.version },
    { keycloak: Boolean(spec.keycloak) },
  );
  return [...warnings, ...users, ...changes, ...databases];
}
