import type {
  CamundaRelease,
  CamundaReleaseSpec,
} from "@/generated/crds/camundarelease";
import { apiVersionOf, KindMap } from "@/lib/k8s/kinds";
import { LAST_APPLIED_ANNOTATION, referenceNameError } from "@/lib/labels";
import { equalJSON } from "@/lib/policy";
import type { ValidationError } from "@/lib/schema";
import type { OwnVersionServers, ReleaseUsage } from "@/lib/usage";
import { deleteChangeOf } from "@/lib/write/delete";
import { keepEmpty } from "@/lib/write/ownership";
import { refKey } from "@/lib/write/refs";
import type { Change, KubeObject } from "@/lib/write/types";
import { usedByText } from "./rows";
import {
  allowsFloor,
  floorOf,
  lowestFloor,
  searchServerVersion,
} from "./search-server-versions";

const KIND = "CamundaRelease";
const API_VERSION = apiVersionOf(KindMap[KIND]);

/** RELEASE_CHANGE_NOTICE is the notice above the save of a release that exists. */
export const RELEASE_CHANGE_NOTICE =
  "A change rolls the pods of each resource that reads a changed field. A version change moves each user that does not set its own version. The Rollout tab moves clusters one by one.";

/** ReleaseDraft is the form of one release: its name and the spec as the admin edits it. */
export type ReleaseDraft = { name: string; spec: CamundaReleaseSpec };

/** draftOf returns the draft of release, or of a new release without a name and a version. */
export function draftOf(release: CamundaRelease | undefined): ReleaseDraft {
  return copyDraft(release, release?.metadata.name ?? "");
}

/** copyDraft returns a draft named name with a copy of the spec of source, or with an empty version without source. */
export function copyDraft(
  source: CamundaRelease | undefined,
  name: string,
): ReleaseDraft {
  return {
    name,
    spec: source ? structuredClone(source.spec) : { version: "" },
  };
}

// The blocks of the spec whose fields specOf compacts, and that it drops
// when they end up empty.
const BLOCKS = new Set([
  "connectors",
  "databaseServer",
  "images",
  "zeebe",
  "gateway",
  "operate",
  "tasklist",
  "admin",
]);

/**
 * specOf drops each empty string and empty list of the draft spec and of
 * its blocks, and each block that ends up empty. It drops each entry of
 * spec.searchServer.versions with an empty version. It keeps every other
 * field as it is.
 */
export function specOf(draft: ReleaseDraft): CamundaReleaseSpec {
  const spec: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(structuredClone(draft.spec))) {
    const kept =
      key === "searchServer" && isObject(value)
        ? compact({
            ...value,
            versions: (
              value as NonNullable<CamundaReleaseSpec["searchServer"]>
            ).versions?.filter((v) => v.version !== ""),
          })
        : BLOCKS.has(key) && isObject(value)
          ? compact(value)
          : value;
    if (!isEmpty(kept)) spec[key] = kept;
  }
  return spec as unknown as CamundaReleaseSpec;
}

const VERSION = /^\d+\.\d+\.\d+$/;
const MAJOR = /^\d+$/;
const ELASTICSEARCH_PATH = "spec.searchServer.versions.elasticsearch";

/**
 * draftErrors returns one error for each rule of the CRD that the draft
 * breaks, by path. The name is checked only for a new release, against
 * taken, the names of the releases that exist.
 */
export function draftErrors(
  draft: ReleaseDraft,
  opts: { isNew: boolean; taken: readonly string[] },
): ValidationError[] {
  const errors: ValidationError[] = [];
  const add = (path: string, message: string) => errors.push({ path, message });
  if (opts.isNew) {
    const invalid = referenceNameError(draft.name);
    if (draft.name === "") add("name", "Give the release a name.");
    else if (invalid) add("name", invalid);
    else if (opts.taken.includes(draft.name))
      add("name", "A release with this name exists.");
  }
  const { spec } = draft;
  if (!VERSION.test(spec.version))
    add("spec.version", "The Camunda version is a version such as 8.9.0.");
  const optional = (
    path: string,
    value: string | undefined,
    rule: RegExp,
    message: string,
  ) => {
    if (value && !rule.test(value)) add(path, message);
  };
  optional(
    "spec.connectors.version",
    spec.connectors?.version,
    VERSION,
    "The Connectors version is a version such as 8.9.7.",
  );
  const elasticsearch = searchServerVersion(spec, "elasticsearch");
  optional(
    ELASTICSEARCH_PATH,
    elasticsearch,
    VERSION,
    "The Elasticsearch version is a version such as 9.2.4.",
  );
  const lowest = lowestFloor("elasticsearch");
  if (
    elasticsearch &&
    VERSION.test(elasticsearch) &&
    lowest &&
    !allowsFloor(lowest, elasticsearch)
  )
    add(
      ELASTICSEARCH_PATH,
      `Camunda needs ${lowest.text}. A search server refuses a lower version.`,
    );
  optional(
    "spec.databaseServer.version",
    spec.databaseServer?.version,
    MAJOR,
    "The PostgreSQL version is a major version such as 17.",
  );
  return errors;
}

