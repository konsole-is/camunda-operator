import { describe, expect, it } from "vitest";
import { overridesProblems, sizeProblems } from "./check";

// The cases of pkg/serversize/serversize_test.go, so that the fleet manager
// refuses what the operator refuses.
describe("sizeProblems", () => {
  it.each([
    ["no resources", { instanceClass: "db.t4g.medium" }],
    ["resources without amounts", { resources: {} }],
    ["an instance class of 63 characters", { instanceClass: "a".repeat(63) }],
    ["requests only", { resources: { requests: { cpu: "1", memory: "2Gi" } } }],
    ["limits only", { resources: { limits: { cpu: "1", memory: "2Gi" } } }],
    [
      "a limit equal to its request",
      {
        resources: {
          requests: { cpu: "1", memory: "2Gi" },
          limits: { cpu: "1000m", memory: "2048Mi" },
        },
      },
    ],
    [
      "a memory request without a memory limit",
      {
        resources: {
          requests: { cpu: "1", memory: "2Gi" },
          limits: { cpu: "2" },
        },
      },
    ],
    [
      "zero amounts",
      {
        resources: {
          requests: { cpu: "0", memory: "0" },
          limits: { cpu: "0", memory: "0" },
        },
      },
    ],
  ])("passes a valid size: %s", (_, size) => {
    expect(sizeProblems(size)).toEqual([]);
  });

  it.each([
    [
      "cpu",
      { resources: { requests: { cpu: "2" }, limits: { cpu: "500m" } } },
      [
        {
          field: "cpuLimit",
          message: "The CPU limit 500m is less than the CPU request 2.",
        },
      ],
    ],
    [
      "memory",
      {
        resources: { requests: { memory: "2Gi" }, limits: { memory: "1Gi" } },
      },
      [
        {
          field: "memoryLimit",
          message: "The memory limit 1Gi is less than the memory request 2Gi.",
        },
      ],
    ],
    [
      "both",
      {
        resources: {
          requests: { cpu: "2", memory: "2Gi" },
          limits: { cpu: "1", memory: "1Gi" },
        },
      },
      [
        {
          field: "cpuLimit",
          message: "The CPU limit 1 is less than the CPU request 2.",
        },
        {
          field: "memoryLimit",
          message: "The memory limit 1Gi is less than the memory request 2Gi.",
        },
      ],
    ],
    [
      "no form",
      {},
      [
        {
          field: "size",
          message: "A size needs CPU and memory, an instance class, or both.",
        },
      ],
    ],
    [
      "an instance class with a character the pattern refuses",
      { instanceClass: "db_t4g" },
      [{ field: "instanceClass", message: expect.stringMatching(/lowercase/) }],
    ],
    [
      "an uppercase instance class",
      { instanceClass: "DB.T4G.MEDIUM" },
      [{ field: "instanceClass", message: expect.stringMatching(/lowercase/) }],
    ],
    [
      "an instance class of 64 characters",
      { instanceClass: "a".repeat(64) },
      [
        {
          field: "instanceClass",
          message: "The instance class has 64 characters. The most is 63.",
        },
      ],
    ],
    [
      "a negative request alone",
      { resources: { requests: { cpu: "-1" } } },
      [{ field: "cpuRequest", message: "The CPU request -1 is less than 0." }],
    ],
    [
      "a negative limit alone",
      { resources: { limits: { memory: "-1Gi" } } },
      [
        {
          field: "memoryLimit",
          message: "The memory limit -1Gi is less than 0.",
        },
      ],
    ],
    [
      "a negative request and a negative limit",
      {
        resources: { requests: { memory: "-2Gi" }, limits: { cpu: "-500m" } },
      },
      [
        {
          field: "memoryRequest",
          message: "The memory request -2Gi is less than 0.",
        },
        { field: "cpuLimit", message: "The CPU limit -500m is less than 0." },
      ],
    ],
    [
      "a value that is not a quantity",
      { resources: { requests: { memory: "two gigs" } } },
      [
        {
          field: "memoryRequest",
          message:
            "The memory request two gigs is not an amount, such as 500m, 2, or 4Gi.",
        },
      ],
    ],
    [
      "an exponent of more than two digits",
      { resources: { requests: { cpu: `1e${"9".repeat(309)}` } } },
      [
        {
          field: "cpuRequest",
          message: `The CPU request 1e${"9".repeat(309)} is not an amount, such as 500m, 2, or 4Gi.`,
        },
      ],
    ],
    [
      "a limit with the largest exponent against a request with the smallest",
      {
        resources: { requests: { cpu: "1e-99" }, limits: { cpu: "1e99" } },
      },
      [],
    ],
  ])("names each wrong value: %s", (_, size, want) => {
    expect(sizeProblems(size)).toEqual(want);
  });
});

