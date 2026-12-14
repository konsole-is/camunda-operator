import type { Environment } from "@/generated/crds/environment";
import type { PluginRegistration } from "@/generated/crds/pluginregistration";
import type { PluginSection } from "@/generated/crds/pluginsection";
import { HOST_PATTERN_PARAMETERS } from "@/lib/claims/hosts";
import { ACCESS_SECTION } from "@/lib/labels";
import {
  builtinEntry,
  byCodeUnit,
  decodeObject,
  isObject,
  lockedSummary,
  type OptionPick,
  optionPicks,
  own,
  setOwn,
  type StorageChoiceKind,
  storageChoicesOf,
  unsetRequired,
} from "@/lib/policy";
import {
  type OpenAPISchema,
  type ValidationError,
  validate,
} from "@/lib/schema";
import { templateErrors } from "./preview";

type Spec = Environment["spec"];
type Policy = NonNullable<Spec["parameters"]>[string][string];

/** NamedValue is one allowed choice of a claim-editable parameter: what the claim stores, what the pages show, and what the request gets. */
export type NamedValue = NonNullable<Policy["allowed"]>[number];

/** ParameterSetting is one parameter of a registration with the policy of the environment. */
export type ParameterSetting = {
  name: string;
  label: string;
  schema?: OpenAPISchema;
  /** registrationSummary is lockedSummary of the value that the registration gives the parameter. */
  registrationSummary: string;
  /** registrationSet tells whether the registration gives the parameter a value other than null. */
  registrationSet: boolean;
  value?: unknown;
  claimEditable: boolean;
  allowed: NamedValue[];
  /** template is set for a parameter whose schema has x-fleet-template: true. */
  template: boolean;
  /** hostPattern is set for a host pattern of an access registration. */
  hostPattern: boolean;
  /** choiceKind is set for the parameter that names a preset or a class, which the environment lists. */
  choiceKind?: StorageChoiceKind;
  /** needsValue tells whether the schema requires the parameter and a claim that picks the option gets no value for it (unsetRequired). */
  needsValue: boolean;
  /** needsValueFor are the picks that get no value, set only when other picks of the option get one. */
  needsValueFor?: OptionPick[];
};

/** OptionSettings is one registration with the settings of its parameters and its limits. */
export type OptionSettings = {
  registration: string;
  label: string;
  /** allowedBySection is false for an option that only spec.parameters names. */
  allowedBySection: boolean;
  limits: { label: string; value: string; description?: string }[];
  parameters: ParameterSetting[];
};

/**
 * optionSettings returns one entry for each registration that a section of
 * spec allows or that spec.parameters names, by name. A name that no
 * registration has gives no entry. parameters are the properties of the
 * schema in schema order, then the other keys of the policy, of the
 * registration values, and of the required list of the schema in code-unit
 * order, without the hidden parameters. sections are the PluginSections
 * that needsValue reads.
 */
export function optionSettings(
  registrations: readonly PluginRegistration[],
  spec: Spec,
  sections: readonly PluginSection[],
): OptionSettings[] {
  const allowed = new Set(
    Object.values(spec.sections ?? {}).flatMap((s) => s.allowed ?? []),
  );
  const named = new Set(Object.keys(spec.parameters ?? {}));
  return registrations
    .filter((r) => {
      const name = r.metadata.name ?? "";
      return allowed.has(name) || named.has(name);
    })
    .sort((a, b) => byCodeUnit(a.metadata.name ?? "", b.metadata.name ?? ""))
    .map((r) => ({
      ...settingsOf(r, spec, sections),
      allowedBySection: allowed.has(r.metadata.name ?? ""),
    }));
}

