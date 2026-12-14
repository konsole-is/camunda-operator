// @vitest-environment jsdom
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent, { type UserEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import type { Resource } from "@/lib/k8s/kinds";
import {
  MANAGEMENT_AUTH_CONFIGS_UNREAD,
  NO_MANAGEMENT_AUTH_CONFIG,
} from "@/lib/clusters/attachments";
import {
  createCluster,
  previewClusterCreate,
} from "@/app/fleet/clusters/new/actions";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import { ENVIRONMENT_LABEL } from "@/lib/labels";
import type { WriteResult } from "@/lib/write/types";
import { fakeWriter } from "../../../test/fakes/writer";
import {
  type ClusterCreateData,
  ClusterCreateFlow,
} from "./cluster-create-flow";

// it gives each spec a user of its own that rejects its next step once
// the spec times out. Vitest does not stop the body of a spec that times
// out, and that body would go on typing and clicking in the next spec.
// user-event calls advanceTimers before each step.
const it = test.extend<{ user: UserEvent }>({
  user: async ({ signal }, provide) => {
    await provide(
      userEvent.setup({ advanceTimers: async () => signal.throwIfAborted() }),
    );
  },
});

vi.mock("@/lib/write/writer", () => import("../../../test/fakes/writer"));

const live = vi.hoisted(() => ({
  objects: {} as Record<string, unknown[]>,
  errors: {} as Record<string, string>,
  asked: new Set<string>(),
  fresh: new Set<string>(),
  overdue: new Set<string>(),
}));
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (kind: string, _opts: unknown, initial: unknown[]) => {
    live.asked.add(kind);
    return { items: live.objects[kind] ?? initial, error: live.errors[kind] };
  },
  useWatchesFresh: (lists: { kind: string }[]) =>
    lists.map((l) => live.fresh.has(l.kind)),
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists.map((l) => live.overdue.has(l.kind)),
  useResource: (kind: string, ref: { namespace?: string; name: string }) => {
    live.asked.add(kind);
    const item = (
      (live.objects[kind] ?? []) as {
        metadata: { namespace?: string; name: string };
      }[]
    ).find(
      (o) =>
        o.metadata.namespace === ref.namespace && o.metadata.name === ref.name,
    );
    return { item, error: live.errors[kind] };
  },
  useGitSync: () => "waiting",
  useGitGone: () => "waiting",
}));

