import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ada, carl } from "../../../test/fakes/people";
import { releaseNamespaceRefusals } from "./release-namespace";
import type { Change } from "./types";

beforeEach(() => vi.stubEnv("FLEET_NAMESPACE", "camunda-system"));
afterEach(() => vi.unstubAllEnvs());

const claim = (namespace: string) => ({
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaClusterClaim",
  metadata: { name: "orders", namespace },
});
const namespace = (name: string) => ({
  apiVersion: "v1",
  kind: "Namespace",
  metadata: { name },
});
const change = (part: Partial<Change>): Change => ({
  intent: "Change orders",
  apply: [],
  ...part,
});

describe("releaseNamespaceRefusals", () => {
  it.each<[string, Partial<Change>]>([
    ["an object", { apply: [claim("camunda-system")] }],
    [
      "a delete",
      {
        delete: [
          {
            apiVersion: "fleet.camunda.io/v1alpha1",
            kind: "CamundaClusterClaim",
            namespace: "camunda-system",
            name: "orders",
          },
        ],
      },
    ],
    ["the Namespace itself", { apply: [namespace("camunda-system")] }],
  ])("refuses a cluster manager %s in the release namespace", (_, part) => {
    const errors = releaseNamespaceRefusals(carl, change(part));
    expect(errors).toEqual([
      expect.objectContaining({
        code: "Forbidden",
        message:
          "Only an admin can change objects in the namespace camunda-system of the fleet manager.",
      }),
    ]);
    expect(errors[0].ref?.kind).toBe((part.apply ?? part.delete)![0].kind);
  });

  it("names only the objects of the release namespace", () => {
    const errors = releaseNamespaceRefusals(
      carl,
      change({ apply: [claim("team-a"), claim("camunda-system")] }),
    );
    expect(errors.map((e) => e.ref?.namespace)).toEqual(["camunda-system"]);
  });

  it("lets a cluster manager change another namespace", () => {
    expect(
      releaseNamespaceRefusals(
        carl,
        change({ apply: [namespace("team-a"), claim("team-a")] }),
      ),
    ).toEqual([]);
  });

  it("lets an admin change the release namespace", () => {
    expect(
      releaseNamespaceRefusals(
        ada,
        change({ apply: [claim("camunda-system")] }),
      ),
    ).toEqual([]);
  });
});
