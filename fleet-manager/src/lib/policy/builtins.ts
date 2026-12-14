import type { DatabaseConfig } from "@/generated/crds/databaseconfig";
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import type { ElasticsearchClusterPreset } from "@/generated/crds/elasticsearchclusterpreset";
import type { Environment } from "@/generated/crds/environment";
import type { ObjectStorageConfig } from "@/generated/crds/objectstorageconfig";
import type { PluginRegistration } from "@/generated/crds/pluginregistration";
import type { PluginSection } from "@/generated/crds/pluginsection";
import type { SearchConfig } from "@/generated/crds/searchconfig";
import type { SearchServerClass } from "@/generated/crds/searchserverclass";
import { BUILTIN_CONTROLLER } from "@/lib/labels";
import { classState, type ServerClass } from "@/lib/serverclass/state";
import { byCodeUnit, own } from "./json";
import { parameterPolicies, resolve } from "./resolve";
import type {
  OptionView,
  ParameterRule,
  PluginSelection,
  SizeOffer,
} from "./types";

/** BuiltinSource is a kind whose objects a parameter of a built-in registration names. */
export type BuiltinSource =
  | "ElasticsearchClusterPreset"
  | "SearchServerClass"
  | "DatabaseServerClass"
  | "SearchConfig"
  | "ObjectStorageConfig"
  | "DatabaseConfig";

/**
 * BuiltinOption is the entry of one built-in registration. lists maps a
 * parameter to the kind of object it names. hidden are the parameters that
 * the claim controller sets, which no form shows. bucket names the input
 * that gives the snapshot or archive bucket, and the words of its note.
 * storageType is the type of the storage that the registration gives a cluster.
 */
export type BuiltinOption = {
  lists: Readonly<Record<string, BuiltinSource>>;
  hidden: readonly string[];
  bucket?: { input: string; label: string; none: string };
  storageType?: "elasticsearch" | "rdbms";
};

/** SEARCH_SERVER_REGISTRATION is the registration name of the search-server option. */
export const SEARCH_SERVER_REGISTRATION = "search-server";

/** BUILTIN_OPTIONS holds the entry of each built-in registration, by registration name. */
export const BUILTIN_OPTIONS: Readonly<Record<string, BuiltinOption>> = {
  elasticsearch: {
    lists: { preset: "ElasticsearchClusterPreset" },
    hidden: ["releaseRef"],
    bucket: {
      input: "objectStorageConfig",
      label: "Snapshots",
      none: "No snapshots",
    },
    storageType: "elasticsearch",
  },
  [SEARCH_SERVER_REGISTRATION]: {
    lists: { class: "SearchServerClass" },
    hidden: ["releaseRef"],
    bucket: {
      input: "objectStorageConfig",
      label: "Snapshots",
      none: "No snapshots",
    },
    storageType: "elasticsearch",
  },
  "database-server": {
    lists: { class: "DatabaseServerClass" },
    hidden: ["releaseRef"],
    bucket: {
      input: "objectStorageConfig",
      label: "Archive",
      none: "No archive",
    },
    storageType: "rdbms",
  },
  "existing-search": {
    lists: { name: "SearchConfig" },
    hidden: [],
    storageType: "elasticsearch",
  },
  "existing-database": {
    lists: { name: "DatabaseConfig" },
    hidden: [],
    storageType: "rdbms",
  },
  "existing-object-storage": {
    lists: { name: "ObjectStorageConfig" },
    hidden: [],
  },
  "management-database-server": {
    lists: { class: "DatabaseServerClass" },
    hidden: ["databases"],
  },
  "existing-database-configs": {
    lists: {
      keycloak: "DatabaseConfig",
      identity: "DatabaseConfig",
      webModeler: "DatabaseConfig",
    },
    hidden: [],
  },
};

