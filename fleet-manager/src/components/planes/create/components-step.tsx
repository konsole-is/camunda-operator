"use client";

import { type ReactNode, useId } from "react";
import { ReleasePicker } from "../release-picker";
import type { DraftPath } from "@/components/create/use-create-flow";
import {
  SecretRefPicker,
  type SecretRefs,
} from "@/components/fleet/secret-ref-picker";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import {
  type MailDraft,
  runningOf,
  smtpSecrets,
} from "@/lib/planes/components";
import {
  type PlaneContext,
  type PlaneDraft,
  planeRelease,
  planeReleaseName,
} from "@/lib/planes/draft";
import { releaseMinor } from "@/lib/planes/versions";

export function ComponentsStep({
  draft,
  set,
  ctx,
  secrets,
}: {
  draft: PlaneDraft;
  set: (path: DraftPath, value: unknown) => void;
  ctx: PlaneContext;
  secrets: SecretRefs;
}) {
  const id = useId();
  const running = runningOf(draft);
  const minor = releaseMinor(planeRelease(draft, ctx));
  const environment = ctx.environments.find(
    (e) => e.metadata.name === draft.environment,
  );
  const { admin } = draft;
  const text = (path: DraftPath) => (value: string) => set(path, value);

  return (
    <div className="flex min-w-0 flex-col gap-8">
      <ReleasePicker
        value={planeReleaseName(draft, ctx)}
        releases={ctx.releases}
        allowed={environment?.spec.managementReleases?.allowed}
        running={running}
        onChange={text(["releaseRef"])}
      />
      <Section title="Management Identity" note="Always runs.">
        {draft.mode === "oidc" ? (
          <>
            <TextField
              id={`${id}-claim-name`}
              label="Claim name"
              value={admin.claimName}
              placeholder="sub"
              onChange={text(["admin", "claimName"])}
            />
            <TextField
              id={`${id}-claim-value`}
              label="Claim value"
              value={admin.claimValue}
              onChange={text(["admin", "claimValue"])}
            />
          </>
        ) : (
          <>
            <TextField
              id={`${id}-username`}
              label="Username"
              value={admin.username}
              onChange={text(["admin", "username"])}
            />
            <TextField
              id={`${id}-email`}
              label="Email"
              type="email"
              value={admin.email}
              onChange={text(["admin", "email"])}
            />
            <div className="flex flex-col gap-1">
              <span className="text-sm font-medium text-text">
                Password Secret
              </span>
              <p className="text-sm text-muted">Generated if empty.</p>
              <SecretRefPicker
                label="Password Secret"
                secrets={secrets}
                defaultValue={admin.password}
                onChange={(ref) => set(["admin", "password"], ref)}
              />
            </div>
          </>
        )}
        <p className="text-sm text-muted">
          Read once at first start. Locked afterwards.
        </p>
      </Section>
      {(minor === "8.9" || draft.console) && (
        <Section title="Console">
          <Switch
            id={`${id}-console`}
            label="Run Console"
            disabled={draft.hub && !draft.console}
            checked={draft.console}
            onChange={(on) => set(["console"], on)}
          />
        </Section>
      )}
      {(["webModeler", "hub"] as const).map((app) => {
        if (!draft[app] && minor !== (app === "hub" ? "8.10" : "8.9"))
          return null;
        const label = app === "hub" ? "Hub" : "Web Modeler";
        return (
          <Section key={app} title={label}>
            <Switch
              id={`${id}-${app}`}
              label={`Run ${label}`}
              checked={draft[app]}
              disabled={
                !draft[app] &&
                (app === "hub" ? draft.console || draft.webModeler : draft.hub)
              }
              onChange={(on) => set([app], on)}
            />
            {draft[app] && (
              <MailFields
                mail={draft.mail}
                secrets={secrets}
                onChange={(key, value) => set(["mail", key], value)}
              />
            )}
          </Section>
        );
      })}
    </div>
  );
}

/**
 * MailFields edits the mail of Web Modeler or Hub. secrets are the Secrets of the
 * namespace of the plane. A credentials Secret that secrets no longer offer
 * stays picked until the user picks another.
 */