beforeEach(() => {
  live.objects = {};
  live.errors = {};
  live.asked = new Set();
  live.fresh = new Set();
  live.overdue = new Set();
  fakeWriter.reset();
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const flowOf = (initial: ClusterCreateData) => (
  <ClusterCreateFlow
    initial={initial}
    mode={fakeWriter.mode}
    preview={previewClusterCreate}
    create={createCluster}
  />
);

const show = (initial: ClusterCreateData) =>
  render(flowOf(initial), { wrapper: GitPushesProvider });

const READY = (status: "True" | "False" = "True", message = "") => ({
  conditions: [
    {
      type: "Ready",
      status,
      reason: "Test",
      message,
      lastTransitionTime: "2026-10-30T00:00:00Z",
    },
  ],
});

function prod(
  namespaceCreation?: Resource<"Environment">["spec"]["namespaceCreation"],
): Resource<"Environment"> {
  return {
    apiVersion: "fleet.camunda.io/v1alpha1",
    kind: "Environment",
    metadata: { name: "prod" },
    spec: {
      displayName: "Production",
      sections: {
        access: { allowed: ["gateway", "internal"], default: "gateway" },
      },
      presets: { camundaCluster: ["small"] },
      releases: {
        allowed: ["camunda-8-8", "camunda-8-9"],
        default: "camunda-8-9",
      },
      platformConfigRef: "basic",
      ...(namespaceCreation && { namespaceCreation }),
    },
    status: READY(),
  };
}

const release = (name: string, version: string) =>
  ({
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaRelease",
    metadata: { name },
    spec: { version },
  }) as unknown as Resource<"CamundaRelease">;

const platformConfig = (name: string) =>
  ({
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaPlatformConfig",
    metadata: { name },
    spec: {},
  }) as unknown as Resource<"CamundaPlatformConfig">;

const managementAuthConfig = (name: string) =>
  ({
    apiVersion: "core.camunda.io/v1",
    kind: "ManagementAuthConfig",
    metadata: { name },
    spec: {},
  }) as unknown as Resource<"ManagementAuthConfig">;

const accessSection: Resource<"PluginSection"> = {
  apiVersion: "plugins.camunda.io/v1alpha1",
  kind: "PluginSection",
  metadata: { name: "access" },
  spec: {
    appliesTo: ["CamundaClusterClaim"],
    label: "Access",
    selection: "One",
    order: 60,
    emptyOptionLabel: "No access from outside",
  },
};

const backupSection: Resource<"PluginSection"> = {
  apiVersion: "plugins.camunda.io/v1alpha1",
  kind: "PluginSection",
  metadata: { name: "backup-storage" },
  spec: {
    appliesTo: ["CamundaClusterClaim"],
    label: "Backup storage",
    selection: "One",
    order: 40,
    emptyOptionLabel: "No backups",
  },
};

const gateway: Resource<"PluginRegistration"> = {
  apiVersion: "plugins.camunda.io/v1alpha1",
  kind: "PluginRegistration",
  metadata: { name: "gateway" },
  spec: {
    sections: ["access"],
    mode: "Optional",
    label: "Gateway",
    deletionPolicies: ["Delete"],
    serviceAccount: { name: "gateway", namespace: "plugins" },
    parameterValues: { hostnamePattern: "{name}.{namespace}.example.com" },
  },
  status: {
    conditions: ["Accepted", "Ready"].map((type) => ({
      type,
      status: "True" as const,
      reason: "Test",
      message: "",
      lastTransitionTime: "2026-10-30T00:00:00Z",
    })),
  },
};

const internal: Resource<"PluginRegistration"> = {
  ...gateway,
  metadata: { name: "internal" },
  spec: {
    ...gateway.spec,
    label: "Internal",
    parameterValues: {
      hostnamePattern: "{name}.{namespace}.internal.example.com",
    },
  },
};

function accessRequest(
  namespace: string,
  claim: string,
  url: string,
): Resource<"PluginRequest"> {
  return {
    apiVersion: "plugins.camunda.io/v1alpha1",
    kind: "PluginRequest",
    metadata: { namespace, name: `${claim}-access` },
    spec: {
      claimRef: { kind: "CamundaClusterClaim", name: claim },
      registration: "gateway",
      section: "access",
    },
    status: { outputs: { externalUrl: url } },
  } as unknown as Resource<"PluginRequest">;
}

const billingAccess = {
  apiVersion: "plugins.camunda.io/v1alpha1",
  kind: "PluginRequest",
  metadata: { namespace: "team-b", name: "billing-access" },
  spec: {
    claimRef: { kind: "CamundaClusterClaim", name: "billing" },
    registration: "gateway",
    section: "access",
  },
  status: { outputs: { externalUrl: "https://orders.team-a.example.com" } },
} as unknown as Resource<"PluginRequest">;

function data(over: Partial<ClusterCreateData> = {}): ClusterCreateData {
  return {
    environments: [prod()],
    namespaces: [
      { metadata: { name: "team-a", labels: { [ENVIRONMENT_LABEL]: "prod" } } },
    ],
    claims: [],
    clusters: [],
    presets: [
      {
        apiVersion: "core.camunda.io/v1",
        kind: "CamundaClusterPreset",
        metadata: { name: "small" },
        spec: { cluster: {} },
      },
    ],
    sections: [accessSection],
    registrations: [gateway, internal],
    accessRequests: [billingAccess],
    elasticsearchPresets: [],
    searchServerClasses: [],
    databaseServerClasses: [],
    searchConfigs: [],
    databaseConfigs: [],
    objectStorageConfigs: [],
    releases: [
      release("camunda-8-8", "8.8.4"),
      release("camunda-8-9", "8.9.9"),
    ],
    platformConfigs: [platformConfig("basic"), platformConfig("oidc")],
    managementAuthConfigs: [managementAuthConfig("central")],
    readErrors: [],
    ...over,
  };
}

const radio = (name: RegExp) =>
  screen.getByRole("radio", { name }) as HTMLInputElement;

const next = () =>
  screen.getByRole("button", { name: "Next" }) as HTMLButtonElement;

async function fillBasics(user: UserEvent, name: string) {
  await user.click(screen.getByRole("radio", { name: /Production/ }));
  await user.type(screen.getByRole("textbox", { name: "Name" }), name);
  await user.selectOptions(screen.getByRole("combobox"), "team-a");
  await user.click(screen.getByRole("radio", { name: /^small/ }));
}

const heading = (name: string) =>
  screen.queryByRole("heading", { level: 2, name });

// toStep fills step 1 and clicks Next until the step of label shows.
async function toStep(user: UserEvent, label: string, name = "search") {
  await fillBasics(user, name);
  for (let i = 0; i < 4 && !heading(label); i++) {
    if (next().disabled) break;
    await user.click(next());
  }
  expect(heading(label)).toBeTruthy();
}

const stepButton = (label: string) =>
  screen.getByRole("button", { name: new RegExp(label) });

// settingsRow is the button in the heading of the settings group of label
// on step 3, which opens and closes the group.
const settingsRow = (label: string) =>
  within(
    within(screen.getByRole("region", { name: `${label} settings` })).getByRole(
      "heading",
      { level: 3, name: label },
    ),
  ).getByRole("button");

// openSettings opens the settings group of label on step 3, which starts
// closed.
async function openSettings(user: UserEvent, label: string) {
  expect(settingsRow(label).getAttribute("aria-expanded")).toBe("false");
  await user.click(settingsRow(label));
}

const footer = () =>
  document.getElementById(next().getAttribute("aria-describedby") ?? "")
    ?.textContent ?? "";

describe("ClusterCreateFlow", () => {
  it("shows five steps", () => {
    show(data());
    const nav = screen.getByRole("navigation", { name: "Steps" });
    expect(
      within(nav)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual(
      [
        "Environment and name",
        "Storage and access",
        "Cluster settings",
        "Attachments",
        "Review",
      ].map((label) => expect.stringContaining(label)),
    );
  });

  it("puts the section headings of a step under the step heading", () => {
    show(data());
    const texts = (level: number) =>
      screen.getAllByRole("heading", { level }).map((h) => h.textContent);
    expect(texts(2)).toEqual(["Environment and name"]);
    expect(texts(3)).toEqual(
      expect.arrayContaining(["Environment", "Namespace", "Preset"]),
    );
  });

  it("shows the hosts of the default access option under the name", async ({
    user,
  }) => {
    show(data({ accessRequests: [] }));
    await fillBasics(user, "search");
    expect(screen.getByText("search.team-a.example.com")).toBeTruthy();
    expect(next().disabled).toBe(false);
  });

  it("blocks step 1 on a taken host", async ({ user }) => {
    show(data());
    await fillBasics(user, "orders");
    expect(
      screen.getAllByText(
        "The host orders.team-a.example.com is taken by team-b/billing. Choose another name.",
      ).length,
    ).toBeGreaterThan(0);
    expect(next().disabled).toBe(true);
  });

  it("shows no host line without an access section", async ({ user }) => {
    show(data({ sections: [] }));
    await fillBasics(user, "orders");
    expect(screen.queryByText(/example\.com/)).toBeNull();
    expect(next().disabled).toBe(false);
  });

  it("refuses a name that a claim has in the namespace", async ({ user }) => {
    show(
      data({
        sections: [],
        claims: [
          {
            apiVersion: "fleet.camunda.io/v1alpha1",
            kind: "CamundaClusterClaim",
            metadata: { namespace: "team-a", name: "orders" },
            spec: {},
          } as Resource<"CamundaClusterClaim">,
        ],
      }),
    );
    await fillBasics(user, "orders");
    expect(
      screen.getAllByText("The name orders is taken in this namespace.").length,
    ).toBeGreaterThan(0);
    expect(next().disabled).toBe(true);
  });

  it("refuses an environment that turns not ready after the pick", async ({
    user,
  }) => {
    const { rerender } = show(data());
    await fillBasics(user, "search");
    live.objects.Environment = [{ ...prod(), status: READY("False", "gone") }];
    rerender(flowOf(data()));
    expect(
      screen.getByText("The environment Production is not ready: gone"),
    ).toBeTruthy();
    expect(next().disabled).toBe(true);
  });

  it("blocks step 1 while a list cannot be read", async ({ user }) => {
    live.errors.CamundaClusterClaim = "forbidden";
    show(data({ sections: [] }));
    await fillBasics(user, "orders");
    expect(
      screen.getByText(
        "The fleet manager could not read the CamundaClusterClaim objects: forbidden",
      ),
    ).toBeTruthy();
    expect(next().disabled).toBe(true);
  });

  it("refuses a namespace that went away while step 1 was not shown", async ({
    user,
  }) => {
    const { rerender } = show(data({ sections: [] }));
    await fillBasics(user, "orders");
    await user.click(next());
    live.objects.Namespace = [];
    rerender(flowOf(data({ sections: [] })));
    await user.click(
      screen.getByRole("button", { name: /Environment and name/ }),
    );
    expect(screen.getAllByText("Choose a namespace").length).toBeGreaterThan(0);
    expect(next().disabled).toBe(true);
  });

  it("blocks Next on step 2 while step 1 has errors, and names step 1", async ({
    user,
  }) => {
    const { rerender } = show(data({ sections: [] }));
    await fillBasics(user, "orders");
    await user.click(next());
    live.objects.Namespace = [];
    rerender(flowOf(data({ sections: [] })));
    expect(next().disabled).toBe(true);
    expect(
      document.getElementById(next().getAttribute("aria-describedby")!)
        ?.textContent,
    ).toContain("Environment and name: Choose a namespace");
  });

  it("offers Back on the review step", async ({ user }) => {
    show(data({ sections: [] }));
    await fillBasics(user, "orders");
    for (let i = 0; i < 4; i++) await user.click(next());
    expect(screen.queryByRole("button", { name: "Next" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Back" }));
    expect(document.activeElement).toBe(
      screen.getByRole("heading", { level: 2, name: "Attachments" }),
    );
  });

  it("keeps the step 1 choices after Next and Back", async ({ user }) => {
    show(
      data({
        sections: [],
        environments: [prod({ allowed: true, requiredLabelKeys: ["team"] })],
      }),
    );
    await user.click(screen.getByRole("radio", { name: /Production/ }));
    await user.type(screen.getByRole("textbox", { name: "Name" }), "search");
    await user.click(screen.getByRole("radio", { name: "Create a namespace" }));
    // The claim name comes first; the name of the new namespace second.
    await user.type(
      screen.getAllByRole("textbox", { name: "Name" })[1],
      "team-search",
    );
    await user.type(screen.getByRole("textbox", { name: "team" }), "search");
    await user.click(screen.getByRole("radio", { name: /^small/ }));
    await user.click(next());
    expect(screen.queryByRole("textbox", { name: "Name" })).toBeNull();
    await user.click(
      screen.getByRole("button", { name: /Environment and name/ }),
    );
    const names = screen
      .getAllByRole("textbox", { name: "Name" })
      .map((i) => (i as HTMLInputElement).value);
    expect(names).toEqual(["search", "team-search"]);
    expect(
      (screen.getByRole("textbox", { name: "team" }) as HTMLInputElement).value,
    ).toBe("search");
    expect(
      (screen.getByRole("radio", { name: /^small/ }) as HTMLInputElement)
        .checked,
    ).toBe(true);
    expect(
      (screen.getByRole("radio", { name: /Production/ }) as HTMLInputElement)
        .checked,
    ).toBe(true);
    expect(next().disabled).toBe(false);
  });

  it("shows the sections of step 2 after step 1", async ({ user }) => {
    show(data({ sections: [accessSection, backupSection] }));
    await fillBasics(user, "search");
    await user.click(next());

    const legends = screen
      .getAllByRole("group")
      .map((g) => g.querySelector("legend")?.textContent);
    expect(legends).toEqual(
      expect.arrayContaining(["Backup storage", "Access"]),
    );
    expect(radio(/^Gateway/).checked).toBe(true);
  });

  it("shows the deletion default again once the pick that cannot keep goes", async ({
    user,
  }) => {
    const keeps = prod();
    keeps.spec.deletionPolicy = "Orphan";
    show(data({ environments: [keeps] }));
    await fillBasics(user, "search");
    await user.click(next());

    expect(
      screen.getByRole("group", { name: "When the cluster is deleted" }),
    ).toBeTruthy();
    expect(radio(/Keep the resources/).disabled).toBe(true);
    expect(radio(/Delete the resources/).checked).toBe(true);
    expect(screen.getByText("Gateway (Access)")).toBeTruthy();

    await user.click(radio(/No access from outside/));

    expect(radio(/Keep the resources/).checked).toBe(true);
  });

  it("checks the hosts of the picked access option", async ({ user }) => {
    const taken =
      "The host c1.team-a.internal.example.com is taken by team-b/x. Choose another name.";
    const requests = [
      accessRequest("team-b", "x", "https://c1.team-a.internal.example.com"),
    ];
    const { rerender } = show(data({ accessRequests: requests }));
    await fillBasics(user, "c1");
    await user.click(next());

    await user.click(radio(/^Internal/));
    expect(screen.getAllByText(taken).length).toBeGreaterThan(0);
    expect(next().disabled).toBe(true);

    await user.click(radio(/No access from outside/));
    expect(screen.queryByText(taken)).toBeNull();
    expect(next().disabled).toBe(false);

    live.objects.PluginRequest = [
      ...requests,
      accessRequest("team-c", "y", "https://c1.team-a.example.com"),
    ];
    rerender(flowOf(data({ accessRequests: requests })));
    await user.click(screen.getByRole("button", { name: "Back" }));
    expect(screen.queryByText(/is taken by/)).toBeNull();
    expect(next().disabled).toBe(false);
  });

  it("blocks step 1 on the taken host of the default option before step 2", async ({
    user,
  }) => {
    show(
      data({
        accessRequests: [
          accessRequest("team-c", "y", "https://c1.team-a.example.com"),
        ],
      }),
    );
    await fillBasics(user, "c1");

    expect(next().disabled).toBe(true);
  });

  it("keeps the step 2 picks after Back and Next", async ({ user }) => {
    show(data({ accessRequests: [] }));
    await fillBasics(user, "search");
    await user.click(next());
    await user.click(radio(/No access from outside/));

    await user.click(screen.getByRole("button", { name: "Back" }));
    await user.click(next());

    expect(radio(/No access from outside/).checked).toBe(true);
    expect(radio(/^Gateway/).checked).toBe(false);
  });

  it("clears the step 2 picks when the environment changes", async ({
    user,
  }) => {
    const staging = {
      ...prod(),
      metadata: { name: "staging" },
      spec: { ...prod().spec, displayName: "Staging" },
    };
    show(data({ environments: [prod(), staging], accessRequests: [] }));
    await fillBasics(user, "search");
    await user.click(next());
    await user.click(radio(/No access from outside/));
    await user.click(screen.getByRole("button", { name: "Back" }));

    await user.click(screen.getByRole("radio", { name: /Staging/ }));
    await user.click(screen.getByRole("radio", { name: /Production/ }));
    await user.selectOptions(screen.getByRole("combobox"), "team-a");
    await user.click(next());

    expect(radio(/^Gateway/).checked).toBe(true);
  });

  it("blocks step 2 when a storage config list cannot be read", async ({
    user,
  }) => {
    live.errors.SearchConfig = "forbidden";
    show(data({ accessRequests: [] }));
    await fillBasics(user, "search");
    expect(next().disabled).toBe(false);

    await user.click(next());

    expect(
      screen.getAllByText(
        "The fleet manager could not read the SearchConfig objects: forbidden",
      ).length,
    ).toBeGreaterThan(0);
    expect(next().disabled).toBe(true);
  });

  it("preselects the Default registration without an Environment", async ({
    user,
  }) => {
    const fallback = {
      ...gateway,
      spec: { ...gateway.spec, mode: "Default" as const },
    };
    show(
      data({
        environments: [],
        registrations: [fallback, internal],
        accessRequests: [],
      }),
    );
    await user.type(screen.getByRole("textbox", { name: "Name" }), "c1");
    await user.selectOptions(screen.getByRole("combobox"), "team-a");
    await user.click(screen.getByRole("radio", { name: /^small/ }));
    await user.click(next());

    expect(radio(/^Gateway/).checked).toBe(true);
    expect(radio(/^Internal/).checked).toBe(false);
  });

  it("blocks step 2 when a list that both steps read cannot be read", async ({
    user,
  }) => {
    show(data({ accessRequests: [] }));
    await fillBasics(user, "search");
    await user.click(next());
    expect(next().disabled).toBe(false);

    live.errors.PluginRegistration = "forbidden";
    await user.click(radio(/No access from outside/));

    expect(
      screen.getAllByText(
        "The fleet manager could not read the PluginRegistration objects: forbidden",
      ).length,
    ).toBeGreaterThan(0);
    expect(next().disabled).toBe(true);
  });

  it("drops the pick of a section that goes away, and blocks the step while the policy still requires that section", async ({
    user,
  }) => {
    const initial = data({
      sections: [accessSection, backupSection],
      environments: [
        {
          ...prod(),
          spec: {
            ...prod().spec,
            sections: {
              ...prod().spec.sections,
              "backup-storage": { allowed: ["internal"], required: true },
            },
          },
        },
      ],
      registrations: [
        gateway,
        {
          ...internal,
          spec: {
            ...internal.spec,
            sections: ["access", "backup-storage"],
          },
        },
      ],
      accessRequests: [],
    });
    const { rerender } = show(initial);
    await fillBasics(user, "search");
    await user.click(next());
    await user.click(
      within(screen.getByRole("group", { name: /Backup storage/ })).getByRole(
        "radio",
        { name: /^Internal/ },
      ),
    );
    expect(next().disabled).toBe(false);

    live.objects.PluginSection = [accessSection];
    rerender(flowOf(initial));

    expect(screen.queryByText(/Choose another option/)).toBeNull();
    // The claim controller counts a required section of the policy that no
    // PluginSection holds as one that applies to every claim.
    expect(
      screen.getByText(
        'section "backup-storage" is required, and the claim selects nothing in it',
      ),
    ).toBeTruthy();
    expect(next().disabled).toBe(true);
  });

  it("opens step 3 with the release and platform config of the environment", async ({
    user,
  }) => {
    show(data({ accessRequests: [] }));
    await toStep(user, "Cluster settings");
    expect(
      (screen.getByRole("combobox", { name: "Release" }) as HTMLSelectElement)
        .value,
    ).toBe("camunda-8-9");
    expect(
      (
        screen.getByRole("combobox", {
          name: "Platform config",
        }) as HTMLSelectElement
      ).value,
    ).toBe("basic");
    expect(next().disabled).toBe(false);
  });

  it("blocks step 3 without a platform config", async ({ user }) => {
    const without = prod();
    delete without.spec.platformConfigRef;
    show(data({ environments: [without], accessRequests: [] }));
    await toStep(user, "Cluster settings");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain("Cluster settings: Pick a platform config.");
  });

  it("blocks step 3, not step 1, while the releases cannot be read", async ({
    user,
  }) => {
    live.objects.CamundaRelease = [];
    live.errors.CamundaRelease = "forbidden";
    show(data({ accessRequests: [] }));
    await toStep(user, "Cluster settings");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "Cluster settings: The fleet manager could not read the CamundaRelease objects: forbidden",
    );
    expect(footer()).not.toContain("does not exist");
    expect(footer()).not.toContain("Environment and name:");
    expect(
      screen.getByRole("option", { name: "Could not read the releases" }),
    ).toBeTruthy();
  });

  it("blocks step 3 while the platform configs cannot be read, and names no platform config as missing", async ({
    user,
  }) => {
    live.objects.CamundaPlatformConfig = [];
    live.errors.CamundaPlatformConfig = "forbidden";
    show(data({ accessRequests: [] }));
    await toStep(user, "Cluster settings");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "Cluster settings: The fleet manager could not read the CamundaPlatformConfig objects: forbidden",
    );
    expect(footer()).not.toContain("does not exist");
    expect(
      screen.getByRole("option", {
        name: "Could not read the platform configs",
      }),
    ).toBeTruthy();
  });

  it("blocks step 4, not step 3, while the ManagementAuthConfigs cannot be read", async ({
    user,
  }) => {
    live.objects.ManagementAuthConfig = [];
    live.errors.ManagementAuthConfig = "forbidden";
    show(attachmentData());
    await toStep(user, "Attachments");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "Attachments: The fleet manager could not read the ManagementAuthConfig objects: forbidden",
    );
    expect(footer()).not.toContain("Cluster settings:");
    expect(screen.queryByText(NO_MANAGEMENT_AUTH_CONFIG)).toBeNull();
    expect(screen.getByText(MANAGEMENT_AUTH_CONFIGS_UNREAD)).toBeTruthy();
  });

  it("blocks step 3 on a failed server read of the releases while the watch has not answered", async ({
    user,
  }) => {
    show(
      data({
        accessRequests: [],
        releases: [],
        readErrors: [{ kind: "CamundaRelease", message: "forbidden" }],
      }),
    );
    await toStep(user, "Cluster settings");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "Cluster settings: The fleet manager could not read the CamundaRelease objects: forbidden",
    );
    expect(footer()).not.toContain("does not exist");
    expect(
      screen.getByRole("option", { name: "Could not read the releases" }),
    ).toBeTruthy();
  });

  it("blocks step 3 on a failed server read of the platform configs while the watch has not answered", async ({
    user,
  }) => {
    show(
      data({
        accessRequests: [],
        platformConfigs: [],
        readErrors: [{ kind: "CamundaPlatformConfig", message: "forbidden" }],
      }),
    );
    await toStep(user, "Cluster settings");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "Cluster settings: The fleet manager could not read the CamundaPlatformConfig objects: forbidden",
    );
    expect(footer()).not.toContain("does not exist");
  });

  it("blocks step 4 on a failed server read of the ManagementAuthConfigs while the watch has not answered", async ({
    user,
  }) => {
    show({
      ...attachmentData(),
      managementAuthConfigs: [],
      readErrors: [{ kind: "ManagementAuthConfig", message: "forbidden" }],
    });
    await toStep(user, "Attachments");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "Attachments: The fleet manager could not read the ManagementAuthConfig objects: forbidden",
    );
    expect(screen.queryByText(NO_MANAGEMENT_AUTH_CONFIG)).toBeNull();
    expect(screen.getByText(MANAGEMENT_AUTH_CONFIGS_UNREAD)).toBeTruthy();
  });

  it("forgets a failed server read once the watch sends the releases", async ({
    user,
  }) => {
    const initial = data({
      accessRequests: [],
      releases: [],
      readErrors: [{ kind: "CamundaRelease", message: "forbidden" }],
    });
    const { rerender } = show(initial);
    await toStep(user, "Cluster settings");
    expect(next().disabled).toBe(true);

    live.objects.CamundaRelease = [release("camunda-8-9", "8.9.9")];
    live.fresh.add("CamundaRelease");
    rerender(flowOf(initial));

    expect(footer()).not.toContain("could not read");
    expect(next().disabled).toBe(false);
  });

  it("blocks the flow on a failed server read of the registrations until the watch answers", async ({
    user,
  }) => {
    const initial = data({
      accessRequests: [],
      registrations: [],
      readErrors: [{ kind: "PluginRegistration", message: "forbidden" }],
    });
    const { rerender } = show(initial);
    await fillBasics(user, "search");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "The fleet manager could not read the PluginRegistration objects: forbidden",
    );

    live.objects.PluginRegistration = data().registrations;
    live.fresh.add("PluginRegistration");
    rerender(flowOf(initial));
    expect(footer()).not.toContain("could not read");
  });

  it("blocks the flow on a failed server read of the access requests until the watch answers", async ({
    user,
  }) => {
    const initial = data({
      accessRequests: [],
      readErrors: [{ kind: "PluginRequest", message: "forbidden" }],
    });
    const { rerender } = show(initial);
    await fillBasics(user, "search");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "The fleet manager could not read the PluginRequest objects: forbidden",
    );

    live.fresh.add("PluginRequest");
    rerender(flowOf(initial));
    expect(footer()).not.toContain("could not read");
  });

  it("keeps the step 3 and 4 picks after Back and Next", async ({ user }) => {
    show(attachmentData());
    await toStep(user, "Cluster settings");
    await user.selectOptions(
      screen.getByRole("combobox", { name: "Release" }),
      "camunda-8-8",
    );
    await user.click(next());
    await user.click(
      screen.getByRole("checkbox", { name: "Back up on a schedule" }),
    );

    await user.click(stepButton("Storage and access"));
    await user.click(next());
    expect(
      (screen.getByRole("combobox", { name: "Release" }) as HTMLSelectElement)
        .value,
    ).toBe("camunda-8-8");
    await user.click(next());
    expect(
      screen
        .getByRole("checkbox", { name: "Back up on a schedule" })
        .getAttribute("aria-checked"),
    ).toBe("true");
    expect(
      (
        screen.getByRole("textbox", {
          name: "Schedule (cron, UTC)",
        }) as HTMLInputElement
      ).value,
    ).toBe("0 2 * * *");
  });

  it("drops the typed Optimize URL once an access option fills it", async ({
    user,
  }) => {
    show(attachmentData());
    await toStep(user, "Storage and access");
    await user.click(radio(/No access from outside/));
    await user.click(next());
    await user.click(next());
    await user.click(screen.getByRole("checkbox", { name: "Attach Optimize" }));
    const typed = screen.getByRole("textbox", {
      name: "External URL",
    }) as HTMLInputElement;
    await user.click(typed);
    await user.paste("https://optimize.example.com");
    expect(typed.value).toBe("https://optimize.example.com");

    await user.click(stepButton("Storage and access"));
    await user.click(radio(/^Gateway/));
    await user.click(next());
    await user.click(next());

    // The locked row shows the URL of the draft first, so the typed URL
    // would show here while the draft still held it.
    const group = screen.getByRole("group", { name: "External URL" });
    expect(within(group).getByText("Filled by Access")).toBeTruthy();
    expect(
      within(group).getByText("Known once the access option is ready"),
    ).toBeTruthy();
    expect(
      within(group).queryByText("https://optimize.example.com"),
    ).toBeNull();
  });

  it("drops a whole cluster value once an access option fills it", async ({
    user,
  }) => {
    show(attachmentData());
    await toStep(user, "Storage and access");
    await user.click(radio(/No access from outside/));
    await user.click(next());
    await openSettings(user, "Whole cluster");
    const typed = screen.getByRole("textbox", {
      name: "externalUrl",
    }) as HTMLInputElement;
    await user.click(typed);
    await user.paste("https://orders.example.com");
    expect(typed.value).toBe("https://orders.example.com");

    await user.click(stepButton("Storage and access"));
    await user.click(radio(/^Gateway/));
    await user.click(next());
    await openSettings(user, "Whole cluster");
    const url = screen.getAllByRole("group", { name: "externalUrl" })[0];
    expect(within(url).getByText("Filled by Access")).toBeTruthy();
    expect(next().disabled).toBe(false);

    await user.click(stepButton("Storage and access"));
    await user.click(radio(/No access from outside/));
    await user.click(next());
    await openSettings(user, "Whole cluster");
    expect(
      (screen.getByRole("textbox", { name: "externalUrl" }) as HTMLInputElement)
        .value,
    ).toBe("");
  });

  it("drops service account annotations once an identity option fills them", async ({
    user,
  }) => {
    show(identityData());
    await toStep(user, "Storage and access");
    await user.click(radio(/No identity/));
    await user.click(next());
    await openSettings(user, "Whole cluster");
    const row = () =>
      screen.getAllByRole("group", { name: "serviceAccount.annotations" })[0];
    await user.click(
      within(row()).getByRole("button", { name: "Add an entry" }),
    );
    const key = within(row()).getByRole("textbox", {
      name: "Key",
    }) as HTMLInputElement;
    await user.click(key);
    await user.paste("role");
    expect(key.value).toBe("role");
    const value = within(row()).getByRole("textbox", {
      name: "Value",
    }) as HTMLInputElement;
    await user.click(value);
    await user.paste("orders");
    expect(value.value).toBe("orders");

    await user.click(stepButton("Storage and access"));
    await user.click(radio(/^IRSA/));
    await user.click(next());
    await openSettings(user, "Whole cluster");
    expect(within(row()).getByText("Filled by Identity")).toBeTruthy();
    expect(next().disabled).toBe(false);

    await user.click(stepButton("Storage and access"));
    await user.click(radio(/No identity/));
    await user.click(next());
    await openSettings(user, "Whole cluster");
    expect(within(row()).queryByRole("textbox", { name: "Key" })).toBeNull();
  });

  it("stops on a step 2 error that a release pick causes", async ({ user }) => {
    const pinned: Resource<"PluginRegistration"> = {
      ...gateway,
      metadata: { name: "pinned" },
      spec: {
        ...gateway.spec,
        label: "Pinned",
        parameters: {
          type: "object",
          properties: {
            releaseRef: { type: "string", enum: ["camunda-8-9"] },
          },
        },
      },
    };
    const environment = prod();
    environment.spec.sections = {
      access: { allowed: ["pinned"], default: "pinned", required: true },
    };
    show(
      data({
        environments: [environment],
        registrations: [pinned],
        accessRequests: [],
      }),
    );
    await toStep(user, "Cluster settings");
    expect(next().disabled).toBe(false);
    await user.selectOptions(
      screen.getByRole("combobox", { name: "Release" }),
      "camunda-8-8",
    );
    expect(next().disabled).toBe(true);
    expect(footer()).toContain("Storage and access:");
  });

  it("blocks step 4 on a count with an error until the schedule is turned off", async ({
    user,
  }) => {
    show(attachmentData());
    await toStep(user, "Attachments");
    await user.click(
      screen.getByRole("checkbox", { name: "Back up on a schedule" }),
    );
    expect(next().disabled).toBe(false);
    await user.type(
      screen.getByRole("spinbutton", { name: "Completed backups to keep" }),
      "1.5",
    );
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "Attachments: Completed backups to keep: Enter a whole number",
    );
    await user.click(
      screen.getByRole("checkbox", { name: "Back up on a schedule" }),
    );
    expect(next().disabled).toBe(false);
  });

  it("asks for nothing on a new namespace with no Secrets to read", async ({
    user,
  }) => {
    show(
      data({
        sections: [],
        environments: [prod({ allowed: true })],
      }),
    );
    await user.click(screen.getByRole("radio", { name: /Production/ }));
    await user.type(screen.getByRole("textbox", { name: "Name" }), "c1");
    await user.click(screen.getByRole("radio", { name: "Create a namespace" }));
    await user.type(
      screen.getAllByRole("textbox", { name: "Name" })[1],
      "team-new",
    );
    await user.click(screen.getByRole("radio", { name: /^small/ }));
    await user.click(next());
    await user.click(next());
    expect(heading("Cluster settings")).toBeTruthy();
    expect(live.asked.has("Secret")).toBe(false);
  });

  it("names a Secret read error and does not block step 3", async ({
    user,
  }) => {
    live.errors.Secret = "forbidden";
    show(data({ accessRequests: [] }));
    await toStep(user, "Cluster settings");
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read Secret: forbidden",
    );
    expect(next().disabled).toBe(false);
  });
});

