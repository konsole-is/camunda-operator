import { describe, expect, it } from "vitest";
import {
  IDENTITY_INITIAL_CLAIM_ANNOTATION,
  pathFrom,
  type Step,
} from "@/lib/fields";
import { CLAIM_LABEL } from "@/lib/labels";
import { EMPTY_MAIL } from "@/lib/planes/components";
import { mailOf } from "@/lib/planes/draft";
import {
  componentEdits,
  identityMoveEdits,
  type PlaneEdit,
} from "@/lib/planes/edits";
import {
  validatePlaneClaim,
  type PlaneClaim,
  type PlaneClaimContext,
} from "./plane";
import { openSession, resetValue, setValue, type Session } from "./session";

const managed = { metadata: { labels: { [CLAIM_LABEL]: "mgmt" } } };
const at = (...names: string[]): Step[] => names.map((field) => ({ field }));
const ADMIN = ["spec", "management", "identity", "admin"];

function planeClaim(spec: Partial<PlaneClaim["spec"]> = {}): PlaneClaim {
  return {
    apiVersion: "fleet.camunda.io/v1alpha1",
    kind: "CamundaManagementClusterClaim",
    metadata: { name: "mgmt", namespace: "mgmt-ns", resourceVersion: "1" },
    spec: {
      environments: ["production"],
      clusterSelector: {},
      management: {
        identityProvider: { keycloak: {} },
        identity: { admin: { username: "admin" } },
      },
      releaseRef: "standard",
      ...spec,
    },
  } as PlaneClaim;
}

const oidcClaim = () =>
  planeClaim({
    platformConfigRef: "sso",
    management: {
      identityProvider: { oidc: {} },
      identity: { admin: { claimName: "sub", claimValue: "42" } },
    },
  });

const asEdit = (e: PlaneEdit): [Step[], unknown] => [
  e.steps,
  "reset" in e ? undefined : e.value,
];

function changed(
  claim: PlaneClaim,
  ...edits: [Step[], unknown][]
): Session<PlaneClaim> {
  let s = openSession({ claim, resource: managed, locks: () => undefined })!;
  for (const [steps, value] of edits) {
    const result =
      value === undefined ? resetValue(s, steps) : setValue(s, steps, value);
    expect("session" in result).toBe(true);
    if ("session" in result) s = result.session;
  }
  return s;
}

const basic = {
  metadata: { name: "basic" },
  spec: { auth: { method: "basic" } },
};
const sso = {
  metadata: { name: "sso" },
  spec: {
    auth: { method: "oidc", oidc: { issuerUrl: "https://sso.example.com" } },
  },
};
const ctx = (over: Partial<PlaneClaimContext> = {}): PlaneClaimContext =>
  ({
    environment: {
      metadata: { name: "platform" },
      spec: {
        platformConfigRef: "basic",
        managementReleases: {
          allowed: ["standard", "next", "missing", "invalid", "previous"],
          default: "standard",
        },
      },
    },
    environments: [
      { metadata: { name: "production" }, spec: {} },
      { metadata: { name: "staging" }, spec: {} },
    ],
    releases: [
      {
        metadata: { name: "standard" },
        spec: {
          identity: { version: "8.9.14" },
          console: { version: "8.9.133" },
          webModeler: { version: "8.9.15" },
          keycloak: { version: "26.6.4" },
        },
      },
      {
        metadata: { name: "next" },
        spec: {
          identity: { version: "8.10.7" },
          hub: { version: "8.10.9" },
          keycloak: { version: "26.6.4" },
          databaseServer: { version: "17" },
        },
      },
      {
        metadata: { name: "invalid" },
        spec: {
          identity: { version: "8.9.14" },
          keycloak: { version: "27.0.0" },
        },
      },
      {
        metadata: { name: "previous" },
        spec: {
          identity: { version: "8.9.13" },
          keycloak: { version: "26.6.4" },
        },
      },
    ],
    databaseServers: [],
    platformConfigs: [basic, sso],
    sections: [
      { ...databaseSection, metadata: { name: "management-database" } },
    ],
    registrations: [],
    requests: [],
    registrationsRead: true,
    ...over,
  }) as PlaneClaimContext;

const accessSection = {
  metadata: { name: "access" },
  spec: {
    slot: "externalAccess",
    appliesTo: ["CamundaManagementClusterClaim"],
  },
} as unknown as PlaneClaimContext["sections"][number];
const databaseSection = {
  metadata: { name: "databases" },
  spec: {
    slot: "managementDatabases",
    appliesTo: ["CamundaManagementClusterClaim"],
  },
};

const withAccess = (claim: PlaneClaim): PlaneClaim => ({
  ...claim,
  spec: {
    ...claim.spec,
    plugins: [{ section: "access", registration: "gateway" }],
  },
});

// configsClaim names a DatabaseConfig for each app through the built-in
// registration existing-database-configs.
const configsClaim = (
  parameters: Record<string, string> = { keycloak: "kc-db", identity: "id-db" },
) =>
  planeClaim({
    plugins: [
      { section: "access", registration: "gateway" },
      {
        section: "databases",
        registration: "existing-database-configs",
        parameters,
      },
    ],
  });
const configsCtx = {
  ...ctx(),
  sections: [accessSection, databaseSection],
} as unknown as PlaneClaimContext;

// urlClaim is a claim without an access option that sets the URL of each
// app that it runs.
const urlClaim = (spec: Partial<PlaneClaim["spec"]> = {}) =>
  planeClaim({
    management: {
      identityProvider: {
        keycloak: { externalUrl: "https://mgmt.example.com/auth" },
      },
      identity: {
        admin: { username: "admin" },
        externalUrl: "https://mgmt.example.com",
      },
    },
    ...spec,
  });

