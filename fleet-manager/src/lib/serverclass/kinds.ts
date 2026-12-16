// This module runs in the browser and on the server.
import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import type { ECKSettings } from "@/generated/crds/ecksettings";
import type { KindName, KindTypes } from "@/lib/k8s/kinds";
import type { ReadError } from "@/lib/k8s/unread";

/** ClassKindName names each kind of server that has class pages. */
export type ClassKindName = "database" | "search";

type KindNames = {
  database: {
    cls: "DatabaseServerClass";
    server: "DatabaseServer";
    settings: "CloudNativePGSettings";
  };
  search: {
    cls: "SearchServerClass";
    server: "SearchServer";
    settings: "ECKSettings";
  };
};

/** ClassOf is the class type of the kind N. */
export type ClassOf<N extends ClassKindName> = KindTypes[KindNames[N]["cls"]];

/** ServerOf is the server type of the kind N. */
export type ServerOf<N extends ClassKindName> =
  KindTypes[KindNames[N]["server"]];

/** SettingsOf is the type of the settings that the fleet manager edits for the kind N. */
export type SettingsOf<N extends ClassKindName> =
  KindTypes[KindNames[N]["settings"]];

/** SettingsFact is one line of the Settings panel of a class page. */
export type SettingsFact = { label: string; value: string };

/**
 * ServerClassKind describes the class pages of one kind of server: its
 * kinds, its paths, and its texts. settings is the settings kind that the
 * fleet manager edits, with the title of its editor and the facts of the
 * Settings panel of a class page. classesSlug and settingsSlug are the
 * first segments under /setup of the class pages and of the settings
 * editor. label is the heading of the list, title the noun of one class,
 * intro the text under the heading, and emptyText the text of a list
 * without a class.
 */
export type ServerClassKind<N extends ClassKindName = ClassKindName> = {
  name: N;
  classKind: KindNames[N]["cls"];
  serverKind: KindNames[N]["server"];
  settings: {
    group: "providers.camunda.io";
    kind: KindNames[N]["settings"];
    title: string;
    // A method, not a function property, so that the descriptor of one
    // kind is a ServerClassKind of any kind.
    facts(settings: SettingsOf<N>): SettingsFact[];
  };
  classesSlug: string;
  settingsSlug: string;
  label: string;
  title: string;
  intro: string;
  emptyText: string;
};

/** ClassSettings is the settings object of any kind that the fleet manager edits. */
export type ClassSettings = SettingsOf<ClassKindName>;

/** ClassSources holds every list that the class pages of the kind N read, in all namespaces. */
export type ClassSources<N extends ClassKindName = ClassKindName> = {
  classes: ClassOf<N>[];
  servers: ServerOf<N>[];
  settings: SettingsOf<N>[];
};

/**
 * ClassSnapshot is the first snapshot of the class pages of the kind N.
 * readErrors holds the error of each kind that the server could not read.
 */
export type ClassSnapshot<N extends ClassKindName = ClassKindName> =
  ClassSources<N> & { readErrors?: ReadError[] };

/** DATABASE_CLASSES describes the pages of the database classes. */
export const DATABASE_CLASSES: ServerClassKind<"database"> = {
  name: "database",
  classKind: "DatabaseServerClass",
  serverKind: "DatabaseServer",
  settings: {
    group: "providers.camunda.io",
    kind: "CloudNativePGSettings",
    title: "CloudNativePG settings",
    facts: (settings: CloudNativePGSettings) => [
      {
        label: "Image repository",
        value: settings.spec.imageRepository ?? "Not set",
      },
      {
        label: "Base backup schedule",
        value: settings.spec.archive?.baseBackupSchedule ?? "Not set",
      },
      {
        label: "PostgreSQL parameters",
        value: counted(
          Object.keys(settings.spec.parameters ?? {}).length,
          "parameter",
        ),
      },
    ],
  },
  classesSlug: "database-classes",
  settingsSlug: "database-class-settings",
  label: "Database classes",
  title: "Database class",
  intro:
    "A class names the controller that runs a PostgreSQL server, and the sizes that a new server can take.",
  emptyText: "No database class yet.",
};

/** SEARCH_CLASSES describes the pages of the search classes. */
export const SEARCH_CLASSES: ServerClassKind<"search"> = {
  name: "search",
  classKind: "SearchServerClass",
  serverKind: "SearchServer",
  settings: {
    group: "providers.camunda.io",
    kind: "ECKSettings",
    title: "ECK settings",
    facts: (settings: ECKSettings) => [
      {
        label: "StorageClass",
        value: storageClassText(settings.spec.storageClassName),
      },
      {
        label: "Keystore Secrets",
        value: counted(settings.spec.secureSettings?.length ?? 0, "Secret"),
      },
      {
        label: "Volumes on server delete",
        value:
          settings.spec.persistentVolumeClaimRetentionPolicy?.whenDeleted ??
          "Delete, the default",
      },
    ],
  },
  classesSlug: "search-classes",
  settingsSlug: "search-class-settings",
  label: "Search classes",
  title: "Search class",
  intro:
    "A class names the controller that runs a search server, and the sizes that a new server can take.",
  emptyText: "No search class yet.",
};

/** SERVER_CLASS_KINDS holds each kind of server that has class pages, in the order of the Setup navigation. */
export const SERVER_CLASS_KINDS = [DATABASE_CLASSES, SEARCH_CLASSES] as const;

/**
 * serverClassKind returns the class pages called name. A client component
 * takes the name, not the descriptor: a prop that crosses from the server
 * to the browser cannot hold the function of the settings facts.
 */
export function serverClassKind<N extends ClassKindName>(
  name: N,
): ServerClassKind<N> {
  return SERVER_CLASS_KINDS.find(
    (kind) => kind.name === name,
  ) as ServerClassKind as ServerClassKind<N>;
}

/** classKindOfServer returns the class pages of the server kind serverKind. */
export function classKindOfServer(
  serverKind: "DatabaseServer" | "SearchServer",
): ServerClassKind {
  return SERVER_CLASS_KINDS.find((kind) => kind.serverKind === serverKind)!;
}

/**
 * sourceKindsOf returns the kind of each list of ClassSources of kind, in
 * the order in which the pages read them: classes, servers, settings.
 */
export function sourceKindsOf(kind: ServerClassKind): {
  classes: KindName;
  servers: KindName;
  settings: KindName;
} {
  return {
    classes: kind.classKind,
    servers: kind.serverKind,
    settings: kind.settings.kind,
  };
}

function counted(count: number, noun: string): string {
  if (count === 0) return "None";
  return count === 1 ? `1 ${noun}` : `${count} ${noun}s`;
}

function storageClassText(name: string | undefined): string {
  if (name === undefined) return "Not set";
  return name === "" ? "None: only volumes without a class" : name;
}
