import { Info } from "lucide-react";
import type { EnvironmentImpact, ReferenceWarning } from "./impact";

/** impactLines returns the text of impact, with the count line first. */
export function impactLines(impact: EnvironmentImpact): string[] {
  return [
    countLine(impact),
    ...(impact.unassigned
      ? [
          `This is the first environment. The claims in ${impact.unassigned.join(", ")} have no environment label, so they take no change until their namespaces join an environment (NoEnvironment). Their clusters keep running.`,
        ]
      : []),
    ...impact.warnings.map(warningLine),
  ];
}

/** ImpactLine shows impactLines as a note above the change bar. */
export function ImpactLine({ impact }: { impact: EnvironmentImpact }) {
  const [count, ...warnings] = impactLines(impact);
  return (
    <div
      role="note"
      aria-label="Impact"
      className="flex gap-3 rounded-md border border-info/40 bg-info/10 p-3 text-sm text-text"
    >
      <Info aria-hidden className="mt-0.5 size-4 shrink-0 text-info" />
      <div className="flex flex-col gap-1.5">
        <p>{count}</p>
        {warnings.length > 0 && (
          <ul className="flex list-disc flex-col gap-1 pl-5 text-text-2">
            {warnings.map((line, i) => (
              <li key={i}>{line}</li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}

function countLine({
  clusters,
  planes,
  unread,
  warnings,
}: EnvironmentImpact): string {
  const first = unread
    ? `The fleet manager has no current list of ${unread.join(", ")}, so the claims that this change touches can be more than this note names.`
    : warnings.some((w) => w.kind === "CamundaManagementRelease")
      ? "Plane claims that omit a management release follow the live default."
      : "Changes apply to new claims only.";
  const parts = [
    ...(clusters > 0 ? [plural(clusters, "cluster", "clusters")] : []),
    ...(planes > 0
      ? [plural(planes, "management plane", "management planes")]
      : []),
  ];
  if (parts.length === 0) return first;
  const one = clusters + planes === 1;
  return `${first} ${parts.join(" and ")} ${one ? "keeps the policy it" : "keep the policy they"} recorded at creation.`;
}

/** warningLine returns the text of one warning, as impactLines writes it. */
export function warningLine(warning: ReferenceWarning): string {
  const claim = `${warning.claim.name} in ${warning.claim.namespace}`;
  if ("removed" in warning) {
    const [what, field] = REMOVED_WORDS[warning.kind];
    const running =
      warning.claim.kind === "CamundaClusterClaim"
        ? "The cluster keeps running."
        : "The management plane keeps running.";
    return `${claim} uses ${what} ${warning.name}, which this change no longer allows. ${running} A later change of its ${field} must pick an allowed one.`;
  }
  if ("cleared" in warning) {
    const what =
      warning.kind === "CamundaRelease"
        ? "release"
        : warning.kind === "CamundaManagementRelease"
          ? "management release"
          : "platform config";
    const removed = `${claim} names no ${what}, and this change removes the default ${what}.`;
    return warning.claim.kind === "CamundaClusterClaim"
      ? `${removed} The cluster keeps running, but the claim is not ready and its cluster takes no further change.`
      : `${removed} Its management plane keeps running, but the claim reports MissingInput and takes no further change.`;
  }
  if (warning.kind === "CamundaManagementRelease")
    return `${claim} names no management release and follows ${warning.name}. Check the app versions and PostgreSQL major before saving.`;
  if (warning.kind === "CamundaRelease" && warning.refused)
    return `${claim} names no release, and its cluster refuses the move to ${warning.name} (${warning.refused}). The cluster keeps running and takes no further change.`;
  return warning.kind === "CamundaRelease"
    ? `${claim} names no release and moves to ${warning.name}. Its brokers restart one at a time.`
    : `${claim} names no platform config and moves to ${warning.name}.`;
}

const REMOVED_WORDS = {
  CamundaRelease: ["release", "release"],
  CamundaManagementRelease: ["management release", "management release"],
  CamundaClusterPreset: ["cluster preset", "preset"],
  SearchServerClass: ["search server class", "class"],
  DatabaseServerClass: ["database server class", "class"],
} as const;

function plural(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`;
}
