import {
  ArrowUpRight,
  Box,
  ChevronLeft,
  ChevronRight,
  CloudCog,
  KeyRound,
  LayoutDashboard,
  Network,
  Radio,
  ShieldCheck,
  Workflow,
  type LucideIcon,
} from "lucide-react";
import { useState } from "react";
import { planeCards } from "../planes/plane-cards";
import { COMPONENT_LABEL, PLANE_COMPONENTS } from "@/lib/labels";
import type { Resource } from "@/lib/k8s/kinds";
import { cn } from "@/lib/utils";
import {
  Badge,
  EnvironmentName,
  Readiness,
  ClusterReadiness,
  summaryGrid,
} from "./dashboard-parts";
import { isReady, type Cluster, type OpenCluster } from "./fixtures";
import styles from "./dashboard.module.css";

const icons: Record<string, LucideIcon> = {
  keycloak: KeyRound,
  identity: ShieldCheck,
  console: LayoutDashboard,
  webModelerRestapi: Workflow,
  webModelerWebsockets: Radio,
};
const components = [
  "keycloak",
  "identity",
  "console",
  "webModelerRestapi",
  "webModelerWebsockets",
] as const;
function planeOf(production: boolean) {
  const name = production ? "plane-production" : "plane-nonproduction";
  const issue = production
    ? undefined
    : "One of two Console pods failed its readiness check.";
  function condition(type: string, failed = false) {
    return {
      type,
      status: failed ? "False" : "True",
      reason: failed ? "Down" : "Healthy",
      message: failed ? issue : undefined,
      age: failed ? "8 min" : "3 days",
    };
  }
  const conditions = [
    condition("Ready", !!issue),
    condition("ConsoleReady", !!issue),
    ...[
      "KeycloakReady",
      "IdentityReady",
      "WebModelerReady",
      "ManagementAuthReady",
      "ServiceAccountsReady",
      "MirroredSecretsReady",
    ].map((type) => condition(type)),
  ];
  const claim = [
    condition("Ready", !!issue),
    condition("RequestsReady"),
    condition("ManagementClusterReady", !!issue),
  ];
  const pods = components.flatMap((id) =>
    Array.from({ length: production || id === "console" ? 2 : 1 }, (_, i) => {
      const component = PLANE_COMPONENTS[id];
      const ready = !(issue && id === "console" && i === 1);
      return {
        name: name + "-" + component + "-" + i,
        component,
        ready,
        restarts: ready ? 0 : 3,
      };
    }),
  );
  const cards = planeCards({
    plane: {
      metadata: { name, namespace: "platform" },
      spec: {
        identityProvider: { keycloak: {} },
        identity: {},
        console: {},
        webModeler: {},
      },
      status: { conditions },
    } as unknown as Resource<"CamundaManagementCluster">,
    pods: pods.map((p) => ({
      metadata: { name: p.name, labels: { [COMPONENT_LABEL]: p.component } },
      status: {
        phase: "Running",
        conditions: [{ type: "Ready", status: p.ready ? "True" : "False" }],
        containerStatuses: [
          { name: "app", ready: p.ready, restartCount: p.restarts },
        ],
      },
    })) as unknown as Resource<"Pod">[],
  }).map((card) => ({
    ...card,
    Icon: icons[card.id],
    healthy: card.condition?.status === "True",
    instances: pods.filter((p) => card.pods.includes(p.name)),
  }));
  return {
    name,
    production,
    issue,
    cards,
    claim,
    conditions,
    version: production ? "8.9.23" : "8.9.24",
    summary:
      cards.filter((c) => c.healthy).length + " / " + cards.length + " healthy",
  };
}
export const planes = [planeOf(true), planeOf(false)];
export type Plane = (typeof planes)[number];
export type OpenPlane = (plane: Plane, component?: string) => void;
type PlaneProps = { fleet: Cluster[]; open: OpenCluster };
function served(plane: Plane, fleet: Cluster[]) {
  return fleet.filter(
    (c) => (c.environment === "Production") === plane.production,
  );
}

function PlaneName({ plane }: { plane: Plane }) {
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
      <Readiness ready={!plane.issue} />
      <span className="text-[13px] text-muted">
        platform · Camunda {plane.version}
      </span>
    </div>
  );
}