const create = () =>
  screen.getByRole("button", { name: "Create" }) as HTMLButtonElement;

// toReview fills step 1 with the claim orders in the namespace of choice,
// a new one when labels are given, and keeps the defaults of steps 2 to 4.
async function toReview(
  user: UserEvent,
  namespace: string,
  labels?: Record<string, string>,
) {
  await user.click(screen.getByRole("radio", { name: /Production/ }));
  await user.type(screen.getByRole("textbox", { name: "Name" }), "orders");
  if (labels) {
    await user.click(screen.getByRole("radio", { name: "Create a namespace" }));
    await user.type(
      screen.getAllByRole("textbox", { name: "Name" })[1],
      namespace,
    );
    for (const [key, value] of Object.entries(labels)) {
      await user.type(screen.getByRole("textbox", { name: key }), value);
    }
  } else {
    await user.selectOptions(screen.getByRole("combobox"), namespace);
  }
  await user.click(screen.getByRole("radio", { name: /^small/ }));
  for (let i = 0; i < 4; i++) await user.click(next());
  expect(heading("Review")).toBeTruthy();
}

const newNamespaceData = () =>
  data({ environments: [prod({ allowed: true })], accessRequests: [] });

const writtenClaim = (namespace: string) => ({
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaClusterClaim",
  metadata: { name: "orders", namespace },
  spec: {
    presetRef: "small",
    releaseRef: "camunda-8-9",
    plugins: [{ section: "access", registration: "gateway" }],
  },
});

