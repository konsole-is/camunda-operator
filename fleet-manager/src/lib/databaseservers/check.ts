// This module runs in the browser and on the server.
import type { SizeOffer } from "@/lib/policy/types";
import {
  compareQuantities,
  type ExactQuantity,
  exactQuantity,
  signOf,
} from "./quantity";
import type { SizeField } from "./size";

/** INSTANCE_CLASS_PATTERN is the pattern of size.instanceClass, as in pkg/serversize. */
export const INSTANCE_CLASS_PATTERN = /^[a-z0-9]([-a-z0-9.]*[a-z0-9])?$/;

/** INSTANCE_CLASS_MAX_LENGTH is the most characters of size.instanceClass. */
export const INSTANCE_CLASS_MAX_LENGTH = 63;

/** MAX_RETENTION_DAYS is the most days of retentionDays. */
export const MAX_RETENTION_DAYS = 36500;

/** MAX_INSTANCES is the most instances, the largest int32. */
export const MAX_INSTANCES = 2147483647;

/**
 * SizeProblem is one value of the size values of a database server that the
 * operator refuses. field names the input that holds the value, and is
 * "size" for a size without resources and without an instance class.
 */
export type SizeProblem = { field: SizeField | "size"; message: string };

const AMOUNTS: readonly [SizeField, string][] = [
  ["cpuRequest", "CPU request"],
  ["memoryRequest", "memory request"],
  ["cpuLimit", "CPU limit"],
  ["memoryLimit", "memory limit"],
];

/**
 * sizeProblems returns each rule of pkg/serversize that size breaks: a size
 * without resources and without an instance class, an instance class that
 * does not match INSTANCE_CLASS_PATTERN or is longer than
 * INSTANCE_CLASS_MAX_LENGTH, an amount that is not a Kubernetes quantity or
 * is negative, and a limit less than its request. A valid size gives an
 * empty list.
 */
export function sizeProblems(size: SizeOffer["size"]): SizeProblem[] {
  if (size.resources === undefined && !size.instanceClass)
    return [
      {
        field: "size",
        message: "A size needs CPU and memory, an instance class, or both.",
      },
    ];
  const problems: SizeProblem[] = [];
  const instanceClass = size.instanceClass ?? "";
  if (instanceClass.length > INSTANCE_CLASS_MAX_LENGTH)
    problems.push({
      field: "instanceClass",
      message: `The instance class has ${instanceClass.length} characters. The most is ${INSTANCE_CLASS_MAX_LENGTH}.`,
    });
  else if (instanceClass !== "" && !INSTANCE_CLASS_PATTERN.test(instanceClass))
    problems.push({
      field: "instanceClass",
      message:
        "The instance class has only lowercase letters, digits, dots, and hyphens, and starts and ends with a letter or a digit.",
    });
  const { requests, limits } = size.resources ?? {};
  const values: Partial<Record<SizeField, unknown>> = {
    cpuRequest: requests?.cpu,
    memoryRequest: requests?.memory,
    cpuLimit: limits?.cpu,
    memoryLimit: limits?.memory,
  };
  const amounts: Partial<Record<SizeField, ExactQuantity>> = {};
  for (const [field, name] of AMOUNTS) {
    const value = values[field];
    if (value === undefined) continue;
    const amount = exactQuantity(value);
    if (amount === undefined)
      problems.push({
        field,
        message: `The ${name} ${String(value)} is not an amount, such as 500m, 2, or 4Gi.`,
      });
    else if (signOf(amount) < 0)
      problems.push({
        field,
        message: `The ${name} ${String(value)} is less than 0.`,
      });
    else amounts[field] = amount;
  }
  const below = (limit: SizeField, request: SizeField, name: string) => {
    const l = amounts[limit];
    const r = amounts[request];
    if (l !== undefined && r !== undefined && compareQuantities(l, r) < 0)
      problems.push({
        field: limit,
        message: `The ${name} limit ${String(values[limit])} is less than the ${name} request ${String(values[request])}.`,
      });
  };
  below("cpuLimit", "cpuRequest", "CPU");
  below("memoryLimit", "memoryRequest", "memory");
  return problems;
}

/**
 * overridesProblems returns the problems of overrides, the size values that
 * a claim gives a built-in database server, by the rules of the
 * DatabaseServer schema and of the built-in: the problems of
 * overrides.size, instances that are not a whole number from 1 to
 * MAX_INSTANCES, a storage size that is not a Kubernetes quantity, and
 * retentionDays outside 1 to MAX_RETENTION_DAYS. A value that is not of the
 * type of its field is a problem of that field too.
 */
export function overridesProblems(overrides: unknown): SizeProblem[] {
  if (!isRecord(overrides)) return [];
  const problems: SizeProblem[] = [];
  if (isRecord(overrides.size))
    problems.push(...sizeProblems(overrides.size as SizeOffer["size"]));
  const { instances, storageSize, retentionDays } = overrides;
  if (
    instances !== undefined &&
    !(isWhole(instances) && instances >= 1 && instances <= MAX_INSTANCES)
  )
    problems.push({
      field: "instances",
      message: `The number of instances is a whole number from 1 to ${MAX_INSTANCES}.`,
    });
  if (storageSize !== undefined && exactQuantity(storageSize) === undefined)
    problems.push({
      field: "storageSize",
      message: `The storage size ${String(storageSize)} is not an amount, such as 20Gi.`,
    });
  if (
    retentionDays !== undefined &&
    !(
      isWhole(retentionDays) &&
      retentionDays >= 1 &&
      retentionDays <= MAX_RETENTION_DAYS
    )
  )
    problems.push({
      field: "retentionDays",
      message: `The retention is a whole number of days from 1 to ${MAX_RETENTION_DAYS}.`,
    });
  return problems;
}

function isWhole(value: unknown): value is number {
  return typeof value === "number" && Number.isInteger(value);
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