export function Planes({
  items = planes,
  fleet,
  open,
  inspect,
}: PlaneProps & { inspect: OpenPlane; items?: Plane[] }) {
  return (
    <>
      <h1>Management planes</h1>
      <div className="grid items-start gap-5 @min-[790px]/content:grid-cols-2">
        {items.map((plane) => (
          <section className={styles.panel} key={plane.name}>
            <button
              className="group flex w-full flex-wrap items-center gap-3 rounded-t-xl p-5 text-left hover:bg-panel-2/50"
              onClick={() => inspect(plane)}
            >
              <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-info/10 text-info">
                <Network size={20} />
              </span>
              <div className="space-y-2">
                <h2 className="group-hover:text-accent">{plane.name}</h2>
                <PlaneName plane={plane} />
              </div>
              <ArrowUpRight
                className="ml-auto text-muted group-hover:text-accent"
                size={17}
              />
            </button>
            <div className="flex flex-wrap items-center justify-between gap-2 border-y border-divider bg-panel-2/40 px-5 py-2 text-xs font-medium text-muted">
              <span>Components</span>
              <span>{plane.summary}</span>
            </div>
            <div className="px-5 py-2">
              {plane.cards.map(({ id, Icon, label, healthy, numbers }) => (
                <button
                  key={id}
                  onClick={() => inspect(plane, id)}
                  className="flex min-h-11 w-full items-center gap-2.5 text-left text-[13px] hover:text-accent"
                >
                  <Icon className="shrink-0 text-muted" size={15} />
                  <span>{label}</span>
                  <span
                    className={cn(
                      "ml-auto inline-flex shrink-0 items-center gap-2",
                      healthy ? "text-ok" : "text-bad",
                    )}
                  >
                    <span className="size-1.5 rounded-full bg-current" />
                    {numbers[0].value}{" "}
                    <span className="sr-only">
                      {healthy ? "healthy" : "not ready"}
                    </span>
                  </span>
                </button>
              ))}
            </div>
            <div className="flex flex-wrap items-center gap-2 border-t border-divider px-5 py-4">
              {served(plane, fleet).map((c) => (
                <button
                  key={c.name}
                  className="inline-flex min-h-8 items-center gap-1.5 rounded-md bg-panel-2 px-2.5 text-xs text-text-2 hover:text-accent"
                  onClick={() => open(c)}
                >
                  <Box size={13} />
                  {c.name}
                </button>
              ))}
            </div>
            <div className="px-5 pb-5">
              <button
                className={cn(styles.control, "w-full")}
                onClick={() => inspect(plane)}
                aria-label={"View " + plane.name}
              >
                View plane
                <ChevronRight size={14} />
              </button>
            </div>
          </section>
        ))}
      </div>
    </>
  );
}

function Conditions({ plane }: { plane: Plane }) {
  const [claim, showClaim] = useState(false);
  const rows = claim ? plane.claim : plane.conditions;
  return (
    <section className={styles.panel}>
      <div className="flex flex-wrap items-center justify-between gap-3 px-5 py-4">
        <h2>Conditions</h2>
        <div role="group" aria-label="Condition source" className="flex gap-1">
          {["Plane", "Claim"].map((item, i) => (
            <button
              key={item}
              aria-pressed={claim === (i === 1)}
              onClick={() => showClaim(i === 1)}
              className="min-h-8 rounded-md px-3 text-[13px] text-muted hover:text-text aria-pressed:bg-panel-2 aria-pressed:text-text"
            >
              {item}
            </button>
          ))}
        </div>
      </div>
      <div className="hidden grid-cols-[1.4fr_0.6fr_1.7fr_100px] gap-3 border-t border-divider bg-panel-2/40 px-5 py-2 text-xs font-medium text-muted @min-[740px]/content:grid">
        <span>Condition</span>
        <span>Status</span>
        <span>Reason</span>
        <span className="text-right">Last change</span>
      </div>
      {rows.map((row) => (
        <div
          key={row.type}
          className="grid grid-cols-[1fr_auto] items-center gap-2 border-t border-divider px-5 py-3 text-[13px] @min-[740px]/content:grid-cols-[1.4fr_0.6fr_1.7fr_100px] @min-[740px]/content:gap-3"
        >
          <span className="font-medium wrap-anywhere">{row.type}</span>
          <Badge ok={row.status === "True"}>{row.status}</Badge>
          <span className="text-muted">{row.message ?? row.reason}</span>
          <span className="text-right text-xs text-muted">{row.age} ago</span>
        </div>
      ))}
    </section>
  );
}

