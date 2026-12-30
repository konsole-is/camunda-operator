import { beforeEach, describe, expect, it, vi } from "vitest";
import { ada, carl } from "../../../test/fakes/people";
import type { Change, KubeObject, ObjectRef } from "./types";

let environments: KubeObject[] = [];
vi.mock("./writer", () => ({
  readLive: async (ref: ObjectRef) =>
    environments.find(
      (e) => e.kind === ref.kind && e.metadata.name === ref.name,
    ),
}));

const { newNamespaceRefusals } = await import("./new-namespace");

const LABEL = "fleet.camunda.io/environment";
const environment = (name: string, namespaceCreation?: object): KubeObject => ({
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "Environment",
  metadata: { name },
  spec: { ...(namespaceCreation && { namespaceCreation }) },
});

beforeEach(() => {
  environments = [
    environment("staging", {
      allowed: true,
      labels: { "cost-center": "4712" },
      requiredLabelKeys: ["team", "cost-center"],
    }),
    environment("inherited", {
      allowed: true,
      requiredLabelKeys: ["constructor"],
    }),
    environment("production"),
    environment("closed", { allowed: false }),
  ];
});

const good = { [LABEL]: "staging", "cost-center": "4712", team: "payments" };
const claim = {
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaClusterClaim",
  metadata: { name: "orders", namespace: "team-a" },
};
const change = (
  labels: unknown,
  extra: object = {},
  metadata = {},
): Change => ({
  intent: "Create the cluster orders",
  apply: [
    {
      apiVersion: "v1",
      kind: "Namespace",
      metadata: {
        name: "team-a",
        ...(labels === undefined ? {} : { labels }),
        ...metadata,
      },
      ...extra,
    } as KubeObject,
    claim,
  ],
});

describe("newNamespaceRefusals", () => {
  it("lets a cluster manager create the namespace that the create flow builds", async () => {
    expect(await newNamespaceRefusals(carl, change(good))).toEqual([]);
  });

  it("names the Namespace that it refuses", async () => {
    expect(await newNamespaceRefusals(carl, change(undefined))).toEqual([
      {
        code: "Forbidden",
        message:
          "The rules of its environment do not allow the new namespace team-a. Reload the page to see the current rules.",
        ref: { apiVersion: "v1", kind: "Namespace", name: "team-a" },
      },
    ]);
  });

  it.each<[string, Change]>([
    ["with no environment", change({ team: "payments" })],
    ["with an empty environment", change({ ...good, [LABEL]: "" })],
    ["of an environment that does not exist", change({ [LABEL]: "gone" })],
    [
      "of an environment without rules for it",
      change({ [LABEL]: "production" }),
    ],
    ["of an environment that turned it off", change({ [LABEL]: "closed" })],
    ["without a fixed label", change({ [LABEL]: "staging", team: "payments" })],
    [
      "with another value of a fixed label",
      change({ ...good, "cost-center": "1" }),
    ],
    [
      "without a required label",
      change({ [LABEL]: "staging", "cost-center": "4712" }),
    ],
    [
      "without a required label that has the name of an object member",
      change({ [LABEL]: "inherited" }),
    ],
    ["with an empty required label", change({ ...good, team: "" })],
    [
      "with a label that the environment does not name",
      change({ ...good, "pod-security.kubernetes.io/enforce": "privileged" }),
    ],
    ["with a label that is not a string", change({ ...good, team: {} })],
    ["with an annotation", change(good, {}, { annotations: { a: "b" } })],
    [
      "with a finalizer in its spec",
      change(good, { spec: { finalizers: [] } }),
    ],
    ["of another apiVersion", change(good, { apiVersion: "example.com/v1" })],
  ])("refuses a cluster manager a namespace %s", async (_, refused) => {
    expect(await newNamespaceRefusals(carl, refused)).toHaveLength(1);
  });

  it("lets an admin create any namespace", async () => {
    expect(await newNamespaceRefusals(ada, change(undefined))).toEqual([]);
  });

  it("reads nothing for a change without a Namespace", async () => {
    expect(
      await newNamespaceRefusals(carl, { intent: "x", apply: [claim] }),
    ).toEqual([]);
  });
});
