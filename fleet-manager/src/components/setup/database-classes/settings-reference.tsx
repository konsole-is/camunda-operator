"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import { Panel, ShowYaml, Term, Terms } from "@/components/cluster/claim-tab";
import { LINK } from "@/components/setup/plugins/tab-parts";
import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import type { SettingsRef } from "@/lib/databaseservers/classes";
import {
  CLASS_SETTINGS_READ_LABEL,
  type SettingsRead,
} from "@/lib/databaseservers/settings-object";

/**
 * SettingsReference is the Settings panel of a class page. settings is the
 * reference of the class, with href for a kind that the fleet manager
 * edits. known is the object of such a kind from the live list, and
 * knownUnread is true while that list is not read. read is the read of the
 * object of another kind when the page opened. A read of another reference
 * than settings is not shown.
 */
export function SettingsReference({
  settings,
  known,
  knownUnread = false,
  read,
}: {
  settings?: SettingsRef & { href?: string };
  known?: CloudNativePGSettings;
  knownUnread?: boolean;
  read?: SettingsRead;
}): ReactNode {
  if (!settings) {
    return (
      <Panel label="Settings">
        <p className="text-sm text-muted">The class names no settings.</p>
      </Panel>
    );
  }
  return (
    <Panel
      label="Settings"
      action={
        settings.href && (
          <Link href={settings.href} className={LINK}>
            Edit the settings
          </Link>
        )
      }
    >
      <Terms>
        <Term label="Group">
          <span className="font-mono">{settings.group}</span>
        </Term>
        <Term label="Kind">
          <span className="font-mono">{settings.kind}</span>
        </Term>
        <Term label="Name">
          <span className="font-mono">{settings.name}</span>
        </Term>
        {settings.href && known && (
          <>
            <Term label="Image repository">
              {known.spec.imageRepository ?? "Not set"}
            </Term>
            <Term label="Base backup schedule">
              {known.spec.archive?.baseBackupSchedule ?? "Not set"}
            </Term>
          </>
        )}
      </Terms>
      {settings.href ? (
        !known && (
          <p className="text-sm text-muted">
            {knownUnread
              ? `Not known: the fleet manager has no current list of ${settings.kind}.`
              : `The ${settings.kind} ${settings.name} does not exist.`}
          </p>
        )
      ) : (
        <OtherKind settings={settings} read={read} />
      )}
    </Panel>
  );
}

function OtherKind({
  settings,
  read,
}: {
  settings: SettingsRef;
  read?: SettingsRead;
}): ReactNode {
  if (
    !read ||
    read.ref.group !== settings.group ||
    read.ref.kind !== settings.kind ||
    read.ref.name !== settings.name
  ) {
    return (
      <p className="text-sm text-muted">
        The settings reference changed. Reload the page to read the new object.
      </p>
    );
  }
  if (read.state === "read") {
    return (
      <div className="flex flex-col gap-2">
        <p className="text-sm text-muted">
          The fleet manager cannot edit this kind. It read the object when the
          page opened, at <time dateTime={read.readAt}>{read.readAt}</time>.
        </p>
        <ShowYaml yaml={read.yaml} label={`${settings.kind} YAML`} />
      </div>
    );
  }
  return <p className="text-sm text-warn">{readText(settings, read)}</p>;
}

/** readText says why the page shows no object of settings. */
function readText(
  settings: SettingsRef,
  read: Exclude<SettingsRead, { state: "read" }>,
): string {
  switch (read.state) {
    case "refused":
      return read.reason;
    case "not-installed":
      return `The kind ${settings.kind} of ${settings.group} is not installed.`;
    case "namespaced":
      return `The reference names a namespaced kind. The settings of a class are cluster-scoped.`;
    case "missing":
      return `The ${settings.kind} ${settings.name} does not exist.`;
    case "forbidden":
      return `The fleet manager has no right to read ${settings.kind}. A ClusterRole with the label ${CLASS_SETTINGS_READ_LABEL}: "true" gives it that right.`;
    case "failed":
      return `Could not read the ${settings.kind} ${settings.name}: ${read.message}`;
  }
}
