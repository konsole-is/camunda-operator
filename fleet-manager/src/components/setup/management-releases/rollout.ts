import { unreadKinds } from "@/lib/k8s/unread";
import { CLAIM_LABEL, ENVIRONMENT_LABEL } from "@/lib/labels";
import {
  byCodeUnit,
  managementReleaseAllowed,
  parseVersion,
  versionBelow,
} from "@/lib/policy";
import { currentCondition } from "@/lib/planes/conditions";
import { checkDatabaseMove } from "@/lib/planes/storage";
import { controlsPlane, versionWarnings } from "@/lib/planes/versions";
import { precheckOf } from "@/lib/session/precheck";
import { refKey } from "@/lib/write/refs";
import type { Change, KubeObject, RefKey } from "@/lib/write/types";
import {
  APP_LABELS,
  APPS,
  type App,
  type Claim,
  type ManagementData,
  type Plane,
  type Release,
} from "./model";

type Versions = Partial<Record<App, string>>;
type Projection = {
  current: Versions;
  target: Versions;
  inline: App[];
  lowered: App[];
  incompatible: string[];
};

export type RolloutRow = Projection & {
  key: string;
  release: Release;
  plane: Plane;
  claim?: Claim;
  source?: string;
  reason?: string;
  action?: "move" | "downgrade";
};

/** Only enabled apps use a release version. A version on the plane always wins. */
export function projectVersions(
  plane: Plane,
  spec: Release["spec"],
): Projection {
  const current: Versions = {
    ...plane.status?.versions,
    ...plane.status?.downgrade?.observed,
  };
  const target: Versions = {};
  const inline: App[] = [];
  const lowered: App[] = [];
  const incompatible: string[] = [];
  for (const app of APPS) {
    const block =
      app === "keycloak"
        ? plane.spec.identityProvider.keycloak
        : plane.spec[app];
    if (!block) continue;
    if (block.version) inline.push(app);
    const version = block.version || spec[app]?.version;
    target[app] = version;
    const want = parseVersion(version);
    const have = parseVersion(current[app]);
    const label = APP_LABELS[app];
    if (!want) {
      incompatible.push(`${label} needs a version.`);
      continue;
    }
    if (have && versionBelow(want, have)) lowered.push(app);
    if (app === "keycloak") {
      if (want[0] !== 26) incompatible.push("Keycloak must use version 26.x.");
    } else if (want[0] !== 8 || (want[1] !== 9 && want[1] !== 10)) {
      incompatible.push(
        `${label} ${version} is outside the supported minors 8.9 and 8.10.`,
      );
    } else if (
      app === "hub" &&
      (want[1] !== 10 || parseVersion(target.identity)?.[1] !== 10)
    ) {
      incompatible.push("Hub needs Hub and Identity 8.10.");
    } else if (
      (app === "console" || app === "webModeler") &&
      (want[1] !== 9 || parseVersion(target.identity)?.[1] !== 9)
    ) {
      incompatible.push(
        `${label} needs ${label} and Identity 8.9. Change the layout on the claim first.`,
      );
    }
  }
  return { current, target, inline, lowered, incompatible };
}

export function versionChanges(projection: Projection): string[] {
  const changes = APPS.filter((app) =>
    Object.hasOwn(projection.target, app),
  ).map(
    (app) =>
      `${APP_LABELS[app]} ${projection.current[app] ?? "unknown"} → ${projection.target[app] ?? "missing"}${projection.inline.includes(app) ? " (inline)" : ""}`,
  );
  return changes.concat(
    versionWarnings(projection.target, {
      keycloak: Boolean(projection.target.keycloak),
    }),
  );
}