const pageSize = 4;
function ServedClusters({
  clusters,
  open,
}: {
  clusters: Cluster[];
  open: OpenCluster;
}) {
  const [page, setPage] = useState(0);
  const start = page * pageSize;
  const rows = clusters.slice(start, start + pageSize);
  const ready = clusters.filter(isReady).length;
  const paged = clusters.length > pageSize;
  return (
    <section className={cn(styles.panel, "flex flex-col")}>
      <div className="flex items-center justify-between gap-2 px-5 py-4">
        <h2>Served clusters</h2>
        <span role="status" className="text-[13px] text-muted">
          {paged && `${start + 1}–${start + rows.length} of `}
          {clusters.length}
        </span>
      </div>
      {rows.map((c) => (
        <button
          key={c.name}
          className="flex min-h-[65px] w-full grow items-center gap-3 border-t border-divider px-5 py-3 text-left hover:bg-panel-2/50"
          onClick={() => open(c)}
        >
          <Box size={16} className="text-muted" />
          <span className="grow">
            <span className="block font-medium">{c.name}</span>
            <span className="text-xs text-muted">{c.namespace}</span>
          </span>
          <ClusterReadiness cluster={c} />
          <ChevronRight size={14} className="text-muted" />
        </button>
      ))}
      <div className="flex min-h-[65px] items-center gap-3 border-t border-divider px-5 py-3 text-[13px]">
        <span className="whitespace-nowrap text-text-2">
          {ready} of {clusters.length} ready
        </span>
        <span aria-hidden className="flex h-1.5 grow gap-1">
          {clusters.map((c) => (
            <span
              key={c.name}
              className={cn(
                "flex-1 rounded-full",
                isReady(c) ? "bg-ok/75" : "bg-bad",
              )}
            />
          ))}
        </span>
        {paged && (
          <div className="flex gap-1">
            <button
              className={styles.icon}
              disabled={!page}
              aria-label="Previous clusters"
              onClick={() => setPage(page - 1)}
            >
              <ChevronLeft size={16} />
            </button>
            <button
              className={styles.icon}
              disabled={start + rows.length === clusters.length}
              aria-label="Next clusters"
              onClick={() => setPage(page + 1)}
            >
              <ChevronRight size={16} />
            </button>
          </div>
        )}
      </div>
    </section>
  );
}

export function PlanePage({
  plane,
  open,
  fleet,
  component,
  colors,
}: PlaneProps & {
  plane: Plane;
  component?: string;
  colors?: ReadonlyMap<string, string>;
}) {
  const clusters = served(plane, fleet);
  return (
    <>
      <div className="space-y-2">
        <div className="flex flex-wrap items-center gap-3">
          <h1 className="wrap-anywhere">{plane.name}</h1>
          <Readiness ready={!plane.issue} />
        </div>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-[13px] text-muted">
          {[...new Set(clusters.map((c) => c.environment))].map((name) => (
            <EnvironmentName
              key={name}
              name={name}
              color={colors?.get(name.toLowerCase())}
            />
          ))}
          <span>platform</span>
          <span>Camunda {plane.version}</span>
        </div>
      </div>
      <div className={summaryGrid}>
        <section className={styles.panel}>
          <div className="flex flex-wrap items-center justify-between gap-2 px-5 py-4">
            <h2>Component health</h2>
            <span className="text-[13px] text-muted">{plane.summary}</span>
          </div>
          {plane.cards.map(
            ({ id, Icon, label, condition, instances, healthy, numbers }) => (
              <details
                key={id}
                className="border-t border-divider"
                open={component ? component === id : !healthy}
              >
                <summary className="flex min-h-16 items-center gap-3 px-5 py-3 hover:bg-panel-2/50">
                  <span
                    className={cn(
                      "grid size-8 shrink-0 place-items-center rounded-lg bg-current/10",
                      healthy ? "text-info" : "text-bad",
                    )}
                  >
                    <Icon size={16} />
                  </span>
                  <div className="min-w-0 grow">
                    <h3 className="text-sm font-medium">{label}</h3>
                    <span className="text-xs text-muted">
                      {numbers[0].value} pods ready
                    </span>
                  </div>
                  <Readiness ready={healthy} />
                  <ChevronRight size={14} className="shrink-0 text-muted" />
                </summary>
                <div className="space-y-3 border-t border-divider bg-bg/50 px-5 py-4">
                  <div className="flex flex-wrap items-center gap-2 text-xs">
                    <code className="text-text-2">{condition?.type}</code>
                    <span className={healthy ? "text-ok" : "text-bad"}>
                      {condition?.reason}
                    </span>
                  </div>
                  {!healthy && (
                    <p className="text-[13px] text-text-2">{plane.issue}</p>
                  )}
                  {instances.map((pod) => (
                    <div
                      key={pod.name}
                      className="flex flex-wrap items-center gap-2 text-xs"
                    >
                      <CloudCog
                        size={14}
                        className={pod.ready ? "text-ok" : "text-bad"}
                      />
                      <code className="wrap-anywhere">{pod.name}</code>
                      <span className="ml-auto text-muted">
                        {pod.ready ? "Ready" : "Not ready"} · {pod.restarts}{" "}
                        restarts
                      </span>
                    </div>
                  ))}
                </div>
              </details>
            ),
          )}
        </section>
        <ServedClusters clusters={clusters} open={open} />
      </div>
      <Conditions plane={plane} />
    </>
  );
}