function settingsOf(
  registration: PluginRegistration,
  spec: Spec,
  sections: readonly PluginSection[],
): Omit<OptionSettings, "allowedBySection"> {
  const name = registration.metadata.name ?? "";
  const schema = isObject(registration.spec.parameters)
    ? (registration.spec.parameters as OpenAPISchema)
    : {};
  const properties = isObject(schema.properties)
    ? (schema.properties as Record<string, unknown>)
    : {};
  const others = isObject(schema.additionalProperties)
    ? (schema.additionalProperties as OpenAPISchema)
    : undefined;
  const policies = own(spec.parameters ?? {}, name) ?? {};
  const values = decodeObject(registration.spec.parameterValues) ?? {};
  const entry = builtinEntry(registration);
  const access = registration.spec.sections.includes(ACCESS_SECTION);
  const required = Array.isArray(schema.required)
    ? schema.required.filter((n): n is string => typeof n === "string")
    : [];
  const environment: Environment = {
    apiVersion: "fleet.camunda.io/v1alpha1",
    kind: "Environment",
    metadata: {},
    spec,
  };
  const pickCount = optionPicks(registration, environment, sections).length;
  const unset = new Map(
    unsetRequired(registration, environment, sections).map((u) => [
      u.name,
      u.picks,
    ]),
  );
  const names = [
    ...Object.keys(properties),
    ...[
      ...new Set([
        ...Object.keys(policies),
        ...Object.keys(values),
        ...required,
      ]),
    ]
      .filter((k) => !Object.hasOwn(properties, k))
      .sort(byCodeUnit),
  ].filter((p) => !entry?.hidden.includes(p));
  return {
    registration: name,
    label: registration.spec.label,
    limits: registration.spec.limits ?? [],
    parameters: names.map((parameter): ParameterSetting => {
      const property = own(properties, parameter);
      const propertySchema = isObject(property)
        ? (property as OpenAPISchema)
        : undefined;
      const parameterSchema = propertySchema ?? others;
      const policy: Policy = own(policies, parameter) ?? {};
      const choiceKind = entry && own(entry.lists, parameter);
      const registrationValue = own(values, parameter);
      const missing = unset.get(parameter);
      return {
        name: parameter,
        label:
          typeof propertySchema?.title === "string" &&
          propertySchema.title !== ""
            ? propertySchema.title
            : parameter,
        ...(parameterSchema && { schema: parameterSchema }),
        registrationSummary: lockedSummary(registrationValue),
        registrationSet:
          registrationValue !== undefined && registrationValue !== null,
        ...(policy.value !== undefined && { value: policy.value }),
        claimEditable: policy.claimEditable ?? false,
        allowed: policy.allowed ?? [],
        template: parameterSchema?.["x-fleet-template"] === true,
        hostPattern:
          access &&
          (HOST_PATTERN_PARAMETERS as readonly string[]).includes(parameter),
        ...((choiceKind === "ElasticsearchClusterPreset" ||
          choiceKind === "SearchServerClass" ||
          choiceKind === "DatabaseServerClass") && { choiceKind }),
        needsValue: missing !== undefined,
        ...(missing &&
          missing.length < pickCount && { needsValueFor: missing }),
      };
    }),
  };
}

/**
 * withParameterPolicy returns spec with the policy of one parameter. An
 * undefined value, claimEditable false, and an empty allowed list are left
 * out, and a policy without claimEditable has no allowed. An empty policy
 * removes the entry, a registration without entries leaves
 * spec.parameters, and spec.parameters without registrations goes too.
 * spec does not change.
 */
export function withParameterPolicy(
  spec: Spec,
  registration: string,
  parameter: string,
  policy: { value?: unknown; claimEditable?: boolean; allowed?: NamedValue[] },
): Spec {
  const entry: Policy = {
    ...(policy.value !== undefined && { value: policy.value }),
    ...(policy.claimEditable && { claimEditable: true }),
    ...(policy.claimEditable &&
      policy.allowed?.length && { allowed: policy.allowed }),
  };
  const parameters = structuredClone(spec.parameters ?? {});
  const policies = own(parameters, registration) ?? {};
  delete policies[parameter];
  if (Object.keys(entry).length > 0) setOwn(policies, parameter, entry);
  delete parameters[registration];
  if (Object.keys(policies).length > 0)
    setOwn(parameters, registration, policies);
  const next: Spec = { ...spec, parameters };
  if (Object.keys(parameters).length === 0) delete next.parameters;
  return next;
}

