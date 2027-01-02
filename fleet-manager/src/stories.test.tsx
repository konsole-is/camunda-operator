// @vitest-environment jsdom
import path from "node:path";
import type { Meta } from "@storybook/nextjs-vite";
import {
  isExportStory,
  storyNameFromExport,
  toId,
} from "storybook/internal/csf";
import { describe, expect, it } from "vitest";

type StoriesModule = { default?: Meta };

const csf = Object.entries(
  import.meta.glob<StoriesModule>("./components/**/*.stories.tsx", {
    eager: true,
  }),
);

describe("the Storybook stories", () => {
  it("keeps the links to the dashboard examples valid", () => {
    const ids = csf.flatMap(([, { default: meta, ...stories }]) => {
      if (!meta?.title) return [];
      const componentId = meta.id ?? meta.title;
      return Object.keys(stories)
        .filter((name) => isExportStory(name, meta))
        .map((name) => toId(componentId, storyNameFromExport(name)));
    });
    for (const example of [
      "fleet",
      "compact",
      "cluster",
      "healthy",
      "backups",
      "settings",
      "topology",
      "operate",
      "claim",
      "claim-diff",
      "review",
      "endpoints",
      "planes",
      "plane",
    ]) {
      expect(ids).toContain(`concepts-dashboard--${example}`);
    }
  });

  it("gives each stories file the title of its directory and a component name", () => {
    expect(csf.length).toBeGreaterThan(0);
    for (const [file, module] of csf) {
      const directory = path.dirname(file).replace(/^\.\/components\//, "");
      expect(module.default?.title ?? "", file).toMatch(
        new RegExp(`^${directory}/[^/]+$`),
      );
    }
  });

  it("has a story for each shared component of the fleet pages", () => {
    const components = new Set(
      csf.map(([, module]) => module.default?.title?.split("/").at(-1)),
    );
    for (const name of [
      "ClusterHeader",
      "UnmanagedBanner",
      "ActivityBanner",
      "TopologyView",
      "EndpointsTab",
      "ClaimTab",
      "TopologyChangePanel",
      "Claim editor",
      "WaitingPanel",
      "ComponentCards",
      "OverviewConditions",
      "ComponentDetail",
      "RequestOverview",
      "BuiltinStorage",
      "PartitionTable",
      "DetailMetrics",
      "DetailLogs",
      "DetailEvents",
      "BackupsTab",
      "BackupActions",
      "ComponentSettings",
      "SettingsEditor",
      "SelectionSettingsEditor",
      "Badge",
      "Button",
      "Checkbox",
      "Dialog",
      "Input",
      "Popover",
      "Select",
      "Table",
      "Tabs",
      "Tooltip",
      "DataTable",
      "EnvEditor",
      "KeyValueEditor",
      "ResourcesEditor",
      "SchedulingEditor",
      "SecretRefPicker",
      "YamlEditor",
      "SectionCards",
      "WizardStepper",
      "NamespacePicker",
      "DiffView",
      "ReviewPanel",
      "TypedConfirm",
      "InlineConfirm",
      "Toast",
      "FieldHelp",
      "ConditionsTable",
      "ConditionList",
      "StatusRows",
      "PodTable",
      "UsageBars",
      "MetricChart",
      "LogViewer",
      "EventList",
      "ProgressRows",
      "StatusChip",
      "StatusDot",
      "LockedField",
      "Logo",
      "TopNav",
      "ThemeSwitch",
      "SetupNav",
      "SetupBreadcrumb",
      "AppShell",
      "AccountMenu",
      "SetupLink",
      "SessionEndedBanner",
      "AccessSection",
      "GitLayoutPreview",
      "MetricsServerLine",
      "PermissionsTable",
      "FleetView",
      "AttentionPanel",
      "ComponentDots",
      "WarningSummary",
      "ClusterTable",
      "PlaneList",
      "PlanesTable",
      "NotAttachedChip",
      "PlaneCreateFlow",
      "EnvironmentList",
      "EnvironmentEditor",
      "SectionsTable",
      "OptionSettings",
      "TemplatePreview",
      "ImpactLine",
      "ConditionBadge",
      "CatalogPanel",
      "RegistrationList",
      "RegistrationDetail",
      "AboutTab",
      "HealthTab",
      "ContractTab",
      "PlaneContractTab",
      "ParametersTab",
      "GrantsTab",
      "UsedByTab",
      "ConnectionList",
      "UsersTable",
      "ConnectionDetail",
      "NamespacedSecretRefPicker",
      "PlatformList",
      "PlatformDetail",
      "AuthSection",
      "ImagesSection",
      "UsersSection",
      "PresetList",
      "CannotSetSection",
      "InheritingTable",
      "PresetDetail",
      "FactsList",
      "ImpactPreview",
      "RotateAction",
      "PresetEditor",
    ]) {
      expect(components).toContain(name);
    }
  });
});
