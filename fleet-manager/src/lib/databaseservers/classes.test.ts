import { describe, expect, it } from "vitest";
import type { DatabaseServer } from "@/generated/crds/databaseserver";
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import {
  classesOfSettings,
  classState,
  KNOWN_SETTINGS_KIND,
  MISSING_CLASS_TEXT,
  NOT_ACCEPTED_TEXT,
  serversOfClass,
  settingsHref,
} from "./classes";

function cls(
  conditions?: NonNullable<DatabaseServerClass["status"]>["conditions"],
): DatabaseServerClass {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServerClass",
    metadata: { name: "cloudnative-pg" },
    spec: { controller: "camunda.io/cloudnative-pg" },
    ...(conditions && { status: { conditions } }),
  };
}

const accepted = (status: "True" | "False", reason: string, message = "") => ({
  type: "Accepted",
  status,
  reason,
  message,
  lastTransitionTime: "2026-11-30T09:00:00Z",
});

describe("classState", () => {
  it("says Accepted while the Accepted condition is True", () => {
    expect(classState(cls([accepted("True", "Accepted")]))).toEqual({
      accepted: true,
      text: "Accepted",
    });
  });

  it("gives the message of a class that its controller refuses", () => {
    expect(
      classState(
        cls([
          accepted(
            "False",
            "InvalidParameters",
            'CloudNativePGSettings "default" does not exist',
          ),
        ]),
      ),
    ).toEqual({
      accepted: false,
      text: 'CloudNativePGSettings "default" does not exist',
    });
  });

  it("gives the reason of a refusal without a message", () => {
    expect(classState(cls([accepted("False", "InvalidParameters")])).text).toBe(
      "InvalidParameters",
    );
  });

  it("says that no controller accepted a class without the condition", () => {
    expect(classState(cls())).toEqual({
      accepted: false,
      text: NOT_ACCEPTED_TEXT,
    });
  });

  it("says that a missing class does not exist", () => {
    expect(classState(undefined)).toEqual({
      accepted: false,
      text: MISSING_CLASS_TEXT,
    });
  });
});

function server(
  namespace: string,
  name: string,
  className: string,
): DatabaseServer {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServer",
    metadata: { namespace, name },
    spec: { class: className, databaseServerConfig: name },
  };
}

const ids = (servers: DatabaseServer[]) =>
  servers.map((s) => `${s.metadata.namespace}/${s.metadata.name}`);

describe("serversOfClass", () => {
  it("keeps the servers of the class, sorted by namespace and name", () => {
    const servers = [
      server("team-b", "orders", "cloudnative-pg"),
      server("team-a", "search", "cloudnative-pg"),
      server("team-a", "billing", "managed-postgres"),
      server("team-a", "audit", "cloudnative-pg"),
    ];
    expect(ids(serversOfClass(servers, "cloudnative-pg"))).toEqual([
      "team-a/audit",
      "team-a/search",
      "team-b/orders",
    ]);
  });

  it("gives no servers for a class that no server names", () => {
    expect(
      serversOfClass([server("team-a", "orders", "cloudnative-pg")], "other"),
    ).toEqual([]);
  });

  it("leaves the order of its input as it is", () => {
    const servers = [
      server("team-b", "orders", "cloudnative-pg"),
      server("team-a", "audit", "cloudnative-pg"),
    ];
    serversOfClass(servers, "cloudnative-pg");
    expect(ids(servers)).toEqual(["team-b/orders", "team-a/audit"]);
  });
});

function withSettings(
  name: string,
  parametersRef?: DatabaseServerClass["spec"]["parametersRef"],
): DatabaseServerClass {
  return {
    ...cls(),
    metadata: { name },
    spec: {
      controller: "camunda.io/cloudnative-pg",
      ...(parametersRef && { parametersRef }),
    },
  };
}

const settings = {
  group: "providers.camunda.io",
  kind: KNOWN_SETTINGS_KIND,
  name: "default",
};

describe("classesOfSettings", () => {
  it("matches group, kind, and name, sorted by name", () => {
    const classes = [
      withSettings("large", settings),
      withSettings("other-name", { ...settings, name: "tuned" }),
      withSettings("other-kind", { ...settings, kind: "OtherSettings" }),
      withSettings("other-group", { ...settings, group: "example.com" }),
      withSettings("no-settings"),
      withSettings("cloudnative-pg", settings),
    ];
    expect(
      classesOfSettings(classes, settings).map((c) => c.metadata.name),
    ).toEqual(["cloudnative-pg", "large"]);
  });

  it("gives no classes when no class names the object", () => {
    expect(
      classesOfSettings([withSettings("cloudnative-pg", settings)], {
        ...settings,
        name: "missing",
      }),
    ).toEqual([]);
  });
});

describe("settingsHref", () => {
  it("links CloudNativePGSettings and returns undefined for another kind or group", () => {
    expect(settingsHref(settings)).toBe(
      "/setup/database-class-settings/CloudNativePGSettings/default",
    );
    expect(settingsHref({ ...settings, name: "a b" })).toBe(
      "/setup/database-class-settings/CloudNativePGSettings/a%20b",
    );
    expect(
      settingsHref({
        group: "example.com",
        kind: "ManagedPostgresSettings",
        name: "production",
      }),
    ).toBeUndefined();
    expect(
      settingsHref({ ...settings, kind: "OtherSettings" }),
    ).toBeUndefined();
    expect(settingsHref({ ...settings, group: "example.com" })).toBeUndefined();
  });
});
