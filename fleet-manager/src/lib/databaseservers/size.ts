// This module runs in the browser and on the server.
import type { SizeOffer } from "@/lib/policy/types";

/** ServerSizeSpec is the size of a database server: resources, an instance class, or both. */
export type ServerSizeSpec = SizeOffer["size"];

/** SizeField is one input of the size values that a claim gives a database server. */
export type SizeField =
  | "cpuRequest"
  | "memoryRequest"
  | "cpuLimit"
  | "memoryLimit"
  | "instanceClass"
  | "storageSize"
  | "instances"
  | "retentionDays";

/** SizeAmountField is a SizeField that is a part of the size. */
export type SizeAmountField =
  "cpuRequest" | "memoryRequest" | "cpuLimit" | "memoryLimit" | "instanceClass";

// The path of each part of a size.
const SIZE_PATHS: Readonly<Record<SizeAmountField, readonly string[]>> = {
  cpuRequest: ["resources", "requests", "cpu"],
  memoryRequest: ["resources", "requests", "memory"],
  cpuLimit: ["resources", "limits", "cpu"],
  memoryLimit: ["resources", "limits", "memory"],
  instanceClass: ["instanceClass"],
};

/** sizePartOf returns the value of field in size, or undefined when size does not hold it. */
export function sizePartOf(size: unknown, field: SizeAmountField): unknown {
  return valueAt(size, SIZE_PATHS[field]);
}

/**
 * overrideOf returns the value of key in overrides (instances, storageSize,
 * or retentionDays), or undefined when overrides does not hold it.
 */
export function overrideOf(
  overrides: unknown,
  key: "instances" | "storageSize" | "retentionDays",
): unknown {
  return valueAt(overrides, [key]);
}

/**
 * withOverride returns overrides with key set to value. An undefined or
 * empty value removes the key. The result is undefined when nothing is left.
 * Other keys stay, and overrides does not change.
 */
export function withOverride(
  overrides: unknown,
  key: "instances" | "storageSize" | "retentionDays",
  value: unknown,
): Record<string, unknown> | undefined {
  return withPath(overrides, [key], value);
}

/**
 * sizeOf returns the size that a server gets from overrides: overrides.size
 * when it is set, because it replaces the size of the environment as a
 * whole, else environment.
 */
export function sizeOf(
  overrides: unknown,
  environment: ServerSizeSpec | undefined,
): ServerSizeSpec | undefined {
  const size = valueAt(overrides, ["size"]);
  return isRecord(size) ? (size as ServerSizeSpec) : environment;
}

/**
 * sizeFromParts returns the size that parts give, by the SizeAmountField of
 * each part. An empty part is not in the size, and parts that are all empty
 * give undefined.
 */
export function sizeFromParts(
  parts: Readonly<Record<SizeAmountField, string>>,
): ServerSizeSpec | undefined {
  let size: Record<string, unknown> | undefined;
  for (const field of Object.keys(SIZE_PATHS) as SizeAmountField[])
    size = withPath(size, SIZE_PATHS[field], parts[field]);
  return size as ServerSizeSpec | undefined;
}

/**
 * withSize returns overrides with size as its size. An undefined size, and a
 * size equal to environment, give overrides without a size, so the size of
 * the environment applies. The result is undefined when nothing is left.
 * overrides does not change.
 */
export function withSize(
  overrides: unknown,
  environment: ServerSizeSpec | undefined,
  size: ServerSizeSpec | undefined,
): Record<string, unknown> | undefined {
  return withPath(
    overrides,
    ["size"],
    size === undefined || same(size, environment) ? undefined : size,
  );
}

/**
 * withOffer returns overrides with size replaced by a copy of the size of
 * offer, or without size when offer is undefined, so that the size of the
 * environment applies. The result is undefined when nothing is left.
 * overrides does not change.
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

/**
 * offerOf returns the offer of offers whose size equals overrides.size, or
 * undefined when overrides holds no size or a size that no offer has.
 */
export function offerOf(
  overrides: unknown,
  offers: readonly SizeOffer[],
): SizeOffer | undefined {
  const size = valueAt(overrides, ["size"]);
  if (size === undefined) return undefined;
  return offers.find((o) => same(o.size, size));
}

/** hasSize says whether overrides holds a size of its own. */
export function hasSize(overrides: unknown): boolean {
  return valueAt(overrides, ["size"]) !== undefined;
}

/** sizeFacts returns the CPU, memory, and instance class that size sets, as label and value, in that order. */
export function sizeFacts(
  size: ServerSizeSpec,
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

function valueAt(at: unknown, path: readonly string[]): unknown {
  return path.reduce<unknown>(
    (v, key) => (isRecord(v) && Object.hasOwn(v, key) ? v[key] : undefined),
    at,
  );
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

// same compares two sizes as JSON, with the keys of each object sorted.
function same(a: unknown, b: unknown): boolean {
  return JSON.stringify(sorted(a)) === JSON.stringify(sorted(b));
}

function sorted(value: unknown): unknown {
  if (!isRecord(value)) return value;
  return Object.fromEntries(
    Object.keys(value)
      .sort()
      .map((k) => [k, sorted(value[k])]),
  );
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
