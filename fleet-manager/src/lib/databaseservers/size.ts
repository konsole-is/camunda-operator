// This module runs in the browser and on the server.
import type { SizeOffer } from "@/lib/policy/types";

/** SizeField is one input of the size values that a claim gives a database server. */
export type SizeField =
  | "cpuRequest"
  | "memoryRequest"
  | "cpuLimit"
  | "memoryLimit"
  | "storageSize"
  | "instances"
  | "retentionDays";

// The path of each field in the overrides parameter of a built-in database
// server.
const PATHS: Readonly<Record<SizeField, readonly string[]>> = {
  cpuRequest: ["size", "resources", "requests", "cpu"],
  memoryRequest: ["size", "resources", "requests", "memory"],
  cpuLimit: ["size", "resources", "limits", "cpu"],
  memoryLimit: ["size", "resources", "limits", "memory"],
  storageSize: ["storageSize"],
  instances: ["instances"],
  retentionDays: ["retentionDays"],
};

/** sizeFieldOf returns the value of field in overrides, or undefined when overrides does not hold it. */
export function sizeFieldOf(overrides: unknown, field: SizeField): unknown {
  return PATHS[field].reduce<unknown>(
    (at, key) => (isRecord(at) && Object.hasOwn(at, key) ? at[key] : undefined),
    overrides,
  );
}

/**
 * withSizeField returns overrides with field set to value. An undefined or
 * empty value removes the field, and an object that the removal leaves empty
 * goes too. The result is undefined when nothing is left. Other keys of
 * overrides stay. overrides does not change.
 */
export function withSizeField(
  overrides: unknown,
  field: SizeField,
  value: unknown,
): Record<string, unknown> | undefined {
  return withPath(overrides, PATHS[field], value);
}

/**
 * withOffer returns overrides with size replaced by a copy of the size of
 * offer, or without size when offer is undefined. The result is undefined
 * when nothing is left. overrides does not change.
 */
export function withOffer(
  overrides: unknown,
  offer: SizeOffer | undefined,
): Record<string, unknown> | undefined {
  return withPath(
    overrides,
    ["size"],
    offer ? structuredClone(offer.size) : undefined,
  );
}

/** offerOf returns the offer of offers whose size equals size of overrides, or undefined. */
export function offerOf(
  overrides: unknown,
  offers: readonly SizeOffer[],
): SizeOffer | undefined {
  const size = isRecord(overrides) ? overrides.size : undefined;
  if (size === undefined) return undefined;
  const text = JSON.stringify(size);
  return offers.find((o) => JSON.stringify(o.size) === text);
}

/** sizeFacts returns the CPU, memory, and instance class that size sets, as label and value, in that order. */
export function sizeFacts(
  size: SizeOffer["size"],
): { label: string; value: string }[] {
  const { requests, limits } = size.resources ?? {};
  return (
    [
      ["CPU", requests?.cpu],
      ["Memory", requests?.memory],
      ["CPU limit", limits?.cpu],
      ["Memory limit", limits?.memory],
      ["Instance class", size.instanceClass],
    ] as const
  )
    .filter(([, value]) => value !== undefined && value !== "")
    .map(([label, value]) => ({ label, value: String(value) }));
}

function withPath(
  at: unknown,
  path: readonly string[],
  value: unknown,
): Record<string, unknown> | undefined {
  const [key, ...rest] = path;
  const next: Record<string, unknown> = isRecord(at) ? { ...at } : {};
  const child =
    rest.length === 0
      ? value
      : withPath(Object.hasOwn(next, key) ? next[key] : undefined, rest, value);
  if (child === undefined || child === "") delete next[key];
  else next[key] = child;
  return Object.keys(next).length > 0 ? next : undefined;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
