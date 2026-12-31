import { describe, expect, it } from "vitest";
import { managementFixtures } from "./fixtures";
import { planMove, rolloutRows, versionChanges } from "./rollout";
import { effectsOf } from "./draft";
import type { ManagementData } from "./model";

function row(data: ManagementData) {
  return rolloutRows(data.releases[1], data)[0];
}

describe("management rollout", () => {
  it("warns about the Identity 8.9 realm limit in release edits and rollout reviews", () => {
    const data = managementFixtures();
    const spec = data.releases[1].spec;
    spec.identity.version = "8.9.16";
    spec.keycloak = { version: "26.7.0" };
    delete spec.hub;
    delete data.planes[0].spec.hub;
    expect(versionChanges(row(data)).join(" ")).toMatch(
      /cannot create its realm/,
    );
    expect(effectsOf({ name: "unused", spec }, data).join(" ")).toMatch(
      /cannot create its realm/,
    );
  });

  it("gives downgrade instructions for direct planes and returns to 8.9", () => {
    const data = managementFixtures();
    const spec = data.releases[0].spec;
    const effects = () => effectsOf({ name: "stable", spec }, data).join(" ");
    data.planes[0].metadata.ownerReferences = [];
    data.planes[0].metadata.labels = {};
    spec.identity.version = "8.10.6";
    expect(effects()).toContain("camunda.io/allow-version-downgrade");
    expect(effects()).not.toContain("Rollout tab");
    spec.identity.version = "8.9.14";
    expect(effects()).toMatch(/manual recovery/i);
    expect(effects()).not.toContain("Rollout tab");
  });

  it("moves only claims and preserves their settings and resource versions", () => {
    const data = managementFixtures(["east", "west"]);
    const rows = rolloutRows(data.releases[1], data);
    const change = planMove(rows, false)!;
    expect(change.apply.map((o) => o.kind)).toEqual([
      "CamundaManagementClusterClaim",
      "CamundaManagementClusterClaim",
    ]);
    expect(change.apply[0]).toMatchObject({
      metadata: {
        namespace: "prod",
        name: "east",
        labels: { team: "ops" },
        annotations: { "example.org/change": "retained" },
      },
      spec: { ...data.claims[0].spec, releaseRef: "next" },
    });
    expect(change.preconditions).toMatchObject({
      "CamundaManagementClusterClaim/prod/east": "2",
      "CamundaManagementClusterClaim/prod/west": "2",
      "CamundaManagementRelease//next": "1",
    });
    expect(data.claims[0].spec.releaseRef).toBe("stable");
  });
  it("uses the hosting namespace rather than a served environment", () => {
    const data = managementFixtures();
    data.environments.push({
      ...data.environments[0],
      metadata: { name: "test" },
    });
    data.environments[0].spec = {
      managementReleases: { allowed: ["stable"] },
      releases: { allowed: ["next"] },
    };
    expect(row(data).reason).toMatch(/live/);
    expect(planMove([row(data)], false)).toBeUndefined();
  });
  it("warns before saving a release below a partially applied version", () => {
    const data = managementFixtures();
    const status = data.planes[0].status!;
    status.downgrade = { sequence: 0, observed: { hub: "8.10.10" } };
    Object.assign(status.conditions![0], {
      status: "False",
      reason: "Progressing",
    });
    const effects = effectsOf(
      { name: "stable", spec: data.releases[0].spec },
      data,
    ).join(" ");
    expect(effects).toContain("Hub 8.10.10 → 8.10.9");
    expect(effects).toContain("Confirm a downgrade of Hub");
  });

  it("uses the inline version for an unmanaged plane and cannot write to it", () => {
    const data = managementFixtures();
    delete data.planes[0].metadata.ownerReferences;
    delete data.planes[0].metadata.labels;
    data.planes[0].spec.identity.version = "8.10.6";
    expect(row(data)).toMatchObject({
      reason: expect.stringMatching(/outside/),
      target: { identity: "8.10.6" },
      inline: ["identity"],
    });
    expect(planMove([row(data)], true)).toBeUndefined();
  });
  it("refuses if the owner UID differs from the claim of the same name", () => {
    const data = managementFixtures();
    data.claims[0].metadata.uid = "new";
    expect(row(data).reason).toMatch(/owner|control/);
  });
  it("blocks missing claims, missing version history and stale lists", () => {
    const data = managementFixtures();
    expect(row({ ...data, claims: [] }).reason).toMatch(/claim/i);
    expect(
      rolloutRows(data.releases[1], { ...data, stale: ["DatabaseServer"] })[0]
        .reason,
    ).toMatch(/DatabaseServer/);
    delete data.planes[0].status!.versions;
    expect(row(data).reason).toMatch(/version/i);
  });
  it("blocks an ongoing Hub migration and a plane waiting for the backup", () => {
    const data = managementFixtures();
    data.planes[0].status!.hub!.migration = "Migrating";
    expect(row(data).reason).toMatch(/migration/);
    data.planes[0].status!.hub!.migration = "Quiesced";
    expect(row(data).reason).toMatch(/migration/);
  });
  it("keeps a built-in server on its running major and waits for database changes", () => {
    const data = managementFixtures();
    data.releases[1].spec.databaseServer = { version: "18" };
    expect(row(data).reason).toMatch(/PostgreSQL 17/);
    delete data.releases[1].spec.databaseServer;
    expect(row(data).reason).toMatch(/PostgreSQL/);
    data.releases[1].spec.databaseServer = { version: "17" };
    data.databaseServers[0].spec.managementReleaseRef = "other";
    expect(row(data).reason).toMatch(/database/i);
    data.databaseServers = [];
    expect(row(data).reason).toMatch(/database/i);
  });
  it.each([
    ["18", "VersionChangeRefused"],
    ["13", "UnsupportedVersion"],
  ])(
    "can recover from PostgreSQL %s only on the running major",
    (version, reason) => {
      const data = managementFixtures();
      data.releases[0].spec.databaseServer = { version };
      const claim = data.claims[0].status!.conditions!;
      Object.assign(claim[0], { status: "False", reason: "BackingNotReady" });
      claim.push({ ...claim[1], type: "ManagementClusterReady" });
      Object.assign(data.requests[0].status!.conditions![0], {
        status: "False",
        reason: "BackingNotReady",
      });
      const server = data.databaseServers[0].status!.conditions![0];
      Object.assign(server, { status: "False", reason });
      expect(row(data).action).toBe("move");
      data.releases[1].spec.databaseServer = { version: "18" };
      expect(row(data).action).toBeUndefined();
      data.releases[1].spec.databaseServer = { version: "17" };
      server.reason = "Progressing";
      expect(row(data).action).toBeUndefined();
      server.reason = reason;
      claim[0].reason = "ReconcileError";
      expect(row(data).action).toBeUndefined();
    },
  );

  it("ignores PostgreSQL and Keycloak with external providers and runs 8.9 apps", () => {
    const data = managementFixtures();
    const plane = data.planes[0];
    const claim = data.claims[0];
    const apps = {
      identity: {},
      identityProvider: { oidc: {} },
      console: {},
      webModeler: {},
    };
    plane.spec = { releaseRef: "stable", ...apps } as typeof plane.spec;
    plane.status!.versions = {
      identity: "8.9.9",
      console: "8.9.130",
      webModeler: "8.9.14",
    };
    claim.spec = {
      ...claim.spec,
      management: apps,
      plugins: [
        {
          registration: "existing-database-configs",
          section: "management-database",
        },
      ],
    } as typeof claim.spec;
    data.requests[0].spec.registration = "existing-database-configs";
    data.databaseServers = [];
    data.releases[1].spec = {
      identity: { version: "8.9.16" },
      webModeler: { version: "8.9.16" },
      console: { version: "8.9.133" },
    };
    expect(row(data).action).toBe("move");
    data.releases[1].spec.identity.version = "8.10.7";
    expect(row(data).reason).toMatch(/Console|Web Modeler/);
  });
  it("rejects a return to 8.9 and an incompatible app or Keycloak version", () => {
    const data = managementFixtures();
    const target = data.releases[1].spec;
    target.identity.version = "8.9.16";
    expect(row(data).reason).toMatch(/8.9/);
    target.identity.version = "8.10.8";
    delete target.hub;
    expect(row(data).reason).toMatch(/Hub/);
    target.hub = { version: "8.10.8" };
    target.keycloak = { version: "27.0.0" };
    expect(row(data).reason).toMatch(/Keycloak/);
  });
  it("confirms all lowered apps together for only one plane and binds approval to all target versions", () => {
    const data = managementFixtures(["east", "west"]);
    data.releases[1].spec.keycloak = { version: "26.6.1" };
    data.releases[1].spec.hub = { version: "8.10.8" };
    data.planes[0].status!.downgrade = { sequence: 5 };
    const rows = rolloutRows(data.releases[1], data);
    expect(rows[0].action).toBe("downgrade");
    expect(planMove(rows, true)).toBeUndefined();
    expect(planMove([rows[0]], false)).toBeUndefined();
    expect(planMove([rows[0]], true)?.apply[0]?.spec).toMatchObject({
      allowVersionDowngrade: {
        planeUID: "plane-east",
        sequence: 6,
        versions: { identity: "8.10.8", keycloak: "26.6.1", hub: "8.10.8" },
      },
    });
  });
  it("rejects a stale refusal after the release returns to the applied version", () => {
    const data = managementFixtures();
    const plane = data.planes[0];
    Object.assign(plane.status!.conditions![0], {
      status: "False",
      reason: "VersionDowngradeRefused",
    });
    const rows = rolloutRows(data.releases[0], data);
    expect(planMove(rows, true)).toBeUndefined();
    expect(rows[0].action).toBeUndefined();
  });

  it("offers a confirmation on the current release after an in-place downgrade refusal", () => {
    const data = managementFixtures();
    data.releases[0].spec.hub = { version: "8.10.7" };
    const ready = data.planes[0].status!.conditions![0];
    ready.reason = "VersionDowngradeRefused";
    ready.status = "False";
    delete data.claims[0].spec.releaseRef;
    const change = planMove(rolloutRows(data.releases[0], data), true);
    expect(change?.apply[0].spec).toMatchObject({
      allowVersionDowngrade: { sequence: 1, versions: { hub: "8.10.7" } },
    });
    expect(change?.apply[0].spec).not.toHaveProperty("releaseRef");
  });
});