export function MailFields({
  mail,
  secrets,
  onChange,
}: {
  mail: MailDraft;
  secrets: SecretRefs;
  onChange: (key: keyof MailDraft, value: unknown) => void;
}) {
  const id = useId();
  const usable = smtpSecrets(secrets);
  // A stale pick stays until the admin changes it: as None, the claim would
  // lose the sign-in of a server that needs one.
  const stale =
    mail.credentialsSecret !== "" &&
    !usable.some((s) => s.name === mail.credentialsSecret);
  return (
    <div className="flex flex-col gap-4 border-l-2 border-border pl-4">
      <TextField
        id={`${id}-host`}
        label="SMTP host"
        value={mail.smtpHost}
        placeholder="smtp.example.com"
        onChange={(value) => onChange("smtpHost", value)}
      />
      <TextField
        id={`${id}-port`}
        label="SMTP port"
        type="number"
        value={String(mail.smtpPort)}
        onChange={(value) => onChange("smtpPort", Number(value))}
      />
      <TextField
        id={`${id}-from`}
        label="From address"
        type="email"
        value={mail.fromAddress}
        placeholder="modeler@example.com"
        onChange={(value) => onChange("fromAddress", value)}
      />
      <TextField
        id={`${id}-from-name`}
        label="From name"
        value={mail.fromName}
        onChange={(value) => onChange("fromName", value)}
      />
      <Switch
        id={`${id}-tls`}
        label="STARTTLS"
        checked={mail.tls}
        onChange={(on) => onChange("tls", on)}
      />
      <div className="flex max-w-md flex-col gap-1">
        <label htmlFor={`${id}-credentials`} className="text-sm font-medium">
          Credentials Secret
        </label>
        <p id={`${id}-credentials-hint`} className="text-sm text-muted">
          The Secret holds the keys username and password. Leave it empty for a
          server that needs no sign-in.
        </p>
        <NativeSelect
          id={`${id}-credentials`}
          value={mail.credentialsSecret}
          aria-describedby={`${id}-credentials-hint`}
          onChange={(event) =>
            onChange("credentialsSecret", event.target.value)
          }
        >
          <NativeSelectOption value="">None</NativeSelectOption>
          {stale && (
            <NativeSelectOption value={mail.credentialsSecret}>
              {`${mail.credentialsSecret} (not usable)`}
            </NativeSelectOption>
          )}
          {usable.map((s) => (
            <NativeSelectOption key={s.name} value={s.name}>
              {s.name}
            </NativeSelectOption>
          ))}
        </NativeSelect>
      </div>
    </div>
  );
}

function Section({
  title,
  note,
  children,
}: {
  title: string;
  note?: string;
  children: ReactNode;
}) {
  return (
    <section className="flex min-w-0 flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h3 className="font-heading text-base font-semibold">{title}</h3>
        {note && <p className="text-sm text-muted">{note}</p>}
      </div>
      {children}
    </section>
  );
}

function TextField({
  id,
  label,
  value,
  type = "text",
  placeholder,
  onChange,
}: {
  id: string;
  label: string;
  value: string;
  type?: "text" | "email" | "number";
  placeholder?: string;
  onChange: (value: string) => void;
}) {
  return (
    <div className="flex max-w-md flex-col gap-1">
      <label htmlFor={id} className="text-sm font-medium text-text">
        {label}
      </label>
      <Input
        id={id}
        type={type}
        value={value}
        placeholder={placeholder}
        autoComplete="off"
        spellCheck={false}
        onChange={(event) => onChange(event.target.value)}
      />
    </div>
  );
}

function Switch({
  id,
  label,
  checked,
  disabled,
  onChange,
}: {
  id: string;
  label: string;
  checked: boolean;
  disabled?: boolean;
  onChange: (checked: boolean) => void;
}) {
  return (
    <div className="flex items-center gap-2">
      <Checkbox
        id={id}
        checked={checked}
        disabled={disabled}
        onCheckedChange={(state) => onChange(state === true)}
      />
      <label htmlFor={id} className="text-sm text-text">
        {label}
      </label>
    </div>
  );
}
