// This module runs in the browser and on the server.
import { POSTGRESQL_FLOOR } from "@/generated/versionfloors";
import type { Resource } from "@/lib/k8s/kinds";
import type { PluginSection } from "@/generated/crds/pluginsection";
import {
  accessPatterns,
  hostConflicts,
  renderHosts,
  takenHosts,
} from "@/lib/claims/hosts";
import {
  type ControllerParameters,
  type StorageDraft,
  draftErrors,
  picksOf,
  resolvedErrors,
  viewSelections,
} from "@/lib/drafts";
import { ACCESS_SECTION } from "@/lib/labels";
import {
  type BuiltinObjects,
  type DeletionChoice,
  type OptionView,
  type PluginSelection,
  type SectionView,
  builtinOption,
  byCodeUnit,
  deletionChoice,
  declaresRelease,
  decodeObject,
  offeredSection,
  resolve,
  withMissingInputs,
} from "@/lib/policy";
import type { ValidationError } from "@/lib/schema";
import { listOf } from "@/lib/text";
import { currentCondition } from "./conditions";
import { runningOf } from "./components";
import type { PlaneContext, PlaneDraft } from "./draft";
import { planeUrlFields, urlErrors } from "./urls";
import { type Running, VERSION_LABEL, selectedRelease } from "./versions";

/** EXISTING_DATABASE_CONFIGS is the built-in registration that names one DatabaseConfig for each app. */
export const EXISTING_DATABASE_CONFIGS = "existing-database-configs";

/** DATABASE_SUFFIX is NameSuffix of pkg/planedatabases: the suffix of each Database that management-database-server makes, by app. */
export const DATABASE_SUFFIX = {
  keycloak: "keycloak",
  identity: "identity",
  webModeler: "web-modeler",
} as const;

const MANAGEMENT_HOST = "managementHostnamePattern";
const CONTRACT_NAME = /^[a-z0-9]([-a-z0-9]*[a-z0-9])?$/;
const DATABASE_APPS = ["keycloak", "identity", "webModeler"] as const;

/** databaseSection returns the section whose slot is managementDatabases. */
export function databaseSection(
  sections: readonly PluginSection[],
): PluginSection | undefined {
  return sections.find((s) => s.spec.slot === "managementDatabases");
}

/** planeSelections returns the selections of draft.storage, section after section. */
export function planeSelections(draft: PlaneDraft): PluginSelection[] {
  return Object.values(draft.storage).flat();
}

/**
 * PlaneSectionViews are the sections of step 4. A section that no
 * PluginSection has is undefined. others are the other sections that apply
 * to a plane claim, by spec.order and then by name.
 */
export type PlaneSectionViews = {
  databases?: SectionView;
  access?: SectionView;
  others?: SectionView[];
};

/** shownViews returns the sections that views holds. */
export function shownViews(views: PlaneSectionViews): SectionView[] {
  return [views.databases, views.access, ...(views.others ?? [])].filter(
    (v) => v !== undefined,
  );
}

/**
 * planeSectionViews returns the sections of step 4 as a plane claim sees
 * them, with builtinOption in the draft namespace and withMissingInputs.
 * A changed backup choice needs a new pick. existing-database-configs
 * omits parameters for apps that do not run.
 * objects are the source kinds of builtinOption, in every namespace.
 */
export function planeSectionViews(
  draft: PlaneDraft,
  ctx: PlaneContext,
  objects: BuiltinObjects,
): PlaneSectionViews {
  const environment = ctx.environments.find(
    (e) => e.metadata.name === draft.environment,
  );
  const context = {
    environment,
    ...(draft.namespace && { namespace: draft.namespace.name }),
    objects,
  };
  const running = runningOf(draft);
  const view = (section: PluginSection | undefined) => {
    if (!section) return undefined;
    const offered = offeredSection(
      section,
      ctx.registrations,
      environment,
      "CamundaManagementClusterClaim",
    );
    return {
      ...offered,
      options: offered.options.map((o) => {
        const option = builtinOption(o, ctx.registrations, context);
        if (option.registration === "management-database-server")
          return currentBackupChoices(
            option,
            draft.storage[offered.name]?.[0],
            draft,
            ctx,
          );
        return runningOption(option, running);
      }),
    };
  };
  const databases = databaseSection(ctx.sections);
  const access = ctx.sections.find((s) => s.metadata.name === ACCESS_SECTION);
  const others = ctx.sections
    .filter(
      (s) =>
        s !== databases &&
        s !== access &&
        s.spec.appliesTo.includes("CamundaManagementClusterClaim"),
    )
    .sort(
      (a, b) =>
        (a.spec.order ?? 0) - (b.spec.order ?? 0) ||
        byCodeUnit(a.metadata.name ?? "", b.metadata.name ?? ""),
    );
  const views = {
    databases: view(databases),
    access: view(access),
    others: others.map((s) => view(s)!),
  };
  const selections = shownViews(views).flatMap((v) =>
    picksOf(draft.storage, v),
  );
  const missing = (v: SectionView) =>
    withMissingInputs(v, selections, ctx.registrations, ctx.sections);
  return {
    databases: views.databases && missing(views.databases),
    access: views.access && missing(views.access),
    others: views.others.map(missing),
  };
}