describe("validatePlaneClaim", () => {
  it("accepts a change that breaks no rule", () => {
    const s = changed(planeClaim(), [
      at("spec", "environments"),
      ["production", "staging"],
    ]);
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
  });

  it("asks for one environment or more", () => {
    const s = changed(planeClaim(), [at("spec", "environments"), []]);
    expect(validatePlaneClaim(s, ctx())).toEqual([
      { path: "spec.environments", message: "Pick at least one environment." },
    ]);
  });

  it("refuses an added name that no Environment has", () => {
    const s = changed(planeClaim(), [
      at("spec", "environments"),
      ["production", "qa"],
    ]);
    expect(validatePlaneClaim(s, ctx())).toEqual([
      { path: "spec.environments", message: "Environment qa does not exist." },
    ]);
  });

  it("a deletion policy change passes while the live claim has an unknown environment", () => {
    const live = planeClaim({ environments: ["gone"] });
    const s = changed(live, [at("spec", "deletionPolicy"), "Delete"]);
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
  });

  it("a deletion policy change passes while the live claim has a release that is now refused", () => {
    const live = planeClaim({
      releaseRef: "retired",
    });
    const s = changed(live, [at("spec", "deletionPolicy"), "Delete"]);
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
  });

  it("refuses a move to OIDC while the platform config uses basic authentication", () => {
    const live = planeClaim();
    const s = changed(
      live,
      ...identityMoveEdits(live.spec, "oidc").map(asEdit),
    );
    expect(validatePlaneClaim(s, ctx())).toContainEqual({
      path: "spec.management.identityProvider",
      message:
        "OIDC needs a platform config with OIDC authentication. basic uses basic authentication.",
    });
  });

  it("takes the platform config of the claim over the one of the Environment", () => {
    const live = planeClaim({ platformConfigRef: "basic" });
    const s = changed(
      live,
      ...identityMoveEdits(live.spec, "oidc").map(asEdit),
    );
    const environment = {
      metadata: { name: "platform" },
      spec: { platformConfigRef: "sso" },
    };
    expect(
      validatePlaneClaim(s, ctx({ environment } as Partial<PlaneClaimContext>)),
    ).toContainEqual({
      path: "spec.management.identityProvider",
      message:
        "OIDC needs a platform config with OIDC authentication. basic uses basic authentication.",
    });
  });

  it("does not refuse a plane that stays in OIDC mode with a basic platform config", () => {
    const live = oidcClaim();
    const s = changed(live, [at("spec", "deletionPolicy"), "Delete"]);
    const environment = {
      metadata: { name: "platform" },
      spec: { platformConfigRef: "basic" },
    };
    const claimOnBasic = changed(
      { ...live, spec: { ...live.spec, platformConfigRef: undefined } },
      [at("spec", "deletionPolicy"), "Delete"],
    );
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
    expect(
      validatePlaneClaim(
        claimOnBasic,
        ctx({ environment } as Partial<PlaneClaimContext>),
      ),
    ).toEqual([]);
  });

  it("asks where users sign in when the provider names no mode or two", () => {
    const none = changed(planeClaim(), [
      at("spec", "management", "identityProvider"),
      {},
    ]);
    const two = changed(planeClaim(), [
      at("spec", "management", "identityProvider"),
      { keycloak: {}, oidc: {} },
    ]);
    const error = {
      path: "spec.management.identityProvider",
      message: "Pick where users sign in.",
    };
    expect(validatePlaneClaim(none, ctx())).toContainEqual(error);
    expect(validatePlaneClaim(two, ctx())).toContainEqual(error);
  });

  it("asks for the claim pair after a move to OIDC", () => {
    const live = planeClaim({ platformConfigRef: "sso" });
    const s = changed(
      live,
      ...identityMoveEdits(live.spec, "oidc").map(asEdit),
    );
    expect(validatePlaneClaim(s, ctx())).toEqual([
      {
        path: "spec.management.identity.admin.claimName",
        message: "Enter the claim name.",
      },
      {
        path: "spec.management.identity.admin.claimValue",
        message: "Enter the claim value.",
      },
    ]);
  });

  it("refuses a claim name with an equals sign", () => {
    const s = changed(oidcClaim(), [at(...ADMIN, "claimName"), "a=b"]);
    expect(validatePlaneClaim(s, ctx())).toEqual([
      {
        path: "spec.management.identity.admin.claimName",
        message: "The claim name cannot hold an equals sign.",
      },
    ]);
  });

  it("leaves a claim name that is not a string to the dry run", () => {
    const s = changed(oidcClaim(), [at(...ADMIN, "claimName"), 123]);
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
  });

  it("leaves an External Keycloak URL that is not a string to the dry run", () => {
    const live = planeClaim();
    const external = {
      url: "https://kc.example.com",
      realm: "",
      adminSecret: "kc",
    };
    const s = changed(
      live,
      ...identityMoveEdits(live.spec, "externalKeycloak", external).map(asEdit),
      [
        at("spec", "management", "identityProvider", "externalKeycloak", "url"),
        123,
      ],
    );
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
  });

  it("asks to remove the Keycloak admin fields in OIDC mode", () => {
    const s = changed(
      oidcClaim(),
      [at(...ADMIN, "username"), "admin"],
      [at(...ADMIN, "passwordSecretRef"), { name: "pw", key: "password" }],
    );
    expect(validatePlaneClaim(s, ctx())).toEqual([
      {
        path: "spec.management.identity.admin.username",
        message:
          "Remove the username. OIDC mode names the administrator by a claim.",
      },
      {
        path: "spec.management.identity.admin.passwordSecretRef",
        message: "Remove the password Secret. OIDC mode takes none.",
      },
    ]);
  });

  it("asks for the username after a move from OIDC to a Keycloak mode", () => {
    const live = withAccess(oidcClaim());
    const s = changed(
      live,
      ...identityMoveEdits(live.spec, "keycloak").map(asEdit),
    );
    expect(validatePlaneClaim(s, ctx({ sections: [accessSection] }))).toEqual([
      {
        path: "spec.management.identity.admin.username",
        message: "Enter the username.",
      },
    ]);
  });

  it("asks to remove the claim pair in a Keycloak mode", () => {
    const s = changed(planeClaim(), [at(...ADMIN, "claimName"), "sub"]);
    expect(validatePlaneClaim(s, ctx())).toEqual([
      {
        path: "spec.management.identity.admin.claimName",
        message:
          "Remove the claim name and value. A Keycloak mode names the administrator by a username.",
      },
    ]);
  });

  it("asks for the admin email when Web Modeler runs in a Keycloak mode", () => {
    const live = planeClaim();
    const s = changed(
      live,
      ...componentEdits(live.spec, "webModeler", true).map(asEdit),
    );
    expect(validatePlaneClaim(s, ctx())).toContainEqual({
      path: "spec.management.identity.admin.email",
      message:
        "Web Modeler needs the email of the administrator in a Keycloak mode.",
    });
  });

  it("asks for the mail of an app that the change turns on", () => {
    const live = planeClaim({
      plugins: [{ section: "access", registration: "gateway" }],
      management: {
        identityProvider: { keycloak: {} },
        identity: { admin: { username: "admin", email: "a@example.com" } },
      },
    });
    const s = changed(
      live,
      ...componentEdits(live.spec, "webModeler", true).map(asEdit),
    );
    const mail = "spec.management.webModeler.mail";
    expect(validatePlaneClaim(s, ctx({ sections: [accessSection] }))).toEqual([
      { path: mail, message: "Enter the SMTP host." },
      {
        path: mail,
        message: "Enter the address that Web Modeler sends from.",
      },
    ]);
  });

  it.each([
    ["missing", /does not exist/],
    ["other", /does not allow/],
    ["invalid", /Keycloak/],
  ] as const)("refuses management release %s", (name, message) => {
    const s = changed(planeClaim(), [at("spec", "releaseRef"), name]);
    expect(validatePlaneClaim(s, ctx())).toContainEqual({
      path: "spec.releaseRef",
      message: expect.stringMatching(message),
    });
  });

  it("sends a decrease in applied versions to the rollout page", () => {
    const s = changed(planeClaim(), [at("spec", "releaseRef"), "previous"]);
    const plane = {
      spec: { releaseRef: "standard" },
      status: { versions: { identity: "8.9.14", keycloak: "26.6.4" } },
    } as PlaneClaimContext["plane"];
    expect(validatePlaneClaim(s, ctx({ plane }))).toContainEqual({
      path: "spec.releaseRef",
      message: expect.stringMatching(/downgrade/i),
    });
  });

  it("requires manual recovery even when only a partially applied version reached 8.10", () => {
    const s = changed(planeClaim(), [at("spec", "releaseRef"), "previous"]);
    const plane = {
      spec: { releaseRef: "standard" },
      status: {
        versions: { identity: "8.9.14" },
        downgrade: { sequence: 0, observed: { identity: "8.10.7" } },
      },
    } as unknown as PlaneClaimContext["plane"];
    expect(validatePlaneClaim(s, ctx({ plane }))).toContainEqual({
      path: "spec.releaseRef",
      message: expect.stringMatching(/manual recovery/),
    });
  });

  it("can leave an incompatible 8.10 release when the plane only applied 8.9", () => {
    const s = changed(planeClaim({ releaseRef: "next" }), [
      at("spec", "releaseRef"),
      "standard",
    ]);
    const plane = {
      spec: { releaseRef: "next" },
      status: { versions: { identity: "8.9.14", keycloak: "26.6.4" } },
    } as PlaneClaimContext["plane"];
    expect(validatePlaneClaim(s, ctx({ plane }))).toEqual([]);
  });

  it("rules out a return to 8.9 from a known 8.10 source even before status is available", () => {
    const s = changed(planeClaim({ releaseRef: "next" }), [
      at("spec", "releaseRef"),
      "standard",
    ]);
    const plane = {
      spec: { releaseRef: "next" },
    } as PlaneClaimContext["plane"];
    expect(validatePlaneClaim(s, ctx({ plane }))).toContainEqual({
      path: "spec.releaseRef",
      message: expect.stringMatching(/manual recovery/),
    });
  });

  it("requires manual recovery if a refused downgrade to 8.9 has no reliable workload version", () => {
    const s = changed(planeClaim({ releaseRef: "previous" }), [
      at("spec", "releaseRef"),
      "standard",
    ]);
    const plane = {
      metadata: { generation: 1 },
      spec: { releaseRef: "previous" },
      status: {
        observedGeneration: 1,
        versions: { identity: "8.9.13" },
        conditions: [
          { type: "Ready", status: "False", reason: "VersionDowngradeRefused" },
        ],
      },
    } as unknown as PlaneClaimContext["plane"];
    expect(validatePlaneClaim(s, ctx({ plane }))).toContainEqual({
      path: "spec.releaseRef",
      message: expect.stringMatching(/manual recovery/),
    });
  });

  it.each(["management-database", "plane-storage"])(
    "allows a ready external database in %s without a PostgreSQL major",
    (section) => {
      const live = planeClaim({
        releaseRef: "previous",
        plugins: [
          {
            section,
            registration: "existing-database-configs",
          },
        ],
      });
      const s = changed(live, [at("spec", "releaseRef"), "standard"]);
      const requests = [
        {
          metadata: { namespace: "mgmt-ns", generation: 1 },
          spec: {
            section,
            registration: "existing-database-configs",
            claimRef: { name: "mgmt", kind: live.kind },
          },
          status: {
            conditions: [
              { type: "Ready", status: "True", observedGeneration: 1 },
            ],
          },
        },
      ] as unknown as PlaneClaimContext["requests"];
      const sections = [
        { ...databaseSection, metadata: { name: section } },
      ] as unknown as PlaneClaimContext["sections"];
      expect(validatePlaneClaim(s, ctx({ requests, sections }))).toEqual([]);
      const plane = {
        spec: { releaseRef: "previous" },
      } as PlaneClaimContext["plane"];
      expect(
        validatePlaneClaim(s, ctx({ plane, sections }))
          .map((e) => e.message)
          .join(" "),
      ).toMatch(/database request/);
    },
  );
  it.each(["missing", "other", undefined])(
    "repairs an initial release %s before the claim has requests or a plane",
    (releaseRef) => {
      const live = planeClaim({
        releaseRef,
        plugins: [
          {
            section: "management-database",
            registration: "management-database-server",
          },
        ],
      });
      const s = changed(live, [at("spec", "releaseRef"), "next"]);
      const sections = [
        { ...databaseSection, metadata: { name: "management-database" } },
      ] as unknown as PlaneClaimContext["sections"];
      const context = ctx({ sections });
      expect(validatePlaneClaim(s, context)).toEqual([]);
      const request = {
        metadata: { namespace: "mgmt-ns" },
        spec: {
          section: "management-database",
          registration: "management-database-server",
          claimRef: { name: "mgmt", kind: live.kind },
        },
      } as PlaneClaimContext["requests"][number];
      expect(
        validatePlaneClaim(s, { ...context, requests: [request] }).map(
          (e) => e.message,
        ),
      ).toContain("Wait for the database request to become ready.");
    },
  );

  it.each([
    ["17", /PostgreSQL 16/],
    ["13", /PostgreSQL 14 or later/],
  ] as const)(
    "checks PostgreSQL %s against the minimum and running version on a built-in server",
    (version, expected) => {
      const live = planeClaim({
        plugins: [
          {
            section: "management-database",
            registration: "management-database-server",
          },
        ],
      });
      const s = changed(live, [at("spec", "releaseRef"), "next"]);
      const requests = [
        {
          metadata: { namespace: "mgmt-ns", generation: 1 },
          spec: {
            parameters: { releaseRef: "standard" },
            section: "management-database",
            registration: "management-database-server",
            claimRef: { name: "mgmt", kind: live.kind },
          },
          status: {
            observedGeneration: 1,
            conditions: [{ type: "Ready", status: "True" }],
            resources: [{ kind: "DatabaseServer", name: "mgmt-db" }],
          },
        },
      ] as unknown as PlaneClaimContext["requests"];
      const databaseServers = [
        {
          metadata: { namespace: "mgmt-ns", name: "mgmt-db", generation: 1 },
          spec: { managementReleaseRef: "standard" },
          status: {
            observedGeneration: 1,
            version: "16",
            conditions: [{ type: "Ready", status: "True" }],
          },
        },
      ] as unknown as PlaneClaimContext["databaseServers"];
      const releases = ctx().releases.map((r) =>
        r.metadata.name === "next"
          ? {
              ...r,
              spec: { ...r.spec, databaseServer: { version: String(version) } },
            }
          : r,
      );
      expect(
        validatePlaneClaim(s, ctx({ requests, databaseServers, releases }))
          .map((e) => e.message)
          .join(" "),
      ).toMatch(expected);
    },
  );

  it.each(["InvalidReference", "UnsupportedVersion"])(
    "can correct an initial PostgreSQL selection after %s before the server has a version",
    (reason) => {
      const live = planeClaim({
        plugins: [
          {
            section: "management-database",
            registration: "management-database-server",
          },
        ],
      });
      const edit = changed(live, [at("spec", "releaseRef"), "next"]);
      const context = ctx({ plane: undefined });
      context.releases[0].spec.databaseServer =
        reason === "InvalidReference" ? undefined : { version: "13" };
      context.releases[1].spec.databaseServer = { version: "17" };
      context.requests = [
        {
          metadata: { namespace: "mgmt-ns", generation: 1 },
          spec: {
            parameters: { releaseRef: "standard" },
            section: "management-database",
            registration: "management-database-server",
            claimRef: { name: "mgmt", kind: live.kind },
          },
          status: {
            observedGeneration: 1,
            conditions: [{ type: "Ready", status: "False" }],
            resources: [{ kind: "DatabaseServer", name: "mgmt-db" }],
          },
        },
      ] as unknown as PlaneClaimContext["requests"];
      const health = { type: "Ready", status: "False", reason };
      context.databaseServers = [
        {
          metadata: { namespace: "mgmt-ns", name: "mgmt-db", generation: 1 },
          spec: { managementReleaseRef: "standard" },
          status: { observedGeneration: 1, conditions: [health] },
        },
      ] as unknown as PlaneClaimContext["databaseServers"];
      const errors = () =>
        validatePlaneClaim(edit, context).filter(
          (e) => e.path === "spec.releaseRef",
        );
      expect(errors()).toEqual([]);
      context.releases[1].spec.databaseServer = undefined;
      expect(errors()).not.toEqual([]);
      context.releases[1].spec.databaseServer = { version: "17" };
      health.reason = "VersionChangeRefused";
      expect(errors()).not.toEqual([]);
    },
  );

  it.each(["VersionChangeRefused", "InvalidReference"])(
    "can return to the plane release after the default database reports %s",
    (reason) => {
      const live = planeClaim({
        releaseRef: undefined,
        plugins: [
          {
            section: "management-database",
            registration: "management-database-server",
          },
        ],
      });
      const edit = changed(live, [at("spec", "releaseRef"), "standard"]);
      const context = ctx();
      context.environment!.spec.managementReleases!.default = "next";
      context.releases[0].spec.databaseServer = { version: "17" };
      context.releases[1].spec.databaseServer =
        reason === "InvalidReference" ? undefined : { version: "18" };
      const plane = {
        spec: { releaseRef: "standard" },
        status: { versions: { identity: "8.9.14", keycloak: "26.6.4" } },
      } as PlaneClaimContext["plane"];
      const requests = [
        {
          metadata: { namespace: "mgmt-ns", generation: 2 },
          spec: {
            parameters: { releaseRef: "next" },
            section: "management-database",
            registration: "management-database-server",
            claimRef: { name: "mgmt", kind: live.kind },
          },
          status: {
            observedGeneration: 2,
            conditions: [{ type: "Ready", status: "False" }],
            resources: [{ kind: "DatabaseServer", name: "mgmt-db" }],
          },
        },
      ] as unknown as PlaneClaimContext["requests"];
      const databaseServers = [
        {
          metadata: { namespace: "mgmt-ns", name: "mgmt-db", generation: 2 },
          spec: { managementReleaseRef: "next" },
          status: {
            observedGeneration: 2,
            version: "17",
            conditions: [{ type: "Ready", status: "False", reason }],
          },
        },
      ] as unknown as PlaneClaimContext["databaseServers"];
      const errors = () =>
        validatePlaneClaim(edit, {
          ...context,
          plane,
          requests,
          databaseServers,
        }).filter((e) => e.path === "spec.releaseRef");
      expect(errors()).toEqual([]);
      context.releases[0].spec.databaseServer = { version: "18" };
      expect(errors()).not.toEqual([]);
    },
  );

  it("requires Hub mail, both URLs and administrator email on 8.10", () => {
    const live = planeClaim();
    const s = changed(
      live,
      [at("spec", "releaseRef"), "next"],
      ...componentEdits(live.spec, "hub", true).map(asEdit),
    );
    expect(validatePlaneClaim(s, ctx()).map((e) => e.path)).toEqual([
      "spec.management.identity.admin.email",
      "spec.management.hub.externalUrl",
      "spec.management.hub.websocketsExternalUrl",
      "spec.management.hub.mail",
      "spec.management.hub.mail",
    ]);
  });

  it("checks the External Keycloak fields at their claim paths", () => {
    const live = planeClaim();
    const external = { url: "keycloak", realm: "", adminSecret: "" };
    const s = changed(
      live,
      ...identityMoveEdits(live.spec, "externalKeycloak", external).map(asEdit),
    );
    expect(validatePlaneClaim(s, ctx()).map((e) => e.path)).toEqual([
      "spec.management.identityProvider.externalKeycloak.url",
      "spec.management.identityProvider.externalKeycloak.adminCredentialsSecretRef.name",
    ]);
  });

  it("refuses Orphan when a selected registration cannot keep its resources", () => {
    const live = planeClaim({
      plugins: [{ section: "access", registration: "gateway" }],
    });
    const registrations = [
      { metadata: { name: "gateway" }, spec: { deletionPolicies: ["Delete"] } },
    ];
    const s = changed(live, [at("spec", "deletionPolicy"), "Orphan"]);
    expect(
      validatePlaneClaim(
        s,
        ctx({
          registrations,
          sections: [accessSection],
        } as unknown as Partial<PlaneClaimContext>),
      ),
    ).toEqual([
      {
        message:
          'the deletion policy is Orphan, and these registrations do not support it: PluginRegistration "gateway" of section "access"',
      },
    ]);
  });

  describe("a selected registration that does not exist", () => {
    const MISSING =
      'the deletion policy is Orphan, and the claim cannot tell that these registrations support it, because they do not exist: PluginRegistration "gateway" of section "access"';
    const recorded = {
      ...planeClaim({
        plugins: [{ section: "access", registration: "gateway" }],
      }),
      status: { resolvedPolicy: {} },
    } as PlaneClaim;

    it("refuses Orphan of a claim that recorded its policy", () => {
      const s = changed(recorded, [at("spec", "deletionPolicy"), "Orphan"]);
      expect(
        validatePlaneClaim(s, ctx({ sections: [accessSection] })),
      ).toContainEqual({ message: MISSING });
    });

    it("is not missing while the registrations are not read", () => {
      const s = changed(recorded, [at("spec", "deletionPolicy"), "Orphan"]);
      expect(
        validatePlaneClaim(
          s,
          ctx({ sections: [accessSection], registrationsRead: false }),
        ),
      ).not.toContainEqual({ message: MISSING });
    });

    it("passes a save that does not move the claim to Orphan", () => {
      const held = {
        ...recorded,
        spec: { ...recorded.spec, deletionPolicy: "Orphan" },
      } as PlaneClaim;
      const s = changed(held, [at("spec", "environments"), ["staging"]]);
      expect(
        validatePlaneClaim(s, ctx({ sections: [accessSection] })),
      ).not.toContainEqual({ message: MISSING });
    });

    it("passes Orphan of a claim that has not recorded its policy", () => {
      const live = planeClaim({
        plugins: [{ section: "access", registration: "gateway" }],
      });
      const s = changed(live, [at("spec", "deletionPolicy"), "Orphan"]);
      expect(
        validatePlaneClaim(s, ctx({ sections: [accessSection] })),
      ).not.toContainEqual({ message: MISSING });
    });
  });

  it("refuses a parameter change that the registration schema refuses", () => {
    const live = planeClaim({
      plugins: [
        {
          section: "access",
          registration: "gateway",
          parameters: { replicas: 1 },
        },
      ],
    });
    const registrations = [
      {
        metadata: { name: "gateway" },
        spec: {
          deletionPolicies: ["Delete"],
          parameters: {
            type: "object",
            properties: { replicas: { type: "integer", minimum: 1 } },
          },
        },
      },
    ];
    const steps: Step[] = [
      ...at("spec", "plugins"),
      { item: { section: "access", registration: "gateway" } },
      ...at("parameters", "replicas"),
    ];
    const s = changed(live, [steps, 0]);
    expect(
      validatePlaneClaim(
        s,
        ctx({
          registrations,
          sections: [accessSection],
        } as unknown as Partial<PlaneClaimContext>),
      ).map((e) => e.path),
    ).toEqual([pathFrom("", steps)]);
  });

  it("refuses a registration that the resolved policy does not allow", () => {
    const live = {
      ...planeClaim({
        plugins: [{ section: "access", registration: "gateway" }],
      }),
      status: {
        resolvedPolicy: { sections: { access: { allowed: ["other"] } } },
      },
    } as PlaneClaim;
    const s = changed(live, [at("spec", "deletionPolicy"), "Delete"]);
    const errors = validatePlaneClaim(s, ctx({ sections: [accessSection] }));
    expect(errors).toHaveLength(1);
    expect(errors[0].path).toBeUndefined();
    expect(errors[0].message).toMatch(/gateway/);
  });

  it("a deletion policy change passes while the live Web Modeler mail breaks a rule", () => {
    const live = planeClaim({
      management: {
        identityProvider: { keycloak: {} },
        identity: { admin: { username: "admin", email: "a@example.com" } },
        webModeler: { mail: mailOf(EMPTY_MAIL) },
      },
    });
    const s = changed(live, [at("spec", "deletionPolicy"), "Delete"]);
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
  });

  it("asks for the URL of an app that the change turns on while no access option sets the URLs", () => {
    const live = urlClaim();
    const s = changed(
      live,
      ...componentEdits(live.spec, "console", true).map(asEdit),
    );
    expect(validatePlaneClaim(s, ctx())).toEqual([
      {
        path: "spec.management.console.externalUrl",
        message: "Enter the Console URL.",
      },
    ]);
  });

  it("leaves the URLs to the access option of the claim", () => {
    const live = planeClaim({
      plugins: [{ section: "access", registration: "gateway" }],
    });
    const s = changed(
      live,
      ...componentEdits(live.spec, "console", true).map(asEdit),
    );
    expect(validatePlaneClaim(s, ctx({ sections: [accessSection] }))).toEqual(
      [],
    );
  });

  it("asks for the Keycloak URL after a move to the keycloak mode while no access option sets the URLs", () => {
    const live = urlClaim({
      management: {
        identityProvider: { oidc: {} },
        identity: {
          admin: { claimName: "sub", claimValue: "42" },
          externalUrl: "https://mgmt.example.com",
        },
      },
    });
    const s = changed(
      live,
      ...identityMoveEdits(live.spec, "keycloak").map(asEdit),
      [[...at(...ADMIN), { field: "username" }], "admin"],
    );
    expect(validatePlaneClaim(s, ctx())).toEqual([
      {
        path: "spec.management.identityProvider.keycloak.externalUrl",
        message: "Enter the Keycloak URL.",
      },
    ]);
  });

  it("checks a changed URL against the rules of the CRD", () => {
    const s = changed(urlClaim(), [
      at("spec", "management", "identity", "externalUrl"),
      "ftp://mgmt.example.com",
    ]);
    expect(validatePlaneClaim(s, ctx())).toEqual([
      {
        path: "spec.management.identity.externalUrl",
        message: "The Management Identity URL must be an http or https URL.",
      },
    ]);
  });

  it("a deletion policy change passes while the live claim leaves a URL empty", () => {
    const s = changed(planeClaim(), [at("spec", "deletionPolicy"), "Delete"]);
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
  });

  it("checks the database parameters with the databases that the claim controller sets", () => {
    const live = planeClaim({
      plugins: [
        {
          section: "databases",
          registration: "postgres",
          parameters: { databases: ["identity"] },
        },
      ],
    });
    const registrations = [
      {
        metadata: { name: "postgres" },
        spec: {
          deletionPolicies: ["Delete"],
          parameters: {
            type: "object",
            properties: {
              databases: {
                type: "array",
                items: { enum: ["keycloak", "identity", "webModeler"] },
              },
            },
            required: ["databases"],
          },
        },
      },
    ];
    const s = changed(live, [
      [
        ...at("spec", "plugins"),
        { item: { section: "databases", registration: "postgres" } },
        ...at("parameters", "databases"),
      ],
      undefined,
    ]);
    expect(
      validatePlaneClaim(
        s,
        ctx({
          sections: [databaseSection],
          registrations,
        } as unknown as Partial<PlaneClaimContext>),
      ),
    ).toEqual([]);
  });

  it("refuses a URL in the claim that the access selection fills", () => {
    const s = changed(withAccess(planeClaim()), [
      at("spec", "management", "identity", "externalUrl"),
      "https://other.example.com",
    ]);
    expect(validatePlaneClaim(s, ctx({ sections: [accessSection] }))).toEqual([
      {
        message:
          'spec.management.identity.externalUrl is filled by section "access", so the claim cannot set it',
      },
    ]);
  });

  it("refuses one DatabaseConfig for two running apps", () => {
    const steps: Step[] = [
      ...at("spec", "plugins"),
      {
        item: {
          section: "databases",
          registration: "existing-database-configs",
        },
      },
      ...at("parameters", "identity"),
    ];
    const s = changed(configsClaim(), [steps, "kc-db"]);
    expect(validatePlaneClaim(s, configsCtx)).toEqual([
      {
        path: pathFrom("", steps.slice(0, -1)),
        message:
          "Pick a different DatabaseConfig for each app. Keycloak and Management Identity both use kc-db.",
      },
    ]);
  });

  it("asks for the DatabaseConfig of an app that the change turns on", () => {
    const live = configsClaim();
    const s = changed(
      live,
      ...componentEdits(live.spec, "webModeler", true).map(asEdit),
      [[...at(...ADMIN), { field: "email" }], "a@example.com"],
      [
        at("spec", "management", "webModeler", "mail"),
        mailOf({
          ...EMPTY_MAIL,
          smtpHost: "smtp.example.com",
          fromAddress: "a@example.com",
        }),
      ],
    );
    expect(validatePlaneClaim(s, configsCtx)).toContainEqual({
      path: pathFrom("", [
        ...at("spec", "plugins"),
        {
          item: {
            section: "databases",
            registration: "existing-database-configs",
          },
        },
        { field: "parameters" },
      ]),
      message: "Pick a DatabaseConfig for Web Modeler.",
    });
  });

  it("a deletion policy change passes while two apps share a DatabaseConfig", () => {
    const live = configsClaim({ keycloak: "shared", identity: "shared" });
    const s = changed(live, [at("spec", "deletionPolicy"), "Delete"]);
    expect(validatePlaneClaim(s, configsCtx)).toEqual([]);
  });

  it("a Console change passes while two apps share a DatabaseConfig", () => {
    const live = configsClaim({ keycloak: "shared", identity: "shared" });
    const s = changed(
      live,
      ...componentEdits(live.spec, "console", true).map(asEdit),
    );
    expect(validatePlaneClaim(s, configsCtx)).toEqual([]);
  });

  it("refuses one DatabaseConfig for two apps in a second database section", () => {
    const keys = {
      section: "databases-b",
      registration: "existing-database-configs",
    };
    const live = planeClaim({
      plugins: [
        { section: "access", registration: "gateway" },
        { ...keys, parameters: { keycloak: "kc-db", identity: "id-db" } },
      ],
    });
    const steps: Step[] = [
      ...at("spec", "plugins"),
      { item: keys },
      ...at("parameters", "identity"),
    ];
    const s = changed(live, [steps, "kc-db"]);
    const second = { ...databaseSection, metadata: { name: "databases-b" } };
    expect(
      validatePlaneClaim(s, {
        ...configsCtx,
        sections: [...configsCtx.sections, second],
      } as unknown as PlaneClaimContext),
    ).toEqual([
      {
        path: pathFrom("", steps.slice(0, -1)),
        message:
          "Pick a different DatabaseConfig for each app. Keycloak and Management Identity both use kc-db.",
      },
    ]);
  });

  it("refuses a database list of the claim controller that the registration schema refuses", () => {
    const live = planeClaim({
      plugins: [
        { section: "access", registration: "gateway" },
        { section: "databases", registration: "postgres" },
      ],
      management: {
        identityProvider: { keycloak: {} },
        identity: { admin: { username: "admin", email: "a@example.com" } },
      },
    });
    const registrations = [
      {
        metadata: { name: "postgres" },
        spec: {
          deletionPolicies: ["Delete"],
          parameters: {
            type: "object",
            properties: {
              databases: {
                type: "array",
                items: { enum: ["keycloak", "identity"] },
              },
            },
          },
        },
      },
    ];
    const s = changed(
      live,
      ...componentEdits(live.spec, "webModeler", true).map(asEdit),
      [
        at("spec", "management", "webModeler", "mail"),
        mailOf({
          ...EMPTY_MAIL,
          smtpHost: "smtp.example.com",
          fromAddress: "a@example.com",
        }),
      ],
    );
    expect(
      validatePlaneClaim(s, {
        ...configsCtx,
        registrations,
      } as unknown as PlaneClaimContext),
    ).toEqual([
      {
        message:
          'Parameter databases.2 that the claim controller sets on section "databases" must be one of "keycloak", "identity".',
      },
    ]);
  });
});

