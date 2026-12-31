import { beforeEach, describe, expect, it, vi } from "vitest";
import { applyClaimChange } from "@/app/fleet/clusters/[namespace]/[name]/actions";
import {
  createCluster,
  previewClusterCreate,
} from "@/app/fleet/clusters/new/actions";
import {
  createPlane,
  previewPlaneCreate,
} from "@/app/fleet/planes/new/actions";
import { fakeWriter } from "../../../test/fakes/writer";
import { createChangeOf } from "./create";
import type { KubeObject } from "./types";

vi.mock("./writer", () => import("../../../test/fakes/writer"));

const metadata = { name: "orders", namespace: "team-a" };
const clusterClaim: KubeObject = {
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaClusterClaim",
  metadata,
  spec: { presetRef: "small" },
};
const planeClaim: KubeObject = {
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaManagementClusterClaim",
  metadata,
  spec: { environments: ["production"] },
};
const cluster: KubeObject = {
  apiVersion: "core.camunda.io/v1",
  kind: "CamundaCluster",
  metadata,
  spec: {},
};
const plane: KubeObject = { ...cluster, kind: "CamundaManagementCluster" };

beforeEach(() => fakeWriter.reset());

describe.each([
  {
    kind: "CamundaCluster",
    made: cluster,
    claim: clusterClaim,
    create: createCluster,
    preview: previewClusterCreate,
  },
  {
    kind: "CamundaManagementCluster",
    made: plane,
    claim: planeClaim,
    create: createPlane,
    preview: previewPlaneCreate,
  },
])(
  "a new claim with the name of a $kind",
  ({ kind, made, claim, create, preview }) => {
    const change = createChangeOf("Create orders", claim);
    const refused = {
      errors: [
        {
          code: "Stale",
          message: `The ${kind} orders exists already. Pick another name.`,
          ref: { kind, name: "orders", namespace: "team-a" },
        },
      ],
    };

    it("is refused in the write and in the preview", async () => {
      fakeWriter.objects = [made];
      expect(await create(change)).toMatchObject({ ok: false, ...refused });
      expect(await preview(change)).toMatchObject({ objects: [], ...refused });
      expect(fakeWriter.applied).toEqual([]);
      expect(fakeWriter.previewed).toEqual([]);
    });

    it("is written when the object is in another namespace", async () => {
      fakeWriter.objects = [
        { ...made, metadata: { ...metadata, namespace: "team-b" } },
      ];
      expect(await create(change)).toMatchObject({ ok: true });
    });

    it("is refused when the server cannot tell", async () => {
      fakeWriter.readError = new Error("no answer");
      expect(await create(change)).toMatchObject({
        ok: false,
        errors: [{ code: "Unavailable", message: "no answer" }],
      });
      expect(fakeWriter.applied).toEqual([]);
    });
  },
);

describe("an edit of a claim", () => {
  const edit = { intent: "Change orders", apply: [clusterClaim] };

  it("is refused when it would make the claim of a cluster without one", async () => {
    fakeWriter.objects = [cluster];
    expect(await applyClaimChange(edit)).toMatchObject({
      ok: false,
      errors: [{ code: "Stale", ref: { kind: "CamundaCluster" } }],
    });
    expect(fakeWriter.applied).toEqual([]);
  });

  it("is written when the claim exists", async () => {
    fakeWriter.objects = [clusterClaim, cluster];
    expect(await applyClaimChange(edit)).toMatchObject({ ok: true });
  });
});
