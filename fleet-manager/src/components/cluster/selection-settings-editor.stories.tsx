import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { fn } from "storybook/test";
import { parameterFields } from "@/lib/fields";
import type { Resource } from "@/lib/k8s/kinds";
import { CLAIM_LABEL } from "@/lib/labels";
import { mergeCluster } from "@/lib/merge";
import type { ResolvedPolicy } from "@/lib/policy";
import type { OpenAPISchema } from "@/lib/schema";
import { secrets } from "./fixtures";
import { SelectionSettingsEditor } from "./selection-settings-editor";

const QUANTITIES: OpenAPISchema = {
  type: "object",
  properties: { cpu: { type: "string" }, memory: { type: "string" } },
};

const SEARCH_SERVER: OpenAPISchema = {
  type: "object",
  properties: {
    class: { type: "string", title: "Class" },
    engine: { type: "string", title: "Engine", enum: ["elasticsearch"] },
    releaseRef: { type: "string", title: "Release" },
    overrides: {
      type: "object",
      properties: {
        instances: { type: "integer", format: "int32", minimum: 1 },
        size: {
          type: "object",
          properties: {
            resources: {
              type: "object",
              properties: { requests: QUANTITIES, limits: QUANTITIES },
            },
            instanceClass: { type: "string" },
          },
        },
        storageSize: { type: "string" },
      },
    },
  },
};

const fields = parameterFields({
  cluster: {
    kind: "CamundaCluster",
    metadata: { name: "orders", labels: { [CLAIM_LABEL]: "orders" } },
    spec: {},
  } as unknown as Resource<"CamundaCluster">,
  merged: mergeCluster(undefined, undefined, {}),
  claim: {
    kind: "CamundaClusterClaim",
    metadata: { name: "orders" },
    spec: {
      presetRef: "medium",
      plugins: [
        {
          section: "secondary-storage",
          registration: "search-server",
          parameters: {
            class: "eck",
            overrides: { instances: 3, storageSize: "50Gi" },
          },
        },
      ],
    },
  } as unknown as Resource<"CamundaClusterClaim">,
  policy: {
    parameters: {
      "search-server": {
        class: { value: "eck" },
        releaseRef: { value: "camunda-8-9-23" },
        overrides: {
          claimEditable: true,
          value: { instances: 1, storageSize: "50Gi" },
        },
      },
    },
  } as unknown as ResolvedPolicy,
  sections: [],
  registrations: [
    {
      kind: "PluginRegistration",
      metadata: { name: "search-server" },
      spec: { parameters: SEARCH_SERVER },
    } as unknown as Resource<"PluginRegistration">,
  ],
});

const meta = {
  title: "cluster/SelectionSettingsEditor",
  component: SelectionSettingsEditor,
  args: { secrets, set: fn(), reset: fn() },
  // The fields keep their first value, so a change of the args remounts
  // the editor.
  render: (args) => (
    <SelectionSettingsEditor
      key={JSON.stringify([args.fields, args.schema])}
      {...args}
    />
  ),
} satisfies Meta<typeof SelectionSettingsEditor>;
export default meta;
type Story = StoryObj<typeof meta>;

export const BuiltInSearchServerOverrides: Story = {
  name: "Built-in search server overrides",
  args: { fields, schema: SEARCH_SERVER },
};
