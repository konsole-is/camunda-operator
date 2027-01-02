import { useState } from "react";
import { ChevronRight, LockKeyhole } from "lucide-react";
import { claimAfter } from "@/lib/session";
import { ClusterWaiting } from "../cluster/cluster-waiting";
import { TypedConfirm } from "../fleet/typed-confirm";
import { ClaimYaml } from "./claim-preview";
import { Facts } from "./dashboard-parts";
import { clusters } from "./fixtures";
import {
  changesOf,
  configOf,
  scheduleError,
  sessionFor,
  standardSchedule,
  stepsOf,
  writeClaim,
} from "./settings-data";
import {
  actions,
  Check,
  columns,
  Discard,
  Field,
  fields,
  Heading,
  Notice,
  Panel,
  story,
} from "./operations-parts";
import styles from "./dashboard.module.css";

export function Schedule({
  conflict,
  postgres,
  schedule,
  onSave,
  onBack,
}: {
  conflict: boolean;
  postgres: boolean;
  schedule: typeof standardSchedule;
  onSave: (next: typeof standardSchedule, git: boolean) => void;
  onBack: () => void;
}) {
  const [cron, setCron] = useState(schedule.schedule);
  const [count, setCount] = useState(
    conflict ? "10" : String(schedule.retained.completed),
  );
  const [review, setReview] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const [stale, setStale] = useState(conflict);
  const [git, setGit] = useState(false);
  const [sent, setSent] = useState(false);
  const cluster = clusters[0];
  const current = configOf(cluster);
  const saved = stale ? standardSchedule : schedule;
  const base = {
    ...current,
    plugins: current.plugins?.map((plugin) =>
      postgres && plugin.section === "secondary-storage"
        ? { ...plugin, registration: "existing-database" }
        : plugin,
    ),
    attachments: {
      backupSchedule: saved,
    },
  };
  const session = writeClaim(
    writeClaim(
      sessionFor({ ...cluster, config: base }),
      stepsOf("spec.attachments.backupSchedule.schedule"),
      cron,
    ),
    stepsOf("spec.attachments.backupSchedule.retained.completed"),
    Number(count),
  );
  const draft = claimAfter(session).spec;
  const changes = changesOf(session, draft);
  const error =
    scheduleError(cron) ||
    (!/^\d+$/.test(count) || Number(count) < 1 || Number(count) > 2147483647
      ? "Enter a whole number from 1 to 2147483647."
      : undefined);
  if (leaving)
    return <Discard cancel={() => setLeaving(false)} confirm={onBack} />;
  if (sent)
    return (
      <>
        <Heading back="Back to backups" onBack={onBack}>
          orders
        </Heading>
        <p role="status">
          {git
            ? "Pushed to Git. Waiting for GitOps to apply the schedule."
            : "Claim saved in the preview. Waiting for the schedule to update."}
        </p>
      </>
    );
  return (
    <>
      <Heading
        key={String(stale)}
        tools={
          <span className="text-muted">team-orders · Production · 8.9.23</span>
        }
        back={review ? "Back to editing" : "Back to backups"}
        onBack={
          review
            ? () => setReview(false)
            : changes.length || error
              ? () => setLeaving(true)
              : onBack
        }
      >
        {review ? "Review changes" : "orders"}
      </Heading>
      {stale && (
        <Notice error>
          The claim changed while you were editing. Another writer changed the
          count from 7 to 9. Your draft is still here.
        </Notice>
      )}
      {review ? (
        <Panel title="Backup schedule · Changed">
          <Facts
            facts={[
              ["Schedule (UTC)", saved.schedule + " → " + cron],
              ["Completed backups", saved.retained.completed + " → " + count],
              ["Restart", "None"],
            ]}
          />
          <p className="text-muted">
            The schedule removes older backups above the new limit.
          </p>
        </Panel>
      ) : (
        <Panel
          title="Backup schedule"
          tools={<span className="text-muted">Claim / Attachments</span>}
        >
          <div className={fields}>
            <Field
              label="Schedule (cron, UTC)"
              value={cron}
              onChange={setCron}
            />
            <Field
              label="Completed backups to keep"
              type="number"
              value={count}
              onChange={setCount}
            />
          </div>
          <div className={actions}>
            <button
              className={styles.control}
              onClick={() => {
                setCron(saved.schedule);
                setCount(String(saved.retained.completed));
              }}
            >
              Reset to saved
            </button>
            {stale && (
              <button
                className={styles.control}
                onClick={() => setStale(false)}
              >
                Compare draft with latest claim
              </button>
            )}
          </div>
          <Check checked={git} onChange={setGit}>
            Review as a Git change
          </Check>
          {error && <Notice error>{error}</Notice>}
        </Panel>
      )}
      <div className="sticky bottom-2 z-10 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-panel p-4 shadow-md">
        <span>
          {changes.length} unsaved {changes.length === 1 ? "change" : "changes"}
        </span>
        <button
          className={styles.primary}
          disabled={!!error || !changes.length || (review && stale)}
          onClick={() => {
            if (!review) return setReview(true);
            onSave(
              {
                schedule: cron,
                retained: { ...saved.retained, completed: Number(count) },
              },
              git,
            );
            setSent(true);
          }}
        >
          {review ? (git ? "Push to Git" : "Save") : "Review changes"}
        </button>
      </div>
      {!error && (
        <ClaimYaml
          cluster={cluster}
          current={base}
          draft={draft}
          changes={changes}
        />
      )}
    </>
  );
}

