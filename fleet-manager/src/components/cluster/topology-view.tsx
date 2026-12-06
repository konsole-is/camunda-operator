import type { ReactNode } from "react";
import { type ConditionLike } from "@/components/fleet/status";
import { StatusDot } from "@/components/fleet/status-dot";
import { StatusLabel } from "@/components/fleet/status-label";
import { StatusRows } from "@/components/fleet/status-rows";
import { Badge } from "@/components/ui/badge";
import type { Process, TopologyBox } from "./topology";

/**
 * TopologyView draws the boxes of a cluster with their embedded processes
 * and the name and state of each pod. actions is the content of the
 * cluster.topology.actions slot. conditions gives the condition of each
 * process. A box with one shows its dot.
 */
export function TopologyView({
  boxes,
  actions,
  conditions,
}: {
  boxes: TopologyBox[];
  actions?: ReactNode;
  conditions?: Partial<Record<Process, ConditionLike>>;
}) {
  return (
    <section
      aria-label="Topology"
      className="flex flex-col gap-3 rounded-lg border border-border bg-panel p-4"
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="font-heading text-base font-semibold">Topology</h2>
        {actions}
      </div>
      <TopologyBoxes boxes={boxes} conditions={conditions} />
    </section>
  );
}

/**
 * TopologyBoxes is the list of boxes of TopologyView, named label. A box
 * with a mark shows it as a badge. With pods false, a box shows neither its
 * pods nor No pods.
 */
export function TopologyBoxes({
  boxes,
  conditions,
  marks,
  pods = true,
  label,
}: {
  boxes: TopologyBox[];
  conditions?: Partial<Record<Process, ConditionLike>>;
  marks?: Partial<Record<Process, "new" | "removed">>;
  pods?: boolean;
  label?: string;
}) {
  return (
    <ul
      aria-label={label}
      className="grid grid-cols-1 gap-3 sm:grid-cols-[repeat(auto-fill,minmax(14rem,1fr))]"
    >
      {boxes.map((box) => {
        const mark = marks?.[box.process];
        return (
          <li
            key={box.process}
            className={`flex flex-col gap-3 rounded-md border p-3 ${
              mark === "removed"
                ? "border-dashed border-faint"
                : "border-border bg-panel-2"
            }`}
          >
            <div className="flex flex-wrap items-baseline justify-between gap-2">
              <span className="flex items-center gap-2 font-medium text-text">
                {conditions?.[box.process] && (
                  <StatusDot
                    label={box.label}
                    condition={conditions[box.process]}
                  />
                )}
                {box.label}
                {mark === "new" && <Badge>New</Badge>}
                {mark === "removed" && <Badge variant="outline">Removed</Badge>}
              </span>
              <span className="text-xs text-muted">{box.workload}</span>
            </div>
            {box.embedded.length > 0 && (
              <ul className="flex flex-wrap gap-1.5">
                {box.embedded.map((e) => (
                  <li
                    key={e.process}
                    className="rounded border border-dashed border-faint px-2 py-0.5 text-xs text-text-2"
                  >
                    Embedded: {e.label}
                  </li>
                ))}
              </ul>
            )}
            {pods &&
              (box.pods.length > 0 ? (
                <StatusRows
                  dense
                  label={`Pods of ${box.label}`}
                  rows={box.pods.map((pod) => ({
                    key: pod.name,
                    name: (
                      // The space keeps the name and the state apart in the
                      // text of the row.
                      <span className="block text-xs text-text-2">
                        {pod.name}{" "}
                      </span>
                    ),
                    status: (
                      <StatusLabel tone={pod.tone} colored className="text-xs">
                        {pod.state}
                      </StatusLabel>
                    ),
                  }))}
                />
              ) : (
                <p className="text-xs text-muted">No pods</p>
              ))}
          </li>
        );
      })}
    </ul>
  );
}