/** BuiltinObjects holds the objects of each source kind, in every namespace. A missing kind counts as no objects. */
export type BuiltinObjects = Partial<{
  ElasticsearchClusterPreset: readonly ElasticsearchClusterPreset[];
  SearchServerClass: readonly SearchServerClass[];
  DatabaseServerClass: readonly DatabaseServerClass[];
  SearchConfig: readonly SearchConfig[];
  ObjectStorageConfig: readonly ObjectStorageConfig[];
  DatabaseConfig: readonly DatabaseConfig[];
}>;

/**
 * BuiltinContext is what builtinOption reads. namespace is the namespace of
 * the claim. Without it, a parameter that names a config object gets no
 * list, for a page that has no claim namespace, such as the Environment
 * editor.
 */
export type BuiltinContext = {
  environment: Environment | undefined;
  namespace?: string;
  objects: BuiltinObjects;
};

type Fact = { label: string; value: string };

const CLASS_LISTS = {
  SearchServerClass: "searchServerClasses",
  DatabaseServerClass: "databaseServerClasses",
} as const satisfies Record<ServerClass["kind"], keyof Environment["spec"]>;

/** builtinEntry returns the entry of registration when BUILTIN_CONTROLLER serves it and BUILTIN_OPTIONS has its name, else undefined. */
export function builtinEntry(
  registration: PluginRegistration,
): BuiltinOption | undefined {
  if (registration.spec.controller?.name !== BUILTIN_CONTROLLER) {
    return undefined;
  }
  return own(BUILTIN_OPTIONS, registration.metadata.name ?? "");
}

/**
 * builtinOption returns option with the data of its built-in entry, and option
 * itself for any other registration. It drops the hidden parameters. A
 * claim-editable preset or class parameter without an allowed list gets
 * choices: with an Environment, the objects of its kind that the Environment
 * lists (spec.presets.elasticsearchCluster, spec.searchServerClasses, or
 * spec.databaseServerClasses), in list order, and only those that
 * context.objects holds. Without an Environment, every object of the kind by
 * name. A preset has its facts as specs, and a class its controller and its
 * state (classState). A claim-editable config parameter without an allowed list
 * gets allowed: the objects of its kind in namespace, by name, with the name as
 * the label. An empty list disables the option: "No <kind> in <namespace>", or
 * for presets and classes "No <kind> is offered". An option that is disabled
 * already keeps its reason. A locked parameter, or one with an allowed list
 * from the Environment, does not change. An option with a class parameter and a
 * claim-editable overrides parameter gets serverSize, with the size offers of
 * each class of that kind that context.objects holds, by class name. When
 * the policy gives the class parameter an allowed list, it holds only the
 * classes that a choice names, by choice name.
 */
export function builtinOption(
  option: OptionView,
  registrations: readonly PluginRegistration[],
  context: BuiltinContext,
): OptionView {
  const registration = registrations.find(
    (r) => r.metadata.name === option.registration,
  );
  const entry = registration && builtinEntry(registration);
  if (!entry) return option;

  let choices = option.choices;
  const empty: string[] = [];
  const parameters = option.parameters
    .filter((rule) => !entry.hidden.includes(rule.name))
    .map((rule): ParameterRule => {
      const source = own(entry.lists, rule.name);
      if (!source || !rule.claimEditable || rule.allowed) return rule;
      if (source === "ElasticsearchClusterPreset") {
        const items = presetItems(
          context.objects.ElasticsearchClusterPreset ?? [],
          context.environment?.spec.presets?.elasticsearchCluster,
          context.environment !== undefined,
          elasticsearchFacts,
        );
        if (items.length === 0) empty.push(`No ${source} is offered`);
        choices = { parameter: rule.name, items };
        return rule;
      }
      if (source === "SearchServerClass" || source === "DatabaseServerClass") {
        const classes: readonly ServerClass[] = context.objects[source] ?? [];
        const items = presetItems(
          classes,
          context.environment?.spec[CLASS_LISTS[source]],
          context.environment !== undefined,
          classFacts,
        );
        if (items.length === 0) empty.push(`No ${source} is offered`);
        choices = { parameter: rule.name, items };
        return rule;
      }
      const { namespace } = context;
      if (namespace === undefined) return rule;
      const names = (context.objects[source] ?? [])
        .filter((o) => o.metadata?.namespace === namespace)
        .map((o) => o.metadata?.name ?? "")
        .sort(byCodeUnit);
      if (names.length === 0) empty.push(`No ${source} in ${namespace}`);
      return {
        ...rule,
        allowed: names.map((name) => ({ name, label: name })),
      };
    });

  const serverSize = serverSizeOf(entry, registration, parameters, context);
  return {
    ...option,
    parameters,
    ...(choices && { choices }),
    ...(serverSize && { serverSize }),
    ...(!option.disabledReason &&
      empty.length > 0 && {
        disabledReason: empty[0],
      }),
  };
}

