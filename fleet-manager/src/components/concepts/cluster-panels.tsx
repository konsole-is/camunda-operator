import {
  Activity,
  ArrowUpRight,
  Boxes,
  Check,
  Clipboard,
  FileCode2,
  Globe2,
  LayoutList,
  Network,
  Server,
  ShieldCheck,
  Waypoints,
  ChartColumn,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { cn } from "@/lib/utils";
import type { Cluster } from "./fixtures";
import styles from "./dashboard.module.css";
import { configOf, pluginValues, workloads } from "./settings-data";
import type { Process } from "../cluster/topology";

function routesOf(cluster: Cluster) {
  const config = configOf(cluster);
  const host = pluginValues(config)[1];
  const boxes = workloads(config);
  const origin = "https://" + host;
  const route = (
    name: string,
    Icon: typeof Activity,
    process: Process | "optimize",
    path: string,
  ) => {
    const box = boxes.find(
      (w) =>
        w.process === process || w.embedded.some((e) => e.process === process),
    );
    const grpc = path === "";
    const url = grpc
      ? "grpc." + host + ":443"
      : process === "optimize"
        ? config.attachments?.optimize?.externalUrl || origin + path
        : origin + path;
    const service = cluster.name + "-" + (box?.process ?? "optimize-webapp");
    return {
      name,
      Icon,
      url,
      grpc,
      service: service + (grpc ? ":26500" : ":8080" + path),
      served: box?.label ?? "Optimize",
      embedded: !!box && box.process !== process,
    };
  };
  return {
    apps: [
      route("Operate", Activity, "operate", "/operate"),
      route("Tasklist", LayoutList, "tasklist", "/tasklist"),
      route("Admin", ShieldCheck, "admin", "/admin"),
      ...(config.attachments?.optimize
        ? [route("Optimize", ChartColumn, "optimize", "/optimize")]
        : []),
    ],
    apis: [
      route("REST API", FileCode2, "gateway", "/v2"),
      route("gRPC", Waypoints, "gateway", ""),
      ...(boxes.some((box) => box.process === "connectors")
        ? [route("Connectors", Boxes, "connectors", "/inbound")]
        : []),
    ],
  };
}

type Route = ReturnType<typeof routesOf>["apps"][number];

function OpenAddress({ route }: { route: Route }) {
  if (route.grpc || !/^https?:\/\//i.test(route.url)) return null;
  return (
    <a
      aria-label={"Open " + route.name + " in a new tab"}
      title={"Open " + route.name}
      target="_blank"
      rel="noreferrer"
      href={route.url}
      className={cn(styles.icon, "ml-auto shrink-0")}
    >
      <ArrowUpRight size={16} />
    </a>
  );
}
function Address({
  route,
  internal,
  app = false,
}: {
  route: Route;
  internal: boolean;
  app?: boolean;
}) {
  const address = internal ? route.service : route.url;
  const [notice, setNotice] = useState("");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const text = useRef<HTMLSpanElement>(null);
  useEffect(() => () => clearTimeout(timer.current), []);
  async function copy() {
    clearTimeout(timer.current);
    try {
      await navigator.clipboard.writeText(address);
      setNotice("Copied");
    } catch {
      if (text.current) window.getSelection()?.selectAllChildren(text.current);
      setNotice("Selected for manual copy");
    }
    timer.current = setTimeout(() => setNotice(""), 2400);
  }
  const path = address.indexOf("/", address.indexOf("://") + 3);
  return (
    <div className="flex min-w-0 items-center gap-1.5 rounded-lg border border-border bg-bg/45 py-1 pr-1 pl-3">
      <span
        ref={text}
        className="min-w-0 grow font-mono text-xs wrap-anywhere text-text-2"
      >
        {path > 0 ? (
          <>
            {address.slice(0, path)}
            <wbr />
            {address.slice(path)}
          </>
        ) : (
          address
        )}
      </span>
      {!internal && !app && <OpenAddress route={route} />}
      <div className="relative shrink-0">
        <button
          aria-label={"Copy " + route.name + " address"}
          title="Copy address"
          onClick={copy}
          className={styles.icon}
        >
          {notice === "Copied" ? (
            <Check className="text-ok" size={15} />
          ) : (
            <Clipboard size={15} />
          )}
        </button>
        <span
          role="status"
          className={cn(
            "absolute right-0 bottom-full z-10 rounded-md border border-control-edge bg-panel-2 px-2 py-1 text-xs whitespace-nowrap text-text shadow-lg",
            !notice && "sr-only",
          )}
        >
          {notice}
        </span>
      </div>
    </div>
  );
}

function ServedBy({ route }: { route: Route }) {
  return (
    <span className="flex items-center gap-1.5 text-xs text-muted">
      <Server size={13} />
      {route.embedded ? "Embedded in " : "Served by "}
      {route.served}
    </span>
  );
}
export function EndpointsPanel({ cluster }: { cluster: Cluster }) {
  const [internal, setInternal] = useState(false);
  const { apps, apis } = routesOf(cluster);
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <h2>Endpoints</h2>
          <span className="text-[13px] text-muted">
            Namespace{" "}
            <code className="text-xs text-text-2">{cluster.namespace}</code>
          </span>
        </div>
        <div
          role="group"
          aria-label="Address type"
          className="flex rounded-lg border border-border bg-panel p-1"
        >
          {[
            { label: "Public URLs", Icon: Globe2 },
            { label: "Cluster services", Icon: Network },
          ].map(({ label, Icon }, i) => (
            <button
              key={label}
              aria-pressed={internal === (i === 1)}
              onClick={() => setInternal(i === 1)}
              className="flex min-h-8 items-center gap-2 rounded-md px-2.5 text-[13px] font-medium text-muted hover:text-text aria-pressed:bg-panel-2 aria-pressed:text-text"
            >
              <Icon size={14} />
              {label}
            </button>
          ))}
        </div>
      </div>
      <section
        aria-label="Applications"
        className={cn(
          "grid gap-4",
          apps.length === 3
            ? "@min-[900px]/content:grid-cols-3"
            : "@min-[680px]/content:grid-cols-2 @min-[1340px]/content:grid-cols-4",
        )}
      >
        {apps.map((route, i) => (
          <div
            key={route.name}
            className={cn(styles.panel, "flex flex-col gap-5 p-4")}
          >
            <div className="flex items-center gap-3">
              <span
                className={cn(
                  "grid size-10 shrink-0 place-items-center rounded-lg bg-current/10",
                  [
                    "text-info",
                    "text-[var(--violet)]",
                    "text-ok",
                    "text-accent",
                  ][i],
                )}
              >
                <route.Icon size={20} />
              </span>
              <div>
                <h3 className="mb-1 font-heading font-semibold">
                  {route.name}
                </h3>
                <ServedBy route={route} />
              </div>
              {!internal && <OpenAddress route={route} />}
            </div>
            <Address
              app
              key={String(internal)}
              route={route}
              internal={internal}
            />
          </div>
        ))}
      </section>
      <section className={styles.panel}>
        <h2 className="border-b border-divider px-5 py-4">
          APIs and integrations
        </h2>
        <div className="divide-y divide-divider">
          {apis.map((route) => (
            <div
              key={route.name}
              className="grid items-center gap-4 px-5 py-4 @min-[730px]/content:grid-cols-[minmax(245px,1fr)_2fr]"
            >
              <div className="flex items-center gap-3">
                <span className="grid size-9 place-items-center rounded-lg bg-panel-2 text-muted">
                  <route.Icon size={17} />
                </span>
                <div>
                  <h3 className="mb-1 font-medium">{route.name}</h3>
                  <ServedBy route={route} />
                </div>
                <span className="ml-auto rounded-md bg-panel-2 px-2 py-1 text-xs font-medium text-text-2">
                  {route.grpc ? "gRPC" : internal ? "HTTP" : "HTTPS"}
                </span>
              </div>
              <Address
                key={String(internal)}
                route={route}
                internal={internal}
              />
            </div>
          ))}
        </div>
      </section>
    </>
  );
}
