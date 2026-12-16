"use client";

import { Fragment, useState } from "react";
import { Input } from "@/components/ui/input";
import { Radio } from "@/components/ui/radio";
import { sizeProblems } from "@/lib/databaseservers/check";
import {
  hasSize,
  offerOf,
  overrideOf,
  type ServerSizeSpec,
  type SizeAmountField,
  sizeFacts,
  sizeFromParts,
  sizeOf,
  sizePartOf,
  withOffer,
  withOverride,
  withSize,
} from "@/lib/databaseservers/size";
import type { ServerSize } from "@/lib/policy/types";
import { cn } from "@/lib/utils";

const SIZE_FIELDS: readonly [SizeAmountField, string][] = [
  ["cpuRequest", "CPU request"],
  ["memoryRequest", "Memory request"],
  ["cpuLimit", "CPU limit"],
  ["memoryLimit", "Memory limit"],
  ["instanceClass", "Instance class"],
];

const SIZE_ERROR_FIELDS = ["size", ...SIZE_FIELDS.map(([name]) => name)];

type Parts = Record<SizeAmountField, string>;

/**
 * ServerSizeFields edits value, the size values that a claim gives a
 * built-in server. serverClass is the class that the server gets,
 * and serverSize.environment holds the values that apply without value.
 *
 * With size offers of the class, it offers the size of the environment and
 * each offer as choices. An offer that the operator refuses shows as not
 * available, with the reason. A size in value that is no offer shows as the
 * choice "Current size", with its problems. Without offers, it has a field
 * for each part of the size, which starts at the size that applies. The
 * fields write the whole size, and no size while they hold the size of the
 * environment or nothing.
 *
 * The fields for the storage size, the instances, and the retention (with
 * serverSize.retention) start empty, and an empty field takes the value of
 * the environment. Without a storage size in the field and in the
 * environment, a warning shows, and it blocks nothing. Each field names the value of the environment under it.
 * errors holds the error of each field by its SizeField name, and "size" for
 * the size as a whole.
 */
export function ServerSizeFields({
  id,
  serverSize,
  serverClass,
  value,
  errors,
  onValue,
}: {
  id: string;
  serverSize: ServerSize;
  serverClass: unknown;
  value: unknown;
  errors: Readonly<Record<string, string>>;
  onValue: (value: unknown) => void;
}) {
  const { environment } = serverSize;
  const offers =
    typeof serverClass === "string"
      ? (serverSize.offers[serverClass] ?? [])
      : [];
  const own = hasSize(value) ? sizeOf(value, undefined) : undefined;
  const picked = offerOf(value, offers);
  const ownSize = JSON.stringify(own ?? null);
  // The text of the size fields stays while the person types, also when it
  // writes no size. A size from outside the fields, such as a class change,
  // starts them again.
  const [draft, setDraft] = useState(() => ({
    size: ownSize,
    parts: partsOf(sizeOf(value, environment.size)),
  }));
  if (draft.size !== ownSize)
    setDraft({
      size: ownSize,
      parts: partsOf(sizeOf(value, environment.size)),
    });
  const noStorageSize =
    isEmpty(overrideOf(value, "storageSize")) &&
    isEmpty(environment.storageSize);
  const errorIds = SIZE_ERROR_FIELDS.filter((name) => errors[name]).map(
    (name) => `${id}-${name}-error`,
  );

  const setPart = (name: SizeAmountField, text: string) => {
    const parts = { ...draft.parts, [name]: text.trim() };
    const next = withSize(value, environment.size, sizeFromParts(parts));
    setDraft({
      size: JSON.stringify(hasSize(next) ? sizeOf(next, undefined) : null),
      parts,
    });
    onValue(next);
  };

  const field = (
    name: string,
    label: string,
    current: unknown,
    environmentValue: unknown,
    onChange: (text: string) => void,
    type: "text" | "number" = "text",
  ) => {
    const error = errors[name];
    const inputId = `${id}-${name}`;
    return (
      <div key={name} className="flex max-w-48 flex-col gap-1">
        <label htmlFor={inputId} className="text-sm text-muted">
          {label}
        </label>
        <Input
          id={inputId}
          type={type}
          {...(type === "number" && { min: 1, step: 1 })}
          value={
            typeof current === "string" || typeof current === "number"
              ? String(current)
              : ""
          }
          aria-invalid={error ? true : undefined}
          aria-describedby={
            error
              ? `${inputId}-error ${inputId}-environment`
              : `${inputId}-environment`
          }
          onChange={(e) => onChange(e.target.value)}
        />
        <p id={`${inputId}-environment`} className="text-xs text-muted">
          {`Environment: ${environmentValue === undefined ? "not set" : String(environmentValue)}`}
        </p>
        {error && (
          <p id={`${inputId}-error`} className="text-xs text-bad">
            {error}
          </p>
        )}
      </div>
    );
  };
  const override = (
    key: "instances" | "storageSize" | "retentionDays",
    label: string,
    type: "text" | "number",
  ) =>
    field(
      key,
      label,
      overrideOf(value, key),
      environment[key],
      (text) =>
        onValue(
          withOverride(
            value,
            key,
            type === "number"
              ? text === ""
                ? undefined
                : Number(text)
              : text.trim(),
          ),
        ),
      type,
    );
  const sizeErrors = (
    <>
      {SIZE_ERROR_FIELDS.filter((name) => errors[name]).map((name) => (
        <p key={name} id={`${id}-${name}-error`} className="text-xs text-bad">
          {errors[name]}
        </p>
      ))}
    </>
  );

  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1 text-sm font-medium text-muted">
        Server size
      </legend>
      {offers.length > 0 ? (
        <fieldset
          aria-describedby={errorIds.join(" ") || undefined}
          className="flex flex-col gap-2"
        >
          <legend className="mb-1 text-sm text-muted">
            Size offers of the class
          </legend>
          <div className="grid gap-2 sm:grid-cols-2">
            <SizeCard
              name={`${id}-offer`}
              label="The size of the environment"
              facts={environment.size ? sizeFacts(environment.size) : []}
              empty="Not set"
              checked={!own}
              onPick={() => onValue(withOffer(value, undefined))}
            />
            {own && !picked && (
              <SizeCard
                name={`${id}-offer`}
                label="Current size"
                facts={sizeFacts(own)}
                empty="Not set"
                checked
                onPick={() => {}}
              />
            )}
            {offers.map((offer) => {
              const problems = sizeProblems(offer.size);
              return (
                <SizeCard
                  key={offer.name}
                  name={`${id}-offer`}
                  label={offer.name}
                  description={offer.description}
                  facts={sizeFacts(offer.size)}
                  checked={picked?.name === offer.name}
                  disabledReason={
                    problems.length > 0
                      ? `Not available: ${problems.map((p) => p.message).join(" ")}`
                      : undefined
                  }
                  onPick={() => onValue(withOffer(value, offer))}
                />
              );
            })}
          </div>
          {sizeErrors}
        </fieldset>
      ) : (
        <div className="flex flex-col gap-1">
          <div className="flex flex-wrap gap-3">
            {SIZE_FIELDS.map(([name, label]) =>
              field(
                name,
                label,
                draft.parts[name],
                sizePartOf(environment.size, name),
                (text) => setPart(name, text),
              ),
            )}
          </div>
          {errors.size && (
            <p id={`${id}-size-error`} className="text-xs text-bad">
              {errors.size}
            </p>
          )}
          {!own && environment.size && (
            <p className="text-xs text-muted">
              The size of the environment applies.
            </p>
          )}
        </div>
      )}
      <div className="flex flex-wrap gap-3">
        {override("storageSize", "Storage size", "text")}
        {override("instances", "Instances", "number")}
        {serverSize.retention &&
          override("retentionDays", "Retention in days", "number")}
      </div>
      {/* A screen reader announces a change only in a region that was
          already there, so the region stays while the warning is hidden. */}
      <div role="status" className="empty:-mt-3">
        {noStorageSize && (
          <p className="text-xs text-warn">
            No storage size applies. A class that runs the server in pods needs
            one, and the server does not become ready without it.
          </p>
        )}
      </div>
      <p className="text-xs text-muted">
        {offers.length > 0
          ? "The size of the environment applies until you pick an offer."
          : "The size fields start at the size that applies. A change sends the whole size with your change."}{" "}
        {serverSize.retention
          ? "An empty storage size, number of instances, or retention takes the value of the environment."
          : "An empty storage size or number of instances takes the value of the environment."}
      </p>
    </fieldset>
  );
}

