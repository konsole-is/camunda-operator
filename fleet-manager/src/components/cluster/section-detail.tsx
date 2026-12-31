import type { ReactNode } from "react";
import type { ConditionRow } from "@/components/fleet/conditions-table";
import { NotRead } from "@/components/fleet/not-read";
import type { SectionComponent } from "@/lib/claims/sections";
import type { Resource } from "@/lib/k8s/kinds";
import { parseSelector } from "@/lib/k8s/selector";
import { labelSelectorString } from "@/lib/labels";
import { conditionsOf } from "@/lib/policy";
import { ComponentDetail } from "./component-detail";

/**
 * SectionComponentDetail shows a claim selection's request, conditions,
 * pods, metrics, controller logs and events. Without a request it explains
 * why they are absent. With storageCluster the Metrics tab can still show
 * the capacity of the live cluster. requestsError means the read of
 * PluginRequests failed. requestsStale means their list is out of date.
 * With either, the detail shows the state and the conditions of the
 * request as not known, and says why in place of children. A request
 * whose pod selector has an operator that is not valid shows no pods, and
 * says so. Conditions of the wrong type show as an error, not as
 * conditions. The Overview ends with children, and the Settings tab holds
 * settings. It needs a QueryClientProvider above it.
 */
export function SectionComponentDetail({
  component,
  storageCluster,
  registrations,
  namespace,
  requestsError,
  requestsStale = false,
  settings,
  now,
  children,
}: {
  component: SectionComponent;
  storageCluster?: string;
  registrations: readonly Resource<"PluginRegistration">[];
  namespace: string;
  requestsError?: string;
  requestsStale?: boolean;
  settings?: ReactNode;
  now: string;
  children?: ReactNode;
}) {
  const registration = component.selection.registration;
  const subtitle =
    registrations.find((r) => r.metadata?.name === registration)?.spec.label ??
    registration;
  const request = component.request;
  const storageMetrics = storageCluster
    ? { cluster: storageCluster, component: "storage" as const }
    : undefined;
  const ready = component.condition as ConditionRow | undefined;
  const unread = requestsError !== undefined || requestsStale;
  const why =
    requestsError !== undefined ? (
      <p className="text-sm text-warn">
        Could not read PluginRequest: {requestsError}
      </p>
    ) : (
      <NotRead kinds={["PluginRequest"]} />
    );

  if (!request) {
    return (
      <ComponentDetail
        title={component.label}
        subtitle={subtitle}
        namespace={namespace}
        metrics={storageMetrics}
        eventRefs={[]}
        conditions={[]}
        ready={ready}
        {...(unread && { unread: "PluginRequest" })}
        settings={settings}
        now={now}
      >
        {unread ? (
          why
        ) : (
          <>
            <p className="text-sm text-muted">
              The claim controller has not made the request of this section yet.
            </p>
            {children}
          </>
        )}
      </ComponentDetail>
    );
  }

  const name = request.metadata?.name ?? "";
  const pods = podSelectorOf(request, storageMetrics !== undefined);
  const read = conditionsOf(request.status?.conditions);
  return (
    <ComponentDetail
      title={component.label}
      subtitle={subtitle}
      namespace={namespace}
      podSelector={pods.selector}
      metrics={
        pods.error && storageMetrics ? storageMetrics : { request: name }
      }
      controllerLogs={{
        registration: request.spec.registration,
        request: { namespace, name },
      }}
      eventRefs={[
        {
          kind: "PluginRequest",
          name,
          namespace,
          uid: request.metadata?.uid,
        },
      ]}
      conditions={"conditions" in read ? read.conditions : []}
      ready={ready}
      {...(unread && { unread: "PluginRequest" })}
      settings={settings}
      now={now}
    >
      {"error" in read && <p className="text-sm text-bad">{read.error}</p>}
      {pods.error !== undefined && (
        <p className="text-sm text-warn">
          The pod selector of the request is not valid: {pods.error}.
        </p>
      )}
      {unread ? why : children}
    </ComponentDetail>
  );
}

// A plugin can write a selector such as "app in ()" that formats as text
// but fails when the metrics server parses it.
function podSelectorOf(
  request: Resource<"PluginRequest">,
  checkStorageSelector: boolean,
): {
  selector?: string;
  error?: string;
} {
  try {
    const selector = labelSelectorString(request.status?.podSelector);
    if (checkStorageSelector) parseSelector(selector);
    return { selector };
  } catch (error) {
    return { error: error instanceof Error ? error.message : String(error) };
  }
}
