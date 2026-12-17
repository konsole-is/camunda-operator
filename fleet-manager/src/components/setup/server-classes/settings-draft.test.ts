import { describe, expect, it } from "vitest";
import { LAST_APPLIED_ANNOTATION } from "@/lib/labels";
import { refKey } from "@/lib/write/refs";
import {
  changeCount,
  type Control,
  copyMap,
  filledMap,
  settingsUpdateChange,
  specFromControls,
  storageClassModeOf,
  storageClassOf,
} from "./settings-draft";

describe("specFromControls", () => {
  const controls: Control<{ a: string; b: string }>[] = [
    { draft: ["a"], path: ["x", "a"], value: (d) => d.a || undefined },
    { draft: ["b"], path: ["b"], value: (d) => d.b || undefined },
  ];

  it("writes only the paths of the controls that the draft changed", () => {
    expect(
      specFromControls(
        { x: { a: "1", keep: true }, b: "2" },
        { a: "", b: "2" },
        { a: "1", b: "2" },
        controls,
      ),
    ).toEqual({ x: { keep: true }, b: "2" });
  });

  it("adds the blocks above a field only to set a value", () => {
    expect(
      specFromControls({}, { a: "3", b: "" }, { a: "", b: "" }, controls),
    ).toEqual({ x: { a: "3" } });
    expect(
      specFromControls(
        { b: "2" },
        { a: "", b: "" },
        { a: "1", b: "2" },
        controls,
      ),
    ).toEqual({});
  });

  it("does not change base", () => {
    const base = { x: { a: "1" } };
    specFromControls(base, { a: "", b: "" }, { a: "1", b: "" }, controls);
    expect(base).toEqual({ x: { a: "1" } });
  });
});

describe("changeCount", () => {
  it("counts the top-level fields that differ", () => {
    expect(
      changeCount({ a: 1, b: { c: 2 } }, { a: 1, b: { c: 3 }, d: 4 }),
    ).toBe(2);
    expect(changeCount({}, {})).toBe(0);
  });
});

describe("settingsUpdateChange", () => {
  it("keeps the labels and annotations of base without the kubectl annotation, with the resourceVersion as precondition", () => {
    const change = settingsUpdateChange(
      "ECKSettings",
      {
        metadata: {
          name: "default",
          resourceVersion: "7",
          annotations: { [LAST_APPLIED_ANNOTATION]: "{}", team: "a" },
        },
        spec: {},
      },
      { storageClassName: "fast" },
      "Change the ECK settings default",
    );
    expect(change.intent).toBe("Change the ECK settings default");
    expect(change.apply).toEqual([
      {
        apiVersion: "providers.camunda.io/v1",
        kind: "ECKSettings",
        metadata: { name: "default", annotations: { team: "a" } },
        spec: { storageClassName: "fast" },
      },
    ]);
    expect(change.preconditions).toEqual({
      [refKey({ kind: "ECKSettings", name: "default" })]: "7",
    });
  });

  it("writes no annotations when only the kubectl annotation is set, and no precondition without a resourceVersion", () => {
    const change = settingsUpdateChange(
      "CloudNativePGSettings",
      {
        metadata: {
          name: "default",
          labels: { team: "a" },
          annotations: { [LAST_APPLIED_ANNOTATION]: "{}" },
        },
        spec: {},
      },
      {},
      "Change the CloudNativePG settings default",
    );
    expect(change.apply[0].metadata).toEqual({
      name: "default",
      labels: { team: "a" },
    });
    expect(change.preconditions).toBeUndefined();
  });
});

describe("the StorageClass modes", () => {
  it("reads a mode from storageClassName and writes it back", () => {
    expect(storageClassModeOf(undefined)).toBe("default");
    expect(storageClassModeOf("")).toBe("none");
    expect(storageClassModeOf("fast")).toBe("named");
    expect(storageClassOf("default", "fast")).toBeUndefined();
    expect(storageClassOf("none", "fast")).toBe("");
    expect(storageClassOf("named", "fast")).toBe("fast");
  });
});

describe("copyMap and filledMap", () => {
  it("copies a map, and gives undefined for an empty one", () => {
    const map = { a: "1" };
    expect(copyMap(map)).not.toBe(map);
    expect(copyMap(map)).toEqual(map);
    expect(copyMap(undefined)).toBeUndefined();
    expect(filledMap({})).toBeUndefined();
    expect(filledMap(map)).toBe(map);
  });
});
