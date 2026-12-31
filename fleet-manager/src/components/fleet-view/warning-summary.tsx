"use client";

import { CircleAlert, TriangleAlert } from "lucide-react";
import type { ReactNode } from "react";
import { SetupLink } from "@/components/auth/setup-link";
import { age } from "@/components/fleet/age";
import { ListDisclosure } from "@/components/fleet/list-disclosure";
import { ToneChip } from "@/components/fleet/status-chip";
import type { Unavailable } from "@/lib/observe/types";
import type { PodWarnings, Warning } from "@/lib/warnings";

const SETTINGS = "/setup/settings";
const LINK = "text-info underline underline-offset-2";

/**
 * WarningSummary shows the most severe warning of a row: the first Error,
 * else the first Warning, with a count of the others when there are more.
 * The label is the button of a ListDisclosure, whose list shows every
 * warning, Error first, with its detail and the age of since. name is the
 * name of the row. Without warnings it shows "-".
 */
export function WarningSummary({
  warnings,
  name,
  now,
}: {
  warnings: Warning[];
  name: string;
  now: string;
}): ReactNode {
  if (warnings.length === 0) return <span className="text-muted">-</span>;
  const ordered = [
    ...warnings.filter((w) => w.severity === "Error"),
    ...warnings.filter((w) => w.severity !== "Error"),
  ];
  const [first] = ordered;
  return (
    <ListDisclosure
      label={`Warnings of ${name}`}
      more={ordered.length - 1}
      list={
        <ul className="flex flex-col gap-2.5">
          {ordered.map((warning, i) => (
            <li
              key={`${warning.kind}-${i}`}
              className="flex flex-col items-start gap-1"
            >
              <WarningChip warning={warning} />
              <span className="self-stretch break-words">
                {warning.since
                  ? `${sentence(warning.detail)}, ${age(warning.since, now)} ago.`
                  : `${sentence(warning.detail)}.`}
              </span>
            </li>
          ))}
        </ul>
      }
    >
      <span className="sr-only">
        {ordered.length === 1
          ? "1 warning:"
          : `${ordered.length} warnings, most severe:`}
      </span>{" "}
      <WarningChip warning={first} />
    </ListDisclosure>
  );
}

// WarningChip is the chip of one warning. A screen reader hears the severity
// before the label.
function WarningChip({ warning }: { warning: Warning }) {
  const error = warning.severity === "Error";
  return (
    <ToneChip
      tone={error ? "bad" : "warn"}
      icon={error ? <CircleAlert /> : <TriangleAlert />}
    >
      <span className="sr-only">{warning.severity}:</span> {warning.label}
    </ToneChip>
  );
}

// A detail can be a condition message that ends with its own period.
function sentence(detail: string): string {
  return detail.endsWith(".") ? detail.slice(0, -1) : detail;
}

/**
 * MissingSources says once which source of the pod and metric warnings is
 * missing, and which warnings do not show because of it. It shows nothing
 * before the first answer and while no source is missing.
 */
export function MissingSources({
  pods,
}: {
  pods: PodWarnings | Unavailable | undefined;
}): ReactNode {
  if (pods === undefined) return null;
  if (pods === "unavailable") {
    return (
      <p className="text-sm text-muted">
        The warnings of the pods do not show, because the fleet manager could
        not read them.
      </p>
    );
  }
  if (pods.missing.length === 0) return null;
  return (
    <div className="flex flex-col gap-1 text-sm text-muted">
      {pods.missing.includes("metrics-server") && (
        <p>
          metrics-server is not found, so the near memory and CPU limit warnings
          do not show.{" "}
          <SetupLink href={SETTINGS} className={LINK}>
            Open Settings
          </SetupLink>
        </p>
      )}
      {pods.missing.includes("prometheus") && (
        <p>
          Prometheus is not set or does not answer, so the backpressure warning
          does not show.{" "}
          <SetupLink href={SETTINGS} className={LINK}>
            Set the Prometheus URL in Settings
          </SetupLink>
        </p>
      )}
    </div>
  );
}
