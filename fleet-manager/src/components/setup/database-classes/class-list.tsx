"use client";

import type { ReactNode } from "react";
import { DataTable } from "@/components/fleet/data-table";
import { NotRead } from "@/components/fleet/not-read";
import {
  type ClassRow,
  classHref,
  classRow,
} from "@/lib/serverclass/class-view";
import { DATABASE_CLASSES } from "@/lib/serverclass/kinds";
import { type ReadError, unreadKinds } from "@/lib/k8s/unread";
import { byCodeUnit } from "@/lib/policy/json";
import { type ClassSnapshot, useClassSources } from "./sources";

/**
 * ClassList is the list page of the database classes, read-only. Each of
 * errors, except one of CloudNativePGSettings, shows above the table, and
 * the rows stay. While the list of servers is not read, the number of
 * servers is Not known. stale holds the kinds whose watch is not fresh
 * (freshKey).
 */
export function ClassList({
  rows,
  errors,
  stale = [],
}: {
  rows: ClassRow[];
  errors: ReadError[];
  stale?: readonly string[];
}): ReactNode {
  // The list shows nothing of the settings objects.
  const shown = errors.filter((e) => e.kind !== "CloudNativePGSettings");
  const unread = unreadKinds({ errors: shown, stale }).filter(
    (kind) => kind !== "CloudNativePGSettings",
  );
  const serversUnread = unread.includes("DatabaseServer");
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-1">
        <h1 className="font-heading text-3xl font-bold tracking-[-0.02em]">
          Database classes
        </h1>
        <p className="text-sm text-muted">
          A class names the controller that runs a PostgreSQL server, and the
          sizes that a new server can take.
        </p>
      </div>
      {shown.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}: {e.message}
        </p>
      ))}
      <NotRead kinds={unread} />
      <DataTable
        label="Database classes"
        toolbar={false}
        emptyText={
          unread.includes("DatabaseServerClass") ? "" : "No database class yet."
        }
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
            href: classHref(DATABASE_CLASSES, row.name),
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

/** ClassListLive is ClassList on the live sources, starting from initial. */
export function ClassListLive({ initial }: { initial: ClassSnapshot }) {
  const sources = useClassSources(initial);
  return (
    <ClassList
      rows={sources.classes.map((cls) => classRow(cls, sources.servers))}
      errors={sources.errors}
      stale={sources.stale}
    />
  );
}
