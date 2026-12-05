import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { parse } from "yaml";
import {
  CLASS_SETTINGS_READ_LABEL,
  resourceOf,
  settingsRefusal,
} from "./settings-object";

describe("CLASS_SETTINGS_READ_LABEL", () => {
  it("is the label that the ClusterRole of the chart aggregates", () => {
    // Vitest runs in fleet-manager. The lines with a template hold only the
    // name, the labels, and the condition of the chart.
    const text = readFileSync(
      path.resolve("deploy/chart/clusterrole-class-settings.yaml"),
      "utf8",
    );
    const role = parse(
      text
        .split("\n")
        .filter((line) => !line.includes("{{"))
        .join("\n"),
    ) as {
      aggregationRule: {
        clusterRoleSelectors: { matchLabels: Record<string, string> }[];
      };
      rules: unknown[];
    };
    expect(role.aggregationRule.clusterRoleSelectors).toEqual([
      { matchLabels: { [CLASS_SETTINGS_READ_LABEL]: "true" } },
    ]);
    expect(role.rules).toEqual([]);
  });
});

describe("resourceOf", () => {
  it("picks the resource of the kind and skips its subresources", () => {
    expect(
      resourceOf(
        {
          resources: [
            { name: "widgets/status", kind: "Widget", namespaced: false },
            { name: "gadgets", kind: "Gadget", namespaced: false },
            { name: "widgets", kind: "Widget", namespaced: false },
          ],
        },
        "Widget",
      ),
    ).toEqual({ name: "widgets", namespaced: false });
  });

  it("says that a namespaced resource is namespaced", () => {
    expect(
      resourceOf(
        { resources: [{ name: "widgets", kind: "Widget", namespaced: true }] },
        "Widget",
      ),
    ).toEqual({ name: "widgets", namespaced: true });
  });

  it("finds nothing when only a subresource has the kind", () => {
    expect(
      resourceOf(
        {
          resources: [
            { name: "deployments/scale", kind: "Scale", namespaced: true },
          ],
        },
        "Scale",
      ),
    ).toBeUndefined();
  });

  it("finds nothing in a list without resources", () => {
    expect(resourceOf({}, "Widget")).toBeUndefined();
  });
});

describe("settingsRefusal", () => {
  it("lets the fleet manager read a cluster-scoped kind of a named group", () => {
    expect(
      settingsRefusal({
        group: "example.com",
        kind: "ManagedPostgresSettings",
        name: "production",
      }),
    ).toBeUndefined();
  });

  it("refuses a Secret in any group and each kind of the Kubernetes core API group", () => {
    const text =
      "The fleet manager does not read a Secret or a kind of the Kubernetes core API group (apiVersion: v1).";
    expect(settingsRefusal({ group: "", kind: "Secret", name: "a" })).toBe(
      text,
    );
    expect(
      settingsRefusal({ group: "example.com", kind: "Secret", name: "a" }),
    ).toBe(text);
    expect(settingsRefusal({ group: "", kind: "ConfigMap", name: "a" })).toBe(
      text,
    );
  });

  it("lets the fleet manager read a kind of core.camunda.io", () => {
    expect(
      settingsRefusal({
        group: "core.camunda.io",
        kind: "Widget",
        name: "default",
      }),
    ).toBeUndefined();
  });

  it("refuses a group or a name that does not fit into a path", () => {
    expect(
      settingsRefusal({ group: "a/b", kind: "Widget", name: "default" }),
    ).toBe("The group a/b is not the name of an API group.");
    expect(
      settingsRefusal({ group: "example.com", kind: "Widget", name: "a/b" }),
    ).toBe("The name a/b is not the name of an object.");
  });
});
