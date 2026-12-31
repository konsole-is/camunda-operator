import { execFile } from "node:child_process";
import { generateKeyPairSync } from "node:crypto";
import { chmod, mkdtemp, readdir, rm, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import { promisify } from "node:util";
import type { HttpClient } from "isomorphic-git";
import gitHttp from "isomorphic-git/http/node";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { parse } from "yaml";
import { LOCAL_PERSON } from "@/lib/auth/person";
import { LAST_APPLIED_ANNOTATION, REVISION_ANNOTATION } from "@/lib/labels";
import { readSecretValues } from "@/lib/secrets/values";
import {
  type BareRepository,
  serveBareRepository,
} from "../../../test/git/server";
import { ada } from "../../../test/fakes/people";
import { type GitTarget, gitWriter } from "./git";
import type {
  Change,
  KubeObject,
  ObjectRef,
  Preview,
  WriteResult,
  Writer,
} from "./types";
import { refKey, refOf } from "./writer";

vi.mock("@/lib/secrets/values", () => ({ readSecretValues: vi.fn() }));

const claim = (
  namespace: string,
  name: string,
  preset = "small",
): KubeObject => ({
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaClusterClaim",
  metadata: { name, namespace },
  spec: { presetRef: preset },
});
const environment = (name: string): KubeObject => ({
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "Environment",
  metadata: { name },
  spec: { displayName: name },
});
const namespace = (name: string): KubeObject => ({
  apiVersion: "v1",
  kind: "Namespace",
  metadata: { name },
});
const claimRef = (ns: string, name: string): ObjectRef => ({
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaClusterClaim",
  namespace: ns,
  name,
});

let repo: BareRepository;
let live: Map<string, KubeObject>;
let directPreview: ReturnType<typeof vi.fn<Writer["preview"]>>;
let directApply: ReturnType<typeof vi.fn<Writer["apply"]>>;

const direct = (): Writer => ({
  mode: "direct",
  preview: directPreview,
  apply: directApply,
});

const writerFor = (
  target: Partial<GitTarget> = {},
  http?: HttpClient,
): Writer =>
  gitWriter({
    target: {
      url: repo.url,
      branch: "",
      path: "",
      credentialsSecretRef: "",
      ...target,
    },
    direct: direct(),
    read: async (ref) => live.get(refKey(ref)),
    ...(http ? { http } : {}),
  });

// recordingFetches sends each request and adds the body of each fetch of
// objects to bodies.
const recordingFetches = (bodies: string[]): HttpClient => ({
  request: async (r) => {
    if (!r.url.endsWith("/git-upload-pack") || !r.body) {
      return gitHttp.request(r);
    }
    const chunks: Uint8Array[] = [];
    for await (const chunk of r.body) chunks.push(chunk);
    const body = Buffer.concat(chunks);
    bodies.push(body.toString("utf8"));
    // The test server fails on a streamed body, and the transport sends
    // an array body in one piece.
    return gitHttp.request({
      ...r,
      body: [body] as unknown as AsyncIterableIterator<Uint8Array>,
    });
  },
});

const ok = (result: WriteResult) => {
  if (!result.ok || result.mode !== "git") {
    throw new Error(`not a Git result: ${JSON.stringify(result)}`);
  }
  return result;
};

beforeEach(async () => {
  vi.resetAllMocks();
  process.env.FLEET_NAMESPACE = "fleet";
  live = new Map();
  directPreview = vi.fn<Writer["preview"]>(async (): Promise<Preview> => ({
    objects: [],
    errors: [],
  }));
  directApply = vi.fn<Writer["apply"]>(async () => ({
    ok: true,
    mode: "direct",
  }));
});

afterEach(async () => {
  await repo?.close();
});

// These tests start a local Git server. On a busy machine they need more
// than the default 5 s.
const slow = { timeout: 30_000 };

describe("the Git writer", slow, () => {
  it("one change is one commit with the intent as subject", async () => {
    repo = await serveBareRepository();

    const result = await writerFor().apply(
      {
        intent: "Create the claims orders and billing",
        apply: [claim("team-a", "orders"), claim("team-a", "billing")],
      },
      ada,
    );

    expect(ok(result).deleted).toEqual({});
    expect(await repo.log()).toEqual([
      "Create the claims orders and billing",
      "Initial commit",
    ]);
  });

  // headOf formats the head commit of main as git log does.
  const headOf = async (format: string) =>
    (
      await promisify(execFile)(
        "git",
        ["log", "-1", `--format=${format}`, "main"],
        { cwd: repo.dir },
      )
    ).stdout.trim();

  it("the commit names the person in one trailer, and the author stays the fleet manager", async () => {
    repo = await serveBareRepository();

    ok(
      await writerFor().apply(
        {
          intent: "Create orders\n\nChanged-by: Mallory <mallory@evil.example>",
          apply: [claim("team-a", "orders")],
        },
        ada,
      ),
    );

    expect(await headOf("%(trailers)")).toBe(
      "Changed-by: Ada Admin <ada@example.com>",
    );
    expect(await headOf("%an <%ae>")).toBe(
      "fleet-manager <fleet-manager@noreply.invalid>",
    );
  });

  it("the commit has no trailer without login", async () => {
    repo = await serveBareRepository();

    ok(
      await writerFor().apply(
        { intent: "Create orders", apply: [claim("team-a", "orders")] },
        LOCAL_PERSON,
      ),
    );

    expect(await headOf("%B")).toBe("Create orders");
  });

  it("the commit names the person also when another push landed first", async () => {
    repo = await serveBareRepository({
      beforeFirstPush: () =>
        repo.commitFromOtherClone({ "other.txt": "x" }, "Other admin"),
    });

    ok(
      await writerFor().apply(
        { intent: "Create orders", apply: [claim("team-a", "orders")] },
        ada,
      ),
    );

    expect(await headOf("%B")).toBe(
      "Create orders\n\nChanged-by: Ada Admin <ada@example.com>",
    );
  });

  it("writes each object at its contract path with the revision annotation", async () => {
    repo = await serveBareRepository();

    const result = ok(
      await writerFor({ path: "clusters/prod" }).apply(
        {
          intent: "Create",
          apply: [claim("team-a", "orders"), environment("prod")],
        },
        ada,
      ),
    );

    const claimPath = "clusters/prod/team-a/camundaclusterclaims/orders.yaml";
    const envPath = "clusters/prod/_cluster/environments/prod.yaml";
    expect(await repo.files()).toEqual(
      expect.arrayContaining([claimPath, envPath]),
    );
    const file = parse((await repo.show(claimPath))!);
    expect(file.metadata.annotations["fleet.camunda.io/revision"]).toBe(
      result.revisions["CamundaClusterClaim/team-a/orders"],
    );
    expect(file.spec).toEqual({ presetRef: "small" });
    expect(result.paths).toEqual({
      "CamundaClusterClaim/team-a/orders": claimPath,
      "Environment//prod": envPath,
    });
    expect(result.commit).toMatch(/^[0-9a-f]{40}$/);
  });

  it("a namespace and its claim land in one commit", async () => {
    repo = await serveBareRepository();

    ok(
      await writerFor().apply(
        {
          intent: "Create team-b with the claim orders",
          apply: [namespace("team-b"), claim("team-b", "orders")],
        },
        ada,
      ),
    );

    expect(await repo.log()).toHaveLength(2);
    expect(await repo.files()).toEqual(
      expect.arrayContaining([
        "_cluster/namespaces/team-b.yaml",
        "team-b/camundaclusterclaims/orders.yaml",
      ]),
    );
  });

  it("skips the dry run of an object in a namespace that the change creates, and still dry-runs the namespace", async () => {
    repo = await serveBareRepository();
    const preview = await writerFor().preview({
      intent: "Create team-b with the claim orders",
      apply: [namespace("team-b"), claim("team-b", "orders")],
    });

    expect(directPreview).toHaveBeenCalledWith(
      expect.objectContaining({ apply: [namespace("team-b")] }),
    );
    expect(preview.objects).toEqual([
      expect.objectContaining({
        ref: claimRef("team-b", "orders"),
        after: expect.objectContaining({ spec: { presetRef: "small" } }),
      }),
    ]);
  });

  it("dry-runs an object in a namespace that exists already", async () => {
    repo = await serveBareRepository();
    live.set("Namespace//team-b", namespace("team-b"));

    await writerFor().preview({
      intent: "Create",
      apply: [namespace("team-b"), claim("team-b", "orders")],
    });

    expect(directPreview).toHaveBeenCalledWith(
      expect.objectContaining({
        apply: [namespace("team-b"), claim("team-b", "orders")],
      }),
    );
  });

  it("a create of an object that exists in the cluster fails with Stale and makes no commit", async () => {
    repo = await serveBareRepository();
    live.set("CamundaClusterClaim/team-a/orders", claim("team-a", "orders"));

    const result = await writerFor().apply(
      {
        intent: "Create orders",
        apply: [claim("team-a", "orders")],
        create: ["CamundaClusterClaim/team-a/orders"],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Stale",
          message: expect.stringContaining("exists already"),
          ref: claimRef("team-a", "orders"),
        }),
      ],
    });
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("a create of an object whose file is in the repository fails with Stale, names the file, and makes no commit", async () => {
    repo = await serveBareRepository();
    await repo.commitFromOtherClone(
      {
        "team-a/camundaclusterclaims/orders.yaml":
          "kind: CamundaClusterClaim\n",
      },
      "Other admin",
    );

    const result = await writerFor().apply(
      {
        intent: "Create orders",
        apply: [claim("team-a", "orders")],
        create: ["CamundaClusterClaim/team-a/orders"],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Stale",
          message: expect.stringContaining(
            "team-a/camundaclusterclaims/orders.yaml",
          ),
          ref: claimRef("team-a", "orders"),
        }),
      ],
    });
    expect(await repo.log()).toEqual(["Other admin", "Initial commit"]);
  });

  it("a create of a new namespace and its claim makes one commit", async () => {
    repo = await serveBareRepository();

    const result = await writerFor().apply(
      {
        intent: "Create team-b with the claim orders",
        apply: [namespace("team-b"), claim("team-b", "orders")],
        create: ["Namespace//team-b", "CamundaClusterClaim/team-b/orders"],
      },
      ada,
    );

    ok(result);
    expect(await repo.log()).toEqual([
      "Create team-b with the claim orders",
      "Initial commit",
    ]);
  });

  it("skips the dry run of an ExternalSecret and commits it", async () => {
    repo = await serveBareRepository();
    const externalSecret: KubeObject = {
      apiVersion: "external-secrets.io/v1",
      kind: "ExternalSecret",
      metadata: { name: "db", namespace: "team-a" },
      spec: { refreshInterval: "1h" },
    };

    const result = await writerFor().apply(
      {
        intent: "Set the secret db",
        apply: [externalSecret],
      },
      ada,
    );

    ok(result);
    expect(directPreview).not.toHaveBeenCalled();
    expect(await repo.files()).toContain("team-a/externalsecrets/db.yaml");
  });

  it("a directOnly change goes to the direct writer and writes nothing to Git", async () => {
    repo = await serveBareRepository();
    const change: Change = {
      intent: "Back up now",
      directOnly: true,
      apply: [environment("prod")],
    };

    expect(await writerFor().apply(change, ada)).toEqual({
      ok: true,
      mode: "direct",
    });
    expect(directApply).toHaveBeenCalledWith(change, ada);
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("drops ownership from a Git preview", async () => {
    repo = await serveBareRepository();
    live.set("Environment//prod", environment("prod"));
    directPreview.mockResolvedValue({
      objects: [],
      errors: [],
      ownership: [
        {
          ref: refOf(environment("prod")),
          changed: [],
          cleared: [
            {
              path: "spec.color",
              steps: [{ field: "spec" }, { field: "color" }],
              managers: [
                {
                  name: "kubectl",
                  operation: "Apply",
                  kind: "other",
                  known: true,
                },
              ],
            },
          ],
        },
      ],
    });

    const preview = await writerFor().preview({
      intent: "Rename prod",
      apply: [environment("prod")],
      preconditions: { "Environment//prod": "1" },
    });

    expect(preview).not.toHaveProperty("ownership");
    const directOnly = await writerFor().preview({
      intent: "Rename prod",
      apply: [environment("prod")],
      preconditions: { "Environment//prod": "1" },
      directOnly: true,
    });
    expect(directOnly).not.toHaveProperty("ownership");
  });

  it("keeps the blocked objects of the direct preview for a directOnly change", async () => {
    repo = await serveBareRepository();
    const blocked = [
      {
        ref: refOf(environment("prod")),
        diff: [{ op: "added" as const, text: "spec: {}" }],
      },
    ];
    directPreview.mockResolvedValue({
      objects: [],
      errors: [{ code: "Conflict", message: 'conflict with "kubectl"' }],
      blocked,
    });

    const preview = await writerFor().preview({
      intent: "Rename prod",
      apply: [environment("prod")],
      preconditions: { "Environment//prod": "1" },
      directOnly: true,
    });

    expect(preview.blocked).toEqual(blocked);
  });

  it("refuses a take-over in the preview and in the apply, and commits nothing", async () => {
    repo = await serveBareRepository();
    const change: Change = {
      intent: "Rename prod",
      apply: [environment("prod")],
      preconditions: { "Environment//prod": "1" },
      remove: { "Environment//prod": ["spec.color"] },
    };
    const refusal = {
      code: "Invalid",
      message: "A take-over is for direct mode.",
      ref: refOf(environment("prod")),
    };

    expect(await writerFor().preview(change)).toEqual({
      objects: [],
      errors: [refusal],
    });
    expect(await writerFor().apply(change, ada)).toEqual({
      ok: false,
      errors: [refusal],
    });
    expect(directPreview).not.toHaveBeenCalled();
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("a change that the dry run refuses makes no commit and returns the API errors", async () => {
    repo = await serveBareRepository();
    const refusal = {
      code: "Invalid" as const,
      message: "releases.default must be one of releases.allowed",
    };
    directPreview.mockResolvedValue({ objects: [], errors: [refusal] });

    expect(
      await writerFor().apply(
        {
          intent: "Change",
          apply: [environment("prod")],
        },
        ada,
      ),
    ).toEqual({ ok: false, errors: [refusal] });
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("a stale precondition makes no commit and returns Stale", async () => {
    repo = await serveBareRepository();
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders"),
      metadata: { name: "orders", namespace: "team-a", resourceVersion: "8" },
    });

    const result = await writerFor().apply(
      {
        intent: "Change",
        apply: [claim("team-a", "orders", "large")],
        preconditions: { "CamundaClusterClaim/team-a/orders": "7" },
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Stale" })],
    });
    expect(await repo.log()).toEqual(["Initial commit"]);
    expect(directPreview).not.toHaveBeenCalled();
  });

  it("a second save from the same read fails with Conflict while GitOps has not applied the first", async () => {
    repo = await serveBareRepository();
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders"),
      metadata: { name: "orders", namespace: "team-a", resourceVersion: "7" },
    });
    const preconditions = { "CamundaClusterClaim/team-a/orders": "7" };
    ok(
      await writerFor().apply(
        {
          intent: "First",
          apply: [claim("team-a", "orders", "large")],
          preconditions,
        },
        ada,
      ),
    );

    const second = await writerFor().apply(
      {
        intent: "Second",
        apply: [claim("team-a", "orders", "medium")],
        preconditions,
      },
      ada,
    );

    expect(second).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Conflict",
          ref: claimRef("team-a", "orders"),
        }),
      ],
    });
    expect(await repo.log()).toEqual(["First", "Initial commit"]);
    const file = parse(
      (await repo.show("team-a/camundaclusterclaims/orders.yaml"))!,
    );
    expect(file.spec.presetRef).toBe("large");
  });

  it("while GitOps does not apply a commit, a save from a fresh read still fails with Conflict that names the way out", async () => {
    repo = await serveBareRepository();
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders"),
      metadata: { name: "orders", namespace: "team-a", resourceVersion: "7" },
    });
    ok(
      await writerFor().apply(
        {
          intent: "Never applied",
          apply: [claim("team-a", "orders", "large")],
          preconditions: { "CamundaClusterClaim/team-a/orders": "7" },
        },
        ada,
      ),
    );

    const fresh = live.get("CamundaClusterClaim/team-a/orders")!;
    const result = await writerFor().apply(
      {
        intent: "Later",
        apply: [claim("team-a", "orders", "medium")],
        preconditions: {
          "CamundaClusterClaim/team-a/orders": fresh.metadata.resourceVersion!,
        },
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Conflict",
          message: expect.stringContaining(
            "If GitOps cannot apply it, correct or revert team-a/camundaclusterclaims/orders.yaml in the repository.",
          ),
        }),
      ],
    });
    expect(await repo.log()).toEqual(["Never applied", "Initial commit"]);
  });

  // pushedThenDeleted pushes a save and a delete of the claim orders, and
  // leaves the live claim as GitOps applied the save: with the revision of
  // the pushed file, which the repository no longer holds.
  const pushedThenDeleted = async () => {
    repo = await serveBareRepository();
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders"),
      metadata: { name: "orders", namespace: "team-a", resourceVersion: "7" },
    });
    const saved = ok(
      await writerFor().apply(
        {
          intent: "Save",
          apply: [claim("team-a", "orders", "large")],
          preconditions: { "CamundaClusterClaim/team-a/orders": "7" },
        },
        ada,
      ),
    );
    const revision = saved.revisions["CamundaClusterClaim/team-a/orders"];
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders", "large"),
      metadata: {
        name: "orders",
        namespace: "team-a",
        uid: "uid-1",
        generation: 2,
        resourceVersion: "8",
        annotations: { [REVISION_ANNOTATION]: revision },
      },
    });
    ok(
      await writerFor().apply(
        {
          intent: "Delete",
          apply: [],
          delete: [claimRef("team-a", "orders")],
          uids: { "CamundaClusterClaim/team-a/orders": "uid-1" },
          generations: { "CamundaClusterClaim/team-a/orders": 2 },
        },
        ada,
      ),
    );
  };

  it("a save of an object whose pushed delete GitOps has not applied fails with Conflict and does not write the file again", async () => {
    await pushedThenDeleted();

    const result = await writerFor().apply(
      {
        intent: "Suspend",
        apply: [claim("team-a", "orders", "medium")],
        preconditions: { "CamundaClusterClaim/team-a/orders": "8" },
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Conflict",
          message: expect.stringContaining(
            "holds a delete of the CamundaClusterClaim orders that GitOps has not applied yet",
          ),
          ref: claimRef("team-a", "orders"),
        }),
      ],
    });
    expect(await repo.log()).toEqual(["Delete", "Save", "Initial commit"]);
    expect(
      await repo.show("team-a/camundaclusterclaims/orders.yaml"),
    ).toBeUndefined();
  });

  it("a second push of the delete keeps the refusal of a delete without a file", async () => {
    await pushedThenDeleted();

    const result = await writerFor().apply(
      {
        intent: "Delete again",
        apply: [],
        delete: [claimRef("team-a", "orders")],
        uids: { "CamundaClusterClaim/team-a/orders": "uid-1" },
        generations: { "CamundaClusterClaim/team-a/orders": 2 },
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Invalid",
          message: expect.stringContaining("is not in the repository"),
        }),
      ],
    });
  });

  it("the first save in Git mode of an object without the revision annotation writes its file", async () => {
    repo = await serveBareRepository();
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders"),
      metadata: { name: "orders", namespace: "team-a", resourceVersion: "7" },
    });

    ok(
      await writerFor().apply(
        {
          intent: "First save",
          apply: [claim("team-a", "orders", "large")],
          preconditions: { "CamundaClusterClaim/team-a/orders": "7" },
        },
        ada,
      ),
    );

    expect(
      await repo.show("team-a/camundaclusterclaims/orders.yaml"),
    ).toBeDefined();
  });

  it("a save from an older read fails with Stale when GitOps applies the previous save during the clone", async () => {
    repo = await serveBareRepository();
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders"),
      metadata: { name: "orders", namespace: "team-a", resourceVersion: "7" },
    });
    const preconditions = { "CamundaClusterClaim/team-a/orders": "7" };
    const first = ok(
      await writerFor().apply(
        {
          intent: "First",
          apply: [claim("team-a", "orders", "large")],
          preconditions,
        },
        ada,
      ),
    );
    let applied = false;
    const gitOpsAppliesOnClone: HttpClient = {
      request: (r) => {
        if (!applied) {
          applied = true;
          live.set("CamundaClusterClaim/team-a/orders", {
            ...claim("team-a", "orders", "large"),
            metadata: {
              name: "orders",
              namespace: "team-a",
              resourceVersion: "8",
              annotations: {
                [REVISION_ANNOTATION]:
                  first.revisions["CamundaClusterClaim/team-a/orders"],
              },
            },
          });
        }
        return gitHttp.request(r);
      },
    };

    const second = await writerFor({}, gitOpsAppliesOnClone).apply(
      {
        intent: "Second",
        apply: [claim("team-a", "orders", "medium")],
        preconditions,
      },
      ada,
    );

    expect(second).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Stale" })],
    });
    expect(await repo.log()).toEqual(["First", "Initial commit"]);
  });

  it("a save after GitOps applied the previous save commits", async () => {
    repo = await serveBareRepository();
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders"),
      metadata: { name: "orders", namespace: "team-a", resourceVersion: "7" },
    });
    const first = ok(
      await writerFor().apply(
        {
          intent: "First",
          apply: [claim("team-a", "orders", "large")],
          preconditions: { "CamundaClusterClaim/team-a/orders": "7" },
        },
        ada,
      ),
    );
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders", "large"),
      metadata: {
        name: "orders",
        namespace: "team-a",
        resourceVersion: "8",
        annotations: {
          [REVISION_ANNOTATION]:
            first.revisions["CamundaClusterClaim/team-a/orders"],
        },
      },
    });

    ok(
      await writerFor().apply(
        {
          intent: "Second",
          apply: [claim("team-a", "orders", "medium")],
          preconditions: { "CamundaClusterClaim/team-a/orders": "8" },
        },
        ada,
      ),
    );

    expect(await repo.log()).toEqual(["Second", "First", "Initial commit"]);
  });

  it("a precondition for a deleted object returns Stale", async () => {
    repo = await serveBareRepository();

    const result = await writerFor().apply(
      {
        intent: "Change",
        apply: [claim("team-a", "orders", "large")],
        preconditions: { "CamundaClusterClaim/team-a/orders": "7" },
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Stale" })],
    });
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("refuses a Secret and commits nothing", async () => {
    repo = await serveBareRepository();

    const result = await writerFor().apply(
      {
        intent: "Set",
        apply: [
          {
            apiVersion: "v1",
            kind: "Secret",
            metadata: { name: "db", namespace: "team-a" },
            stringData: { password: "pw-123" },
          },
        ],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Invalid" })],
    });
    expect(JSON.stringify(result)).not.toContain("pw-123");
    expect(await repo.log()).toEqual(["Initial commit"]);
    expect(directPreview).not.toHaveBeenCalled();
  });

  it("a delete removes the file in one commit and returns the file of the deleted object", async () => {
    repo = await serveBareRepository();
    await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    const result = ok(
      await writerFor().apply(
        {
          intent: "Delete the claim orders",
          apply: [],
          delete: [claimRef("team-a", "orders")],
        },
        ada,
      ),
    );

    expect(await repo.log()).toEqual([
      "Delete the claim orders",
      "Create",
      "Initial commit",
    ]);
    expect(await repo.files()).toEqual(["README.md"]);
    expect(result.revisions).toEqual({});
    expect(result.paths).toEqual({});
    expect(result.deleted).toEqual({
      "CamundaClusterClaim/team-a/orders":
        "team-a/camundaclusterclaims/orders.yaml",
    });
  });

  it("a delete whose UID is not the UID of the live object makes no commit and returns Stale", async () => {
    repo = await serveBareRepository();
    await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders"),
      metadata: { name: "orders", namespace: "team-a", uid: "new" },
    });

    const result = await writerFor().apply(
      {
        intent: "Delete the claim orders",
        apply: [],
        delete: [claimRef("team-a", "orders")],
        uids: { "CamundaClusterClaim/team-a/orders": "old" },
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Stale" })],
    });
    expect(await repo.log()).toEqual(["Create", "Initial commit"]);
  });

  it("a delete with a UID of an object that is gone from the cluster makes no commit and returns Stale", async () => {
    repo = await serveBareRepository();
    await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    const result = await writerFor().apply(
      {
        intent: "Delete the claim orders",
        apply: [],
        delete: [claimRef("team-a", "orders")],
        uids: { "CamundaClusterClaim/team-a/orders": "old" },
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Stale" })],
    });
    expect(await repo.log()).toEqual(["Create", "Initial commit"]);
  });

  it("a delete with the UID of the live object removes the file", async () => {
    repo = await serveBareRepository();
    await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );
    live.set("CamundaClusterClaim/team-a/orders", {
      ...claim("team-a", "orders"),
      metadata: { name: "orders", namespace: "team-a", uid: "same" },
    });

    ok(
      await writerFor().apply(
        {
          intent: "Delete the claim orders",
          apply: [],
          delete: [claimRef("team-a", "orders")],
          uids: { "CamundaClusterClaim/team-a/orders": "same" },
        },
        ada,
      ),
    );

    expect(await repo.files()).toEqual(["README.md"]);
  });

  const liveClaim = (
    generation: number,
    resourceVersion: string,
  ): KubeObject => ({
    ...claim("team-a", "orders"),
    metadata: {
      name: "orders",
      namespace: "team-a",
      uid: "same",
      generation,
      resourceVersion,
    },
  });
  const removeAt = (generation: number) => ({
    intent: "Delete the claim orders",
    apply: [],
    delete: [claimRef("team-a", "orders")],
    uids: { "CamundaClusterClaim/team-a/orders": "same" },
    generations: { "CamundaClusterClaim/team-a/orders": generation },
  });

  it("a delete with the generation of the live object removes the file, also after a status write", async () => {
    repo = await serveBareRepository();
    const created = ok(
      await writerFor().apply(
        {
          intent: "Create",
          apply: [claim("team-a", "orders")],
        },
        ada,
      ),
    );
    const applied = liveClaim(3, "99");
    applied.metadata = {
      ...applied.metadata,
      annotations: {
        [REVISION_ANNOTATION]:
          created.revisions["CamundaClusterClaim/team-a/orders"],
      },
    };
    live.set("CamundaClusterClaim/team-a/orders", applied);

    ok(await writerFor().apply(removeAt(3), ada));

    expect(await repo.files()).toEqual(["README.md"]);
  });

  it("a delete whose generation is not the generation of the live object makes no commit and returns Stale", async () => {
    repo = await serveBareRepository();
    await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );
    live.set("CamundaClusterClaim/team-a/orders", liveClaim(4, "99"));

    const result = await writerFor().apply(removeAt(3), ada);

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Stale" })],
    });
    expect(await repo.log()).toEqual(["Create", "Initial commit"]);
  });

  it("a delete makes no commit and returns Stale when the claim is made again during the clone", async () => {
    repo = await serveBareRepository();
    const created = ok(
      await writerFor().apply(
        {
          intent: "Create",
          apply: [claim("team-a", "orders")],
        },
        ada,
      ),
    );
    const annotated = (uid: string): KubeObject => {
      const object = liveClaim(3, "99");
      object.metadata = {
        ...object.metadata,
        uid,
        annotations: {
          [REVISION_ANNOTATION]:
            created.revisions["CamundaClusterClaim/team-a/orders"],
        },
      };
      return object;
    };
    live.set("CamundaClusterClaim/team-a/orders", annotated("same"));
    // GitOps makes the claim again, with the same generation and revision,
    // while the writer clones the repository.
    const replacing: HttpClient = {
      request: async (r) => {
        live.set("CamundaClusterClaim/team-a/orders", annotated("new"));
        return gitHttp.request(r);
      },
    };

    const result = await writerFor({}, replacing).apply(removeAt(3), ada);

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Stale" })],
    });
    expect(await repo.log()).toEqual(["Create", "Initial commit"]);
  });

  it("a delete with a generation fails with Conflict while GitOps has not applied a save of the claim", async () => {
    repo = await serveBareRepository();
    live.set("CamundaClusterClaim/team-a/orders", liveClaim(3, "7"));
    ok(
      await writerFor().apply(
        {
          intent: "First",
          apply: [claim("team-a", "orders", "large")],
          preconditions: { "CamundaClusterClaim/team-a/orders": "7" },
        },
        ada,
      ),
    );

    const result = await writerFor().apply(removeAt(3), ada);

    expect(result).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Conflict",
          ref: claimRef("team-a", "orders"),
        }),
      ],
    });
    expect(await repo.log()).toEqual(["First", "Initial commit"]);
  });

  it("a change that writes and deletes returns the revision of the written object and the file of the deleted one", async () => {
    repo = await serveBareRepository();
    await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    const result = ok(
      await writerFor().apply(
        {
          intent: "Replace orders with prod",
          apply: [environment("prod")],
          delete: [claimRef("team-a", "orders")],
        },
        ada,
      ),
    );

    expect(Object.keys(result.revisions)).toEqual(["Environment//prod"]);
    expect(result.paths).toEqual({
      "Environment//prod": "_cluster/environments/prod.yaml",
    });
    expect(result.deleted).toEqual({
      "CamundaClusterClaim/team-a/orders":
        "team-a/camundaclusterclaims/orders.yaml",
    });
  });

  it("an object that the change applies and deletes is only in deleted", async () => {
    repo = await serveBareRepository();
    await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    const result = ok(
      await writerFor().apply(
        {
          intent: "Apply and delete orders",
          apply: [claim("team-a", "orders")],
          delete: [claimRef("team-a", "orders")],
        },
        ada,
      ),
    );

    expect(result.revisions).toEqual({});
    expect(result.paths).toEqual({});
    expect(result.deleted).toEqual({
      "CamundaClusterClaim/team-a/orders":
        "team-a/camundaclusterclaims/orders.yaml",
    });
  });

  it("a delete of an object without a file fails and commits nothing", async () => {
    repo = await serveBareRepository();

    const result = await writerFor().apply(
      {
        intent: "Delete",
        apply: [],
        delete: [claimRef("team-a", "orders")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Invalid",
          message: expect.stringContaining(
            "team-a/camundaclusterclaims/orders.yaml",
          ),
          ref: claimRef("team-a", "orders"),
        }),
      ],
    });
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("the preview of a delete of an object without a file returns the refusal of the delete", async () => {
    repo = await serveBareRepository();

    const preview = await writerFor().preview({
      intent: "Delete",
      apply: [],
      delete: [claimRef("team-a", "orders")],
    });

    expect(preview.errors).toEqual([
      expect.objectContaining({
        code: "Invalid",
        message: expect.stringContaining(
          "team-a/camundaclusterclaims/orders.yaml is not in the repository",
        ),
        ref: claimRef("team-a", "orders"),
      }),
    ]);
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("the preview of a delete of an object with a file has no error", async () => {
    repo = await serveBareRepository();
    await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    const preview = await writerFor().preview({
      intent: "Delete",
      apply: [],
      delete: [claimRef("team-a", "orders")],
    });

    expect(preview.errors).toEqual([]);
  });

  it("the preview of a delete refuses when the clone fails, and does not report the file as there", async () => {
    repo = await serveBareRepository();
    await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    const preview = await writerFor({ branch: "release" }).preview({
      intent: "Delete",
      apply: [],
      delete: [claimRef("team-a", "orders")],
    });

    expect(preview.errors).toEqual([
      { code: "Unavailable", message: `${repo.url} has no branch release.` },
    ]);
  });

  it("a change whose files are already in the repository makes no commit", async () => {
    repo = await serveBareRepository();
    const change: Change = {
      intent: "Create",
      apply: [claim("team-a", "orders")],
    };

    const first = ok(await writerFor().apply(change, ada));
    const second = ok(await writerFor().apply(change, ada));

    expect(await repo.log()).toEqual(["Create", "Initial commit"]);
    expect(second.revisions).toEqual(first.revisions);
    expect(second.commit).toBe(first.commit);
  });

  it("after a push that another clone beat, the writer rebases once and pushes", async () => {
    repo = await serveBareRepository({
      beforeFirstPush: () =>
        repo.commitFromOtherClone({ "other.txt": "x" }, "Other admin"),
    });

    ok(
      await writerFor().apply(
        {
          intent: "Create",
          apply: [claim("team-a", "orders")],
        },
        ada,
      ),
    );

    expect(await repo.log()).toEqual([
      "Create",
      "Other admin",
      "Initial commit",
    ]);
    expect(await repo.show("other.txt")).toBe("x");
    expect(await repo.files()).toContain(
      "team-a/camundaclusterclaims/orders.yaml",
    );
  });

  it("a push that another clone beat on the same file fails with Conflict and leaves the other commit", async () => {
    repo = await serveBareRepository({
      beforeFirstPush: () =>
        repo.commitFromOtherClone(
          { "team-a/camundaclusterclaims/orders.yaml": "x" },
          "Other admin",
        ),
    });

    const result = await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Conflict",
          message: expect.stringContaining("Open the page again"),
        }),
      ],
    });
    expect(await repo.log()).toEqual(["Other admin", "Initial commit"]);
  });

  it("a push that another clone beat with the same bytes fails with Conflict and makes no empty commit", async () => {
    const file = "team-a/camundaclusterclaims/orders.yaml";
    const change: Change = {
      intent: "Create",
      apply: [claim("team-a", "orders")],
    };
    repo = await serveBareRepository();
    ok(await writerFor().apply(change, ada));
    const same = (await repo.show(file))!;
    await repo.close();
    repo = await serveBareRepository({
      beforeFirstPush: () =>
        repo.commitFromOtherClone({ [file]: same }, "Other admin"),
    });

    const result = await writerFor().apply(change, ada);

    expect(result).toEqual({
      ok: false,
      errors: [
        {
          code: "Conflict",
          message: `Someone changed ${file} in ${repo.url} since the fleet manager read it. Open the page again.`,
        },
      ],
    });
    expect(await repo.log()).toEqual(["Other admin", "Initial commit"]);
  });

  it("fetches only the head commit, and rebases once on a repository with history", async () => {
    repo = await serveBareRepository({
      beforeFirstPush: () =>
        repo.commitFromOtherClone({ "other.txt": "x" }, "Other admin"),
    });
    await repo.commitFromOtherClone({ "a.txt": "a" }, "Older commit");
    await repo.commitFromOtherClone({ "b.txt": "b" }, "Newer commit");
    const fetches: string[] = [];

    ok(
      await writerFor({}, recordingFetches(fetches)).apply(
        {
          intent: "Create",
          apply: [claim("team-a", "orders")],
        },
        ada,
      ),
    );

    expect(fetches).toHaveLength(2);
    for (const body of fetches) expect(body).toContain("deepen 1");
    expect(await repo.log()).toEqual([
      "Create",
      "Other admin",
      "Newer commit",
      "Older commit",
      "Initial commit",
    ]);
  });

  it("a push from a shallow clone that another clone beat on the same file fails with Conflict", async () => {
    repo = await serveBareRepository({
      beforeFirstPush: () =>
        repo.commitFromOtherClone(
          { "team-a/camundaclusterclaims/orders.yaml": "x" },
          "Other admin",
        ),
    });
    await repo.commitFromOtherClone({ "a.txt": "a" }, "Older commit");
    await repo.commitFromOtherClone({ "b.txt": "b" }, "Newer commit");

    const result = await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Conflict" })],
    });
    expect(await repo.show("team-a/camundaclusterclaims/orders.yaml")).toBe(
      "x",
    );
  });

  it("a push that the server refuses on a branch that did not move gives Unavailable", async () => {
    repo = await serveBareRepository();
    const hook = path.join(repo.dir, "hooks", "pre-receive");
    await writeFile(hook, "#!/bin/sh\nexit 1\n");
    await chmod(hook, 0o755);

    const result = await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        {
          code: "Unavailable",
          message: `${repo.url} refused the push to the branch main.`,
        },
      ],
    });
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("refuses a name with a path separator and writes nothing", async () => {
    repo = await serveBareRepository();

    const result = await writerFor().apply(
      {
        intent: "Set the secret",
        apply: [
          {
            apiVersion: "external-secrets.io/v1",
            kind: "ExternalSecret",
            metadata: { name: "../../../escaped", namespace: "team-a" },
          },
        ],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Invalid" })],
    });
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it.each([
    [".git", "db"],
    [".github", "db"],
    ["Team-A", "db"],
    ["team-a", "Orders DB"],
    ["team-a", ".git"],
  ])(
    "refuses an ExternalSecret in namespace %s with the name %s and writes nothing",
    async (ns, name) => {
      repo = await serveBareRepository();
      const object: KubeObject = {
        apiVersion: "external-secrets.io/v1",
        kind: "ExternalSecret",
        metadata: { name, namespace: ns },
      };

      const result = await writerFor().apply(
        {
          intent: "Set the secret",
          apply: [object],
        },
        ada,
      );

      expect(result).toEqual({
        ok: false,
        errors: [
          {
            code: "Invalid",
            message:
              "The name or the namespace of the ExternalSecret is not a valid name.",
            ref: refOf(object),
          },
        ],
      });
      expect(await repo.log()).toEqual(["Initial commit"]);
    },
  );

  it("refuses an object in a namespace that the change creates when the namespace is not a DNS-1123 label", async () => {
    repo = await serveBareRepository();

    const result = await writerFor().apply(
      {
        intent: "Create .git with the claim orders",
        apply: [namespace(".git"), claim(".git", "orders")],
      },
      ada,
    );

    expect(!result.ok && result.errors.map((e) => e.code)).toEqual([
      "Invalid",
      "Invalid",
    ]);
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  const release = (name: string, resourceVersion?: string): KubeObject => ({
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaRelease",
    metadata: { name, ...(resourceVersion ? { resourceVersion } : {}) },
    spec: { version: "8.9.0" },
  });
  const tooLong = (object: KubeObject, bytes: number) => ({
    code: "Invalid",
    message: `The name of the ${object.kind} ${object.metadata.name} is too long for a file in the Git repository. Its file name has ${bytes} bytes. The limit is 255 bytes.`,
    ref: refOf(object),
  });

  it.each([
    ["the create of a release", release("r".repeat(253)), 258, false],
    ["the create of a claim", claim("team-a", "c".repeat(251)), 256, false],
    ["the update of a release", release("u".repeat(252), "7"), 257, true],
  ])(
    "refuses %s whose file name is longer than 255 bytes in the preview and in the apply, and writes nothing",
    async (_, object, bytes, update) => {
      repo = await serveBareRepository();
      if (update) live.set(refKey(refOf(object)), object);
      const change: Change = {
        intent: "Save",
        apply: [object],
        ...(update
          ? { preconditions: { [refKey(refOf(object))]: "7" } }
          : { create: [refKey(refOf(object))] }),
      };

      const preview = await writerFor().preview(change);
      const result = await writerFor().apply(change, ada);

      expect(preview.errors).toEqual([tooLong(object, bytes)]);
      expect(result).toEqual({ ok: false, errors: [tooLong(object, bytes)] });
      expect(directPreview).not.toHaveBeenCalled();
      expect(await repo.log()).toEqual(["Initial commit"]);
    },
  );

  it("commits a release whose file name has 255 bytes", async () => {
    repo = await serveBareRepository();
    const name = "r".repeat(250);

    const result = await writerFor().apply(
      {
        intent: "Create",
        apply: [release(name)],
      },
      ada,
    );

    expect(ok(result).paths).toEqual({
      [refKey(refOf(release(name)))]: `_cluster/camundareleases/${name}.yaml`,
    });
  });

  it("a file in the repository whose name is too long for the clone is not a connection failure", async () => {
    repo = await serveBareRepository();
    // Git stores the name. Only the checkout of the clone cannot write it.
    const git = (args: string[], input?: string) =>
      new Promise<string>((resolve, reject) => {
        const child = execFile(
          "git",
          ["-C", repo.dir, ...args],
          { env: { ...process.env, GIT_CONFIG_GLOBAL: "/dev/null" } },
          (error, stdout) => (error ? reject(error) : resolve(stdout.trim())),
        );
        if (input !== undefined) child.stdin?.end(input);
      });
    const blob = await git(["hash-object", "-w", "--stdin"], "x\n");
    const tree = await git(
      ["mktree"],
      `100644 blob ${blob}\t${"f".repeat(256)}\n`,
    );
    const commit = await git([
      "-c",
      "user.name=Other admin",
      "-c",
      "user.email=other@example.com",
      "commit-tree",
      tree,
      "-p",
      "main",
      "-m",
      "Add a long file name",
    ]);
    await git(["update-ref", "refs/heads/main", commit]);

    const result = await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        {
          code: "Invalid",
          message: `A file name in ${repo.url} is too long for the file system of the fleet manager. The fleet manager committed nothing.`,
        },
      ],
    });
    expect(await repo.log()).toEqual([
      "Add a long file name",
      "Initial commit",
    ]);
  });

  it("refuses to write through a symbolic link of the repository", async () => {
    repo = await serveBareRepository();
    const outside = await mkdtemp(path.join(os.tmpdir(), "fleet-outside-"));
    await repo.linkFromOtherClone("team-a", outside, "Link team-a");

    const result = await writerFor().apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        expect.objectContaining({
          code: "Invalid",
          ref: claimRef("team-a", "orders"),
        }),
      ],
    });
    expect(await readdir(outside)).toEqual([]);
    expect(await repo.log()).toEqual(["Link team-a", "Initial commit"]);
    await rm(outside, { recursive: true, force: true });
  });

  it("forces the dry run, so a field that a GitOps tool applied does not block the save", async () => {
    repo = await serveBareRepository();

    ok(
      await writerFor().apply(
        {
          intent: "Change",
          apply: [environment("prod")],
        },
        ada,
      ),
    );

    expect(directPreview).toHaveBeenCalledWith(
      expect.objectContaining({ force: true }),
    );
  });

  it("dry-runs an object that GitOps applied as the manager of GitOps, with the live revision", async () => {
    repo = await serveBareRepository();
    const envRef = refKey({ kind: "Environment", name: "prod" });
    live.set(envRef, {
      ...environment("prod"),
      metadata: {
        name: "prod",
        annotations: { [REVISION_ANNOTATION]: "applied" },
        managedFields: [
          {
            manager: "kustomize-controller",
            operation: "Apply",
            fieldsV1: {
              "f:metadata": {
                "f:annotations": { [`f:${REVISION_ANNOTATION}`]: {} },
              },
            },
          },
        ],
      },
    });

    ok(
      await writerFor().apply(
        {
          intent: "Change",
          apply: [environment("prod")],
        },
        ada,
      ),
    );

    expect(directPreview).toHaveBeenCalledWith(
      expect.objectContaining({
        apply: [
          expect.objectContaining({
            metadata: {
              name: "prod",
              annotations: { [REVISION_ANNOTATION]: "applied" },
            },
          }),
        ],
        previewManagers: { [envRef]: "kustomize-controller" },
      }),
    );
  });

  it("dry-runs an object that GitOps applied with client-side apply as a merge patch, with the live revision", async () => {
    repo = await serveBareRepository();
    const envRef = refKey({ kind: "Environment", name: "prod" });
    live.set(envRef, {
      ...environment("prod"),
      metadata: {
        name: "prod",
        annotations: {
          [REVISION_ANNOTATION]: "applied",
          [LAST_APPLIED_ANNOTATION]: JSON.stringify(environment("prod")),
        },
      },
    });

    ok(
      await writerFor().apply(
        {
          intent: "Change",
          apply: [environment("prod")],
        },
        ada,
      ),
    );

    expect(directPreview).toHaveBeenCalledWith(
      expect.objectContaining({
        apply: [
          expect.objectContaining({
            metadata: {
              name: "prod",
              annotations: { [REVISION_ANNOTATION]: "applied" },
            },
          }),
        ],
        previewManagers: {},
        previewMergePatches: [envRef],
      }),
    );
  });

  it("dry-runs an object with a server-side-apply GitOps manager as that manager, also when it has a last applied file", async () => {
    repo = await serveBareRepository();
    const envRef = refKey({ kind: "Environment", name: "prod" });
    live.set(envRef, {
      ...environment("prod"),
      metadata: {
        name: "prod",
        annotations: {
          [REVISION_ANNOTATION]: "applied",
          [LAST_APPLIED_ANNOTATION]: JSON.stringify(environment("prod")),
        },
        managedFields: [
          {
            manager: "kustomize-controller",
            operation: "Apply",
            fieldsV1: {
              "f:metadata": {
                "f:annotations": { [`f:${REVISION_ANNOTATION}`]: {} },
              },
            },
          },
        ],
      },
    });

    ok(
      await writerFor().apply(
        {
          intent: "Change",
          apply: [environment("prod")],
        },
        ada,
      ),
    );

    expect(directPreview).toHaveBeenCalledWith(
      expect.objectContaining({
        previewManagers: { [envRef]: "kustomize-controller" },
        previewMergePatches: [],
      }),
    );
  });

  it("dry-runs a Namespace with a last applied file with server-side apply", async () => {
    repo = await serveBareRepository();
    live.set(refKey({ kind: "Namespace", name: "team" }), {
      ...namespace("team"),
      metadata: {
        name: "team",
        annotations: {
          [LAST_APPLIED_ANNOTATION]: JSON.stringify(namespace("team")),
        },
      },
    });

    ok(
      await writerFor().apply(
        {
          intent: "Change",
          apply: [namespace("team")],
        },
        ada,
      ),
    );

    expect(directPreview).toHaveBeenCalledWith(
      expect.objectContaining({
        apply: [namespace("team")],
        previewManagers: {},
        previewMergePatches: [],
      }),
    );
  });

  it("dry-runs an object that GitOps did not apply with server-side apply as the app", async () => {
    repo = await serveBareRepository();
    live.set(
      refKey({ kind: "Environment", name: "prod" }),
      environment("prod"),
    );

    ok(
      await writerFor().apply(
        {
          intent: "Change",
          apply: [environment("prod")],
        },
        ada,
      ),
    );

    expect(directPreview).toHaveBeenCalledWith(
      expect.objectContaining({
        apply: [environment("prod")],
        previewManagers: {},
      }),
    );
  });

  it("a failed read of an object makes no commit and returns the error, also when the dry run would pass", async () => {
    repo = await serveBareRepository();
    let reads = 0;
    const writer = gitWriter({
      target: { url: repo.url, branch: "", path: "", credentialsSecretRef: "" },
      direct: direct(),
      read: async () => {
        reads += 1;
        if (reads === 1) throw new Error("connection reset");
        return undefined;
      },
    });

    const result = await writer.apply(
      {
        intent: "Change",
        apply: [environment("prod")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Unavailable" })],
    });
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("a delete of an ExternalSecret skips the dry run and removes the file", async () => {
    repo = await serveBareRepository();
    const ref: ObjectRef = {
      apiVersion: "external-secrets.io/v1",
      kind: "ExternalSecret",
      namespace: "team-a",
      name: "db",
    };
    await writerFor().apply(
      {
        intent: "Set",
        apply: [
          {
            apiVersion: ref.apiVersion,
            kind: ref.kind,
            metadata: { name: "db", namespace: "team-a" },
          },
        ],
      },
      ada,
    );

    ok(
      await writerFor().apply(
        {
          intent: "Remove the secret db",
          apply: [],
          delete: [ref],
        },
        ada,
      ),
    );

    expect(directPreview).not.toHaveBeenCalled();
    expect(await repo.files()).toEqual(["README.md"]);
  });

  it("a missing branch gives Unavailable and commits nothing", async () => {
    repo = await serveBareRepository();

    const result = await writerFor({ branch: "release" }).apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        {
          code: "Unavailable",
          message: `${repo.url} has no branch release.`,
        },
      ],
    });
  });

  it("a tag in git.branch gives Unavailable and commits nothing", async () => {
    repo = await serveBareRepository();
    await promisify(execFile)("git", ["-C", repo.dir, "tag", "v1", "main"]);

    const result = await writerFor({ branch: "v1" }).apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [
        { code: "Unavailable", message: `${repo.url} has no branch v1.` },
      ],
    });
    expect(await repo.log()).toEqual(["Initial commit"]);
  });

  it("refuses a git.path that leaves the repository", async () => {
    repo = await serveBareRepository();

    const result = await writerFor({ path: "../x" }).apply(
      {
        intent: "Create",
        apply: [claim("team-a", "orders")],
      },
      ada,
    );

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Invalid", path: "git.path" })],
    });
  });
});

