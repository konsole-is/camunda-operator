import { describe, expect, it } from "vitest";
import { presetFixtures } from "./fixtures";
import { PRESET_KINDS, presetKindOf, presetsOf } from "./kinds";

describe("PRESET_KINDS", () => {
  it("holds the cluster preset only", () => {
    expect(PRESET_KINDS.map((k) => k.kind)).toEqual(["CamundaClusterPreset"]);
  });

  it("has no page for a PostgreSQL or an Elasticsearch preset", () => {
    expect(presetKindOf("postgresql")).toBeUndefined();
    expect(presetKindOf("elasticsearch")).toBeUndefined();
  });
});

describe("presetsOf", () => {
  it("returns the list of sources that holds the presets of each kind", () => {
    const sources = presetFixtures();
    expect(presetsOf("CamundaClusterPreset", sources)).toBe(
      sources.clusterPresets,
    );
  });
});
