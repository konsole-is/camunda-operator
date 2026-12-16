"use client";

import type { ReactNode } from "react";
import { DataTable } from "@/components/fleet/data-table";
import { NotRead } from "@/components/fleet/not-read";
import {
  type ClassRow,
  classHref,
  classRow,
} from "@/lib/serverclass/class-view";
import { type ReadError, unreadKinds } from "@/lib/k8s/unread";
import { byCodeUnit } from "@/lib/policy/json";
import {
  type ClassKindName,
  type ClassSnapshot,
  type ServerClassKind,
  serverClassKind,
} from "@/lib/serverclass/kinds";
import { useClassSources } from "./sources";

/**
 * ClassList is the list page of the classes of kind, read-only. Each of
 * errors, except one of the settings kind of kind, shows above the table,
 * and the rows stay. While the list of servers is not read, the number of
 * servers is Not known. stale holds the kinds whose watch is not fresh
 * (freshKey).
 */
export function ClassList({
  kind,
  rows,
  errors,
  stale = [],
}: {
  kind: ServerClassKind;
  rows: ClassRow[];
  errors: ReadError[];
  stale?: readonly string[];
}): ReactNode {
  // The list shows nothing of the settings objects.
  const settingsKind: string = kind.settings.kind;
  const shown = errors.filter((e) => e.kind !== settingsKind);
  const unread = unreadKinds({ errors: shown, stale }).filter(
    (k) => k !== settingsKind,
  );
  const serversUnread = unread.includes(kind.serverKind);
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-1">
        <h1 className="font-heading text-3xl font-bold tracking-[-0.02em]">
          {kind.label}
        </h1>
        <p className="text-sm text-muted">{kind.intro}</p>
      </div>
      {shown.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}: {e.message}
        </p>
      ))}
      <NotRead kinds={unread} />
      <DataTable
        label={kind.label}
        toolbar={false}
        emptyText={unread.includes(kind.classKind) ? "" : kind.emptyText}
        columns={[
          { key: "name", label: "Name", sortable: true },
          { key: "controller", label: "Controller", sortable: true },
          { key: "state", label: "State", sortable: true },
          { key: "offers", label: "Size offers", sortable: true },
          { key: "servers", label: "Servers", sortable: true },
        ]}
        rows={[...rows]
          .sort((a, b) => byCodeUnit(a.name, b.name))
          .map((row) => ({
            id: row.name,
            label: row.name,
            href: classHref(kind, row.name),
            sort: {
              name: row.name,
              controller: row.controller,
              state: row.state.text,
              offers: row.offers,
              servers: serversUnread ? -1 : row.servers,
            },
            cells: {
              name: <span className="font-mono">{row.name}</span>,
              controller: (
                <span className="font-mono text-xs">{row.controller}</span>
              ),
              state: (
                <span className={row.state.accepted ? "text-ok" : "text-warn"}>
                  {row.state.text}
                </span>
              ),
              offers: row.offers,
              servers: serversUnread ? "Not known" : row.servers,
            },
          }))}
      />
    </div>
  );
}

/** ClassListLive is ClassList of the class pages called kindName, on their live sources, starting from initial. */
export function ClassListLive<N extends ClassKindName>({
  kindName,
  initial,
}: {
  kindName: N;
  initial: ClassSnapshot<N>;
}) {
  const kind = serverClassKind(kindName);
  const sources = useClassSources(kind, initial);
  return (
    <ClassList
      kind={kind}
      rows={sources.classes.map((cls) => classRow(cls, sources.servers))}
      errors={sources.errors}
      stale={sources.stale}
    />
  );
}
