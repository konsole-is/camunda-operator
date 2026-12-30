import type { ScopeEnv } from "@/components/setup/releases/env";
import { LAST_APPLIED_ANNOTATION, isDNSSubdomain } from "@/lib/labels";
import { parseVersion } from "@/lib/policy";
import { versionWarnings } from "@/lib/planes/versions";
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

type Spec = Release["spec"];
export type Draft = { name: string; spec: Spec };
type Process = {
  app: App;
  service?: "restapi" | "websockets";
  image: keyof NonNullable<Spec["images"]>;
  label: string;
};

export const PROCESSES: readonly Process[] = [
  { app: "identity", image: "identity", label: "Identity" },
  { app: "keycloak", image: "keycloak", label: "Keycloak" },
  { app: "console", image: "console", label: "Console" },
  {
    app: "webModeler",
    service: "restapi",
    image: "webModelerRestapi",
    label: "Web Modeler REST API",
  },
  {
    app: "webModeler",
    service: "websockets",
    image: "webModelerWebsockets",
    label: "Web Modeler WebSockets",
  },
  {
    app: "hub",
    service: "restapi",
    image: "hubRestapi",
    label: "Hub REST API",
  },
  {
    app: "hub",
    service: "websockets",
    image: "hubWebsockets",
    label: "Hub WebSockets",
  },
];

export function draftOf(release?: Release): Draft {
  return {
    name: release?.metadata.name ?? "",
    spec: release?.spec ?? { identity: { version: "" } },
  };
}

export function envOf(spec: Spec, { app, service }: Process): ScopeEnv {
  if (app === "hub" || app === "webModeler") return spec[app]?.[service!] ?? {};
  return spec[app] ?? {};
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
    if (
      pin &&
      !/^[^@\s]+(:[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}|@(sha256:[a-f0-9]{64}|sha384:[a-f0-9]{96}|sha512:[a-f0-9]{128}))$/.test(
        pin,
      )
    )
      errors["image." + image] =
        `The ${label} image needs an explicit tag or digest.`;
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
      if (change.lowered.length)
        warnings.push(
          `Confirm a downgrade of ${change.lowered.map((app) => APP_LABELS[app]).join(", ")} on the Rollout tab.`,
        );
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