/**
 * allowedErrors returns an error for each empty name or label and for each
 * name or label that an earlier row has, by path "<row>.name" or
 * "<row>.label".
 */
export function allowedErrors(
  allowed: readonly NamedValue[],
): ValidationError[] {
  const errors: ValidationError[] = [];
  allowed.forEach((choice, row) => {
    const earlier = allowed.slice(0, row);
    if (choice.name.trim() === "")
      errors.push({ path: `${row}.name`, message: "Give the choice a name." });
    else if (earlier.some((c) => c.name === choice.name))
      errors.push({ path: `${row}.name`, message: "Each name is used once." });
    if (choice.label.trim() === "")
      errors.push({
        path: `${row}.label`,
        message: "Give the choice a label.",
      });
    else if (earlier.some((c) => c.label === choice.label))
      errors.push({
        path: `${row}.label`,
        message: "Each label is used once.",
      });
  });
  return errors;
}

/**
 * settingErrors returns an error for each value of settings that its schema,
 * its template check, or the preset or class list of spec refuses, at
 * spec.parameters.<registration>.<parameter>.value or .allowed.<row>.value.
 * An allowed value of an array parameter that is not a list is one item.
 */
export function settingErrors(
  settings: readonly OptionSettings[],
  spec: Spec,
): ValidationError[] {
  const errors: ValidationError[] = [];
  for (const option of settings) {
    for (const p of option.parameters) {
      const path = `spec.parameters.${option.registration}.${p.name}`;
      const choices = p.choiceKind && storageChoicesOf(spec, p.choiceKind);
      const check = (
        schema: OpenAPISchema | undefined,
        value: unknown,
        at: string,
      ) => {
        const result = schema ? validate(schema, value) : undefined;
        const found = [
          ...(result && !result.ok ? result.errors : []),
          ...(p.template ? templateErrors(value) : []),
          ...(p.choiceKind &&
          choices &&
          typeof value === "string" &&
          !choices.includes(value)
            ? [{ path: "", message: choiceMessage(p.choiceKind, value) }]
            : []),
        ];
        if (found.length > 0)
          errors.push({
            path: at,
            message: found
              .map((e) => (e.path ? `${e.path}: ${e.message}` : e.message))
              .join(" "),
          });
      };
      if (p.value !== undefined) check(p.schema, p.value, `${path}.value`);
      const items =
        p.schema?.type === "array" && isObject(p.schema.items)
          ? (p.schema.items as OpenAPISchema)
          : p.schema;
      p.allowed.forEach((choice, row) =>
        check(
          Array.isArray(choice.value) ? p.schema : items,
          choice.value,
          `${path}.allowed.${row}.value`,
        ),
      );
    }
  }
  return errors;
}

/** choiceMessage is the error of a parameter that names the object name of kind, which the environment does not list. */
export function choiceMessage(kind: StorageChoiceKind, name: string): string {
  switch (kind) {
    case "DatabaseServerClass":
      return `The environment does not allow the class ${name}. Check it under Database server classes, or pick another.`;
    case "SearchServerClass":
      return `The environment does not allow the class ${name}. Check it under Search server classes, or pick another.`;
    case "ElasticsearchClusterPreset":
      return `The environment does not allow the preset ${name}. Check it under Presets, or pick another.`;
  }
}

/** unknownOptions returns the names of spec.parameters that no registration has, sorted. */
export function unknownOptions(
  registrations: readonly PluginRegistration[],
  spec: Spec,
): string[] {
  const known = new Set(registrations.map((r) => r.metadata.name ?? ""));
  return Object.keys(spec.parameters ?? {})
    .filter((name) => !known.has(name))
    .sort(byCodeUnit);
}

/** withoutOption returns spec without the parameters of registration, and without spec.parameters when no registration is left. */
export function withoutOption(spec: Spec, registration: string): Spec {
  const parameters = Object.fromEntries(
    Object.entries(spec.parameters ?? {}).filter(([n]) => n !== registration),
  );
  const next: Spec = { ...spec, parameters };
  if (Object.keys(parameters).length === 0) delete next.parameters;
  return next;
}
