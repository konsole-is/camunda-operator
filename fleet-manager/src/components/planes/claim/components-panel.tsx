"use client";

import { useContext, useId } from "react";
import { errorsAt } from "@/components/cluster/settings-editor";
import { SecretRefsReaderContext } from "@/components/fleet/namespaced-secret-ref-picker";
import { MailFields } from "@/components/planes/create/components-step";
import { Checkbox } from "@/components/ui/checkbox";
import type { Step } from "@/lib/fields";
import type { MailDraft } from "@/lib/planes/components";
import { mailDraftOf } from "@/lib/planes/draft";
import { componentEdits } from "@/lib/planes/edits";
import {
  CONSOLE_OFF,
  CONSOLE_ON,
  deployUserImpact,
} from "@/lib/planes/impacts";
import {
  releaseMinor,
  selectedRelease,
  VERSION_LABEL,
} from "@/lib/planes/versions";
import { claimAfter } from "@/lib/session";
import { FieldErrors } from "./fields";
import { usePlaneClaimEdit } from "./plane-claim-edit";

const APPS = ["console", "webModeler", "hub"] as const;
type App = (typeof APPS)[number];

export function ComponentsPanel() {
  const plane = usePlaneClaimEdit();
  const id = useId();
  const { secrets } = useContext(SecretRefsReaderContext)(plane.namespace);
  const edit = plane.edit;
  const session = edit?.session;
  if (!edit || !session) return null;
  const after = claimAfter(session);
  const live = session.claim.spec?.management;
  const management = after.spec?.management;
  const deploy = deployUserImpact(live, management);
  const runs = (app: App) => management?.[app] != null;
  const ran = (app: App) => live?.[app] != null;
  const turn = (app: App, on: boolean) => {
    if (!after.spec) return;
    for (const e of componentEdits(after.spec, app, on))
      if ("reset" in e) edit.reset(e.steps);
      else edit.set(e.steps, e.value);
  };
  const name =
    after.spec?.releaseRef ||
    plane.environment?.spec.managementReleases?.default;
  const minor = releaseMinor(selectedRelease(name, plane.releases));
  const mailFields = (app: "webModeler" | "hub") => {
    const mail = mailDraftOf(management?.[app]?.mail ?? undefined);
    const steps: Step[] = ["spec", "management", app, "mail"].map((field) => ({
      field,
    }));
    // Each edit sets one field, so the fields that the form does not show,
    // such as the keys of the credentials, stay.
    const setMail = (key: keyof MailDraft, value: unknown) => {
      const at = (...names: string[]) => [
        ...steps,
        ...names.map((field) => ({ field })),
      ];
      // The picker offers only Secrets with the default keys, so a new
      // Secret drops the keys of the old one.
      const liveRef = live?.[app]?.mail?.credentialsSecretRef;
      if (key === "credentialsSecret")
        if (value === "") edit.reset(at("credentialsSecretRef"));
        else
          edit.set(
            at("credentialsSecretRef"),
            value === liveRef?.name ? liveRef : { name: value },
          );
      else if (key === "fromName" && value === "") edit.reset(at("fromName"));
      else edit.set(at(key), value);
    };

    return (
      <>
        {secrets ? (
          <MailFields mail={mail} secrets={secrets} onChange={setMail} />
        ) : (
          <p className="text-sm text-muted">
            Reading the Secrets of the namespace.
          </p>
        )}
        <FieldErrors errors={errorsAt(edit.errors, steps)} />
      </>
    );
  };
  return (
    <div className="flex min-w-0 flex-col gap-6">
      {APPS.map((app) => {
        if (
          !runs(app) &&
          !ran(app) &&
          minor !== (app === "hub" ? "8.10" : "8.9")
        )
          return null;
        return (
          <div key={app} className="flex flex-col gap-2">
            <div className="flex items-center gap-2">
              <Checkbox
                id={`${id}-${app}`}
                checked={runs(app)}
                disabled={
                  !runs(app) &&
                  (app === "hub"
                    ? runs("console") || runs("webModeler")
                    : runs("hub"))
                }
                onCheckedChange={(state) => turn(app, state === true)}
              />
              <label htmlFor={`${id}-${app}`} className="text-sm text-text">
                Run {VERSION_LABEL[app]}
              </label>
            </div>
            {app === "console" && runs(app) !== ran(app) && (
              <p className="text-sm text-muted">
                {runs(app) ? CONSOLE_ON : CONSOLE_OFF}
              </p>
            )}
            {app !== "console" && ran(app) && !runs(app) && deploy && (
              <p className="text-sm text-muted">{deploy}</p>
            )}
            {app !== "console" && runs(app) && mailFields(app)}
          </div>
        );
      })}
    </div>
  );
}