// liveClaim is writtenClaim as the API server holds it, made at created.
const liveClaim = (namespace: string, created = new Date().toISOString()) => {
  const claim = writtenClaim(namespace);
  return {
    ...claim,
    metadata: { ...claim.metadata, creationTimestamp: created },
  };
};

const newNamespace = {
  apiVersion: "v1",
  kind: "Namespace",
  metadata: { name: "team-new", labels: { [ENVIRONMENT_LABEL]: "prod" } },
};

// existingStorageData offers the secondary storage section with the two
// existing options: an existing search engine and an existing PostgreSQL
// database, with one contract of each in team-a.
function existingStorageData(): ClusterCreateData {
  const section: Resource<"PluginSection"> = {
    ...backupSection,
    metadata: { name: "secondary-storage" },
    spec: {
      ...backupSection.spec,
      label: "Secondary storage",
      order: 50,
      slot: "secondaryStorage",
      emptyOptionLabel: "No secondary storage",
    },
  };
  const existing = (
    name: string,
    label: string,
  ): Resource<"PluginRegistration"> => ({
    ...gateway,
    metadata: { name },
    spec: {
      sections: ["secondary-storage"],
      mode: "Optional",
      label,
      deletionPolicies: ["Delete", "Orphan"],
      serviceAccount: { name: "camunda-operator", namespace: "system" },
      controller: { name: "camunda-operator", version: "0.0.0" },
      parameters: {
        type: "object",
        required: ["name"],
        properties: { name: { type: "string", minLength: 1, title: "Name" } },
      },
    },
  });
  const environment = prod();
  environment.spec.sections = {
    ...environment.spec.sections,
    "secondary-storage": { allowed: ["existing-search", "existing-database"] },
  };
  environment.spec.parameters = {
    "existing-search": { name: { claimEditable: true } },
    "existing-database": { name: { claimEditable: true } },
  };
  const contract = <K extends "SearchConfig" | "DatabaseConfig">(
    kind: K,
    name: string,
  ) =>
    ({
      apiVersion: "core.camunda.io/v1",
      kind,
      metadata: { namespace: "team-a", name },
      spec: {},
    }) as unknown as Resource<K>;
  return data({
    environments: [environment],
    sections: [accessSection, section],
    registrations: [
      gateway,
      internal,
      existing("existing-search", "Existing search engine"),
      existing("existing-database", "Existing PostgreSQL database"),
    ],
    accessRequests: [],
    searchConfigs: [contract("SearchConfig", "orders-search")],
    databaseConfigs: [contract("DatabaseConfig", "orders-db")],
  });
}