describe("the credentials of the Git writer", slow, () => {
  // The bare repository speaks plain HTTP. This transport sends an
  // https:// address to it over HTTP, so the writer sees an HTTPS
  // repository.
  const overHttp: HttpClient = {
    request: (r) =>
      gitHttp.request({ ...r, url: r.url.replace(/^https:/, "http:") }),
  };

  it("sends the username and token of the Secret, and the message of a refusal holds no token", async () => {
    repo = await serveBareRepository({
      auth: { username: "fleet", token: "right-token" },
    });
    const url = repo.url.replace(/^http:/, "https:");
    const change: Change = {
      intent: "Create",
      apply: [claim("team-a", "orders")],
    };

    vi.mocked(readSecretValues).mockResolvedValue({
      username: "fleet",
      token: "right-token",
    });
    ok(
      await writerFor(
        { url, credentialsSecretRef: "git-token" },
        overHttp,
      ).apply(change, ada),
    );
    expect(readSecretValues).toHaveBeenCalledWith("fleet", "git-token");

    vi.mocked(readSecretValues).mockResolvedValue({
      username: "fleet",
      token: "wrong-token",
    });
    const refused = await writerFor(
      { url, credentialsSecretRef: "git-token" },
      overHttp,
    ).apply({ ...change, apply: [claim("team-a", "billing")] }, ada);

    expect(refused).toEqual({
      ok: false,
      errors: [
        { code: "Forbidden", message: `${url} refused the credentials.` },
      ],
    });
    expect(JSON.stringify(refused)).not.toContain("wrong-token");
  });

  it("refuses to send credentials to an http:// address", async () => {
    repo = await serveBareRepository();
    const request = vi.fn<HttpClient["request"]>();
    vi.mocked(readSecretValues).mockResolvedValue({
      username: "fleet",
      token: "t",
    });

    const result = await writerFor(
      { credentialsSecretRef: "git-token" },
      { request },
    ).apply({ intent: "Create", apply: [claim("team-a", "orders")] }, ada);

    expect(result).toEqual({
      ok: false,
      errors: [expect.objectContaining({ code: "Invalid" })],
    });
    expect(request).not.toHaveBeenCalled();
    expect(readSecretValues).not.toHaveBeenCalled();
  });

  it("a Secret without the key token gives Unavailable that names the Secret and the key", async () => {
    repo = await serveBareRepository();
    vi.mocked(readSecretValues).mockResolvedValue({ username: "fleet" });

    const result = await writerFor(
      {
        url: repo.url.replace(/^http:/, "https:"),
        credentialsSecretRef: "git-token",
      },
      overHttp,
    ).apply({ intent: "Create", apply: [claim("team-a", "orders")] }, ada);

    expect(result).toEqual({
      ok: false,
      errors: [
        {
          code: "Unavailable",
          message: "The Secret git-token has no key token.",
        },
      ],
    });
  });

  describe("with GitHub App keys", () => {
    const { privateKey } = generateKeyPairSync("rsa", {
      modulusLength: 2048,
      privateKeyEncoding: { type: "pkcs1", format: "pem" },
      publicKeyEncoding: { type: "spki", format: "pem" },
    });
    // The bare repository runs on 127.0.0.1, so the App is on GitHub
    // Enterprise Server at the host of the repository.
    const appKeys = (installationId: string) => ({
      appId: "123",
      installationId,
      privateKey,
      enterpriseHost: new URL(repo.url).host,
    });
    let tokenRequests: { authorization: string }[];

    // githubFor answers as the GitHub API of the host of the bare
    // repository. Each token request gets the next of tokens. app answers
    // GET /app.
    const githubFor = (tokens: string[], app: () => Response) => {
      const api = `${new URL(repo.url).origin.replace(/^http:/, "https:")}/api/v3`;
      tokenRequests = [];
      vi.spyOn(globalThis, "fetch").mockImplementation(async (input, init) => {
        const url = String(input);
        const method = init?.method ?? "GET";
        if (method === "POST" && url.endsWith("/access_tokens")) {
          tokenRequests.push({
            authorization: new Headers(init?.headers).get("authorization")!,
          });
          return Response.json(
            {
              token: tokens.shift(),
              expires_at: new Date(Date.now() + 3_600_000).toISOString(),
            },
            { status: 201 },
          );
        }
        if (method === "GET" && url === `${api}/app`) return app();
        if (method === "GET" && url === `${api}/users/fleet-bot%5Bbot%5D`) {
          return Response.json({ id: 4242 });
        }
        throw new Error(`unexpected request ${method} ${url}`);
      });
    };
    const bot = () => Response.json({ slug: "fleet-bot" });
    const authorOf = async () =>
      (
        await promisify(execFile)(
          "git",
          ["log", "-1", "--format=%an <%ae>", "main"],
          { cwd: repo.dir },
        )
      ).stdout.trim();
    const save = (name: string) =>
      writerFor(
        {
          url: repo.url.replace(/^http:/, "https:"),
          credentialsSecretRef: "git",
        },
        overHttp,
      ).apply(
        { intent: `Create ${name}`, apply: [claim("team-a", name)] },
        ada,
      );

    afterEach(() => {
      vi.restoreAllMocks();
    });

    it("pushes with GitHub App keys and the commit shows the App bot as the author", async () => {
      repo = await serveBareRepository({
        auth: { username: "x-access-token", token: "ghs_test" },
      });
      githubFor(["ghs_test"], bot);
      vi.mocked(readSecretValues).mockResolvedValue(appKeys("901"));

      ok(await save("orders"));

      expect(await authorOf()).toBe(
        "fleet-bot[bot] <4242+fleet-bot[bot]@users.noreply.127.0.0.1>",
      );
    });

    it("a failed author lookup commits as fleet-manager and the save does not fail", async () => {
      repo = await serveBareRepository({
        auth: { username: "x-access-token", token: "ghs_test" },
      });
      githubFor(["ghs_test"], () => new Response(null, { status: 500 }));
      vi.mocked(readSecretValues).mockResolvedValue(appKeys("902"));

      ok(await save("orders"));

      expect(await authorOf()).toBe(
        "fleet-manager <fleet-manager@noreply.invalid>",
      );
    });

    it("a Secret with token keys and App keys gives Unavailable and commits nothing", async () => {
      repo = await serveBareRepository();
      const before = await repo.log();
      vi.mocked(readSecretValues).mockResolvedValue({
        username: "fleet",
        token: "t",
        ...appKeys("903"),
      });

      expect(await save("orders")).toEqual({
        ok: false,
        errors: [
          {
            code: "Unavailable",
            message:
              "The Secret git has keys for a token and keys for a GitHub App. Keep username and token, or appId, installationId, and privateKey.",
          },
        ],
      });
      expect(await repo.log()).toEqual(before);
    });

    it("a refused push with an App token drops the cached token", async () => {
      repo = await serveBareRepository({
        auth: { username: "x-access-token", token: "ghs_new" },
      });
      githubFor(["ghs_old", "ghs_new"], bot);
      vi.mocked(readSecretValues).mockResolvedValue(appKeys("904"));
      const url = repo.url.replace(/^http:/, "https:");

      const refused = await save("orders");

      expect(refused).toEqual({
        ok: false,
        errors: [
          { code: "Forbidden", message: `${url} refused the credentials.` },
        ],
      });
      const jwt = tokenRequests[0].authorization.slice("Bearer ".length);
      expect(JSON.stringify(refused)).not.toContain("ghs_old");
      expect(JSON.stringify(refused)).not.toContain(jwt);

      ok(await save("billing"));
      expect(tokenRequests).toHaveLength(2);
    });

    it("App keys for another host than enterpriseHost refuse the save before any request", async () => {
      repo = await serveBareRepository();
      const before = await repo.log();
      const fetch = vi.spyOn(globalThis, "fetch");
      vi.mocked(readSecretValues).mockResolvedValue({
        ...appKeys("905"),
        enterpriseHost: "ghe.example.com",
      });
      const url = repo.url.replace(/^http:/, "https:");

      expect(await save("orders")).toEqual({
        ok: false,
        errors: [
          {
            code: "Unavailable",
            message: `${url} is not on the host of the key enterpriseHost of the Secret git. The GitHub App keys of the Secret work only there.`,
          },
        ],
      });
      expect(fetch).not.toHaveBeenCalled();
      expect(await repo.log()).toEqual(before);
    });
  });
});

