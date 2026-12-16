import { describe, expect, it } from "vitest";
import type { DatabaseServer } from "@/generated/crds/databaseserver";
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import { NOT_ACCEPTED_TEXT } from "./state";
import { classDetail, classRow } from "./class-view";
import { DATABASE_CLASSES } from "./kinds";

function cls(
  overrides: {
    metadata?: Partial<DatabaseServerClass["metadata"]>;
    spec?: Partial<DatabaseServerClass["spec"]>;
    status?: DatabaseServerClass["status"];
  } = {},
): DatabaseServerClass {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServerClass",
    metadata: { name: "cloudnative-pg", generation: 2, ...overrides.metadata },
    spec: { controller: "camunda.io/cloudnative-pg", ...overrides.spec },
    ...(overrides.status && { status: overrides.status }),
  };
}

const accepted = (
  status: "True" | "False",
  reason: string,
  observedGeneration = 2,
  message = "",
) => ({
  conditions: [
    {
      type: "Accepted",
      status,
      reason,
      message,
      observedGeneration,
      lastTransitionTime: "2026-11-30T09:00:00Z",
    },
  ],
});

function server(
  namespace: string,
  name: string,
  className: string,
  status?: DatabaseServer["status"],
): DatabaseServer {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServer",
    metadata: { namespace, name },
    spec: { class: className, databaseServerConfig: name },
    ...(status && { status }),
  };
}

const servers = [
  server("team-b", "orders", "cloudnative-pg"),
  server("team-a", "billing", "cloudnative-pg", {
    version: "17",
    conditions: [
      {
        type: "Ready",
        status: "False",
        reason: "SizeFormMissing",
        message: "the class cloudnative-pg reads size.resources",
        lastTransitionTime: "2026-11-30T09:00:00Z",
      },
    ],
  }),
  server("team-a", "other", "managed-postgres"),
];

describe("classRow", () => {
  it("counts the size offers and the servers of the class", () => {
    expect(
      classRow(
        cls({
          spec: {
            sizes: [
              { name: "small", size: {} },
              { name: "large", size: {} },
            ],
          },
          status: accepted("True", "Accepted"),
        }),
        servers,
      ),
    ).toEqual({
      name: "cloudnative-pg",
      controller: "camunda.io/cloudnative-pg",
      state: { accepted: true, text: "Accepted" },
      offers: 2,
      servers: 2,
    });
  });

  it("says that no controller accepted a class without status", () => {
    expect(classRow(cls(), []).state).toEqual({
      accepted: false,
      text: NOT_ACCEPTED_TEXT,
    });
    expect(classRow(cls(), [])).toMatchObject({ offers: 0, servers: 0 });
  });
});

describe("classDetail", () => {
  it("has no Accepted for a class that no controller accepted", () => {
    const detail = classDetail(DATABASE_CLASSES, cls(), []);
    expect(detail.accepted).toBeUndefined();
    expect(detail.state.text).toBe(NOT_ACCEPTED_TEXT);
  });

  it("gives the reason and the message of a refusal", () => {
    expect(
      classDetail(
        DATABASE_CLASSES,
        cls({
          status: accepted("False", "InvalidSizes", 2, "offer small: bad"),
        }),
        [],
      ).accepted,
    ).toEqual({
      status: "False",
      reason: "InvalidSizes",
      message: "offer small: bad",
      updating: false,
    });
  });

  it("says that the class is updating while Accepted is for an older generation", () => {
    expect(
      classDetail(
        DATABASE_CLASSES,
        cls({ status: accepted("True", "Accepted", 1) }),
        [],
      ).accepted?.updating,
    ).toBe(true);
  });

  it("says that a class with a deletion timestamp is being deleted", () => {
    expect(
      classDetail(
        DATABASE_CLASSES,
        cls({ metadata: { deletionTimestamp: new Date("2026-12-01") } }),
        [],
      ).deleting,
    ).toBe(true);
    expect(classDetail(DATABASE_CLASSES, cls(), []).deleting).toBe(false);
  });

  it("links the settings of CloudNativePGSettings to their editor", () => {
    expect(
      classDetail(
        DATABASE_CLASSES,
        cls({
          spec: {
            parametersRef: {
              group: "providers.camunda.io",
              kind: "CloudNativePGSettings",
              name: "default",
            },
          },
        }),
        [],
      ).settings,
    ).toEqual({
      group: "providers.camunda.io",
      kind: "CloudNativePGSettings",
      name: "default",
      href: "/setup/database-class-settings/CloudNativePGSettings/default",
    });
  });

  it("gives no link for the settings of another kind, and no settings without a reference", () => {
    const ref = {
      group: "example.com",
      kind: "ManagedPostgresSettings",
      name: "production",
    };
    expect(
      classDetail(DATABASE_CLASSES, cls({ spec: { parametersRef: ref } }), [])
        .settings,
    ).toEqual(ref);
    expect(classDetail(DATABASE_CLASSES, cls(), []).settings).toBeUndefined();
  });

  it("shows the requests and the limits of each offer", () => {
    expect(
      classDetail(
        DATABASE_CLASSES,
        cls({
          spec: {
            sizes: [
              {
                name: "small",
                description: "For development",
                size: {
                  resources: {
                    requests: { cpu: "250m", memory: "512Mi" },
                    limits: { cpu: 1 },
                  },
                },
              },
              { name: "managed", size: { instanceClass: "db.t4g.medium" } },
            ],
          },
        }),
        [],
      ).offers,
    ).toEqual([
      {
        name: "small",
        description: "For development",
        cpu: "250m / 1",
        memory: "512Mi / -",
        instanceClass: "-",
      },
      {
        name: "managed",
        description: "",
        cpu: "-",
        memory: "-",
        instanceClass: "db.t4g.medium",
      },
    ]);
  });

  it("lists the servers of the class by namespace and name, with Ready and the version", () => {
    expect(classDetail(DATABASE_CLASSES, cls(), servers).servers).toEqual([
      {
        namespace: "team-a",
        name: "billing",
        version: "17",
        ready: {
          type: "Ready",
          status: "False",
          reason: "SizeFormMissing",
          message: "the class cloudnative-pg reads size.resources",
        },
      },
      { namespace: "team-b", name: "orders" },
    ]);
  });
});
