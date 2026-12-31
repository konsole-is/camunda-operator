// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  useControllerPods,
  useHealthHistory,
  useMetrics,
  usePartitions,
  usePodUsage,
  useWarnings,
} from "./use-observe";

const wrapper = ({ children }: { children: ReactNode }) => (
  <QueryClientProvider
    client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
  >
    {children}
  </QueryClientProvider>
);

function stubFetch(answer: () => Promise<Response>) {
  const fetchMock = vi.fn<(url: string) => Promise<Response>>(answer);
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

const usage = [
  { pod: "orders-zeebe-0", cpu: { usedCores: 1 }, memory: { usedBytes: 2 } },
];
const partitions = [{ partition: 1, followers: [], health: "unknown" }];

afterEach(() => vi.unstubAllGlobals());

it("asks only for the cluster identity and range for health history", async () => {
  const history = { prometheus: "notConfigured" };
  const fetchMock = stubFetch(async () => Response.json({ history }));
  const { result } = renderHook(
    () => useHealthHistory("team-a", "orders", "6h", "cluster-uid"),
    { wrapper },
  );
  await waitFor(() => expect(result.current).toEqual(history));
  const url = new URL(fetchMock.mock.calls[0][0], "http://x");
  expect(url.pathname).toBe("/api/health-history");
  expect(Object.fromEntries(url.searchParams)).toEqual({
    namespace: "team-a",
    cluster: "orders",
    range: "6h",
  });
});

it("ignores a late health answer for a previous cluster with the same name", async () => {
  const client = new QueryClient();
  const old = Promise.withResolvers<Response>();
  const history = { prometheus: "notConfigured" };
  const fetch = stubFetch(async () => Response.json({ history }));
  fetch.mockReturnValueOnce(old.promise);
  const { result, rerender } = renderHook(
    (uid: string) => useHealthHistory("team-a", "orders", "6h", uid),
    {
      initialProps: "old",
      wrapper: ({ children }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
      ),
    },
  );
  rerender("replacement");
  expect(fetch).toHaveBeenCalledTimes(2);
  await waitFor(() => expect(result.current).toEqual(history));
  old.resolve(Response.json({ history: { prometheus: "unavailable" } }));
  await waitFor(() => expect(client.isFetching()).toBe(0));
  expect(result.current).toEqual(history);
});

describe("usePodUsage", () => {
  it("asks /api/usage for the namespace and the selector", async () => {
    const fetchMock = stubFetch(async () => Response.json({ usage }));

    const { result } = renderHook(
      () => usePodUsage("team-a", "camunda.io/cluster=orders"),
      { wrapper },
    );

    await waitFor(() => expect(result.current).toEqual(usage));
    const url = new URL(String(fetchMock.mock.calls[0][0]), "http://x");
    expect(url.pathname).toBe("/api/usage");
    expect(Object.fromEntries(url.searchParams)).toEqual({
      namespace: "team-a",
      selector: "camunda.io/cluster=orders",
    });
  });

  it("is undefined before the first answer", () => {
    stubFetch(() => new Promise(() => {}));

    const { result } = renderHook(() => usePodUsage("team-a", "a=b"), {
      wrapper,
    });

    expect(result.current).toBeUndefined();
  });

  it("gives the unavailable of the answer", async () => {
    stubFetch(async () => Response.json({ usage: "unavailable" }));

    const { result } = renderHook(() => usePodUsage("team-a", "a=b"), {
      wrapper,
    });

    await waitFor(() => expect(result.current).toBe("unavailable"));
  });

  it("is unavailable on an answer other than 200", async () => {
    stubFetch(async () => new Response("no", { status: 502 }));

    const { result } = renderHook(() => usePodUsage("team-a", "a=b"), {
      wrapper,
    });

    await waitFor(() => expect(result.current).toBe("unavailable"));
  });

  it("is unavailable when the fetch fails", async () => {
    stubFetch(async () => {
      throw new TypeError("network");
    });

    const { result } = renderHook(() => usePodUsage("team-a", "a=b"), {
      wrapper,
    });

    await waitFor(() => expect(result.current).toBe("unavailable"));
  });
});

describe("usePartitions", () => {
  it("asks /api/partitions for the namespace and the name", async () => {
    const fetchMock = stubFetch(async () => Response.json({ partitions }));

    const { result } = renderHook(() => usePartitions("team-a", "orders"), {
      wrapper,
    });

    await waitFor(() => expect(result.current).toEqual(partitions));
    const url = new URL(String(fetchMock.mock.calls[0][0]), "http://x");
    expect(url.pathname).toBe("/api/partitions");
    expect(Object.fromEntries(url.searchParams)).toEqual({
      namespace: "team-a",
      name: "orders",
    });
  });

  it("is unavailable on a 404", async () => {
    stubFetch(async () => new Response("gone", { status: 404 }));

    const { result } = renderHook(() => usePartitions("team-a", "orders"), {
      wrapper,
    });

    await waitFor(() => expect(result.current).toBe("unavailable"));
  });

  it("is unavailable when the fetch fails", async () => {
    stubFetch(async () => {
      throw new TypeError("network");
    });

    const { result } = renderHook(() => usePartitions("team-a", "orders"), {
      wrapper,
    });

    await waitFor(() => expect(result.current).toBe("unavailable"));
  });
});

describe("useMetrics", () => {
  it.each([
    { cluster: "orders", component: "zeebe" as const },
    { cluster: "orders", component: "storage" as const },
    { request: "orders-secondary-storage" },
  ])(
    "drops cached charts when the cluster or server changes for %o",
    async (source) => {
      const client = new QueryClient();
      const fetchMock = stubFetch(async () =>
        Response.json({
          metrics: { prometheus: "answered", charts: [], errors: [] },
        }),
      );
      const { result, rerender } = renderHook(
        (storageKey: string) =>
          useMetrics("team-a", { ...source, storageKey }, "6h"),
        {
          initialProps: "old-pg",
          wrapper: ({ children }) => (
            <QueryClientProvider client={client}>
              {children}
            </QueryClientProvider>
          ),
        },
      );
      await waitFor(() =>
        expect(result.current).toHaveProperty("prometheus", "answered"),
      );
      rerender("new-pg");
      expect(result.current).toBeUndefined();
      await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
      const urls = fetchMock.mock.calls.map(([url]) => url);
      expect(urls[0]).toBe(urls[1]);
      expect(urls[0]).not.toMatch(/old-pg|new-pg|storageKey/);
    },
  );

  it("asks /api/metrics for the namespace, the component ref, and the range", async () => {
    const fetchMock = stubFetch(async () =>
      Response.json({ metrics: { prometheus: "unavailable" } }),
    );

    renderHook(
      () =>
        useMetrics("team-a", { cluster: "orders", component: "zeebe" }, "6h"),
      { wrapper },
    );

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "/api/metrics?namespace=team-a&cluster=orders&component=zeebe&range=6h",
        { cache: "no-store" },
      ),
    );
  });

  it("asks /api/metrics for a request ref", async () => {
    const fetchMock = stubFetch(async () =>
      Response.json({ metrics: { prometheus: "unavailable" } }),
    );

    renderHook(
      () => useMetrics("team-a", { request: "orders-backup-storage" }, "1h"),
      { wrapper },
    );

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "/api/metrics?namespace=team-a&request=orders-backup-storage&range=1h",
        { cache: "no-store" },
      ),
    );
  });

  it("gives the answer of the route", async () => {
    const metrics = { prometheus: "answered", charts: [], errors: [] };
    stubFetch(async () => Response.json({ metrics }));

    const { result } = renderHook(
      () => useMetrics("team-a", { request: "r" }, "1h"),
      { wrapper },
    );

    await waitFor(() => expect(result.current).toEqual(metrics));
  });

  it("is failed on an answer other than 200", async () => {
    stubFetch(async () => new Response("gone", { status: 404 }));

    const { result } = renderHook(
      () => useMetrics("team-a", { request: "r" }, "1h"),
      { wrapper },
    );

    await waitFor(() => expect(result.current).toBe("failed"));
  });

  it("is failed when the fetch fails", async () => {
    stubFetch(async () => {
      throw new TypeError("network");
    });

    const { result } = renderHook(
      () => useMetrics("team-a", { request: "r" }, "1h"),
      { wrapper },
    );

    await waitFor(() => expect(result.current).toBe("failed"));
  });

  it("asks nothing without a ref", async () => {
    const fetchMock = stubFetch(async () => Response.json({}));

    const { result } = renderHook(() => useMetrics("team-a", undefined, "1h"), {
      wrapper,
    });

    await new Promise((resolve) => setTimeout(resolve, 20));
    expect(fetchMock).not.toHaveBeenCalled();
    expect(result.current).toBeUndefined();
  });
});

