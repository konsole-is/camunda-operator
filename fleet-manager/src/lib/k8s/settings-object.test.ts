import http from "node:http";
import type { AddressInfo } from "node:net";
import { KubeConfig } from "@kubernetes/client-node";
import { parse } from "yaml";
import { afterAll, beforeAll, beforeEach, describe, expect, it } from "vitest";
import { readSettingsObject } from "./settings-object";

// The fake API server answers each path of routes, and 404 for any other
// path, after delayMs. seen holds each path that it got.
let server: http.Server;
let kc: KubeConfig;
let routes: Record<string, { status: number; body: unknown }>;
let seen: string[];
let delayMs: number;

beforeAll(async () => {
  server = http.createServer((request, response) => {
    seen.push(request.url ?? "");
    const route = routes[request.url ?? ""] ?? {
      status: 404,
      body: {
        kind: "Status",
        code: 404,
        message: "the server could not find the requested resource",
      },
    };
    setTimeout(() => {
      response.writeHead(route.status, { "Content-Type": "application/json" });
      response.end(JSON.stringify(route.body));
    }, delayMs);
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  const { port } = server.address() as AddressInfo;
  kc = new KubeConfig();
  kc.loadFromOptions({
    clusters: [
      { name: "c", server: `http://127.0.0.1:${port}`, skipTLSVerify: true },
    ],
    users: [{ name: "u" }],
    contexts: [{ name: "x", cluster: "c", user: "u" }],
    currentContext: "x",
  });
});

afterAll(async () => {
  await new Promise((resolve) => server.close(resolve));
});

const GROUP = "/apis/example.com";
const VERSION = "/apis/example.com/v1beta1";
const OBJECT = "/apis/example.com/v1beta1/managedpostgressettings/production";

const settings = {
  apiVersion: "example.com/v1beta1",
  kind: "ManagedPostgresSettings",
  metadata: {
    name: "production",
    managedFields: [{ manager: "helm", operation: "Apply" }],
  },
  spec: { instanceClass: "db.t4g.medium" },
};

const ok = (body: unknown) => ({ status: 200, body });
const status = (code: number) => ({
  status: code,
  body: { kind: "Status", code, message: `answer ${code}` },
});

beforeEach(() => {
  seen = [];
  delayMs = 0;
  routes = {
    [GROUP]: ok({ preferredVersion: { version: "v1beta1" } }),
    [VERSION]: ok({
      resources: [
        {
          name: "managedpostgressettings/status",
          kind: "ManagedPostgresSettings",
          namespaced: false,
        },
        {
          name: "managedpostgressettings",
          kind: "ManagedPostgresSettings",
          namespaced: false,
        },
      ],
    }),
    [OBJECT]: ok(settings),
  };
});

const ref = {
  group: "example.com",
  kind: "ManagedPostgresSettings",
  name: "production",
};

describe("readSettingsObject", () => {
  it("reads the object of the preferred version as YAML without managedFields", async () => {
    const read = await readSettingsObject(ref, kc);

    expect(read).toMatchObject({ ref, state: "read" });
    if (read.state !== "read") throw new Error(read.state);
    expect(parse(read.yaml)).toEqual({
      ...settings,
      metadata: { name: "production" },
    });
    expect(Number.isNaN(Date.parse(read.readAt))).toBe(false);
    expect(seen).toEqual([GROUP, VERSION, OBJECT]);
  });

  it("reads the kind in another version when the preferred version does not serve it", async () => {
    routes[GROUP] = ok({
      preferredVersion: { version: "v1" },
      versions: [{ version: "v1" }, { version: "v1beta1" }],
    });
    routes["/apis/example.com/v1"] = ok({
      resources: [{ name: "others", kind: "Other", namespaced: false }],
    });

    expect(await readSettingsObject(ref, kc)).toMatchObject({
      ref,
      state: "read",
    });
    expect(seen).toEqual([GROUP, "/apis/example.com/v1", VERSION, OBJECT]);
  });

  it("ends the whole read within the timeout, not each request", async () => {
    // Each answer comes within the timeout, the three together do not.
    delayMs = 150;

    const read = await readSettingsObject(ref, kc, 400);

    expect(read).toMatchObject({
      ref,
      state: "failed",
      message: expect.stringMatching(/did not answer/),
    });
  });

  it("says that a group that the API server does not serve is not installed", async () => {
    delete routes[GROUP];

    expect(await readSettingsObject(ref, kc)).toEqual({
      ref,
      state: "not-installed",
    });
  });

  it("says that a kind that the group does not serve is not installed", async () => {
    expect(
      await readSettingsObject({ ...ref, kind: "OtherSettings" }, kc),
    ).toEqual({
      ref: { ...ref, kind: "OtherSettings" },
      state: "not-installed",
    });
  });

  it("does not read an object of a namespaced kind", async () => {
    routes[VERSION] = ok({
      resources: [
        {
          name: "managedpostgressettings",
          kind: "ManagedPostgresSettings",
          namespaced: true,
        },
      ],
    });

    expect(await readSettingsObject(ref, kc)).toEqual({
      ref,
      state: "namespaced",
    });
    expect(seen).not.toContain(OBJECT);
  });

  it("says that an object that does not exist is missing", async () => {
    delete routes[OBJECT];

    expect(await readSettingsObject(ref, kc)).toEqual({
      ref,
      state: "missing",
    });
  });

  it("says that the fleet manager has no right when the API server answers 403", async () => {
    routes[OBJECT] = status(403);

    expect(await readSettingsObject(ref, kc)).toEqual({
      ref,
      state: "forbidden",
    });
  });

  it("gives the message of any other failure", async () => {
    routes[OBJECT] = status(500);

    expect(await readSettingsObject(ref, kc)).toEqual({
      ref,
      state: "failed",
      message: "answer 500",
    });
  });

  it.each([
    { group: "", kind: "ConfigMap", name: "settings" },
    { group: "", kind: "Secret", name: "postgres-admin" },
    { group: "example.com", kind: "Secret", name: "postgres-admin" },
    { group: "../api/v1/namespaces/default/secrets", kind: "X", name: "a" },
    { group: "example.com", kind: "ManagedPostgresSettings", name: "../x" },
  ])("sends no request for the refused reference %o", async (refused) => {
    const read = await readSettingsObject(refused, kc);

    expect(read.state).toBe("refused");
    expect(seen).toEqual([]);
  });
});
