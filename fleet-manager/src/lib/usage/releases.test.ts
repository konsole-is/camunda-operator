import type { V1Namespace } from "@kubernetes/client-node";
import { describe, expect, it } from "vitest";
import type { Environment } from "@/generated/crds/environment";
import { ENVIRONMENT_LABEL } from "@/lib/labels";
import {
  type ReleaseUsageSources,
  type ReleaseUser,
  ownVersionServers,
  releaseSecretNamespaces,
  releaseUsage,
} from "./releases";

function user(namespace: string, name: string, releaseRef?: string) {
  return {
    metadata: { namespace, name },
    spec: { ...(releaseRef && { releaseRef }) },
  } satisfies ReleaseUser;
}

function sources(
  partial: Partial<ReleaseUsageSources> = {},
): ReleaseUsageSources {
  return {
    clusters: [],
    elasticsearchClusters: [],
    searchServers: [],
    databaseServers: [],
    claims: [],
    ...partial,
  };
}

function environment(name: string, allowed: string[] = []): Environment {
  return {
    apiVersion: "fleet.camunda.io/v1alpha1",
    kind: "Environment",
    metadata: { name },
    spec: { releases: { allowed } },
  };
}

function namespace(name: string, environment?: string): V1Namespace {
  return {
    metadata: {
      name,
      ...(environment && { labels: { [ENVIRONMENT_LABEL]: environment } }),
    },
  };
}

const empty = {
  clusters: [],
  elasticsearchClusters: [],
  searchServers: [],
  databaseServers: [],
  claims: [],
};

describe("releaseUsage", () => {
  it("lists the users of a release by kind, as <namespace>/<name>, sorted", () => {
    expect(
      releaseUsage(
        "r1",
        sources({
          clusters: [
            user("team-b", "billing", "r1"),
            user("team-a", "orders", "r1"),
          ],
          elasticsearchClusters: [user("team-a", "search", "r1")],
          databaseServers: [user("team-a", "db", "r2")],
          claims: [user("team-a", "orders", "r1")],
        }),
      ),
    ).toEqual({
      clusters: ["team-a/orders", "team-b/billing"],
      elasticsearchClusters: ["team-a/search"],
      searchServers: [],
      databaseServers: [],
      claims: ["team-a/orders"],
    });
  });

  it("ignores a resource without a releaseRef and an empty release name", () => {
    const all = sources({
      clusters: [user("team-a", "orders")],
      claims: [user("team-a", "orders")],
    });
    expect(releaseUsage("", all)).toEqual(empty);
    expect(releaseUsage("r1", all)).toEqual(empty);
  });

  it("counts a SearchServer whose releaseRef names the release", () => {
    expect(
      releaseUsage(
        "r1",
        sources({
          searchServers: [
            user("team-b", "search", "r1"),
            user("team-a", "search", "r1"),
            user("team-a", "other", "r2"),
          ],
        }),
      ),
    ).toEqual({ ...empty, searchServers: ["team-a/search", "team-b/search"] });
  });

  it("counts a server that sets its own version", () => {
    const pinned = {
      metadata: { namespace: "team-a", name: "search" },
      spec: { releaseRef: "r1", version: "9.2.4" },
    } satisfies ReleaseUser;
    expect(
      releaseUsage("r1", sources({ searchServers: [pinned] })).searchServers,
    ).toEqual(["team-a/search"]);
  });
});

describe("ownVersionServers", () => {
  const server = (name: string, releaseRef: string, version?: string) =>
    ({
      metadata: { namespace: "team-a", name },
      spec: { releaseRef, ...(version && { version }) },
    }) satisfies ReleaseUser;

  it("lists the servers of the release that set their own version, by kind, sorted", () => {
    expect(
      ownVersionServers(
        "r1",
        sources({
          searchServers: [
            server("search-b", "r1", "9.2.4"),
            server("search-a", "r1", "9.2.4"),
            server("follows", "r1"),
            server("other", "r2", "9.2.4"),
          ],
          databaseServers: [server("db", "r1", "17"), server("plain", "r1")],
        }),
      ),
    ).toEqual({
      searchServers: ["team-a/search-a", "team-a/search-b"],
      databaseServers: ["team-a/db"],
    });
  });

  it("lists no server for an empty release name", () => {
    expect(
      ownVersionServers(
        "",
        sources({ searchServers: [server("search", "", "9.2.4")] }),
      ),
    ).toEqual({ searchServers: [], databaseServers: [] });
  });
});

describe("releaseSecretNamespaces", () => {
  it("gives the namespaces of the users as the Secret namespaces", () => {
    expect(
      releaseSecretNamespaces("r1", {
        ...sources({
          clusters: [user("team-b", "billing", "r1")],
          claims: [user("team-a", "orders", "r1")],
          elasticsearchClusters: [user("team-a", "search", "r1")],
        }),
        environments: [environment("production", ["r1"])],
        namespaces: [namespace("team-orders", "production")],
      }),
    ).toEqual(["team-a", "team-b"]);
  });

  // A SearchServer and a DatabaseServer read only the version of their
  // engine from the release, never an env entry.
  it("gives no Secret namespace of a search server or a database server", () => {
    expect(
      releaseSecretNamespaces("r1", {
        ...sources({
          searchServers: [user("team-s", "search", "r1")],
          databaseServers: [user("team-d", "db", "r1")],
        }),
        environments: [environment("production", ["r1"])],
        namespaces: [namespace("team-orders", "production")],
      }),
    ).toEqual(["team-orders"]);
  });

  it("gives the namespaces of the environments that allow an unused release", () => {
    expect(
      releaseSecretNamespaces("r1", {
        ...sources(),
        environments: [
          environment("production", ["r1"]),
          environment("staging", ["r2"]),
        ],
        namespaces: [
          namespace("team-x", "staging"),
          namespace("team-orders", "production"),
          namespace("loose"),
        ],
      }),
    ).toEqual(["team-orders"]);
  });

  it("gives no Secret namespace for an unused release that no environment allows", () => {
    expect(
      releaseSecretNamespaces("r1", {
        ...sources(),
        environments: [environment("staging", ["r2"])],
        namespaces: [namespace("team-x", "staging")],
      }),
    ).toEqual([]);
  });
});