describe("overridesProblems", () => {
  it("passes valid size values, and no overrides at all", () => {
    expect(
      overridesProblems({
        size: { resources: { requests: { cpu: "1" } } },
        instances: 3,
        storageSize: "20Gi",
        retentionDays: 36500,
      }),
    ).toEqual([]);
    expect(overridesProblems(undefined)).toEqual([]);
  });

  it.each([
    ["instances below 1", { instances: 0 }, "instances"],
    ["instances that are not whole", { instances: 1.5 }, "instances"],
    [
      "a storage size that is not a quantity",
      { storageSize: "big" },
      "storageSize",
    ],
    ["instances above the int32 range", { instances: 2147483648 }, "instances"],
    ["a retention of 0 days", { retentionDays: 0 }, "retentionDays"],
    [
      "a retention of more than 36500 days",
      { retentionDays: 36501 },
      "retentionDays",
    ],
    [
      "a size of the overrides",
      { size: { instanceClass: "A" } },
      "instanceClass",
    ],
  ])("names %s on its field", (_, overrides, field) => {
    expect(overridesProblems(overrides).map((p) => p.field)).toEqual([field]);
  });
});

describe("overridesProblems of a storage size", () => {
  it.each(["0", "-1Gi", "20Gi", "1e3", "0.5Ti"])(
    "passes %s, which the DatabaseServer schema takes",
    (storageSize) => {
      expect(overridesProblems({ storageSize })).toEqual([]);
    },
  );
});

describe("sizeProblems of amounts in mixed notations", () => {
  const limitAgainst = (request: string, limit: string) =>
    sizeProblems({
      resources: { requests: { memory: request }, limits: { memory: limit } },
    });

  it.each([
    ["700m", "0.7"],
    ["350m", "0.35"],
    ["2300m", "2.3"],
    ["0.134G", "134M"],
    ["1G", "1000M"],
    ["1e3", "1k"],
    ["1Ki", "1024"],
    ["1Gi", "1073741824"],
    ["1.5Gi", "1536Mi"],
    ["0.001", "1m"],
  ])("accepts a limit equal to its request: %s and %s", (request, limit) => {
    expect(limitAgainst(request, limit)).toEqual([]);
    expect(limitAgainst(limit, request)).toEqual([]);
  });

  it.each([
    ["0.5n", "0.4n"],
    ["0.4n", "1n"],
    ["1e-10", "1n"],
    ["1.0000000001", "1.000000001"],
    ["9Ei", "8Ei"],
    ["8Ei", "9223372036854775807"],
  ])(
    "accepts a limit that Kubernetes rounds or caps to its request: %s and %s",
    (request, limit) => {
      expect(limitAgainst(request, limit)).toEqual([]);
      expect(limitAgainst(limit, request)).toEqual([]);
    },
  );

  it("accepts a CPU request of 0.5n with a limit of 0.4n", () => {
    expect(
      sizeProblems({
        resources: { requests: { cpu: "0.5n" }, limits: { cpu: "0.4n" } },
      }),
    ).toEqual([]);
  });

  it.each([
    ["1.1n", "1n"],
    ["1.0000000011", "1.000000001"],
    ["8Ei", "9223372036854775806"],
  ])(
    "refuses a limit that stays below its request after the rounding: %s and %s",
    (request, limit) => {
      expect(limitAgainst(request, limit).map((p) => p.field)).toEqual([
        "memoryLimit",
      ]);
    },
  );

  it.each([
    ["700m", "0.701"],
    ["1G", "1Gi"],
    ["1e3", "1001"],
    ["1Gi", "1073741825"],
  ])("accepts a limit just above its request: %s and %s", (request, limit) => {
    expect(limitAgainst(request, limit)).toEqual([]);
  });

  it.each([
    ["700m", "0.699"],
    ["1Gi", "1G"],
    ["1e3", "999"],
    ["1Gi", "1073741823"],
  ])("refuses a limit just below its request: %s and %s", (request, limit) => {
    expect(limitAgainst(request, limit).map((p) => p.field)).toEqual([
      "memoryLimit",
    ]);
  });
});
