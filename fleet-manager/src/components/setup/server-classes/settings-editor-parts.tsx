"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { Panel } from "@/components/cluster/claim-tab";
import { NotRead } from "@/components/fleet/not-read";
import { ConditionBadge } from "@/components/setup/plugins/condition-badge";
import type { ReadError } from "@/lib/k8s/unread";
import { classHref } from "@/lib/serverclass/class-view";
import type { ServerClassKind } from "@/lib/serverclass/kinds";
import { type ServerClass, classState } from "@/lib/serverclass/state";
import type { Change, Preview, WriteResult } from "@/lib/write/types";

/** SettingsActions are the writes of a settings editor: the server actions on the page, fakes in tests and stories. */
export type SettingsActions = {
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
};

/**
 * SettingsEditorFrame is the page of a settings editor: the name of the
 * settings object as the heading, title under it, the message of each of
 * errors, and then children.
 */
export function SettingsEditorFrame({
  name,
  title,
  errors,
  children,
}: {
  name: string;
  title: string;
  errors: ReadError[];
  children: ReactNode;
}): ReactNode {
  return (
    <div className="flex flex-col gap-6">
      <header className="flex min-w-0 flex-col gap-1">
        <h1 className="font-heading text-3xl font-bold tracking-[-0.02em] break-all">
          {name}
        </h1>
        <p className="text-sm text-muted">{title}</p>
      </header>
      {errors.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}: {e.message}
        </p>
      ))}
      {children}
    </div>
  );
}

/**
 * ClassesPanel lists classes, the classes of kind that use a settings
 * object, each with a link to its page and its state, and then note. While
 * read is false, the class kind is not read, and the panel says so in
 * place of the list.
 */
export function ClassesPanel({
  kind,
  classes,
  read,
  note,
}: {
  kind: ServerClassKind;
  classes: readonly ServerClass[];
  read: boolean;
  note: string;
}): ReactNode {
  return (
    <Panel label="Classes">
      {!read ? (
        <NotRead kinds={[kind.classKind]} />
      ) : classes.length === 0 ? (
        <p className="text-sm text-muted">No class uses these settings.</p>
      ) : (
        <>
          <ul className="flex flex-col gap-2">
            {classes.map((cls) => {
              const className = cls.metadata.name ?? "";
              const accepted = cls.status?.conditions?.find(
                (c) => c.type === "Accepted",
              );
              return (
                <li
                  key={className}
                  className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm"
                >
                  <Link
                    href={classHref(kind, className)}
                    className="relative font-mono text-info underline hit-area hover:text-text"
                  >
                    {className}
                  </Link>
                  {accepted ? (
                    <ConditionBadge type="Accepted" condition={accepted} />
                  ) : (
                    <span className="text-warn">{classState(cls).text}</span>
                  )}
                  {accepted?.status === "False" && accepted.message && (
                    <span className="text-text-2">{accepted.message}</span>
                  )}
                </li>
              );
            })}
          </ul>
          <p
            role="note"
            className="rounded-md border border-warn/40 bg-warn/10 p-3 text-sm text-text"
          >
            {note}
          </p>
        </>
      )}
    </Panel>
  );
}