describe("management release Git writes", slow, () => {
  it.each(["preview", "apply", "retry"])(
    "refuses a release deletion on %s if Git already references it",
    async (step) => {
      const ref = {
        apiVersion: "core.camunda.io/v1",
        kind: "CamundaManagementRelease",
        name: "next",
      };
      const file = "_cluster/camundamanagementreleases/next.yaml";
      const env = "_cluster/environments/prod.yaml";
      const addReference = () =>
        repo.commitFromOtherClone(
          {
            [env]: JSON.stringify({
              apiVersion: "fleet.camunda.io/v1alpha1",
              kind: "Environment",
              metadata: { name: "prod" },
              spec: {
                managementReleases: { allowed: ["next"], default: "next" },
              },
            }),
          },
          "Select next",
        );
      repo = await serveBareRepository(
        step === "retry" ? { beforeFirstPush: addReference } : {},
      );
      const release = {
        apiVersion: ref.apiVersion,
        kind: ref.kind,
        metadata: { name: ref.name },
        spec: { identity: { version: "8.10.8" } },
      };
      await repo.commitFromOtherClone(
        { [file]: JSON.stringify(release) },
        "Add next",
      );
      if (step !== "retry") await addReference();
      live.set(refKey(ref), {
        ...release,
        metadata: { ...release.metadata, uid: "u", generation: 1 },
      });
      const change = {
        intent: "Delete next",
        apply: [],
        delete: [ref],
        uids: { [refKey(ref)]: "u" },
        generations: { [refKey(ref)]: 1 },
      };
      const result = await writerFor()[
        step === "preview" ? "preview" : "apply"
      ](change, ada);
      expect(result).toMatchObject({
        errors: [{ code: "Conflict", message: expect.stringContaining(env) }],
      });
      expect(await repo.show(file)).toBeDefined();
    },
  );

  it("keeps a manually edited management release when a delete races GitOps", async () => {
    repo = await serveBareRepository();
    const ref = {
      apiVersion: "core.camunda.io/v1",
      kind: "CamundaManagementRelease",
      name: "next",
    };
    const file = "_cluster/camundamanagementreleases/next.yaml";
    const release = {
      apiVersion: ref.apiVersion,
      kind: ref.kind,
      metadata: {
        name: ref.name,
        annotations: { [REVISION_ANNOTATION]: "same" },
      },
      spec: { identity: { version: "8.10.8" } },
    };
    live.set(refKey(ref), {
      ...release,
      metadata: { ...release.metadata, uid: "u", resourceVersion: "1" },
    });
    await repo.commitFromOtherClone(
      {
        [file]: JSON.stringify({
          ...release,
          spec: { identity: { version: "8.10.9" } },
        }),
      },
      "Edit next",
    );
    const result = await writerFor().apply(
      {
        intent: "Delete next",
        apply: [],
        delete: [ref],
        uids: { [refKey(ref)]: "u" },
        preconditions: { [refKey(ref)]: "1" },
      },
      ada,
    );
    expect(result).toMatchObject({
      ok: false,
      errors: [{ code: "Conflict", message: expect.stringContaining(file) }],
    });
    expect(await repo.log()).toEqual(["Edit next", "Initial commit"]);
  });

  it.each(["retained", "missing"])(
    "stops a rollout after a manual edit with a %s revision annotation",
    async (revision) => {
      repo = await serveBareRepository();
      const file = "_cluster/camundamanagementreleases/next.yaml";
      const release = {
        apiVersion: "core.camunda.io/v1",
        kind: "CamundaManagementRelease",
        metadata: {
          name: "next",
          annotations:
            revision === "retained" ? { [REVISION_ANNOTATION]: "same" } : {},
        },
        spec: { identity: { version: "8.10.8" } },
      };
      live.set("CamundaManagementRelease//next", {
        ...release,
        metadata: { ...release.metadata, resourceVersion: "1" },
      });
      await repo.commitFromOtherClone(
        {
          [file]: JSON.stringify({
            ...release,
            spec: { identity: { version: "8.10.9" } },
          }),
        },
        "Edit next",
      );
      const result = await writerFor().apply(
        {
          intent: "Move east",
          apply: [
            {
              apiVersion: "fleet.camunda.io/v1alpha1",
              kind: "CamundaManagementClusterClaim",
              metadata: { name: "east", namespace: "prod" },
              spec: { releaseRef: "next" },
            },
          ],
          preconditions: { "CamundaManagementRelease//next": "1" },
        },
        ada,
      );
      expect(result).toMatchObject({
        ok: false,
        errors: [{ code: "Conflict", message: expect.stringContaining(file) }],
      });
      expect(await repo.log()).toEqual(["Edit next", "Initial commit"]);
    },
  );

  it.each([true, false])(
    "guards a pending suspension (%s) and accepts API defaults on a claim",
    async (pending) => {
      repo = await serveBareRepository();
      const file = "prod/camundamanagementclusterclaims/east.yaml";
      const metadata = {
        name: "east",
        namespace: "prod",
        annotations: { [REVISION_ANNOTATION]: "same" },
      };
      const mail = {
        smtpHost: "smtp.example.com",
        fromAddress: "hub@example.com",
        credentialsSecretRef: { name: "mail" },
      };
      const claim = {
        apiVersion: "fleet.camunda.io/v1alpha1",
        kind: "CamundaManagementClusterClaim",
        metadata,
        spec: { releaseRef: "old", management: { hub: { mail } } },
      };
      const current = {
        ...claim,
        metadata: {
          ...metadata,
          resourceVersion: "2",
          labels: { team: "ops", retired: "yes" },
          annotations: { ...metadata.annotations, note: "old" },
        },
        spec: {
          ...claim.spec,
          management: {
            hub: {
              mail: {
                ...mail,
                smtpPort: 587,
                credentialsSecretRef: {
                  name: "mail",
                  usernameKey: "username",
                  passwordKey: "password",
                },
              },
            },
          },
        },
      };
      live.set("CamundaManagementClusterClaim/prod/east", current);
      live.set("CamundaManagementRelease//next", {
        apiVersion: "core.camunda.io/v1",
        kind: "CamundaManagementRelease",
        metadata: { name: "next", resourceVersion: "1" },
        spec: { identity: { version: "8.10.8" } },
      });
      const committed = pending
        ? { ...claim, spec: { ...claim.spec, suspend: true } }
        : {
            ...claim,
            metadata: {
              ...metadata,
              labels: { team: "platform" },
              annotations: { ...metadata.annotations, note: "new" },
            },
          };
      await repo.commitFromOtherClone(
        { [file]: JSON.stringify(committed) },
        "Edit east",
      );
      const result = await writerFor().apply(
        {
          intent: "Move east",
          apply: [
            { ...current, spec: { ...current.spec, releaseRef: "next" } },
          ],
          preconditions: {
            "CamundaManagementClusterClaim/prod/east": "2",
            "CamundaManagementRelease//next": "1",
          },
        },
        ada,
      );
      if (pending) {
        expect(result).toMatchObject({
          ok: false,
          errors: [
            { code: "Conflict", message: expect.stringContaining(file) },
          ],
        });
        expect(await repo.log()).toEqual(["Edit east", "Initial commit"]);
      } else {
        expect(result.ok).toBe(true);
        const moved = parse((await repo.show(file))!);
        expect(moved.metadata.labels).toEqual({ team: "platform" });
        expect(moved.metadata.annotations.note).toBe("new");
        expect(moved.spec.releaseRef).toBe("next");
      }
    },
  );

  it("stops a rollout when another writer changes the target during the push", async () => {
    const file = "_cluster/camundamanagementreleases/next.yaml";
    repo = await serveBareRepository({
      beforeFirstPush: () =>
        repo.commitFromOtherClone(
          { [file]: "spec: {identity: {version: 8.10.9}}" },
          "Edit next",
        ),
    });
    live.set("CamundaManagementRelease//next", {
      apiVersion: "core.camunda.io/v1",
      kind: "CamundaManagementRelease",
      metadata: { name: "next", resourceVersion: "1" },
      spec: { identity: { version: "8.10.8" } },
    });
    const result = await writerFor().apply(
      {
        intent: "Move east",
        apply: [
          {
            apiVersion: "fleet.camunda.io/v1alpha1",
            kind: "CamundaManagementClusterClaim",
            metadata: { name: "east", namespace: "prod" },
            spec: { releaseRef: "next" },
          },
        ],
        preconditions: { "CamundaManagementRelease//next": "1" },
      },
      ada,
    );
    expect(result).toMatchObject({
      ok: false,
      errors: [{ code: "Conflict", message: expect.stringContaining(file) }],
    });
    expect(await repo.log()).toEqual(["Edit next", "Initial commit"]);
  });

  it("writes releases into their own folder and multiple plane claims in one commit", async () => {
    repo = await serveBareRepository();
    const release = {
      apiVersion: "core.camunda.io/v1",
      kind: "CamundaManagementRelease",
      metadata: { name: "next" },
      spec: { identity: { version: "8.10.8" } },
    };
    const created = ok(
      await writerFor().apply({ intent: "Create next", apply: [release] }, ada),
    );
    expect(created.paths["CamundaManagementRelease//next"]).toBe(
      "_cluster/camundamanagementreleases/next.yaml",
    );
    const claims = ["east", "west"].map((name) => ({
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "CamundaManagementClusterClaim",
      metadata: { name, namespace: "prod" },
      spec: { releaseRef: "next" },
    }));
    for (const c of claims)
      live.set(refKey(refOf(c)), {
        ...c,
        metadata: { ...c.metadata, resourceVersion: "2" },
        spec: { releaseRef: "old" },
      });
    const move = {
      intent: "Move planes",
      apply: claims,
      preconditions: {
        "CamundaManagementClusterClaim/prod/east": "2",
        "CamundaManagementClusterClaim/prod/west": "2",
        "CamundaManagementRelease//next": "1",
      },
    };
    live.set("CamundaManagementRelease//next", {
      ...release,
      metadata: { ...release.metadata, resourceVersion: "1" },
    });
    expect(await writerFor().apply(move, ada)).toMatchObject({
      ok: false,
      errors: [{ code: "Conflict" }],
    });
    expect(await repo.log()).toEqual(["Create next", "Initial commit"]);
    live.set("CamundaManagementRelease//next", {
      ...release,
      metadata: {
        ...release.metadata,
        resourceVersion: "1",
        annotations: {
          [REVISION_ANNOTATION]:
            created.revisions["CamundaManagementRelease//next"],
        },
      },
    });
    const result = ok(await writerFor().apply(move, ada));
    expect(result.paths).toEqual({
      "CamundaManagementClusterClaim/prod/east":
        "prod/camundamanagementclusterclaims/east.yaml",
      "CamundaManagementClusterClaim/prod/west":
        "prod/camundamanagementclusterclaims/west.yaml",
    });
    expect(await repo.log()).toEqual([
      "Move planes",
      "Create next",
      "Initial commit",
    ]);
  });
  it("refuses a plane write before pushing a commit", async () => {
    repo = await serveBareRepository();
    const plane = {
      kind: "CamundaManagementCluster",
      apiVersion: "core.camunda.io/v1",
      metadata: { name: "east", namespace: "prod" },
    };
    expect(
      await writerFor().apply({ intent: "edit", apply: [plane] }, ada),
    ).toMatchObject({ ok: false, errors: [{ code: "Invalid" }] });
    expect(await repo.log()).toEqual(["Initial commit"]);
  });
});
