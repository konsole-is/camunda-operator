import { describe, expect, it } from "vitest";
import {
  offerOf,
  overrideOf,
  sizeFacts,
  sizeOf,
  sizePartOf,
  withOffer,
  sizeFromParts,
  withOverride,
  withSize,
} from "./size";

const small = {
  name: "small",
  description: "For development.",
  size: { resources: { requests: { cpu: "1", memory: "2Gi" } } },
};
const large = {
  name: "large",
  size: { resources: { requests: { cpu: "4", memory: "16Gi" } } },
};
const managed = { name: "managed", size: { instanceClass: "db.t4g.medium" } };
const environment = {
  resources: { requests: { cpu: "2", memory: "4Gi" } },
  instanceClass: "db.t4g.large",
};

describe("sizeFromParts", () => {
  const empty = {
    cpuRequest: "",
    memoryRequest: "",
    cpuLimit: "",
    memoryLimit: "",
    instanceClass: "",
  };

  it("builds the size of the parts that are set", () => {
    expect(
      sizeFromParts({ ...empty, cpuRequest: "3", memoryRequest: "4Gi" }),
    ).toEqual({ resources: { requests: { cpu: "3", memory: "4Gi" } } });
    expect(sizeFromParts({ ...empty, instanceClass: "db.t4g.large" })).toEqual({
      instanceClass: "db.t4g.large",
    });
  });

  it("gives no size when every part is empty", () => {
    expect(sizeFromParts(empty)).toBeUndefined();
  });
});

describe("withSize", () => {
  it("writes the whole size, and keeps the other values", () => {
    expect(withSize({ storageSize: "20Gi" }, environment, small.size)).toEqual({
      size: small.size,
      storageSize: "20Gi",
    });
  });

  it("writes no size for the size of the environment, also in another key order", () => {
    expect(
      withSize({ size: small.size }, environment, {
        instanceClass: "db.t4g.large",
        resources: { requests: { memory: "4Gi", cpu: "2" } },
      }),
    ).toBeUndefined();
  });

  it("writes no size for no size", () => {
    expect(
      withSize({ size: small.size, instances: 2 }, environment, undefined),
    ).toEqual({ instances: 2 });
  });
});

describe("sizeOf", () => {
  it("takes the size of the overrides as a whole, else the size of the environment", () => {
    expect(sizeOf({ size: small.size }, environment)).toEqual(small.size);
    expect(sizeOf({ storageSize: "1Gi" }, environment)).toBe(environment);
    expect(sizeOf(undefined, undefined)).toBeUndefined();
  });
});

describe("sizePartOf", () => {
  it("reads a part, and gives undefined for one that is not there", () => {
    expect(sizePartOf(environment, "memoryRequest")).toBe("4Gi");
    expect(sizePartOf(environment, "cpuLimit")).toBeUndefined();
    expect(sizePartOf(undefined, "instanceClass")).toBeUndefined();
  });
});

describe("withOverride", () => {
  it("sets and removes instances, the storage size, and the retention, and keeps the size", () => {
    let overrides = withOverride({ size: small.size }, "storageSize", "20Gi");
    overrides = withOverride(overrides, "instances", 2);
    overrides = withOverride(overrides, "retentionDays", 7);
    expect(overrides).toEqual({
      size: small.size,
      storageSize: "20Gi",
      instances: 2,
      retentionDays: 7,
    });
    expect(overrideOf(overrides, "instances")).toBe(2);
    expect(
      withOverride({ instances: 2 }, "instances", undefined),
    ).toBeUndefined();
  });
});

describe("withOffer", () => {
  it("replaces the size as a whole with a copy of the size of the offer", () => {
    const overrides = withOffer(
      { size: { resources: { limits: { cpu: "8" } } }, storageSize: "20Gi" },
      small,
    );
    expect(overrides).toEqual({ size: small.size, storageSize: "20Gi" });
    expect(overrides?.size).not.toBe(small.size);
  });

  it("removes the size without an offer", () => {
    expect(withOffer({ size: small.size, instances: 2 }, undefined)).toEqual({
      instances: 2,
    });
  });
});

describe("offerOf", () => {
  it("finds the offer whose size the overrides hold, also one of an instance class only", () => {
    expect(offerOf({ size: large.size }, [small, large])).toBe(large);
    expect(offerOf(withOffer(undefined, managed), [small, managed])).toBe(
      managed,
    );
  });

  it("finds none for a size that no offer has, and for no size", () => {
    expect(
      offerOf({ size: { resources: { requests: { cpu: "3" } } } }, [small]),
    ).toBeUndefined();
    expect(offerOf({ storageSize: "1Gi" }, [small])).toBeUndefined();
  });
});

describe("sizeFacts", () => {
  it("gives the CPU, memory, and instance class that a size sets, in order", () => {
    expect(
      sizeFacts({
        instanceClass: "db.t4g.medium",
        resources: { limits: { memory: "4Gi" }, requests: { cpu: "1" } },
      }),
    ).toEqual([
      { label: "CPU", value: "1" },
      { label: "Memory limit", value: "4Gi" },
      { label: "Instance class", value: "db.t4g.medium" },
    ]);
  });
});