// A name survives replacement, and an edit can redirect a bucket without
// replacing it. A status update alone must keep the selection valid.
function backupDestination(
  draft: PlaneDraft,
  ctx: PlaneContext,
  name: string,
): string {
  const namespace = draft.namespace?.name;
  const config = ctx.objectStorageConfigs?.find(
    (o) => o.metadata.namespace === namespace && o.metadata.name === name,
  );
  return JSON.stringify([
    namespace,
    name,
    config?.metadata.uid,
    config?.metadata.generation,
  ]);
}

/** planeBackupSettings returns the destination identity and retention, including locked settings. */
export function planeBackupSettings(
  draft: PlaneDraft,
  ctx: PlaneContext,
): { destination?: string; retentionDays?: unknown } {
  const section = databaseSection(ctx.sections)?.metadata.name;
  const database = planeSelections(draft).find((p) => p.section === section);
  if (database?.registration !== "management-database-server") return {};
  const { objectStorageRef, retentionDays } =
    effectiveSelection(database, draft, ctx).parameters ?? {};
  return {
    destination:
      typeof objectStorageRef === "string"
        ? backupDestination(draft, ctx, objectStorageRef)
        : undefined,
    retentionDays,
  };
}

/** backupChoices returns the local destination and days behind the names the user picked. */
export function backupChoices(
  selection: PluginSelection,
  draft: PlaneDraft,
  ctx: PlaneContext,
): NonNullable<PlaneDraft["backupChoices"]> {
  const resolved = effectiveSelection(selection, draft, ctx).parameters;
  const { objectStorageRef, retentionDays } = selection.parameters ?? {};
  const choices: NonNullable<PlaneDraft["backupChoices"]> = {};
  if (
    typeof objectStorageRef === "string" &&
    typeof resolved?.objectStorageRef === "string"
  )
    choices.objectStorageRef = {
      name: objectStorageRef,
      value: backupDestination(draft, ctx, resolved.objectStorageRef),
    };
  if (
    typeof retentionDays === "string" &&
    typeof resolved?.retentionDays === "number"
  )
    choices.retentionDays = {
      name: retentionDays,
      value: resolved.retentionDays,
    };
  return choices;
}

function currentBackupChoices(
  option: OptionView,
  selection: PluginSelection | undefined,
  draft: PlaneDraft,
  ctx: PlaneContext,
): OptionView {
  if (!draft.backupChoices || selection?.registration !== option.registration)
    return option;
  const current = backupChoices(selection, draft, ctx);
  return {
    ...option,
    parameters: option.parameters.map((rule) => {
      if (
        !rule.claimEditable ||
        !rule.allowed ||
        (rule.name !== "objectStorageRef" && rule.name !== "retentionDays")
      )
        return rule;
      const saved = draft.backupChoices?.[rule.name];
      const now = current[rule.name];
      if (!saved || saved.name !== now?.name || saved.value === now.value)
        return rule;
      return {
        ...rule,
        allowed: rule.allowed.filter((choice) => choice.name !== saved.name),
      };
    }),
  };
}

function runningOption(option: OptionView, running: Running): OptionView {
  if (option.registration !== EXISTING_DATABASE_CONFIGS) return option;
  return {
    ...option,
    parameters: option.parameters
      .filter((p) => runs(p.name, running))
      .map((p) =>
        p.name === "webModeler" && running.hub ? { ...p, label: "Hub" } : p,
      ),
  };
}

// runs says whether the app that a parameter of existing-database-configs
// names runs. Management Identity always runs.
function runs(app: string, running: Running): boolean {
  if (app === "keycloak") return running.keycloak;
  if (app === "webModeler") return running.webModeler || running.hub;
  return true;
}

/** accessSelection returns the selection of the access section in draft. */
export function accessSelection(
  draft: PlaneDraft,
): PluginSelection | undefined {
  return planeSelections(draft).find((p) => p.section === ACCESS_SECTION);
}