// With an Environment, the cards show the list of the Environment for the
// kind, because the claim controller refuses any other name.
function presetItems<P extends { metadata: { name?: string } }>(
  presets: readonly P[],
  listed: readonly string[] | undefined,
  withEnvironment: boolean,
  facts: (preset: P) => Fact[],
): { name: string; specs: Fact[] }[] {
  const ordered = withEnvironment
    ? (listed ?? []).flatMap((name) =>
        presets.filter((p) => p.metadata.name === name).slice(0, 1),
      )
    : [...presets].sort((a, b) =>
        byCodeUnit(a.metadata.name ?? "", b.metadata.name ?? ""),
      );
  return ordered.map((preset) => ({
    name: preset.metadata.name ?? "",
    specs: facts(preset),
  }));
}

function elasticsearchFacts(preset: ElasticsearchClusterPreset): Fact[] {
  const { cluster } = preset.spec;
  return factsOf([
    ["Nodes", cluster.replicas],
    ["CPU", cluster.resources?.requests?.cpu],
    ["Memory", cluster.resources?.requests?.memory],
    ["Storage", cluster.storageSize],
  ]);
}

function classFacts(cls: ServerClass): Fact[] {
  return factsOf([
    ["Controller", cls.spec.controller],
    ["State", classState(cls).text],
  ]);
}

// The parameters of a built-in server whose values the overrides of a claim
// replace.
const SIZE_PARAMETERS = [
  "size",
  "instances",
  "storageSize",
  "retentionDays",
] as const;

// The overrides parameter of a built-in server takes the size values of a
// claim.
function serverSizeOf(
  entry: BuiltinOption,
  registration: PluginRegistration,
  parameters: readonly ParameterRule[],
  context: BuiltinContext,
): OptionView["serverSize"] {
  const classEntry = Object.entries(entry.lists).find(
    (pair): pair is [string, ServerClass["kind"]] =>
      pair[1] === "DatabaseServerClass" || pair[1] === "SearchServerClass",
  );
  const overrides = parameters.find((r) => r.name === "overrides");
  if (!classEntry || !overrides?.claimEditable) return undefined;
  const [classParameter, classKind] = classEntry;
  const classes: readonly ServerClass[] = context.objects[classKind] ?? [];
  const properties = overrides.schema?.properties;
  const policies = parameterPolicies(registration, context.environment);
  const policy = "value" in policies ? policies.value : {};
  const valueOf = (name: string) => {
    const value = own(policy, name)?.value;
    return value === null ? undefined : value;
  };
  const size = valueOf("size");
  const classRule = parameters.find((r) => r.name === classParameter);
  const lockedClass = valueOf(classParameter);
  return {
    parameter: overrides.name,
    classParameter,
    ...(classRule &&
      !classRule.claimEditable &&
      typeof lockedClass === "string" && { lockedClass }),
    environment: {
      ...(typeof size === "object" &&
        size !== null &&
        !Array.isArray(size) && { size: size as SizeOffer["size"] }),
      ...Object.fromEntries(
        (["instances", "storageSize", "retentionDays"] as const).flatMap(
          (name) => {
            const value = valueOf(name);
            return value === undefined ? [] : [[name, value]];
          },
        ),
      ),
    },
    covers: SIZE_PARAMETERS.filter((name) =>
      parameters.some((r) => r.name === name),
    ),
    retention:
      typeof properties === "object" &&
      properties !== null &&
      Object.hasOwn(properties, "retentionDays"),
    offers: offersOf(
      classes,
      classRule?.claimEditable
        ? own(policy, classParameter)?.allowed
        : undefined,
    ),
  };
}

