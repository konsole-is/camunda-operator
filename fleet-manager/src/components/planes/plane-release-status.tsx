import { SetupLink } from "@/components/auth/setup-link";
import { hrefOf } from "@/components/setup/management-releases/model";
import type { Resource } from "@/lib/k8s/kinds";
import { currentCondition } from "@/lib/planes/conditions";
import { runningOfClaim } from "@/lib/planes/components";
import {
  runningFields,
  selectedRelease,
  VERSION_LABEL,
} from "@/lib/planes/versions";

type Plane = Resource<"CamundaManagementCluster">;
type Claim = Resource<"CamundaManagementClusterClaim">;

function readiness(plane: Plane, pending: boolean) {
  const ready = plane.status?.conditions?.find((c) => c.type === "Ready");
  const generation = plane.metadata.generation;
  if (
    generation !== undefined &&
    (generation !== plane.status?.observedGeneration ||
      (ready?.observedGeneration !== undefined &&
        generation !== ready.observedGeneration))
  )
    return plane.spec.suspend ? "Suspension pending" : "Rollout pending";
  if (!ready || ready.status === "Unknown") return "Waiting for readiness";
  if (ready.status === "True") {
    if (plane.spec.suspend)
      return currentCondition(plane)?.reason === "Suspended"
        ? "Suspended"
        : "Suspension pending";
    return pending ? "Rollout pending" : "Ready";
  }
  if (ready.reason === "Suspending") return "Suspending";
  if (
    [
      "Progressing",
      "Updating",
      "RollingOut",
      "Migrating",
      "Creating",
      "Scaling",
    ].includes(ready.reason)
  )
    return "Rollout in progress";
  return `Unhealthy (${ready.reason})`;
}

export function PlaneReleaseStatus({
  plane,
  claim,
  releases,
  defaultName,
  unread,
  planeUnread,
}: {
  plane?: Plane;
  claim?: Claim;
  releases: readonly Resource<"CamundaManagementRelease">[];
  defaultName?: string;
  unread: boolean;
  planeUnread: boolean;
}) {
  const requested = claim && (claim.spec.releaseRef || defaultName);
  const name = plane ? plane.spec.releaseRef : requested;
  const release = unread ? undefined : selectedRelease(name, releases);
  const running = plane
    ? {
        keycloak: !!plane.spec.identityProvider?.keycloak,
        console: !!plane.spec.console,
        webModeler: !!plane.spec.webModeler,
        hub: !!plane.spec.hub,
      }
    : runningOfClaim(claim?.spec.management);
  const rows = runningFields(running).map((app) => {
    const block =
      app === "keycloak"
        ? plane?.spec.identityProvider?.keycloak
        : plane?.spec[app];
    return {
      app,
      version: release?.spec[app]?.version,
      override: block?.version,
      applied: plane?.status?.versions?.[app],
    };
  });
  const pending = rows.some(
    ({ version, override, applied }) =>
      (override || version) && (override || version) !== applied,
  );
  const conditions = plane?.status?.conditions ?? [];
  const hub =
    plane &&
    !planeUnread &&
    plane.spec.hub &&
    plane.status?.hub?.migration === "Quiesced"
      ? currentCondition(plane, "HubReady")
      : undefined;
  const backup = hub?.status === "False" && hub.reason === "AwaitingBackup";
  const address = plane?.status?.hub?.migrationDatabaseAddress;
  const refused = conditions.some(
    (c) => c.type === "Ready" && c.reason === "VersionDowngradeRefused",
  );
  return (
    <section
      aria-label="Management release"
      className="flex flex-col gap-3 rounded-lg border border-border p-4 text-sm"
    >
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="font-heading text-base font-semibold">
          Management release
        </h2>
        {plane && <span>{readiness(plane, pending)}</span>}
      </div>
      {name ? (
        unread ? (
          <p>Waiting for current data on management release {name}.</p>
        ) : release ? (
          <SetupLink
            className="inline-flex min-h-6 w-fit items-center break-all underline"
            href={hrefOf(name)}
          >
            {name}
          </SetupLink>
        ) : (
          <p>Management release {name} does not exist.</p>
        )
      ) : (
        <p>
          {plane
            ? "This plane uses inline versions."
            : "No management release selected."}
        </p>
      )}
      {requested && requested !== name && (
        <p>
          The claim requests {requested}. The plane still uses{" "}
          {name || "inline versions"}.
        </p>
      )}
      {backup && (
        <p className="rounded-md border border-warn/40 bg-warn/10 p-3">
          {hub.message || (
            <>
              Back up the Web Modeler database{address ? " at " + address : ""}.
              After the backup succeeds, set{" "}
              <code className="break-all">
                camunda.io/hub-migration-backup-taken=true
              </code>{" "}
              on the CamundaManagementCluster to start the Hub migration.
            </>
          )}
        </p>
      )}
      {refused && name && claim && (
        <SetupLink
          className="inline-flex min-h-6 w-fit items-center break-all underline"
          href={hrefOf(name) + "?tab=rollout"}
        >
          Review the refused downgrade on the rollout page
        </SetupLink>
      )}
      <div className="overflow-x-auto">
        <table className="w-full text-left">
          <thead className="text-text-2">
            <tr>
              {[
                "Application",
                "Release version",
                "Inline override",
                "Last applied",
              ].map((label) => (
                <th
                  key={label}
                  scope="col"
                  className="whitespace-nowrap py-2 pr-4 font-medium"
                >
                  {label}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map(({ app, version, override, applied }) => {
              return (
                <tr key={app} className="border-t border-border">
                  <th
                    scope="row"
                    className="whitespace-nowrap py-2 pr-4 font-medium"
                  >
                    {VERSION_LABEL[app]}
                  </th>
                  <td className="pr-4">
                    {version ?? (release ? "Missing" : "—")}
                  </td>
                  <td className="pr-4">{override || "—"}</td>
                  <td>{applied || "Pending"}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </section>
  );
}
