import { describe, expect, it } from "vitest";
import type { PluginRequest } from "@/generated/crds/pluginrequest";
import type { PluginSection } from "@/generated/crds/pluginsection";
import { slotFields, slotOf } from "./slots";

const section = (name: string, slot?: PluginSection["spec"]["slot"]) =>
  ({
    metadata: { name },
    spec: {
      appliesTo: ["CamundaManagementClusterClaim"],
      label: name,
      selection: "One",
      slot,
    },
  }) as PluginSection;

describe("slotOf", () => {
  it("returns the slot of a section and undefined for a section without one", () => {
    expect(slotOf(section("access", "externalAccess"))).toBe("externalAccess");
    expect(slotOf(section("monitoring"))).toBeUndefined();
  });
});

describe("slotFields", () => {
  it("fills the four database references of a plane from the managementDatabases slot", () => {
    const got = slotFields(
      "CamundaManagementClusterClaim",
      [section("management-databases", "managementDatabases")],
      [{ section: "management-databases", registration: "postgres" }],
      [],
    );

    expect(got).toEqual({
      value: [
        "spec.hub.databaseConfigRef",
        "spec.identity.databaseConfigRef",
        "spec.identityProvider.keycloak.databaseConfigRef",
        "spec.webModeler.databaseConfigRef",
      ].map((path) => ({
        kind: "CamundaManagementCluster",
        path,
        section: "management-databases",
      })),
    });
  });

  it("fills spec.storage of a cluster whole from the object of the storage output", () => {
    const storage = (value: string) =>
      slotFields(
        "CamundaClusterClaim",
        [section("secondary-storage", "secondaryStorage")],
        [{ section: "secondary-storage", registration: "existing-search" }],
        [
          {
            metadata: { name: "orders-secondary-storage", generation: 1 },
            spec: {
              section: "secondary-storage",
              registration: "existing-search",
            },
            status: {
              outputs: { storage: value },
              conditions: [
                {
                  type: "OutputsReady",
                  status: "True",
                  observedGeneration: 1,
                },
              ],
            },
          } as unknown as PluginRequest,
        ],
      );

    expect(storage('{"search":"orders-es"}')).toEqual({
      value: [
        {
          kind: "CamundaCluster",
          path: "spec.storage",
          section: "secondary-storage",
          value: { search: "orders-es" },
        },
      ],
    });
    expect(storage("orders-es")).toEqual({
      error:
        'output storage of section "secondary-storage": the value is not JSON',
    });
    expect(storage('{"search":7}')).toEqual({
      error:
        'output storage of section "secondary-storage": the search value is not a name',
    });
  });

  it("fills nothing of a cluster claim from a slot of a plane", () => {
    expect(
      slotFields(
        "CamundaClusterClaim",
        [section("management-databases", "managementDatabases")],
        [{ section: "management-databases", registration: "postgres" }],
        [],
      ),
    ).toEqual({ value: [] });
  });
});