it("waits for complete claim and source data", () => {
  const data = managementFixtures();
  const next = data.releases[1];
  expect(rolloutRows(next, { ...data, releases: [next] })[0].reason).toMatch(
    /source/i,
  );
  data.claims[0].spec.plugins = [];
  expect(row(data).reason).toMatch(/database/i);
});

it("does not move the release while the claim and plane disagree or the database is changing", () => {
  const data = managementFixtures();
  data.claims[0].spec.management = {
    ...data.claims[0].spec.management,
    hub: undefined,
  };
  expect(row(data).reason).toMatch(/layout/i);
  data.claims[0].spec.management.hub = data.planes[0].spec.hub;
  data.requests[0].metadata.generation = 3;
  data.requests[0].status!.observedGeneration = 2;
  expect(row(data).reason).toMatch(/database/i);
});

it("does not offer a second confirmation before the operator sees the first", () => {
  const data = managementFixtures();
  data.releases[1].spec.hub = { version: "8.10.8" };
  data.claims[0].spec.allowVersionDowngrade = {
    planeUID: "plane-east",
    sequence: 1,
    versions: { identity: "8.10.8", keycloak: "26.6.4", hub: "8.10.8" },
  };
  expect(row(data).reason).toMatch(/confirmation/i);
});

it("accepts a current database condition without a summary generation but rejects missing or conflicting evidence", () => {
  const data = managementFixtures();
  const status = data.requests[0].status!;
  const ready = status.conditions![0];
  delete status.observedGeneration;
  expect(row(data).action).toBe("move");

  delete ready.observedGeneration;
  expect(row(data).reason).toMatch(/database request/i);
  ready.observedGeneration = 2;
  status.observedGeneration = 1;
  expect(row(data).reason).toMatch(/database request/i);
  ready.observedGeneration = 1;
  status.observedGeneration = 2;
  expect(row(data).reason).toMatch(/database request/i);
});