describe("validatePlaneClaim with a null value in the claim", () => {
  // Another tool can write null where the CRD expects a string or an
  // object. Each case changes the deletion policy only.
  const policy = (claim: PlaneClaim) =>
    changed(claim, [at("spec", "deletionPolicy"), "Orphan"]);
  const withNull = (patch: (spec: Record<string, unknown>) => void) => {
    const claim = structuredClone(planeClaim());
    patch(claim.spec as unknown as Record<string, unknown>);
    return claim;
  };
  const management = (spec: Record<string, unknown>) =>
    spec.management as Record<string, unknown>;

  it("asks for an environment when the environments are null", () => {
    const claim = withNull((spec) => {
      spec.environments = null;
    });
    expect(validatePlaneClaim(policy(claim), ctx())).toEqual([
      { path: "spec.environments", message: "Pick at least one environment." },
    ]);
  });

  it("asks where users sign in when the management block is null", () => {
    const claim = withNull((spec) => {
      spec.management = null;
    });
    expect(validatePlaneClaim(policy(claim), ctx())).toEqual([
      {
        path: "spec.management.identityProvider",
        message: "Pick where users sign in.",
      },
    ]);
  });

  it("asks where users sign in when the identity provider is null", () => {
    const claim = withNull((spec) => {
      management(spec).identityProvider = null;
    });
    expect(validatePlaneClaim(policy(claim), ctx())).toEqual([
      {
        path: "spec.management.identityProvider",
        message: "Pick where users sign in.",
      },
    ]);
  });

  it("reads a null mode block as no mode", () => {
    const claim = withNull((spec) => {
      management(spec).identityProvider = { keycloak: {}, oidc: null };
    });
    expect(validatePlaneClaim(policy(claim), ctx())).toEqual([]);
  });

  it("asks for the username when the admin block is null", () => {
    const claim = withNull((spec) => {
      (management(spec).identity as Record<string, unknown>).admin = null;
    });
    expect(validatePlaneClaim(policy(claim), ctx())).toEqual([
      {
        path: "spec.management.identity.admin.username",
        message: "Enter the username.",
      },
    ]);
  });

  it("reads a null admin field as unset in both modes", () => {
    const keycloak = withNull((spec) => {
      (management(spec).identity as Record<string, unknown>).admin = {
        username: "admin",
        claimName: null,
        claimValue: null,
      };
    });
    expect(validatePlaneClaim(policy(keycloak), ctx())).toEqual([]);
    const oidc = structuredClone(oidcClaim());
    Object.assign(oidc.spec.management.identity.admin, {
      username: null,
      passwordSecretRef: null,
    });
    expect(validatePlaneClaim(policy(oidc), ctx())).toEqual([]);
  });

  it("keeps the default when the release, Console and Hub fields are null", () => {
    const claim = withNull((spec) => {
      spec.releaseRef = null;
      management(spec).console = null;
      management(spec).hub = null;
    });
    expect(validatePlaneClaim(policy(claim), ctx())).toEqual([]);
  });

  it("reads a null External Keycloak field as empty", () => {
    const claim = withNull((spec) => {
      management(spec).identityProvider = {
        externalKeycloak: {
          url: "https://kc.example.com",
          realm: null,
          adminCredentialsSecretRef: null,
          caBundleSecretRef: null,
        },
      };
    });
    expect(validatePlaneClaim(policy(claim), ctx())).toEqual([
      {
        path: "spec.management.identityProvider.externalKeycloak.adminCredentialsSecretRef.name",
        message: "Name the Secret with the Keycloak administrator credentials.",
      },
    ]);
  });

  it("reads a null mail, plugin list, and selector without an error", () => {
    const claim = withNull((spec) => {
      management(spec).webModeler = { mail: null };
      (management(spec).identity as Record<string, unknown>).admin = {
        username: "admin",
        email: "a@example.com",
      };
      spec.plugins = null;
      spec.clusterSelector = null;
    });
    expect(validatePlaneClaim(policy(claim), ctx())).toEqual([]);
  });
});