function isEmpty(value: unknown): boolean {
  return value === undefined || value === null || value === "";
}

function partsOf(size: ServerSizeSpec | undefined): Parts {
  const text = (name: SizeAmountField) => {
    const part = sizePartOf(size, name);
    return typeof part === "string" || typeof part === "number"
      ? String(part)
      : "";
  };
  return Object.fromEntries(
    SIZE_FIELDS.map(([name]) => [name, text(name)]),
  ) as Parts;
}

function SizeCard({
  name,
  label,
  description,
  facts,
  empty,
  checked,
  disabledReason,
  onPick,
}: {
  name: string;
  label: string;
  description?: string;
  facts: { label: string; value: string }[];
  empty?: string;
  checked: boolean;
  disabledReason?: string;
  onPick: () => void;
}) {
  return (
    <label
      className={cn(
        "flex min-w-0 gap-2 rounded-md border p-2 text-sm",
        checked ? "border-accent" : "border-border",
        disabledReason ? "cursor-not-allowed" : "cursor-pointer",
      )}
    >
      <Radio
        name={name}
        checked={checked}
        disabled={!!disabledReason}
        onChange={onPick}
        className="mt-0.5"
      />
      <span className="flex min-w-0 flex-col gap-1">
        <span
          className={cn(
            "break-words font-medium",
            disabledReason ? "text-muted" : "text-text",
          )}
        >
          {label}
        </span>
        {description && (
          <span className="text-xs text-muted">{description}</span>
        )}
        {facts.length > 0 ? (
          <dl className="grid grid-cols-[auto_1fr] gap-x-3 text-xs">
            {facts.map((fact) => (
              <Fragment key={fact.label}>
                <dt className="text-muted">{fact.label}</dt>
                <dd className="text-text-2">{fact.value}</dd>
              </Fragment>
            ))}
          </dl>
        ) : (
          empty && <span className="text-xs text-muted">{empty}</span>
        )}
        {disabledReason && (
          <span className="text-xs text-warn">{disabledReason}</span>
        )}
      </span>
    </label>
  );
}
