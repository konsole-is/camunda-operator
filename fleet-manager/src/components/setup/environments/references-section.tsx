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
 * ReferencesSection edits the platform config, the cluster preset list, the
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
  const presets = (key: keyof NonNullable<Spec["presets"]>, list: string[]) =>
    onSpec({ ...spec, presets: { ...spec.presets, [key]: list } });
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
      {(["releases", "managementReleases"] as const).map((field) => {
        const isPlane = field === "managementReleases";
        const label = isPlane ? "management release" : "release";
        const allowed = spec[field]?.allowed ?? [];
        const defaultRelease = spec[field]?.default ?? "";
        const update = (patch: NonNullable<Spec["releases"]>) =>
          onSpec({ ...spec, [field]: { ...spec[field], ...patch } });
        return (
          <EditorSection
            key={field}
            title={isPlane ? "Management releases" : "Releases"}
          >
            <NameChecklist
              legend={`Allowed ${label}s`}
              available={namesOf(sources[field])}
              selected={allowed}
              empty={`No ${label} exists.`}
              noneText={`No ${label} is allowed, so a claim can use none.`}
              error={
                errors.find((e) => e.path === `spec.${field}.allowed`)?.message
              }
              onChange={(list) => update({ allowed: list })}
            />
            <SelectField
              label={`Default ${label}`}
              value={defaultRelease}
              error={
                errors.find((e) => e.path === `spec.${field}.default`)?.message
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
              onChange={(value) => update({ default: value })}
            />
            <p className="max-w-2xl text-sm text-muted">
              {isPlane
                ? "A plane claim that names no release follows this default in its own namespace."
                : "A claim that names no release gets the default release."}
            </p>
          </EditorSection>
        );
      })}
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