function block(row: RolloutRow, data: ManagementData): string | undefined {
  const {
    plane,
    claim,
    source,
    release,
    inline,
    target,
    current,
    incompatible,
  } = row;
  const name = release.metadata.name;
  if (!plane.metadata.labels?.[CLAIM_LABEL]) return "Managed outside a claim.";
  if (!claim) return "The plane claim is missing.";
  if (!controlsPlane(claim, plane))
    return "The claim does not control this plane.";
  if (
    !name ||
    !source ||
    !release.metadata.resourceVersion ||
    !plane.metadata.uid ||
    !plane.metadata.resourceVersion ||
    !claim.metadata.resourceVersion
  )
    return "The release or a resource version is missing.";
  if (
    !data.releases.some(
      (r) => r.metadata.name === source && !r.metadata.deletionTimestamp,
    )
  )
    return "The source management release is missing.";
  if (
    claim.metadata.deletionTimestamp ||
    plane.metadata.deletionTimestamp ||
    release.metadata.deletionTimestamp
  )
    return "Deletion is in progress.";
  const ns = data.namespaces.find(
    (n) => n.metadata?.name === claim.metadata.namespace,
  );
  const host = ns?.metadata?.labels?.[ENVIRONMENT_LABEL];
  const env = data.environments.find((e) => e.metadata.name === host);
  if (!env) return "The claim namespace has no known environment.";
  if (name !== source && !managementReleaseAllowed(name, env))
    return `Environment ${host} does not allow this management release.`;
  if (claim.spec.suspend || plane.spec.suspend)
    return "The plane is suspended.";
  if (
    (claim.spec.releaseRef || env.spec.managementReleases?.default) !== source
  )
    return "The claim already requests a different management release.";
  const ready = currentCondition(plane);
  const refused = ready?.reason === "VersionDowngradeRefused";
  const claimReady = currentCondition(claim);
  const database = checkDatabaseMove(claim, source, release, data);
  const requestsReady =
    currentCondition(claim, "RequestsReady")?.status === "True";
  const cluster = currentCondition(claim, "ManagementClusterReady");
  const recovering =
    database.recoveryReason &&
    claimReady?.status === "False" &&
    claimReady.reason === database.recoveryReason &&
    requestsReady &&
    cluster?.status === "True";
  const confirming =
    refused &&
    requestsReady &&
    !precheckOf(claim) &&
    claimReady?.status === "False" &&
    cluster?.reason === claimReady.reason;
  if (claimReady?.status !== "True" && !recovering && !confirming)
    return "Wait for the operator to accept the claim.";
  const management = claim.spec.management;
  if (
    APPS.some((app) =>
      app === "keycloak"
        ? Boolean(management.identityProvider.keycloak) !==
          Boolean(plane.spec.identityProvider.keycloak)
        : Boolean(management[app]) !== Boolean(plane.spec[app]),
    )
  )
    return "Wait for the plane layout to match the claim.";
  const approval = claim.spec.allowVersionDowngrade;
  if (
    approval &&
    approval.planeUID === plane.metadata.uid &&
    approval.sequence === (plane.status?.downgrade?.sequence ?? 0) + 1 &&
    APPS.every((app) => approval.versions[app] === target[app])
  )
    return "A downgrade confirmation for this target is pending.";
  if (inline.length) return "The plane has inline version overrides.";
  const migration = plane.status?.hub?.migration;
  const conditions = plane.status?.conditions ?? [];
  if (
    (migration && migration !== "Completed") ||
    conditions.some(
      (c) => c.type === "HubReady" && c.reason === "AwaitingBackup",
    )
  )
    return "Wait for the Hub migration and its backup.";
  if (plane.status?.downgrade?.target) return "A downgrade is in progress.";
  if (
    parseVersion(target.identity)?.[1] === 9 &&
    (parseVersion(current.identity)?.[1] === 10 ||
      (refused && !parseVersion(plane.status?.downgrade?.observed?.identity)))
  )
    return "A return to 8.9 requires manual recovery.";
  if (incompatible.length) return incompatible.join(" ");
  if (
    APPS.some(
      (app) => Object.hasOwn(target, app) && !parseVersion(current[app]),
    )
  )
    return "Wait for the plane to report all applied versions.";
  if (database.block) return database.block;
  if (!ready || (ready.status !== "True" && !refused))
    return "Wait for the plane to become ready.";
  if (source === name && (!refused || !row.lowered.length))
    return "Already on this release.";
}

/** A refused downgrade can refer to an app ahead of status.versions after a partial rollout. */
export function rolloutRows(
  release: Release,
  data: ManagementData,
): RolloutRow[] {
  const unread = [...new Set([...unreadKinds(data), ...(data.unfresh ?? [])])];
  return data.planes
    .map((plane) => {
      const { namespace, name, labels } = plane.metadata;
      const claim = data.claims.find(
        (c) =>
          c.metadata.namespace === namespace &&
          c.metadata.name === labels?.[CLAIM_LABEL],
      );
      const row: RolloutRow = {
        key: `${namespace}/${name}`,
        plane,
        claim,
        release,
        source: plane.spec.releaseRef,
        ...projectVersions(plane, release.spec),
      };
      row.reason = unread.length
        ? `Wait for current data from ${unread.join(", ")}.`
        : block(row, data);
      if (!row.reason) row.action = row.lowered.length ? "downgrade" : "move";
      return row;
    })
    .sort((a, b) => byCodeUnit(a.key, b.key));
}

/** A confirmation covers exactly one plane. An in-place confirmation keeps the inherited default. */
export function planMove(
  rows: RolloutRow[],
  confirm: boolean,
): Change | undefined {
  const release = rows[0]?.release;
  if (
    !release ||
    !rows.length ||
    (confirm && rows.length !== 1) ||
    new Set(rows.map((r) => r.key)).size !== rows.length
  )
    return;
  const name = release.metadata.name!;
  const preconditions: Record<RefKey, string> = {
    [`CamundaManagementRelease//${name}`]: release.metadata.resourceVersion!,
  };
  const apply: KubeObject[] = [];
  for (const row of rows) {
    const { claim, plane } = row;
    if (
      !claim ||
      row.action !== (confirm ? "downgrade" : "move") ||
      row.release.metadata.name !== name
    )
      return;
    const spec = { ...claim.spec };
    if (row.source !== name) spec.releaseRef = name;
    if (confirm)
      spec.allowVersionDowngrade = {
        planeUID: plane.metadata.uid!,
        sequence: (plane.status?.downgrade?.sequence ?? 0) + 1,
        versions: { ...row.target, identity: row.target.identity! },
      };
    const metadata = { ...claim.metadata, name: claim.metadata.name! };
    preconditions[refKey({ kind: claim.kind, ...metadata })] =
      claim.metadata.resourceVersion!;
    preconditions[
      refKey({
        kind: plane.kind,
        namespace: plane.metadata.namespace,
        name: plane.metadata.name!,
      })
    ] = plane.metadata.resourceVersion!;
    apply.push({
      apiVersion: claim.apiVersion,
      kind: claim.kind,
      metadata,
      spec,
    });
  }
  return {
    intent: `Move ${rows.length} management plane claim${rows.length === 1 ? "" : "s"} to ${name}`,
    apply,
    preconditions,
  };
}

/** moveRequest sends the selection and exact confirmations. The server rebuilds the claims. */
export function moveRequest(change: Change): Change {
  return {
    ...change,
    apply: change.apply.map(({ apiVersion, kind, metadata, spec }) => {
      const { releaseRef, allowVersionDowngrade } = spec as Claim["spec"];
      return {
        apiVersion,
        kind,
        metadata: { name: metadata.name, namespace: metadata.namespace },
        spec: {
          ...(releaseRef !== undefined && { releaseRef }),
          ...(allowVersionDowngrade && { allowVersionDowngrade }),
        },
      };
    }),
  };
}
