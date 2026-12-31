import { describe, expect, it } from "vitest";
import type { CamundaCluster } from "@/generated/crds/camundacluster";
import type { CamundaManagementCluster } from "@/generated/crds/camundamanagementcluster";
import type { CamundaRelease } from "@/generated/crds/camundarelease";
import { platformFixtures } from "./fixtures";
import {
  platformRows,
  unreadMinorKinds,
  unreadUserKinds,
  userMinors,
  usersOf,
} from "./model";
import type { PlatformSources } from "./sources";

function cluster(name: string, spec: object, status?: object) {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaCluster",
    metadata: { namespace: "team-x", name },
    spec: { platformConfigRef: "lab", ...spec },
    ...(status && { status }),
  } as unknown as CamundaCluster;
}

function plane(name: string, spec: object) {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaManagementCluster",
    metadata: { namespace: "platform", name },
    spec: { platformConfigRef: "lab", ...spec },
  } as unknown as CamundaManagementCluster;
}

function minorsOf(sources: PlatformSources, name = "lab") {
  return userMinors(usersOf(name, sources), sources);
}

describe("platformRows", () => {
  it("gives the name, the auth method, the user count, and Ready of each config, sorted by name", () => {
    const rows = platformRows(platformFixtures());

    expect(
      rows.map((r) => [r.name, r.method, r.users, r.ready?.reason]),
    ).toEqual([
      ["basic-lab", "basic", 0, "Healthy"],
      ["broken", "basic", 1, "MissingSecret"],
      ["oidc-prod", "oidc", 4, "Healthy"],
    ]);
  });

  it("gives no user count while a kind that can use a config cannot be read", () => {
    const rows = platformRows({
      ...platformFixtures(),
      errors: [{ kind: "Environment", message: "forbidden" }],
    });

    expect(rows.map((r) => r.users)).toEqual([undefined, undefined, undefined]);
  });

  it("gives no user count while a kind that can use a config has no snapshot", () => {
    const rows = platformRows({
      ...platformFixtures(),
      stale: ["CamundaManagementClusterClaim"],
    });

    expect(rows.map((r) => r.users)).toEqual([undefined, undefined, undefined]);
  });

  it("counts the users while only a kind that cannot use a config is not read", () => {
    const rows = platformRows({
      ...platformFixtures(),
      errors: [{ kind: "CamundaRelease", message: "forbidden" }],
      stale: ["Namespace", "CamundaPlatformConfig"],
    });

    expect(rows.map((r) => r.users)).toEqual([0, 1, 4]);
  });
});

describe("unreadMinorKinds", () => {
  const reads = {
    errors: [
      { kind: "CamundaRelease", message: "forbidden" },
      { kind: "CamundaClusterClaim", message: "forbidden" },
      { kind: "CamundaManagementCluster", message: "forbidden" },
    ],
    stale: ["CamundaRelease", "CamundaClusterPreset", "Environment"],
  };
  const noUsers = {
    clusters: [],
    planes: [],
    clusterClaims: [],
    planeClaims: [],
    environments: [],
  };

  it("gives each kind that feeds the minors of the users and is failed or stale, once", () => {
    expect(
      unreadMinorKinds(reads, { ...noUsers, clusters: [cluster("a", {})] }),
    ).toEqual([
      "CamundaRelease",
      "CamundaManagementCluster",
      "CamundaClusterPreset",
    ]);
  });

  it("reports an unread management release when a plane needs it to resolve versions", () => {
    const users = {
      ...noUsers,
      planes: [plane("hub", { releaseRef: "shared" })],
    };
    const stale = ["CamundaManagementRelease"];
    expect(unreadMinorKinds({ stale }, users)).toEqual(stale);
    expect(unreadMinorKinds({ stale }, noUsers)).toEqual([]);
  });

  it("leaves out the presets and releases when no cluster uses the config", () => {
    expect(
      unreadMinorKinds(reads, { ...noUsers, planes: [plane("p", {})] }),
    ).toEqual(["CamundaManagementCluster"]);
  });
});

describe("unreadUserKinds", () => {
  it("gives each kind that can use a config and is failed or stale, once", () => {
    expect(
      unreadUserKinds({
        errors: [
          { kind: "CamundaClusterClaim", message: "forbidden" },
          { kind: "CamundaRelease", message: "forbidden" },
        ],
        stale: ["CamundaClusterClaim", "Environment", "Namespace"],
      }),
    ).toEqual(["CamundaClusterClaim", "Environment"]);
  });
});

describe("userMinors", () => {
  it("takes the reported version of a cluster", () => {
    expect(minorsOf(platformFixtures(), "oidc-prod")).toEqual(["8.9"]);
  });

  it("takes the merged version of a cluster that reports none", () => {
    const release = {
      apiVersion: "core.camunda.io/v1",
      kind: "CamundaRelease",
      metadata: { name: "next" },
      spec: { version: "8.10.0" },
    } as unknown as CamundaRelease;
    const sources: PlatformSources = {
      ...platformFixtures(),
      clusters: [cluster("fresh", { releaseRef: "next" })],
      releases: [release],
    };

    expect(minorsOf(sources)).toEqual(["8.10"]);
  });

  it("uses the applied plane versions, or the release and inline versions before the first apply", () => {
    const hub = plane("hub", { releaseRef: "shared", identity: {}, hub: {} });
    const sources: PlatformSources = {
      ...platformFixtures(),
      planes: [hub],
      managementReleases: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "CamundaManagementRelease",
          metadata: { name: "shared" },
          spec: {
            identity: { version: "8.10.1" },
            hub: { version: "8.10.2" },
            keycloak: { version: "26.6.4" },
            console: { version: "8.9.133" },
          },
        },
      ],
    };
    expect(minorsOf(sources)).toEqual(["8.10"]);
    hub.spec.identity.version = "8.11.0";
    expect(minorsOf(sources)).toEqual(["8.10", "8.11"]);
    hub.status = { versions: { identity: "8.10.1", hub: "8.10.2" } };
    expect(minorsOf(sources)).toEqual(["8.10"]);
  });

  it("takes the Identity, Console, and Web Modeler minors of a management plane", () => {
    const sources: PlatformSources = {
      ...platformFixtures(),
      planes: [
        plane("main", {
          identity: { version: "8.9.14" },
          console: { version: "8.10.133" },
          webModeler: { version: "8.11.15" },
        }),
      ],
    };

    expect(minorsOf(sources)).toEqual(["8.9", "8.10", "8.11"]);
  });

  it("dedupes the minors and sorts them by number", () => {
    const sources: PlatformSources = {
      ...platformFixtures(),
      clusters: [
        cluster("a", {}, { management: { version: "8.10.1" } }),
        cluster("b", {}, { management: { version: "8.9.3" } }),
        cluster("c", {}, { management: { version: "8.10.4" } }),
      ],
    };

    expect(minorsOf(sources)).toEqual(["8.9", "8.10"]);
  });
});
