import { describe, expect, it } from "vitest";
import { authConfigFrom } from "./config";

const required = {
  FLEET_EXTERNAL_URL: "https://fleet.example.com",
  FLEET_AUTH_ISSUER_URL: "https://login.example.com/realms/camunda",
  FLEET_AUTH_CLIENT_ID: "fleet-manager",
  FLEET_AUTH_CLIENT_SECRET: "s3cret-value",
  FLEET_AUTH_ADMIN_GROUP: "platform-admins",
};

const problemOf = (env: Record<string, string | undefined>): string => {
  try {
    authConfigFrom(env);
  } catch (error) {
    return (error as Error).message;
  }
  return "";
};

describe("authConfigFrom", () => {
  it("gives no configuration when no variable of the login is set", () => {
    expect(authConfigFrom({})).toBeUndefined();
  });

  it("reads an empty or blank variable as unset", () => {
    const empty = Object.fromEntries(
      Object.keys(required).map((name) => [name, ""]),
    );
    expect(authConfigFrom(empty)).toBeUndefined();
    expect(authConfigFrom({ FLEET_AUTH_ADMIN_GROUP: "  " })).toBeUndefined();
  });

  it("does not turn login on for the variables that have a default", () => {
    expect(
      authConfigFrom({
        FLEET_AUTH_GROUPS_CLAIM: "groups",
        FLEET_AUTH_SCOPES: "openid profile email",
      }),
    ).toBeUndefined();
  });

  it("fills in the groups claim and the scopes", () => {
    expect(authConfigFrom(required)).toEqual({
      externalUrl: "https://fleet.example.com",
      issuerUrl: "https://login.example.com/realms/camunda",
      clientId: "fleet-manager",
      clientSecret: "s3cret-value",
      adminGroup: "platform-admins",
      groupsClaim: "groups",
      scopes: "openid profile email",
    });
  });

  it("takes the optional variables when they are set", () => {
    expect(
      authConfigFrom({
        ...required,
        FLEET_AUTH_CLUSTER_MANAGER_GROUP: "camunda-operators",
        FLEET_AUTH_GROUPS_CLAIM: "roles",
        FLEET_AUTH_SCOPES: "openid email",
      }),
    ).toMatchObject({
      clusterManagerGroup: "camunda-operators",
      groupsClaim: "roles",
      scopes: "openid email",
    });
  });

  it("drops the line break that a Secret made from a file ends with", () => {
    expect(
      authConfigFrom({
        ...required,
        FLEET_AUTH_CLIENT_SECRET: "s3cret-value\n",
      })?.clientSecret,
    ).toBe("s3cret-value");
  });

  it.each(Object.keys(required))("refuses a login without %s", (name) => {
    expect(problemOf({ ...required, [name]: "" })).toContain(name);
  });

  it.each([...Object.keys(required), "FLEET_AUTH_CLUSTER_MANAGER_GROUP"])(
    "refuses %s as the only variable",
    (name) => {
      const value = name.endsWith("_URL") ? "https://a.example.com" : "value";
      expect(problemOf({ [name]: value })).toContain("is not set");
    },
  );

  it("names every missing variable at once", () => {
    const problem = problemOf({
      FLEET_AUTH_ISSUER_URL: required.FLEET_AUTH_ISSUER_URL,
    });
    expect(problem).toContain("FLEET_EXTERNAL_URL");
    expect(problem).toContain("FLEET_AUTH_CLIENT_ID");
    expect(problem).toContain("FLEET_AUTH_CLIENT_SECRET");
    expect(problem).toContain("FLEET_AUTH_ADMIN_GROUP");
  });

  it("removes the slash at the end of the external address", () => {
    expect(
      authConfigFrom({
        ...required,
        FLEET_EXTERNAL_URL: "https://fleet.example.com/",
      })?.externalUrl,
    ).toBe("https://fleet.example.com");
  });

  it.each([
    "http://fleet.example.com",
    "fleet.example.com",
    "https://fleet.example.com/fleet",
    "https://fleet.example.com?a=b",
    "https://fleet.example.com#a",
    "https://ada:pw@fleet.example.com",
  ])("refuses the external address %s", (value) => {
    expect(problemOf({ ...required, FLEET_EXTERNAL_URL: value })).toContain(
      "FLEET_EXTERNAL_URL",
    );
  });

  it.each([
    "http://login.example.com",
    "login.example.com",
    "https://login.example.com?a=b",
    "https://ada:pw@login.example.com",
  ])("refuses the issuer %s", (value) => {
    expect(problemOf({ ...required, FLEET_AUTH_ISSUER_URL: value })).toContain(
      "FLEET_AUTH_ISSUER_URL",
    );
  });

  it("refuses scopes without openid", () => {
    expect(
      problemOf({ ...required, FLEET_AUTH_SCOPES: "profile email" }),
    ).toContain("FLEET_AUTH_SCOPES");
  });

  it("holds no value of the client secret and no address in its message", () => {
    const problem = problemOf({
      ...required,
      FLEET_AUTH_ADMIN_GROUP: "",
      FLEET_EXTERNAL_URL: "https://ada:pw@fleet.example.com",
    });
    expect(problem).not.toContain("s3cret-value");
    expect(problem).not.toContain("pw");
  });
});
