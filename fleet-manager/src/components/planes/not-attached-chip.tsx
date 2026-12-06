"use client";

import { TriangleAlert } from "lucide-react";
import { ListDisclosure } from "@/components/fleet/list-disclosure";
import { ToneChip } from "@/components/fleet/status-chip";
import type { NotAttached } from "./plane";

/**
 * NotAttachedChip is the warning "<n> not attached" of a plane, as the button
 * of a ListDisclosure whose list shows each cluster with its reason and
 * message. Without clusters it renders nothing.
 */
export function NotAttachedChip({
  clusters,
  defaultOpen = false,
}: {
  clusters: NotAttached[];
  defaultOpen?: boolean;
}) {
  if (clusters.length === 0) return null;
  return (
    <ListDisclosure
      label="Clusters not attached"
      defaultOpen={defaultOpen}
      list={
        <ul className="flex flex-col gap-2 break-words">
          {clusters.map((cluster) => (
            <li
              key={`${cluster.namespace}/${cluster.name}`}
              className="flex flex-col"
            >
              <span className="font-medium text-text">{`${cluster.namespace}/${cluster.name}`}</span>
              {why(cluster) && <span>{why(cluster)}</span>}
            </li>
          ))}
        </ul>
      }
    >
      <ToneChip tone="warn" icon={<TriangleAlert />}>
        {`${clusters.length} not attached`}
      </ToneChip>
    </ListDisclosure>
  );
}

function why({ reason, message }: NotAttached): string | undefined {
  if (reason && message) return `${reason}: ${message}`;
  return reason || message || undefined;
}
