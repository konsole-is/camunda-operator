import type { CamundaReleaseSpec } from "@/generated/crds/camundarelease";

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