describe("validatePlaneClaim and the claim that Management Identity recorded", () => {
  const recorded = {
    metadata: {
      annotations: { [IDENTITY_INITIAL_CLAIM_ANNOTATION]: "sub=42" },
    },
  } as unknown as PlaneClaimContext["plane"];

  it("refuses another claim pair while the mode stays OIDC and the plane records a claim", () => {
    const s = changed(oidcClaim(), [at(...ADMIN, "claimValue"), "43"]);
    expect(validatePlaneClaim(s, ctx({ plane: recorded }))).toEqual([
      {
        path: "spec.management.identity.admin.claimName",
        message:
          "Management Identity started with the administrator claim sub=42. Fixed after Identity started.",
      },
    ]);
  });

  it("lets a deletion policy change pass while the live pair already differs from the recorded one", () => {
    const live = structuredClone(oidcClaim());
    live.spec.management.identity.admin.claimValue = "43";
    const s = changed(live, [at("spec", "deletionPolicy"), "Orphan"]);
    expect(validatePlaneClaim(s, ctx({ plane: recorded }))).toEqual([]);
  });

  it("accepts a recorded claim whose value holds an equals sign", () => {
    const plane = {
      metadata: {
        annotations: { [IDENTITY_INITIAL_CLAIM_ANNOTATION]: "sub=a=b" },
      },
    } as unknown as PlaneClaimContext["plane"];
    const live = structuredClone(oidcClaim());
    live.spec.management.identity.admin.claimValue = "a=b";
    expect(
      validatePlaneClaim(
        changed(live, [at("spec", "deletionPolicy"), "Orphan"]),
        ctx({ plane }),
      ),
    ).toEqual([]);
  });

  it("lets a move from OIDC to a Keycloak mode remove the recorded claim pair", () => {
    const live = oidcClaim();
    const s = changed(
      live,
      ...identityMoveEdits(live.spec, "keycloak").map(asEdit),
      [
        at("spec", "management", "identityProvider", "keycloak", "externalUrl"),
        "https://keycloak.example.com/auth",
      ],
      [at(...ADMIN, "username"), "admin"],
    );
    expect(validatePlaneClaim(s, ctx({ plane: recorded }))).toEqual([]);
  });

  it("refuses a move back to OIDC with another claim pair", () => {
    const keycloak = planeClaim({ platformConfigRef: "sso" });
    const s = changed(
      keycloak,
      ...identityMoveEdits(keycloak.spec, "oidc").map(asEdit),
      [at(...ADMIN, "claimName"), "email"],
      [at(...ADMIN, "claimValue"), "a@example.com"],
    );
    expect(validatePlaneClaim(s, ctx({ plane: recorded }))).toEqual([
      {
        path: "spec.management.identity.admin.claimName",
        message:
          "Management Identity started with the administrator claim sub=42. Fixed after Identity started.",
      },
    ]);
  });

  it("gives nothing without the annotation", () => {
    const s = changed(oidcClaim(), [at(...ADMIN, "claimValue"), "43"]);
    expect(
      validatePlaneClaim(s, ctx({ plane: { metadata: {} } as never })),
    ).toEqual([]);
  });
});

describe("validatePlaneClaim and a move of the platform config", () => {
  it("refuses a platform config with basic authentication while the plane stays in OIDC mode", () => {
    const s = changed(oidcClaim(), [at("spec", "platformConfigRef"), "basic"]);
    expect(validatePlaneClaim(s, ctx())).toEqual([
      {
        path: "spec.platformConfigRef",
        message:
          "OIDC needs a platform config with OIDC authentication. basic uses basic authentication.",
      },
    ]);
  });

  it("lets a Keycloak plane move to a platform config with basic authentication", () => {
    const s = changed(planeClaim({ platformConfigRef: "sso" }), [
      at("spec", "platformConfigRef"),
      "basic",
    ]);
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
  });

  it("lets a plane move to OIDC together with a move to an OIDC platform config", () => {
    const live = planeClaim();
    const s = changed(
      live,
      [at("spec", "platformConfigRef"), "sso"],
      ...identityMoveEdits(live.spec, "oidc").map(asEdit),
      [at(...ADMIN, "claimName"), "sub"],
      [at(...ADMIN, "claimValue"), "42"],
    );
    expect(validatePlaneClaim(s, ctx())).toEqual([]);
  });
});
