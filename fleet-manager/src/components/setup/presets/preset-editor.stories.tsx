import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { fn } from "storybook/test";
import { presetDraftOf } from "./draft";
import { presetFixtures } from "./fixtures";
import { PresetEditor } from "./preset-editor";

const sources = presetFixtures();
const medium = sources.clusterPresets[0];

const meta = {
  title: "setup/presets/PresetEditor",
  component: PresetEditor,
  args: {
    kind: "CamundaClusterPreset",
    draft: presetDraftOf(medium),
    live: medium.spec.cluster,
    secrets: {},
    secretsUnread: [],
    onDraft: fn(),
    onErrors: fn(),
  },
} satisfies Meta<typeof PresetEditor>;
export default meta;
type Story = StoryObj<typeof meta>;

export const ClusterPreset: Story = { name: "Cluster preset" };

export const AMissingSecretKey: Story = {
  name: "A missing Secret key",
  args: {
    draft: {
      description: "",
      body: {
        ...medium.spec.cluster,
        auth: {
          clientSecretRef: { name: "snapshot-credentials", key: "secret" },
        },
      },
    },
    secrets: {
      "team-a": [{ name: "snapshot-credentials", keys: ["secret"] }],
      "team-b": [{ name: "snapshot-credentials", keys: ["access"] }],
    },
  },
};

export const SecretsNotKnown: Story = {
  name: "Secrets not known",
  args: { secretsUnread: ["CamundaCluster"] },
};
