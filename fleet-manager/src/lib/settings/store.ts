import "server-only";
import type { Person } from "@/lib/auth/person";
import { getJSON, kubeConfig, unlessNotFound } from "@/lib/k8s/client";
import { objectPath } from "@/lib/k8s/kinds";
import { inOrder } from "@/lib/serial";
import { messageOf } from "@/lib/text";
import { staleError } from "@/lib/write/errors";
import { recordWrite } from "@/lib/write/record";
import type { KubeObject, WriteResult } from "@/lib/write/types";
import {
  WRITE_TIMEOUT_MS,
  WriteOnlyKindMap,
  directWriter,
  refKey,
} from "@/lib/write/writer";
import {
  SETTINGS_CONFIGMAP,
  type Settings,
  appNamespace,
  checkPatch,
  seedFromEnv,
  settingsFromData,
} from "./keys";

type ConfigMap = KubeObject & { data?: Record<string, string> };

/**
 * getSettings returns the settings from the ConfigMap fleet-manager-settings
 * in FLEET_NAMESPACE. When the ConfigMap is missing, it creates it from the
 * FLEET_SETTINGS_* variables first, on the API server also in Git mode.
 * It never changes a ConfigMap that exists. It throws when the API server refuses the read or the create.
 */
export async function getSettings(): Promise<Settings> {
  return (await readSettings()).settings;
}

/**
 * readSettings returns what getSettings returns, with the resourceVersion of
 * the ConfigMap. A page passes that version to updateSettings, so that a save
 * cannot undo a change that the page did not show.
 */
export async function readSettings(): Promise<{
  settings: Settings;
  resourceVersion: string;
}> {
  const live =
    (await read()) ?? (await inOrder(SETTINGS_CONFIGMAP, readOrCreate));
  return {
    settings: settingsFromData(live.data),
    resourceVersion: live.metadata.resourceVersion ?? "",
  };
}

/**
 * updateSettings sets the keys of patch and keeps every other key of the
 * ConfigMap, also a key that the fleet manager does not know. An empty
 * string unsets a setting. It returns Invalid without a request for a patch
 * that checkPatch refuses, and Stale when the ConfigMap changed between its
 * read and its write. With expectedVersion, it also returns Stale, and
 * writes nothing, when the ConfigMap is gone or no longer has that
 * resourceVersion.
 * It never retries. It writes to the API server, also in Git mode. It logs
 * one line with person and the names of the keys of patch, and no value.
 */
export async function updateSettings(
  person: Person,
  patch: Partial<Settings>,
  expectedVersion?: string,
): Promise<WriteResult> {
  const written = { intent: intentOf(patch), apply: [settingsObject({})] };
  return recordWrite(person, written, async (began) => {
    began("direct");
    const errors = checkPatch(patch);
    if (errors.length) return { ok: false, errors };
    return inOrder(SETTINGS_CONFIGMAP, () =>
      writePatch(patch, expectedVersion),
    );
  });
}

// The browser sends patch, so it can be no object.
function intentOf(patch: Partial<Settings> | null): string {
  return `Change the settings ${Object.keys(patch ?? {}).join(", ")}`;
}

async function writePatch(
  patch: Partial<Settings>,
  expectedVersion: string | undefined,
): Promise<WriteResult> {
  let live: ConfigMap | undefined;
  try {
    // A save of a page that read the settings must not create them again
    // when someone deleted the ConfigMap since.
    live = expectedVersion === undefined ? await readOrCreate() : await read();
  } catch (error) {
    return {
      ok: false,
      errors: [{ code: "Unavailable", message: messageOf(error) }],
    };
  }
  const object = settingsObject({ ...live?.data, ...patch });
  const version = live?.metadata.resourceVersion;
  if (expectedVersion !== undefined && expectedVersion !== version) {
    return {
      ok: false,
      errors: [
        staleError({
          apiVersion: object.apiVersion,
          kind: object.kind,
          namespace: object.metadata.namespace,
          name: object.metadata.name,
        }),
      ],
    };
  }
  return directWriter().apply({
    intent: intentOf(patch),
    directOnly: true,
    // force takes over a key that another manager, such as kubectl edit,
    // set. The resourceVersion of the read still refuses a stale write.
    force: true,
    apply: [object],
    preconditions: {
      [refKey({ kind: object.kind, ...object.metadata })]: version ?? "",
    },
  });
}

// An apply cannot create only a missing ConfigMap, so callers hold
// inOrder: a late first create would undo an update.
async function readOrCreate(): Promise<ConfigMap> {
  const live = await read();
  if (live) return live;
  // getWriter reads the settings, so the settings write through directWriter.
  const result = await directWriter().apply({
    intent: "Create the settings from the chart values",
    directOnly: true,
    apply: [settingsObject(seedFromEnv(process.env))],
  });
  if (!result.ok) {
    throw new Error(result.errors.map((e) => e.message).join(" "));
  }
  const created = await read();
  if (!created) throw new Error(`The ConfigMap ${SETTINGS_CONFIGMAP} is gone`);
  return created;
}

function read(): Promise<ConfigMap | undefined> {
  const path = objectPath(
    WriteOnlyKindMap.ConfigMap,
    appNamespace(),
    SETTINGS_CONFIGMAP,
  );
  return unlessNotFound(
    getJSON<ConfigMap>(kubeConfig(), path, WRITE_TIMEOUT_MS),
  );
}

function settingsObject(data: Record<string, string>): ConfigMap {
  return {
    apiVersion: "v1",
    kind: "ConfigMap",
    metadata: { name: SETTINGS_CONFIGMAP, namespace: appNamespace() },
    data,
  };
}