describe("useWarnings", () => {
  const warnings = { clusters: {}, missing: ["metrics-server"] };

  it("polls the warnings route", async () => {
    const fetchMock = stubFetch(async () => Response.json({ warnings }));

    const { result } = renderHook(() => useWarnings(), { wrapper });

    await waitFor(() => expect(result.current).toEqual(warnings));
    expect(String(fetchMock.mock.calls[0][0])).toBe("/api/warnings");
  });

  it("is unavailable when the route refuses", async () => {
    stubFetch(async () => new Response("no", { status: 502 }));

    const { result } = renderHook(() => useWarnings(), { wrapper });

    await waitFor(() => expect(result.current).toBe("unavailable"));
  });

  it("is unavailable when the fetch fails", async () => {
    stubFetch(async () => {
      throw new TypeError("network");
    });

    const { result } = renderHook(() => useWarnings(), { wrapper });

    await waitFor(() => expect(result.current).toBe("unavailable"));
  });
});

describe("useControllerPods", () => {
  const controller = { namespace: "plugins", pods: ["rustfs-controller-0"] };

  it("asks /api/controller-pods for the registration and gives its answer", async () => {
    const fetchMock = stubFetch(async () => Response.json({ controller }));

    const { result } = renderHook(() => useControllerPods("rustfs-bucket"), {
      wrapper,
    });

    await waitFor(() => expect(result.current).toEqual(controller));
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/controller-pods?registration=rustfs-bucket",
      { cache: "no-store" },
    );
  });

  it("is unavailable on an answer other than 200", async () => {
    stubFetch(async () => new Response("no", { status: 404 }));

    const { result } = renderHook(() => useControllerPods("rustfs-bucket"), {
      wrapper,
    });

    await waitFor(() => expect(result.current).toBe("unavailable"));
  });

  it("asks nothing without a registration", async () => {
    const fetchMock = stubFetch(async () => Response.json({ controller }));

    const { result } = renderHook(() => useControllerPods(undefined), {
      wrapper,
    });

    await new Promise((resolve) => setTimeout(resolve, 20));
    expect(fetchMock).not.toHaveBeenCalled();
    expect(result.current).toBeUndefined();
  });
});