describe("ClusterCreateFlow existing storage", () => {
  it.for([
    ["Existing search engine", "existing-search", "orders-search"],
    ["Existing PostgreSQL database", "existing-database", "orders-db"],
  ] as const)(
    "offers %s next to the other existing option and sends the picked name",
    async ([label, registration, name], { user }) => {
      show(existingStorageData());
      await fillBasics(user, "orders");
      await user.click(next());
      const storage = screen.getByRole("group", { name: "Secondary storage" });
      expect(
        within(storage).getByRole("radio", { name: /^Existing search engine/ }),
      ).toBeTruthy();
      expect(
        within(storage).getByRole("radio", {
          name: /^Existing PostgreSQL database/,
        }),
      ).toBeTruthy();
      await user.click(
        within(storage).getByRole("radio", { name: new RegExp(`^${label}`) }),
      );
      await user.selectOptions(
        within(storage).getByRole("combobox", { name: "Name" }),
        name,
      );
      for (let i = 0; i < 3; i++) await user.click(next());
      expect(heading("Review")).toBeTruthy();
      await waitFor(() => expect(create().disabled).toBe(false));
      await user.click(create());
      await screen.findByRole("heading", {
        name: "Creating the cluster orders",
      });
      const claim = fakeWriter.applied[0].apply.at(-1) as unknown as {
        spec: { plugins: unknown[] };
      };
      expect(claim.spec.plugins).toContainEqual({
        section: "secondary-storage",
        registration,
        parameters: { name },
      });
    },
  );
});

// searchServerData has no Environment and a Default search-server option
// in secondary storage, with the classes fast and standard.
function searchServerData(): ClusterCreateData {
  const section: Resource<"PluginSection"> = {
    ...backupSection,
    metadata: { name: "secondary-storage" },
    spec: {
      ...backupSection.spec,
      label: "Secondary storage",
      order: 50,
      slot: "secondaryStorage",
      emptyOptionLabel: "No secondary storage",
    },
  };
  const searchServer: Resource<"PluginRegistration"> = {
    ...gateway,
    metadata: { name: "search-server" },
    spec: {
      sections: ["secondary-storage"],
      mode: "Default",
      label: "New search server",
      deletionPolicies: ["Delete", "Orphan"],
      serviceAccount: { name: "camunda-operator", namespace: "system" },
      controller: { name: "camunda-operator", version: "0.0.0" },
      claimEditable: ["class"],
      parameters: {
        type: "object",
        properties: { class: { type: "string", title: "Class" } },
      },
    },
  };
  const searchServerClass = (name: string) =>
    ({
      apiVersion: "core.camunda.io/v1",
      kind: "SearchServerClass",
      metadata: { name },
      spec: { controller: "camunda.io/eck" },
    }) as unknown as Resource<"SearchServerClass">;
  return data({
    environments: [],
    sections: [accessSection, section],
    registrations: [gateway, internal, searchServer],
    accessRequests: [],
    searchServerClasses: [
      searchServerClass("standard"),
      searchServerClass("fast"),
    ],
  });
}

// toSearchServerStep fills step 1 without an Environment and opens step 2.
async function toSearchServerStep(user: UserEvent, name: string) {
  show(searchServerData());
  await user.type(screen.getByRole("textbox", { name: "Name" }), name);
  await user.selectOptions(screen.getByRole("combobox"), "team-a");
  await user.click(screen.getByRole("radio", { name: /^small/ }));
  await user.click(next());
  expect(heading("Storage and access")).toBeTruthy();
}

describe("ClusterCreateFlow search server", () => {
  it("offers every loaded SearchServerClass without an Environment", async ({
    user,
  }) => {
    await toSearchServerStep(user, "orders");
    const storage = screen.getByRole("group", { name: "Secondary storage" });

    expect(within(storage).getByRole("radio", { name: /^fast/ })).toBeTruthy();
    expect(
      within(storage).getByRole("radio", { name: /^standard/ }),
    ).toBeTruthy();
  });

  it("the storage step blocks Next for a 30-character claim name with search-server", async ({
    user,
  }) => {
    const name = "a".repeat(30);
    await toSearchServerStep(user, name);
    await user.click(screen.getByRole("radio", { name: /^fast/ }));

    expect(
      screen.getAllByText(
        `The claim name "${name}" has 30 characters, and search-server allows at most 29, because the SearchServer "${name}-search" has a limit of 36 characters.`,
      ).length,
    ).toBeGreaterThan(0);
    expect(next().disabled).toBe(true);
  });
});

