"use client";

import { Fragment } from "react";
import { Input } from "@/components/ui/input";
import { Radio } from "@/components/ui/radio";
import { sizeProblems } from "@/lib/databaseservers/check";
import {
  hasSize,
  offerOf,
  overrideOf,
  type SizeAmountField,
  sizeFacts,
  sizeOf,
  sizePartOf,
  withOffer,
  withOverride,
  withSizePart,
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

/**
 * ServerSizeFields edits value, the size values that a claim gives a
 * built-in database server. serverClass is the class that the server gets.
 * With size offers of that class in serverSize, it offers the size of the
 * environment and each offer as choices. An offer that the operator refuses
 * shows as not available, with the reason. Without offers, it has a field
 * for each part of the size, which starts at the size of the environment.
 * A change of a part writes the complete size with that change, and no size
 * when it equals the size of the environment. The fields for the storage
 * size, the instances, and the retention (with serverSize.retention) start
 * empty, and an empty field takes the value of the environment. Each field
 * names the value of the environment under it. errors holds the error of
 * each field by its SizeField name, and "size" for the size as a whole.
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
  const picked = offerOf(value, offers);
  const shown = sizeOf(value, environment.size);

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

  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1 text-sm font-medium text-muted">
        Server size
      </legend>
      {offers.length > 0 ? (
        <fieldset className="flex flex-col gap-2">
          <legend className="mb-1 text-sm text-muted">
            Size offers of the class
          </legend>
          <div className="grid gap-2 sm:grid-cols-2">
            <SizeCard
              name={`${id}-offer`}
              label="The size of the environment"
              facts={environment.size ? sizeFacts(environment.size) : []}
              empty="Not set"
              checked={!hasSize(value)}
              onPick={() => onValue(withOffer(value, undefined))}
            />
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
        </fieldset>
      ) : (
        <div className="flex flex-wrap gap-3">
          {SIZE_FIELDS.map(([name, label]) =>
            field(
              name,
              label,
              sizePartOf(shown, name),
              sizePartOf(environment.size, name),
              (text) =>
                onValue(
                  withSizePart(value, environment.size, name, text.trim()),
                ),
            ),
          )}
        </div>
      )}
      {errors.size && <p className="text-xs text-bad">{errors.size}</p>}
      <div className="flex flex-wrap gap-3">
        {override("storageSize", "Storage size", "text")}
        {override("instances", "Instances", "number")}
        {serverSize.retention &&
          override("retentionDays", "Retention in days", "number")}
      </div>
      <p className="text-xs text-muted">
        {offers.length > 0
          ? "The size of the environment applies until you pick an offer."
          : "The size fields start at the size of the environment. A change sends the whole size with your change."}{" "}
        An empty storage size, number of instances, or retention takes the value
        of the environment.
      </p>
    </fieldset>
  );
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
        "flex gap-2 rounded-md border p-2 text-sm",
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
            "font-medium",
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