/**
 * managementHost returns the host that managementHostnamePattern of the
 * access selection gives the plane of draft, with that pattern. It is
 * undefined without an access selection, without its registration, and
 * while the pattern, the name, or the namespace is empty.
 */
export function managementHost(
  draft: PlaneDraft,
  ctx: PlaneContext,
): { host: string; pattern: string } | undefined {
  const selection = accessSelection(draft);
  const registration = ctx.registrations.find(
    (r) => r.metadata.name === selection?.registration,
  );
  if (!registration) return undefined;
  const environment = ctx.environments.find(
    (e) => e.metadata.name === draft.environment,
  );
  const patterns = accessPatterns(registration, environment, selection) ?? {};
  const pattern = patterns[MANAGEMENT_HOST];
  const rendered = renderHosts(
    { [MANAGEMENT_HOST]: pattern },
    draft.name,
    draft.namespace?.name ?? "",
  )[0];
  return rendered && typeof pattern === "string"
    ? { host: rendered.host, pattern }
    : undefined;
}

/**
 * runningSelection returns selection without the parameters of
 * existing-database-configs that name the DatabaseConfig of an app that
 * does not run.
 */
export function runningSelection(
  selection: PluginSelection,
  running: Running,
): PluginSelection {
  if (selection.registration !== EXISTING_DATABASE_CONFIGS) return selection;
  const parameters = Object.fromEntries(
    Object.entries(selection.parameters ?? {}).filter(([app]) =>
      runs(app, running),
    ),
  );
  return {
    section: selection.section,
    registration: selection.registration,
    ...(Object.keys(parameters).length > 0 && { parameters }),
  };
}

/**
 * databaseConfigErrors checks the resolved request, including policy values.
 * A new server needs both backup settings or neither. For existing databases,
 * it reports each running app without a DatabaseConfig and each DatabaseConfig
 * that two running apps share.
 */
export function databaseConfigErrors(
  selection: PluginSelection | undefined,
  running: Running,
): string[] {
  if (selection?.registration === "management-database-server") {
    const { objectStorageRef, retentionDays } = selection.parameters ?? {};
    return (objectStorageRef === undefined) === (retentionDays === undefined)
      ? []
      : ["Set backup storage and retention together."];
  }
  if (selection?.registration !== EXISTING_DATABASE_CONFIGS) return [];
  const parameters = selection.parameters ?? {};
  const apps = new Map<string, string[]>();
  const missing: string[] = [];
  for (const app of DATABASE_APPS) {
    if (!runs(app, running)) continue;
    const name = parameters[app];
    const label =
      VERSION_LABEL[app === "webModeler" && running.hub ? "hub" : app];
    if (typeof name !== "string" || name === "") {
      missing.push(`Pick a DatabaseConfig for ${label}.`);
      continue;
    }
    apps.set(name, [...(apps.get(name) ?? []), label]);
  }
  return [
    ...missing,
    ...[...apps]
      .filter(([, labels]) => labels.length > 1)
      .map(
        ([name, labels]) =>
          `Pick a different DatabaseConfig for each app. ${listOf(labels)} ${labels.length > 2 ? "all" : "both"} use ${name}.`,
      ),
  ];
}

// effectiveSelection returns selection with the parameters that the claim
// gets: SectionCards leaves out a value that equals the policy value.
function effectiveSelection(
  selection: PluginSelection,
  draft: PlaneDraft,
  ctx: PlaneContext,
): PluginSelection {
  const registration = ctx.registrations.find(
    (r) => r.metadata.name === selection.registration,
  );
  if (!registration) return selection;
  const result = resolve({
    environment: ctx.environments.find(
      (e) => e.metadata.name === draft.environment,
    ),
    registrations: [registration],
    selections: [selection],
  });
  const parameters =
    "value" in result ? result.value.requests?.[0]?.parameters : undefined;
  return parameters ? { ...selection, parameters } : selection;
}

/**
 * planeStorageDraft returns the storage part of draft in the shape of the
 * draft checks, with objects, the source kinds of builtinOption.
 */
export function planeStorageDraft(
  draft: PlaneDraft,
  ctx: PlaneContext,
  objects?: BuiltinObjects,
): StorageDraft {
  return {
    kind: "CamundaManagementClusterClaim",
    picks: draft.storage,
    namespace: draft.namespace?.name ?? "",
    environment: ctx.environments.find(
      (e) => e.metadata.name === draft.environment,
    ),
    sections: ctx.sections,
    registrations: ctx.registrations,
    ...(objects && { objects }),
  };
}

