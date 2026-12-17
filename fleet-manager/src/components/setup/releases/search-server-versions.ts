import type { CamundaReleaseSpec } from "@/generated/crds/camundarelease";
import {
  LOWEST_SEARCH_FLOORS,
  SEARCH_FLOORS,
  type SearchFloor,
} from "@/generated/versionfloors";
import { parseVersion } from "@/lib/policy";

/** SearchEngine is a search engine that spec.searchServer.versions holds a version for. */
export type SearchEngine = NonNullable<
  NonNullable<CamundaReleaseSpec["searchServer"]>["versions"]
>[number]["engine"];

/** searchServerVersion returns the version of the entry of engine in spec.searchServer.versions, or undefined without one. */
export function searchServerVersion(
  spec: CamundaReleaseSpec,
  engine: SearchEngine,
): string | undefined {
  return spec.searchServer?.versions?.find((v) => v.engine === engine)?.version;
}

/**
 * withSearchServerVersion returns a copy of spec whose entry of engine in
 * spec.searchServer.versions has version. It adds the entry when spec has
 * none, and keeps an entry with an empty version, which specOf drops.
 */
export function withSearchServerVersion(
  spec: CamundaReleaseSpec,
  engine: SearchEngine,
  version: string,
): CamundaReleaseSpec {
  const versions = spec.searchServer?.versions ?? [];
  const next = versions.some((v) => v.engine === engine)
    ? versions.map((v) => (v.engine === engine ? { ...v, version } : v))
    : [...versions, { engine, version }];
  return {
    ...spec,
    searchServer: { ...spec.searchServer, versions: next },
  };
}

// The grammar that semver.StrictNewVersion of github.com/Masterminds/semver/v3
// accepts: major.minor.patch without a leading zero, an optional prerelease,
// and optional build metadata. It also refuses a version longer than
// MAX_VERSION_LENGTH and a number above MAX_UINT64.
const STRICT_VERSION =
  /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-(?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*)(?:\.(?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*))*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$/;
const MAX_VERSION_LENGTH = 256;
const MAX_UINT64 = 2n ** 64n - 1n;

/** MinorFloor is the floor of a search engine for one Camunda minor, such as "8.10". */
export type MinorFloor = { minor: string; floor: SearchFloor };

/**
 * floorOf returns the floor of engine for the Camunda minor of
 * camundaVersion. It returns undefined for a version that is not x.y.z and
 * for a minor that the operator does not support.
 */
export function floorOf(
  engine: SearchEngine,
  camundaVersion: string,
): MinorFloor | undefined {
  const parsed = parseVersion(camundaVersion);
  if (!parsed) return undefined;
  const minor = `${parsed[0]}.${parsed[1]}`;
  const floor = SEARCH_FLOORS[engine]?.[minor];
  return floor && { minor, floor };
}

/** lowestFloor returns the lowest floor of engine of all supported Camunda minors, or undefined for an engine without floors. */
export function lowestFloor(engine: SearchEngine): SearchFloor | undefined {
  return LOWEST_SEARCH_FLOORS[engine];
}

/**
 * allowsFloor reports whether a server version such as "9.4.10" meets floor,
 * as ESFloor.AllowsVersion of the operator decides it. Only the major and
 * the minor count, so a prerelease such as "9.4.0-rc.1" or a build such as
 * "9.4.0+build.5" meets the floor that "9.4.0" meets. A version that is not
 * strict semantic versioning, such as "9.4" or "9.04.0", does not meet it.
 * Each major before 8 is below the floor, and each major after 9 meets it.
 */
export function allowsFloor(floor: SearchFloor, version: string): boolean {
  if (version.length > MAX_VERSION_LENGTH) return false;
  const match = STRICT_VERSION.exec(version);
  if (!match) return false;
  const [major, minor, patch] = match.slice(1, 4).map(BigInt);
  if (major > MAX_UINT64 || minor > MAX_UINT64 || patch > MAX_UINT64)
    return false;
  if (major < 8n) return false;
  if (major === 8n) return minor >= BigInt(floor.major8Minor);
  if (major === 9n) return minor >= BigInt(floor.major9Minor);
  return true;
}
