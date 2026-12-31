import type { Environment } from "@/generated/crds/environment";
import type { PluginRequest } from "@/generated/crds/pluginrequest";
import type { PluginSection } from "@/generated/crds/pluginsection";
import { BUILTIN_OPTIONS } from "./builtins";
import {
  byCodeUnit,
  decodeObject,
  equalJSON,
  listOfNames,
  nameOf,
  NOT_AN_OBJECT,
  own,
} from "./json";
import {
  hasValue,
  requestParameters,
  type ParameterPolicies,
  type ParameterPolicy,
  type ResolvedPolicy,
} from "./resolve";
import type {
  ClaimKind,
  PluginSelection,
  PolicyResult,
  Refusal,
} from "./types";

/**
 * AllowedInput holds what checkAllowed reads. environment is the current
 * Environment of the namespace. kind is the kind of the claim. A section of
 * the policy that is not in sections applies to every claim kind. policy is
 * the snapshot of the claim. presetRef is absent for a plane
 * claim. requests are the live PluginRequests of the claim.
 */
export type AllowedInput = (
  | { kind?: undefined; sections?: undefined }
  | { kind: ClaimKind; sections: readonly PluginSection[] }
) & {
  environment?: Environment;
  policy: ResolvedPolicy;
  presetRef?: string;
  releaseRef?: string;
  selections?: PluginSelection[];
  requests?: readonly PluginRequest[];
};

/** StorageChoiceKind is a kind whose objects a parameter of a built-in storage option names, and that an Environment lists. */
export type StorageChoiceKind = "SearchServerClass" | "DatabaseServerClass";

/** STORAGE_CHOICE_FIELDS is the field of an Environment that lists the objects of each kind that a claim can use. */
export const STORAGE_CHOICE_FIELDS: Readonly<
  Record<StorageChoiceKind, string>
> = {
  SearchServerClass: "spec.searchServerClasses",
  DatabaseServerClass: "spec.databaseServerClasses",
};

/** storageChoicesOf returns the names of the objects of kind that spec lists. */
export function storageChoicesOf(
  spec: Environment["spec"],
  kind: StorageChoiceKind,
): readonly string[] {
  switch (kind) {
    case "SearchServerClass":
      return spec.searchServerClasses ?? [];
    case "DatabaseServerClass":
      return spec.databaseServerClasses ?? [];
  }
}

/**
 * storageChoiceOf returns the parameter of the built-in registration that
 * names an object of a StorageChoiceKind, with that kind, and undefined for
 * any other registration.
 */
export function storageChoiceOf(
  registration: string,
): { parameter: string; kind: StorageChoiceKind } | undefined {
  const lists = own(BUILTIN_OPTIONS, registration)?.lists ?? {};
  for (const [parameter, kind] of Object.entries(lists)) {
    if (kind === "SearchServerClass" || kind === "DatabaseServerClass")
      return { parameter, kind };
  }
  return undefined;
}

/**
 * checkAllowed refuses with NotAllowed the first value of a claim that its
 * policy does not allow, by the rule of CheckAllowed of pkg/claimpolicy, in
 * this order: the preset, the release, each selection in claim order in a
 * section whose appliesTo does not list kind, each registration in claim
 * order, each required section that applies to kind and has no selection in
 * name order, each parameter, and the choice of each built-in storage
 * selection in claim order.
 * The choice of a built-in storage selection is the parameter of its request
 * that storageChoiceOf names: the class of search-server, which must be in
 * spec.searchServerClasses, and the class of database-server and
 * management-database-server, which must be in spec.databaseServerClasses. A
 * choice that the request in requests of the same section and registration
 * already carries passes. An empty list allows no choice.
 * Without an Environment, every preset, class, and release passes. The registrations
 * and the parameters are checked against the snapshot. A key that is not
 * claim-editable passes only with the value of the snapshot, and a null
 * value of the snapshot is no value. A claim-editable key with choices takes
 * only a name of a choice or a list of names. parameters of a selection that
 * is not a JSON object is an error. The value is an empty object when the
 * claim passes.
 */
export function checkAllowed(
  input: AllowedInput,
): PolicyResult<Record<string, never>> {
  const { environment, kind, policy, selections = [], sections = [] } = input;
  if (environment) {
    const env = environment.metadata.name ?? "";
    if (
      input.presetRef &&
      !(environment.spec.presets?.camundaCluster ?? []).includes(
        input.presetRef,
      )
    ) {
      return notAllowed(
        `CamundaClusterPreset "${input.presetRef}" is not in spec.presets.camundaCluster of Environment "${env}"`,
      );
    }
    if (input.releaseRef) {
      const management = kind === "CamundaManagementClusterClaim";
      const allowed = management ? managementReleaseAllowed : releaseAllowed;
      if (!allowed(input.releaseRef, environment)) {
        const resource = management
          ? "CamundaManagementRelease"
          : "CamundaRelease";
        const field = management ? "managementReleases" : "releases";
        return notAllowed(
          `${resource} "${input.releaseRef}" is not in spec.${field}.allowed of Environment "${env}"`,
        );
      }
    }
  }

  for (const s of selections) {
    if (!appliesTo(s.section, kind, sections)) {
      return notAllowed(`section "${s.section}" does not apply to a ${kind}`);
    }
  }

  const selected = new Set<string>();
  for (const s of selections) {
    if (
      !(own(policy.sections ?? {}, s.section)?.allowed ?? []).includes(
        s.registration,
      )
    ) {
      return notAllowed(
        `registration "${s.registration}" is not allowed in section "${s.section}"`,
      );
    }
    selected.add(s.section);
  }

  for (const section of Object.keys(policy.sections ?? {}).sort(byCodeUnit)) {
    if (
      policy.sections?.[section].required &&
      !selected.has(section) &&
      appliesTo(section, kind, sections)
    ) {
      return notAllowed(
        `section "${section}" is required, and the claim selects nothing in it`,
      );
    }
  }

  for (const s of selections) {
    const refused = checkParameters(
      s,
      own(policy.parameters ?? {}, s.registration) ?? {},
    );
    if (refused) return refused;
  }

  if (environment) {
    const refused = checkStorageChoices(
      environment,
      policy,
      selections,
      input.requests ?? [],
    );
    if (refused) return refused;
  }

  return { value: {} };
}

