import { describe, expect, it } from "vitest";
import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import type { ECKSettings } from "@/generated/crds/ecksettings";
import { classHref } from "./class-view";
import { classesHref, settingsHref } from "./classes";
import {
  classKindOfServer,
  DATABASE_CLASSES,
  SEARCH_CLASSES,
  SERVER_CLASS_KINDS,
  sourceKindsOf,
} from "./kinds";

const cnpg = (spec: CloudNativePGSettings["spec"]) =>
  ({ spec }) as CloudNativePGSettings;
const eck = (spec: ECKSettings["spec"]) => ({ spec }) as ECKSettings;

describe("DATABASE_CLASSES", () => {
  it("keeps the routes and the texts of the database pages", () => {
    expect(classesHref(DATABASE_CLASSES)).toBe("/setup/database-classes");
    expect(classHref(DATABASE_CLASSES, "cloudnative-pg")).toBe(
      "/setup/database-classes/cloudnative-pg",
    );
    expect(DATABASE_CLASSES.settingsSlug).toBe("database-class-settings");
    expect(DATABASE_CLASSES.label).toBe("Database classes");
    expect(DATABASE_CLASSES.emptyText).toBe("No database class yet.");
    expect(DATABASE_CLASSES.title).toBe("Database class");
    expect(DATABASE_CLASSES.intro).toBe(
      "A class names the controller that runs a PostgreSQL server, and the sizes that a new server can take.",
    );
    expect(DATABASE_CLASSES.settings.title).toBe("CloudNativePG settings");
  });

  it("links only the CloudNativePGSettings of providers.camunda.io to an editor", () => {
    const ref = {
      group: "providers.camunda.io",
      kind: "CloudNativePGSettings",
      name: "default",
    };
    expect(settingsHref(DATABASE_CLASSES, ref)).toBe(
      "/setup/database-class-settings/CloudNativePGSettings/default",
    );
    expect(
      settingsHref(DATABASE_CLASSES, { ...ref, kind: "ECKSettings" }),
    ).toBeUndefined();
  });

  it("gives the facts of the CloudNativePGSettings panel", () => {
    expect(
      DATABASE_CLASSES.settings.facts(
        cnpg({
          imageRepository: "registry.example.com/postgresql",
          archive: { baseBackupSchedule: "0 0 2 * * *" },
          parameters: { work_mem: "16MB", max_connections: "200" },
        }),
      ),
    ).toEqual([
      { label: "Image repository", value: "registry.example.com/postgresql" },
      { label: "Base backup schedule", value: "0 0 2 * * *" },
      { label: "PostgreSQL parameters", value: "2 parameters" },
    ]);
    expect(
      DATABASE_CLASSES.settings
        .facts(cnpg({ parameters: { work_mem: "16MB" } }))
        .map((f) => f.value),
    ).toEqual(["Not set", "Not set", "1 parameter"]);
    expect(
      DATABASE_CLASSES.settings.facts(cnpg({})).map((f) => f.value),
    ).toEqual(["Not set", "Not set", "None"]);
  });
});

describe("SEARCH_CLASSES", () => {
  it("gives the search pages their own routes and texts", () => {
    expect(classesHref(SEARCH_CLASSES)).toBe("/setup/search-classes");
    expect(classHref(SEARCH_CLASSES, "eck")).toBe("/setup/search-classes/eck");
    expect(SEARCH_CLASSES.label).toBe("Search classes");
    expect(SEARCH_CLASSES.title).toBe("Search class");
    expect(SEARCH_CLASSES.emptyText).toBe("No search class yet.");
    expect(SEARCH_CLASSES.intro).toBe(
      "A class names the controller that runs a search server, and the sizes that a new server can take.",
    );
  });

  it("links only the ECKSettings of providers.camunda.io to an editor", () => {
    expect(
      settingsHref(SEARCH_CLASSES, {
        group: "providers.camunda.io",
        kind: "ECKSettings",
        name: "default",
      }),
    ).toBe("/setup/search-class-settings/ECKSettings/default");
    expect(
      settingsHref(SEARCH_CLASSES, {
        group: "providers.camunda.io",
        kind: "CloudNativePGSettings",
        name: "default",
      }),
    ).toBeUndefined();
    expect(
      settingsHref(SEARCH_CLASSES, {
        group: "example.com",
        kind: "ECKSettings",
        name: "default",
      }),
    ).toBeUndefined();
  });

  it("gives the facts of the ECKSettings panel", () => {
    expect(
      SEARCH_CLASSES.settings.facts(
        eck({
          storageClassName: "fast",
          secureSettings: [{ secretName: "s3" }],
          persistentVolumeClaimRetentionPolicy: { whenDeleted: "Retain" },
        }),
      ),
    ).toEqual([
      { label: "StorageClass", value: "fast" },
      { label: "Keystore Secrets", value: "1 Secret" },
      { label: "Volumes on server delete", value: "Retain" },
    ]);
    expect(SEARCH_CLASSES.settings.facts(eck({})).map((f) => f.value)).toEqual([
      "Not set",
      "None",
      "Delete, the default",
    ]);
  });

  it("names an empty StorageClass and counts each keystore Secret", () => {
    expect(
      SEARCH_CLASSES.settings
        .facts(
          eck({
            storageClassName: "",
            secureSettings: [{ secretName: "s3" }, { secretName: "gcs" }],
            persistentVolumeClaimRetentionPolicy: { whenDeleted: "Delete" },
          }),
        )
        .map((f) => f.value),
    ).toEqual(["None: only volumes without a class", "2 Secrets", "Delete"]);
  });
});

describe("classKindOfServer", () => {
  it("finds the class kind of each server kind", () => {
    expect(classKindOfServer("SearchServer")).toBe(SEARCH_CLASSES);
    expect(classKindOfServer("DatabaseServer")).toBe(DATABASE_CLASSES);
  });
});

describe("sourceKindsOf", () => {
  it("gives the class kind, the server kind, and the settings kind, in that order", () => {
    expect(Object.entries(sourceKindsOf(DATABASE_CLASSES))).toEqual([
      ["classes", "DatabaseServerClass"],
      ["servers", "DatabaseServer"],
      ["settings", "CloudNativePGSettings"],
    ]);
    expect(Object.entries(sourceKindsOf(SEARCH_CLASSES))).toEqual([
      ["classes", "SearchServerClass"],
      ["servers", "SearchServer"],
      ["settings", "ECKSettings"],
    ]);
  });
});

describe("SERVER_CLASS_KINDS", () => {
  it("gives each kind its own slugs, so that no two pages share a path", () => {
    const slugs = SERVER_CLASS_KINDS.flatMap((k) => [
      k.classesSlug,
      k.settingsSlug,
    ]);
    expect(new Set(slugs).size).toBe(slugs.length);
  });
});