export function Delete({
  plane,
  blocked,
}: {
  plane: boolean;
  blocked: boolean;
}) {
  const name = plane ? "plane-production" : "orders";
  const resource = plane ? "management plane" : "cluster";
  const [stopped, setStopped] = useState(false);
  const [remove, setRemove] = useState(false);
  const [git, setGit] = useState(false);
  const [sent, setSent] = useState(false);
  const cancel = (
    <a
      target="_top"
      className={styles.control}
      href={story(plane ? "operations--plane" : "dashboard--healthy")}
    >
      {sent ? "Back to overview" : "Cancel"}
    </a>
  );
  const policy = remove ? "Deleted" : "Kept";
  const title = "Delete " + name;
  if (blocked)
    return (
      <>
        <Heading tools={cancel}>{title}</Heading>
        <p className="text-muted">team-orders / orders · Production</p>
        <Notice error>
          Cannot read the claim. Ask an administrator for access to check which
          resources the cluster keeps before you delete it.
        </Notice>
      </>
    );
  if (sent)
    return (
      <>
        <Heading key={stopped ? "stopped" : "deleting"} tools={cancel}>
          {title}
        </Heading>
        <Panel title="Deletion progress">
          {stopped ? (
            <p role="status">
              Stopped before deleting the claim. The policy commit stays in Git.
            </p>
          ) : (
            <>
              <p role="status">
                {git
                  ? remove
                    ? "Waiting for GitOps to apply the deletion policy. The claim file still exists."
                    : "Pushed the delete to Git. Waiting for GitOps to prune the claim."
                  : "Deleting the claim in this preview. Waiting for the operator."}
              </p>
              <Facts
                facts={[
                  ["Claim", git ? "Waiting" : "Deleting"],
                  [resource, "Waiting"],
                ]}
              />
              {git && remove && (
                <button
                  className={styles.control}
                  onClick={() => {
                    setStopped(true);
                  }}
                >
                  Stop waiting
                </button>
              )}
            </>
          )}
        </Panel>
      </>
    );
  return (
    <>
      <Heading tools={cancel}>{title}</Heading>
      <p className="text-muted">
        {plane ? "platform" : "team-orders"} / {name} · Production
      </p>
      <div className={columns}>
        <div className="space-y-5">
          <Panel title="Storage and access">
            <Field
              label={"When the " + resource + " is deleted"}
              value={remove ? "Delete the resources" : "Keep the resources"}
              options={["Keep the resources", "Delete the resources"]}
              onChange={(value) => setRemove(value === "Delete the resources")}
            />
            <Facts
              facts={
                plane
                  ? [
                      ["Database server", policy],
                      ["Identity database", policy],
                      ["HTTP route", "Always deleted"],
                    ]
                  : [
                      ["Search server", policy],
                      ["Backup bucket", policy],
                      ["HTTP route", "Always deleted"],
                    ]
              }
            />
            {remove && (
              <Notice error>
                {plane
                  ? "Deleting the database server erases its data. Deleting a Database alone leaves its data on the server."
                  : "You cannot restore orders after this. The backup bucket goes too."}
              </Notice>
            )}
          </Panel>
          <Panel title="What else changes">
            {plane ? (
              <p>
                The served clusters keep running. They lose Console settings and
                restart once. Sign-in through this plane stops. Optimize reports
                InvalidReference.
              </p>
            ) : (
              <Facts
                facts={[
                  ["Cluster and claim", "Deleted"],
                  ["Optimize and backup schedule", "Deleted"],
                  ["Broker volumes", "Deleted"],
                  ["Backup records", "Kept"],
                ]}
              />
            )}
          </Panel>
        </div>
        <Panel title="Confirm deletion">
          <Check checked={git} onChange={setGit}>
            Use Git
          </Check>
          {git && (
            <p>
              {remove
                ? "The first commit changes the policy. After GitOps applies it, the second removes the claim file."
                : "One commit removes the claim file."}{" "}
              GitOps must prune the claim.
            </p>
          )}
          <TypedConfirm
            key={String(remove) + git}
            name={name}
            confirmLabel={
              git ? "Push the delete to Git" : "Delete the " + resource
            }
            onConfirm={() => setSent(true)}
          >
            You cannot undo this action.
          </TypedConfirm>
        </Panel>
      </div>
    </>
  );
}

