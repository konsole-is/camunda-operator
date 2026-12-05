"use client";

import type { ReactNode } from "react";
import { Panel, Term, Terms } from "@/components/cluster/claim-tab";
import { DataTable } from "@/components/fleet/data-table";
import { NotRead, OldCopy } from "@/components/fleet/not-read";
import { ConditionBadge } from "@/components/setup/plugins/condition-badge";
import {
  type ClassDetail as Detail,
  classDetail,
} from "@/lib/databaseservers/class-view";
import type { SettingsRead } from "@/lib/databaseservers/settings-object";
import { type ReadError, unreadKinds } from "@/lib/k8s/unread";
import { SettingsReference } from "./settings-reference";
import {
  type ClassSnapshot,
  type ClassSources,
  useClassSources,
} from "./sources";

/**
 * ClassDetailPage is the read-only page of the database class called name.
 * read is the read of a settings object of a kind that the fleet manager
 * does not edit, made when the page opened. errors holds the error of each
 * failed watch, stale the kind of each list whose watch is not fresh
 * (freshKey), and outdated each kind of outdatedKinds. While
 * DatabaseServerClass is not read and the page has a copy of the class, the
 * page shows that copy. While DatabaseServerClass is in outdated, it says
 * that the copy can be old. Once a read of DatabaseServerClass has no class
 * of the name, the page says that it no longer exists.
 */
export function ClassDetailPage({
  name,
  sources,
  read,
  errors,
  stale = [],
  outdated = [],
}: {
  name: string;
  sources: ClassSources;
  read?: SettingsRead;
  errors: ReadError[];
  stale?: readonly string[];
  outdated?: readonly string[];
}): ReactNode {
  const unread = unreadKinds({ errors, stale });
  const cls = sources.classes.find((c) => c.metadata.name === name);
  const detail = cls && classDetail(cls, sources.servers);
  const known =
    detail?.settings?.href &&
    sources.settings.find((s) => s.metadata.name === detail.settings?.name);
  return (
    <div className="flex flex-col gap-6">
      <header className="flex min-w-0 flex-col gap-1">
        <h1 className="font-heading text-3xl font-bold tracking-[-0.02em] break-all">
          {name}
        </h1>
        <p className="text-sm text-muted">Database class, read-only</p>
      </header>
      {errors.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}: {e.message}
        </p>
      ))}
      {!detail ? (
        unread.includes("DatabaseServerClass") ? (
          <NotRead kinds={["DatabaseServerClass"]} />
        ) : (
          <p className="text-sm">This class no longer exists.</p>
        )
      ) : (
        <>
          {outdated.includes("DatabaseServerClass") && <OldCopy noun="class" />}
          <ControllerPanel detail={detail} />
          <SettingsReference
            settings={detail.settings}
            known={known || undefined}
            knownUnread={unread.includes("CloudNativePGSettings")}
            read={read}
          />
          <OffersPanel detail={detail} />
          <ServersPanel
            detail={detail}
            unread={unread.includes("DatabaseServer")}
          />
        </>
      )}
    </div>
  );
}

/** ClassDetailLive is ClassDetailPage on the live sources, starting from initial. */
export function ClassDetailLive({
  name,
  initial,
  read,
}: {
  name: string;
  initial: ClassSnapshot;
  read?: SettingsRead;
}): ReactNode {
  const { errors, stale, outdated, ...sources } = useClassSources(initial);
  return (
    <ClassDetailPage
      name={name}
      sources={sources}
      read={read}
      errors={errors}
      stale={stale}
      outdated={outdated}
    />
  );
}

function ControllerPanel({ detail }: { detail: Detail }) {
  const { accepted } = detail;
  return (
    <Panel label="Controller">
      <Terms>
        <Term label="Controller">
          <span className="font-mono">{detail.controller}</span>
        </Term>
        <Term label="State">
          {accepted ? (
            <ConditionBadge
              type="Accepted"
              condition={{ type: "Accepted", ...accepted }}
            />
          ) : (
            <span className="text-warn">{detail.state.text}</span>
          )}
        </Term>
        {accepted?.message && <Term label="Message">{accepted.message}</Term>}
      </Terms>
      {!accepted && (
        <p className="text-sm text-muted">
          No controller serves the class, so its servers show no Ready condition
          and do not start.
        </p>
      )}
      {accepted?.updating && (
        <p className="text-sm text-muted">
          The controller did not check the last change of the class yet.
        </p>
      )}
      {detail.deleting && (
        <p className="text-sm text-warn">
          The class is being deleted. It stays while a server uses it.
        </p>
      )}
    </Panel>
  );
}

function OffersPanel({ detail }: { detail: Detail }) {
  return (
    <Panel label="Size offers">
      {detail.offers.length === 0 ? (
        <p className="text-sm text-muted">
          The class offers no sizes, so a new server can take any size.
        </p>
      ) : (
        <DataTable
          label="Size offers of the class"
          toolbar={false}
          columns={[
            { key: "name", label: "Name" },
            { key: "description", label: "Description" },
            { key: "cpu", label: "CPU (request / limit)" },
            { key: "memory", label: "Memory (request / limit)" },
            { key: "instanceClass", label: "Instance class" },
          ]}
          rows={detail.offers.map((offer) => ({
            id: offer.name,
            cells: {
              name: <span className="font-mono">{offer.name}</span>,
              description: offer.description || "-",
              cpu: offer.cpu,
              memory: offer.memory,
              instanceClass: offer.instanceClass,
            },
          }))}
        />
      )}
    </Panel>
  );
}

function ServersPanel({ detail, unread }: { detail: Detail; unread: boolean }) {
  return (
    <Panel label="Servers">
      {unread ? (
        <NotRead kinds={["DatabaseServer"]} />
      ) : detail.servers.length === 0 ? (
        <p className="text-sm text-muted">No server uses the class.</p>
      ) : (
        <DataTable
          label="Servers of the class"
          toolbar={false}
          columns={[
            { key: "namespace", label: "Namespace" },
            { key: "name", label: "Name" },
            { key: "ready", label: "Ready" },
            { key: "version", label: "Version" },
          ]}
          rows={detail.servers.map((server) => ({
            id: `${server.namespace}/${server.name}`,
            cells: {
              namespace: server.namespace,
              name: <span className="font-mono">{server.name}</span>,
              ready: <ConditionBadge type="Ready" condition={server.ready} />,
              version: server.version ?? "Not reported yet",
            },
          }))}
        />
      )}
    </Panel>
  );
}