/**
 * planeDeletion returns the deletion choice of draft. The selections are
 * those of the sections of planeSectionViews, with the default of a section
 * that the step has not reported yet. objects are as for planeSectionViews.
 */
export function planeDeletion(
  draft: PlaneDraft,
  ctx: PlaneContext,
  objects: BuiltinObjects,
): DeletionChoice {
  const views = shownViews(planeSectionViews(draft, ctx, objects));
  const storage = planeStorageDraft(draft, ctx);
  return deletionChoice(
    draft.deletionPolicy,
    viewSelections(storage, views),
    storage.environment,
    ctx.registrations,
    views,
  );
}

/** contractNameOf is the name of the ManagementAuthConfig of the draft: the typed name, else the claim name. */
export function contractNameOf(draft: PlaneDraft): string {
  return draft.contractName || draft.name;
}

/**
 * contractNameErrors returns the errors of contractNameOf(draft): a name
 * that a ManagementAuthConfig cannot have, a name that another plane
 * claim writes, else a name that a ManagementAuthConfig has. It returns
 * none while the name is empty.
 */
export function contractNameErrors(
  draft: PlaneDraft,
  ctx: PlaneContext,
): string[] {
  const name = contractNameOf(draft);
  if (name === "") return [];
  if (name.length > 253 || !CONTRACT_NAME.test(name)) {
    return [
      "The contract name must be lower case letters, digits, and dashes.",
    ];
  }
  const holder = ctx.planeClaims.find(
    (c) =>
      (c.spec.managementAuthConfigName || c.metadata.name) === name &&
      !(
        c.metadata.namespace === draft.namespace?.name &&
        c.metadata.name === draft.name
      ),
  );
  if (holder) {
    return [
      `The plane ${holder.metadata.namespace}/${holder.metadata.name} writes the contract ${name}. Enter another name.`,
    ];
  }
  return ctx.authConfigs.includes(name)
    ? [`A contract ${name} exists already. Enter another name.`]
    : [];
}

/**
 * storageErrors returns the errors of step 4. sectionErrors are the errors
 * that SectionCards last reported, by section name, and views the sections
 * of planeSectionViews. A plugin value that the policy of the environment or
 * the schema of its registration refuses blocks the step too. With objects,
 * the source kinds of builtinOption in every namespace, each class and
 * config that a request names must exist, a config in the namespace of
 * draft.
 */
export function storageErrors(
  draft: PlaneDraft,
  ctx: PlaneContext,
  sectionErrors: Readonly<Record<string, readonly ValidationError[]>>,
  views: PlaneSectionViews,
  objects?: BuiltinObjects,
): string[] {
  const running = runningOf(draft);
  const databases = databaseSection(ctx.sections);
  const storage = planeStorageDraft(draft, ctx, objects);
  const shown = shownViews(views);
  const errors: string[] = draftErrors(
    storage,
    shown,
    sectionErrors,
    // The pick of the database section is asked for below, in its own words.
    views.databases ? [views.databases.name] : [],
  );
  const database = planeSelections(draft).find(
    (p) => p.section === databases?.metadata.name,
  );
  if (!database) errors.push("Pick a database option.");
  const name =
    draft.releaseRef || storage.environment?.spec.managementReleases?.default;
  if (database?.registration === "management-database-server") {
    const problem = postgresError(
      selectedRelease(name, ctx.releases)?.spec.databaseServer?.version,
    );
    if (problem) errors.push(problem);
  }
  if (accessSelection(draft)) {
    const host = managementHost(draft, ctx);
    errors.push(
      ...hostConflicts(
        host ? [{ parameter: MANAGEMENT_HOST, host: host.host }] : [],
        takenHosts(ctx.accessRequests),
      ),
    );
  } else {
    errors.push(...urlErrors(draft.urls, planeUrlFields(running)));
  }
  const request =
    database &&
    effectiveSelection(runningSelection(database, running), draft, ctx);
  errors.push(...databaseConfigErrors(request, running));
  errors.push(...contractNameErrors(draft, ctx));
  if (errors.length > 0) return errors;
  return resolvedErrors(
    storage,
    shown,
    planeSelections(draft).map((p) => runningSelection(p, running)),
    planeControllerParameters(ctx.sections, running, name),
  );
}

/**
 * planeControllerParameters returns the ControllerParameters of a plane
 * claim. The controller adds the release name to requests that declare
 * releaseRef and the database list to requests for managementDatabases.
 */
