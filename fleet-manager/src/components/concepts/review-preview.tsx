import {
  ArrowLeft,
  ArrowRight,
  Check,
  CircleAlert,
  ListChecks,
} from "lucide-react";
import styles from "./dashboard.module.css";
import { ReviewChange } from "./review-change";
import { ClaimYaml } from "./claim-preview";
import type { Cluster } from "./fixtures";
import { clusterImpacts, restartsBrokers } from "../cluster/impacts";
import { changeInput, type Changes, type Config } from "./settings-data";

export function PendingChanges({
  changes,
  discard,
  review,
  invalid,
  claim,
}: {
  invalid: boolean;
  claim?: () => void;
  changes: Changes;
  discard: () => void;
  review: () => void;
}) {
  return (
    <div className="sticky bottom-3 z-10 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-control-edge bg-panel p-2 shadow-xl @min-[450px]/content:p-3 @min-[450px]/content:pl-4">
      <div
        role="status"
        className="flex items-center gap-2 text-[13px] font-medium"
      >
        <span className="grid size-6 place-items-center rounded-md bg-accent/10 text-accent">
          {changes.length}
        </span>
        <span className="sr-only @min-[340px]/content:not-sr-only">
          Unsaved
          <span className="sr-only @min-[450px]/content:not-sr-only">
            {" "}
            {changes.length === 1 ? "change" : "changes"}
          </span>
        </span>
      </div>
      {invalid && (
        <p role="alert" className="text-xs text-bad">
          Correct the highlighted fields before review.
        </p>
      )}
      <div className="ml-auto flex gap-2">
        {claim && (
          <button
            className="hidden min-h-8 px-2 text-[13px] text-text-2 hover:text-accent @min-[540px]/content:block"
            onClick={claim}
          >
            View claim
          </button>
        )}
        <button className={styles.control} onClick={discard}>
          Discard
        </button>
        <button className={styles.primary} disabled={invalid} onClick={review}>
          Review changes{" "}
          <ArrowRight size={15} className="hidden @min-[450px]/content:block" />
        </button>
      </div>
    </div>
  );
}

export function ReviewPage({
  changes,
  back,
  save,
  cluster,
  draft,
  current,
  errors,
  claim,
}: {
  cluster: Cluster;
  current: Config;
  draft: Config;
  errors: string[];
  claim: () => void;
  changes: Changes;
  back: () => void;
  save: () => void;
}) {
  const input = changeInput(cluster);
  const restarts = restartsBrokers(input);
  const impacts = clusterImpacts(input).map((line) =>
    line === "Nothing restarts."
      ? "The backup schedule changes without a restart."
      : line.replace(/^Nothing restarts\. The policy/, "The deletion policy"),
  );
  return (
    <>
      <section className={styles.panel}>
        <div className="flex items-center gap-3 p-5">
          <ListChecks className="text-accent" size={19} />
          <h2>Review changes</h2>
          <span className="rounded-md bg-panel-2 px-2 text-[13px] text-muted">
            {changes.length}
          </span>
          <button
            className="ml-auto min-h-8 text-[13px] text-accent hover:underline"
            onClick={claim}
          >
            Edit claim
          </button>
        </div>
        {changes.map((change) => (
          <ReviewChange key={change.key} change={change} />
        ))}
      </section>
      {impacts.length > 0 && (
        <section className={styles.panel}>
          <h2 className="px-5 pt-4">Expected impact</h2>
          <ul className="space-y-2 p-5 pt-3 text-[13px] text-text-2">
            {impacts.map((line) => (
              <li className="flex items-start gap-2 wrap-anywhere" key={line}>
                <ArrowRight size={14} className="mt-0.5 shrink-0 text-accent" />
                {line}
              </li>
            ))}
          </ul>
        </section>
      )}
      <details className={styles.panel}>
        <summary className="flex items-center justify-between p-4 font-medium">
          Compare claim YAML
          <ArrowRight size={15} />
        </summary>
        <ClaimYaml
          cluster={cluster}
          draft={draft}
          current={current}
          changes={changes}
        />
      </details>
      {errors.map((error) => (
        <p key={error} role="alert" className="text-bad">
          {error}
        </p>
      ))}
      {restarts && (
        <p className="flex items-center gap-2 rounded-lg border border-warn/20 bg-warn/5 p-3 text-[13px] text-warn">
          <CircleAlert className="shrink-0" size={16} />
          These changes can restart brokers. Check for running backups before
          applying them to a live cluster.
        </p>
      )}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-[13px] text-muted">
          Changes stay in this preview until you reload it.
        </p>
        <div className="ml-auto flex gap-2">
          <button className={styles.control} onClick={back}>
            <ArrowLeft size={14} /> Back to editing
          </button>
          <button
            className={styles.primary}
            disabled={errors.length > 0}
            onClick={save}
          >
            <Check size={16} /> Save preview
          </button>
        </div>
      </div>
    </>
  );
}
