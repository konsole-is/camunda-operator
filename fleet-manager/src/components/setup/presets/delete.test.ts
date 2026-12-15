import { describe, expect, it } from "vitest";
import { presetDeleteChange } from "./delete";
import { presetFixtures } from "./fixtures";

const sources = presetFixtures();
const [medium, spare] = sources.clusterPresets;

describe("presetDeleteChange", () => {
  it("deletes each preset with its resourceVersion and UID", () => {
    expect(presetDeleteChange([spare, medium])).toEqual({
      intent: "Delete 2 presets",
      apply: [],
      delete: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "CamundaClusterPreset",
          name: "spare",
        },
        {
          apiVersion: "core.camunda.io/v1",
          kind: "CamundaClusterPreset",
          name: "medium",
        },
      ],
      preconditions: {
        "CamundaClusterPreset//spare": "11",
        "CamundaClusterPreset//medium": "10",
      },
      uids: {
        "CamundaClusterPreset//spare": "uid-spare",
        "CamundaClusterPreset//medium": "uid-medium",
      },
    });
  });

  it("names one preset in the intent", () => {
    expect(presetDeleteChange([spare]).intent).toBe("Delete the preset spare");
  });
});
