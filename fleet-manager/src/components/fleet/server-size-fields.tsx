"use client";

import { Fragment } from "react";
import { Input } from "@/components/ui/input";
import { Radio } from "@/components/ui/radio";
import {
  offerOf,
  type SizeField,
  sizeFacts,
  sizeFieldOf,
  withOffer,
  withSizeField,
} from "@/lib/databaseservers/size";
import type { ServerSize } from "@/lib/policy/types";
import { cn } from "@/lib/utils";

const TEXT_FIELDS: readonly [SizeField, string][] = [
  ["cpuRequest", "CPU request"],
  ["memoryRequest", "Memory request"],
  ["cpuLimit", "CPU limit"],
  ["memoryLimit", "Memory limit"],
];

/**
 * ServerSizeFields edits value, the size values that a claim gives a
 * built-in database server. With the size offers of serverClass in
 * serverSize, it offers them as choices, and a pick copies the size of the
 * offer into value. Without offers, it has a field for the CPU and memory
 * requests and limits. It always has fields for the storage size and the
 * instances, and with serverSize.retention one for the retention in days. A
 * field left empty gives no value, so the value of the policy applies.
 * onValue gets the new value, or undefined when no field is set. error shows
 * under the fields.
 */
export function ServerSizeFields({
  id,
  serverSize,
  serverClass,
  value,
  error,
  onValue,
}: {
  id: string;
  serverSize: ServerSize;
  serverClass: unknown;
  value: unknown;
  error?: string;
  onValue: (value: unknown) => void;
}) {
  const offers =
    typeof serverClass === "string"
      ? (serverSize.offers[serverClass] ?? [])
      : [];
  const picked = offerOf(value, offers);
  const set = (field: SizeField, next: unknown) =>
    onValue(withSizeField(value, field, next));
  const text = (field: SizeField, label: string) => {
    const current = sizeFieldOf(value, field);
    return (
      <div key={field} className="flex max-w-48 flex-col gap-1">
        <label htmlFor={`${id}-${field}`} className="text-sm text-muted">
          {label}
        </label>
        <Input
          id={`${id}-${field}`}
          value={
            typeof current === "string" || typeof current === "number"
              ? String(current)
              : ""
          }
          onChange={(e) => set(field, e.target.value.trim())}
        />
      </div>
    );
  };
  const number = (field: SizeField, label: string, max?: number) => {
    const current = sizeFieldOf(value, field);
    return (
      <div key={field} className="flex max-w-48 flex-col gap-1">
        <label htmlFor={`${id}-${field}`} className="text-sm text-muted">
          {label}
        </label>
        <Input
          id={`${id}-${field}`}
          type="number"
          min={1}
          max={max}
          step={1}
          value={typeof current === "number" ? String(current) : ""}
          onChange={(e) =>
            set(
              field,
              e.target.value === "" ? undefined : Number(e.target.value),
            )
          }
        />
      </div>
    );
  };

  return (
    <fieldset
      aria-describedby={error ? `${id}-error` : undefined}
      className="flex min-w-0 flex-col gap-3"
    >
      <legend className="mb-1 text-sm font-medium text-muted">
        Server size
      </legend>
      {offers.length > 0 ? (
        <fieldset className="flex flex-col gap-2">
          <legend className="mb-1 text-sm text-muted">
            Size offers of the class
          </legend>
          <div className="grid gap-2 sm:grid-cols-2">
            {[undefined, ...offers].map((offer) => {
              const checked = picked?.name === offer?.name;
              return (
                <label
                  key={offer?.name ?? ""}
                  className={cn(
                    "flex gap-2 rounded-md border p-2 text-sm",
                    checked ? "border-accent" : "border-border",
                  )}
                >
                  <Radio
                    name={`${id}-offer`}
                    checked={checked}
                    onChange={() => onValue(withOffer(value, offer))}
                    className="mt-0.5"
                  />
                  <span className="flex min-w-0 flex-col gap-1">
                    <span className="font-medium text-text">
                      {offer?.name ?? "The size of the environment"}
                    </span>
                    {offer?.description && (
                      <span className="text-xs text-muted">
                        {offer.description}
                      </span>
                    )}
                    {offer && (
                      <dl className="grid grid-cols-[auto_1fr] gap-x-3 text-xs">
                        {sizeFacts(offer.size).map((fact) => (
                          <Fragment key={fact.label}>
                            <dt className="text-muted">{fact.label}</dt>
                            <dd className="text-text-2">{fact.value}</dd>
                          </Fragment>
                        ))}
                      </dl>
                    )}
                  </span>
                </label>
              );
            })}
          </div>
        </fieldset>
      ) : (
        <div className="flex flex-wrap gap-3">
          {TEXT_FIELDS.map(([field, label]) => text(field, label))}
        </div>
      )}
      <div className="flex flex-wrap gap-3">
        {text("storageSize", "Storage size")}
        {number("instances", "Instances")}
        {serverSize.retention &&
          number("retentionDays", "Retention in days", 36500)}
      </div>
      <p className="text-xs text-muted">
        A field left empty takes the value of the environment.
      </p>
      {error && (
        <p id={`${id}-error`} className="text-xs text-bad">
          {error}
        </p>
      )}
    </fieldset>
  );
}