describe("ClusterCreateFlow write", () => {
  it("Create in direct mode writes the new namespace and the claim, then shows the progress", async ({
    user,
  }) => {
    show(newNamespaceData());
    await toReview(user, "team-new", {});
    await waitFor(() => expect(create().disabled).toBe(false));
    expect(fakeWriter.previewed).toHaveLength(1);
    await user.click(create());
    expect(
      await screen.findByRole("heading", {
        name: "Creating the cluster orders",
      }),
    ).toBeTruthy();
    expect(fakeWriter.applied).toEqual([
      {
        intent: "Create the cluster orders in team-new",
        apply: [newNamespace, writtenClaim("team-new")],
        create: ["Namespace//team-new", "CamundaClusterClaim/team-new/orders"],
      },
    ]);
    expect(screen.getByRole("status").textContent).toContain(
      "Created the cluster orders.",
    );
  });

  it("shows the summary of each step, the namespace, and what the create makes on the review", async ({
    user,
  }) => {
    show(newNamespaceData());
    await toReview(user, "team-new", {});
    const step1 = screen.getByRole("region", { name: "Environment and name" });
    expect(step1.textContent).toContain("Production");
    expect(step1.textContent).toContain("team-new");
    expect(step1.textContent).toContain("New");
    expect(
      screen.getByRole("region", { name: "Storage and access" }).textContent,
    ).toContain("Gateway");
    expect(
      screen.getByRole("region", { name: "Cluster settings" }).textContent,
    ).toContain("8.9.9 (camunda-8-9), Default");
    expect(
      screen.getByRole("region", { name: "Attachments" }).textContent,
    ).toContain("Off");
    expect(screen.getByRole("figure", { name: "The namespace" })).toBeTruthy();
    expect(
      within(screen.getByRole("list", { name: "What this change does" }))
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual([
      "Creates the namespace team-new.",
      "Creates the claim orders.",
      "Requests Access: Gateway as orders-access.",
      "Creates the CamundaCluster orders.",
    ]);
  });

  it("follows the live claim after the create", async ({ user }) => {
    const { rerender } = show(newNamespaceData());
    await toReview(user, "team-new", {});
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    await screen.findByRole("heading", { name: "Creating the cluster orders" });
    expect(screen.queryByText("waiting for the outputs of access")).toBeNull();
    live.objects.CamundaClusterClaim = [
      {
        ...writtenClaim("team-new"),
        status: {
          conditions: [
            {
              type: "Ready",
              status: "False",
              reason: "PrerequisiteNotMet",
              message: "waiting for the outputs of access",
              lastTransitionTime: "2026-11-16T00:00:00Z",
            },
          ],
        },
      },
    ];
    rerender(flowOf(newNamespaceData()));
    expect(screen.getByText("waiting for the outputs of access")).toBeTruthy();
  });

  it("Push to Git sends the namespace and the claim in one change and waits for GitOps", async ({
    user,
  }) => {
    fakeWriter.reset("git");
    show(newNamespaceData());
    await toReview(user, "team-new", {});
    const push = () =>
      screen.getByRole("button", { name: "Push to Git" }) as HTMLButtonElement;
    await waitFor(() => expect(push().disabled).toBe(false));
    await user.click(push());
    expect(fakeWriter.applied).toEqual([
      {
        intent: "Create the cluster orders in team-new",
        apply: [newNamespace, writtenClaim("team-new")],
        create: ["Namespace//team-new", "CamundaClusterClaim/team-new/orders"],
      },
    ]);
    expect((await screen.findByRole("status")).textContent).toContain(
      "Waiting for GitOps to apply",
    );
    expect(
      screen.getByRole("heading", { name: "Creating the cluster orders" }),
    ).toBeTruthy();
  });

  it("a refused dry run shows each error and writes nothing", async ({
    user,
  }) => {
    fakeWriter.previews = [
      {
        objects: [],
        errors: [
          { code: "Forbidden", message: "The app may not create Namespaces." },
          { code: "Invalid", message: "spec.presetRef: Required" },
        ],
      },
    ];
    show(newNamespaceData());
    await toReview(user, "team-new", {});
    const alert = await screen.findByRole("alert");
    expect(
      within(alert)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual([
      "The app may not create Namespaces.",
      "spec.presetRef: Required",
    ]);
    expect(create().disabled).toBe(true);
    await user.click(create());
    expect(fakeWriter.applied).toEqual([]);
  });

  it("a Stale answer shows the toast, keeps the review and the draft, and shows no progress", async ({
    user,
  }) => {
    fakeWriter.results = [
      {
        ok: false,
        errors: [
          {
            code: "Stale",
            message:
              "The CamundaClusterClaim orders exists already. Pick another name.",
          },
        ],
      },
    ];
    show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    expect((await screen.findByRole("alert")).textContent).toContain(
      "The CamundaClusterClaim orders exists already. Pick another name.",
    );
    expect(create()).toBeTruthy();
    expect(
      screen.queryByRole("heading", { name: /Creating the cluster/ }),
    ).toBeNull();
    await user.click(stepButton("Environment and name"));
    expect(
      (screen.getByRole("textbox", { name: "Name" }) as HTMLInputElement).value,
    ).toBe("orders");
  });

  it("a failed create that made its namespace moves the draft to that namespace, and a second Create writes only the claim", async ({
    user,
  }) => {
    vi.spyOn(fakeWriter, "apply").mockImplementationOnce(async (change) => {
      fakeWriter.applied.push(structuredClone(change));
      // The watch now sees the namespace that the write created.
      live.objects.Namespace = [...newNamespaceData().namespaces, newNamespace];
      return {
        ok: false,
        errors: [{ code: "Invalid", message: "The claim is invalid." }],
        createdNamespace: "team-new",
      };
    });
    show(newNamespaceData());
    await toReview(user, "team-new", {});
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());

    expect(
      (await screen.findByText(/The write created the namespace/)).textContent,
    ).toBe(
      "The write created the namespace team-new, but not the claim. The namespace stays, and the cluster now goes into it as an existing namespace. Fix the cause and create the cluster again.",
    );
    expect(screen.getByRole("alert").textContent).toContain(
      "The claim is invalid.",
    );
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    expect(fakeWriter.applied).toHaveLength(2);
    expect(fakeWriter.applied[1]).toEqual({
      intent: "Create the cluster orders in team-new",
      apply: [writtenClaim("team-new")],
      create: ["CamundaClusterClaim/team-new/orders"],
    });
    expect(
      await screen.findByRole("heading", {
        name: "Creating the cluster orders",
      }),
    ).toBeTruthy();
  });

  it("a lost answer after the new namespace says that the claim is not known", async ({
    user,
  }) => {
    vi.spyOn(fakeWriter, "apply").mockImplementationOnce(async (change) => {
      fakeWriter.applied.push(structuredClone(change));
      live.objects.Namespace = [...newNamespaceData().namespaces, newNamespace];
      return {
        ok: false,
        errors: [{ code: "Unavailable", message: "The answer was lost." }],
        createdNamespace: "team-new",
      };
    });
    show(newNamespaceData());
    await toReview(user, "team-new", {});
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    expect(
      (await screen.findByText(/The write created the namespace/)).textContent,
    ).toBe(
      "The write created the namespace team-new, and its answer for the claim was lost. The namespace stays, and the cluster now goes into it as an existing namespace. If the claim does not show up, try again.",
    );
  });

  it("a lost answer after the new namespace offers only to follow the claim once it exists", async ({
    user,
  }) => {
    vi.spyOn(fakeWriter, "apply").mockImplementationOnce(async (change) => {
      fakeWriter.applied.push(structuredClone(change));
      live.objects.Namespace = [...newNamespaceData().namespaces, newNamespace];
      live.objects.CamundaClusterClaim = [liveClaim("team-new")];
      return {
        ok: false,
        errors: [{ code: "Unavailable", message: "The answer was lost." }],
        createdNamespace: "team-new",
      };
    });
    show(newNamespaceData());
    await toReview(user, "team-new", {});
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    expect(
      await screen.findByRole("button", { name: "Follow the claim" }),
    ).toBeTruthy();
    expect(screen.queryByText(/The write created the namespace/)).toBeNull();
  });

  it("a failed write after which the claim exists says so and can follow the claim", async ({
    user,
  }) => {
    vi.spyOn(fakeWriter, "apply").mockImplementationOnce(async (change) => {
      fakeWriter.applied.push(structuredClone(change));
      live.objects.CamundaClusterClaim = [liveClaim("team-a")];
      throw new Error("the connection to the API server was lost");
    });
    show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    expect((await screen.findByRole("alert")).textContent).toContain(
      "the connection to the API server was lost",
    );
    expect(screen.getByText(/The write reported an error/).textContent).toBe(
      "The write reported an error, but the claim orders exists in team-a now.",
    );
    await user.click(screen.getByRole("button", { name: "Follow the claim" }));
    expect(
      screen.getByRole("heading", { name: "Creating the cluster orders" }),
    ).toBeTruthy();
    expect(fakeWriter.applied).toHaveLength(1);
  });

  it("keeps Create off after a lost answer until Try again runs the dry run again", async ({
    user,
  }) => {
    vi.spyOn(fakeWriter, "apply").mockImplementationOnce(async (change) => {
      fakeWriter.applied.push(structuredClone(change));
      throw new Error("the connection to the API server was lost");
    });
    show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    expect(fakeWriter.previewed).toHaveLength(1);
    await user.click(create());
    const again = await screen.findByRole("button", { name: "Try again" });
    expect(create().disabled).toBe(true);
    await user.click(again);
    await waitFor(() => expect(create().disabled).toBe(false));
    expect(fakeWriter.previewed).toHaveLength(2);
    expect(screen.queryByRole("button", { name: "Try again" })).toBeNull();
  });

  it("keeps a lost answer for the claim when a later write of it gets a Conflict", async ({
    user,
  }) => {
    vi.spyOn(fakeWriter, "apply")
      .mockImplementationOnce(async (change) => {
        fakeWriter.applied.push(structuredClone(change));
        throw new Error("the connection to the API server was lost");
      })
      .mockImplementationOnce(async (change) => {
        fakeWriter.applied.push(structuredClone(change));
        live.objects.CamundaClusterClaim = [liveClaim("team-a")];
        return {
          ok: false,
          errors: [
            {
              code: "Conflict",
              message: "CamundaClusterClaim team-a/orders exists already.",
            },
          ],
        };
      });
    show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    await user.click(await screen.findByRole("button", { name: "Try again" }));
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    expect(
      await screen.findByRole("button", { name: "Follow the claim" }),
    ).toBeTruthy();
    expect(screen.queryByText(/This create did not make it/)).toBeNull();
  });

  it("follows a claim that the first lost write made, after a later write of it is refused", async ({
    user,
  }) => {
    let clock = Date.parse("2026-11-16T12:00:00Z");
    vi.spyOn(Date, "now").mockImplementation(() => clock);
    vi.spyOn(fakeWriter, "apply")
      .mockImplementationOnce(async (change) => {
        fakeWriter.applied.push(structuredClone(change));
        throw new Error("the connection to the API server was lost");
      })
      .mockImplementationOnce(async (change) => {
        fakeWriter.applied.push(structuredClone(change));
        live.objects.CamundaClusterClaim = [
          liveClaim("team-a", "2026-11-16T12:00:01Z"),
        ];
        return {
          ok: false,
          errors: [
            {
              code: "Conflict",
              message: "CamundaClusterClaim team-a/orders exists already.",
            },
          ],
        };
      });
    show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    await user.click(await screen.findByRole("button", { name: "Try again" }));
    await waitFor(() => expect(create().disabled).toBe(false));
    clock += 10 * 60_000;
    await user.click(create());
    expect(
      await screen.findByRole("button", { name: "Follow the claim" }),
    ).toBeTruthy();
  });

  it("does not offer to follow a claim of the same spec that was made before the click", async ({
    user,
  }) => {
    vi.spyOn(fakeWriter, "apply").mockImplementationOnce(async (change) => {
      fakeWriter.applied.push(structuredClone(change));
      live.objects.CamundaClusterClaim = [
        liveClaim("team-a", "2020-01-01T00:00:00Z"),
      ];
      throw new Error("the connection to the API server was lost");
    });
    show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    expect(
      (await screen.findByText(/This create did not make it/)).textContent,
    ).toBe(
      "A claim orders exists in team-a already. This create did not make it.",
    );
    expect(
      screen.queryByRole("button", { name: "Follow the claim" }),
    ).toBeNull();
  });

  it("a lost answer with another claim of that name does not offer to follow it", async ({
    user,
  }) => {
    vi.spyOn(fakeWriter, "apply").mockImplementationOnce(async (change) => {
      fakeWriter.applied.push(structuredClone(change));
      const other = writtenClaim("team-a");
      live.objects.CamundaClusterClaim = [
        { ...other, spec: { ...other.spec, presetRef: "large" } },
      ];
      throw new Error("the connection to the API server was lost");
    });
    show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    expect(
      (await screen.findByText(/This create did not make it/)).textContent,
    ).toBe(
      "A claim orders exists in team-a already. This create did not make it.",
    );
    expect(
      screen.queryByRole("button", { name: "Follow the claim" }),
    ).toBeNull();
  });

  it("a Stale refusal says that a claim of that name exists and was not made by this create", async ({
    user,
  }) => {
    vi.spyOn(fakeWriter, "apply").mockImplementationOnce(async (change) => {
      fakeWriter.applied.push(structuredClone(change));
      live.objects.CamundaClusterClaim = [writtenClaim("team-a")];
      return {
        ok: false,
        errors: [
          {
            code: "Stale",
            message: "CamundaClusterClaim team-a/orders exists already.",
          },
        ],
      };
    });
    show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    expect(
      (await screen.findByText(/This create did not make it/)).textContent,
    ).toBe(
      "A claim orders exists in team-a already. This create did not make it.",
    );
    expect(
      screen.queryByRole("button", { name: "Follow the claim" }),
    ).toBeNull();
  });

  it("keeps Create disabled while a create runs, also after Back and Next", async ({
    user,
  }) => {
    let finish: (result: WriteResult) => void = () => {};
    vi.spyOn(fakeWriter, "apply").mockImplementationOnce((change) => {
      fakeWriter.applied.push(structuredClone(change));
      return new Promise((resolve) => {
        finish = resolve;
      });
    });
    show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    await user.click(create());

    await user.click(screen.getByRole("button", { name: "Back" }));
    const previews = fakeWriter.previewed.length;
    await user.click(next());
    await waitFor(() =>
      expect(fakeWriter.previewed.length).toBeGreaterThan(previews),
    );
    expect(create().disabled).toBe(true);
    await user.click(create());
    expect(fakeWriter.applied).toHaveLength(1);

    finish({ ok: true, mode: "direct" });
    expect(
      await screen.findByRole("heading", {
        name: "Creating the cluster orders",
      }),
    ).toBeTruthy();
  });

  it("keeps Create off while an earlier step has errors, and names the step", async ({
    user,
  }) => {
    const { rerender } = show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    live.objects.Environment = [{ ...prod(), status: READY("False", "gone") }];
    rerender(flowOf(data({ accessRequests: [] })));
    expect(create().disabled).toBe(true);
    expect(
      document.getElementById(create().getAttribute("aria-describedby")!)
        ?.textContent,
    ).toBe(
      "Environment and name: The environment Production is not ready: gone",
    );
  });

  it("keeps Create off and names the kind while a list cannot be read", async ({
    user,
  }) => {
    const { rerender } = show(data({ accessRequests: [] }));
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    live.errors.PluginRegistration = "forbidden";
    rerender(flowOf(data({ accessRequests: [] })));
    expect(create().disabled).toBe(true);
    expect(screen.getAllByRole("alert").map((a) => a.textContent)).toContain(
      "The fleet manager could not read the PluginRegistration objects. The review can miss what the create makes, so Create stays off.",
    );
    expect(screen.queryByText(/Permissions the options ask for/)).toBeTruthy();
  });

  // pickInTeamA picks the Secret orders-oidc of team-a in step 3, then
  // moves the draft to team-b, which holds no Secret, and returns to step 3.
  async function pickInTeamA(user: UserEvent) {
    live.fresh.add("Secret");
    live.objects.Secret = [
      {
        metadata: { namespace: "team-a", name: "orders-oidc" },
        keys: ["secret"],
      },
    ];
    const initial = data({
      accessRequests: [],
      namespaces: [
        {
          metadata: { name: "team-a", labels: { [ENVIRONMENT_LABEL]: "prod" } },
        },
        {
          metadata: { name: "team-b", labels: { [ENVIRONMENT_LABEL]: "prod" } },
        },
      ],
    });
    const view = show(initial);
    await toStep(user, "Cluster settings", "orders");
    await openSettings(user, "Whole cluster");
    // The setting and its picker are both groups of that name.
    const picker = screen.getAllByRole("group", {
      name: "auth.clientSecretRef",
    })[1];
    await user.selectOptions(
      within(picker).getByRole("combobox", { name: "Secret" }),
      "orders-oidc",
    );
    await user.selectOptions(
      within(picker).getByRole("combobox", { name: "Key" }),
      "secret",
    );
    await user.click(stepButton("Environment and name"));
    // The fake watch serves one list for every namespace.
    live.objects.Secret = [];
    await user.selectOptions(
      screen.getByRole("combobox", { name: "Namespace" }),
      "team-b",
    );
    await user.click(next());
    await user.click(next());
    expect(heading("Cluster settings")).toBeTruthy();
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(
      "Cluster settings: auth.clientSecretRef: The namespace team-b holds no Secret orders-oidc. Pick a Secret of team-b, or reset the field.",
    );
    return { view, initial };
  }

  it("refuses a Secret that the namespace does not hold until it is reset", async ({
    user,
  }) => {
    await pickInTeamA(user);
    const setting = screen.getAllByRole("group", {
      name: "auth.clientSecretRef",
    })[0];
    await user.click(
      within(setting).getByRole("button", { name: /reset|default/i }),
    );
    await waitFor(() => expect(next().disabled).toBe(false));
    expect(footer()).not.toContain("auth.clientSecretRef");
  });

  it("opens the group of a Secret reference that the namespace does not hold and shows the error at its row", async ({
    user,
  }) => {
    const { view, initial } = await pickInTeamA(user);
    const whole = screen.getByRole("region", {
      name: "Whole cluster settings",
    });
    const message =
      "The namespace team-b holds no Secret orders-oidc. Pick a Secret of team-b, or reset the field.";
    expect(settingsRow("Whole cluster").getAttribute("aria-expanded")).toBe(
      "true",
    );
    expect(settingsRow("Whole cluster").textContent).toContain("1 error");
    const setting = () =>
      within(whole).getAllByRole("group", { name: "auth.clientSecretRef" })[0];
    expect(within(setting()).getByText(message)).toBeTruthy();

    live.objects.Secret = [
      {
        metadata: { namespace: "team-b", name: "orders-oidc" },
        keys: ["secret"],
      },
    ];
    view.rerender(flowOf(initial));
    await waitFor(() =>
      expect(within(setting()).queryByText(message)).toBeNull(),
    );
    expect(settingsRow("Whole cluster").textContent).not.toMatch(/error/);
  });

  it("accepts the reference once the namespace holds the Secret and its key", async ({
    user,
  }) => {
    const { view, initial } = await pickInTeamA(user);
    live.objects.Secret = [
      {
        metadata: { namespace: "team-b", name: "orders-oidc" },
        keys: ["secret"],
      },
    ];
    view.rerender(flowOf(initial));
    await waitFor(() => expect(next().disabled).toBe(false));
  });

  // withBrokerResources is the data of the flow with a preset small that
  // sets the resources of the brokers.
  const withBrokerResources = (resources: object) =>
    data({
      accessRequests: [],
      presets: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "CamundaClusterPreset",
          metadata: { name: "small" },
          spec: { cluster: { zeebe: { resources } } },
        },
      ],
    });
  const brokerResources = () =>
    within(
      screen.getByRole("region", { name: "Brokers settings" }),
    ).getAllByRole("group", { name: "resources" })[0];
  const cpuLimit = () =>
    within(
      within(brokerResources()).getByRole("group", { name: "CPU limit" }),
    ).getByRole("textbox", { name: "Amount" });

  it("blocks Next on a preset whose limit is below its request, also when nothing changed", async ({
    user,
  }) => {
    show(withBrokerResources({ requests: { cpu: "2" }, limits: { cpu: "1" } }));
    await toStep(user, "Cluster settings");
    await waitFor(() => expect(next().disabled).toBe(true));
    expect(settingsRow("Brokers").getAttribute("aria-expanded")).toBe("true");
    expect(settingsRow("Brokers").textContent).toContain("1 error");
    expect(footer()).toContain(
      "Cluster settings: zeebe.resources: The CPU limit of 1 and the CPU request of 2 come from the preset. The limit is below the request.",
    );
  });

  it("still names the preset after the limit field is cleared, and blocks Next", async ({
    user,
  }) => {
    show(withBrokerResources({ requests: { cpu: "2" }, limits: { cpu: "1" } }));
    await toStep(user, "Cluster settings");
    await user.clear(cpuLimit());
    const message =
      "The CPU limit of 1 and the CPU request of 2 come from the preset. The limit is below the request.";
    await waitFor(() =>
      expect(within(brokerResources()).getByRole("alert").textContent).toBe(
        message,
      ),
    );
    expect(settingsRow("Brokers").textContent).toContain("1 error");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(`Cluster settings: zeebe.resources: ${message}`);

    await user.type(cpuLimit(), "2");
    await waitFor(() => expect(next().disabled).toBe(false));
    expect(within(brokerResources()).queryByRole("alert")).toBeNull();
  });

  it("writes only the memory request that the user changed over the preset", async ({
    user,
  }) => {
    show(
      withBrokerResources({
        requests: { cpu: "1", memory: "1Gi" },
        limits: { cpu: "2", memory: "2Gi" },
      }),
    );
    await toStep(user, "Cluster settings");
    await openSettings(user, "Brokers");
    const memory = within(
      within(brokerResources()).getByRole("group", { name: "Memory request" }),
    ).getByRole("textbox", { name: "Amount" });
    await user.clear(memory);
    await user.type(memory, "2");
    for (let i = 0; i < 4 && !heading("Review"); i++) await user.click(next());
    expect(heading("Review")).toBeTruthy();
    const diff = screen.getByRole("figure", { name: "The claim" }).textContent;
    expect(diff).toContain("memory: 2Gi");
    expect(diff).not.toContain("limits");
    expect(diff).not.toContain("cpu");
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    await screen.findByRole("heading", { name: "Creating the cluster search" });
    const written = fakeWriter.applied[0].apply.at(-1) as unknown as {
      spec: { cluster?: object };
    };
    expect(written.spec.cluster).toEqual({
      zeebe: { resources: { requests: { memory: "2Gi" } } },
    });
  });

  // createdCluster clicks Next up to the review, creates the cluster, and
  // returns spec.cluster of the claim that the create wrote.
  async function createdCluster(user: UserEvent, name = "search") {
    for (let i = 0; i < 4 && !heading("Review"); i++) await user.click(next());
    await waitFor(() => expect(create().disabled).toBe(false));
    await user.click(create());
    await screen.findByRole("heading", {
      name: `Creating the cluster ${name}`,
    });
    const written = fakeWriter.applied[0].apply.at(-1) as unknown as {
      spec: { cluster?: object };
    };
    return written.spec.cluster;
  }
  const memoryRequest = () =>
    within(
      within(brokerResources()).getByRole("group", { name: "Memory request" }),
    ).getByRole("textbox", { name: "Amount" });
  const retypeMemory = async (user: UserEvent, text: string) => {
    await user.clear(memoryRequest());
    await user.type(memoryRequest(), text);
  };

  it("writes nothing for the preset amount typed again after the step opens again", async ({
    user,
  }) => {
    show(withBrokerResources({ requests: { memory: "1Gi" } }));
    await toStep(user, "Cluster settings");
    await openSettings(user, "Brokers");
    await retypeMemory(user, "2");
    await user.click(screen.getByRole("button", { name: "Back" }));
    await user.click(next());
    await openSettings(user, "Brokers");
    await retypeMemory(user, "1");
    expect(await createdCluster(user)).toBeUndefined();
  });

  it("writes nothing for the amount of a preset picked after an edit", async ({
    user,
  }) => {
    const preset = (name: string, memory: string) => ({
      apiVersion: "core.camunda.io/v1" as const,
      kind: "CamundaClusterPreset" as const,
      metadata: { name },
      spec: { cluster: { zeebe: { resources: { requests: { memory } } } } },
    });
    const environment = prod();
    environment.spec.presets = { camundaCluster: ["small", "large"] };
    show(
      data({
        accessRequests: [],
        environments: [environment],
        presets: [preset("small", "1Gi"), preset("large", "4Gi")],
      }),
    );
    await toStep(user, "Cluster settings");
    await openSettings(user, "Brokers");
    await retypeMemory(user, "2");
    for (let i = 0; i < 4 && !heading("Environment and name"); i++)
      await user.click(screen.getByRole("button", { name: "Back" }));
    await user.click(screen.getByRole("radio", { name: /^large/ }));
    for (let i = 0; i < 4 && !heading("Cluster settings"); i++)
      await user.click(next());
    await openSettings(user, "Brokers");
    expect(memoryRequest()).toHaveProperty("value", "2");
    await retypeMemory(user, "4");
    expect(await createdCluster(user)).toBeUndefined();
  });

  it("compares a merged limit with a request in another unit", async ({
    user,
  }) => {
    show(withBrokerResources({ limits: { cpu: "500m" } }));
    await toStep(user, "Cluster settings");
    expect(next().disabled).toBe(false);
    await openSettings(user, "Brokers");
    const request = within(brokerResources()).getByRole("group", {
      name: "CPU request",
    });
    await user.type(
      within(request).getByRole("textbox", { name: "Amount" }),
      "1",
    );
    await waitFor(() => expect(next().disabled).toBe(true));
    expect(within(brokerResources()).getByRole("alert").textContent).toBe(
      "The CPU limit of 500m comes from the preset and is below the CPU request of 1.",
    );
  });

  it("turns Create off when the preset changes to a limit below the request after step 3", async ({
    user,
  }) => {
    const initial = data({ accessRequests: [] });
    const { rerender } = show(initial);
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    live.objects.CamundaClusterPreset = withBrokerResources({
      requests: { cpu: "2" },
      limits: { cpu: "1" },
    }).presets;
    rerender(flowOf(initial));
    expect(create().disabled).toBe(true);
    expect(
      document.getElementById(create().getAttribute("aria-describedby")!)
        ?.textContent,
    ).toBe(
      "Cluster settings: zeebe.resources: The CPU limit of 1 and the CPU request of 2 come from the preset. The limit is below the request.",
    );
  });

  // withBrokers is the data of the flow with a preset small that sets
  // spec.cluster.zeebe to zeebe.
  const withBrokers = (zeebe: object) =>
    data({
      accessRequests: [],
      presets: [
        {
          apiVersion: "core.camunda.io/v1",
          kind: "CamundaClusterPreset",
          metadata: { name: "small" },
          spec: { cluster: { zeebe } },
        },
      ],
    });
  const BAD_KEY =
    'The label key "bad key" comes from the preset. The claim cannot remove it. Pick another preset, or ask your admin to correct the preset.';

  it("keeps the error of a label key of the preset after its row is deleted, and blocks Next", async ({
    user,
  }) => {
    show(withBrokers({ podLabels: { "bad key": "x", team: "a" } }));
    await toStep(user, "Cluster settings");
    await waitFor(() => expect(next().disabled).toBe(true));
    const labels = () =>
      within(
        screen.getByRole("region", { name: "Brokers settings" }),
      ).getAllByRole("group", { name: "podLabels" })[0];
    expect(within(labels()).getByRole("alert").textContent).toBe(BAD_KEY);
    await user.click(
      within(labels()).getByRole("button", { name: "Remove entry 1" }),
    );
    expect(within(labels()).getByRole("alert").textContent).toBe(BAD_KEY);
    expect(settingsRow("Brokers").textContent).toContain("1 error");
    expect(next().disabled).toBe(true);
    expect(footer()).toContain(`Cluster settings: zeebe.podLabels: ${BAD_KEY}`);
  });

  it("turns Create off when the preset changes to a label key that is not valid after step 3", async ({
    user,
  }) => {
    const initial = data({ accessRequests: [] });
    const { rerender } = show(initial);
    await toReview(user, "team-a");
    await waitFor(() => expect(create().disabled).toBe(false));
    live.objects.CamundaClusterPreset = withBrokers({
      podLabels: { "bad key": "x" },
    }).presets;
    rerender(flowOf(initial));
    expect(create().disabled).toBe(true);
    expect(
      document.getElementById(create().getAttribute("aria-describedby")!)
        ?.textContent,
    ).toBe(`Cluster settings: zeebe.podLabels: ${BAD_KEY}`);
  });

  it("refuses the reference while the Secret watch is overdue", async ({
    user,
  }) => {
    const { view, initial } = await pickInTeamA(user);
    live.objects.Secret = [
      {
        metadata: { namespace: "team-b", name: "orders-oidc" },
        keys: ["secret"],
      },
    ];
    view.rerender(flowOf(initial));
    await waitFor(() => expect(next().disabled).toBe(false));
    live.overdue.add("Secret");
    view.rerender(flowOf(initial));
    await waitFor(() => expect(next().disabled).toBe(true));
    expect(footer()).toContain(
      "Cluster settings: auth.clientSecretRef: The fleet manager could not read the Secrets of team-b, so it cannot check this reference: the list of Secrets is out of date",
    );
  });
});