/**
 * draftWarnings returns one warning for each version of the draft that the
 * editor accepts but that the Camunda minor of the release does not
 * support, by path. A cluster of the release then waits for its search
 * server, but the release can still be saved.
 */
export function draftWarnings(draft: ReleaseDraft): ValidationError[] {
  const version = searchServerVersion(draft.spec, "elasticsearch");
  const lowest = lowestFloor("elasticsearch");
  const own = floorOf("elasticsearch", draft.spec.version);
  if (
    !version ||
    !lowest ||
    !own ||
    !allowsFloor(lowest, version) ||
    allowsFloor(own.floor, version)
  )
    return [];
  return [
    {
      path: ELASTICSEARCH_PATH,
      message: `Camunda ${own.minor} needs ${own.floor.text}. A cluster of this release is not Ready while its search server runs a lower version.`,
    },
  ];
}

/**
 * changeCount counts the top-level fields of the spec that the draft
 * changes against base, and the name of a new release.
 */
export function changeCount(
  base: CamundaRelease | undefined,
  draft: ReleaseDraft,
  isNew: boolean,
): number {
  const before: Record<string, unknown> = { ...specOf(draftOf(base)) };
  const after: Record<string, unknown> = { ...specOf(draft) };
  const keys = new Set([...Object.keys(before), ...Object.keys(after)]);
  const changed = [...keys].filter((k) => !equalJSON(before[k], after[k]));
  return changed.length + (isNew && draft.name !== "" ? 1 : 0);
}

/**
 * createChange applies a new release with the spec of specOf. The write
 * fails with Stale when a release of that name exists.
 */
export function createChange(draft: ReleaseDraft): Change {
  return {
    intent: `Create the release ${draft.name}`,
    apply: [
      {
        apiVersion: API_VERSION,
        kind: KIND,
        metadata: { name: draft.name },
        spec: specOf(draft),
      },
    ],
    create: [refKey({ kind: KIND, name: draft.name })],
  };
}

/**
 * updateChange applies live with the spec of specOf, with the
 * resourceVersion of live as its precondition, and without force. It
 * keeps the labels and annotations of live, without the last applied file
 * of kubectl.
 */
export function updateChange(
  live: CamundaRelease,
  draft: ReleaseDraft,
): Change {
  const name = live.metadata.name ?? "";
  const { labels, annotations } = live.metadata;
  const kept = Object.fromEntries(
    Object.entries(annotations ?? {}).filter(
      ([key]) => key !== LAST_APPLIED_ANNOTATION,
    ),
  );
  const object: KubeObject = {
    apiVersion: API_VERSION,
    kind: KIND,
    metadata: {
      name,
      ...(labels && { labels }),
      ...(Object.keys(kept).length > 0 && { annotations: kept }),
    },
    spec: specOf(draft),
  };
  return keepEmpty(
    {
      intent: `Change the release ${name}`,
      apply: [object],
      ...preconditionsOf([live]),
    },
    live,
    { ...object, spec: draft.spec },
  );
}

/** deleteChange deletes each of releases while it still has its resourceVersion and its UID. */
export function deleteChange(releases: readonly CamundaRelease[]): Change {
  const names = releases.map((r) => r.metadata.name ?? "");
  return deleteChangeOf(
    releases.map((r) => ({
      apiVersion: API_VERSION,
      kind: KIND,
      metadata: r.metadata,
    })),
    names.length === 1
      ? `Delete the release ${names[0]}`
      : `Delete the releases ${names.join(", ")}`,
  );
}

/**
 * saveEffects returns the effect lines of the save of draft for the users
 * of the release. Clusters and claims count only when the save changes a
 * field other than a storage version. A search server or a database
 * server counts only when the save changes the version of its engine and
 * the server does not set its own version (ownVersions lists those
 * servers), because the release gives it nothing else. Each changed
 * version that reaches a counting user gets its own line. It
 * returns no line when only users that do not count use the release.
 */
