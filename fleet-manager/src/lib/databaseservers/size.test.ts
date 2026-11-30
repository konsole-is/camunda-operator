import { describe, expect, it } from "vitest";
import {
  offerOf,
  sizeFacts,
  sizeFieldOf,
  withOffer,
  withSizeField,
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

describe("withSizeField", () => {
  it("sets each field at its place in the overrides", () => {
    let overrides = withSizeField(undefined, "cpuRequest", "1");
    overrides = withSizeField(overrides, "memoryRequest", "2Gi");
    overrides = withSizeField(overrides, "memoryLimit", "4Gi");
    overrides = withSizeField(overrides, "storageSize", "20Gi");
    overrides = withSizeField(overrides, "instances", 2);
    overrides = withSizeField(overrides, "retentionDays", 7);
    expect(overrides).toEqual({
      size: {
        resources: {
          requests: { cpu: "1", memory: "2Gi" },
          limits: { memory: "4Gi" },
        },
      },
      storageSize: "20Gi",
      instances: 2,
      retentionDays: 7,
    });
  });

  it("removes a cleared field and each object that it leaves empty", () => {
    const overrides = { size: { resources: { requests: { cpu: "1" } } } };
    expect(withSizeField(overrides, "cpuRequest", "")).toBeUndefined();
    expect(
      withSizeField({ ...overrides, instances: 2 }, "cpuRequest", undefined),
    ).toEqual({ instances: 2 });
  });

  it("keeps the other keys and does not change its input", () => {
    const overrides = Object.freeze({
      size: Object.freeze({ instanceClass: "db.t4g.medium" }),
      extra: true,
    });
    expect(withSizeField(overrides, "cpuRequest", "500m")).toEqual({
      size: {
        instanceClass: "db.t4g.medium",
        resources: { requests: { cpu: "500m" } },
      },
      extra: true,
    });
  });
});

describe("sizeFieldOf", () => {
  it("reads a field, and gives undefined for one that is not there", () => {
    const overrides = { size: { resources: { limits: { cpu: "2" } } } };
    expect(sizeFieldOf(overrides, "cpuLimit")).toBe("2");
    expect(sizeFieldOf(overrides, "cpuRequest")).toBeUndefined();
    expect(sizeFieldOf("not an object", "storageSize")).toBeUndefined();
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
    expect(withOffer({ size: small.size }, undefined)).toBeUndefined();
  });
});

describe("offerOf", () => {
  it("finds the offer whose size the overrides hold", () => {
    expect(offerOf({ size: large.size }, [small, large])).toBe(large);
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