export function planeControllerParameters(
  sections: readonly PluginSection[],
  running: Running,
  releaseRef?: string,
): ControllerParameters {
  return (request, registration) => ({
    ...(isDatabaseSection(sections, request.section) && {
      databases: databaseApps(running),
    }),
    ...(declaresRelease(registration) && { releaseRef }),
  });
}

/** isDatabaseSection reports whether the section named name has the slot managementDatabases. */
export function isDatabaseSection(
  sections: readonly (PluginSection | Resource<"PluginSection">)[],
  name: string,
): boolean {
  return (
    sections.find((s) => s.metadata.name === name)?.spec.slot ===
    "managementDatabases"
  );
}

/** databaseApps returns the apps of a plane that runs running that get a database, as Databases of camundamanagementclusterclaim does. */
export function databaseApps(
  running: Running,
): (typeof DATABASE_APPS)[number][] {
  return DATABASE_APPS.filter((app) => runs(app, running));
}

function postgresError(version: string | undefined) {
  if (!version)
    return "The built-in database needs a PostgreSQL major in the management release.";
  if (!/^\d+$/.test(version) || Number(version) < POSTGRESQL_FLOOR)
    return `The built-in database needs PostgreSQL ${POSTGRESQL_FLOOR} or later.`;
}

/** A release move can supply the first PostgreSQL version or keep the running major. */
export function checkDatabaseMove(
  claim: Resource<"CamundaManagementClusterClaim">,
  source: string | undefined,
  release: Resource<"CamundaManagementRelease">,
  data: {
    sections: readonly Resource<"PluginSection">[];
    requests: readonly Resource<"PluginRequest">[];
    databaseServers: readonly Resource<"DatabaseServer">[];
  },
  initialClaim = false,
): { block?: string; recoveryReason?: string } {
  const option = claim.spec.plugins?.find((p) =>
    isDatabaseSection(data.sections, p.section),
  );
  if (!option) return { block: "The database selection is missing." };
  const namespace = claim.metadata.namespace;
  const requests = data.requests.filter(
    (r) =>
      r.metadata.namespace === namespace &&
      r.spec.claimRef.kind === claim.kind &&
      r.spec.claimRef.name === claim.metadata.name,
  );
  if (initialClaim && requests.length === 0)
    return option.registration === "management-database-server"
      ? { block: postgresError(release.spec.databaseServer?.version) }
      : {};
  const request = requests.find(
    (r) =>
      r.spec.section === option.section &&
      r.spec.registration === option.registration,
  );
  const waiting = "Wait for the database request to become ready.";
  if (!request || request.metadata.deletionTimestamp) return { block: waiting };
  const ready = currentCondition(request);
  if (option.registration !== "management-database-server")
    return ready?.status === "True" ? {} : { block: waiting };
  const requested = decodeObject(request.spec.parameters)?.releaseRef;
  const recovering =
    ready?.status === "False" &&
    typeof requested === "string" &&
    requested !== release.metadata.name &&
    (requested === source || source === release.metadata.name);
  if (!recovering && ready?.status !== "True") return { block: waiting };
  const names =
    request.status?.resources?.filter((r) => r.kind === "DatabaseServer") ?? [];
  const server = data.databaseServers.find(
    (s) =>
      s.metadata.namespace === namespace && s.metadata.name === names[0]?.name,
  );
  const unknown = "The database server or its running version is unknown.";
  if (names.length !== 1 || !server) return { block: unknown };
  const health = currentCondition(server);
  if (
    server.metadata.deletionTimestamp ||
    server.spec.managementReleaseRef !== requested ||
    (recovering
      ? health?.status !== "False" ||
        (health.reason !== "VersionChangeRefused" &&
          health.reason !== "UnsupportedVersion" &&
          health.reason !== "InvalidReference")
      : health?.status !== "True" || requested !== source)
  )
    return { block: "Wait for the database to finish changing." };
  const version = server.spec.version || release.spec.databaseServer?.version;
  const problem = postgresError(version);
  if (problem) return { block: problem };
  if (!server.status?.version) {
    if (
      initialClaim &&
      recovering &&
      !server.spec.version &&
      (health?.reason === "InvalidReference" ||
        health?.reason === "UnsupportedVersion")
    )
      return {};
    return { block: unknown };
  }
  if (server.status.version !== version)
    return {
      block: `The database runs PostgreSQL ${server.status.version}. Move its data to another server before using PostgreSQL ${version}.`,
    };
  return recovering ? { recoveryReason: ready.reason } : {};
}