/**
 * releaseAllowed says whether environment allows the release name. Every
 * release is allowed without an Environment, and none when the Environment
 * has no spec.releases.
 */
export function releaseAllowed(
  release: string,
  environment: Environment | undefined,
): boolean {
  if (!environment) return true;
  return (environment.spec.releases?.allowed ?? []).includes(release);
}

/** The namespace policy alone sets the allowed management releases. */
export function managementReleaseAllowed(
  release: string,
  environment:
    { spec: Pick<Environment["spec"], "managementReleases"> } | undefined,
): boolean {
  return (
    !environment ||
    (environment.spec.managementReleases?.allowed ?? []).includes(release)
  );
}

function appliesTo(
  section: string,
  kind: ClaimKind | undefined,
  sections: readonly PluginSection[],
): boolean {
  const found = sections.find((s) => s.metadata.name === section);
  return !found || (kind !== undefined && found.spec.appliesTo.includes(kind));
}

function checkStorageChoices(
  environment: Environment,
  policy: ResolvedPolicy,
  selections: readonly PluginSelection[],
  requests: readonly PluginRequest[],
): { refusal: Refusal } | { error: string } | undefined {
  for (const s of selections) {
    const choice = storageChoiceOf(s.registration);
    if (!choice) continue;
    const parameters = requestParameters(
      s,
      own(policy.parameters ?? {}, s.registration) ?? {},
    );
    if (!("value" in parameters)) return parameters;
    const name = choiceOf(parameters.value, choice.parameter);
    if (
      name === undefined ||
      storageChoicesOf(environment.spec, choice.kind).includes(name) ||
      requests.some(
        (r) =>
          r.spec.section === s.section &&
          r.spec.registration === s.registration &&
          choiceOf(r.spec.parameters, choice.parameter) === name,
      )
    )
      continue;
    const env = environment.metadata.name ?? "";
    const field = STORAGE_CHOICE_FIELDS[choice.kind];
    const claimed = decodeObject(s.parameters) ?? {};
    if (
      Object.hasOwn(claimed, choice.parameter) &&
      own(policy.parameters ?? {}, s.registration)?.[choice.parameter]
        ?.claimEditable
    ) {
      return notAllowed(
        `${choice.kind} "${name}" is not in ${field} of Environment "${env}"`,
      );
    }
    return notAllowed(
      `${choice.kind} "${name}" of spec.parameters.${s.registration}.${choice.parameter} is not in ${field} of Environment "${env}"`,
    );
  }
  return undefined;
}

// A choice that is not a name is left to the parameter schema of the
// registration.
function choiceOf(parameters: unknown, parameter: string): string | undefined {
  return nameOf(decodeObject(parameters)?.[parameter]);
}

function checkParameters(
  selection: PluginSelection,
  policies: ParameterPolicies,
): { refusal: Refusal } | { error: string } | undefined {
  const claimed = decodeObject(selection.parameters);
  if (!claimed) {
    return {
      error: `parameters of the selection of section "${selection.section}": ${NOT_AN_OBJECT}`,
    };
  }

  for (const key of Object.keys(claimed).sort(byCodeUnit)) {
    const policy: ParameterPolicy = own(policies, key) ?? {};
    const value = claimed[key];
    if (!policy.claimEditable) {
      if (!hasValue(policy) || !equalJSON(value, policy.value)) {
        return notAllowed(
          `parameter "${key}" of registration "${selection.registration}" is not claim-editable`,
        );
      }
      continue;
    }

    const known = (policy.allowed ?? []).map((c) => c.name);
    if (known.length === 0) continue;
    const refused = refusedName(value, known);
    if (refused?.kind === "notName") {
      return notAllowed(
        `parameter "${key}" of registration "${selection.registration}" takes a name of its choices or a list of names`,
      );
    }
    if (refused) {
      return notAllowed(
        `parameter "${key}" of registration "${selection.registration}" has the name "${refused.name}", which is not one of ${known.join(", ")}`,
      );
    }
  }

  return undefined;
}

/**
 * NameRefusal is why a parameter with choices refuses a value: the value is
 * neither a name nor a list of names, or it holds a name that is not one of
 * the choices.
 */
export type NameRefusal =
  { kind: "notName" } | { kind: "unknownName"; name: string };

/**
 * refusedName returns why known, the names of the choices, refuses value, by
 * checkNames of pkg/claimpolicy, or undefined when it passes. An empty known
 * refuses every value.
 */
export function refusedName(
  value: unknown,
  known: readonly string[],
): NameRefusal | undefined {
  const name = nameOf(value);
  const names = name !== undefined ? [name] : listOfNames(value);
  if (!names) return { kind: "notName" };
  const unknown = names.find((n) => !known.includes(n));
  return unknown === undefined
    ? undefined
    : { kind: "unknownName", name: unknown };
}

function notAllowed(message: string): { refusal: Refusal } {
  return { refusal: { reason: "NotAllowed", message } };
}
