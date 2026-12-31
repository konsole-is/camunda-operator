"use client";

import { useState } from "react";
import { ChangeReview } from "@/components/fleet/change-review";
import { DataTable } from "@/components/fleet/data-table";
import { Toast, useWriteToast } from "@/components/fleet/toast";
import { Button } from "@/components/ui/button";
import { unreadKinds } from "@/lib/k8s/unread";
import { equalJSON } from "@/lib/policy";
import type { ApiError, Change, WriteMode } from "@/lib/write/types";
import {
  APP_LABELS,
  APPS,
  type ManagementActions,
  type ManagementData,
  type Release,
} from "./model";
import {
  moveRequest,
  planMove,
  rolloutRows,
  type RolloutRow,
  versionChanges,
} from "./rollout";

type Review = { change: Change; keys: string[]; downgrade: boolean };
type Failed = { keys: string[]; errors: ApiError[] };

export function ManagementRollout({
  release,
  data,
  mode,
  actions,
}: {
  release: Release;
  data: ManagementData;
  mode?: WriteMode;
  actions: ManagementActions;
}) {
  const [selected, setSelected] = useState<string[]>([]);
  const [review, setReview] = useState<Review>();
  const [failed, setFailed] = useState<Failed>();
  const [writing, setWriting] = useState(false);
  const { toast, show, dismiss } = useWriteToast();
  const rows = rolloutRows(release, data);
  const target = release.metadata.name ?? "";
  const unknownClaims = [
    ...unreadKinds(data),
    ...(data.unfresh ?? []),
  ].includes("CamundaManagementClusterClaim");
  const sources = [...new Set(rows.map((r) => r.source ?? "Inline"))].sort();
  const eligible = rows.filter(
    (r) => r.action === "move" && selected.includes(r.key),
  );
  const picks = rows.filter((r) => review?.keys.includes(r.key));
  if (
    review &&
    !writing &&
    !equalJSON(planMove(picks, review.downgrade), review.change)
  )
    setReview(undefined);

  function start(rows: RolloutRow[], downgrade = false) {
    const change = planMove(rows, downgrade);
    if (!change) return;
    setFailed(undefined);
    setReview({ change, keys: rows.map((r) => r.key), downgrade });
  }

  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted">
        Each move updates the claim. Confirm downgrades one plane at a time. A
        move cannot switch Web Modeler to Hub or approve a database migration.
      </p>
      <DataTable
        label="Management rollout"
        columns={[
          { key: "name", label: "Plane", sortable: true },
          { key: "source", label: "Current release", sortable: true },
          ...APPS.map((key) => ({ key, label: APP_LABELS[key] })),
          { key: "action", label: "Action" },
        ]}
        filters={[
          {
            key: "source",
            label: "Current release",
            options: sources.map((value) => ({ value, label: value })),
          },
        ]}
        selection={
          mode
            ? { applicableLabel: "eligible", onChange: setSelected }
            : undefined
        }
        rows={rows.map((row) => {
          const source = row.source ?? "Inline";
          const refusal = row.plane.status?.conditions?.find(
            (c) => c.type === "Ready" && c.reason === "VersionDowngradeRefused",
          );
          return {
            id: row.key,
            href: "/fleet/planes/" + row.key,
            search: row.key,
            sort: { name: row.key, source },
            filters: { source },
            applicable: row.action === "move",
            cells: {
              name: refusal?.message ? (
                <>
                  {row.key}
                  <p className="text-sm">{refusal.message}</p>
                </>
              ) : (
                row.key
              ),
              source,
              ...Object.fromEntries(
                APPS.map((app) => [
                  app,
                  Object.hasOwn(row.target, app)
                    ? `${row.current[app] ?? "unknown"} → ${row.target[app] ?? "missing"}${row.inline.includes(app) ? " (inline)" : ""}`
                    : "–",
                ]),
              ),
              action:
                row.reason ??
                (mode ? (
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={Boolean(review)}
                    onClick={() => start([row], row.action === "downgrade")}
                  >
                    {row.action === "downgrade" ? "Confirm downgrade" : "Move"}
                  </Button>
                ) : (
                  "Read only"
                )),
            },
          };
        })}
      />
      {failed && (
        <section
          role="alert"
          className="rounded-md border border-warn p-4 text-sm"
        >
          {failed.errors.map((e, i) => (
            <p key={i}>
              {e.ref?.name} {e.message}
            </p>
          ))}
          {failed.keys.map((key) => {
            const claim = rows.find((row) => row.key === key)?.claim;
            return (
              <p key={key}>
                {key} ·{" "}
                {!claim || unknownClaims
                  ? "Unknown"
                  : claim.spec.releaseRef === target
                    ? "Moved"
                    : "Remaining"}
              </p>
            );
          })}
          <p>
            Review the latest versions before retrying the remaining claims.
          </p>
        </section>
      )}
      {mode && review ? (
        <ChangeReview
          change={review.change}
          mode={mode}
          diffLabel="Management plane claims"
          effects={picks.map(
            (row) => `${row.key} · ${versionChanges(row).join(", ")}`,
          )}
          caution={
            review.downgrade
              ? "A downgrade can break a database schema. Approval does not restore data or confirm a Hub backup."
              : picks.length > 1 && mode === "direct"
                ? "The API saves claims in order. An error leaves earlier changes in place."
                : undefined
          }
          confirm={
            review.downgrade
              ? { label: "Confirm downgrade", danger: true }
              : { label: "Move claims" }
          }
          savedMessage={`Moved the selected claims to ${target}.`}
          preview={(change) => actions.previewMove(moveRequest(change))}
          apply={async (change) => {
            const result = await actions.applyMove(moveRequest(change));
            if (!result.ok) {
              setFailed({
                keys: mode === "direct" && !review.downgrade ? review.keys : [],
                errors: result.errors,
              });
              setReview(undefined);
            }
            return result;
          }}
          show={show}
          onCancel={() => setReview(undefined)}
          onWritten={() => setReview(undefined)}
          onWriting={setWriting}
        />
      ) : (
        mode &&
        eligible.length > 0 && (
          <Button className="self-start" onClick={() => start(eligible)}>
            Move selected ({eligible.length})
          </Button>
        )
      )}
      {toast && <Toast result={toast} onDismiss={dismiss} />}
    </div>
  );
}
