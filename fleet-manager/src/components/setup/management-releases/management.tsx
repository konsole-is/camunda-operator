"use client";

import Link from "next/link";
import { useState } from "react";
import { DataTable } from "@/components/fleet/data-table";
import type { SecretRefs } from "@/components/fleet/secret-ref-picker";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { unreadKinds } from "@/lib/k8s/unread";
import { tabOf } from "@/lib/tabs";
import { managementReleaseUsers } from "@/lib/usage";
import type { WriteMode } from "@/lib/write/types";
import {
  APP_LABELS,
  APPS,
  hrefOf,
  type ManagementActions,
  type ManagementData,
  type ManagementSnapshot,
} from "./model";
import { ManagementRollout } from "./rollout-tab";
import { ManagementSettings } from "./settings";
import { useManagementSources } from "./sources";

const TABS = [
  { value: "settings", label: "Settings" },
  { value: "environments", label: "Environments" },
  { value: "rollout", label: "Rollout" },
] as const;

type PageData = { initial: ManagementSnapshot; mode?: WriteMode };

function ReadErrors({ data }: { data: ManagementData }) {
  return (
    <>
      {data.errors?.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}. {e.message}
        </p>
      ))}
      {Boolean(data.stale?.length) && (
        <p role="status">
          Waiting for current data from {data.stale?.join(", ")}.
        </p>
      )}
    </>
  );
}

export function ManagementListLive({ initial, mode }: PageData) {
  const data = useManagementSources(initial);
  const unread = unreadKinds(data);
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="font-heading text-3xl font-bold tracking-[-0.02em]">
          Management releases
        </h1>
        {mode && (
          <Button asChild>
            <Link href="/setup/new-management-release">
              New management release
            </Link>
          </Button>
        )}
      </div>
      <ReadErrors data={data} />
      <DataTable
        label="Management releases"
        columns={[
          { key: "name", label: "Name", sortable: true },
          ...APPS.map((key) => ({ key, label: APP_LABELS[key] })),
          { key: "databaseServer", label: "PostgreSQL" },
          { key: "users", label: "Used by" },
        ]}
        rows={data.releases.map((release) => {
          const name = release.metadata.name ?? "";
          const users = managementReleaseUsers(name, data);
          return {
            id: name,
            href: hrefOf(name),
            search: [name, ...users].join(" "),
            sort: { name },
            cells: {
              name,
              ...Object.fromEntries(
                APPS.map((app) => [app, release.spec[app]?.version ?? "–"]),
              ),
              databaseServer: release.spec.databaseServer?.version ?? "–",
              users: unread.length
                ? "Unknown"
                : users.length
                  ? users.join(", ")
                  : "Unused",
            },
          };
        })}
        emptyText={
          data.releases.length || unread.length
            ? undefined
            : "No management releases yet."
        }
      />
    </div>
  );
}

export function ManagementDetailLive({
  initial,
  mode,
  actions,
  name,
  tab: initialTab,
  secrets,
}: PageData & {
  actions: ManagementActions;
  name?: string;
  tab?: string | string[];
  secrets: Readonly<Record<string, SecretRefs>>;
}) {
  const data = useManagementSources(initial);
  const [tab, setTab] = useState(tabOf(TABS, initialTab, "settings"));
  const release = data.releases.find((r) => r.metadata.name === name);
  const settings = (
    <ManagementSettings
      data={data}
      name={name}
      mode={mode}
      actions={actions}
      secrets={secrets}
    />
  );
  return (
    <div className="flex flex-col gap-6">
      <h1 className="min-w-0 font-heading text-3xl font-bold tracking-[-0.02em] break-all">
        {name ?? "New management release"}
      </h1>
      <ReadErrors data={data} />
      {!name ? (
        settings
      ) : !release ? (
        <p role="alert">This management release is unavailable.</p>
      ) : (
        <Tabs
          value={tab}
          onValueChange={(value) => {
            const next = tabOf(TABS, value, "settings");
            setTab(next);
            window.history.replaceState(null, "", `?tab=${next}`);
          }}
        >
          <TabsList>
            {TABS.map((item) => (
              <TabsTrigger key={item.value} value={item.value}>
                {item.label}
              </TabsTrigger>
            ))}
          </TabsList>
          <TabsContent value="settings" forceMount hidden={tab !== "settings"}>
            {settings}
          </TabsContent>
          <TabsContent value="environments">
            <DataTable
              label="Environments"
              columns={[
                { key: "name", label: "Environment", sortable: true },
                { key: "state", label: "Management release" },
              ]}
              rows={data.environments.map((environment) => {
                const env = environment.metadata.name ?? "";
                const policy = environment.spec.managementReleases;
                return {
                  id: env,
                  href: `/setup/environments/${encodeURIComponent(env)}`,
                  search: env,
                  sort: { name: env },
                  cells: {
                    name: env,
                    state:
                      policy?.default === name
                        ? "Default"
                        : policy?.allowed?.includes(name)
                          ? "Allowed"
                          : "Not allowed",
                  },
                };
              })}
            />
          </TabsContent>
          <TabsContent value="rollout" forceMount hidden={tab !== "rollout"}>
            <ManagementRollout
              release={release}
              data={data}
              mode={mode}
              actions={actions}
            />
          </TabsContent>
        </Tabs>
      )}
    </div>
  );
}
