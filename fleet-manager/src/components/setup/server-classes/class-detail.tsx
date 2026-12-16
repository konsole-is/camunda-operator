"use client";

import type { ReactNode } from "react";
import { Panel, Term, Terms } from "@/components/cluster/claim-tab";
import { DataTable } from "@/components/fleet/data-table";
import { NotRead, OldCopy } from "@/components/fleet/not-read";
import { ConditionBadge } from "@/components/setup/plugins/condition-badge";
import {
  type ClassDetail as Detail,
  classDetail,
} from "@/lib/serverclass/class-view";
import {
  type ClassKindName,
  type ClassSettings,
  type ClassSnapshot,
  type ClassSources,
  type ServerClassKind,
  serverClassKind,
} from "@/lib/serverclass/kinds";
import type { SettingsRead } from "@/lib/serverclass/settings-object";
import { type ReadError, unreadKinds } from "@/lib/k8s/unread";
import { SettingsReference } from "./settings-reference";
import { useClassSources } from "./sources";

/**
 * ClassDetailPage is the read-only page of the class of kind called name.
 * read is the read of a settings object of a kind that the fleet manager
 * does not edit, made when the page opened. errors holds the error of each
 * failed watch, and stale the kind of each list that is not current
 * (staleKinds). While the class kind is not read and the page has a copy
 * of the class, the page shows that copy and says that the copy can be
 * old. Once a read of the class kind has no class of the name, the page
 * says that it no longer exists.
 */
export function ClassDetailPage({
  kind,
  name,
  sources,
  read,
  errors,
  stale = [],
}: {
  kind: ServerClassKind;
  name: string;
  sources: ClassSources;
  read?: SettingsRead;
  errors: ReadError[];
  stale?: readonly string[];
}): ReactNode {
  const unread = unreadKinds({ errors, stale });
  const cls = sources.classes.find((c) => c.metadata.name === name);
  const detail = cls && classDetail(kind, cls, sources.servers);
  const known: ClassSettings | undefined = detail?.settings?.href
    ? sources.settings.find((s) => s.metadata.name === detail.settings?.name)
    : undefined;
  return (
    <div className="flex flex-col gap-6">
      <header className="flex min-w-0 flex-col gap-1">
        <h1 className="font-heading text-3xl font-bold tracking-[-0.02em] break-all">
          {name}
        </h1>
        <p className="text-sm text-muted">{`${kind.title}, read-only`}</p>
      </header>
      {errors.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}: {e.message}
        </p>
      ))}
      {!detail ? (
        unread.includes(kind.classKind) ? (
          <NotRead kinds={[kind.classKind]} />
        ) : (
          <p className="text-sm">This class no longer exists.</p>
        )
      ) : (
        <>
          {unread.includes(kind.classKind) && <OldCopy noun="class" />}
          <ControllerPanel detail={detail} />
          <SettingsReference
            kind={kind}
            settings={detail.settings}
            known={known}
            knownUnread={unread.includes(kind.settings.kind)}
            read={read}
          />
          <OffersPanel detail={detail} />
          <ServersPanel
            detail={detail}
            serverKind={kind.serverKind}
            unread={unread.includes(kind.serverKind)}
          />
        </>
      )}
    </div>
  );
}

/** ClassDetailLive is ClassDetailPage of the class pages called kindName, on their live sources, starting from initial. */
export function ClassDetailLive<N extends ClassKindName>({
  kindName,
  name,
  initial,
  read,
}: {
  kindName: N;
  name: string;
  initial: ClassSnapshot<N>;
  read?: SettingsRead;
}): ReactNode {
  const kind = serverClassKind(kindName);
  const { errors, stale, ...sources } = useClassSources(kind, initial);
  return (
    <ClassDetailPage
      kind={kind}
      name={name}
      sources={sources}
      read={read}
      errors={errors}
      stale={stale}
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

function ServersPanel({
  detail,
  serverKind,
  unread,
}: {
  detail: Detail;
  serverKind: string;
  unread: boolean;
}) {
  return (
    <Panel label="Servers">
      {unread ? (
        <NotRead kinds={[serverKind]} />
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
