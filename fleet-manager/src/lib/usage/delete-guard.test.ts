import type { V1Namespace } from "@kubernetes/client-node";
import { describe, expect, it } from "vitest";
import { platformFixtures } from "@/components/setup/platform/fixtures";
import { presetFixtures } from "@/components/setup/presets/fixtures";
import { releaseFixtures } from "@/components/setup/releases/fixtures";
import type { Environment } from "@/generated/crds/environment";
import {
  deleteRefusalText,
  managementReleaseDeleteBlock,
  type ManagementReleaseUsers,
  ENVIRONMENT_IN_USE_TEXT,
  environmentDeleteBlock,
  PLATFORM_IN_USE_TEXT,
  pendingDeleteBlock,
  platformDeleteBlock,
  presetDeleteChecks,
  RELEASE_DELETE_KINDS,
  RELEASE_IN_USE_TEXT,
  releaseDeleteBlock,
} from "./delete-guard";
import type { PresetUsageSources } from "./presets";

const PRESET_IN_USE =
  "Delete is possible when no cluster or claim uses the preset.";

function presetSources(): PresetUsageSources {
  const sources = presetFixtures();
  return {
    ...sources,
    environments: sources.environments as unknown as Environment[],
  };
}

describe("deleteRefusalText", () => {
  it("names each user after the reason", () => {
    expect(
      deleteRefusalText({
        reason: "Delete is possible when nothing uses it.",
        users: ["CamundaCluster team-a/orders", "Environment production"],
      }),
    ).toBe(
      "Delete is possible when nothing uses it. Used by CamundaCluster team-a/orders, Environment production.",
    );
  });

  it("gives only the reason when no user blocks the delete", () => {
    expect(
      deleteRefusalText({
        reason: "Delete is possible when the fleet manager can read Namespace.",
        users: [],
      }),
    ).toBe("Delete is possible when the fleet manager can read Namespace.");
  });
});

describe("presetDeleteChecks", () => {
  it("does not block a preset that nothing uses and no environment allows", () => {
    const check = presetDeleteChecks(presetSources(), [])(
      "CamundaClusterPreset",
      "spare",
    );
    expect(check).toEqual({ users: [], allowed: [], unread: [] });
  });

  it("blocks a preset in use and names its users and the environments that allow it", () => {
    const check = presetDeleteChecks(presetSources(), [])(
      "CamundaClusterPreset",
      "medium",
    );
    expect(check.block).toEqual({
      reason: PRESET_IN_USE,
      users: [
        "CamundaCluster team-orders/orders",
        "CamundaClusterClaim team-orders/orders",
        "Environment production",
      ],
    });
  });

  it("blocks a preset that only an environment allows", () => {
    const sources = presetSources();
    sources.clusters = [];
    sources.clusterClaims = [];
    const check = presetDeleteChecks(sources, [])(
      "CamundaClusterPreset",
      "medium",
    );
    expect(check.block).toEqual({
      reason: "Delete is possible when no environment allows the preset.",
      users: ["Environment production"],
    });
  });

  it("blocks an unused preset while a list that can name it is not read, and names only those lists", () => {
    const check = presetDeleteChecks(presetSources(), [
      "PluginRequest",
      "CamundaClusterClaim",
    ])("CamundaClusterPreset", "spare");
    expect(check.unread).toEqual(["CamundaClusterClaim"]);
    expect(check.block).toEqual({
      reason:
        "Delete is possible when the fleet manager can read CamundaClusterClaim.",
      users: [],
    });
  });

  it("does not block a preset for a list that cannot name it", () => {
    const check = presetDeleteChecks(presetSources(), ["PluginRequest"])(
      "CamundaClusterPreset",
      "spare",
    );
    expect(check.block).toBeUndefined();
  });

  it("blocks an unused preset while a list that can name it is not current", () => {
    const check = presetDeleteChecks(
      presetSources(),
      [],
      ["CamundaCluster"],
    )("CamundaClusterPreset", "spare");
    expect(check.block).toEqual({
      reason:
        "Delete is possible when the fleet manager has the current lists.",
      users: [],
    });
  });

  it("names no user while a list that can name the preset is not current", () => {
    const check = presetDeleteChecks(
      presetSources(),
      [],
      ["CamundaCluster"],
    )("CamundaClusterPreset", "medium");
    expect(check.block).toEqual({
      reason:
        "Delete is possible when the fleet manager has the current lists.",
      users: [],
    });
  });
});

