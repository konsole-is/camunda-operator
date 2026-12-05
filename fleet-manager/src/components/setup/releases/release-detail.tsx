"use client";

import Link from "next/link";
import { type ReactNode, useState } from "react";
import { NotRead } from "@/components/fleet/not-read";
import type { SecretRefs } from "@/components/fleet/secret-ref-picker";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { Resource } from "@/lib/k8s/kinds";
import {
  type ReadError,
  type SourceReads,
  unreadKinds,
} from "@/lib/k8s/unread";
import type {
  Change,
  Preview,
  WriteMode,
  WriteResult,
} from "@/lib/write/types";
import type { ImagesTable } from "@/startup/bundled-data";
import { ReleaseEnvironments } from "./release-environments";
import { ReleaseSettings } from "./release-settings";
import { RELEASE_TABS, type ReleaseTab, releaseTabOf } from "./release-tabs";
import type { RolloutData } from "./rollout";
import {
  type RolloutLists,
  type RolloutSnapshot,
  useRolloutSources,
} from "./rollout-sources";
import { type FailedMove, RolloutTab } from "./rollout-tab";
import {
  type ReleasesData,
  type ReleasesSnapshot,
  useReleaseSources,
} from "./sources";

/**
 * ReleaseActions are the writes of the release pages: the server actions on
 * the page, fakes in tests and stories. previewChange and applyChange write
 * CamundaReleases, previewMove and applyMove the cluster claims of a move
 * to a release.
 */
export type ReleaseActions = {
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
  previewMove: (change: Change) => Promise<Preview>;
  applyMove: (change: Change) => Promise<WriteResult>;
};

/**
 * ReleaseDetailData is what the release page reads on the server: the name
 * of the release, the first snapshot of the sources and of the lists of the
 * Rollout tab, the images table, and the Secret refs of each namespace
 * whose Secrets an env entry can name.
 */
export type ReleaseDetailData = {
  name: string;
  sources: ReleasesSnapshot;
  rollout: RolloutSnapshot;
  imagesTable: ImagesTable;
  secrets: Readonly<Record<string, SecretRefs>>;
};

/** ReleaseDetailLive is the release page on the live sources, opened on tab. */
export function ReleaseDetailLive({
  data,
  tab,
  mode,
  actions,
}: {
  data: ReleaseDetailData;
  tab: ReleaseTab;
  mode?: WriteMode;
  actions: ReleaseActions;
}): ReactNode {
  const sources = useReleaseSources(data.sources);
  const rollout = useRolloutSources(data.rollout);
  return (
    <ReleaseDetail
      sources={sources}
      rollout={rollout}
      name={data.name}
      imagesTable={data.imagesTable}
      secrets={data.secrets}
      tab={tab}
      mode={mode}
      actions={actions}
    />
  );
}

/**
 * ReleaseDetail is the page of the release name, with a tab for each
 * entry of RELEASE_TABS: the Settings tab, and the Rollout tab, which moves
 * clusters to the release and is the only tab that reads rollout. A tab
 * change sets the tab query parameter without a navigation. While
 * CamundaRelease is not read and the page has no copy of the release, it
 * shows no tabs and says that the release is not known.
 */
export function ReleaseDetail({
  sources,
  rollout,
  name,
  imagesTable,
  secrets,
  tab: initialTab,
  mode,
  actions,
}: {
  sources: ReleasesData & { errors: ReadError[] } & SourceReads;
  rollout: RolloutLists & SourceReads;
  name: string;
  imagesTable: ImagesTable;
  secrets: Readonly<Record<string, SecretRefs>>;
  tab: ReleaseTab;
  mode?: WriteMode;
  actions: ReleaseActions;
}): ReactNode {
  const [tab, setTab] = useState(initialTab);
  // The Rollout tab unmounts on a tab change, and its failed move stays.
  const [failed, setFailed] = useState<FailedMove>();
  const release = sources.releases.find((r) => r.metadata.name === name) as
    Resource<"CamundaRelease"> | undefined;
  // A Resource is plain JSON, so it differs from its model type only in its
  // timestamps, which the move does not read.
  const rolloutData = {
    ...sources,
    ...rollout,
    errors: [...(sources.errors ?? []), ...(rollout.errors ?? [])],
    stale: [...(sources.stale ?? []), ...(rollout.stale ?? [])],
  } as unknown as RolloutData & SourceReads;
  const selectTab = (value: string) => {
    const next = releaseTabOf(value);
    setTab(next);
    window.history.replaceState(null, "", `?tab=${next}`);
  };
  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="min-w-0 font-mono text-3xl font-bold tracking-[-0.02em] break-all">
          {name}
        </h1>
        <Button asChild variant="outline">
          <Link href={`/setup/new-release?from=${encodeURIComponent(name)}`}>
            Copy this release
          </Link>
        </Button>
      </header>
      {!release && unreadKinds(sources).includes("CamundaRelease") ? (
        <>
          {sources.errors.map((e) => (
            <p key={e.kind} role="alert" className="text-sm text-bad">
              Could not read {e.kind}: {e.message}
            </p>
          ))}
          <NotRead kinds={["CamundaRelease"]} />
        </>
      ) : (
        <Tabs value={tab} onValueChange={selectTab}>
          <TabsList>
            {RELEASE_TABS.map((t) => (
              <TabsTrigger key={t.value} value={t.value}>
                {t.label}
              </TabsTrigger>
            ))}
          </TabsList>
          <TabsContent value="settings">
            <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
              <ReleaseSettings
                sources={sources}
                name={name}
                imagesTable={imagesTable}
                secrets={secrets}
                mode={mode}
                actions={actions}
              />
              <ReleaseEnvironments
                release={name}
                environments={sources.environments}
              />
            </div>
          </TabsContent>
          <TabsContent value="rollout">
            {release ? (
              <RolloutTab
                release={release}
                data={rolloutData}
                mode={mode}
                actions={actions}
                failed={failed}
                onFailed={setFailed}
              />
            ) : (
              <p role="alert" className="text-sm text-bad">
                The release {name} does not exist.
              </p>
            )}
          </TabsContent>
        </Tabs>
      )}
    </div>
  );
}
