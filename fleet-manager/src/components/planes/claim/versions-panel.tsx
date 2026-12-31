"use client";

import { SetupLink } from "@/components/auth/setup-link";
import { errorsAt } from "@/components/cluster/settings-editor";
import { hrefOf } from "@/components/setup/management-releases/model";
import type { Step } from "@/lib/fields";
import { runningOfClaim } from "@/lib/planes/components";
import { controlsPlane } from "@/lib/planes/versions";
import { claimAfter } from "@/lib/session";
import { ReleasePicker } from "../release-picker";
import { FieldErrors } from "./fields";
import { usePlaneClaimEdit } from "./plane-claim-edit";

const RELEASE: Step[] = [{ field: "spec" }, { field: "releaseRef" }];

export function VersionsPanel() {
  const { edit, environment, releases, plane } = usePlaneClaimEdit();
  const session = edit?.session;
  if (!edit || !session) return null;
  const after = claimAfter(session);
  const policy = environment?.spec.managementReleases;
  const name = after.spec?.releaseRef || policy?.default;
  const current =
    plane && controlsPlane(session.claim, plane)
      ? plane.spec.releaseRef
      : undefined;
  const allowed = policy?.allowed ?? [];
  const choices =
    current && !allowed.includes(current) ? [...allowed, current] : allowed;
  return (
    <div className="flex min-w-0 flex-col gap-4">
      <ReleasePicker
        value={name}
        allowed={choices}
        releases={releases}
        running={runningOfClaim(after.spec?.management)}
        onChange={(value) => edit.set(RELEASE, value)}
      />
      {!after.spec?.releaseRef && name && (
        <p className="text-sm text-muted">
          This claim follows the hosting environment’s default.{" "}
          {choices.includes(name) && (
            <button
              type="button"
              className="min-h-6 text-text underline"
              onClick={() => edit.set(RELEASE, name)}
            >
              Keep {name} if the default changes
            </button>
          )}
        </p>
      )}
      <FieldErrors errors={errorsAt(edit.errors, RELEASE)} />
      {name && (
        <SetupLink
          className="inline-flex min-h-6 w-fit items-center text-sm break-all underline"
          href={hrefOf(name) + "?tab=rollout"}
        >
          Review rollout and downgrade options for {name}
        </SetupLink>
      )}
    </div>
  );
}
