// This module runs in the browser and on the server.
import {
  classesHref,
  type ServerLike,
  type SettingsRef,
  serversOfClass,
  settingsHref,
} from "./classes";
import type { ServerClassKind } from "./kinds";
import { type ClassState, type ServerClass, classState } from "./state";

/** ClassRow is one class of the list of the classes of a kind. */
export type ClassRow = {
  name: string;
  controller: string;
  state: ClassState;
  offers: number;
  servers: number;
};

/** OfferRow is one size offer of a class. cpu and memory read "<request> / <limit>", with - for an amount that the offer does not set. */
export type OfferRow = {
  name: string;
  description: string;
  cpu: string;
  memory: string;
  instanceClass: string;
};

/** ServerCondition is the Ready condition of a server, as a page shows it. */
export type ServerCondition = {
  type: "Ready";
  status: "True" | "False" | "Unknown";
  reason: string;
  message: string;
};

/** ServerRow is one server of a class. ready is unset while the server has no Ready condition. */
export type ServerRow = {
  namespace: string;
  name: string;
  ready?: ServerCondition;
  version?: string;
};

/**
 * ClassDetail is what the page of a class shows. accepted is unset while
 * the class has no Accepted condition. updating is true while the
 * condition is for an older generation of the class. deleting is true
 * while the class waits for its deletion. settings.href is the editor of
 * the settings, for the settings kind that the fleet manager edits.
 */
export type ClassDetail = {
  name: string;
  controller: string;
  state: ClassState;
  accepted?: {
    status: "True" | "False" | "Unknown";
    reason: string;
    message: string;
    updating: boolean;
  };
  deleting: boolean;
  settings?: SettingsRef & { href?: string };
  offers: OfferRow[];
  servers: ServerRow[];
};

/** classHref is the path of the page of the class of kind called name. */
export function classHref(kind: ServerClassKind, name: string): string {
  return `${classesHref(kind)}/${encodeURIComponent(name)}`;
}

/** classRow returns the row of cls, with the number of servers of servers that name it. */
export function classRow(
  cls: ServerClass,
  servers: readonly ServerLike[],
): ClassRow {
  const name = cls.metadata.name ?? "";
  return {
    name,
    controller: cls.spec.controller,
    state: classState(cls),
    offers: cls.spec.sizes?.length ?? 0,
    servers: serversOfClass(servers, name).length,
  };
}

/**
 * classDetail returns the page of cls, a class of kind, with the servers of
 * servers that name it.
 */
export function classDetail(
  kind: ServerClassKind,
  cls: ServerClass,
  servers: readonly ServerLike[],
): ClassDetail {
  const name = cls.metadata.name ?? "";
  const condition = cls.status?.conditions?.find((c) => c.type === "Accepted");
  const generation = cls.metadata.generation;
  const ref = cls.spec.parametersRef;
  return {
    name,
    controller: cls.spec.controller,
    state: classState(cls),
    ...(condition && {
      accepted: {
        status: condition.status,
        reason: condition.reason,
        message: condition.message,
        updating:
          generation !== undefined &&
          (condition.observedGeneration ?? 0) < generation,
      },
    }),
    deleting: Boolean(cls.metadata.deletionTimestamp),
    ...(ref && {
      settings: {
        group: ref.group,
        kind: ref.kind,
        name: ref.name,
        ...(settingsHref(kind, ref) && { href: settingsHref(kind, ref) }),
      },
    }),
    offers: (cls.spec.sizes ?? []).map((offer) => ({
      name: offer.name,
      description: offer.description ?? "",
      cpu: amounts(
        offer.size.resources?.requests?.cpu,
        offer.size.resources?.limits?.cpu,
      ),
      memory: amounts(
        offer.size.resources?.requests?.memory,
        offer.size.resources?.limits?.memory,
      ),
      instanceClass: offer.size.instanceClass ?? "-",
    })),
    servers: serversOfClass(servers, name).map(serverRow),
  };
}

function amounts(
  request: number | string | undefined,
  limit: number | string | undefined,
): string {
  if (request === undefined && limit === undefined) return "-";
  return `${request ?? "-"} / ${limit ?? "-"}`;
}

function serverRow(server: ServerLike): ServerRow {
  const ready = server.status?.conditions?.find((c) => c.type === "Ready");
  return {
    namespace: server.metadata.namespace ?? "",
    name: server.metadata.name ?? "",
    ...(ready && {
      ready: {
        type: "Ready",
        status: ready.status,
        reason: ready.reason,
        message: ready.message,
      },
    }),
    ...(server.status?.version && { version: server.status.version }),
  };
}
