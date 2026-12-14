import { describe, expect, it } from "vitest";
import type { CamundaCluster } from "@/generated/crds/camundacluster";
import {
  type PresetUsageSources,
  presetResources,
  presetUsage,
  presetUsers,
} from "./presets";

function cluster(namespace: string, name: string, presetRef?: string) {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaCluster",
    metadata: { namespace, name },
    spec: { ...(presetRef && { presetRef }) },
  } as CamundaCluster;
}

describe("presetUsage", () => {
  it("lists the clusters of each preset by their presetRef, sorted", () => {
    expect(
      presetUsage([
        cluster("team-b", "billing", "small"),
        cluster("team-a", "orders", "small"),
        cluster("team-a", "search"),
      ]),
    ).toEqual(new Map([["small", ["team-a/orders", "team-b/billing"]]]));
  });

  it("gives no entry without clusters", () => {
    expect(presetUsage([])).toEqual(new Map());
  });
});

const named = <S>(namespace: string, name: string, spec: S) => ({
  metadata: { namespace, name },
  spec,
});

const sources: PresetUsageSources = {
  clusters: [named("team-a", "orders", { presetRef: "medium" })],
  clusterClaims: [
    named("team-b", "billing", { presetRef: "large" }),
    named("team-a", "orders", {
      presetRef: "medium",
      plugins: [
        {
          section: "storage",
          registration: "search-store",
          parameters: { preset: "small" },
        },
      ],
    }),
    named("team-d", "twice", { presetRef: "medium" }),
  ],
  environments: [],
};

describe("presetResources", () => {
  it("lists the resources of the preset kind whose presetRef names the preset", () => {
    expect(presetResources("CamundaClusterPreset", "medium", sources)).toEqual([
      { kind: "CamundaCluster", namespace: "team-a", name: "orders" },
    ]);
  });

  it("ignores a claim with the same presetRef", () => {
    expect(presetResources("CamundaClusterPreset", "large", sources)).toEqual(
      [],
    );
  });

  it("matches nothing for an empty name", () => {
    expect(
      presetResources("CamundaClusterPreset", "", {
        ...sources,
        clusters: [named("team-a", "bare", { presetRef: "" })],
      }),
    ).toEqual([]);
  });
});

describe("presetUsers", () => {
  it("counts a cluster claim that names a cluster preset before its cluster exists", () => {
    expect(presetUsers("CamundaClusterPreset", "large", sources)).toEqual([
      { kind: "CamundaClusterClaim", namespace: "team-b", name: "billing" },
    ]);
  });

  it("lists the resources first, then the claims", () => {
    expect(presetUsers("CamundaClusterPreset", "medium", sources)).toEqual([
      { kind: "CamundaCluster", namespace: "team-a", name: "orders" },
      { kind: "CamundaClusterClaim", namespace: "team-a", name: "orders" },
      { kind: "CamundaClusterClaim", namespace: "team-d", name: "twice" },
    ]);
  });

  it("does not count a selection that names the preset in a parameter", () => {
    expect(presetUsers("CamundaClusterPreset", "small", sources)).toEqual([]);
  });

  it("matches nothing for an empty name", () => {
    expect(
      presetUsers("CamundaClusterPreset", "", {
        ...sources,
        clusterClaims: [named("team-a", "bare", { presetRef: "" })],
      }),
    ).toEqual([]);
  });
});
