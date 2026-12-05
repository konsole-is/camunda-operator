"use client";

import { type ReactNode, useState } from "react";
import { NotRead, OldCopy } from "@/components/fleet/not-read";
import { useClock } from "@/components/fleet/use-clock";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { type ReadError, unreadKinds } from "@/lib/k8s/unread";
import { AboutTab } from "./about-tab";
import { contractOf } from "./contract";
import { ContractTab } from "./contract-tab";
import {
  type RegistrationDetailData,
  useRegistrationDetail,
} from "./detail-sources";
import { GrantsTab } from "./grants-tab";
import { HealthTab } from "./health-tab";
import { parameterRows } from "./parameters";
import { ParametersTab } from "./parameters-tab";
import {
  REGISTRATION_TABS,
  type RegistrationTab,
  registrationTabOf,
} from "./registration-tabs";
import { usedByRows } from "./used-by";
import { UsedByTab } from "./used-by-tab";

/**
 * RegistrationDetail is the page of the registration data.name, opened on
 * tab. A tab change sets the tab query parameter without a navigation.
 * errors holds the error of each failed watch, stale the kind of each list
 * whose watch is not fresh (freshKey), and outdated each kind of
 * outdatedKinds. Once a read of PluginRegistration has no registration of
 * the name, the page says that it no longer exists. Before that, while the
 * kind is not read, it shows the registration of its list, else
 * data.registration. With neither, it says that the registration is not
 * known. While PluginRegistration is in outdated, it says that the
 * registration it shows can be old. now is the time that the ages count to.
 */
export function RegistrationDetail({
  data,
  errors,
  stale,
  outdated = [],
  tab: initialTab,
  now,
}: {
  data: RegistrationDetailData;
  errors: ReadError[];
  stale: readonly string[];
  outdated?: readonly string[];
  tab: RegistrationTab;
  now: string;
}): ReactNode {
  const [tab, setTab] = useState(initialTab);
  const selectTab = (value: string) => {
    const next = registrationTabOf(value);
    setTab(next);
    window.history.replaceState(null, "", `?tab=${next}`);
  };
  const unread = unreadKinds({ errors, stale });
  const { sources } = data;
  const registrationUnread = unread.includes("PluginRegistration");
  const live = sources.registrations.find((r) => r.metadata.name === data.name);
  const [gone, setGone] = useState(false);
  if (!registrationUnread && gone !== !live) setGone(!live);
  const registration =
    live ?? (registrationUnread && !gone ? data.registration : undefined);
  const notKnown = !registration && registrationUnread && !gone;
  const copyOld = outdated.includes("PluginRegistration");
  const old = copyOld && (
    <div className="mb-4">
      <OldCopy noun="registration" />
    </div>
  );
  return (
    <div className="flex flex-col gap-6">
      <header className="flex min-w-0 flex-col gap-1">
        <h1 className="font-heading text-3xl font-bold tracking-[-0.02em] break-words">
          {registration?.spec.label ?? data.name}
        </h1>
        <p className="font-mono text-sm break-all text-muted">{data.name}</p>
      </header>
      {errors.map((e) => (
        <p key={e.kind} role="alert" className="text-sm text-bad">
          Could not read {e.kind}: {e.message}
        </p>
      ))}
      {unread.length > 0 && !notKnown && (
        <p className="text-sm text-muted">
          {`Not read: ${unread.join(", ")}. What needs them shows as not known${copyOld && registration ? ", and the registration as the page last read it" : ""}.`}
        </p>
      )}
      {!registration ? (
        notKnown ? (
          <NotRead kinds={["PluginRegistration"]} />
        ) : (
          <p className="text-sm">
            {`This registration no longer exists.${registrationUnread ? " It was gone when the page last read it." : ""}`}
          </p>
        )
      ) : (
        <Tabs value={tab} onValueChange={selectTab}>
          <TabsList className="h-auto max-w-full flex-wrap">
            {REGISTRATION_TABS.map((t) => (
              <TabsTrigger key={t.value} value={t.value}>
                {t.label}
              </TabsTrigger>
            ))}
          </TabsList>
          <TabsContent value="about">
            {old}
            <AboutTab
              registration={registration}
              registrations={sources.registrations}
              unread={unread}
            />
          </TabsContent>
          <TabsContent value="contract">
            {old}
            <ContractTab
              contract={contractOf(registration, sources.sections, unread)}
            />
          </TabsContent>
          <TabsContent value="parameters">
            {old}
            <ParametersTab
              rows={parameterRows(registration, sources.environments, unread)}
              unread={unread}
            />
          </TabsContent>
          <TabsContent value="grants">
            {old}
            <GrantsTab
              registration={registration}
              grants={data.grants}
              unread={unread}
              now={now}
            />
          </TabsContent>
          <TabsContent value="health">
            <HealthTab
              registration={registration}
              events={data.events}
              unread={unread}
              now={now}
            />
          </TabsContent>
          <TabsContent value="used-by">
            <UsedByTab
              rows={usedByRows(
                data.name,
                { ...sources, errors, stale },
                data.grants,
              )}
              unread={unread}
            />
          </TabsContent>
        </Tabs>
      )}
    </div>
  );
}

/**
 * RegistrationDetailLive is RegistrationDetail on the live sources,
 * starting from initial. now is the time of the render on the server.
 */
export function RegistrationDetailLive({
  initial,
  tab,
  now,
}: {
  initial: RegistrationDetailData;
  tab: RegistrationTab;
  now: string;
}): ReactNode {
  const { errors, stale, outdated, ...data } = useRegistrationDetail(initial);
  const clock = useClock(now, true);
  return (
    <RegistrationDetail
      data={data}
      errors={errors}
      stale={stale}
      outdated={outdated}
      tab={tab}
      now={clock}
    />
  );
}