it("uses the selected database slot even when a different section is named management-database", () => {
  const data = managementFixtures();
  const selected = data.claims[0].spec.plugins![0];
  selected.section = "plane-storage";
  selected.registration = "custom-database";
  Object.assign(data.requests[0].spec, selected);
  const section = structuredClone(data.sections[0]);
  section.metadata.name = selected.section;
  data.sections = [...data.sections, section];
  expect(row(data).action).toBe("move");
  data.sections = [data.sections[0]];
  expect(row(data).reason).toMatch(/database selection/i);
});

it("rejects a pending or failed external database request", () => {
  const data = managementFixtures();
  data.claims[0].spec.plugins![0].registration = "existing-database-configs";
  data.requests[0].spec.registration = "existing-database-configs";
  data.requests[0].status!.conditions![0].status = "False";
  expect(row(data).reason).toMatch(/database/i);
  data.requests = [];
  expect(row(data).reason).toMatch(/database/i);
});
it("blocks a policy refusal on the current claim", () => {
  const data = managementFixtures();
  Object.assign(data.claims[0].status!.conditions![0], {
    reason: "NotAllowed",
    status: "False",
  });
  expect(row(data).reason).toMatch(/claim/i);
});
it.each(["planes", "databaseServers"] as const)(
  "waits for the latest %s generation",
  (kind) => {
    const data = managementFixtures();
    data[kind][0].metadata.generation = 2;
    expect(row(data).action).not.toBe("move");
  },
);

it("never confirms a return to 8.9 after a partially applied upgrade", () => {
  const data = managementFixtures();
  const plane = data.planes[0];
  delete plane.spec.hub;
  delete data.claims[0].spec.management.hub;
  plane.status!.versions!.identity = "8.9.16";
  Object.assign(plane.status!.conditions![0], {
    reason: "VersionDowngradeRefused",
    status: "False",
  });
  data.releases[0].spec.identity.version = "8.9.16";
  const refused = () => rolloutRows(data.releases[0], data)[0];
  expect(refused().action).toBeUndefined();
  plane.status!.downgrade = { sequence: 0, observed: { identity: "8.10.7" } };
  expect(refused().reason).toMatch(/return to 8.9/i);
});
