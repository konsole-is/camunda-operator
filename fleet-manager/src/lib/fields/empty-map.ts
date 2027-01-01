/**
 * EMPTY_MAP_IS_VALUE names the fields that mean something as {}. An empty
 * podAntiAffinity turns off the default rule for separate nodes.
 */
export const EMPTY_MAP_IS_VALUE: ReadonlySet<string> = new Set([
  "podAntiAffinity",
]);