export function ClusterState({ start }: { start: string }) {
  const [resume, setResume] = useState(false);
  const [detail, setDetail] = useState(false);
  const suspended = start === "Suspended cluster";
  const unmanaged = start === "Unmanaged cluster";
  const diagnostics = start === "Diagnostics";
  const git = start === "Git pending";
  const rejected = start === "Rejected claim";
  const name = diagnostics
    ? "returns"
    : suspended || unmanaged
      ? "orders"
      : "orders-production-eu-central";
  const status = diagnostics
    ? "Unknown"
    : suspended
      ? "Suspended"
      : unmanaged
        ? "Not managed"
        : git
          ? "Waiting for GitOps"
          : rejected
            ? "Rejected"
            : "Waiting for storage";
  return (
    <>
      <Heading
        key={String(resume)}
        tools={
          <span className="rounded-full bg-warn/10 px-3 py-1 text-[13px] font-medium text-warn">
            {status}
          </span>
        }
      >
        {name}
      </Heading>
      <p className="text-muted">
        team-orders · Production ·{" "}
        {unmanaged ? "Release unknown" : "Camunda 8.9.23"}
      </p>
      {suspended || unmanaged || diagnostics ? (
        <>
          {unmanaged && (
            <Notice>
              This cluster has no claim. Change it in the system that manages
              it.
            </Notice>
          )}
          {diagnostics && (
            <Notice error>
              The last pod update was at 11:35 UTC. Current readiness is
              unknown. The metrics server did not respond.
            </Notice>
          )}
          <div className={columns}>
            <Panel
              title={diagnostics ? "Brokers · returns-zeebe-2" : "Workloads"}
            >
              <Facts
                facts={
                  diagnostics
                    ? [
                        ["CPU and memory", "Unavailable · last hour"],
                        ["Partitions", "2 of 6 leaders"],
                        ["Exporter lag", "Unknown"],
                        ["Volume", "18 GiB of 24 GiB"],
                      ]
                    : [
                        ["Brokers", suspended ? "0 running" : "3 of 3 ready"],
                        ["Gateway", suspended ? "0 running" : "2 of 2 ready"],
                        ["Operate", "Embedded in Gateway"],
                      ]
                }
              />
              {diagnostics && (
                <>
                  <Notice>
                    Pod logs are unavailable. Ask for permission to read
                    pods/log.
                  </Notice>
                  <p>Events · 11:35 UTC · Readiness probe failed</p>
                </>
              )}
            </Panel>
            <Panel title={diagnostics ? "Data sources" : "Storage and access"}>
              <Facts
                facts={
                  diagnostics
                    ? [
                        ["Pod watch", "Stale"],
                        ["Metrics API", "Unavailable"],
                        ["Events", "Last hour"],
                      ]
                    : [
                        ["Secondary storage", "Elasticsearch"],
                        [
                          "Access",
                          suspended
                            ? "Unavailable during suspension"
                            : "Gateway",
                        ],
                        ["Broker volumes", "Retained"],
                      ]
                }
              />
              {suspended &&
                (resume ? (
                  <p role="status">Resume requested. Waiting for pods.</p>
                ) : (
                  <button
                    className={styles.primary}
                    onClick={() => setResume(true)}
                  >
                    Resume cluster
                  </button>
                ))}
              {unmanaged && (
                <p className="flex items-center gap-2 text-muted">
                  <LockKeyhole size={15} />
                  Read only
                </p>
              )}
            </Panel>
          </div>
        </>
      ) : git ? (
        <Notice>
          Commit 7fc1e4a contains the new claim. Waiting for GitOps to create
          it. The cluster does not exist yet.
        </Notice>
      ) : (
        <>
          {rejected ? (
            <Notice error>
              NotAllowed · Production no longer allows the small preset. Select
              an allowed preset and review the claim again.
            </Notice>
          ) : (
            <ClusterWaiting
              unread={[]}
              waits={[
                {
                  section: "secondary-storage",
                  label: "Secondary storage",
                  request: "orders-production-eu-central-secondary-storage",
                },
              ]}
            />
          )}
          <Panel title="Claim progress">
            <Facts
              facts={[
                ["Environment and policy", rejected ? "Rejected" : "Ready"],
                [
                  "Secondary storage",
                  rejected ? "Not started" : "Provisioning",
                ],
                ["Access", rejected ? "Not started" : "Ready"],
                ["Cluster", "Not created"],
              ]}
            />
            {rejected ? (
              <a
                target="_top"
                className={styles.control}
                href={story("operations--create-cluster")}
              >
                Review creation options
              </a>
            ) : (
              <>
                <button
                  className={styles.control}
                  aria-expanded={detail}
                  onClick={() => setDetail(!detail)}
                >
                  Storage request
                  <ChevronRight size={14} />
                </button>
                {detail && (
                  <Facts
                    facts={[
                      ["Plugin", "search-server"],
                      ["Pods", "No pods yet"],
                      ["Reason", "Waiting for the storage class"],
                    ]}
                  />
                )}
              </>
            )}
          </Panel>
        </>
      )}
    </>
  );
}
