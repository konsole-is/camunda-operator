// This module runs in the browser and on the server, so it imports nothing.

const QUANTITY =
  /^([+-]?)(\d+(?:\.\d*)?|\.\d+)(?:[eE]([+-]?\d{1,2})|(Ki|Mi|Gi|Ti|Pi|Ei|n|u|m|k|M|G|T|P|E))?$/;

const DECIMAL: Record<string, number> = {
  n: -9,
  u: -6,
  m: -3,
  k: 3,
  M: 6,
  G: 9,
  T: 12,
  P: 15,
  E: 18,
};

const BINARY: Record<string, number> = {
  Ki: 10,
  Mi: 20,
  Gi: 30,
  Ti: 40,
  Pi: 50,
  Ei: 60,
};

/**
 * ExactQuantity is a Kubernetes quantity as digits * 10^ten * 2^two, with
 * no rounding.
 */
export type ExactQuantity = { digits: bigint; ten: number; two: number };

/**
 * exactQuantity returns the exact value of a Kubernetes quantity, such as
 * "700m", "0.7", "1e3", or "4Gi", or undefined when value is not a quantity.
 * A number counts as its decimal text. An exponent of more than two digits
 * is not a quantity here, because its exact value does not fit in memory.
 */
export function exactQuantity(value: unknown): ExactQuantity | undefined {
  const text =
    typeof value === "number" && Number.isFinite(value) ? String(value) : value;
  if (typeof text !== "string") return undefined;
  const match = QUANTITY.exec(text);
  if (!match) return undefined;
  const [, sign, number, exponent, suffix] = match;
  const [whole, fraction = ""] = number.split(".");
  const digits = BigInt(`${sign === "-" ? "-" : ""}${whole || "0"}${fraction}`);
  const ten =
    -fraction.length +
    (exponent !== undefined ? Number(exponent) : (DECIMAL[suffix] ?? 0));
  return { digits, ten, two: BINARY[suffix] ?? 0 };
}

/** compareQuantities returns -1, 0, or 1 as a is less than, equal to, or more than b. */
export function compareQuantities(a: ExactQuantity, b: ExactQuantity): number {
  const ten = Math.min(a.ten, b.ten);
  const scaled = (q: ExactQuantity) =>
    q.digits * 10n ** BigInt(q.ten - ten) * 2n ** BigInt(q.two);
  const x = scaled(a);
  const y = scaled(b);
  return x < y ? -1 : x > y ? 1 : 0;
}

/** signOf returns -1, 0, or 1 as q is negative, zero, or positive. */
export function signOf(q: ExactQuantity): number {
  return q.digits < 0n ? -1 : q.digits > 0n ? 1 : 0;
}