// A claim stores the name of an allowed choice, and the operator maps the
// name to its value.
function offersOf(
  classes: readonly ServerClass[],
  allowed: readonly { name: string; value?: unknown }[] | undefined,
): Record<string, SizeOffer[]> {
  const byClass = new Map(
    classes.map((cls) => [
      cls.metadata.name ?? "",
      (cls.spec.sizes ?? []).map((offer): SizeOffer => ({
        name: offer.name,
        ...(offer.description && { description: offer.description }),
        size: offer.size,
      })),
    ]),
  );
  if (!allowed) return Object.fromEntries(byClass);
  return Object.fromEntries(
    allowed.flatMap((choice) => {
      const offers =
        typeof choice.value === "string"
          ? byClass.get(choice.value)
          : undefined;
      return offers ? [[choice.name, offers]] : [];
    }),
  );
}

function factsOf(facts: [string, unknown][]): Fact[] {
  return facts
    .filter(([, value]) => value !== undefined && value !== "")
    .map(([label, value]) => ({ label, value: String(value) }));
}

/**
 * bucketNote returns the bucket line of a built-in registration that has a
 * bucket entry: "<label>: From <section label>" when the cluster or server
 * writes to the bucket of the section that its input reads. Else, for
 * elasticsearch, "<label>: From the preset" when it writes to the snapshot
 * bucket of its preset, and "<label>: <none>" otherwise. The preset is the
 * one that the selection of registration in selections resolves to under
 * context.environment, read from context.objects. It returns undefined for
 * any other registration, and when the line depends on a preset that is
 * not known.
 */
export function bucketNote(
  registration: PluginRegistration,
  selections: readonly PluginSelection[],
  sections: readonly PluginSection[],
  context: BuiltinContext,
): string | undefined {
  const entry = builtinEntry(registration);
  const bucket = entry?.bucket;
  if (!entry || !bucket) return undefined;
  const from = registration.spec.inputs?.find(
    (i) => i.name === bucket.input,
  )?.from;
  const section = from?.split("/")[0];
  const label =
    sections.find((s) => s.metadata.name === section)?.spec.label ?? section;
  const picked =
    section !== undefined && selections.some((s) => s.section === section);
  if (picked) return `${bucket.label}: From ${label}`;
  const none = `${bucket.label}: ${bucket.none}`;
  if (own(entry.lists, "preset") !== "ElasticsearchClusterPreset") return none;
  const name = presetOf(registration, selections, context.environment);
  const preset = context.objects.ElasticsearchClusterPreset?.find(
    (p) => p.metadata.name === name,
  );
  if (!preset) return undefined;
  return preset.spec.cluster.snapshotStorageRef
    ? `${bucket.label}: From the preset`
    : none;
}

function presetOf(
  registration: PluginRegistration,
  selections: readonly PluginSelection[],
  environment: Environment | undefined,
): unknown {
  const name = registration.metadata.name ?? "";
  const selection = selections.find((s) => s.registration === name);
  const result = resolve({
    environment,
    registrations: [registration],
    selections: [
      {
        section: selection?.section ?? registration.spec.sections[0] ?? "",
        registration: name,
        ...(selection?.parameters && { parameters: selection.parameters }),
      },
    ],
  });
  if (!("value" in result)) return undefined;
  return result.value.requests?.[0]?.parameters?.preset;
}
