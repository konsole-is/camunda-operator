"use client";

import type { ValidationError } from "@/lib/schema";
import { classState, type ServerClass } from "@/lib/serverclass/state";
import type { EnvironmentDraft } from "./draft";
import {
  EditorSection,
  NameChecklist,
  SelectField,
} from "@/components/setup/form-parts";
import type { EnvironmentSources } from "./sources";

type Spec = EnvironmentDraft["spec"];

const namesOf = (objects: readonly { metadata?: { name?: string } }[]) =>
  objects.map((o) => o.metadata?.name ?? "");

/**
 * ReferencesSection edits the platform config, the two preset lists, the
 * database server classes, the search server classes, the allowed releases,
 * and the default release.
 * A name of the spec that no object has shows "Not found", and a class that
 * no controller accepted shows its state. The default release offers the checked
 * releases, and keeps a default that is no longer checked so that its error
 * shows.
 */
export function ReferencesSection({
  spec,
  sources,
  errors,
  onSpec,
}: {
  spec: Spec;
  sources: EnvironmentSources;
  errors: readonly ValidationError[];
  onSpec: (spec: Spec) => void;
}) {
  const configs = namesOf(sources.platformConfigs);
  const config = spec.platformConfigRef ?? "";
  const allowed = spec.releases?.allowed ?? [];
  const defaultRelease = spec.releases?.default ?? "";
  const presets = (key: keyof NonNullable<Spec["presets"]>, list: string[]) =>
    onSpec({ ...spec, presets: { ...spec.presets, [key]: list } });
  const releases = (next: NonNullable<Spec["releases"]>) =>
    onSpec({ ...spec, releases: { ...spec.releases, ...next } });
  return (
    <>
      <EditorSection title="Platform config">
        <SelectField
          label="Platform config"
          value={config}
          options={[
            ["", "None"],
            ...[...new Set([...configs, ...(config ? [config] : [])])].map(
              (name) =>
                [
                  name,
                  configs.includes(name) ? name : `${name} (not found)`,
                ] as const,
            ),
          ]}
          onChange={(platformConfigRef) =>
            onSpec({ ...spec, platformConfigRef })
          }
        />
        <p className="max-w-2xl text-sm text-muted">
          A claim of the environment that names no platform config gets this
          one.
        </p>
      </EditorSection>
      <EditorSection title="Presets">
        <NameChecklist
          legend="Cluster presets"
          available={namesOf(sources.clusterPresets)}
          selected={spec.presets?.camundaCluster ?? []}
          empty="No cluster preset exists."
          noneText="No cluster preset is allowed, so a cluster claim can use none."
          onChange={(list) => presets("camundaCluster", list)}
        />
        <NameChecklist
          legend="Elasticsearch presets"
          available={namesOf(sources.elasticsearchPresets)}
          selected={spec.presets?.elasticsearchCluster ?? []}
          empty="No Elasticsearch preset exists."
          noneText="No Elasticsearch preset is allowed, so the built-in Elasticsearch of a new claim can use none."
          onChange={(list) => presets("elasticsearchCluster", list)}
        />
      </EditorSection>
      <EditorSection title="Database server classes">
        <NameChecklist
          legend="Database server classes"
          available={namesOf(sources.databaseServerClasses)}
          selected={spec.databaseServerClasses ?? []}
          empty="No database server class exists."
          noneText="No class is allowed, so the built-in PostgreSQL of a new claim can use none."
          notes={classNotes(sources.databaseServerClasses)}
          onChange={(list) => onSpec({ ...spec, databaseServerClasses: list })}
        />
      </EditorSection>
      <EditorSection title="Search server classes">
        <NameChecklist
          legend="Search server classes"
          available={namesOf(sources.searchServerClasses)}
          selected={spec.searchServerClasses ?? []}
          empty="No search server class exists."
          noneText="No class is allowed, so the built-in search server of a new claim can use none."
          notes={classNotes(sources.searchServerClasses)}
          onChange={(list) => onSpec({ ...spec, searchServerClasses: list })}
        />
      </EditorSection>
      <EditorSection title="Releases">
        <NameChecklist
          legend="Allowed releases"
          available={namesOf(sources.releases)}
          selected={allowed}
          empty="No release exists."
          noneText="No release is allowed, so a claim can use none."
          error={
            errors.find((e) => e.path === "spec.releases.allowed")?.message
          }
          onChange={(list) => releases({ allowed: list })}
        />
        <SelectField
          label="Default release"
          value={defaultRelease}
          error={
            errors.find((e) => e.path === "spec.releases.default")?.message
          }
          options={[
            ["", "No default"],
            ...[
              ...new Set([
                ...allowed,
                ...(defaultRelease ? [defaultRelease] : []),
              ]),
            ].map((name) => [name, name] as const),
          ]}
          onChange={(value) => releases({ default: value })}
        />
        <p className="max-w-2xl text-sm text-muted">
          A claim that names no release gets the default release.
        </p>
      </EditorSection>
    </>
  );
}

// classNotes gives each class that is not accepted its state.
function classNotes(classes: readonly ServerClass[]): Record<string, string> {
  return Object.fromEntries(
    classes.flatMap((cls) => {
      const state = classState(cls);
      return state.accepted ? [] : [[cls.metadata.name ?? "", state.text]];
    }),
  );
}
