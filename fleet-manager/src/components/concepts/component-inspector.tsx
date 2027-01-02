import { CircleAlert, ArrowLeft, Pencil } from "lucide-react";
import { useState } from "react";
import { cn } from "@/lib/utils";
import { Facts, Readiness, Usage } from "./dashboard-parts";
import styles from "./dashboard.module.css";
import type { Cluster } from "./fixtures";
import { podCount, ready, type Part, type Pod } from "./topology-data";

import {
  configOf,
  requests,
  components,
  labels,
  type Configure,
} from "./settings-data";
type Selection = {
  edit: Configure;
  claim: () => void;
  part: Part;
  pod?: Pod;
  app?: string;
  cluster: Cluster;
  close: () => void;
};

const tabs = ["Overview", "Metrics", "Logs", "Events", "Settings"] as const;

export function ComponentInspector({
  part,
  pod,
  app,
  cluster,
  close,
  edit,
  claim,
}: Selection) {
  const config = configOf(cluster);
  const resource = part.component && requests(config, part.component);
  const partitions = config.cluster?.zeebe?.partitions ?? 3;
  const shown = Math.min(partitions, 12);
  const leaders = part.pods.filter((p) => p.ready);
  const [tab, setTab] = useState<(typeof tabs)[number]>("Overview");
  const [current, select] = useState(
    pod ?? part.pods.find((p) => !p.ready || p.memory >= 75) ?? part.pods[0],
  );
  const name = app ?? part.name;
  const target = components.find((p) => labels[p] === name);
  return (
    <>
      <button
        className="flex min-h-7 w-fit items-center gap-1.5 text-[13px] text-muted hover:text-text"
        onClick={close}
      >
        <ArrowLeft size={15} />
        Back to overview
      </button>
      <section className={cn(styles.panel, "@container/inspect")}>
        <div className="flex items-start gap-3 border-b border-divider p-5">
          <span
            className={cn(
              "grid size-10 place-items-center rounded-lg bg-current/10",
              part.color,
            )}
          >
            <part.icon size={20} />
          </span>
          <div className="grow">
            <div className="mb-1 flex flex-wrap items-center gap-3">
              <h2>{name}</h2>
              <Readiness ready={ready(part)} />
            </div>
            <p className="text-[13px] text-muted">
              {cluster.name} · {app ? "Embedded in " + part.name : part.kind}
            </p>
          </div>
          {part.facts && (
            <button className={styles.control} onClick={claim}>
              Edit claim
            </button>
          )}
        </div>
        {part.facts && (
          <div className="max-w-2xl p-5">
            <Facts facts={part.facts} />
          </div>
        )}
        {current && (
          <>
            <div
              role="group"
              aria-label="Component details"
              className="flex flex-wrap gap-x-4 border-b border-divider px-5"
            >
              {tabs.map((t) => (
                <button
                  key={t}
                  aria-pressed={tab === t}
                  className="min-h-12 border-b-2 border-transparent text-[13px] font-medium text-muted hover:text-text aria-pressed:border-accent aria-pressed:text-text"
                  onClick={() => setTab(t)}
                >
                  {t}
                </button>
              ))}
            </div>
            <div
              className={cn(
                "grid items-start gap-5 p-5",
                tab !== "Settings" &&
                  "@min-[710px]/inspect:grid-cols-[minmax(290px,1fr)_minmax(0,1.65fr)]",
              )}
            >
              {tab !== "Settings" && (
                <section>
                  <div className="mb-3 flex items-center justify-between">
                    <h2>{app ? part.name + " pods" : "Pods"}</h2>
                    <span className="text-[13px] text-muted">
                      {podCount(part)} ready
                    </span>
                  </div>
                  <div className="space-y-1">
                    {part.pods.map((p) => (
                      <button
                        key={p.name}
                        aria-pressed={p === current}
                        className="flex w-full flex-wrap items-center justify-between gap-2 rounded-lg border border-transparent px-3 py-2 hover:bg-panel-2 aria-pressed:border-control-edge aria-pressed:bg-panel-2"
                        onClick={() => select(p)}
                      >
                        <span className="font-mono text-xs wrap-anywhere">
                          {p.name}
                        </span>
                        <Readiness ready={p.ready} />
                      </button>
                    ))}
                  </div>
                </section>
              )}
              <div className="max-w-3xl space-y-5">
                {tab === "Overview" && (
                  <>
                    {(!current.ready || current.memory >= 75) && (
                      <p
                        className={cn(
                          "flex items-center gap-2 rounded-lg bg-current/5 p-3 text-[13px]",
                          current.ready ? "text-warn" : "text-bad",
                        )}
                      >
                        <CircleAlert size={16} />{" "}
                        {current.ready
                          ? "High memory usage"
                          : "Readiness probe failed · 12 min ago"}
                      </p>
                    )}
                    <div className={cn(styles.panel, "p-4")}>
                      <Facts
                        facts={[
                          ["Node", current.node],
                          ["Restarts", current.restarts],
                          ["CPU used", current.cpu + "% of limit"],
                          ["Memory used", current.memory + "% of limit"],
                        ]}
                      />
                    </div>
                    {part.name === "Brokers" && (
                      <section>
                        <h2 className="mb-3">Partition leaders</h2>
                        <Facts
                          facts={Array.from({ length: shown }, (_, n) => [
                            "Partition " + (n + 1),
                            leaders[n % leaders.length]?.name ?? "Unavailable",
                          ])}
                        />
                        {partitions > shown && (
                          <p className="mt-3 text-xs text-muted">
                            Showing {shown} of {partitions} partitions
                          </p>
                        )}
                      </section>
                    )}
                    {!!part.apps?.length && (
                      <Facts
                        facts={
                          app === "Gateway"
                            ? [
                                [
                                  "gRPC",
                                  "grpc." + cluster.name + ".example.com:443",
                                ],
                              ]
                            : app
                              ? [
                                  [
                                    "Endpoint",
                                    "https://" +
                                      cluster.name +
                                      ".example.com/" +
                                      app.toLowerCase(),
                                  ],
                                ]
                              : [["Embedded apps", part.apps.join(", ")]]
                        }
                      />
                    )}
                  </>
                )}
                {tab === "Metrics" && (
                  <Usage cpu={current.cpu} memory={current.memory} />
                )}
                {tab === "Logs" && (
                  <pre className="rounded-lg border border-divider bg-bg p-4 font-mono text-xs leading-6 whitespace-pre-wrap text-text-2">
                    {current.ready
                      ? "11:59:00  INFO   Health check passed\n12:00:00  INFO   Health check passed"
                      : "11:47:00  INFO   Health check passed\n11:48:00  WARN   Health check timed out\n11:48:10  WARN   Readiness probe failed"}
                  </pre>
                )}
                {tab === "Events" && (
                  <Facts
                    facts={
                      current.ready
                        ? [
                            ["09:21 UTC", "Container started"],
                            ["09:22 UTC", "Pod ready"],
                          ]
                        : [
                            ["11:48 UTC", "Readiness probe failed"],
                            ["11:51 UTC", "Container restarted"],
                            ["11:59 UTC", "Readiness probe failed"],
                          ]
                    }
                  />
                )}
                {tab === "Settings" && (
                  <>
                    <Facts
                      facts={[
                        ["Namespace", cluster.namespace],
                        ["Camunda", cluster.version],
                        ["Workload", part.kind],
                        ["Replicas", part.pods.length],
                        ...(part.apps?.length
                          ? [
                              ["Embedded apps", part.apps.join(", ")] as [
                                string,
                                string,
                              ],
                            ]
                          : []),
                      ]}
                    />
                    {resource && (
                      <Facts
                        facts={[
                          ["CPU request per pod", resource.cpu],
                          ["Memory request per pod", resource.memory],
                        ]}
                      />
                    )}
                    {target && (
                      <button
                        className={styles.control}
                        onClick={() => edit(target)}
                      >
                        <Pencil size={14} />
                        Edit settings
                      </button>
                    )}
                  </>
                )}
              </div>
            </div>
          </>
        )}
      </section>
    </>
  );
}
