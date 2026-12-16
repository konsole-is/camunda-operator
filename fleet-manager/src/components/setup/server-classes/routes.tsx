import { notFound } from "next/navigation";
import type { ComponentType, ReactNode } from "react";
import { loadClassPage, loadClassSnapshot } from "@/lib/k8s/class-snapshot";
import { knownAbsent } from "@/lib/k8s/snapshot";
import type {
  ClassKindName,
  ClassSnapshot,
  ServerClassKind,
} from "@/lib/serverclass/kinds";
import type { WriteMode } from "@/lib/write/types";
import { writeMode } from "@/lib/write/writer";
import { ClassDetailLive } from "./class-detail";
import { ClassListLive } from "./class-list";
import type { SettingsActions } from "./settings-editor-parts";

/** ClassListRoute is the list page of the classes of kind, from the cache of the server. */
export async function ClassListRoute<N extends ClassKindName>({
  kind,
}: {
  kind: ServerClassKind<N>;
}): Promise<ReactNode> {
  return (
    <ClassListLive
      kindName={kind.name}
      initial={await loadClassSnapshot(kind)}
    />
  );
}

/**
 * ClassPageRoute is the page of the class of kind called name. It answers
 * not found only when the classes were read and none has the name.
 */
export async function ClassPageRoute<N extends ClassKindName>({
  kind,
  name,
}: {
  kind: ServerClassKind<N>;
  name: string;
}): Promise<ReactNode> {
  const loaded = await loadClassPage(kind, name);
  if (!loaded) notFound();
  return (
    <ClassDetailLive
      kindName={kind.name}
      name={name}
      initial={loaded.initial}
      read={loaded.read}
    />
  );
}

/**
 * ClassSettingsRoute is the editor of the settings object called name, of
 * the settings kind of kind, with Editor and actions. It answers not found
 * when settingsKind is another kind, and when the settings were read and
 * none has the name. Without a writer, the editor gets no mode.
 */
export async function ClassSettingsRoute<N extends ClassKindName>({
  kind,
  settingsKind,
  name,
  actions,
  Editor,
}: {
  kind: ServerClassKind<N>;
  settingsKind: string;
  name: string;
  actions: SettingsActions;
  Editor: ComponentType<{
    name: string;
    initial: ClassSnapshot<N>;
    mode?: WriteMode;
    actions: SettingsActions;
  }>;
}): Promise<ReactNode> {
  if (settingsKind !== kind.settings.kind) notFound();
  const [initial, mode] = await Promise.all([
    loadClassSnapshot(kind),
    writeMode().catch(() => undefined),
  ]);
  if (knownAbsent(initial.readErrors, settingsKind, initial.settings, name)) {
    notFound();
  }
  return <Editor name={name} initial={initial} mode={mode} actions={actions} />;
}
