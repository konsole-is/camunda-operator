import Link from "next/link";
import { type ReactNode, useId } from "react";
import { ToneChip } from "@/components/fleet/status-chip";
import { StatusRows } from "@/components/fleet/status-rows";
import type { Environment } from "@/generated/crds/environment";
import {
  type ReleaseEnvironmentState,
  releaseEnvironments,
} from "./environments";

const TONE: Record<ReleaseEnvironmentState, "ok" | "muted"> = {
  Default: "ok",
  Allowed: "ok",
  "Not allowed": "muted",
};

/**
 * ReleaseEnvironments is the card that shows, for each environment, whether
 * it has release as its default, allows it, or does not allow it. Each
 * environment links to its page.
 */
export function ReleaseEnvironments({
  release,
  environments,
}: {
  release: string;
  environments: readonly Environment[];
}): ReactNode {
  const id = useId();
  const rows = releaseEnvironments(release, environments);
  return (
    <section
      aria-labelledby={id}
      className="flex flex-col gap-3 rounded-md border border-border bg-panel p-5"
    >
      <h2 id={id} className="font-heading text-base font-semibold">
        Environments
      </h2>
      {rows.length === 0 ? (
        <p className="text-sm text-muted">
          No environment exists yet.{" "}
          <Link
            href="/setup/environments"
            className="relative text-info underline-offset-2 hit-area hover:underline"
          >
            Go to the Environments page
          </Link>
        </p>
      ) : (
        <StatusRows
          label="Environments of the release"
          rows={rows.map((row) => ({
            key: row.name,
            name: (
              <Link
                href={`/setup/environments/${encodeURIComponent(row.name)}`}
                className="relative text-sm font-medium text-text hit-area hover:text-info"
              >
                {row.label}
              </Link>
            ),
            status: <ToneChip tone={TONE[row.state]}>{row.state}</ToneChip>,
          }))}
        />
      )}
    </section>
  );
}
