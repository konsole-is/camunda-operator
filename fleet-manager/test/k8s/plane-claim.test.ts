import { randomUUID } from "node:crypto";
import { KubeConfig, KubernetesObjectApi } from "@kubernetes/client-node";
import { beforeAll, describe, expect, inject, it } from "vitest";
import type { Environment } from "@/generated/crds/environment";
import { EMPTY_ADMIN, EMPTY_MAIL } from "@/lib/planes/components";
import {
  EMPTY_PLANE_DRAFT,
  type PlaneContext,
  type PlaneDraft,
  planeClaimOf,
} from "@/lib/planes/draft";
import { directWriter } from "@/lib/write/writer";

const kc = new KubeConfig();
kc.loadFromFile(inject("kubeconfig"));
const api = KubernetesObjectApi.makeApiClient(kc);
const writer = directWriter(kc);
const namespace = `plane-${randomUUID().slice(0, 8)}`;

const ctx: PlaneContext = {
  environments: [
    {
      metadata: { name: "prod" },
      spec: {
        managementReleases: {
          allowed: ["plane-8-9", "plane-8-10"],
          default: "plane-8-9",
        },
      },
    } as Environment,
  ],
  platformConfigs: [],
  takenNames: [],
  namespaces: [{ name: namespace, environment: "prod" }],
  releases: [
    {
      metadata: { name: "plane-8-9" },
      spec: {
        identity: { version: "8.9.14" },
        console: { version: "8.9.133" },
        webModeler: { version: "8.9.15" },
        keycloak: { version: "26.6.4" },
      },
    },
    {
      metadata: { name: "plane-8-10" },
      spec: { identity: { version: "8.10.7" }, hub: { version: "8.10.9" } },
    },
  ],
  sections: [],
  registrations: [],
  accessRequests: [],
  authConfigs: [],
  planeClaims: [],
};

const url = (path: string) => `https://management.example.com${path}`;

const base = (name: string): PlaneDraft => ({
  ...EMPTY_PLANE_DRAFT,
  environment: "prod",
  name,
  namespace: { kind: "existing", name: namespace },
  storage: {
    "management-database": [
      {
        section: "management-database",
        registration: "existing-database-configs",
        parameters: {
          keycloak: "kc-db",
          identity: "id-db",
          webModeler: "wm-db",
        },
      },
    ],
  },
  urls: {
    keycloak: url("/auth"),
    identity: url("/identity"),
    console: url("/console"),
    webModeler: url("/modeler"),
    webModelerWebsockets: url("/modeler-ws"),
    hub: url("/hub"),
    hubWebsockets: url("/hub-ws"),
  },
});

const drafts: [string, PlaneDraft][] = [
  [
    "Keycloak with Console and Web Modeler",
    {
      ...base("plane-keycloak"),
      mode: "keycloak",
      admin: { ...EMPTY_ADMIN, username: "admin", email: "a@example.com" },
      console: true,
      webModeler: true,
      mail: {
        ...EMPTY_MAIL,
        smtpHost: "smtp.example.com",
        fromAddress: "modeler@example.com",
        credentialsSecret: "smtp",
      },
    },
  ],
  [
    "OIDC with Hub",
    {
      ...base("plane-hub"),
      releaseRef: "plane-8-10",
      mode: "oidc",
      admin: { ...EMPTY_ADMIN, claimName: "sub", claimValue: "42" },
      hub: true,
      mail: {
        ...EMPTY_MAIL,
        smtpHost: "smtp.example.com",
        fromAddress: "hub@example.com",
      },
    },
  ],
  [
    "OIDC",
    {
      ...base("plane-oidc"),
      mode: "oidc",
      admin: { ...EMPTY_ADMIN, claimName: "sub", claimValue: "42" },
    },
  ],
  [
    "External Keycloak",
    {
      ...base("plane-external"),
      mode: "externalKeycloak",
      externalKeycloak: {
        url: "https://keycloak.example.com/auth",
        realm: "camunda-platform",
        adminSecret: "kc-admin",
      },
      admin: {
        ...EMPTY_ADMIN,
        username: "admin",
        password: { name: "pw", key: "password" },
      },
    },
  ],
];

beforeAll(async () => {
  await api.create({
    apiVersion: "v1",
    kind: "Namespace",
    metadata: { name: namespace },
  });
});

describe("a plane claim of each identity mode passes the CRD rules of the API server", () => {
  it.each(drafts)("%s", async (_, draft) => {
    const preview = await writer.preview({
      intent: "x",
      apply: [planeClaimOf(draft, ctx)],
    });
    expect(preview.errors).toEqual([]);
  });
});