describe("releaseDeleteBlock", () => {
  it("does not block a release that nothing uses and no environment allows", () => {
    expect(
      releaseDeleteBlock("camunda-8-9-1", releaseFixtures(), []),
    ).toBeUndefined();
  });

  it("blocks a release in use and names its users and environments once", () => {
    expect(releaseDeleteBlock("camunda-8-9-0", releaseFixtures(), [])).toEqual({
      reason: RELEASE_IN_USE_TEXT,
      users: [
        "CamundaCluster team-orders/orders",
        "SearchServer team-orders/orders-search",
        "CamundaClusterClaim team-orders/orders",
        "Environment production",
        "Environment staging",
      ],
    });
  });

  it("blocks a release that a SearchServer names, with the search server in the reason", () => {
    const sources = releaseFixtures();
    sources.searchServers = [
      {
        apiVersion: "core.camunda.io/v1",
        kind: "SearchServer",
        metadata: { namespace: "team-a", name: "orders-search" },
        spec: { releaseRef: "camunda-8-9-1" },
      } as (typeof sources.searchServers)[number],
    ];
    expect(releaseDeleteBlock("camunda-8-9-1", sources, [])).toEqual({
      reason:
        "Delete is possible when no cluster, search server, database server, or claim names this release and no environment allows it.",
      users: ["SearchServer team-a/orders-search"],
    });
    expect(RELEASE_IN_USE_TEXT).toBe(
      "Delete is possible when no cluster, search server, database server, or claim names this release and no environment allows it.",
    );
  });

  it("needs the SearchServer list to delete a release", () => {
    expect(RELEASE_DELETE_KINDS).toContain("SearchServer");
  });

  it("blocks a release that only a claim names", () => {
    expect(
      releaseDeleteBlock("camunda-8-10-0", releaseFixtures(), [])?.users,
    ).toEqual(["CamundaClusterClaim team-new/billing"]);
  });

  it("blocks a release that only an environment allows", () => {
    expect(
      releaseDeleteBlock("camunda-8-8-5", releaseFixtures(), [])?.users,
    ).toEqual(["Environment staging"]);
  });

  it("blocks a release that an environment has as its default only", () => {
    const sources = releaseFixtures();
    sources.environments[0].spec.releases = { default: "camunda-8-9-1" };
    expect(releaseDeleteBlock("camunda-8-9-1", sources, [])?.users).toEqual([
      "Environment production",
    ]);
  });

  it("blocks an unused release while a list is not read, and names the list", () => {
    expect(
      releaseDeleteBlock("camunda-8-9-1", releaseFixtures(), ["Namespace"]),
    ).toEqual({
      reason: "Delete is possible when the fleet manager can read Namespace.",
      users: [],
    });
  });
});

describe("environmentDeleteBlock", () => {
  const namespace = (name: string, environment?: string): V1Namespace => ({
    metadata: {
      name,
      ...(environment && {
        labels: { "fleet.camunda.io/environment": environment },
      }),
    },
  });
  const namespaces = [
    namespace("team-b", "staging"),
    namespace("team-a", "staging"),
    namespace("tools"),
  ];

  it("names each namespace that carries the label of the environment", () => {
    expect(environmentDeleteBlock("staging", namespaces, [])).toEqual({
      reason: ENVIRONMENT_IN_USE_TEXT,
      users: ["Namespace team-a", "Namespace team-b"],
    });
  });

  it("allows the delete when no namespace carries the label", () => {
    expect(
      environmentDeleteBlock("production", namespaces, []),
    ).toBeUndefined();
  });

  it("blocks the delete while the namespaces are not read", () => {
    expect(environmentDeleteBlock("production", [], ["Namespace"])).toEqual({
      reason: "Delete is possible when the fleet manager can read Namespace.",
      users: [],
    });
  });

  it("does not wait for a list that cannot hold a member", () => {
    expect(
      environmentDeleteBlock("production", namespaces, ["CamundaCluster"]),
    ).toBeUndefined();
  });
});

describe("pendingDeleteBlock", () => {
  it("blocks a delete that waits with the text of the current lists", () => {
    expect(pendingDeleteBlock(true)).toEqual({
      reason:
        "Delete is possible when the fleet manager has the current lists.",
      users: [],
    });
    expect(pendingDeleteBlock(false)).toBeUndefined();
  });
});