// attachmentData gives step 2 a backup storage option, Elasticsearch as
// secondary storage, and an access section whose Gateway option gives the
// Optimize URL. Each section starts with its option picked.
function attachmentData(): ClusterCreateData {
  const slotted = (
    name: string,
    label: string,
    slot: string,
    order: number,
    emptyOptionLabel?: string,
  ) =>
    ({
      apiVersion: "plugins.camunda.io/v1alpha1",
      kind: "PluginSection",
      metadata: { name },
      spec: {
        appliesTo: ["CamundaClusterClaim"],
        label,
        selection: "One",
        order,
        slot,
        ...(emptyOptionLabel && { emptyOptionLabel }),
      },
    }) as unknown as Resource<"PluginSection">;
  const bucket: Resource<"PluginRegistration"> = {
    ...gateway,
    metadata: { name: "bucket" },
    spec: {
      ...gateway.spec,
      sections: ["backup-storage"],
      label: "Bucket",
      parameterValues: {},
    },
  };
  const elasticsearch: Resource<"PluginRegistration"> = {
    ...gateway,
    metadata: { name: "elasticsearch" },
    spec: {
      ...gateway.spec,
      sections: ["secondary-storage"],
      label: "New Elasticsearch cluster",
      controller: { name: "camunda-operator", version: "0.0.0" },
      parameters: {
        type: "object",
        properties: { preset: { type: "string", title: "Preset" } },
      },
      parameterValues: {},
    },
  };
  const access: Resource<"PluginRegistration"> = {
    ...gateway,
    spec: {
      ...gateway.spec,
      outputs: [{ key: "externalUrl" }, { key: "optimizeUrl" }],
    },
  };
  const environment = prod();
  environment.spec.sections = {
    access: { allowed: ["gateway"], default: "gateway" },
    "backup-storage": { allowed: ["bucket"], default: "bucket" },
    "secondary-storage": {
      allowed: ["elasticsearch"],
      default: "elasticsearch",
      required: true,
    },
  };
  environment.spec.presets = {
    ...environment.spec.presets,
    elasticsearchCluster: ["search-small"],
  };
  environment.spec.parameters = {
    elasticsearch: { preset: { value: "search-small" } },
  };
  return data({
    environments: [environment],
    sections: [
      slotted(
        "backup-storage",
        "Backup storage",
        "backupStorage",
        40,
        "No backups",
      ),
      slotted("secondary-storage", "Secondary storage", "secondaryStorage", 50),
      slotted(
        "access",
        "Access",
        "externalAccess",
        60,
        "No access from outside",
      ),
    ],
    registrations: [access, bucket, elasticsearch],
    accessRequests: [],
    elasticsearchPresets: [
      {
        apiVersion: "providers.camunda.io/v1",
        kind: "ElasticsearchClusterPreset",
        metadata: { name: "search-small" },
        spec: { cluster: { replicas: 1 } },
      } as unknown as Resource<"ElasticsearchClusterPreset">,
    ],
  });
}

// identityData is attachmentData with an identity section that fills the
// service account annotations and offers no option by default.
function identityData(): ClusterCreateData {
  const base = attachmentData();
  const identity = {
    apiVersion: "plugins.camunda.io/v1alpha1",
    kind: "PluginSection",
    metadata: { name: "identity" },
    spec: {
      appliesTo: ["CamundaClusterClaim"],
      label: "Identity",
      selection: "One",
      order: 70,
      slot: "workloadIdentity",
      emptyOptionLabel: "No identity",
    },
  } as unknown as Resource<"PluginSection">;
  const irsa: Resource<"PluginRegistration"> = {
    ...gateway,
    metadata: { name: "irsa" },
    spec: {
      ...gateway.spec,
      sections: ["identity"],
      label: "IRSA",
      parameterValues: {},
    },
  };
  const [environment] = base.environments;
  environment.spec.sections = {
    ...environment.spec.sections,
    identity: { allowed: ["irsa"] },
  };
  return {
    ...base,
    sections: [...base.sections, identity],
    registrations: [...base.registrations, irsa],
  };
}