export function saveEffects(
  base: CamundaRelease | undefined,
  draft: ReleaseDraft,
  usage: ReleaseUsage,
  ownVersions: OwnVersionServers,
): string[] {
  if (!base) return ["The release is new. No resource uses it yet."];
  const changed = VERSIONS.filter(
    (v) => (v.of(base.spec) ?? "") !== (v.of(draft.spec) ?? ""),
  );
  const reached = (users: "searchServers" | "databaseServers") =>
    changed.some((v) => v.users === users)
      ? usage[users].filter((ref) => !ownVersions[users].includes(ref))
      : [];
  const clustersRead = !equalJSON(
    clusterFields(specOf(draftOf(base))),
    clusterFields(specOf(draft)),
  );
  const rolling: ReleaseUsage = {
    clusters: clustersRead ? usage.clusters : [],
    claims: clustersRead ? usage.claims : [],
    searchServers: reached("searchServers"),
    databaseServers: reached("databaseServers"),
  };
  const resources =
    rolling.clusters.length +
    rolling.searchServers.length +
    rolling.databaseServers.length;
  if (resources > 0) {
    const lines = [
      `${usedByText(rolling)} ${resources === 1 ? "uses" : "use"} this release. Their pods roll.`,
    ];
    for (const v of changed) {
      if (rolling[v.users].length > 0)
        lines.push(
          `The ${v.label} version changes from ${v.of(base.spec) || "none"} to ${v.of(draft.spec) || "none"} for each ${v.user} that does not set its own.`,
        );
    }
    return lines;
  }
  const claims = rolling.claims.length;
  if (claims > 0)
    return [
      `${usedByText({ ...rolling, searchServers: [], databaseServers: [] })} ${claims === 1 ? "names" : "name"} this release. Their clusters take the change when they are made.`,
    ];
  const users =
    usage.clusters.length +
    usage.claims.length +
    usage.searchServers.length +
    usage.databaseServers.length;
  if (users > 0) return [];
  return ["No resource uses this release."];
}

/**
 * saveReview returns the lines of the review of the save of draft: the
 * lines of saveEffects, then RELEASE_CHANGE_NOTICE for a release that
 * exists. It gives no notice when saveEffects gives no line.
 */
export function saveReview(
  base: CamundaRelease | undefined,
  draft: ReleaseDraft,
  usage: ReleaseUsage,
  ownVersions: OwnVersionServers,
): string[] {
  const lines = saveEffects(base, draft, usage, ownVersions);
  return base && lines.length > 0 ? [...lines, RELEASE_CHANGE_NOTICE] : lines;
}

const VERSIONS: readonly {
  label: string;
  of: (spec: CamundaReleaseSpec) => string | undefined;
  users: keyof ReleaseUsage;
  user: string;
}[] = [
  {
    label: "Camunda",
    of: (spec) => spec.version,
    users: "clusters",
    user: "cluster",
  },
  {
    label: "Connectors",
    of: (spec) => spec.connectors?.version,
    users: "clusters",
    user: "cluster",
  },
  {
    label: "Elasticsearch",
    of: (spec) => searchServerVersion(spec, "elasticsearch"),
    users: "searchServers",
    user: "search server",
  },
  {
    label: "PostgreSQL",
    of: (spec) => spec.databaseServer?.version,
    users: "databaseServers",
    user: "database server",
  },
];

function preconditionsOf(
  releases: readonly CamundaRelease[],
): Pick<Change, "preconditions"> {
  const preconditions = Object.fromEntries(
    releases.flatMap((r) =>
      r.metadata.resourceVersion === undefined
        ? []
        : [
            [
              refKey({ kind: KIND, name: r.metadata.name ?? "" }),
              r.metadata.resourceVersion,
            ],
          ],
    ),
  );
  return Object.keys(preconditions).length > 0 ? { preconditions } : {};
}

// A CamundaCluster reads none of these blocks of its release.
const STORAGE_BLOCKS = new Set(["searchServer", "databaseServer"]);

function clusterFields(spec: CamundaReleaseSpec): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(spec).filter(([key]) => !STORAGE_BLOCKS.has(key)),
  );
}

function compact(block: Record<string, unknown>): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(block).filter(([, value]) => !isEmpty(value)),
  );
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isEmpty(value: unknown): boolean {
  if (value === undefined || value === "") return true;
  if (Array.isArray(value)) return value.length === 0;
  if (isObject(value)) return Object.keys(value).length === 0;
  return false;
}