describe("platformDeleteBlock", () => {
  it("does not block a config that nothing uses", () => {
    expect(
      platformDeleteBlock("basic-lab", platformFixtures(), []),
    ).toBeUndefined();
  });

  it("blocks a config in use and names each user and the environment whose default it is", () => {
    const block = platformDeleteBlock("oidc-prod", platformFixtures(), []);
    expect(block?.reason).toBe(PLATFORM_IN_USE_TEXT);
    expect(block?.users.map((u) => u.split(" ")[0])).toEqual([
      "CamundaCluster",
      "CamundaManagementCluster",
      "CamundaClusterClaim",
      "Environment",
    ]);
    expect(block?.users).toContain("Environment production");
  });

  it("blocks a config that only an environment has as its default", () => {
    expect(
      platformDeleteBlock("broken", platformFixtures(), [])?.users,
    ).toEqual(["Environment staging"]);
  });

  it("blocks a config that only a management plane claim names", () => {
    const sources = platformFixtures();
    sources.planeClaims = [
      {
        apiVersion: "fleet.camunda.io/v1alpha1",
        kind: "CamundaManagementClusterClaim",
        metadata: { namespace: "platform", name: "lab" },
        spec: { platformConfigRef: "basic-lab" },
      } as (typeof sources.planeClaims)[number],
    ];
    expect(platformDeleteBlock("basic-lab", sources, [])?.users).toEqual([
      "CamundaManagementClusterClaim platform/lab",
    ]);
  });

  it("blocks an unused config while a kind that can use it is not read, and names only those kinds", () => {
    expect(
      platformDeleteBlock("basic-lab", platformFixtures(), [
        "CamundaRelease",
        "CamundaManagementClusterClaim",
      ]),
    ).toEqual({
      reason:
        "Delete is possible when the fleet manager can read CamundaManagementClusterClaim.",
      users: [],
    });
  });

  it("does not block a config for a kind that cannot use it", () => {
    expect(
      platformDeleteBlock("basic-lab", platformFixtures(), ["CamundaRelease"]),
    ).toBeUndefined();
  });
});

describe("managementReleaseDeleteBlock", () => {
  const metadata = { name: "east", namespace: "prod" };
  const user = { metadata, spec: { releaseRef: "stable" } };
  const blank = {
    planes: [],
    claims: [],
    databaseServers: [],
    environments: [],
    namespaces: [],
  };

  it.each([
    [{ planes: [user] }, "CamundaManagementCluster prod/east"],
    [{ claims: [user] }, "CamundaManagementClusterClaim prod/east"],
    [
      {
        databaseServers: [
          { metadata, spec: { managementReleaseRef: "stable" } },
        ],
      },
      "DatabaseServer prod/east",
    ],
    [
      {
        environments: [
          {
            metadata: { name: "live" },
            spec: { managementReleases: { allowed: ["stable"] } },
          },
        ],
      },
      "Environment live",
    ],
    [
      {
        environments: [
          {
            metadata: { name: "live" },
            spec: { managementReleases: { default: "stable" } },
          },
        ],
      },
      "Environment live",
    ],
  ] as const)(
    "blocks deletion when one source names the release (%j)",
    (data, expected) => {
      expect(
        managementReleaseDeleteBlock(
          "stable",
          { ...blank, ...data } as ManagementReleaseUsers,
          [],
        )?.users,
      ).toEqual([expected]);
    },
  );
  it("counts a pending claim with no explicit release in its namespace default", () => {
    const data = {
      ...blank,
      claims: [{ metadata, spec: {} }],
      namespaces: [
        {
          metadata: {
            name: "prod",
            labels: { "fleet.camunda.io/environment": "live" },
          },
        },
      ],
      environments: [
        {
          metadata: { name: "live" },
          spec: {
            managementReleases: { allowed: ["stable"], default: "stable" },
          },
        },
      ],
    } as ManagementReleaseUsers;
    expect(managementReleaseDeleteBlock("stable", data, [])?.users).toEqual([
      "CamundaManagementClusterClaim prod/east",
      "Environment live",
    ]);
  });
  it("keeps an unused name while lists are missing", () => {
    expect(
      managementReleaseDeleteBlock("stable", blank, ["DatabaseServer"])?.reason,
    ).toContain("DatabaseServer");
  });
  it("ignores references to the cluster release of the same name", () => {
    const data = {
      ...blank,
      databaseServers: [user],
      environments: [
        {
          metadata: { name: "test" },
          spec: { releases: { allowed: ["stable"], default: "stable" } },
        },
      ],
    } as ManagementReleaseUsers;
    expect(managementReleaseDeleteBlock("stable", data, [])).toBeUndefined();
  });
});
